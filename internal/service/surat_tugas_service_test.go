package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func cloneSuratTugas(st *entity.SuratTugas) *entity.SuratTugas {
	cp := *st
	cp.Peserta = append([]entity.SuratTugasPeserta{}, st.Peserta...)
	cp.Dasar = append([]string{}, st.Dasar...)
	cp.UntukItems = append([]string{}, st.UntukItems...)
	cp.ParafHierarki = append([]string{}, st.ParafHierarki...)
	return &cp
}

type fakeSuratTugasRepo struct {
	items      map[int64]*entity.SuratTugas
	nextID     int64
	lastCreate repository.SuratTugasCreateOptions
	lastFilter repository.SuratTugasFilter
	lastExport repository.SuratTugasFilter
	nextNomor  int
	createErr  error
	updateErr  error
	deleteErr  error
	findErr    error
	exportErr  error
	listErr    error
}

func newFakeSuratTugasRepo() *fakeSuratTugasRepo {
	return &fakeSuratTugasRepo{items: map[int64]*entity.SuratTugas{}, nextID: 1, nextNomor: 1000}
}

func (f *fakeSuratTugasRepo) Create(_ context.Context, st *entity.SuratTugas, opts repository.SuratTugasCreateOptions) error {
	f.lastCreate = opts
	if f.createErr != nil {
		return f.createErr
	}
	st.ID = f.nextID
	f.nextID++
	if opts.AutoNomor {
		urut := f.nextNomor
		f.nextNomor++
		st.NomorUrut = &urut
		if opts.FormatNomor != nil {
			n := opts.FormatNomor(urut, st.TahunSurat)
			st.NomorSurat = &n
		}
	}
	if st.CreatedAt.IsZero() {
		st.CreatedAt = time.Date(2026, 10, 2, 8, 0, 0, 0, time.UTC)
	}
	if st.UpdatedAt.IsZero() {
		st.UpdatedAt = st.CreatedAt
	}
	for i := range st.Peserta {
		st.Peserta[i].ID = int64(i + 1)
		st.Peserta[i].SuratTugasID = st.ID
	}
	f.items[st.ID] = cloneSuratTugas(st)
	return nil
}

func (f *fakeSuratTugasRepo) Update(_ context.Context, st *entity.SuratTugas, opts repository.SuratTugasCreateOptions) error {
	f.lastCreate = opts
	if f.updateErr != nil {
		return f.updateErr
	}
	if _, ok := f.items[st.ID]; !ok {
		return pgx.ErrNoRows
	}
	if opts.AutoNomor {
		urut := f.nextNomor
		f.nextNomor++
		st.NomorUrut = &urut
		if opts.FormatNomor != nil {
			n := opts.FormatNomor(urut, st.TahunSurat)
			st.NomorSurat = &n
		}
	}
	st.UpdatedAt = st.CreatedAt.Add(time.Hour)
	f.items[st.ID] = cloneSuratTugas(st)
	return nil
}

