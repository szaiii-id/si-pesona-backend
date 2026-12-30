package cuti

import (
	"strconv"
	"strings"
)

// ==========================================
// AngkaKeHuruf — konversi angka ke huruf Bahasa Indonesia
// ==========================================
//
// Contoh:
//
//	1       -> "SATU"
//	12      -> "DUA BELAS"
//	21      -> "DUA PULUH SATU"
//	100     -> "SERATUS"
//	125     -> "SERATUS DUA PULUH LIMA"
//	1000    -> "SERIBU"
//	1095    -> "SERIBU SEMBILAN PULUH LIMA"
func AngkaKeHuruf(n int) string {
	if n < 0 {
		return "NOL"
	}
	if n == 0 {
		return "NOL"
	}
	if n > 999_999_999 {
		return strconv.Itoa(n)
	}
	return angkaKeHuruf(n)
}

func angkaKeHuruf(n int) string {
	satuan := []string{
		"", "SATU", "DUA", "TIGA", "EMPAT", "LIMA",
		"ENAM", "TUJUH", "DELAPAN", "SEMBILAN", "SEPULUH",
		"SEBELAS",
	}

	switch {
	case n < 12:
		return satuan[n]
	case n < 20:
		return satuan[n-10] + " BELAS"
	case n < 100:
		puluhan := n / 10
		sisa := n % 10
		hasil := satuan[puluhan] + " PULUH"
		if sisa > 0 {
			hasil += " " + satuan[sisa]
		}
		return hasil
	case n < 200:
		return joinAngka("SERATUS", angkaKeHuruf(n-100))
	case n < 1000:
		ratusan := n / 100
		sisa := n % 100
		return joinAngka(satuan[ratusan]+" RATUS", angkaKeHuruf(sisa))
	case n < 2000:
		return joinAngka("SERIBU", angkaKeHuruf(n-1000))
	case n < 1_000_000:
		ribuan := n / 1000
		sisa := n % 1000
		prefix := angkaKeHuruf(ribuan) + " RIBU"
		if ribuan == 1 {
			prefix = "SERIBU"
		}
		return joinAngka(prefix, angkaKeHuruf(sisa))
	case n < 1_000_000_000:
		jutaan := n / 1_000_000
		sisa := n % 1_000_000
		satuanJuta := ""
		if jutaan == 1 {
			satuanJuta = "SEJUTA"
		} else {
			satuanJuta = angkaKeHuruf(jutaan) + " JUTA"
		}
		return joinAngka(satuanJuta, angkaKeHuruf(sisa))
	default:
		return strconv.Itoa(n)
	}
}

func joinAngka(prefix, suffix string) string {
	if suffix == "" {
		return prefix
	}
	return strings.TrimSpace(prefix + " " + suffix)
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

	words := strings.Split(upper, " ")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}

	return strings.Join(words, " ")
}
