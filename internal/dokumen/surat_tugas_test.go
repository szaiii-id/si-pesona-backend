package dokumen

import (
	"strings"
	"testing"
	"time"

	"si-pesona-backend/internal/entity"
)

func contohSuratTugas() *entity.SuratTugas {
	urut := 1015
	nomor := "000.1.2.3/1015/DISPARCONTOH/2026"
	pengaju := "Kepala Bidang Pengembangan Destinasi"
	pangkat := "Pembina Utama Madya/IV.d"
	nip := "196812251998031004"
	return &entity.SuratTugas{
		ID:                   1,
		TahunSurat:           2026,
		NomorUrut:            &urut,
		NomorSurat:           &nomor,
		TanggalSurat:         time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC),
		Perihal:              "Koordinasi Sertifikasi Halal",
		Dasar:                []string{"DPA-SKPD Dinas Pariwisata Nomor 123 Tahun 2026", "Peraturan Menteri Pariwisata Nomor 6 Tahun 2025"},
		Untuk:                "Dalam Rangka Koordinasi dan Konsultasi Mengenai Prosedur Pembuatan Sertifikasi CHSE dan Sertifikasi Halal",
		TujuanDaerah:         "Surabaya",
		TempatTujuan:         "Dinas Kebudayaan dan Pariwisata Provinsi Jawa Timur, Jalan Wisata Menanggal, Kota Surabaya",
		TanggalMulai:         time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC),
		TanggalSelesai:       time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC),
		PengajuNama:          &pengaju,
		DitetapkanDi:         "Kertak Hanyar Kab. Banjar",
		PenandatanganLabel:   "PENGGUNA ANGGARAN",
		PenandatanganNama:    "Iwan Fitriady, S.H., M.H",
		PenandatanganPangkat: &pangkat,
		PenandatanganNIP:     nip,
		ParafHierarki:        []string{"Kepala Bidang Pengembangan Destinasi", "Kasi Pembinaan Usaha Pariwisata"},
		Peserta: []entity.SuratTugasPeserta{
			{ID: 1, PegawaiID: intPtr(1), Nama: "Rizaldy Firdaus, S.Pd", NIP: "19921014 202521 1 102", Jabatan: "Penata Layanan Operasional", Urutan: 1},
			{ID: 2, PegawaiID: intPtr(2), Nama: "Pegawai Kedua", NIP: "19900101 202001 1 001", Jabatan: "Analis Pariwisata", Urutan: 2},
		},
	}
}

func intPtr(v int) *int { return &v }