func (f *fakeSuratTugasRepo) FindByID(_ context.Context, id int64) (*entity.SuratTugas, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	st, ok := f.items[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	return cloneSuratTugas(st), nil
}

func (f *fakeSuratTugasRepo) FindAll(_ context.Context, filter repository.SuratTugasFilter) ([]*entity.SuratTugas, int, error) {
	f.lastFilter = filter
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	out := make([]*entity.SuratTugas, 0)
	for _, st := range f.items {
		if filter.Tahun != nil && st.TahunSurat != *filter.Tahun {
			continue
		}
		if filter.PegawaiID != nil {
			found := false
			for _, p := range st.Peserta {
				if p.PegawaiID != nil && *p.PegawaiID == *filter.PegawaiID {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, cloneSuratTugas(st))
	}
	return out, len(out), nil
}

func (f *fakeSuratTugasRepo) FindAllForExport(_ context.Context, filter repository.SuratTugasFilter) ([]*entity.SuratTugas, error) {
	f.lastExport = filter
	if f.exportErr != nil {
		return nil, f.exportErr
	}
	out := make([]*entity.SuratTugas, 0, len(f.items))
	for _, st := range f.items {
		out = append(out, cloneSuratTugas(st))
	}
	return out, nil
}

func (f *fakeSuratTugasRepo) SoftDelete(_ context.Context, id int64, _ int) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if _, ok := f.items[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.items, id)
	return nil
}

func (f *fakeSuratTugasRepo) NextNomorUrut(_ context.Context, _ int, _ int) (int, error) {
	return f.nextNomor, nil
}

type fakePegawaiSPT struct {
	repository.PegawaiRepository
	lengkap      map[int]*entity.PegawaiLengkap
	pejabatByKey map[string]int
	satkerRoot   map[int]int64
}

func newFakePegawaiSPT() *fakePegawaiSPT {
	return &fakePegawaiSPT{
		lengkap:      map[int]*entity.PegawaiLengkap{},
		pejabatByKey: map[string]int{},
		satkerRoot:   map[int]int64{},
	}
}

func (f *fakePegawaiSPT) FindPegawaiLengkap(_ context.Context, id int) (*entity.PegawaiLengkap, error) {
	p, ok := f.lengkap[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *p
	return &cp, nil
}

func (f *fakePegawaiSPT) FindPejabatByEselon(_ context.Context, satkerID int64, tingkat int, excludeID int) (*entity.Pegawai, error) {
	key := fmt.Sprintf("%d:%d", satkerID, tingkat)
	id, ok := f.pejabatByKey[key]
	if !ok || id == excludeID {
		return nil, pgx.ErrNoRows
	}
	return &entity.Pegawai{ID: id, Nama: "Pejabat"}, nil
}

func (f *fakePegawaiSPT) FindSatkerHierarchy(_ context.Context, satkerID int64) (int64, int64, int64, error) {
	root := f.satkerRoot[int(satkerID)]
	return satkerID, satkerID + 1, root, nil
}

type fakeInstansiSPT struct {
	instansi *entity.PengaturanInstansi
	logo     []byte
	logoErr  error
}

func (f *fakeInstansiSPT) GetEntity(context.Context) (*entity.PengaturanInstansi, error) {
	cp := *f.instansi
	return &cp, nil
}
func (f *fakeInstansiSPT) ReadLogo(context.Context) ([]byte, error) {
	if f.logoErr != nil {
		return nil, f.logoErr
	}
	return f.logo, nil
}

type fakeConverterSPT struct {
	called   bool
	filename string
	docx     []byte
	err      error
}

func (f *fakeConverterSPT) ConvertDOCXToPDF(_ context.Context, filename string, docx []byte) ([]byte, error) {
	f.called = true
	f.filename = filename
	f.docx = append([]byte{}, docx...)
	if f.err != nil {
		return nil, f.err
	}
	return []byte("%PDF-1.7\n"), nil
}

func sptInstansiContoh() *entity.PengaturanInstansi {
	nomorAwal := 1000
	return &entity.PengaturanInstansi{
		Pemprov:                 "PEMERINTAH KABUPATEN CONTOH",
		Dinas:                   "DINAS PENDIDIKAN CONTOH",
		Alamat:                  "Jalan Pendidikan 1",
		Kota:                    "Contoh",
		KodeKlasifikasiSurat:    "800.1.02",
		KodeInstansiSurat:       "DISPENDIK",
		KodeKlasifikasiSPT:      "000.1.2.3",
		SPTNomorAwal:            &nomorAwal,
		SPTDitetapkanDi:         "Contoh Kota",
		SPTPenandatanganLabel:   "KEPALA DINAS",
		SPTPenandatanganNama:    "Drs. Pejabat Contoh",
		SPTPenandatanganPangkat: "Pembina Utama",
		SPTPenandatanganNIP:     "197001011990031001",
	}
}

func sptPegawaiContoh() (*fakePegawaiSPT, map[int]*entity.PegawaiLengkap) {
	pegawai := newFakePegawaiSPT()
	p1 := &entity.PegawaiLengkap{
		ID: 11, NIP: "199001012020011001", Nama: "Pegawai Pertama", GelarDepan: "", GelarBelakang: "S.Kom",
		JabatanNama: "Penata Layanan Operasional", GolonganPangkat: "Penata Muda", GolonganKodeRuang: "III/a",
		EselonTingkat: 0, SatuanKerjaID: 100,
	}
	p2 := &entity.PegawaiLengkap{
		ID: 12, NIP: "199202022021011002", Nama: "Pegawai Kedua", GelarBelakang: "S.E",
		JabatanNama: "Analis", GolonganPangkat: "Penata", GolonganKodeRuang: "III/c",
		EselonTingkat: 0, SatuanKerjaID: 100,
	}
	kasi := &entity.PegawaiLengkap{ID: 21, NIP: "198001011999031001", Nama: "Kasi", JabatanNama: "Kepala Seksi Pembinaan"}
	kabid := &entity.PegawaiLengkap{ID: 22, NIP: "197501011999031001", Nama: "Kabid", JabatanNama: "Kepala Bidang Pengembangan"}
	pegawai.lengkap = map[int]*entity.PegawaiLengkap{11: p1, 12: p2, 21: kasi, 22: kabid}
	pegawai.pejabatByKey["100:3"] = 21
	pegawai.pejabatByKey["101:2"] = 22
	pegawai.satkerRoot[100] = 300
	return pegawai, pegawai.lengkap
}

func sptRequestContoh() *dto.SuratTugasRequest {
	return &dto.SuratTugasRequest{
		TanggalSurat:   "2026-10-02",
		Perihal:        "Koordinasi Sertifikasi",
		Dasar:          []string{"Dasar pertama", "  Dasar kedua  "},
		Untuk:          "Dalam Rangka Koordinasi",
		TujuanDaerah:   "Surabaya",
		TempatTujuan:   "Dinas Pariwisata Provinsi Jawa Timur",
		TanggalMulai:   "2026-10-08",
		TanggalSelesai: "2026-10-10",
		PengajuNama:    ptrStrService("Kepala Bidang"),
		Peserta:        []dto.SuratTugasPesertaRequest{{PegawaiID: 11}, {PegawaiID: 12}},
	}
}

func TestSuratTugasService_CreateSnapshotDefaultsAndParaf(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	instansi := sptInstansiContoh()
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: instansi})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "admin"}

	req := sptRequestContoh()
	res, err := svc.Create(ctx, req, actor)
	require.NoError(t, err)
	require.True(t, repo.lastCreate.AutoNomor)
	require.Equal(t, "000.1.2.3/1000/DISPENDIK/2026", res.NomorSurat)
	require.Equal(t, 1000, *res.NomorUrut)
	require.Equal(t, "000.1.2.3", res.KodeKlasifikasiSPT)
	require.Equal(t, "2026-10-02", res.TanggalSurat)
	require.Equal(t, []string{"Dasar pertama", "Dasar kedua"}, res.Dasar)
	// Default penandatangan dari Pengaturan Instansi.
	require.Equal(t, "Contoh Kota", res.DitetapkanDi)
	require.Equal(t, "KEPALA DINAS", res.PenandatanganLabel)
	require.Equal(t, "Drs. Pejabat Contoh", res.PenandatanganNama)
	require.Equal(t, "Pembina Utama", res.PenandatanganPangkat)
	require.Equal(t, "197001011990031001", res.PenandatanganNIP)
	// Paraf default dari hierarki peserta pertama (lebih tinggi di atas).
	require.Equal(t, []string{"Kepala Bidang Pengembangan", "Kepala Seksi Pembinaan"}, res.ParafHierarki)
	// Snapshot peserta multi.
	require.Len(t, res.Peserta, 2)
	require.Equal(t, "Pegawai Pertama S.Kom", res.Peserta[0].Nama)
	require.Equal(t, "199001012020011001", res.Peserta[0].NIP)
	require.Equal(t, "Penata Layanan Operasional", res.Peserta[0].Jabatan)
	require.Equal(t, "Penata Muda / III/a", *res.Peserta[0].PangkatGolongan)
	require.Equal(t, 1, res.Peserta[0].Urutan)
	require.Equal(t, "Pegawai Kedua S.E", res.Peserta[1].Nama)
	require.Equal(t, "Kepala Bidang", res.PengajuNama)

	// Ubah master setelah simpan: snapshot dokumen tidak boleh berubah.
	pegawai.lengkap[11].Nama = "Nama Baru Di Master"
	instansi.SPTPenandatanganNama = "Pejabat Baru"
	res2, err := svc.GetByID(ctx, res.ID, actor)
	require.NoError(t, err)
	require.Equal(t, "Pegawai Pertama S.Kom", res2.Peserta[0].Nama)
	require.Equal(t, "Drs. Pejabat Contoh", res2.PenandatanganNama)
	require.Equal(t, "Kepala Bidang", res2.PengajuNama)
}

