package seeder

import "strings"

// NamaPanggilanOtomatis menurunkan nama panggilan dari nama lengkap ketika
// data nama panggilan belum diisi. Aturan ini disamakan dengan migrasi
// 000019_backfill_nama_panggilan.
func NamaPanggilanOtomatis(nama string) string {
	base := strings.TrimSpace(strings.SplitN(nama, ",", 2)[0])
	fields := strings.Fields(base)
	fallback := base
	for len(fields) > 0 {
		token := strings.TrimSpace(fields[0])
		fields = fields[1:]
		if token == "" {
			continue
		}
		normalized := strings.ToLower(strings.TrimSuffix(token, "."))
		switch normalized {
		case "dr", "drs", "dra", "ir", "h", "hj", "r", "st", "gusti", "muhammad", "mohammad":
			continue
		}
		// Lewati inisial satu huruf, misalnya "A" pada "R. A Farah ...".
		if len([]rune(strings.TrimSuffix(token, "."))) == 1 {
			continue
		}
		return token
	}
	return fallback
}
