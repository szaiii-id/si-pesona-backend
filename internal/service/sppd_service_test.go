package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/stretchr/testify/require"
)

type fakeSppdRepo struct {
	items         map[int64]*entity.Sppd
	created       []*entity.Sppd
	exportRows    []*entity.Sppd
	nextID        int64
	createErr     error
	cutiOverlapID map[int]bool
}

func newFakeSppdRepo() *fakeSppdRepo {
	return &fakeSppdRepo{items: map[int64]*entity.Sppd{}, nextID: 1, cutiOverlapID: map[int]bool{}}
}

func (f *fakeSppdRepo) Create(_ context.Context, sp *entity.Sppd) error {
	if f.createErr != nil {
		return f.createErr
	}
	sp.ID = f.nextID
	f.nextID++
	if sp.NomorUrut == nil {
		u := int(sp.ID)
		sp.NomorUrut = &u
	}
	if sp.NomorLengkap == "" {
		sp.NomorLengkap = "800.1/1/DIS/2026"
	}
	f.items[sp.ID] = sp
	return nil
}
func (f *fakeSppdRepo) CreateBatch(_ context.Context, items []*entity.Sppd) error {
	if f.createErr != nil {
		return f.createErr
	}
	for _, sp := range items {
		sp.ID = f.nextID
		f.nextID++
		if sp.NomorUrut == nil {
			u := int(sp.ID)
			sp.NomorUrut = &u
		}
		if sp.NomorLengkap == "" {
			sp.NomorLengkap = "800.1/1/DIS/2026"
		}
		f.items[sp.ID] = sp
		f.created = append(f.created, sp)
	}
	return nil
}
func (f *fakeSppdRepo) Update(_ context.Context, sp *entity.Sppd) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.items[sp.ID] = sp
	return nil
}
func (f *fakeSppdRepo) FindByID(_ context.Context, id int64) (*entity.Sppd, error) {
	sp, ok := f.items[id]
	if !ok {
		return nil, repository.ErrSppdState
	}
	cp := *sp
	return &cp, nil
}
func (f *fakeSppdRepo) FindAll(_ context.Context, _ repository.SppdFilter) ([]*entity.Sppd, int, error) {
	out := make([]*entity.Sppd, 0, len(f.items))
	for _, sp := range f.items {
		out = append(out, sp)
	}
	return out, len(out), nil
}
func (f *fakeSppdRepo) FindAllForExport(_ context.Context, _ repository.SppdFilter) ([]*entity.Sppd, error) {
	return f.exportRows, nil
}
func (f *fakeSppdRepo) SoftDelete(_ context.Context, _ int64, _ int) error { return nil }
func (f *fakeSppdRepo) Publish(_ context.Context, id int64, _ int) error {
	if sp, ok := f.items[id]; ok {
		sp.Status = "terbit"
	}
	return nil
}
func (f *fakeSppdRepo) Finish(_ context.Context, id int64, _ int) error {
	if sp, ok := f.items[id]; ok {
		sp.Status = "selesai"
	}
	return nil
}
func (f *fakeSppdRepo) Cancel(_ context.Context, id int64, _ string, _ int) error {
	if sp, ok := f.items[id]; ok {
		sp.Status = "batal"
	}
	return nil
}
func (f *fakeSppdRepo) HasActiveSppdForSptPegawai(context.Context, int64, int) (bool, error) {
	return false, nil
}
func (f *fakeSppdRepo) HasActiveCutiOverlap(_ context.Context, pegawaiID int, _, _ time.Time) (bool, error) {
	return f.cutiOverlapID[pegawaiID], nil
}