func TestSuratTugasService_AutoNumberAndKlasifikasiInput(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	instansi := sptInstansiContoh()
	instansi.KodeInstansiSurat = "Dispendik"
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: instansi})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "operator"}

	// Nomor urut selalu otomatis (tidak ada input manual).
	first, err := svc.Create(ctx, sptRequestContoh(), actor)
	require.NoError(t, err)
	require.True(t, repo.lastCreate.AutoNomor)
	require.Equal(t, 1000, repo.lastCreate.NomorAwal)
	require.Equal(t, "000.1.2.3/1000/DISPENDIK/2026", first.NomorSurat)
	require.Equal(t, 1000, *first.NomorUrut)

	// Kode klasifikasi per SPT dapat diinput dan dipakai pada nomor otomatis berikutnya.
	reqKlas := sptRequestContoh()
	reqKlas.KodeKlasifikasiSPT = ptrStrService(" 800.1.2.3 ")
	second, err := svc.Create(ctx, reqKlas, actor)
	require.NoError(t, err)
	require.Equal(t, "800.1.2.3", second.KodeKlasifikasiSPT)
	require.Equal(t, "800.1.2.3/1001/DISPENDIK/2026", second.NomorSurat)
	require.Equal(t, 1001, *second.NomorUrut)

	// Tahun surat input dipakai pada penomoran.
	tahunInput := 2030
	reqTahun := sptRequestContoh()
	reqTahun.TahunSurat = &tahunInput
	resTahun, err := svc.Create(ctx, reqTahun, actor)
	require.NoError(t, err)
	require.Equal(t, 2030, resTahun.TahunSurat)
	require.Equal(t, "000.1.2.3/1002/DISPENDIK/2030", resTahun.NomorSurat)

	// Edit tidak mengubah nomor urut; nomor lengkap dihitung ulang dari klasifikasi/tahun.
	reqEdit := sptRequestContoh()
	reqEdit.KodeKlasifikasiSPT = ptrStrService("900.1")
	reqEdit.Perihal = "Koordinasi Revisi"
	edited, err := svc.Update(ctx, first.ID, reqEdit, actor)
	require.NoError(t, err)
	require.Equal(t, "000.1.2.3/1000/DISPENDIK/2026", first.NomorSurat)
	require.Equal(t, 1000, *edited.NomorUrut)
	require.Equal(t, "900.1/1000/DISPENDIK/2026", edited.NomorSurat)
	require.Equal(t, "900.1", edited.KodeKlasifikasiSPT)
	require.False(t, repo.lastCreate.AutoNomor)

	// Next-nomor tetap memakai klasifikasi default pengaturan instansi.
	next, err := svc.NextNomor(ctx, time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), 0)
	require.NoError(t, err)
	require.Equal(t, 2027, next.Tahun)
	require.Contains(t, next.NomorSurat, "/DISPENDIK/2027")
	nextDenganTahun, err := svc.NextNomor(ctx, time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), 2030)
	require.NoError(t, err)
	require.Equal(t, 2030, nextDenganTahun.Tahun)
	require.Contains(t, nextDenganTahun.NomorSurat, "/DISPENDIK/2030")
}

