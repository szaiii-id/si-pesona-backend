package cuti

import (
	"strconv"
	"strings"
)

var satuanAngka = []string{
	"", "SATU", "DUA", "TIGA", "EMPAT", "LIMA",
	"ENAM", "TUJUH", "DELAPAN", "SEMBILAN", "SEPULUH",
	"SEBELAS",
}

// AngkaKeHuruf mengonversi angka ke huruf Bahasa Indonesia (0–999.999.999).
func AngkaKeHuruf(n int) string {
	if n < 0 {
		return "NOL"
	}
	return AngkaKeHurufInt64(int64(n))
}

// AngkaKeHurufInt64 mengonversi angka int64 ke huruf Bahasa Indonesia.
func AngkaKeHurufInt64(n int64) string {
	if n < 0 {
		return "NOL"
	}
	if n == 0 {
		return "NOL"
	}
	if n > 999_999_999_999_999 {
		return strconv.FormatInt(n, 10)
	}
	return angkaKeHurufInt64(n)
}

func angkaKeHurufInt64(n int64) string {
	switch {
	case n < 12:
		return satuanAngka[n]
	case n < 20:
		return satuanAngka[n-10] + " BELAS"
	case n < 100:
		puluhan := n / 10
		sisa := n % 10
		hasil := satuanAngka[puluhan] + " PULUH"
		if sisa > 0 {
			hasil += " " + satuanAngka[sisa]
		}
		return hasil
	case n < 200:
		return joinAngka("SERATUS", angkaKeHurufInt64(n-100))
	case n < 1000:
		ratusan := n / 100
		sisa := n % 100
		return joinAngka(satuanAngka[ratusan]+" RATUS", angkaKeHurufInt64(sisa))
	case n < 2000:
		return joinAngka("SERIBU", angkaKeHurufInt64(n-1000))
	case n < 1_000_000:
		ribuan := n / 1000
		sisa := n % 1000
		prefix := angkaKeHurufInt64(ribuan) + " RIBU"
		if ribuan == 1 {
			prefix = "SERIBU"
		}
		return joinAngka(prefix, angkaKeHurufInt64(sisa))
	case n < 1_000_000_000:
		jutaan := n / 1_000_000
		sisa := n % 1_000_000
		prefix := "SEJUTA"
		if jutaan != 1 {
			prefix = angkaKeHurufInt64(jutaan) + " JUTA"
		}
		return joinAngka(prefix, angkaKeHurufInt64(sisa))
	case n < 1_000_000_000_000:
		miliaran := n / 1_000_000_000
		sisa := n % 1_000_000_000
		prefix := angkaKeHurufInt64(miliaran) + " MILIAR"
		return joinAngka(prefix, angkaKeHurufInt64(sisa))
	case n < 1_000_000_000_000_000:
		triliunan := n / 1_000_000_000_000
		sisa := n % 1_000_000_000_000
		prefix := angkaKeHurufInt64(triliunan) + " TRILIUN"
		return joinAngka(prefix, angkaKeHurufInt64(sisa))
	default:
		return strconv.FormatInt(n, 10)
	}
}

func joinAngka(prefix, suffix string) string {
	if suffix == "" {
		return prefix
	}
	return strings.TrimSpace(prefix + " " + suffix)
}

// AngkaKeHurufTitleCase mengonversi ke Title Case.
func AngkaKeHurufTitleCase(n int) string {
	return titleCase(angkaKeHurufInt64(int64(n)))
}

func titleCase(upper string) string {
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

// TerbilangRupiah mengonversi nominal rupiah ke terbilang Title Case.
func TerbilangRupiah(n int64) string {
	if n == 0 {
		return "Nol Rupiah"
	}
	if n < 0 {
		return "Minus " + TerbilangRupiah(-n)
	}
	return titleCase(angkaKeHurufInt64(n)) + " Rupiah"
}

// FormatRupiah memformat nominal menjadi "Rp 1.234.567".
func FormatRupiah(n int64) string {
	if n < 0 {
		return "-Rp " + formatRibuan(-n)
	}
	return "Rp " + formatRibuan(n)
}

func formatRibuan(n int64) string {
	raw := strconv.FormatInt(n, 10)
	if len(raw) <= 3 {
		return raw
	}
	var b strings.Builder
	first := len(raw) % 3
	if first > 0 {
		b.WriteString(raw[:first])
		if len(raw) > first {
			b.WriteByte('.')
		}
	}
	for i := first; i < len(raw); i += 3 {
		if i > first {
			b.WriteByte('.')
		}
		b.WriteString(raw[i : i+3])
	}
	return b.String()
}