func TestSppdService_GenerateFromSptUrutanDanWarningsNonBlocking(t *testing.T) {
	ctx := context.Background()
	sppdRepo := newFakeSppdRepo()
	sppdRepo.cutiOverlapID[12] = true

	sptRepo := newFakeSuratTugasRepo()
	pid11, pid12 := 11, 12
	sptRepo.items[99] = &entity.SuratTugas{
		ID:             99,
		Status:         "terbit",
		TahunSurat:     2026,
		TanggalSurat:   time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC),
		Perihal:        "Koordinasi Sertifikasi",
		TujuanDaerah:   "Surabaya",
		TempatTujuan:   "Dinas Pariwisata Provinsi Jawa Timur",
		DitetapkanDi:   "Contoh Kota",
		TanggalMulai:   time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC),
		TanggalSelesai: time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC),
		Peserta: []entity.SuratTugasPeserta{
			{ID: 1, PegawaiID: &pid11, Nama: "Pegawai Pertama", Urutan: 2},
			{ID: 2, PegawaiID: &pid12, Nama: "Pegawai Kedua", Urutan: 1},
		},
	}
	pegawai, _ := sptPegawaiContoh()
	svc := NewSppdService(sppdRepo, sptRepo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	actor := SppdActor{UserID: 1, Role: "operator"}

	res, err := svc.GenerateFromSpt(ctx, 99, &dto.GenerateSppdFromSptRequest{
		PegawaiIDs:         []int{11, 12},
		TanggalDikeluarkan: "2026-10-09",
		AlatAngkut:         "Pesawat Udara",
		PembebananSKPD:     "Dinas Pendidikan",
	}, actor)
	require.NoError(t, err)
	require.Len(t, res.Data, 2)
	require.Len(t, sppdRepo.created, 2)

	require.Equal(t, 12, sppdRepo.created[0].PegawaiID)
	require.Equal(t, 11, sppdRepo.created[1].PegawaiID)
	require.NotNil(t, sppdRepo.created[0].SuratTugasID)
	require.Equal(t, int64(99), *sppdRepo.created[0].SuratTugasID)
	require.Equal(t, "Pegawai Kedua S.E", sppdRepo.created[0].PegawaiNama)
	require.Equal(t, "Pesawat Udara", sppdRepo.created[0].AlatAngkut)
	require.Equal(t, "Koordinasi Sertifikasi", sppdRepo.created[0].Perihal)
	require.Equal(t, "Surabaya", sppdRepo.created[0].LokasiTujuanLengkap)

	// Warnings non-blocking: cuti overlap pada pegawai 12 dan tanggal dikeluarkan setelah berangkat.
	require.NotEmpty(t, res.Data[0].Warnings)
	require.Contains(t, joinWarnings(res.Data[0].Warnings), "cuti")
	require.Contains(t, joinWarnings(res.Data[1].Warnings), "tanggal berangkat")
	require.NotEmpty(t, res.Warnings)
	require.Contains(t, joinWarnings(res.Warnings), "cuti")
	require.Equal(t, "draft", res.Data[0].Status)
}

func TestSppdService_ErrorMappingDanRBAC(t *testing.T) {
	require.ErrorIs(t, mapSppdError(repository.ErrSppdDuplikatAktif), apperror.ErrDuplicateData)
	require.ErrorIs(t, mapSppdError(repository.ErrSppdJadwalBentrok), apperror.ErrDuplicateData)
	require.ErrorIs(t, mapSppdError(repository.ErrSppdState), apperror.ErrDuplicateData)
	require.ErrorIs(t, mapSppdError(repository.ErrSppdTahunTerkunci), apperror.ErrInvalidInput)

	ctx := context.Background()
	sppdRepo := newFakeSppdRepo()
	sptRepo := newFakeSuratTugasRepo()
	pegawai, _ := sptPegawaiContoh()
	svc := NewSppdService(sppdRepo, sptRepo, pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})

	pegawaiActor := SppdActor{UserID: 2, PegawaiID: 11, Role: "pegawai"}
	pimpinanActor := SppdActor{UserID: 3, Role: "pimpinan"}
	adminActor := SppdActor{UserID: 1, Role: "admin"}

	_, err := svc.List(ctx, repository.SppdFilter{}, 1, 10, pegawaiActor)
	require.NoError(t, err)
	_, err = svc.List(ctx, repository.SppdFilter{}, 1, 10, pimpinanActor)
	require.NoError(t, err)
	_, err = svc.GetByID(ctx, 999, pimpinanActor)
	require.Error(t, err)

	req := &dto.SppdRequest{
		PegawaiID:          11,
		TanggalDikeluarkan: "2026-10-02",
		TanggalBerangkat:   "2026-10-08",
		TanggalKembali:     "2026-10-10",
	}
	_, err = svc.Create(ctx, req, pimpinanActor)
	require.ErrorIs(t, err, apperror.ErrForbidden)
	_, err = svc.Create(ctx, req, pegawaiActor)
	require.NoError(t, err)

	created, err := svc.Create(ctx, req, adminActor)
	require.NoError(t, err)
	require.Equal(t, 3, created.LamaHari)
	require.Equal(t, "NIP", created.PegawaiLabelIdentitas)
	require.NotNil(t, created.PegawaiPangkatGolongan)
	require.Contains(t, *created.PegawaiPangkatGolongan, "III/a")
	require.NotContains(t, *created.PegawaiPangkatGolongan, "  /")
	require.ErrorIs(t, svc.Delete(ctx, created.ID, pimpinanActor), apperror.ErrForbidden)
	_, err = svc.Publish(ctx, created.ID, nil, pimpinanActor)
	require.ErrorIs(t, err, apperror.ErrForbidden)
}

