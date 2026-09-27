package service

import (
	"context"
	"io"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
)

// ==========================================
// INTERFACE
// ==========================================
type PegawaiImportService interface {
	Preview(ctx context.Context, file io.Reader) (*dto.ImportPreviewResponse, error)
	Commit(ctx context.Context, file io.Reader, createdBy int) (*dto.ImportCommitResponse, error)
}

// ==========================================
// IMPLEMENTASI
// ==========================================
type pegawaiImportService struct {
	pegawaiRepo       repository.PegawaiRepository
	statusPegawaiRepo repository.StatusPegawaiRepository
	golonganRepo      repository.GolonganRepository
	jabatanRepo       repository.JabatanRepository
	satkerRepo        repository.SatkerRepository
}

func NewPegawaiImportService(
	pegawaiRepo repository.PegawaiRepository,
	statusPegawaiRepo repository.StatusPegawaiRepository,
	golonganRepo repository.GolonganRepository,
	jabatanRepo repository.JabatanRepository,
	satkerRepo repository.SatkerRepository,
) PegawaiImportService {
	return &pegawaiImportService{
		pegawaiRepo:       pegawaiRepo,
		statusPegawaiRepo: statusPegawaiRepo,
		golonganRepo:      golonganRepo,
		jabatanRepo:       jabatanRepo,
		satkerRepo:        satkerRepo,
	}
}

// ==========================================
// MAPS — cache referensi (nama → ID)
// ==========================================
type referensiMaps struct {
	status   map[string]int // nama_status   → ID (int)
	golongan map[string]int // kode_ruang    → ID (int)
	jabatan  map[string]int // nama_jabatan  → ID (int)
	satker   map[string]int // nama_satker   → ID (int, cast dari int64)
}

// ==========================================
// PREVIEW (dry-run)
// ==========================================
func (s *pegawaiImportService) Preview(
	ctx context.Context,
	file io.Reader,
) (*dto.ImportPreviewResponse, error) {
	rows, err := excelutil.ParseImportFile(file)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	resp := &dto.ImportPreviewResponse{
		Total:  len(rows),
		Errors: []dto.ImportRowError{},
	}

	refMaps, err := s.loadReferensi(ctx)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	existingNIPs, err := s.pegawaiRepo.FindAllNIPs(ctx)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	for i := range rows {
		row := &rows[i]

		if existingNIPs[row.NIP] {
			resp.Skipped++
			continue
		}

		if errMsg := s.validateAndResolveRow(row, refMaps); errMsg != "" {
			resp.Errors = append(resp.Errors, dto.ImportRowError{
				Row:   row.RowNumber,
				NIP:   row.NIP,
				Error: errMsg,
			})
			continue
		}

		resp.Inserted++
	}

	return resp, nil
}

// ==========================================
// COMMIT (atomic)
// ==========================================
func (s *pegawaiImportService) Commit(
	ctx context.Context,
	file io.Reader,
	createdBy int,
) (*dto.ImportCommitResponse, error) {
	rows, err := excelutil.ParseImportFile(file)
	if err != nil {
		return nil, apperror.ErrInvalidInput
	}

	resp := &dto.ImportCommitResponse{
		Total:  len(rows),
		Errors: []dto.ImportRowError{},
	}

	refMaps, err := s.loadReferensi(ctx)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	existingNIPs, err := s.pegawaiRepo.FindAllNIPs(ctx)
	if err != nil {
		return nil, mapPegawaiError(err)
	}

	var toInsert []*repository.BulkInsertPegawaiItem

	for i := range rows {
		row := &rows[i]

		if existingNIPs[row.NIP] {
			resp.Skipped++
			continue
		}

		if errMsg := s.validateAndResolveRow(row, refMaps); errMsg != "" {
			resp.Errors = append(resp.Errors, dto.ImportRowError{
				Row:   row.RowNumber,
				NIP:   row.NIP,
				Error: errMsg,
			})
			continue
		}

		item := &repository.BulkInsertPegawaiItem{
			Pegawai: &entity.Pegawai{
				NIP:             row.NIP,
				Nama:            row.Nama,
				GelarDepan:      row.GelarDepan,
				GelarBelakang:   row.GelarBelakang,
				NamaPanggilan:   row.NamaPanggilan,
				StatusPegawaiID: *row.StatusPegawaiID,
				PendidikanAkhir: row.PendidikanAkhir,
				CreatedBy:       &createdBy,
				UpdatedBy:       &createdBy,
			},
			GolonganID:      *row.GolonganID,
			TMTGolongan:     row.TMTGolongan,
			NomorSKGolongan: row.NomorSKGolongan,
			JabatanID:       *row.JabatanID,
			SatuanKerjaID:   *row.SatuanKerjaID,
			TMTJabatan:      row.TMTJabatan,
			NomorSKJabatan:  row.NomorSKJabatan,
		}
		toInsert = append(toInsert, item)
	}

	// STRICT — kalau ada error, tolak semua
	if len(resp.Errors) > 0 {
		return resp, nil
	}

	if len(toInsert) == 0 {
		return resp, nil
	}

	if err := s.pegawaiRepo.BulkInsertWithRiwayat(ctx, toInsert); err != nil {
		return nil, mapPegawaiError(err)
	}

	resp.Inserted = len(toInsert)
	return resp, nil
}

