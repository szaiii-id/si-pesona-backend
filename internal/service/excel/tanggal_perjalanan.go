package excel

import (
	"fmt"
	"time"
)

var bulanSingkatPerjalanan = []string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// FormatRentangTanggalPerjalanan memformat teks rentang tanggal perjalanan:
// "19", "19-20", "30 Okt - 2 Nov", "30 Des 2026 - 2 Jan 2027".
func FormatRentangTanggalPerjalanan(mulai, selesai time.Time) string {
	if mulai.IsZero() && selesai.IsZero() {
		return ""
	}
	if selesai.IsZero() {
		selesai = mulai
	}
	if mulai.IsZero() {
		mulai = selesai
	}
	mulai = time.Date(mulai.Year(), mulai.Month(), mulai.Day(), 0, 0, 0, 0, time.UTC)
	selesai = time.Date(selesai.Year(), selesai.Month(), selesai.Day(), 0, 0, 0, 0, time.UTC)
	if mulai.Equal(selesai) {
		return fmt.Sprintf("%d", mulai.Day())
	}
	if mulai.Year() == selesai.Year() && mulai.Month() == selesai.Month() {
		return fmt.Sprintf("%d-%d", mulai.Day(), selesai.Day())
	}
	if mulai.Year() == selesai.Year() {
		return fmt.Sprintf("%d %s - %d %s",
			mulai.Day(), bulanSingkatPerjalanan[mulai.Month()-1],
			selesai.Day(), bulanSingkatPerjalanan[selesai.Month()-1])
	}
	return fmt.Sprintf("%d %s %d - %d %s %d",
		mulai.Day(), bulanSingkatPerjalanan[mulai.Month()-1], mulai.Year(),
		selesai.Day(), bulanSingkatPerjalanan[selesai.Month()-1], selesai.Year())
}