func joinWarnings(values []string) string {
	out := ""
	for _, v := range values {
		out += v + " | "
	}
	return out
}

func TestSppdService_ExportExcelNamaPanggilanDanKeterangan(t *testing.T) {
	ctx := context.Background()
	repo := newFakeSppdRepo()
	pegawai, _ := sptPegawaiContoh()
	pegawai.lengkap[11] = &entity.PegawaiLengkap{
		ID: 11, NIP: "198911282025212111", Nama: "Kiki Wulandari, S.Kom",
		NamaPanggilan: "Kiki", SatuanKerjaAlias: "UMPEG",
	}
	pegawai.lengkap[12] = &entity.PegawaiLengkap{
		ID: 12, NIP: "197608131999032004", Nama: "Dr. Tanwiriah, S.Kep, Ns, M.M.Kes",
		NamaPanggilan: "Tanwiriah", SatuanKerjaAlias: "SEK",
	}
	nomor := 7
	pengajuID := 12
	repo.exportRows = []*entity.Sppd{
		{
			ID:                 1,
			PegawaiID:          11,
			PegawaiNama:        "Kiki Wulandari, S.Kom",
			PengajuPegawaiID:   &pengajuID,
			PengajuNama:        "Dr. Tanwiriah, S.Kep, Ns, M.M.Kes",
			NomorUrut:          &nomor,
			NomorLengkap:       "800.1.11.4/7/DISPAR/2027",
			TahunSurat:         2027,
			TanggalDikeluarkan: time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC),
			Perihal:            "Koordinasi Data Pariwisata",
			TempatTujuan:       "Banjarbaru",
			TanggalBerangkat:   time.Date(2027, 1, 7, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2027, 1, 8, 0, 0, 0, 0, time.UTC),
			KeteranganLain:     "teks lama harus diganti",
			Status:             "terbit",
		},
		{
			ID:                 2,
			PegawaiID:          999,
			PegawaiNama:        "Fallback Asli",
			NomorUrut:          &nomor,
			NomorLengkap:       "800.1.11.4/8/DISPAR/2027",
			TahunSurat:         2027,
			TanggalDikeluarkan: time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC),
			Perihal:            "Fallback Tanpa Panggilan",
			TempatTujuan:       "Banjarmasin",
			TanggalBerangkat:   time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC),
			TanggalKembali:     time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC),
			PengajuNama:        "Pengaju Fallback",
			Status:             "terbit",
		},
	}
	svc := NewSppdService(repo, nil, pegawai, nil)
	f, filename, err := svc.Export(ctx, 2027, true, SppdActor{UserID: 1, Role: "admin"})
	require.NoError(t, err)
	require.Equal(t, "SPPD_2027.xlsx", filename)
	require.NotNil(t, f)
	rows, err := f.GetRows("Januari")
	require.NoError(t, err)
	byPerihal := map[string][]string{}
	for _, row := range rows {
		if len(row) >= 7 {
			byPerihal[row[2]] = row
		}
	}
	require.Equal(t, []string{
		"05/01/2027", "0007", "Koordinasi Data Pariwisata", "Banjarbaru",
		"7-8 Januari 2027", "Kiki", "Tanwiriah (SEK)",
	}, byPerihal["Koordinasi Data Pariwisata"])
	require.NotContains(t, strings.Join(byPerihal["Koordinasi Data Pariwisata"], "|"), "teks lama")
	require.Equal(t, "Fallback Asli", byPerihal["Fallback Tanpa Panggilan"][5])
	require.Equal(t, "Pengaju Fallback", byPerihal["Fallback Tanpa Panggilan"][6])
	_ = f.Close()
}

