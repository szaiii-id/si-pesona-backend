package cuti

import "testing"

func TestTerbilangRupiahDanFormatRupiah(t *testing.T) {
	cases := []struct {
		n         int64
		terbilang string
		format    string
	}{
		{0, "Nol Rupiah", "Rp 0"},
		{1_500_000, "Sejuta Lima Ratus Ribu Rupiah", "Rp 1.500.000"},
		{1_000_000_000, "Satu Miliar Rupiah", "Rp 1.000.000.000"},
		{2_500_000_000, "Dua Miliar Lima Ratus Juta Rupiah", "Rp 2.500.000.000"},
	}
	for _, tc := range cases {
		if got := TerbilangRupiah(tc.n); got != tc.terbilang {
			t.Fatalf("TerbilangRupiah(%d) = %q, want %q", tc.n, got, tc.terbilang)
		}
		if got := FormatRupiah(tc.n); got != tc.format {
			t.Fatalf("FormatRupiah(%d) = %q, want %q", tc.n, got, tc.format)
		}
	}
}
