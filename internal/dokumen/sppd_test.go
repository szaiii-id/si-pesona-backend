package dokumen

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func bacaDocumentXML(t *testing.T, data []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	var xml string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			xml = string(b)
		}
	}
	require.NotEmpty(t, xml)
	return xml
}

func contohSppdDokumen() *entity.Sppd {
	return &entity.Sppd{
		ID:                     1,
		NomorLengkap:           "000.1.2.3/1970/Dispar/2026",
		KodeKlasifikasi:        "000.1.2.3",
		LembarKe:               "1",
		TanggalDikeluarkan:     time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
		TempatDikeluarkan:      "Banjarbaru",
		PegawaiNama:            "Budi Santoso, S.E",
		PegawaiLabelIdentitas:  "NI PPPK Paruh Waktu",
		PegawaiNomorIdentitas:  "199210142025211102",
		PegawaiPangkatGolongan: nil,
		PegawaiJabatan:         "Analis",
		PegawaiSatuanKerja:     "Dinas Contoh",
		PengajuNama:            "Pengaju",
		PALabel:                "Pengguna Anggaran",
		PemberiPerintah:        "Kepala Dinas Contoh",
		TingkatBiaya:           "Tingkat III",
		Perihal:                "Koordinasi",
		Maksud:                 "Koordinasi Program",
		AlatAngkut:             "Pesawat Udara",
		TempatBerangkat:        "Banjarbaru",
		TempatTujuan:           "Jakarta",
		LokasiTujuanLengkap:    "Kantor Kementerian",
		TanggalBerangkat:       time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC),
		TanggalKembali:         time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC),
		LamaHari:               3,
		Pengikut:               []entity.SppdPengikut{},
		PembebananSKPD:         "Dinas Contoh",
		KodeSubKegiatan:        "1.01.02",
		NamaSubKegiatan:        "Koordinasi",
		KodeRekening:           "5.1.02.01.001.00024",
		KeteranganLain:         "Catatan lain",
		PenandatanganLabel:     "Pengguna Anggaran",
		PenandatanganNama:      "Pejabat Anggaran",
		PenandatanganPangkat:   stringPtrDokumen("Pembina"),
		PenandatanganNIP:       "197001011990031001",
		Status:                 "terbit",
	}
}

func stringPtrDokumen(v string) *string { return &v }

