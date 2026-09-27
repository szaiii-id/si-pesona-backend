package service_test

import (
	"bytes"
	"context"
	"testing"

	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// ==========================================
// HELPER — buat Excel di memory untuk test
// ==========================================
func buildTestExcel(t *testing.T, rows [][]string) *bytes.Buffer {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)

	// Header
	for colIdx, h := range []string{
		"nip", "nama", "gelar_depan", "gelar_belakang", "nama_panggilan",
		"status_pegawai", "pendidikan_akhir", "golongan",
		"tmt_golongan", "nomor_sk_golongan", "jabatan", "satuan_kerja",
		"tmt_jabatan", "nomor_sk_jabatan",
	} {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	// Data
	for rowIdx, row := range rows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}

	buf, _ := f.WriteToBuffer()
	return buf
}

// ==========================================
// HELPER — setup mock referensi standar
// ==========================================
func setupMockReferensi(
	ctx context.Context,
	mockStatusRepo *MockStatusPegawaiRepoForExport,
	mockGolonganRepo *MockGolonganRepoForExport,
	mockJabatanRepo *MockJabatanRepoForExport,
	mockSatkerRepo *MockSatkerRepoForExport,
) {
	mockStatusRepo.On("FindAll", ctx).Return([]*entity.StatusPegawai{
		{ID: 1, NamaStatus: "Aktif"},
	}, nil)

	mockGolonganRepo.On("FindAll", ctx).Return([]*entity.Golongan{
		{ID: 1, KodeRuang: "III/a", Kategori: "PNS"},
	}, nil)

	mockJabatanRepo.On("FindAll", ctx).Return([]*entity.Jabatan{
		{ID: 1, NamaJabatan: "Kepala Dinas"},
	}, nil)

	mockSatkerRepo.On("FindAll", ctx).Return([]*entity.SatuanKerja{
		{ID: 1, NamaSatuanKerja: "Dinas Pariwisata"},
	}, nil)
}

// ==========================================
// TEST — Preview
// ==========================================
func TestPegawaiImportService_Preview(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path — 2 baris valid", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
			{"199001012020011002", "Ani", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 2, resp.Inserted)
		assert.Equal(t, 0, resp.Skipped)
		assert.Empty(t, resp.Errors)
	})

	t.Run("Happy Path — skip NIP yang sudah ada", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)

		// NIP sudah ada di DB
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{
			"199001012020011001": true,
		}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Total)
		assert.Equal(t, 0, resp.Inserted)
		assert.Equal(t, 1, resp.Skipped)
	})

	t.Run("Negative Path — NIP kosong", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "NIP")
	})

	t.Run("Negative Path — NIP non-numerik", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"ABCDE12345", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "angka")
	})

	t.Run("Negative Path — Nama kosong", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Nama")
	})

	t.Run("Negative Path — Status Pegawai tidak ditemukan", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		// Excel pakai status "Pensiun" — tidak ada di DB (hanya "Aktif")
		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Pensiun", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Status Pegawai tidak ditemukan")
	})

	t.Run("Negative Path — Golongan tidak ditemukan", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		// Excel pakai golongan "IX/z" — tidak ada di DB (hanya "III/a")
		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "IX/z",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Golongan tidak ditemukan")
	})

	t.Run("Negative Path — Jabatan tidak ditemukan", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Jabatan Tidak Ada", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Jabatan tidak ditemukan")
	})

	t.Run("Negative Path — Satuan Kerja tidak ditemukan", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Satker Tidak Ada", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "Satuan Kerja tidak ditemukan")
	})

	t.Run("Negative Path — TMT Golongan format salah", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"15-01-2020", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "TMT Golongan")
	})

	t.Run("Negative Path — TMT Jabatan format salah", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "15-01-2020", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Len(t, resp.Errors, 1)
		assert.Contains(t, resp.Errors[0].Error, "TMT Jabatan")
	})

	t.Run("Behavioral — Case-insensitive resolve", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		// Pakai "AKTIF" (uppercase) — harus match "Aktif" di DB
		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "AKTIF", "", "III/a",
				"2020-01-15", "", "KEPALA DINAS", "DINAS PARIWISATA", "2020-01-15", ""},
		})

		resp, err := svc.Preview(ctx, buf)

		require.NoError(t, err)
		assert.Equal(t, 1, resp.Inserted)
		assert.Empty(t, resp.Errors)
	})
}

