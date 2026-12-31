package service

import (
	"context"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"
)

type CutiAturanService interface {
	GetFormSchema(ctx context.Context, jenisCutiID int) (*dto.FormSchemaResponse, error)
	PreviewDurasi(ctx context.Context, req *dto.PreviewDurasiRequest) (*dto.PreviewDurasiResponse, error)
}

type cutiAturanService struct {
	jenisCutiRepo repository.JenisCutiRepository
	hariLiburRepo repository.HariLiburRepository
}

func NewCutiAturanService(jenisCutiRepo repository.JenisCutiRepository, hariLiburRepo repository.HariLiburRepository) CutiAturanService {
	return &cutiAturanService{jenisCutiRepo: jenisCutiRepo, hariLiburRepo: hariLiburRepo}
}

func ruleToDTO(jenisCutiID int, r *cuti.Rule) *dto.FormSchemaResponse {
	fields := make([]dto.FormFieldResponse, 0, len(r.Fields))
	for _, f := range r.Fields {
		opts := make([]dto.FieldOptionDTO, 0, len(f.Options))
		for _, o := range f.Options {
			opts = append(opts, dto.FieldOptionDTO{Value: o.Value, Label: o.Label})
		}
		fields = append(fields, dto.FormFieldResponse{
			Key:         f.Key,
			Label:       f.Label,
			Type:        f.Type,
			Required:    f.Required,
			Options:     opts,
			Placeholder: f.Placeholder,
			Help:        f.Help,
		})
	}
	attachments := make([]dto.AttachmentRuleDTO, 0, len(r.Attachments))
	for _, a := range r.Attachments {
		attachments = append(attachments, dto.AttachmentRuleDTO{
			Kategori:  a.Kategori,
			Label:     a.Label,
			Required:  a.Required,
			Accept:    a.Accept,
			MaxSizeMB: a.MaxSizeMB,
		})
	}
	return &dto.FormSchemaResponse{
		JenisCutiID:   jenisCutiID,
		Kode:          r.Kode,
		Nama:          r.Nama,
		SchemaVersion: r.SchemaVersion,
		SatuanDurasi:  string(r.SatuanDurasi),
		Fields:        fields,
		Attachments:   attachments,
	}
}

func (s *cutiAturanService) GetFormSchema(ctx context.Context, jenisCutiID int) (*dto.FormSchemaResponse, error) {
	jenis, err := s.jenisCutiRepo.FindByID(ctx, jenisCutiID)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}
	rule := cuti.CariRule(jenis.Kode)
	resp := ruleToDTO(jenis.ID, rule)
	resp.Nama = jenis.Nama
	return resp, nil
}

func (s *cutiAturanService) PreviewDurasi(ctx context.Context, req *dto.PreviewDurasiRequest) (*dto.PreviewDurasiResponse, error) {
	mulai, err := parseTanggal(req.TanggalMulai)
	if err != nil {
		return nil, apperror.NewBadRequest("tanggal mulai tidak valid")
	}
	selesai, err := parseTanggal(req.TanggalSelesai)
	if err != nil {
		return nil, apperror.NewBadRequest("tanggal selesai tidak valid")
	}
	if selesai.Before(mulai) {
		return &dto.PreviewDurasiResponse{Valid: false, Error: "tanggal selesai tidak boleh sebelum tanggal mulai", TahunTanpaLibur: []int{}}, nil
	}
	jenis, err := s.jenisCutiRepo.FindByID(ctx, req.JenisCutiID)
	if err != nil {
		return nil, mapJenisCutiError(err)
	}
	rule := cuti.CariRule(jenis.Kode)
	liburDates := map[string]bool{}
	if s.hariLiburRepo != nil {
		list, err := s.hariLiburRepo.FindByRentang(ctx, mulai, selesai)
		if err != nil {
			return nil, err
		}
		for _, h := range list {
			liburDates[h.Tanggal.Format("2006-01-02")] = true
		}
	}
	hasil, err := cuti.HitungDurasi(rule.SatuanDurasi, time.Date(mulai.Year(), mulai.Month(), mulai.Day(), 0, 0, 0, 0, time.UTC), time.Date(selesai.Year(), selesai.Month(), selesai.Day(), 0, 0, 0, 0, time.UTC), liburDates)
	if err != nil {
		return &dto.PreviewDurasiResponse{Valid: false, Error: err.Error(), Satuan: string(rule.SatuanDurasi), TahunTanpaLibur: []int{}}, nil
	}
	tahunTanpaLibur := make([]int, 0)
	if rule.SatuanDurasi == cuti.SatuanHariKerja && s.hariLiburRepo != nil {
		years := make([]int, 0)
		for y := mulai.Year(); y <= selesai.Year(); y++ {
			years = append(years, y)
		}
		counts, cErr := s.hariLiburRepo.CountAktifByYears(ctx, years)
		if cErr != nil {
			return nil, cErr
		}
		for _, y := range years {
			if counts[y] == 0 {
				tahunTanpaLibur = append(tahunTanpaLibur, y)
			}
		}
	}
	return &dto.PreviewDurasiResponse{
		JumlahHari:         hasil.JumlahHari,
		DurasiNilai:        hasil.DurasiNilai,
		Satuan:             string(hasil.Satuan),
		Label:              hasil.Label,
		Valid:              true,
		LiburBelumTersedia: len(tahunTanpaLibur) > 0,
		TahunTanpaLibur:    tahunTanpaLibur,
	}, nil
}