// ==========================================
// HELPER — load semua referensi → map (nama → ID)
// ==========================================
func (s *pegawaiImportService) loadReferensi(ctx context.Context) (*referensiMaps, error) {
	m := &referensiMaps{
		status:   map[string]int{},
		golongan: map[string]int{},
		jabatan:  map[string]int{},
		satker:   map[string]int{},
	}

	// Status pegawai
	statusList, err := s.statusPegawaiRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, st := range statusList {
		m.status[strings.ToLower(strings.TrimSpace(st.NamaStatus))] = st.ID
	}

	// Golongan
	golonganList, err := s.golonganRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, g := range golonganList {
		m.golongan[strings.ToLower(strings.TrimSpace(g.KodeRuang))] = g.ID
	}

	// Jabatan
	jabatanList, err := s.jabatanRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, j := range jabatanList {
		m.jabatan[strings.ToLower(strings.TrimSpace(j.NamaJabatan))] = j.ID
	}

	// Satuan kerja — ⚠️ entity.SatuanKerja.ID bertipe int64 → cast ke int
	satkerList, err := s.satkerRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, sk := range satkerList {
		m.satker[strings.ToLower(strings.TrimSpace(sk.NamaSatuanKerja))] = int(sk.ID)
	}

	return m, nil
}

// ==========================================
// HELPER — validasi 1 baris + resolve ID
// ==========================================
// Return "" kalau valid, pesan error kalau tidak.
func (s *pegawaiImportService) validateAndResolveRow(
	row *dto.PegawaiImportRow,
	ref *referensiMaps,
) string {
	// Trim semua field
	row.NIP = strings.TrimSpace(row.NIP)
	row.Nama = strings.TrimSpace(row.Nama)
	row.GelarDepan = strings.TrimSpace(row.GelarDepan)
	row.GelarBelakang = strings.TrimSpace(row.GelarBelakang)
	row.NamaPanggilan = strings.TrimSpace(row.NamaPanggilan)
	row.StatusPegawai = strings.TrimSpace(row.StatusPegawai)
	row.PendidikanAkhir = strings.TrimSpace(row.PendidikanAkhir)
	row.Golongan = strings.TrimSpace(row.Golongan)
	row.TMTGolongan = strings.TrimSpace(row.TMTGolongan)
	row.NomorSKGolongan = strings.TrimSpace(row.NomorSKGolongan)
	row.Jabatan = strings.TrimSpace(row.Jabatan)
	row.SatuanKerja = strings.TrimSpace(row.SatuanKerja)
	row.TMTJabatan = strings.TrimSpace(row.TMTJabatan)
	row.NomorSKJabatan = strings.TrimSpace(row.NomorSKJabatan)

	// === NIP ===
	if row.NIP == "" {
		return "NIP wajib diisi"
	}
	if !isNumeric(row.NIP) {
		return "NIP harus berupa angka"
	}
	if len(row.NIP) < 5 || len(row.NIP) > 30 {
		return "NIP harus 5-30 digit"
	}

	// === Nama ===
	if row.Nama == "" {
		return "Nama wajib diisi"
	}
	if len(row.Nama) < 2 {
		return "Nama minimal 2 karakter"
	}
	if len(row.Nama) > 150 {
		return "Nama maksimal 150 karakter"
	}

	// === Tanggal ===
	if row.TMTGolongan == "" {
		return "TMT Golongan wajib diisi"
	}
	if _, err := time.Parse("2006-01-02", row.TMTGolongan); err != nil {
		return "TMT Golongan harus format YYYY-MM-DD"
	}

	if row.TMTJabatan == "" {
		return "TMT Jabatan wajib diisi"
	}
	if _, err := time.Parse("2006-01-02", row.TMTJabatan); err != nil {
		return "TMT Jabatan harus format YYYY-MM-DD"
	}

	// === Resolve Status Pegawai ===
	if row.StatusPegawai == "" {
		return "Status Pegawai wajib diisi"
	}
	statusID, ok := ref.status[strings.ToLower(row.StatusPegawai)]
	if !ok {
		return "Status Pegawai tidak ditemukan: " + row.StatusPegawai
	}
	row.StatusPegawaiID = &statusID

	// === Resolve Golongan ===
	if row.Golongan == "" {
		return "Golongan wajib diisi"
	}
	golonganID, ok := ref.golongan[strings.ToLower(row.Golongan)]
	if !ok {
		return "Golongan tidak ditemukan: " + row.Golongan
	}
	row.GolonganID = &golonganID

	// === Resolve Jabatan ===
	if row.Jabatan == "" {
		return "Jabatan wajib diisi"
	}
	jabatanID, ok := ref.jabatan[strings.ToLower(row.Jabatan)]
	if !ok {
		return "Jabatan tidak ditemukan: " + row.Jabatan
	}
	row.JabatanID = &jabatanID

	// === Resolve Satuan Kerja ===
	if row.SatuanKerja == "" {
		return "Satuan Kerja wajib diisi"
	}
	satkerID, ok := ref.satker[strings.ToLower(row.SatuanKerja)]
	if !ok {
		return "Satuan Kerja tidak ditemukan: " + row.SatuanKerja
	}
	row.SatuanKerjaID = &satkerID

	return ""
}

// ==========================================
// HELPER — cek string numeric
// ==========================================
func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