func TestSuratTugasService_UntukMultiPoin(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "operator"}

	req := sptRequestContoh()
	req.Untuk = ""
	req.UntukItems = []string{"  Koordinasi program  ", "", "Konsultasi pelaksanaan"}
	created, err := svc.Create(ctx, req, actor)
	require.NoError(t, err)
	require.Equal(t, []string{"Koordinasi program", "Konsultasi pelaksanaan"}, created.UntukItems)
	require.Equal(t, "Koordinasi program; Konsultasi pelaksanaan", created.Untuk)

	// Edit mengganti poin.
	reqEdit := sptRequestContoh()
	reqEdit.Untuk = ""
	reqEdit.UntukItems = []string{"Monitoring", "Evaluasi", "Pelaporan"}
	edited, err := svc.Update(ctx, created.ID, reqEdit, actor)
	require.NoError(t, err)
	require.Equal(t, []string{"Monitoring", "Evaluasi", "Pelaporan"}, edited.UntukItems)

	// Payload lama (untuk string) tetap didukung.
	legacy := sptRequestContoh()
	legacy.Untuk = "Uraian lama"
	legacy.UntukItems = nil
	resLegacy, err := svc.Create(ctx, legacy, actor)
	require.NoError(t, err)
	require.Equal(t, []string{"Uraian lama"}, resLegacy.UntukItems)

	// Keduanya kosong ditolak.
	empty := sptRequestContoh()
	empty.Untuk = "   "
	empty.UntukItems = []string{"", "  "}
	_, err = svc.Create(ctx, empty, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	require.Contains(t, err.Error(), "uraian untuk wajib diisi")
}

