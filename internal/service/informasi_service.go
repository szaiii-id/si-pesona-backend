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

type InformasiService interface {
	List(ctx context.Context, filter repository.InformasiFilter, page, limit int) (*dto.InformasiListResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.InformasiResponse, error)
	Create(ctx context.Context, req *dto.CreateInformasiRequest, createdBy int) (*dto.InformasiResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateInformasiRequest, updatedBy int) (*dto.InformasiResponse, error)
	Delete(ctx context.Context, id int64, deletedBy int) error
	UploadLampiran(ctx context.Context, informasiID int64, files []dto.InformasiLampiranInput, createdBy int) ([]dto.LampiranInformasiResponse, error)
	DownloadLampiran(ctx context.Context, informasiID, lampiranID int64) (*entity.LampiranInformasi, []byte, error)
	DeleteLampiran(ctx context.Context, informasiID, lampiranID int64) error
}

type informasiService struct {
	repo      repository.InformasiRepository
	uploadDir string
}

func NewInformasiService(repo repository.InformasiRepository, uploadDir string) InformasiService {
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "uploads"
	}
	return &informasiService{repo: repo, uploadDir: uploadDir}
}

func mapInformasiError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	return err
}

func normalizeKategoriInformasi(raw string) (string, error) {
	kategori := strings.ToLower(strings.TrimSpace(raw))
	if kategori != "pengumuman" && kategori != "perpustakaan" {
		return "", apperror.NewBadRequest("kategori harus pengumuman atau perpustakaan")
	}
	return kategori, nil
}

func validateInformasiInput(kategori, judul, deskripsi, catatan string) (string, string, string, string, error) {
	kat, err := normalizeKategoriInformasi(kategori)
	if err != nil {
		return "", "", "", "", err
	}
	judul = strings.TrimSpace(judul)
	if judul == "" {
		return "", "", "", "", apperror.NewBadRequest("judul wajib diisi")
	}
	if len([]rune(judul)) < 3 || len([]rune(judul)) > 200 {
		return "", "", "", "", apperror.NewBadRequest("judul harus 3-200 karakter")
	}
	deskripsi = strings.TrimSpace(deskripsi)
	if len([]rune(deskripsi)) > 5000 {
		return "", "", "", "", apperror.NewBadRequest("deskripsi maksimal 5000 karakter")
	}
	catatan = strings.TrimSpace(catatan)
	if len([]rune(catatan)) > 1000 {
		return "", "", "", "", apperror.NewBadRequest("catatan maksimal 1000 karakter")
	}
	return kat, judul, deskripsi, catatan, nil
}

func toInformasiResponse(info *entity.Informasi) dto.InformasiResponse {
	lampiran := make([]dto.LampiranInformasiResponse, 0, len(info.Lampiran))
	for _, l := range info.Lampiran {
		lampiran = append(lampiran, toLampiranInformasiResponse(l))
	}
	return dto.InformasiResponse{
		ID:        info.ID,
		Kategori:  info.Kategori,
		Judul:     info.Judul,
		Deskripsi: info.Deskripsi,
		Catatan:   info.Catatan,
		CreatedBy: info.CreatedBy,
		UpdatedBy: info.UpdatedBy,
		Pembuat:   info.Pembuat,
		CreatedAt: info.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: info.UpdatedAt.Format("2006-01-02 15:04:05"),
		Lampiran:  lampiran,
	}
}

