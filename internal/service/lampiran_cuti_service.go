package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type LampiranCutiService interface {
	Upload(ctx context.Context, pengajuanID int, kategori, namaAsli string, data []byte, createdBy int) (*dto.LampiranCutiResponse, error)
	List(ctx context.Context, pengajuanID int) ([]dto.LampiranCutiResponse, error)
	Download(ctx context.Context, pengajuanID, lampiranID int) (*entity.PengajuanCutiLampiran, []byte, error)
	Delete(ctx context.Context, pengajuanID, lampiranID int) error
}

type lampiranCutiService struct {
	repo      repository.LampiranCutiRepository
	uploadDir string
}

func NewLampiranCutiService(repo repository.LampiranCutiRepository, uploadDir string) LampiranCutiService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	return &lampiranCutiService{repo: repo, uploadDir: uploadDir}
}

func toLampiranResponse(l *entity.PengajuanCutiLampiran) dto.LampiranCutiResponse {
	return dto.LampiranCutiResponse{
		ID:              l.ID,
		PengajuanCutiID: l.PengajuanCutiID,
		Kategori:        l.Kategori,
		NamaAsli:        l.NamaAsli,
		MimeType:        l.MimeType,
		Ukuran:          l.Ukuran,
		CreatedAt:       l.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *lampiranCutiService) Upload(
	ctx context.Context,
	pengajuanID int,
	kategori, namaAsli string,
	data []byte,
	createdBy int,
) (*dto.LampiranCutiResponse, error) {
	kategori, nama, mime, ext, err := validateLampiranUpload(kategori, namaAsli, data)
	if err != nil {
		return nil, err
	}
	relPath, err := simpanFileLampiran(s.uploadDir, pengajuanID, ext, data)
	if err != nil {
		return nil, err
	}
	createdByPtr := &createdBy
	l := &entity.PengajuanCutiLampiran{
		PengajuanCutiID: pengajuanID,
		Kategori:        kategori,
		NamaAsli:        nama,
		Path:            relPath,
		MimeType:        mime,
		Ukuran:          int64(len(data)),
		CreatedBy:       createdByPtr,
	}
	if err := s.repo.Create(ctx, l); err != nil {
		hapusFileLampiran(s.uploadDir, relPath)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	res := toLampiranResponse(l)
	return &res, nil
}

func (s *lampiranCutiService) List(ctx context.Context, pengajuanID int) ([]dto.LampiranCutiResponse, error) {
	list, err := s.repo.FindByPengajuanID(ctx, pengajuanID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.LampiranCutiResponse, 0, len(list))
	for _, l := range list {
		out = append(out, toLampiranResponse(l))
	}
	return out, nil
}

func (s *lampiranCutiService) Download(ctx context.Context, pengajuanID, lampiranID int) (*entity.PengajuanCutiLampiran, []byte, error) {
	l, err := s.repo.FindByID(ctx, pengajuanID, lampiranID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, err
	}
	full, err := resolvePathLampiran(s.uploadDir, l.Path)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, fmt.Errorf("gagal membaca file lampiran: %w", err)
	}
	return l, data, nil
}

func (s *lampiranCutiService) Delete(ctx context.Context, pengajuanID, lampiranID int) error {
	l, err := s.repo.FindByID(ctx, pengajuanID, lampiranID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		return err
	}
	if err := s.repo.Delete(ctx, l.ID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		return err
	}
	hapusFileLampiran(s.uploadDir, l.Path)
	return nil
}