func TestSuratTugasService_PengajuPegawaiSnapshot(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, lengkap := sptPegawaiContoh()
	lengkap[31] = &entity.PegawaiLengkap{
		ID: 31, NIP: "198501012010011001", Nama: "Kepala Bidang",
		GelarBelakang: "S.E", JabatanNama: "Kepala Bidang Pemasaran Pariwisata",
	}
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "operator"}

	req := sptRequestContoh()
	req.PengajuPegawaiID = ptrIntService(31)
	req.PengajuNama = nil
	res, err := svc.Create(ctx, req, actor)
	require.NoError(t, err)
	require.NotNil(t, res.PengajuPegawaiID)
	require.Equal(t, 31, *res.PengajuPegawaiID)
	require.Equal(t, "Kepala Bidang S.E", res.PengajuNama)
	require.Equal(t, "198501012010011001", res.PengajuNIP)

	reqInvalid := sptRequestContoh()
	reqInvalid.PengajuPegawaiID = ptrIntService(999)
	_, err = svc.Create(ctx, reqInvalid, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
}

func TestSuratTugasService_OverridePenandatanganParafDanPreserveOnEdit(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	instansi := sptInstansiContoh()
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: instansi})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "operator"}

	req := sptRequestContoh()
	req.PenandatanganLabel = ptrStrService("Plt. KEPALA DINAS")
	req.PenandatanganNama = ptrStrService("Pejabat Override")
	req.PenandatanganPangkat = nil
	req.PenandatanganNIP = ptrStrService("123")
	req.DitetapkanDi = ptrStrService("Kota Lain")
	req.ParafHierarki = &[]string{"Jabatan Manual Satu", "  ", "Jabatan Manual Dua"}
	res, err := svc.Create(ctx, req, actor)
	require.NoError(t, err)
	require.Equal(t, "Plt. KEPALA DINAS", res.PenandatanganLabel)
	require.Equal(t, "Pejabat Override", res.PenandatanganNama)
	require.Equal(t, "Pembina Utama", res.PenandatanganPangkat)
	require.Equal(t, "Kota Lain", res.DitetapkanDi)
	require.Equal(t, []string{"Jabatan Manual Satu", "Jabatan Manual Dua"}, res.ParafHierarki)

	// Override eksplisit string kosong harus dihormati (mis. pangkat dikosongkan).
	reqClear := sptRequestContoh()
	reqClear.PenandatanganPangkat = ptrStrService("")
	resClear, err := svc.Create(ctx, reqClear, actor)
	require.NoError(t, err)
	require.Empty(t, resClear.PenandatanganPangkat)

	// Perubahan pengaturan setelah simpan tidak mengubah snapshot saat edit tanpa override.
	instansi.SPTPenandatanganNama = "Pejabat Baru"
	instansi.SPTPenandatanganNIP = "199999999999999999"
	reqEdit := sptRequestContoh()
	reqEdit.Perihal = "Revisi Perihal"
	reqEdit.PenandatanganLabel = nil
	reqEdit.PenandatanganNama = nil
	reqEdit.PenandatanganNIP = nil
	reqEdit.PenandatanganPangkat = nil
	reqEdit.DitetapkanDi = nil
	reqEdit.ParafHierarki = nil
	edited, err := svc.Update(ctx, res.ID, reqEdit, actor)
	require.NoError(t, err)
	require.Equal(t, "Pejabat Override", edited.PenandatanganNama)
	require.Equal(t, "123", edited.PenandatanganNIP)
	require.Equal(t, "Kota Lain", edited.DitetapkanDi)
	require.Equal(t, []string{"Jabatan Manual Satu", "Jabatan Manual Dua"}, edited.ParafHierarki)
	require.Equal(t, "Revisi Perihal", edited.Perihal)
}

