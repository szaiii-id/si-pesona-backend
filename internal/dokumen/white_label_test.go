package dokumen

import (
	"strings"
	"testing"

	"si-pesona-backend/internal/entity"
)

func instansiWhiteLabelContoh() *entity.PengaturanInstansi {
	return &entity.PengaturanInstansi{
		ID:                   1,
		Pemprov:              "PEMERINTAH KABUPATEN CONTOH",
		Dinas:                "DINAS PENDIDIKAN",
		Alamat:               "Jalan Pendidikan Nomor 1, Contoh",
		Telepon:              "(0000) 123456",
		Website:              "https://dikbud.contoh.go.id",
		Email:                "dikbud@contoh.go.id",
		Kota:                 "Contoh",
		KodeKlasifikasiSurat: "800.1.02",
		KodeInstansiSurat:    "Dispendik",
		FormulirKepada:       "Yth. BUPATI CONTOH",
		FormulirCq:           "Cq. Kepala BKPSDM Kabupaten Contoh",
		FormulirKotaTujuan:   "Contoh",
	}
}

func dataWhiteLabelContoh(kode, nama string) *Data {
	data := dataDokumenUntukTest(kode, nama, 3, "hari_kerja", nil)
	data.JabatanAtasan1 = "Kepala Seksi Kurikulum"
	data.NamaAtasan1 = "Contoh Atasan Satu"
	data.NIPAtasan1 = "198001012005011001"
	data.JabatanAtasan2 = "Kepala Bidang Pendidikan"
	data.NamaAtasan2 = "Contoh Atasan Dua"
	data.NIPAtasan2 = "197501012000011001"
	data.JabatanPejabatBerwenang = "Kepala Dinas Pendidikan"
	data.NamaPejabatBerwenang = "Drs. Contoh Pejabat"
	data.PangkatPejabatBerwenang = "Pembina"
	data.NIPPejabatBerwenang = "197001011990031001"
	data.ParafHierarki = []ParafPejabat{
		{Jabatan: "Kepala Bidang Pendidikan", Nama: "Contoh Atasan Dua", NIP: "197501012000011001"},
		{Jabatan: "Kepala Seksi Kurikulum", Nama: "Contoh Atasan Satu", NIP: "198001012005011001"},
	}
	return data
}

func TestWhiteLabelDummyInstansiTanpaKebocoranKalsel(t *testing.T) {
	instansi := instansiWhiteLabelContoh()
	forbidden := []string{
		"kalsel",
		"gubernur kalimantan selatan",
		"bkd prov. kalsel",
		"dispar",
		"800.1.11.4",
	}
	for _, rule := range []struct {
		kode string
		nama string
	}{
		{"TAHUNAN", "Cuti Tahunan"},
		{"BESAR", "Cuti Besar"},
		{"SAKIT", "Cuti Sakit"},
		{"MELAHIRKAN", "Cuti Melahirkan"},
		{"ALASAN_PENTING", "Cuti Karena Alasan Penting"},
		{"LUAR_TANGGUNGAN", "Cuti Di Luar Tanggungan Negara"},
	} {
		t.Run(rule.kode, func(t *testing.T) {
			data := dataWhiteLabelContoh(rule.kode, rule.nama)
			surat, err := RenderSurat(data, instansi, nil)
			if err != nil {
				t.Fatal(err)
			}
			form, err := RenderFormulir(data, instansi)
			if err != nil {
				t.Fatal(err)
			}
			suratXML := strings.ToLower(extractDocumentXML(t, surat))
			formXML := strings.ToLower(extractDocumentXML(t, form))

			for _, leak := range forbidden {
				if strings.Contains(suratXML, leak) {
					t.Errorf("surat bocor string %q", leak)
				}
				if strings.Contains(formXML, leak) {
					t.Errorf("formulir bocor string %q", leak)
				}
			}
			for _, want := range []string{"dinas pendidikan", "pemerintah kabupaten contoh", "800.1.02/002/dispendik/2026"} {
				if !strings.Contains(suratXML, want) {
					t.Errorf("surat tidak memuat %q", want)
				}
			}
			for _, want := range []string{"yth. bupati contoh", "cq. kepala bkpsdm kabupaten contoh", "kepala dinas pendidikan"} {
				if !strings.Contains(formXML, want) {
					t.Errorf("formulir tidak memuat %q", want)
				}
			}
		})
	}
}

func TestFormulirTanpaTujuanMenyembunyikanBlokKepada(t *testing.T) {
	instansi := instansiWhiteLabelContoh()
	instansi.FormulirKepada = ""
	instansi.FormulirCq = ""
	instansi.FormulirKotaTujuan = ""
	data := dataWhiteLabelContoh("TAHUNAN", "Cuti Tahunan")
	form, err := RenderFormulir(data, instansi)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, form)
	if strings.Contains(xml, "Kepada :") || strings.Contains(xml, "Di –") {
		t.Fatal("blok Kepada/Di tidak boleh tampil jika semua field tujuan kosong")
	}
}

func TestFormulirTanggalTanpaKotaTidakDiawaliKoma(t *testing.T) {
	instansi := instansiWhiteLabelContoh()
	instansi.Kota = ""
	data := dataWhiteLabelContoh("TAHUNAN", "Cuti Tahunan")
	form, err := RenderFormulir(data, instansi)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, form)
	if strings.Contains(xml, ">, 30 Desember 2026<") || strings.Contains(xml, ", 30 Desember 2026") {
		t.Fatal("tanggal tanpa kota tidak boleh diawali koma")
	}
	if !strings.Contains(xml, "30 Desember 2026") {
		t.Fatal("tanggal surat harus tetap tampil")
	}
}