// ==========================================
// TEST — Commit
// ==========================================
func TestPegawaiImportService_Commit(t *testing.T) {
	ctx := context.Background()
	const createdBy = 7

	t.Run("Happy Path — commit 2 baris", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)
		mockPegawaiRepo.On("BulkInsertWithRiwayat", ctx, mock.Anything).Return(nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
			{"199001012020011002", "Ani", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Commit(ctx, buf, createdBy)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 2, resp.Inserted)
		assert.Equal(t, 0, resp.Skipped)
		assert.Empty(t, resp.Errors)
		mockPegawaiRepo.AssertExpectations(t)
	})

	t.Run("Happy Path — commit dengan skip NIP existing", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{
			"199001012020011001": true,
		}, nil)
		mockPegawaiRepo.On("BulkInsertWithRiwayat", ctx, mock.Anything).Return(nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
			{"199001012020011002", "Ani", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Commit(ctx, buf, createdBy)

		require.NoError(t, err)
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 1, resp.Inserted)
		assert.Equal(t, 1, resp.Skipped)
	})

	t.Run("Negative Path — ada error, tidak commit (strict)", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)

		// 1 baris valid, 1 baris error (NIP kosong)
		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
			{"", "Ani", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Commit(ctx, buf, createdBy)

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Len(t, resp.Errors, 1)

		// BulkInsertWithRiwayat TIDAK boleh dipanggil (strict)
		mockPegawaiRepo.AssertNotCalled(t, "BulkInsertWithRiwayat",
			mock.Anything, mock.Anything)
	})

	t.Run("Negative Path — semua baris skip (tidak ada yang di-insert)", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{
			"199001012020011001": true,
			"199001012020011002": true,
		}, nil)

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
			{"199001012020011002", "Ani", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Commit(ctx, buf, createdBy)

		require.NoError(t, err)
		assert.Equal(t, 2, resp.Skipped)
		assert.Equal(t, 0, resp.Inserted)

		// BulkInsertWithRiwayat TIDAK boleh dipanggil
		mockPegawaiRepo.AssertNotCalled(t, "BulkInsertWithRiwayat",
			mock.Anything, mock.Anything)
	})

	t.Run("Negative Path — BulkInsert error", func(t *testing.T) {
		mockPegawaiRepo := new(MockPegawaiRepository)
		mockStatusRepo := new(MockStatusPegawaiRepoForExport)
		mockGolonganRepo := new(MockGolonganRepoForExport)
		mockJabatanRepo := new(MockJabatanRepoForExport)
		mockSatkerRepo := new(MockSatkerRepoForExport)

		svc := service.NewPegawaiImportService(
			mockPegawaiRepo, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo,
		)

		setupMockReferensi(ctx, mockStatusRepo, mockGolonganRepo, mockJabatanRepo, mockSatkerRepo)
		mockPegawaiRepo.On("FindAllNIPs", ctx).Return(map[string]bool{}, nil)
		mockPegawaiRepo.On("BulkInsertWithRiwayat", ctx, mock.Anything).
			Return(&pgconn.PgError{Code: "23505"})

		buf := buildTestExcel(t, [][]string{
			{"199001012020011001", "Budi", "", "", "", "Aktif", "", "III/a",
				"2020-01-15", "", "Kepala Dinas", "Dinas Pariwisata", "2020-01-15", ""},
		})

		resp, err := svc.Commit(ctx, buf, createdBy)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}
