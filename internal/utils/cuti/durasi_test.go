package cuti

import (
	"testing"
	"time"
)

func tgl(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestAngkaKeHurufDiAtas100(t *testing.T) {
	tests := map[int]string{
		100:  "SERATUS",
		125:  "SERATUS DUA PULUH LIMA",
		1000: "SERIBU",
		1095: "SERIBU SEMBILAN PULUH LIMA",
		2026: "DUA RIBU DUA PULUH ENAM",
	}
	for n, want := range tests {
		if got := AngkaKeHuruf(n); got != want {
			t.Fatalf("AngkaKeHuruf(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestHitungHariKerjaWeekendDanLibur(t *testing.T) {
	// Senin 1 Feb 2027 s.d Minggu 7 Feb 2027, libur nasional Rabu 3 Feb.
	libur := map[string]bool{"2027-02-03": true}
	got := HitungHariKerja(tgl("2027-02-01"), tgl("2027-02-07"), libur)
	if got != 4 { // Sen, Sel, Kam, Jum
		t.Fatalf("HitungHariKerja = %d, want 4", got)
	}
}

func TestHitungDurasiPerSatuan(t *testing.T) {
	tests := []struct {
		name       string
		satuan     SatuanDurasi
		mulai      string
		selesai    string
		libur      map[string]bool
		wantHari   int
		wantNilai  int
		wantSatuan SatuanDurasi
	}{
		{"hari kerja", SatuanHariKerja, "2027-02-01", "2027-02-07", map[string]bool{"2027-02-03": true}, 4, 4, SatuanHariKerja},
		{"hari kalender", SatuanHariKalender, "2027-02-01", "2027-02-14", map[string]bool{"2027-02-03": true}, 14, 14, SatuanHariKalender},
		{"bulan", SatuanBulan, "2027-02-01", "2027-04-30", nil, 89, 3, SatuanBulan},
		{"tahun", SatuanTahun, "2027-02-01", "2028-01-31", nil, 365, 1, SatuanTahun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := HitungDurasi(tt.satuan, tgl(tt.mulai), tgl(tt.selesai), tt.libur)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if h.JumlahHari != tt.wantHari || h.DurasiNilai != tt.wantNilai || h.Satuan != tt.wantSatuan {
				t.Fatalf("got %+v, want hari=%d nilai=%d satuan=%s", h, tt.wantHari, tt.wantNilai, tt.wantSatuan)
			}
			if h.Label == "" {
				t.Fatal("label kosong")
			}
		})
	}
}

func TestHitungDurasiKasusInvalid(t *testing.T) {
	if got := HitungHariKalender(tgl("2027-02-05"), tgl("2027-02-01")); got != 0 {
		t.Fatalf("HitungHariKalender invalid = %d, want 0", got)
	}
	_, err := HitungDurasi(SatuanHariKerja, tgl("2027-02-06"), tgl("2027-02-07"), nil)
	if err == nil {
		t.Fatal("weekend-only hari kerja harus error")
	}
}

func TestRegistryStandar(t *testing.T) {
	if len(AllRules()) != 6 {
		t.Fatalf("harus ada 6 rule standar")
	}
	r := CariRule("SAKIT")
	if r.SatuanDurasi != SatuanHariKalender {
		t.Fatalf("SAKIT satuan = %s", r.SatuanDurasi)
	}
	if _, err := r.ValidateData(map[string]string{}); err == nil {
		t.Fatal("SAKIT tanpa nomor/tanggal harus invalid")
	}
	valid, err := r.ValidateData(map[string]string{
		"nomor_surat_dokter":   "445/123/RSUD/2026",
		"tanggal_surat_dokter": "2026-12-29",
	})
	if err != nil {
		t.Fatalf("data valid error: %v", err)
	}
	if len(valid) != 2 {
		t.Fatalf("data valid = %v", valid)
	}
	if got := len(r.RequiredAttachmentKategories()); got != 1 {
		t.Fatalf("SAKIT required attachment = %d", got)
	}
}

func TestRegistrySatuanDurasi(t *testing.T) {
	cases := map[string]SatuanDurasi{
		"TAHUNAN":         SatuanHariKerja,
		"BESAR":           SatuanBulan,
		"SAKIT":           SatuanHariKalender,
		"MELAHIRKAN":      SatuanBulan,
		"ALASAN_PENTING":  SatuanHariKerja,
		"LUAR_TANGGUNGAN": SatuanTahun,
	}
	for kode, want := range cases {
		if got := CariRule(kode).SatuanDurasi; got != want {
			t.Fatalf("%s satuan = %s, want %s", kode, got, want)
		}
	}
}
