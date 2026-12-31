package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/repository"
)

const MaxCutiKalenderRangeDays = 93

type CutiKalenderService interface {
	GetKalender(ctx context.Context, req *dto.CutiKalenderRequest, role string, viewerPegawaiID int) (*dto.CutiKalenderResponse, error)
}

type cutiKalenderService struct {
	repo repository.CutiKalenderRepository
}

func NewCutiKalenderService(repo repository.CutiKalenderRepository) CutiKalenderService {
	return &cutiKalenderService{repo: repo}
}

func parseKalenderDate(value, label string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, apperror.NewBadRequest(label + " wajib diisi")
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, apperror.NewBadRequest(label + " tidak valid (format YYYY-MM-DD)")
	}
	return t, nil
}

func (s *cutiKalenderService) GetKalender(ctx context.Context, req *dto.CutiKalenderRequest, role string, viewerPegawaiID int) (*dto.CutiKalenderResponse, error) {
	mulai, err := parseKalenderDate(req.Mulai, "mulai")
	if err != nil {
		return nil, err
	}
	selesai, err := parseKalenderDate(req.Selesai, "selesai")
	if err != nil {
		return nil, err
	}
	if selesai.Before(mulai) {
		return nil, apperror.NewBadRequest("tanggal selesai tidak boleh sebelum tanggal mulai")
	}
	rangeDays := int(selesai.Sub(mulai).Hours()/24) + 1
	if rangeDays > MaxCutiKalenderRangeDays {
		return nil, apperror.NewBadRequest(fmt.Sprintf("rentang kalender maksimal %d hari", MaxCutiKalenderRangeDays))
	}

	summaryStart, summaryEnd := mulai, selesai
	if strings.TrimSpace(req.Bulan) != "" {
		monthDate, err := time.Parse("2006-01", strings.TrimSpace(req.Bulan))
		if err != nil {
			return nil, apperror.NewBadRequest("bulan tidak valid (format YYYY-MM)")
		}
		summaryStart = time.Date(monthDate.Year(), monthDate.Month(), 1, 0, 0, 0, 0, time.UTC)
		summaryEnd = summaryStart.AddDate(0, 1, -1)
	} else if strings.TrimSpace(req.RingkasanMulai) != "" || strings.TrimSpace(req.RingkasanSelesai) != "" {
		summaryStart, err = parseKalenderDate(req.RingkasanMulai, "ringkasan_mulai")
		if err != nil {
			return nil, err
		}
		summaryEnd, err = parseKalenderDate(req.RingkasanSelesai, "ringkasan_selesai")
		if err != nil {
			return nil, err
		}
		if summaryEnd.Before(summaryStart) {
			return nil, apperror.NewBadRequest("ringkasan_selesai tidak boleh sebelum ringkasan_mulai")
		}
	}

	privileged := role == "admin" || role == "operator"
	filter := repository.CutiKalenderFilter{
		Mulai:            mulai,
		Selesai:          selesai,
		RingkasanMulai:   summaryStart,
		RingkasanSelesai: summaryEnd,
		SatuanKerjaID:    req.SatuanKerjaID,
		Search:           req.Q,
		SearchNIP:        privileged,
		IncludePerJenis:  privileged,
	}
	if privileged {
		filter.JenisCutiID = req.JenisCutiID
	}

	rows, err := s.repo.FindEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	summaryData, err := s.repo.Summarize(ctx, filter)
	if err != nil {
		return nil, err
	}

	events := make([]dto.CutiKalenderEvent, 0, len(rows))
	for index, row := range rows {
		own := viewerPegawaiID > 0 && row.PegawaiID == viewerPegawaiID
		event := dto.CutiKalenderEvent{
			Nama:           row.Nama,
			SatuanKerja:    row.SatuanKerja,
			TanggalMulai:   row.TanggalMulai.Format("2006-01-02"),
			TanggalSelesai: row.TanggalSelesai.Format("2006-01-02"),
			IsMilikSendiri: own,
		}
		if privileged || own {
			id := row.ID
			pegawaiID := row.PegawaiID
			jenisID := row.JenisCutiID
			event.EventKey = fmt.Sprintf("pengajuan-%d", row.ID)
			event.ID = &id
			event.PegawaiID = &pegawaiID
			event.NIP = row.NIP
			event.Jabatan = row.Jabatan
			event.JenisCutiID = &jenisID
			event.JenisCutiKode = row.JenisCutiKode
			event.JenisCutiNama = row.JenisCutiNama
			event.DurasiNilai = row.DurasiNilai
			event.SatuanDurasi = row.SatuanDurasi
			event.Status = row.Status
		} else {
			// Rekan kerja pada role pegawai: data minimal + key sintetis non-database.
			event.EventKey = fmt.Sprintf("rekan-%d", index+1)
			event.JenisCutiKode = "CUTI"
			event.JenisCutiNama = "Cuti"
		}
		events = append(events, event)
	}

	summary := dto.CutiKalenderSummary{
		TotalPegawai:   summaryData.TotalPegawai,
		TotalPengajuan: summaryData.TotalPengajuan,
	}
	if privileged {
		perJenis := make([]dto.CutiKalenderSummaryJenis, 0, len(summaryData.PerJenis))
		for _, item := range summaryData.PerJenis {
			perJenis = append(perJenis, dto.CutiKalenderSummaryJenis{
				JenisCutiID: item.JenisCutiID,
				Kode:        item.Kode,
				Nama:        item.Nama,
				Jumlah:      item.Jumlah,
			})
		}
		summary.PerJenis = &perJenis
	}

	return &dto.CutiKalenderResponse{
		Mulai:   mulai.Format("2006-01-02"),
		Selesai: selesai.Format("2006-01-02"),
		Summary: summary,
		Events:  events,
	}, nil
}
