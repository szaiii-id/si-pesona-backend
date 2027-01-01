package dokumen

import (
	"strings"
	"testing"

	"si-pesona-backend/internal/entity"

	"github.com/stretchr/testify/require"
)

func TestRenderLaporanPD_TataLetakResmi(t *testing.T) {
	inst := &entity.PengaturanInstansi{
		Pemprov: "PEMERINTAH CONTOH", Dinas: "DINAS CONTOH",
	}
	l := &entity.LaporanPD{
		ID: 1, SuratTugasID: 10,
		DasarItems:    []string{"DPA-SKPD Dinas Pariwisata Tahun Anggaran 2026", "Surat Tugas Nomor 800/1/DISPAR/2026"},
		TanggalTempat: "Surabaya, 14 s.d. 16 Desember 2026",
		Keperluan:     "Koordinasi dan konsultasi pengembangan destinasi pariwisata daerah",
		HasilLaporan:  "Kegiatan koordinasi berjalan lancar.",
		TindakLanjut:  "Menyusun rencana tindak lanjut.",
		PenandatanganPeserta: []entity.LaporanPenandatangan{
			{Nama: "Iwan Fitriady, SH, MH", Urutan: 1},
			{Nama: "Siti Rahmah, S.E.", Urutan: 2},
		},
		Foto: []entity.LaporanPDFoto{
			{ID: 1, Urutan: 1, KeteranganFoto: "Pembukaan rapat", MimeType: "image/png", Data: pngUji(t, 20, 10)},
			{ID: 2, Urutan: 2, KeteranganFoto: "Diskusi teknis", MimeType: "image/png", Data: pngUji(t, 20, 10)},
			{ID: 3, Urutan: 3, KeteranganFoto: "Penandatanganan", MimeType: "image/png", Data: pngUji(t, 20, 10)},
		},
	}
	data, err := RenderLaporanPD(l, nil, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	// Margin A4 2,0 cm atas/bawah dan 2,5 cm kiri/kanan.
	require.Contains(t, xml, `<w:pgMar w:top="1134" w:right="1417" w:bottom="1134" w:left="1417"`)

	// Judul dan tabel bagian I-IV 3 kolom tanpa border.
	require.Contains(t, xml, "LAPORAN PERJALANAN DINAS")
	require.Contains(t, xml, `<w:gridCol w:w="2400"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="220"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="6452"/>`)
	require.Contains(t, xml, "I. Dasar")
	require.Contains(t, xml, "II. Tanggal / Tempat")
	require.Contains(t, xml, "III. Keperluan")
	require.Contains(t, xml, "IV. Hasil")
	require.Contains(t, xml, "DPA-SKPD Dinas Pariwisata Tahun Anggaran 2026")
	require.Contains(t, xml, "Surat Tugas Nomor 800/1/DISPAR/2026")
	require.NotContains(t, xml, "1. DPA-SKPD")
	require.NotContains(t, xml, "II. Tanggal/Tempat")

	// Tipografi isi 11 pt, spasi 1,15x, rata kiri-kanan, dan jarak antarbagian.
	require.Contains(t, xml, `<w:sz w:val="22"/>`)
	require.Contains(t, xml, `w:line="276" w:lineRule="auto"`)
	require.Contains(t, xml, `w:after="80"`)
	require.Contains(t, xml, `w:after="100"`)
	require.Contains(t, xml, `w:jc w:val="both"/>`)
	require.Equal(t, 4, strings.Count(xml, `<w:b/><w:bCs/>`)) // 2 baris kop + judul laporan + judul lampiran; label bagian regular

	// Kalimat penutup selebar halaman dengan indentasi baris pertama.
	require.Contains(t, xml, "Demikian laporan hasil perjalanan dinas ini dibuat dan disampaikan, untuk diketahui dan menjadi bahan sebagaimana mestinya.")
	require.Contains(t, xml, `w:firstLine="567"`)

	// Blok tanda tangan: judul regular + keepNext, nama kiri, titik-titik, tinggi lega.
	require.Contains(t, xml, "Yang membuat laporan:")
	require.Contains(t, xml, "( .............................. )")
	require.NotContains(t, xml, "(               )")
	require.Contains(t, xml, `<w:gridCol w:w="4600"/>`)
	require.Contains(t, xml, `<w:gridCol w:w="4472"/>`)
	require.Equal(t, 2, strings.Count(xml, `<w:trHeight w:val="850" w:hRule="atLeast"/>`))

	// Halaman lampiran foto: satu page break, gambar keepNext agar menempel pada caption.
	require.Equal(t, 1, strings.Count(xml, `<w:br w:type="page"/>`))
	require.Contains(t, xml, "LAMPIRAN FOTO DOKUMENTASI")
	require.Contains(t, xml, "Pembukaan rapat")
	require.Contains(t, xml, "Penandatanganan")
	require.Equal(t, 4, strings.Count(xml, `<w:keepNext/>`)) // judul tanda tangan + 3 foto

	// Dokumen hitam-putih murni.
	require.NotContains(t, xml, "<w:shd")
}

func TestRenderLaporanPD_LampiranEmpatFotoTanpaHalamanKosong(t *testing.T) {
	inst := &entity.PengaturanInstansi{Pemprov: "PEMERINTAH CONTOH", Dinas: "DINAS CONTOH"}
	fotos := make([]entity.LaporanPDFoto, 0, 4)
	for i := 1; i <= 4; i++ {
		fotos = append(fotos, entity.LaporanPDFoto{
			ID: int64(i), Urutan: i, MimeType: "image/png", Data: pngUji(t, 20, 10),
			KeteranganFoto: "Foto dokumentasi " + itoaTest(i),
		})
	}
	l := &entity.LaporanPD{
		ID: 1, SuratTugasID: 10,
		DasarItems: []string{"Dasar"}, TanggalTempat: "Banjarbaru", Keperluan: "Keperluan",
		HasilLaporan: "Hasil", TindakLanjut: "Tindak lanjut",
		PenandatanganPeserta: []entity.LaporanPenandatangan{{Nama: "Peserta Satu", Urutan: 1}},
		Foto:                 fotos,
	}
	data, err := RenderLaporanPD(l, nil, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	require.Equal(t, 2, strings.Count(xml, `<w:br w:type="page"/>`))
	require.Equal(t, 2, strings.Count(xml, "LAMPIRAN FOTO DOKUMENTASI"))
	require.Equal(t, 4, strings.Count(xml, `<w:drawing>`))
	require.Equal(t, 5, strings.Count(xml, `<w:keepNext/>`)) // judul tanda tangan + 4 foto
	require.Contains(t, xml, `name="foto_4.png"`)
	require.Contains(t, xml, "Foto dokumentasi 4")
	// Caption foto terakhir tetap menjadi blok terakhir sebelum sectPr (tidak ada halaman kosong).
	require.Less(t, strings.LastIndex(xml, "Foto dokumentasi 4"), strings.Index(xml, "<w:sectPr>"))
	require.Contains(t, xml[strings.LastIndex(xml, "Foto dokumentasi 4"):], "Foto dokumentasi 4</w:t></w:r></w:p><w:sectPr>")
	require.NotContains(t, xml[strings.LastIndex(xml, "Foto dokumentasi 4"):], "<w:p/>")
}

func TestRenderLaporanPD_HasilPanjangDanBanyakPeserta(t *testing.T) {
	inst := &entity.PengaturanInstansi{Pemprov: "PEMERINTAH CONTOH", Dinas: "DINAS CONTOH"}
	peserta := make([]entity.LaporanPenandatangan, 0, 5)
	for i := 1; i <= 5; i++ {
		peserta = append(peserta, entity.LaporanPenandatangan{
			Nama: "Peserta " + itoaTest(i), Urutan: i,
		})
	}
	hasil := strings.Repeat("Kegiatan koordinasi dan konsultasi pengembangan destinasi pariwisata daerah berjalan lancar sesuai agenda. ", 18)
	hasil += "\nParagraf kedua hasil perjalanan dinas yang panjang untuk memastikan alur halaman."
	l := &entity.LaporanPD{
		ID: 1, SuratTugasID: 10,
		DasarItems:           []string{"DPA-SKPD 2026", "Surat Tugas 800/1/DISPAR/2026"},
		TanggalTempat:        "Surabaya, 14 s.d. 16 Desember 2026",
		Keperluan:            "Koordinasi program",
		HasilLaporan:         hasil,
		TindakLanjut:         "Menyusun rencana tindak lanjut dan melaporkan hasil kunjungan kepada Kepala Dinas.",
		PenandatanganPeserta: peserta,
	}
	data, err := RenderLaporanPD(l, nil, inst, nil)
	require.NoError(t, err)
	xml := bacaDocumentXML(t, data)

	require.Contains(t, xml, "Paragraf kedua hasil perjalanan dinas yang panjang untuk memastikan alur halaman.")
	require.Contains(t, xml, "Tindak lanjut: Menyusun rencana tindak lanjut dan melaporkan hasil kunjungan kepada Kepala Dinas.")
	// Hanya baris tanda tangan (5 peserta) yang memakai cantSplit; baris IV. Hasil boleh mengalir antarhalaman.
	require.Equal(t, 5, strings.Count(xml, `<w:cantSplit/>`))
	require.Equal(t, 5, strings.Count(xml, `<w:trHeight w:val="850" w:hRule="atLeast"/>`))
	for i := 1; i <= 5; i++ {
		require.Contains(t, xml, "Peserta "+itoaTest(i))
	}
}
