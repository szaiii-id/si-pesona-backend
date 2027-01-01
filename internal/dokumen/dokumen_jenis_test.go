package dokumen

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"
)

func jenisCutiCanonical() []*entity.JenisCuti {
	return []*entity.JenisCuti{
		{ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan"},
		{ID: 2, Kode: "BESAR", Nama: "Cuti Besar"},
		{ID: 3, Kode: "SAKIT", Nama: "Cuti Sakit"},
		{ID: 4, Kode: "MELAHIRKAN", Nama: "Cuti Melahirkan"},
		{ID: 5, Kode: "ALASAN_PENTING", Nama: "Cuti Karena Alasan Penting"},
		{ID: 6, Kode: "LUAR_TANGGUNGAN", Nama: "Cuti Di Luar Tanggungan Negara"},
	}
}

func dataDokumenUntukTest(kode, nama string, durasiNilai int, satuan string, tambahan map[string]string) *Data {
	mulai := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	selesai := time.Date(2027, 2, 3, 0, 0, 0, 0, time.UTC)
	list := jenisCutiCanonical()
	var selected *entity.JenisCuti
	for _, jc := range list {
		if strings.EqualFold(strings.TrimSpace(jc.Kode), strings.TrimSpace(kode)) {
			selected = jc
			break
		}
	}
	if selected == nil {
		selected = &entity.JenisCuti{ID: 99, Kode: strings.ToUpper(strings.TrimSpace(kode)), Nama: nama}
	}
	return &Data{
		Pengajuan: &entity.PengajuanCuti{
			ID: 1, PegawaiID: 10, JenisCutiID: selected.ID,
			Alasan:       "Keperluan keluarga",
			TanggalMulai: mulai, TanggalSelesai: selesai,
			JumlahHariKerja: 3, DurasiNilai: durasiNilai, SatuanDurasi: satuan,
			DataTambahan:     tambahan,
			AlamatSelamaCuti: "Banjarbaru", TeleponSelamaCuti: "08123456789",
			KodeKlasifikasiSurat: "800.1.02", NomorSuratKeluar: "002", NamaInstansi: "DISPENDIK", TahunSurat: 2026,
			TanggalSurat: time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC),
			SisaN2:       0, SisaN1: 0, SisaN: 9, CarryN2: 0, CarryN1: 0, SisaNRumus: "12 + 0 + 0 - 3 = 9",
		},
		Pegawai:                 &entity.Pegawai{ID: 10, NIP: "198506082024211010", Nama: "Muchlis Ridhani, S.Kom", NamaPanggilan: "Muchlis"},
		JenisCuti:               selected,
		JenisCutiList:           list,
		NamaLengkap:             "Muchlis Ridhani, S.Kom",
		Jabatan:                 "Ahli Pertama - Pranata Komputer",
		Golongan:                "III/a",
		SatuanKerja:             "Sub Bagian Perencanaan, Keuangan, dan Aset",
		MasaKerja:               "6 TAHUN 0 BULAN",
		JabatanAtasan1:          "Kepala Sub Bagian Perencanaan, Keuangan, dan Aset",
		NamaAtasan1:             "Miftahul Chair, SE",
		NIPAtasan1:              "197203121993031005",
		JabatanAtasan2:          "Sekretaris Dinas Pariwisata",
		NamaAtasan2:             "DR. Tanwiriah, S.KEP, NS, M.M.KES",
		NIPAtasan2:              "197608131999032004",
		JabatanPejabatBerwenang: "Kepala Dinas Pariwisata",
		NamaPejabatBerwenang:    "Iwan Fitriady, SH, MH",
		PangkatPejabatBerwenang: "Pembina Utama Muda",
		NIPPejabatBerwenang:     "196812251998031004",
		ParafHierarki: []ParafPejabat{
			{Jabatan: "Sekretaris Dinas Pariwisata", Nama: "Dr. Tanwiriah", NIP: "197608131999032004"},
			{Jabatan: "Kepala Sub Bagian Perencanaan, Keuangan, dan Aset", Nama: "Miftahul Chair, SE", NIP: "197203121993031005"},
		},
	}
}

func instansiTest() *entity.PengaturanInstansi {
	return &entity.PengaturanInstansi{
		ID: 1, Pemprov: "PEMERINTAH PROVINSI KALIMANTAN SELATAN", Dinas: "DINAS PARIWISATA",
		Alamat:  "Jalan Jenderal Ahmad Yani Km. 7,5 Kertak Hanyar, Kab. Banjar 70654",
		Telepon: "(0511) 6795599", Website: "http://dispar.kalselprov.go.id", Email: "disparprovkalsel@gmail.com",
		Kota: "Kertak Hanyar", KodeKlasifikasiSurat: "800.1.11.4", KodeInstansiSurat: "DISPAR",
	}
}

