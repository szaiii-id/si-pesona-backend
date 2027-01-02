package service

import (
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/utils/tanggalwita"
)

// TemporalDecision adalah hasil evaluasi tanggal surat terhadap kalender WITA.
// Klasifikasi dihitung ulang saat submit dan publish, tidak dibekukan saat draft.
type TemporalDecision struct {
	IsPostDate bool
	IsBackdate bool
	IsSusulan  bool
}

func (d TemporalDecision) NeedsAuditReason() bool {
	return d.IsBackdate || d.IsSusulan
}

// EvaluateTemporal menilai tanggal surat. referenceDate adalah tanggal
// kegiatan (tanggal_mulai SPT atau tanggal_dikeluarkan/berangkat SPPD) dan
// boleh nil untuk modul yang tidak memiliki konsep susulan.
func EvaluateTemporal(tanggalSurat time.Time, referenceDate *time.Time) TemporalDecision {
	today := tanggalwita.Today()
	surat := tanggalwita.Normalize(tanggalSurat)
	var d TemporalDecision
	switch {
	case tanggalwita.IsAfter(surat, today):
		d.IsPostDate = true
	case tanggalwita.IsBefore(surat, today):
		d.IsBackdate = true
	default:
		if referenceDate != nil && tanggalwita.IsAfter(surat, *referenceDate) {
			d.IsSusulan = true
		}
	}
	return d
}

func validateTemporalSave(tanggalSurat time.Time, referenceDate *time.Time, alasanAudit string, requireReason bool) (TemporalDecision, error) {
	d := EvaluateTemporal(tanggalSurat, referenceDate)
	if requireReason && d.NeedsAuditReason() && strings.TrimSpace(alasanAudit) == "" {
		return d, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	return d, nil
}

func validateTemporalPublish(role string, tanggalSurat time.Time, referenceDate *time.Time, alasanAudit string) (TemporalDecision, error) {
	d := EvaluateTemporal(tanggalSurat, referenceDate)
	if d.IsPostDate {
		return d, apperror.NewBadRequest("surat bertanggal setelah hari ini belum dapat diterbitkan")
	}
	if d.IsBackdate && role != "admin" {
		return d, apperror.ErrForbidden
	}
	if d.NeedsAuditReason() && strings.TrimSpace(alasanAudit) == "" {
		return d, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	return d, nil
}

func tanggalwitaLocation() *time.Location {
	return tanggalwita.Location()
}

func tahunDariTanggal(t time.Time) int {
	return tanggalwita.Normalize(t).Year()
}

func tanggalwitaSameDate(a, b time.Time) bool {
	return tanggalwita.Equal(a, b)
}