func TestRenderSuratTugas_FormatResmiDanWhiteLabel(t *testing.T) {
	inst := &entity.PengaturanInstansi{
		Pemprov:              "PEMERINTAH KABUPATEN CONTOH",
		Dinas:                "DINAS PARIWISATA DAN KEBUDAYAAN",
		Alamat:               "Jalan Contoh Nomor 1",
		Telepon:              "(0000) 123456",
		Website:              "https://contoh.go.id",
		Email:                "info@contoh.go.id",
		Kota:                 "Contoh",
		KodeKlasifikasiSurat: "800.1.02",
		KodeInstansiSurat:    "DISPARCONTOH",
	}
	st := contohSuratTugas()
	docx, err := RenderSuratTugas(st, inst, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, docx)
	lower := strings.ToLower(xml)
	if strings.Contains(lower, "kalsel") || strings.Contains(lower, "gubernur kalimantan") || strings.Contains(lower, "dispar/2026") {
		t.Fatalf("dokumen tidak boleh mengandung data instansi hardcode: %s", lower)
	}
	for _, want := range []string{
		"SURAT PERINTAH TUGAS",
		"Nomor : 000.1.2.3/1015/DISPARCONTOH/2026",
		"DPA-SKPD Dinas Pariwisata Nomor 123 Tahun 2026",
		"MEMERINTAHKAN :",
		">Kepada<",
		"Rizaldy Firdaus, S.Pd",
		"19921014 202521 1 102",
		"Penata Layanan Operasional",
		"Pegawai Kedua",
		">Untuk<",
		"8 s.d. 10 Oktober 2026",
		"Demikian Surat Perintah Tugas ini dibuat untuk dilaksanakan sebagaimana mestinya.",
		"Paraf Hierarki",
		"Kepala Bidang Pengembangan Destinasi",
		"Kasi Pembinaan Usaha Pariwisata",
		"Ditetapkan di Kertak Hanyar Kab. Banjar",
		"Pada tanggal, 2 Oktober 2026",
		"PENGGUNA ANGGARAN,",
		"Iwan Fitriady, S.H., M.H",
		"Pembina Utama Madya/IV.d",
		"NIP. 19681225 199803 1 004",
		"w:cantSplit",
		`w:u w:val="single"`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("dokumen tidak memuat %q", want)
		}
	}
	if strings.Contains(xml, "<w:drawing") {
		t.Fatal("logo kosong tidak boleh menghasilkan gambar/fallback logo")
	}
	// Tipografi dan margin A4 baru.
	if !strings.Contains(xml, `w:ascii="Arial" w:hAnsi="Arial"`) {
		t.Fatal("font utama harus Arial")
	}
	if !strings.Contains(xml, `<w:pgMar w:top="794" w:right="1417" w:bottom="907" w:left="1417"`) {
		t.Fatal("margin A4 harus 794/1417/907/1417 dxa")
	}
	nomorPara := paragrafDengan(xml, "Nomor : ")
	if nomorPara == "" {
		t.Fatal("paragraf Nomor tidak ditemukan")
	}
	if !strings.Contains(nomorPara, `<w:jc w:val="center"/>`) || !strings.Contains(nomorPara, `<w:b/>`) {
		t.Fatalf("Nomor harus center dan bold: %s", nomorPara)
	}
	if strings.Contains(nomorPara, `<w:i/>`) || strings.Contains(xml, `<w:i/>`) {
		t.Fatal("Nomor tidak boleh italic; tidak boleh ada w:i pada dokumen")
	}
	penutup := paragrafDengan(xml, "Demikian Surat Perintah Tugas ini dibuat")
	if penutup == "" {
		t.Fatal("paragraf penutup tidak ditemukan")
	}
	if !strings.Contains(penutup, `w:left="0"`) || !strings.Contains(penutup, `w:firstLine="720"`) {
		t.Fatal("penutup harus memakai left=0 dan firstLine=720 (12,7 mm)")
	}
	if !strings.Contains(penutup, `<w:jc w:val="left"/>`) || strings.Contains(penutup, `<w:jc w:val="both"/>`) {
		t.Fatal("alignment penutup harus left")
	}
	if !strings.Contains(penutup, `w:before="300"`) || !strings.Contains(penutup, `w:after="380"`) {
		t.Fatal("spacing penutup harus before=300 dan after=380")
	}
	if strings.Contains(xml, "Surat Perintah Tugas Ini") {
		t.Fatal("kata ini pada kalimat penutup harus huruf kecil")
	}
	if !strings.Contains(xml, `<w:gridCol w:w="3855"/><w:gridCol w:w="1020"/><w:gridCol w:w="4196"/>`) {
		t.Fatal("kolom paraf | gap 18mm | tanda tangan tidak sesuai")
	}
	// Titik dua terpisah di kolom sendiri, bukan spasi manual.
	if strings.Contains(xml, "Dasar  ") || strings.Contains(xml, "Untuk  ") {
		t.Fatal("label tidak boleh memakai spasi manual")
	}
	// Nilai spacing antarbagian sesuai acuan OOXML.
	for _, want := range []string{
		`w:before="60"`, `w:after="280"`, `w:space="0"`,
		`w:after="320"`, `w:after="260"`, `w:before="360"`,
		`w:after="240"`, `w:before="300"`,
		`w:before="300" w:after="380"`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("spacing %q tidak ditemukan", want)
		}
	}
	// Pastikan title/ nomor tetap benar setelah perubahan spacing.
	if !strings.Contains(nomorPara, `w:after="320"`) {
		t.Error("Nomor harus memiliki spacing after=320")
	}
	// Paragraf Untuk tidak boleh menggandakan tempat/tanggal.
	if strings.Count(xml, "8 s.d. 10 Oktober 2026") != 1 {
		t.Fatalf("rentang tanggal tidak boleh tercetak ganda")
	}
	if strings.Count(xml, "Dinas Kebudayaan dan Pariwisata Provinsi Jawa Timur") != 1 {
		t.Fatalf("tempat tujuan tidak boleh tercetak ganda")
	}
}

func TestFormatRentangDanSusunUntuk(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 0, 0, 0, 0, time.UTC) }
	if got := FormatRentangTanggalIndo(d(2026, 10, 8), d(2026, 10, 10)); got != "8 s.d. 10 Oktober 2026" {
		t.Fatalf("got %q", got)
	}
	if got := FormatRentangTanggalIndo(d(2026, 10, 8), d(2026, 10, 8)); got != "8 Oktober 2026" {
		t.Fatalf("got %q", got)
	}
	if got := FormatRentangTanggalIndo(d(2026, 9, 30), d(2026, 10, 2)); got != "30 September s.d. 2 Oktober 2026" {
		t.Fatalf("got %q", got)
	}
	st := contohSuratTugas()
	paragraf := SusunParagrafUntuk(st)
	if !strings.Contains(paragraf, "pada Tanggal 8 s.d. 10 Oktober 2026 di Dinas Kebudayaan") {
		t.Fatalf("paragraf tidak sesuai: %s", paragraf)
	}
	if !strings.HasSuffix(paragraf, ".") {
		t.Fatalf("paragraf harus diakhiri titik: %s", paragraf)
	}
	// Jika narasi sudah memuat tempat dan tanggal, jangan digandakan.
	st.Untuk = "Mengikuti rapat pada Tanggal 8 s.d. 10 Oktober 2026 di Dinas Kebudayaan dan Pariwisata Provinsi Jawa Timur, Jalan Wisata Menanggal, Kota Surabaya"
	paragraf = SusunParagrafUntuk(st)
	if strings.Count(paragraf, "8 s.d. 10 Oktober 2026") != 1 {
		t.Fatalf("tanggal ganda: %s", paragraf)
	}
	if strings.Count(paragraf, "Dinas Kebudayaan") != 1 {
		t.Fatalf("tempat ganda: %s", paragraf)
	}
}