func extractDocumentXML(t *testing.T, docx []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("buka docx: %v", err)
	}
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("buka document.xml: %v", err)
			}
			defer rc.Close()
			b, err := io.ReadAll(rc)
			if err != nil {
				t.Fatalf("baca document.xml: %v", err)
			}
			return string(b)
		}
	}
	t.Fatal("word/document.xml tidak ditemukan")
	return ""
}

func TestDokumenJenisdanDurasi(t *testing.T) {
	instansi := instansiTest()
	cases := []struct {
		kode       string
		nama       string
		durasi     int
		satuan     string
		tambahan   map[string]string
		judulSurat string
		catatan    string
	}{
		{"TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil, "SURAT IZIN CUTI TAHUNAN", "Cuti Tahunan 12 (DUA BELAS) hari kerja"},
		{"BESAR", "Cuti Besar", 3, "bulan", nil, "SURAT IZIN CUTI BESAR", "menggunakan satuan BULAN"},
		{"SAKIT", "Cuti Sakit", 14, "hari_kalender", map[string]string{"nomor_surat_dokter": "445/123/RSUD/2026", "tanggal_surat_dokter": "2026-12-29"}, "SURAT IZIN CUTI SAKIT", "HARI KALENDER"},
		{"MELAHIRKAN", "Cuti Melahirkan", 3, "bulan", map[string]string{"nomor_surat_bidan": "445/210/KIA/2026", "tanggal_surat_bidan": "2026-12-29"}, "SURAT IZIN CUTI MELAHIRKAN", "Surat Keterangan Dokter/Bidan"},
		{"ALASAN_PENTING", "Cuti Karena Alasan Penting", 7, "hari_kerja", map[string]string{"kategori_alasan": "keluarga_sakit"}, "SURAT IZIN CUTI KARENA ALASAN PENTING", "Bukti pendukung alasan penting"},
		{"LUAR_TANGGUNGAN", "Cuti Di Luar Tanggungan Negara", 1, "tahun", map[string]string{"nomor_sk_ppk": "800/123/SK/2027", "nomor_pertek_bkn": "445/456/BKN/2027"}, "SURAT IZIN CUTI DI LUAR TANGGUNGAN NEGARA", "Pertek BKN"},
	}
	for _, tc := range cases {
		t.Run(tc.kode, func(t *testing.T) {
			data := dataDokumenUntukTest(tc.kode, tc.nama, tc.durasi, tc.satuan, tc.tambahan)
			surat, err := RenderSurat(data, instansi, nil)
			if err != nil {
				t.Fatalf("render surat: %v", err)
			}
			suratXML := extractDocumentXML(t, surat)
			if !strings.Contains(suratXML, tc.judulSurat) {
				t.Errorf("surat tidak memuat judul %q", tc.judulSurat)
			}
			if strings.Contains(suratXML, "{{") {
				t.Errorf("surat masih memuat placeholder")
			}
			form, err := RenderFormulir(data, instansi)
			if err != nil {
				t.Fatalf("render formulir: %v", err)
			}
			formXML := extractDocumentXML(t, form)
			if !strings.Contains(formXML, tc.catatan) {
				t.Errorf("formulir tidak memuat catatan %q", tc.catatan)
			}
			if strings.Contains(formXML, "{{") {
				t.Errorf("formulir masih memuat placeholder")
			}
		})
	}
}

func TestDokumenSakitMemuatNomorSuratDanCltnMemuatSK(t *testing.T) {
	instansi := instansiTest()
	sakit := dataDokumenUntukTest("SAKIT", "Cuti Sakit", 14, "hari_kalender", map[string]string{
		"nomor_surat_dokter": "445/123/RSUD/2026", "tanggal_surat_dokter": "2026-12-29",
	})
	suratSakit, err := RenderSurat(sakit, instansi, nil)
	if err != nil {
		t.Fatal(err)
	}
	xmlSakit := extractDocumentXML(t, suratSakit)
	if !strings.Contains(xmlSakit, "445/123/RSUD/2026") {
		t.Fatal("surat sakit harus memuat nomor surat dokter")
	}
	if !strings.Contains(xmlSakit, "14 (EMPAT BELAS) HARI KALENDER") {
		t.Fatal("surat sakit harus memuat durasi hari kalender")
	}

	cltn := dataDokumenUntukTest("LUAR_TANGGUNGAN", "Cuti Di Luar Tanggungan Negara", 1, "tahun", map[string]string{
		"nomor_sk_ppk": "800/123/SK/2027", "tanggal_sk_ppk": "2027-01-05",
		"nomor_pertek_bkn": "445/456/BKN/2027", "tanggal_pertek_bkn": "2027-01-10",
	})
	suratCltn, err := RenderSurat(cltn, instansi, nil)
	if err != nil {
		t.Fatal(err)
	}
	xmlCltn := extractDocumentXML(t, suratCltn)
	for _, want := range []string{"800/123/SK/2027", "445/456/BKN/2027", "1 (SATU) TAHUN"} {
		if !strings.Contains(xmlCltn, want) {
			t.Errorf("surat CLTN tidak memuat %q", want)
		}
	}
	formCltn, err := RenderFormulir(cltn, instansi)
	if err != nil {
		t.Fatal(err)
	}
	formCltnXML := extractDocumentXML(t, formCltn)
	for _, want := range []string{"800/123/SK/2027", "445/456/BKN/2027"} {
		if !strings.Contains(formCltnXML, want) {
			t.Errorf("formulir CLTN tidak memuat %q", want)
		}
	}
}

func TestNomorSuratCutiMemakaiSnapshotKomponen(t *testing.T) {
	instansi := instansiTest() // 800.1.11.4 / DISPAR
	data := dataDokumenUntukTest("TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil)
	data.Pengajuan.KodeKlasifikasiSurat = "800.9.9"
	data.Pengajuan.NomorSuratKeluar = "1893"
	data.Pengajuan.NamaInstansi = "DISPENDIK"
	data.Pengajuan.TahunSurat = 2030
	data.Pengajuan.TanggalSurat = time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

	surat, err := RenderSurat(data, instansi, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, surat)
	if !strings.Contains(xml, "800.9.9/1893/DISPENDIK/2030") {
		t.Fatal("nomor surat cuti harus memakai komponen snapshot")
	}
	if strings.Contains(xml, "800.1.11.4") {
		t.Fatal("nomor surat cuti tidak boleh memakai kode klasifikasi instansi terkini")
	}

	data.Pengajuan.NomorSuratKeluar = ""
	suratKosong, err := RenderSurat(data, instansi, nil)
	if err != nil {
		t.Fatal(err)
	}
	xmlKosong := extractDocumentXML(t, suratKosong)
	if !strings.Contains(xmlKosong, "800.9.9/.........../DISPENDIK/2030") {
		t.Fatal("nomor surat cuti kosong harus memakai placeholder tanpa double slash")
	}
}

func TestDokumenLabelPejabatDanParafDinamis(t *testing.T) {
	instansi := instansiTest()
	data := dataDokumenUntukTest("TAHUNAN", "Cuti Tahunan", 3, "hari_kerja", nil)
	data.JabatanPejabatBerwenang = "Gubernur Kalimantan Selatan"
	data.NamaPejabatBerwenang = ""
	data.PangkatPejabatBerwenang = ""
	data.NIPPejabatBerwenang = ""
	data.ParafHierarki = []ParafPejabat{
		{Jabatan: "Kepala Bidang Pemasaran Pariwisata"},
		{Jabatan: "Kepala Seksi Promosi Wisata"},
	}

	surat, err := RenderSurat(data, instansi, nil)
	if err != nil {
		t.Fatal(err)
	}
	xmlSurat := extractDocumentXML(t, surat)
	for _, want := range []string{"GUBERNUR KALIMANTAN SELATAN,", "KEPALA BIDANG PEMASARAN PARIWISATA", "KEPALA SEKSI PROMOSI WISATA"} {
		if !strings.Contains(xmlSurat, want) {
			t.Errorf("surat dinamis tidak memuat %q", want)
		}
	}
	if strings.Contains(xmlSurat, "KASUBBAG UMUM DAN KEPEGAWAIAN") {
		t.Error("surat masih memuat paraf hardcoded lama")
	}

	form, err := RenderFormulir(data, instansi)
	if err != nil {
		t.Fatal(err)
	}
	xmlForm := extractDocumentXML(t, form)
	if !strings.Contains(xmlForm, "GUBERNUR KALIMANTAN SELATAN") {
		t.Error("formulir harus memakai label pejabat berwenang dinamis")
	}
	if strings.Contains(xmlForm, "KEPALA DINAS") {
		t.Error("formulir masih memuat label KEPALA DINAS hardcoded")
	}
}
