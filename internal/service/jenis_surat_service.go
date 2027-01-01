package service

import (
	"context"
	"errors"
	"strings"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"

	"github.com/jackc/pgx/v5"
)

type JenisSuratService interface {
	List(ctx context.Context) (*dto.JenisSuratListResponse, error)
	Update(ctx context.Context, kode string, req *dto.UpdateJenisSuratRequest, userID int) (*dto.JenisSuratResponse, error)
}

type jenisSuratService struct {
	repo repository.JenisSuratRepository
}

func NewJenisSuratService(repo repository.JenisSuratRepository) JenisSuratService {
	return &jenisSuratService{repo: repo}
}

func toJenisSuratResponse(j *entity.JenisSurat) dto.JenisSuratResponse {
	return dto.JenisSuratResponse{
		ID:                     j.ID,
		Kode:                   j.Kode,
		NamaLabel:              j.NamaLabel,
		ModePenomoran:          j.ModePenomoran,
		NomorAwal:              j.NomorAwal,
		KodeKlasifikasiDefault: j.KodeKlasifikasiDefault,
		KodeInstansiOverride:   j.KodeInstansiOverride,
		FormatTemplate:         j.FormatTemplate,
		Aktif:                  j.Aktif,
		CreatedAt:              j.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:              j.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *jenisSuratService) List(ctx context.Context) (*dto.JenisSuratListResponse, error) {
	list, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	data := make([]dto.JenisSuratResponse, 0, len(list))
	for _, j := range list {
		data = append(data, toJenisSuratResponse(j))
	}
	return &dto.JenisSuratListResponse{Data: data}, nil
}

func (s *jenisSuratService) Update(ctx context.Context, kode string, req *dto.UpdateJenisSuratRequest, userID int) (*dto.JenisSuratResponse, error) {
	kode = strings.ToLower(strings.TrimSpace(kode))
	jenis, err := s.repo.FindByKode(ctx, kode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	jenis.NamaLabel = strings.TrimSpace(req.NamaLabel)
	jenis.ModePenomoran = strings.TrimSpace(req.ModePenomoran)
	jenis.NomorAwal = req.NomorAwal
	jenis.KodeKlasifikasiDefault = strings.TrimSpace(req.KodeKlasifikasiDefault)
	if req.KodeInstansiOverride != nil {
		v := strings.TrimSpace(*req.KodeInstansiOverride)
		if v == "" {
			jenis.KodeInstansiOverride = nil
		} else {
			jenis.KodeInstansiOverride = &v
		}
	}
	template := strings.TrimSpace(req.FormatTemplate)
	if template == "" {
		template = "{klasifikasi}/{urut}/{instansi}/{tahun}"
	}
	if strings.Contains(template, "{sisipan}") {
		return nil, apperror.NewBadRequest("placeholder {sisipan} tidak didukung")
	}
	jenis.FormatTemplate = template
	if req.Aktif != nil {
		jenis.Aktif = *req.Aktif
	}
	if userID > 0 {
		jenis.UpdatedBy = &userID
	}
	if err := s.repo.Update(ctx, jenis); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	updated, err := s.repo.FindByKode(ctx, kode)
	if err != nil {
		return nil, err
	}
	res := toJenisSuratResponse(updated)
	return &res, nil
}
