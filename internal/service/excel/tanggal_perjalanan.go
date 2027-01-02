package excel

import (
	"fmt"
	"time"
)

var bulanSingkatPerjalanan = []string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// FormatRentangTanggalPerjalananLengkap memformat rentang tanggal perjalanan
// dengan nama bulan dan tahun, misalnya:
// "10 Desember 2027", "10-12 Desember 2027",
// "30 Oktober - 2 November 2027", "30 Desember 2027 - 2 Januari 2028".
func FormatRentangTanggalPerjalananLengkap(mulai, selesai time.Time) string {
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
	bulanMulai := namaBulanSPT[mulai.Month()-1]
	bulanSelesai := namaBulanSPT[selesai.Month()-1]
	if mulai.Equal(selesai) {
		return fmt.Sprintf("%d %s %d", mulai.Day(), bulanMulai, mulai.Year())
	}
	if mulai.Year() == selesai.Year() && mulai.Month() == selesai.Month() {
		return fmt.Sprintf("%d-%d %s %d", mulai.Day(), selesai.Day(), bulanMulai, mulai.Year())
	}
	if mulai.Year() == selesai.Year() {
		return fmt.Sprintf("%d %s - %d %s %d",
			mulai.Day(), bulanMulai, selesai.Day(), bulanSelesai, mulai.Year())
	}
	return fmt.Sprintf("%d %s %d - %d %s %d",
		mulai.Day(), bulanMulai, mulai.Year(),
		selesai.Day(), bulanSelesai, selesai.Year())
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
