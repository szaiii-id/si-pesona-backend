package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type BuktiUploadInput struct {
	SuratTugasID    *int64
	KeteranganBukti string
	TanggalBukti    string
	NominalBukti    *int64
	NomorReferensi  string
	NamaAsli        string
	Data            []byte
}

type BuktiPerjalananService interface {
	ListBySppd(ctx context.Context, sppdID int64, actor SppdActor) ([]dto.BuktiPerjalananResponse, error)
	Upload(ctx context.Context, input BuktiUploadInput, sppdIDs []int64, rincianItemID *int64, actor SppdActor) (*dto.BuktiPerjalananResponse, error)
	GetFile(ctx context.Context, id int64, actor SppdActor) (*entity.BuktiPerjalanan, []byte, error)
	Tautkan(ctx context.Context, id int64, req *dto.TautkanBuktiRequest, actor SppdActor) (*dto.BuktiPerjalananResponse, error)
	Delete(ctx context.Context, id int64, actor SppdActor) error
}

type buktiPerjalananService struct {
	repo      repository.BuktiPerjalananRepository
	sppdRepo  repository.SppdRepository
	uploadDir string
}

func NewBuktiPerjalananService(
	repo repository.BuktiPerjalananRepository,
	sppdRepo repository.SppdRepository,
	uploadDir string,
) BuktiPerjalananService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	return &buktiPerjalananService{repo: repo, sppdRepo: sppdRepo, uploadDir: uploadDir}
}

func mapBuktiError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	return err
}

func buktiWarnings(tanggal *time.Time, linked []*entity.Sppd) []string {
	warnings := make([]string, 0)
	if tanggal == nil {
		return warnings
	}
	d := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, 0, 0, 0, time.UTC)
	for _, sp := range linked {
		if sp == nil {
			continue
		}
		mulai := time.Date(sp.TanggalBerangkat.Year(), sp.TanggalBerangkat.Month(), sp.TanggalBerangkat.Day(), 0, 0, 0, 0, time.UTC)
		selesai := time.Date(sp.TanggalKembali.Year(), sp.TanggalKembali.Month(), sp.TanggalKembali.Day(), 0, 0, 0, 0, time.UTC)
		if d.Before(mulai) || d.After(selesai) {
			warnings = append(warnings, fmt.Sprintf("Tanggal bukti di luar rentang perjalanan SPPD #%d.", sp.ID))
		}
	}
	return warnings
}

func toBuktiResponse(b *entity.BuktiPerjalanan, warnings []string) dto.BuktiPerjalananResponse {
	if warnings == nil {
		warnings = []string{}
	}
	sppdIDs := append([]int64{}, b.SPPDIDs...)
	itemIDs := append([]int64{}, b.RincianItemIDs...)
	return dto.BuktiPerjalananResponse{
		ID: b.ID, SuratTugasID: b.SuratTugasID,
		KeteranganBukti: b.KeteranganBukti,
		TanggalBukti:    dateStringPtr(b.TanggalBukti),
		NominalBukti:    b.NominalBukti, NomorReferensi: b.NomorReferensi,
		NamaAsli: b.NamaAsli, MimeType: b.MimeType, UkuranBytes: b.UkuranBytes,
		UploadedBy: b.UploadedBy,
		CreatedAt:  b.CreatedAt.Format("2006-01-02 15:04:05"),
		SPPDIDs:    sppdIDs, RincianItemIDs: itemIDs, Warnings: warnings,
	}
}

func (s *buktiPerjalananService) fetchLinkedSppd(ctx context.Context, ids []int64) ([]*entity.Sppd, error) {
	out := make([]*entity.Sppd, 0, len(ids))
	for _, id := range ids {
		sp, err := s.sppdRepo.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.NewBadRequest(fmt.Sprintf("SPPD #%d tidak ditemukan", id))
			}
			return nil, err
		}
		out = append(out, sp)
	}
	return out, nil
}

func (s *buktiPerjalananService) ListBySppd(ctx context.Context, sppdID int64, actor SppdActor) ([]dto.BuktiPerjalananResponse, error) {
	if !actor.CanRead() {
		return nil, apperror.ErrForbidden
	}
	sp, err := s.sppdRepo.FindByID(ctx, sppdID)
	if err != nil {
		return nil, mapSppdError(err)
	}
	list, err := s.repo.FindBySPPDID(ctx, sppdID)
	if err != nil {
		return nil, mapBuktiError(err)
	}
	out := make([]dto.BuktiPerjalananResponse, 0, len(list))
	for _, b := range list {
		out = append(out, toBuktiResponse(b, buktiWarnings(b.TanggalBukti, []*entity.Sppd{sp})))
	}
	return out, nil
}