func TestRenderSppd_SatuLembarA4PortraitDanIsi(t *testing.T) {
	inst := &entity.PengaturanInstansi{
		Pemprov:           "PEMERINTAH PROVINSI CONTOH",
		Dinas:             "DINAS CONTOH",
		Alamat:            "Jalan Contoh",
		Kota:              "Banjarbaru",
		JudulSPPD:         "SURAT PERINTAH PERJALANAN DINAS (SPD)",
		TeksPerhatianSPPD: "Perhatikan jadwal perjalanan.",
		PALabel:           "Pengguna Anggaran",
	}
	data, err := RenderSppd(contohSppdDokumen(), inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	require.Contains(t, xml, `w:w="11906"`)
	require.Contains(t, xml, `w:h="16838"`)
	require.Contains(t, xml, `w:left="1100"`)
	require.Contains(t, xml, `w:right="1100"`)
	require.Contains(t, xml, `w:top="794"`)
	require.Contains(t, xml, `w:bottom="850"`)
	require.NotContains(t, xml, `w:type="page"`)

	require.Contains(t, xml, "PEMERINTAH PROVINSI CONTOH")
	require.Contains(t, xml, "DINAS CONTOH")
	require.Contains(t, xml, "SURAT PERINTAH PERJALANAN DINAS (SPD)")
	require.Contains(t, xml, "Lembar Ke")
	require.Contains(t, xml, "Kode No.")
	require.Contains(t, xml, "Nomor")
	require.Contains(t, xml, `<w:u w:val="single"/>`)
	require.Contains(t, xml, "000.1.2.3/1970/Dispar/2026")
	require.NotContains(t, xml, "/SPPD/")

	require.Contains(t, xml, "BUDI SANTOSO, S.E")
	require.Contains(t, xml, "NI PPPK Paruh Waktu 19921014 202521 1 102")
	require.Contains(t, xml, "Pangkat dan Golongan")
	require.Contains(t, xml, "Jabatan")
	require.Contains(t, xml, "Tingkat Biaya Perjalanan Dinas")
	require.Contains(t, xml, "<w:tabs>")
	require.Contains(t, xml, "<w:tab/>")
	require.Contains(t, xml, `w:hanging="240"`)
	require.Contains(t, xml, `w:left="240"`)
	require.Contains(t, xml, `w:hanging="260"`)
	require.NotContains(t, xml, ">   Kantor Kementerian</w:t>")
	require.Contains(t, xml, "3 (Tiga) hari")
	require.Contains(t, xml, "10 Maret 2026")
	require.Contains(t, xml, "12 Maret 2026")
	require.Contains(t, xml, "Pengikut :")
	require.Contains(t, xml, "Tanggal Lahir")
	require.Contains(t, xml, `<w:top w:w="80" w:type="dxa"/>`)
	require.Contains(t, xml, "Pembebanan Anggaran")
	require.Contains(t, xml, "SKPD")
	require.Contains(t, xml, "Akun")
	require.Contains(t, xml, `<w:gridCol w:w="2700"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="3186"/>`)
	require.NotContains(t, xml, `<w:gridCol w:w="2400"/>`)
	require.NotContains(t, xml, `w:tblW w:w="4500"`)
	require.Contains(t, xml, "(1.01.02) (5.1.02.01.001.00024)")
	require.NotContains(t, xml, "Nama Sub Kegiatan")
	require.Contains(t, xml, "Catatan lain")
	require.Contains(t, xml, "Dikeluarkan di")
	require.Contains(t, xml, "Banjarbaru")
	require.Contains(t, xml, "pada tanggal")
	require.Contains(t, xml, "5 Maret 2026")
	require.Contains(t, xml, "PENGGUNA ANGGARAN,")
	require.Contains(t, xml, "PEJABAT ANGGARAN")
	require.Contains(t, xml, "NIP. 19700101 199003 1 001")
	require.Contains(t, xml, `w:sz w:val="20"`)
	require.NotContains(t, xml, " / ")
	// Pangkat PA hanya tampil bila flag pengaturan aktif.
	require.NotContains(t, xml, "Pembina")

	inst.TampilkanPangkatPASPPD = true
	data, err = RenderSppd(contohSppdDokumen(), inst, nil)
	require.NoError(t, err)
	xml = bacaDocumentXML(t, data)
	require.Contains(t, xml, "Pembina")
}

func TestRenderSppd_JudulPendekSPD(t *testing.T) {
	inst := &entity.PengaturanInstansi{JudulSPPD: "SPD"}
	data, err := RenderSppd(contohSppdDokumen(), inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Contains(t, xml, "SURAT PERINTAH PERJALANAN DINAS (SPD)")
}

func TestRenderSppd_NIPDenganTitikDanTanpaDuplikasiPenggunaAnggaran(t *testing.T) {
	sp := contohSppdDokumen()
	sp.PegawaiLabelIdentitas = "NIP"
	sp.PegawaiNomorIdentitas = "199001012020011001"
	inst := &entity.PengaturanInstansi{JudulSPPD: "SPD"}
	data, err := RenderSppd(sp, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	require.Contains(t, xml, "NIP. 19900101 202001 1 001")
	require.NotContains(t, xml, "Pengguna AnggaranKepala Dinas Contoh")
	require.NotContains(t, xml, "Kepala Dinas ContohPengguna Anggaran")
}

func TestRenderSppd_PengikutLebihDariDua(t *testing.T) {
	sp := contohSppdDokumen()
	sp.Pengikut = []entity.SppdPengikut{
		{Nama: "Pengikut Satu", TanggalLahir: "1 Januari 1990", Keterangan: "Staf"},
		{Nama: "Pengikut Dua", TanggalLahir: "2 Februari 1991", Keterangan: "Staf"},
		{Nama: "Pengikut Tiga", TanggalLahir: "3 Maret 1992", Keterangan: "Staf"},
		{Nama: "Pengikut Empat", TanggalLahir: "4 April 1993", Keterangan: "Staf"},
		{Nama: "Pengikut Lima", TanggalLahir: "5 Mei 1994", Keterangan: "Staf"},
	}
	data, err := RenderSppd(sp, &entity.PengaturanInstansi{JudulSPPD: "SPD"}, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)
	for _, nama := range []string{"Pengikut Satu", "Pengikut Dua", "Pengikut Tiga", "Pengikut Empat", "Pengikut Lima"} {
		require.Contains(t, xml, nama)
	}
	require.Contains(t, xml, ">Pengikut Lima</w:t>")
	require.Contains(t, xml, "Pengikut :")
	// Lebih dari dua pengikut memakai padding lebih rapat agar tetap satu halaman.
	require.Contains(t, xml, `<w:top w:w="60" w:type="dxa"/>`)
	require.NotContains(t, xml, `w:type="page"`)
}
