package dokumen

import (
	"strings"

	"si-pesona-backend/internal/utils/cuti"
)

func jenisKode(data *Data) string {
	if data == nil || data.JenisCuti == nil {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(data.JenisCuti.Kode))
}

func jenisJudulCuti(data *Data) string {
	switch jenisKode(data) {
	case "TAHUNAN":
		return "CUTI TAHUNAN"
	case "BESAR":
		return "CUTI BESAR"
	case "SAKIT":
		return "CUTI SAKIT"
	case "MELAHIRKAN":
		return "CUTI MELAHIRKAN"
	case "ALASAN_PENTING":
		return "CUTI KARENA ALASAN PENTING"
	case "LUAR_TANGGUNGAN":
		return "CUTI DI LUAR TANGGUNGAN NEGARA"
	}
	if data != nil && data.JenisCuti != nil && strings.TrimSpace(data.JenisCuti.Nama) != "" {
		return strings.ToUpper(strings.TrimSpace(data.JenisCuti.Nama))
	}
	return "CUTI"
}

func durasiTampil(data *Data) string {
	if data == nil || data.Pengajuan == nil {
		return "0 HARI KERJA"
	}
	nilai := data.Pengajuan.DurasiNilai
	satuan := data.Pengajuan.SatuanDurasi
	if satuan == "" {
		satuan = string(cuti.SatuanHariKerja)
	}
	if nilai <= 0 {
		nilai = data.Pengajuan.JumlahHariKerja
	}
	return cuti.FormatDurasiLabel(nilai, cuti.ParseSatuanDurasi(satuan))
}

func dataTambahan(data *Data, key string) string {
	if data == nil || data.Pengajuan == nil || data.Pengajuan.DataTambahan == nil {
		return ""
	}
	return strings.TrimSpace(data.Pengajuan.DataTambahan[key])
}

func tanggalTambahanIndo(data *Data, key string) string {
	v := dataTambahan(data, key)
	if v == "" {
		return "-"
	}
	return cuti.FormatTanggalIndoFromString(v)
}

func alamatTelpCuti(data *Data) string {
	alamat := strings.TrimSpace(data.Pengajuan.AlamatSelamaCuti)
	telp := strings.TrimSpace(data.Pengajuan.TeleponSelamaCuti)
	if alamat == "" {
		alamat = "-"
	}
	if telp == "" {
		telp = "-"
	}
	return "Alamat selama cuti adalah di " + alamat + ". Nomor Telepon selama cuti adalah " + telp + "."
}