func TestSuratTugasService_ValidationAndConflictMapping(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "admin"}

	req := sptRequestContoh()
	req.TanggalMulai = "2026-10-10"
	req.TanggalSelesai = "2026-10-08"
	_, err := svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	// tanggal_surat boleh lebih awal dari tanggal_mulai.
	req = sptRequestContoh()
	req.TanggalSurat = "2026-09-30"
	req.TanggalMulai = "2026-10-02"
	req.TanggalSelesai = "2026-10-02"
	_, err = svc.Create(ctx, req, actor)
	require.NoError(t, err)

	req = sptRequestContoh()
	req.Peserta = []dto.SuratTugasPesertaRequest{{PegawaiID: 11}, {PegawaiID: 11}}
	_, err = svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	req = sptRequestContoh()
	req.Peserta = nil
	_, err = svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	req = sptRequestContoh()
	req.Peserta = []dto.SuratTugasPesertaRequest{{PegawaiID: 999}}
	_, err = svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	req = sptRequestContoh()
	req.Dasar = []string{string(make([]byte, 2001))}
	_, err = svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	req = sptRequestContoh()
	repo.createErr = &pgconn.PgError{Code: "23505"}
	_, err = svc.Create(ctx, req, actor)
	require.ErrorIs(t, err, apperror.ErrDuplicateData)
}

func TestSuratTugasService_RBACAccessAndExportFilter(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	ctx := context.Background()
	admin := SuratTugasActor{UserID: 1, Role: "admin"}

	req := sptRequestContoh()
	req.Peserta = []dto.SuratTugasPesertaRequest{{PegawaiID: 11}}
	created, err := svc.Create(ctx, req, admin)
	require.NoError(t, err)

	pegawaiSendiri := SuratTugasActor{UserID: 2, PegawaiID: 11, Role: "pegawai"}
	pegawaiLain := SuratTugasActor{UserID: 3, PegawaiID: 12, Role: "pegawai"}

	_, err = svc.GetByID(ctx, created.ID, pegawaiSendiri)
	require.NoError(t, err)
	_, err = svc.GetByID(ctx, created.ID, pegawaiLain)
	require.ErrorIs(t, err, apperror.ErrForbidden)

	_, _, err = svc.Cetak(ctx, created.ID, "docx", pegawaiSendiri)
	require.NoError(t, err)
	_, _, err = svc.Cetak(ctx, created.ID, "docx", pegawaiLain)
	require.ErrorIs(t, err, apperror.ErrForbidden)

	// List selalu di-scope ke pegawai terkait untuk role pegawai.
	_, err = svc.List(ctx, repository.SuratTugasFilter{}, 1, 10, pegawaiSendiri)
	require.NoError(t, err)
	require.NotNil(t, repo.lastFilter.PegawaiID)
	require.Equal(t, 11, *repo.lastFilter.PegawaiID)

	_, err = svc.List(ctx, repository.SuratTugasFilter{}, 1, 10, pegawaiLain)
	require.NoError(t, err)
	require.Equal(t, 12, *repo.lastFilter.PegawaiID)

	// Semua mutasi ditolak untuk pegawai.
	_, err = svc.Create(ctx, req, pegawaiSendiri)
	require.ErrorIs(t, err, apperror.ErrForbidden)
	_, err = svc.Update(ctx, created.ID, req, pegawaiSendiri)
	require.ErrorIs(t, err, apperror.ErrForbidden)
	err = svc.Delete(ctx, created.ID, pegawaiSendiri)
	require.ErrorIs(t, err, apperror.ErrForbidden)
	_, err = svc.NextNomor(ctx, time.Now(), 0)
	require.NoError(t, err) // NextNomor tidak menerima actor; dijaga di handler.

	// Export role pegawai juga dibatasi peserta.
	_, _, err = svc.Export(ctx, repository.SuratTugasFilter{Tahun: ptrIntService(2026)}, pegawaiSendiri)
	require.NoError(t, err)
	require.NotNil(t, repo.lastExport.PegawaiID)
	require.Equal(t, 11, *repo.lastExport.PegawaiID)
	require.NotNil(t, repo.lastExport.Tahun)
	require.Equal(t, 2026, *repo.lastExport.Tahun)

	// Pegawai tanpa relasi pegawai_id ditolak.
	_, err = svc.List(ctx, repository.SuratTugasFilter{}, 1, 10, SuratTugasActor{UserID: 4, Role: "pegawai"})
	require.ErrorIs(t, err, apperror.ErrForbidden)
}

