package cuti

import "time"

// HitungHariKerja menghitung jumlah hari kerja antara tanggalMulai & tanggalSelesai,
// exclude:
//   - Sabtu & Minggu (weekend)
//   - tanggal yang ada di map liburDates
//
// Parameter liburDates: map dengan key = tanggal format "2006-01-02", value = true.
//
// Contoh:
//
//	Mulai   : 7 Okt 2026 (Rabu)
//	Selesai : 14 Okt 2026 (Rabu)
//	Libur   : 10 Okt (Sabtu), 11 Okt (Minggu), 12 Okt (Senin - Libur Nasional)
//	→ 5 hari kerja (7, 8, 9, 13, 14)
func HitungHariKerja(mulai, selesai time.Time, liburDates map[string]bool) int {
	count := 0
	current := mulai

	for !current.After(selesai) {
		key := current.Format("2006-01-02")

		// Skip kalau tanggal ada di daftar libur
		if !liburDates[key] {
			// Skip weekend (Sabtu/Minggu)
			day := current.Weekday()
			if day != time.Saturday && day != time.Sunday {
				count++
			}
		}

		// Lanjut ke hari berikutnya
		current = current.AddDate(0, 0, 1)
	}

	return count
}