func toLampiranInformasiResponse(l *entity.LampiranInformasi) dto.LampiranInformasiResponse {
	return dto.LampiranInformasiResponse{
		ID:          l.ID,
		InformasiID: l.InformasiID,
		NamaAsli:    l.NamaAsli,
		MimeType:    l.MimeType,
		Ukuran:      l.Ukuran,
		CreatedAt:   l.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *informasiService) List(ctx context.Context, filter repository.InformasiFilter, page, limit int) (*dto.InformasiListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	if kategori := strings.TrimSpace(filter.Kategori); kategori != "" {
		norm, err := normalizeKategoriInformasi(kategori)
		if err != nil {
			return nil, err
		}
		filter.Kategori = norm
	}
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(list))
	for _, info := range list {
		ids = append(ids, info.ID)
	}
	attachments, err := s.repo.FindLampiranByInformasiIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	data := make([]dto.InformasiResponse, 0, len(list))
	for _, info := range list {
		info.Lampiran = attachments[info.ID]
		data = append(data, toInformasiResponse(info))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.InformasiListResponse{
		Data: data,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *informasiService) GetByID(ctx context.Context, id int64) (*dto.InformasiResponse, error) {
	info, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapInformasiError(err)
	}
	res := toInformasiResponse(info)
	return &res, nil
}

func (s *informasiService) Create(ctx context.Context, req *dto.CreateInformasiRequest, createdBy int) (*dto.InformasiResponse, error) {
	kategori, judul, deskripsi, catatan, err := validateInformasiInput(req.Kategori, req.Judul, req.Deskripsi, req.Catatan)
	if err != nil {
		return nil, err
	}
	uid := createdBy
	info := &entity.Informasi{
		Kategori:  kategori,
		Judul:     judul,
		Deskripsi: deskripsi,
		Catatan:   catatan,
		CreatedBy: &uid,
	}
	if err := s.repo.Create(ctx, info); err != nil {
		return nil, mapInformasiError(err)
	}
	return s.GetByID(ctx, info.ID)
}

func (s *informasiService) Update(ctx context.Context, id int64, req *dto.UpdateInformasiRequest, updatedBy int) (*dto.InformasiResponse, error) {
	kategori, judul, deskripsi, catatan, err := validateInformasiInput(req.Kategori, req.Judul, req.Deskripsi, req.Catatan)
	if err != nil {
		return nil, err
	}
	info := &entity.Informasi{
		ID:        id,
		Kategori:  kategori,
		Judul:     judul,
		Deskripsi: deskripsi,
		Catatan:   catatan,
		UpdatedBy: &updatedBy,
	}
	if err := s.repo.Update(ctx, info); err != nil {
		return nil, mapInformasiError(err)
	}
	return s.GetByID(ctx, id)
}

func (s *informasiService) Delete(ctx context.Context, id int64, deletedBy int) error {
	if err := s.repo.SoftDelete(ctx, id, deletedBy); err != nil {
		return mapInformasiError(err)
	}
	return nil
}

func (s *informasiService) UploadLampiran(ctx context.Context, informasiID int64, files []dto.InformasiLampiranInput, createdBy int) ([]dto.LampiranInformasiResponse, error) {
	if len(files) == 0 {
		return nil, apperror.NewBadRequest("minimal satu file lampiran wajib diunggah")
	}
	if len(files) > MaxInformasiLampiranFiles {
		return nil, apperror.NewBadRequest(fmt.Sprintf("maksimal %d file per unggahan", MaxInformasiLampiranFiles))
	}
	if _, err := s.repo.FindByID(ctx, informasiID); err != nil {
		return nil, mapInformasiError(err)
	}
	existing, err := s.repo.FindLampiranByInformasiID(ctx, informasiID)
	if err != nil {
		return nil, err
	}
	if len(existing)+len(files) > MaxInformasiTotalLampiran {
		return nil, apperror.NewBadRequest(fmt.Sprintf("total lampiran maksimal %d file per dokumen", MaxInformasiTotalLampiran))
	}

	type preparedFile struct {
		meta informasiFileMeta
		data []byte
	}
	prepared := make([]preparedFile, 0, len(files))
	for _, file := range files {
		meta, err := validateLampiranInformasi(file.NamaAsli, file.Data)
		if err != nil {
			return nil, err
		}
		prepared = append(prepared, preparedFile{meta: meta, data: file.Data})
	}

	savedPaths := make([]string, 0, len(prepared))
	cleanup := func() {
		for _, path := range savedPaths {
			hapusFileLampiran(s.uploadDir, path)
		}
	}
	entities := make([]*entity.LampiranInformasi, 0, len(prepared))
	uid := createdBy
	for _, item := range prepared {
		relPath, err := simpanFileInformasi(s.uploadDir, informasiID, item.meta.Ext, item.data)
		if err != nil {
			cleanup()
			return nil, err
		}
		savedPaths = append(savedPaths, relPath)
		entities = append(entities, &entity.LampiranInformasi{
			InformasiID: informasiID,
			NamaAsli:    item.meta.Nama,
			Path:        relPath,
			MimeType:    item.meta.MimeType,
			Ukuran:      int64(len(item.data)),
			CreatedBy:   &uid,
		})
	}
	if err := s.repo.CreateLampiranBatch(ctx, entities); err != nil {
		cleanup()
		return nil, err
	}
	res := make([]dto.LampiranInformasiResponse, 0, len(entities))
	for _, entity := range entities {
		res = append(res, toLampiranInformasiResponse(entity))
	}
	return res, nil
}

func (s *informasiService) DownloadLampiran(ctx context.Context, informasiID, lampiranID int64) (*entity.LampiranInformasi, []byte, error) {
	meta, err := s.repo.FindLampiranByID(ctx, informasiID, lampiranID)
	if err != nil {
		return nil, nil, mapInformasiError(err)
	}
	fullPath, err := resolvePathLampiran(s.uploadDir, meta.Path)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperror.ErrNotFound
		}
		return nil, nil, fmt.Errorf("gagal membaca file lampiran: %w", err)
	}
	return meta, data, nil
}

func (s *informasiService) DeleteLampiran(ctx context.Context, informasiID, lampiranID int64) error {
	meta, err := s.repo.FindLampiranByID(ctx, informasiID, lampiranID)
	if err != nil {
		return mapInformasiError(err)
	}
	if err := s.repo.DeleteLampiran(ctx, meta.ID); err != nil {
		return mapInformasiError(err)
	}
	hapusFileLampiran(s.uploadDir, meta.Path)
	return nil
}