func ptrIntService(v int) *int       { return &v }
func ptrStrService(v string) *string { return &v }

func TestSuratTugasService_CetakWordDanPDF(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	conv := &fakeConverterSPT{}
	svc := NewSuratTugasService(
		repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh(), logoErr: apperror.ErrNotFound},
		WithSuratTugasConverter(conv),
	)
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "admin"}
	created, err := svc.Create(ctx, sptRequestContoh(), actor)
	require.NoError(t, err)

	docx, filename, err := svc.Cetak(ctx, created.ID, "docx", actor)
	require.NoError(t, err)
	require.Equal(t, "surat_perintah_tugas_1000.docx", filename)
	zr, err := zip.NewReader(bytes.NewReader(docx.Bytes()), int64(docx.Len()))
	require.NoError(t, err)
	var xml string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			xml = string(b)
		}
	}
	require.Contains(t, xml, "DINAS PENDIDIKAN CONTOH")
	require.Contains(t, xml, "SURAT PERINTAH TUGAS")
	require.NotContains(t, xml, "KALIMANTAN SELATAN")
	require.NotContains(t, xml, "<w:drawing", "logo kosong tidak boleh fallback ke logo hardcode")

	pdf, pdfName, err := svc.Cetak(ctx, created.ID, "pdf", actor)
	require.NoError(t, err)
	require.True(t, conv.called)
	require.Equal(t, "surat_perintah_tugas_1000.docx", conv.filename)
	require.NotEmpty(t, conv.docx)
	require.Equal(t, "surat_perintah_tugas_1000.pdf", pdfName)
	require.Equal(t, "%PDF-1.7\n", pdf.String())

	conv.err = errors.New("gotenberg down")
	_, _, err = svc.Cetak(ctx, created.ID, "pdf", actor)
	require.ErrorIs(t, err, apperror.ErrServiceUnavailable)

	_, _, err = svc.Cetak(ctx, created.ID, "html", actor)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)

	svcNoConv := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	_, _, err = svcNoConv.Cetak(ctx, created.ID, "pdf", actor)
	require.ErrorIs(t, err, apperror.ErrServiceUnavailable)
}

func TestSuratTugasService_ExportExcel(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	pegawai.lengkap[11].NamaPanggilan = "Pertama"
	pegawai.lengkap[11].SatuanKerjaAlias = "PKA"
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "admin"}
	created, err := svc.Create(ctx, sptRequestContoh(), actor)
	require.NoError(t, err)
	require.NotZero(t, created.ID)

	pengajuID := 11
	pengajuLama := "Pengaju Lama"
	repo.items[99] = &entity.SuratTugas{
		ID:               99,
		TanggalSurat:     time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		Perihal:          "Rapat dengan nama panggilan",
		PengajuPegawaiID: &pengajuID,
		PengajuNama:      &pengajuLama,
		Peserta: []entity.SuratTugasPeserta{
			{
				ID:            1,
				Nama:          "Kiki Wulandari, S.Kom",
				NamaPanggilan: "Kiki",
				NIP:           "199001012020011001",
			},
			{
				ID:   2,
				Nama: "Tanpa Panggilan",
				NIP:  "199001012020011002",
			},
		},
	}

	f, filename, err := svc.Export(ctx, repository.SuratTugasFilter{}, actor)
	require.NoError(t, err)
	require.Equal(t, "SPT_semua.xlsx", filename)
	require.NotNil(t, f)
	require.Len(t, f.GetSheetList(), 12)
	rows, err := f.GetRows("Oktober")
	require.NoError(t, err)
	var pesertaValues, keteranganValues []string
	for _, row := range rows[3:] {
		if len(row) >= 7 {
			pesertaValues = append(pesertaValues, row[5])
			keteranganValues = append(keteranganValues, row[6])
		}
	}
	require.Contains(t, pesertaValues, "1. Kiki\n2. Tanpa Panggilan")
	require.NotContains(t, pesertaValues, "1. Kiki Wulandari, S.Kom\n2. Tanpa Panggilan")
	require.Contains(t, keteranganValues, "Pertama (PKA)")
	require.NotContains(t, keteranganValues, "Pengaju Lama")
	_ = f.Close()
}

