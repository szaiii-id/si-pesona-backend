package service

import (
	"strings"
	"testing"
)

func TestFormatNomorSuratDariKode(t *testing.T) {
	cases := []struct {
		nama       string
		klas, inst string
		nomor      string
		tahun      int
		want       string
		tidakBoleh string
	}{
		{"lengkap", "800.1.02", "Dispendik", "001", 2027, "800.1.02/0001/DISPENDIK/2027", "Dispar"},
		{"kode instansi kapital", "800.1.02", "dispendik", "001", 2027, "800.1.02/0001/DISPENDIK/2027", "dispendik"},
		{"tanpa kode", "", "", "001", 2027, "0001/2027", "//"},
		{"tanpa kode klasifikasi", "", "Dispendik", "001", 2027, "0001/DISPENDIK/2027", "//"},
		{"tanpa kode instansi", "800.1.02", "", "001", 2027, "800.1.02/0001/2027", "//"},
		{"nomor kosong", "800.1.02", "Dispendik", "", 2027, "800.1.02/.........../DISPENDIK/2027", "//"},
	}
	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			got := formatNomorSuratDariKode(tc.klas, tc.inst, tc.nomor, tc.tahun)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if strings.Contains(got, tc.tidakBoleh) {
				t.Fatalf("hasil %q tidak boleh memuat %q", got, tc.tidakBoleh)
			}
			if strings.Contains(got, "//") {
				t.Fatalf("hasil %q tidak boleh memiliki double slash", got)
			}
		})
	}
}