func TestSppdService_DokumenLembarDanNamaFile(t *testing.T) {
	ctx := context.Background()
	repo := newFakeSppdRepo()
	nomor := 7
	repo.items[1] = &entity.Sppd{
		ID: 1, NomorUrut: &nomor, TahunSurat: 2026,
		TanggalDikeluarkan: time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
		TanggalBerangkat:   time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
		TanggalKembali:     time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC),
		TempatBerangkat:    "Banjarbaru", TempatTujuan: "Jakarta",
		PegawaiNama: "Budi", PegawaiLabelIdentitas: "NIP",
		PegawaiNomorIdentitas: "199001012020011001",
		PALabel:               "Pengguna Anggaran",
		PenandatanganLabel:    "Pengguna Anggaran",
		PenandatanganNama:     "Pejabat Anggaran",
		PenandatanganNIP:      "197001011990031001",
		Pengikut:              []entity.SppdPengikut{},
	}
	conv := &fakeConverterSPT{}
	svc := NewSppdService(repo, nil, nil, &fakeInstansiSPT{instansi: sptInstansiContoh()}, WithSppdConverter(conv))
	admin := SppdActor{UserID: 1, Role: "admin"}
	pegawai := SppdActor{UserID: 2, Role: "pegawai"}

	cases := []struct {
		lembar   string
		wantFile string
	}{
		{"", "sppd_0007.docx"},
		{"1", "sppd_0007.docx"},
		{"2", "sppd_0007-lembar-2.docx"},
		{"all", "sppd_0007-lengkap.docx"},
	}
	for _, tc := range cases {
		buf, filename, err := svc.Dokumen(ctx, 1, "docx", tc.lembar, admin)
		require.NoError(t, err)
		require.NotEmpty(t, buf.Bytes())
		require.Equal(t, tc.wantFile, filename)
	}

	buf, filename, err := svc.Dokumen(ctx, 1, "pdf", "all", admin)
	require.NoError(t, err)
	require.Equal(t, "sppd_0007-lengkap.pdf", filename)
	require.Contains(t, buf.String(), "%PDF")
	require.True(t, conv.called)
	require.Equal(t, "sppd_0007-lengkap.docx", conv.filename)

	_, _, err = svc.Dokumen(ctx, 1, "pdf", "foo", admin)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	_, _, err = svc.Dokumen(ctx, 1, "docx", "2", pegawai)
	require.ErrorIs(t, err, apperror.ErrForbidden)
}

func TestSppdService_UpdatePascaTerbitMengunciKodeKlasifikasi(t *testing.T) {
	ctx := context.Background()
	repo := newFakeSppdRepo()
	tgl, _ := parseTanggalWajib("2026-10-02", "tanggal_dikeluarkan")
	repo.items[1] = &entity.Sppd{
		ID:                 1,
		PegawaiID:          11,
		Status:             "terbit",
		TahunSurat:         2026,
		TanggalDikeluarkan: tgl,
		TanggalBerangkat:   tgl.AddDate(0, 0, 6),
		TanggalKembali:     tgl.AddDate(0, 0, 8),
		KodeKlasifikasi:    "800",
		NomorLengkap:       "800/0001/DIS/2026",
		Perihal:            "Lama",
	}
	pegawai, _ := sptPegawaiContoh()
	svc := NewSppdService(repo, newFakeSuratTugasRepo(), pegawai, &fakeInstansiSPT{instansi: sptInstansiContoh()})
	actor := SppdActor{UserID: 1, Role: "admin"}
	req := &dto.SppdRequest{
		PegawaiID:          11,
		KodeKlasifikasi:    "999",
		TanggalDikeluarkan: "2026-10-02",
		TanggalBerangkat:   "2026-10-08",
		TanggalKembali:     "2026-10-10",
	}
	_, err := svc.Update(ctx, 1, req, actor)
	require.Error(t, err)
	require.Contains(t, err.Error(), "kode klasifikasi terkunci")

	req.KodeKlasifikasi = "800"
	req.Perihal = "Perbaikan typo"
	updated, err := svc.Update(ctx, 1, req, actor)
	require.NoError(t, err)
	require.Equal(t, "800/0001/DIS/2026", updated.NomorLengkap)
	require.Equal(t, "Perbaikan typo", updated.Perihal)
}
