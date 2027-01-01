package service

import (
	"context"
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
	return nil, nil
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
	require.ErrorIs(t, err, apperror.ErrForbidden)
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
	require.ErrorIs(t, err, apperror.ErrForbidden)

	created, err := svc.Create(ctx, req, adminActor)
	require.NoError(t, err)
	require.Equal(t, 3, created.LamaHari)
	require.Equal(t, "NIP", created.PegawaiLabelIdentitas)
	require.NotNil(t, created.PegawaiPangkatGolongan)
	require.Contains(t, *created.PegawaiPangkatGolongan, "III/a")
	require.NotContains(t, *created.PegawaiPangkatGolongan, "  /")
	require.ErrorIs(t, svc.Delete(ctx, created.ID, pimpinanActor), apperror.ErrForbidden)
	_, err = svc.Publish(ctx, created.ID, pimpinanActor)
	require.ErrorIs(t, err, apperror.ErrForbidden)
}

func joinWarnings(values []string) string {
	out := ""
	for _, v := range values {
		out += v + " | "
	}
	return out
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
		{"", "sppd_7.docx"},
		{"1", "sppd_7.docx"},
		{"2", "sppd_7-lembar-2.docx"},
		{"all", "sppd_7-lengkap.docx"},
	}
	for _, tc := range cases {
		buf, filename, err := svc.Dokumen(ctx, 1, "docx", tc.lembar, admin)
		require.NoError(t, err)
		require.NotEmpty(t, buf.Bytes())
		require.Equal(t, tc.wantFile, filename)
	}

	buf, filename, err := svc.Dokumen(ctx, 1, "pdf", "all", admin)
	require.NoError(t, err)
	require.Equal(t, "sppd_7-lengkap.pdf", filename)
	require.Contains(t, buf.String(), "%PDF")
	require.True(t, conv.called)
	require.Equal(t, "sppd_7-lengkap.docx", conv.filename)

	_, _, err = svc.Dokumen(ctx, 1, "pdf", "foo", admin)
	require.ErrorIs(t, err, apperror.ErrInvalidInput)
	_, _, err = svc.Dokumen(ctx, 1, "docx", "2", pegawai)
	require.ErrorIs(t, err, apperror.ErrForbidden)
}
