package cuti

import (
	"fmt"
	"time"
)

// ==========================================
// FormatTanggalIndo — format tanggal Bahasa Indonesia
// ==========================================
//
// Contoh:
//
//	2026-09-28 → "28 September 2026"
//	2026-01-01 → "1 Januari 2026"
func FormatTanggalIndo(t time.Time) string {
	bulanIndo := map[time.Month]string{
		time.January:   "Januari",
		time.February:  "Februari",
		time.March:     "Maret",
		time.April:     "April",
		time.May:       "Mei",
		time.June:      "Juni",
		time.July:      "Juli",
		time.August:    "Agustus",
		time.September: "September",
		time.October:   "Oktober",
		time.November:  "November",
		time.December:  "Desember",
	}

	return fmt.Sprintf("%d %s %d",
		t.Day(),
		bulanIndo[t.Month()],
		t.Year(),
	)
}

// ==========================================
// FormatTanggalIndoShort — format tanggal pendek
// ==========================================
//
// Contoh:
//
//	2026-09-28 → "28 Sep 2026"
func FormatTanggalIndoShort(t time.Time) string {
	bulanIndo := map[time.Month]string{
		time.January:   "Jan",
		time.February:  "Feb",
		time.March:     "Mar",
		time.April:     "Apr",
		time.May:       "Mei",
		time.June:      "Jun",
		time.July:      "Jul",
		time.August:    "Agu",
		time.September: "Sep",
		time.October:   "Okt",
		time.November:  "Nov",
		time.December:  "Des",
	}

	return fmt.Sprintf("%d %s %d",
		t.Day(),
		bulanIndo[t.Month()],
		t.Year(),
	)
}

// ==========================================
// FormatTanggalIndoFull — format tanggal + hari
// ==========================================
//
// Contoh:
//
//	2026-09-28 → "Senin, 28 September 2026"
func FormatTanggalIndoFull(t time.Time) string {
	hariIndo := map[time.Weekday]string{
		time.Sunday:    "Minggu",
		time.Monday:    "Senin",
		time.Tuesday:   "Selasa",
		time.Wednesday: "Rabu",
		time.Thursday:  "Kamis",
		time.Friday:    "Jumat",
		time.Saturday:  "Sabtu",
	}

	return fmt.Sprintf("%s, %s",
		hariIndo[t.Weekday()],
		FormatTanggalIndo(t),
	)
}

// ==========================================
// FormatTanggalIndoFromString — dari string YYYY-MM-DD
// ==========================================
//
// Contoh:
//
//	"2026-09-28" → "28 September 2026"
func FormatTanggalIndoFromString(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s // fallback: return asli
	}
	return FormatTanggalIndo(t)
}
