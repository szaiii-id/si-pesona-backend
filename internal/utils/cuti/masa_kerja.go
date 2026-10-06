package cuti

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ==========================================
// MasaKerja — representasi masa kerja pegawai
// ==========================================
type MasaKerja struct {
	Tahun      int
	Bulan      int
	TotalBulan int
}

// ==========================================
// HitungMasaKerjaDariNIP
// ==========================================
//
// Hitung masa kerja dari NIP.
//
// Mendukung 2 format NIP:
//
// 1. NIP PNS (format BKN)
//
//	Digit 1-8   : Tanggal lahir (YYYYMMDD)
//	Digit 9-12  : Tahun TMT CPNS (YYYY)
//	Digit 13-14 : Bulan TMT CPNS (01-12)
//	Digit 15    : Jenis kelamin
//	Digit 16-18 : Nomor urut
//
//	Contoh: 196812251998031004
//	TMT = 1998-03 (Maret 1998)
//
// 2. NIP PPPK (format BKN PPPK)
//
//	Digit 1-8   : Tanggal lahir (YYYYMMDD)
//	Digit 9-12  : Tahun pengangkatan PPPK (YYYY)
//	Digit 13-14 : Kode PPPK (selalu "21")
//	Digit 15    : Jenis kelamin
//	Digit 16-18 : Nomor urut
//
//	Contoh: 198506082024211010
//	TMT = 2024 (tahun saja, tanpa bulan)
//
// Untuk PPPK, fungsi ini akan return error — caller harus pakai
// fallback `HitungMasaKerjaDariTMT` (dari tmt_jabatan di DB).
func HitungMasaKerjaDariNIP(nip string, ref time.Time) (*MasaKerja, error) {
	// Trim whitespace
	nip = strings.TrimSpace(nip)

	// Validasi: NIP harus 18 digit angka
	if len(nip) != 18 {
		return nil, errors.New("NIP harus 18 digit")
	}
	for _, c := range nip {
		if c < '0' || c > '9' {
			return nil, errors.New("NIP harus hanya angka")
		}
	}

	// Ambil tahun TMT dari digit 9-12
	tmtTahun, err := strconv.Atoi(nip[8:12])
	if err != nil {
		return nil, fmt.Errorf("format tahun TMT tidak valid: %w", err)
	}
	if tmtTahun < 1900 || tmtTahun > 2100 {
		return nil, fmt.Errorf("tahun TMT tidak valid: %d", tmtTahun)
	}

	// Ambil digit 13-14
	digit13_14, err := strconv.Atoi(nip[12:14])
	if err != nil {
		return nil, fmt.Errorf("format digit 13-14 tidak valid: %w", err)
	}

	// ⚠️ Cek PPPK — digit 13-14 = 21
	if digit13_14 == 21 {
		return nil, errors.New("NIP PPPK: bulan tidak tersedia di NIP, gunakan tmt_jabatan")
	}

	// PNS — digit 13-14 = bulan (01-12)
	if digit13_14 < 1 || digit13_14 > 12 {
		return nil, fmt.Errorf("bulan TMT tidak valid: %d", digit13_14)
	}
	tmtBulan := digit13_14

	// Hitung selisih dalam bulan
	totalBulan := (ref.Year()-tmtTahun)*12 + (int(ref.Month()) - tmtBulan)
	if totalBulan < 0 {
		return nil, errors.New("TMT di masa depan")
	}

	return &MasaKerja{
		Tahun:      totalBulan / 12,
		Bulan:      totalBulan % 12,
		TotalBulan: totalBulan,
	}, nil
}

// ==========================================
// HitungMasaKerjaDariTMT
// ==========================================
//
// Fallback untuk PPPK — hitung masa kerja dari tanggal TMT (tmt_jabatan).
// Karena NIP PPPK tidak punya bulan pengangkatan.
//
// Contoh:
//
//	tmt = 2024-03-01
//	ref = 2026-10-01
//	→ 2 tahun 7 bulan
func HitungMasaKerjaDariTMT(tmt time.Time, ref time.Time) *MasaKerja {
	totalBulan := (ref.Year()-tmt.Year())*12 + (int(ref.Month()) - int(tmt.Month()))
	if totalBulan < 0 {
		totalBulan = 0
	}
	return &MasaKerja{
		Tahun:      totalBulan / 12,
		Bulan:      totalBulan % 12,
		TotalBulan: totalBulan,
	}
}

// ==========================================
// Format
// ==========================================
//
// Return string "X TAHUN Y BULAN".
func (m *MasaKerja) Format() string {
	return fmt.Sprintf("%d TAHUN %d BULAN", m.Tahun, m.Bulan)
}