func TestRenderSuratTugas_UntukMultiPoinBernomor(t *testing.T) {
	st := contohSuratTugas()
	st.Untuk = "Koordinasi program; Konsultasi pelaksanaan"
	st.UntukItems = []string{"Koordinasi program", "Konsultasi pelaksanaan"}
	docx, err := RenderSuratTugas(st, &entity.PengaturanInstansi{Dinas: "DINAS CONTOH"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, docx)
	for _, want := range []string{
		"Koordinasi program.",
		"Konsultasi pelaksanaan pada Tanggal 8 s.d. 10 Oktober 2026",
		">1.<",
		">2.<",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("dokumen tidak memuat %q", want)
		}
	}
	if strings.Count(xml, "8 s.d. 10 Oktober 2026") != 1 {
		t.Fatal("rentang tanggal pada multi-poin tidak boleh tercetak ganda")
	}
	daftar := SusunDaftarUntuk(st)
	if len(daftar) != 2 {
		t.Fatalf("jumlah poin salah: %#v", daftar)
	}
}

func TestRenderSuratTugas_TanpaNomorMenampilkanRuangKosongRapi(t *testing.T) {
	st := contohSuratTugas()
	st.NomorUrut = nil
	st.NomorSurat = nil
	docx, err := RenderSuratTugas(st, &entity.PengaturanInstansi{Dinas: "DINAS CONTOH"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, docx)
	if !strings.Contains(xml, "Nomor : ") || !strings.Contains(xml, "..........") {
		t.Fatal("nomor kosong harus menampilkan ruang kosong rapi")
	}
}

func TestRenderSuratTugas_DasarMultiBarisDanLabelKosong(t *testing.T) {
	st := contohSuratTugas()
	st.Dasar = []string{"Baris pertama\nBaris kedua"}
	st.PenandatanganLabel = ""
	docx, err := RenderSuratTugas(st, &entity.PengaturanInstansi{Dinas: "DINAS CONTOH"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, docx)
	if !strings.Contains(xml, "<w:br/>") {
		t.Fatal("multi-baris Dasar harus menghasilkan line break Word")
	}
	if !strings.Contains(xml, "Baris pertama") || !strings.Contains(xml, "Baris kedua") {
		t.Fatal("kedua baris Dasar harus dirender")
	}
	if strings.Contains(xml, "> ,</w:t>") {
		t.Fatal("label penandatangan kosong tidak boleh menyisakan koma liar")
	}
}
func paragrafDengan(xml, text string) string {
	start := strings.Index(xml, "<w:p>")
	for start >= 0 {
		end := strings.Index(xml[start:], "</w:p>")
		if end < 0 {
			return ""
		}
		para := xml[start : start+end+len("</w:p>")]
		if strings.Contains(para, text) {
			return para
		}
		next := strings.Index(xml[start+len("</w:p>"):], "<w:p>")
		if next < 0 {
			return ""
		}
		start = start + len("</w:p>") + next
	}
	return ""
}

func TestFormatNIPIndoDanNomorLamaKapital(t *testing.T) {
	if got := FormatNIPIndo("199210142025211102"); got != "19921014 202521 1 102" {
		t.Fatalf("format NIP salah: %q", got)
	}
	if got := FormatNIPIndo("19921014 202521 1 102"); got != "19921014 202521 1 102" {
		t.Fatalf("format NIP ber-spasi salah: %q", got)
	}
	if got := FormatNIPIndo("12345"); got != "12345" {
		t.Fatalf("NIP non-18 digit harus dipertahankan: %q", got)
	}
	if got := normalizeNomorTampil("000.1.2.3/1015/Dispar/2026"); got != "000.1.2.3/1015/DISPAR/2026" {
		t.Fatalf("kode instansi nomor lama harus kapital: %q", got)
	}
	st := contohSuratTugas()
	st.NomorSurat = strPtrTest("000.1.2.3/1015/Dispar/2026")
	docx, err := RenderSuratTugas(st, &entity.PengaturanInstansi{Dinas: "DINAS CONTOH"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	xml := extractDocumentXML(t, docx)
	if !strings.Contains(xml, "Nomor : 000.1.2.3/1015/DISPAR/2026") {
		t.Fatal("nomor lama dengan kode instansi huruf kecil harus ditampilkan kapital")
	}
}

func strPtrTest(v string) *string { return &v }
