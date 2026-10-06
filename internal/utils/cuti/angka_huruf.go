package cuti

import "strings"

// ==========================================
// AngkaKeHuruf — konversi angka ke huruf Bahasa Indonesia
// ==========================================
//
// Contoh:
//
//	1  → "SATU"
//	3  → "TIGA"
//	12 → "DUA BELAS"
//	21 → "DUA PULUH SATU"
//	65 → "ENAM PULUH LIMA"
//	100 → "SERATUS"
//
// Range: 1–100.
func AngkaKeHuruf(n int) string {
	if n < 0 {
		return "NOL"
	}
	if n == 0 {
		return "NOL"
	}
	if n > 100 {
		// Fallback: kalau lebih dari 100, return angka asli
		return ""
	}

	// Mapping angka dasar
	satuan := []string{
		"", "SATU", "DUA", "TIGA", "EMPAT", "LIMA",
		"ENAM", "TUJUH", "DELAPAN", "SEMBILAN", "SEPULUH",
		"SEBELAS",
	}

	// 1–11
	if n <= 11 {
		return satuan[n]
	}

	// 12–19
	if n < 20 {
		return satuan[n-10] + " BELAS"
	}

	// 20–99
	if n < 100 {
		puluhan := n / 10
		sisa := n % 10

		hasil := satuan[puluhan] + " PULUH"
		if sisa > 0 {
			hasil += " " + satuan[sisa]
		}
		return hasil
	}

	// 100
	if n == 100 {
		return "SERATUS"
	}

	return ""
}

// ==========================================
// AngkaKeHurufTitleCase — konversi ke Title Case
// ==========================================
//
// Contoh:
//
//	3 → "Tiga"
//	12 → "Dua Belas"
func AngkaKeHurufTitleCase(n int) string {
	upper := AngkaKeHuruf(n)
	if upper == "" {
		return ""
	}

	// Split by space, capitalize first letter of each word
	words := strings.Split(upper, " ")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}

	return strings.Join(words, " ")
}