func (s *buktiPerjalananService) Upload(
	ctx context.Context,
	input BuktiUploadInput,
	sppdIDs []int64,
	rincianItemID *int64,
	actor SppdActor,
) (*dto.BuktiPerjalananResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	keterangan := strings.TrimSpace(input.KeteranganBukti)
	if keterangan == "" {
		return nil, apperror.NewBadRequest("keterangan_bukti wajib diisi")
	}
	if len([]rune(keterangan)) > 5000 {
		return nil, apperror.NewBadRequest("keterangan_bukti maksimal 5000 karakter")
	}
	tanggal, err := parseOptionalDate(input.TanggalBukti)
	if err != nil {
		return nil, err
	}
	if input.NominalBukti != nil && *input.NominalBukti < 0 {
		return nil, apperror.NewBadRequest("nominal_bukti minimal 0")
	}
	meta, err := validateBuktiRiilFile(input.NamaAsli, input.Data)
	if err != nil {
		return nil, err
	}
	linked, err := s.fetchLinkedSppd(ctx, sppdIDs)
	if err != nil {
		return nil, err
	}
	suratTugasID := input.SuratTugasID
	if suratTugasID == nil {
		for _, sp := range linked {
			if sp.SuratTugasID != nil {
				suratTugasID = sp.SuratTugasID
				break
			}
		}
	}
	b := &entity.BuktiPerjalanan{
		SuratTugasID:    suratTugasID,
		KeteranganBukti: keterangan,
		TanggalBukti:    tanggal,
		NominalBukti:    input.NominalBukti,
		NomorReferensi:  strings.TrimSpace(input.NomorReferensi),
		NamaAsli:        meta.Nama,
		MimeType:        meta.MimeType,
		UkuranBytes:     int64(len(input.Data)),
		UploadedBy:      intPtrCopy(actor.UserID),
	}
	if err := s.repo.Create(ctx, b, sppdIDs, rincianItemID, func(id int64) (string, error) {
		return simpanFileBuktiPerjalanan(s.uploadDir, id, meta.Ext, input.Data)
	}); err != nil {
		return nil, mapBuktiError(err)
	}
	res := toBuktiResponse(b, buktiWarnings(b.TanggalBukti, linked))
	return &res, nil
}

func (s *buktiPerjalananService) GetFile(ctx context.Context, id int64, actor SppdActor) (*entity.BuktiPerjalanan, []byte, error) {
	if !actor.CanRead() {
		return nil, nil, apperror.ErrForbidden
	}
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, nil, mapBuktiError(err)
	}
	full, err := resolvePathLampiran(s.uploadDir, b.StoragePath)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, fmt.Errorf("gagal membaca file bukti: %w", err)
	}
	return b, data, nil
}

func (s *buktiPerjalananService) Tautkan(ctx context.Context, id int64, req *dto.TautkanBuktiRequest, actor SppdActor) (*dto.BuktiPerjalananResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	if req == nil || len(req.SPPDIDs) == 0 {
		return nil, apperror.NewBadRequest("sppd_ids minimal satu")
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapBuktiError(err)
	}
	linked, err := s.fetchLinkedSppd(ctx, req.SPPDIDs)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Tautkan(ctx, id, req.SPPDIDs, req.RincianBiayaItemID); err != nil {
		return nil, mapBuktiError(err)
	}
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapBuktiError(err)
	}
	allLinked, _ := s.fetchLinkedSppd(ctx, updated.SPPDIDs)
	_ = linked
	_ = existing
	res := toBuktiResponse(updated, buktiWarnings(updated.TanggalBukti, allLinked))
	return &res, nil
}

func (s *buktiPerjalananService) Delete(ctx context.Context, id int64, actor SppdActor) error {
	if !actor.CanManage() {
		return apperror.ErrForbidden
	}
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapBuktiError(err)
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return mapBuktiError(err)
	}
	hapusFileBuktiPerjalanan(s.uploadDir, b.StoragePath)
	return nil
}
