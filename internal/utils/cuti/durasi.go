package cuti

import (
	"fmt"
	"strings"
	"time"
)

// SatuanDurasi menentukan cara durasi cuti dihitung dan ditampilkan.
type SatuanDurasi string

const (
	SatuanHariKerja    SatuanDurasi = "hari_kerja"
	SatuanHariKalender SatuanDurasi = "hari_kalender"
	SatuanBulan        SatuanDurasi = "bulan"
	SatuanTahun        SatuanDurasi = "tahun"
)

// HasilDurasi adalah hasil perhitungan durasi server-side.
type HasilDurasi struct {
	JumlahHari  int
	DurasiNilai int
	Satuan      SatuanDurasi
	Label       string
}

// LabelSatuanDurasi mengembalikan label tampilan satuan durasi.
func (s SatuanDurasi) Label() string {
	switch s {
	case SatuanHariKerja:
		return "HARI KERJA"
	case SatuanHariKalender:
		return "HARI KALENDER"
	case SatuanBulan:
		return "BULAN"
	case SatuanTahun:
		return "TAHUN"
	default:
		return "HARI KERJA"
	}
}

// FormatDurasiLabel memformat nilai durasi, mis. "3 (TIGA) BULAN".
func FormatDurasiLabel(nilai int, satuan SatuanDurasi) string {
	label := satuan.Label()
	if huruf := AngkaKeHuruf(nilai); huruf != "" {
		return fmt.Sprintf("%d (%s) %s", nilai, huruf, label)
	}
	return fmt.Sprintf("%d %s", nilai, label)
}

// HitungHariKalender menghitung jumlah hari kalender inklusif tanpa memotong libur/weekend.
func HitungHariKalender(mulai, selesai time.Time) int {
	start := dateOnly(mulai)
	end := dateOnly(selesai)
	if end.Before(start) {
		return 0
	}
	return int(end.Sub(start).Hours()/24) + 1
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// bulanInklusif menghitung jumlah bulan kalender inklusif antara dua tanggal.
func bulanInklusif(mulai, selesai time.Time) int {
	start := dateOnly(mulai)
	end := dateOnly(selesai)
	if end.Before(start) {
		return 0
	}
	months := (end.Year()-start.Year())*12 + int(end.Month()-start.Month())
	if end.Day() >= start.Day() {
		months++
	}
	if months < 1 {
		months = 1
	}
	return months
}

// HitungDurasi menghitung durasi cuti sesuai satuan jenis cuti.
func HitungDurasi(satuan SatuanDurasi, mulai, selesai time.Time, liburDates map[string]bool) (HasilDurasi, error) {
	start := dateOnly(mulai)
	end := dateOnly(selesai)
	if end.Before(start) {
		return HasilDurasi{}, fmt.Errorf("tanggal selesai tidak boleh sebelum tanggal mulai")
	}

	switch satuan {
	case SatuanHariKerja:
		jumlah := HitungHariKerja(start, end, liburDates)
		if jumlah <= 0 {
			return HasilDurasi{}, fmt.Errorf("jumlah hari kerja harus lebih dari 0")
		}
		return HasilDurasi{
			JumlahHari:  jumlah,
			DurasiNilai: jumlah,
			Satuan:      satuan,
			Label:       FormatDurasiLabel(jumlah, satuan),
		}, nil

	case SatuanHariKalender:
		jumlah := HitungHariKalender(start, end)
		return HasilDurasi{
			JumlahHari:  jumlah,
			DurasiNilai: jumlah,
			Satuan:      satuan,
			Label:       FormatDurasiLabel(jumlah, satuan),
		}, nil

	case SatuanBulan:
		jumlahHari := HitungHariKalender(start, end)
		nilai := bulanInklusif(start, end)
		return HasilDurasi{
			JumlahHari:  jumlahHari,
			DurasiNilai: nilai,
			Satuan:      satuan,
			Label:       FormatDurasiLabel(nilai, satuan),
		}, nil

	case SatuanTahun:
		jumlahHari := HitungHariKalender(start, end)
		nilai := bulanInklusif(start, end) / 12
		if nilai < 1 {
			nilai = 1
		}
		return HasilDurasi{
			JumlahHari:  jumlahHari,
			DurasiNilai: nilai,
			Satuan:      satuan,
			Label:       FormatDurasiLabel(nilai, satuan),
		}, nil

	default:
		jumlah := HitungHariKerja(start, end, liburDates)
		if jumlah <= 0 {
			return HasilDurasi{}, fmt.Errorf("jumlah hari kerja harus lebih dari 0")
		}
		return HasilDurasi{
			JumlahHari:  jumlah,
			DurasiNilai: jumlah,
			Satuan:      SatuanHariKerja,
			Label:       FormatDurasiLabel(jumlah, SatuanHariKerja),
		}, nil
	}
}

// ParseSatuanDurasi menormalkan string satuan durasi; fallback ke hari_kerja.
func ParseSatuanDurasi(s string) SatuanDurasi {
	switch SatuanDurasi(strings.ToLower(strings.TrimSpace(s))) {
	case SatuanHariKerja:
		return SatuanHariKerja
	case SatuanHariKalender:
		return SatuanHariKalender
	case SatuanBulan:
		return SatuanBulan
	case SatuanTahun:
		return SatuanTahun
	default:
		return SatuanHariKerja
	}
}