var _ repository.SuratTugasRepository = (*fakeSuratTugasRepo)(nil)
var _ repository.PegawaiRepository = (*fakePegawaiSPT)(nil)
var _ InstansiProvider = (*fakeInstansiSPT)(nil)

func TestSuratTugasService_ParafMempertahankanPesertaPengajuDanMengecualikanPenandatangan(t *testing.T) {
	repo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	kabid := &entity.PegawaiLengkap{
		ID: 13, NIP: "197508222010011005", Nama: "Ahmadin, SE",
		JabatanNama:   "Kepala Bidang Pemasaran Pariwisata",
		EselonTingkat: 2, SatuanKerjaID: 200,
	}
	kepalaDinas := &entity.PegawaiLengkap{
		ID: 23, NIP: "196812251998031004", Nama: "Iwan Fitriady, S.H., M.H",
		JabatanNama: "Kepala Dinas Pariwisata",
	}
	pegawai.lengkap[13] = kabid
	pegawai.lengkap[23] = kepalaDinas
	pegawai.pejabatByKey["300:1"] = 23
	pegawai.satkerRoot[200] = 300

	instansi := sptInstansiContoh()
	instansi.SPTPenandatanganNIP = "196812251998031004"
	instansi.SPTPenandatanganNama = "Iwan Fitriady, S.H., M.H"
	svc := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: instansi})
	ctx := context.Background()
	actor := SuratTugasActor{UserID: 1, Role: "operator"}

	req := sptRequestContoh()
	req.Peserta = []dto.SuratTugasPesertaRequest{{PegawaiID: 13}}
	res, err := svc.Create(ctx, req, actor)
	require.NoError(t, err)
	require.Equal(t, []string{"Kepala Bidang Pemasaran Pariwisata"}, res.ParafHierarki,
		"jabatan peserta yang merupakan unit pengaju harus dipertahankan, penandatangan tidak diduplikasi")
	defaults, err := svc.Defaults(ctx, 13)
	require.NoError(t, err)
	require.Equal(t, []string{"Kepala Bidang Pemasaran Pariwisata"}, defaults.ParafHierarki)

	// Jika pejabat dinas bukan penandatangan, hierarki atasan tetap masuk di atas unit pengaju.
	instansiLain := sptInstansiContoh()
	instansiLain.SPTPenandatanganNIP = "199999999999999999"
	instansiLain.SPTPenandatanganNama = "Pejabat Lain"
	svcLain := NewSuratTugasService(repo, pegawai, &fakeInstansiSPT{instansi: instansiLain})
	resLain, err := svcLain.Create(ctx, req, actor)
	require.NoError(t, err)
	require.Equal(t, []string{"Kepala Dinas Pariwisata", "Kepala Bidang Pemasaran Pariwisata"}, resLain.ParafHierarki)

	// Override manual tetap bekerja.
	manual := []string{"Pejabat Manual Satu", "Pejabat Manual Dua"}
	reqManual := *req
	reqManual.ParafHierarki = &manual
	resManual, err := svc.Create(ctx, &reqManual, actor)
	require.NoError(t, err)
	require.Equal(t, manual, resManual.ParafHierarki)
}
