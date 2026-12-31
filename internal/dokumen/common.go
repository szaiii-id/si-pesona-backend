package dokumen

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
	"time"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
)

const (
	fontSerif     = "Times New Roman"
	fontSymbol    = "Segoe UI Symbol"
	inchEMU       = 914400
	logoMaxHeight = int64(0.9 * inchEMU)
	logoMaxWidth  = int64(1.15 * inchEMU)
)

func contentWidth(doc *docgen.Document) int {
	return doc.PageWidth - doc.Margins.Left - doc.Margins.Right
}

func titleParagraph(text string) docgen.Paragraph {
	return docgen.Paragraph{
		Runs:       []docgen.Run{{Text: text, Bold: true, Size: 28, Font: fontSerif}},
		Align:      "center",
		SpaceAfter: 80,
	}
}

func centered(text string, size int, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs:  []docgen.Run{{Text: text, Bold: bold, Size: size, Font: fontSerif}},
		Align: "center",
	}
}

func left(text string, size int, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{Text: text, Bold: bold, Size: size, Font: fontSerif}},
	}
}

func provinsiFromPemprov(pemprov string) string {
	v := strings.ToUpper(strings.TrimSpace(pemprov))
	v = strings.TrimSpace(strings.TrimPrefix(v, "PEMERINTAH"))
	return v
}

func namaDinasLengkap(instansi *entity.PengaturanInstansi) string {
	dinas := strings.ToUpper(strings.TrimSpace(instansi.Dinas))
	prov := provinsiFromPemprov(instansi.Pemprov)
	if prov == "" {
		return dinas
	}
	if strings.Contains(dinas, prov) {
		return dinas
	}
	return strings.TrimSpace(dinas + " " + prov)
}

func kontakInstansi(instansi *entity.PengaturanInstansi) string {
	var parts []string
	if v := strings.TrimSpace(instansi.Telepon); v != "" {
		parts = append(parts, "Telepon: "+v)
	}
	if v := strings.TrimSpace(instansi.Website); v != "" {
		parts = append(parts, "Laman: "+v)
	}
	if v := strings.TrimSpace(instansi.Email); v != "" {
		parts = append(parts, "Pos-el: "+v)
	}
	return strings.Join(parts, "; ")
}

func logoSize(data []byte) (int64, int64) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0
	}
	h := logoMaxHeight
	w := h * int64(cfg.Width) / int64(cfg.Height)
	if w > logoMaxWidth {
		w = logoMaxWidth
		h = w * int64(cfg.Height) / int64(cfg.Width)
	}
	return w, h
}

func addKop(doc *docgen.Document, instansi *entity.PengaturanInstansi, logo []byte) {
	total := contentWidth(doc)
	var textParagraphs []docgen.Paragraph
	if v := strings.ToUpper(strings.TrimSpace(instansi.Pemprov)); v != "" {
		textParagraphs = append(textParagraphs, centered(v, 24, true))
	}
	if v := strings.ToUpper(strings.TrimSpace(instansi.Dinas)); v != "" {
		textParagraphs = append(textParagraphs, centered(v, 28, true))
	}
	if v := strings.TrimSpace(instansi.Alamat); v != "" {
		textParagraphs = append(textParagraphs, centered(v, 18, false))
	}
	if v := kontakInstansi(instansi); v != "" {
		textParagraphs = append(textParagraphs, centered(v, 18, false))
	}
	if len(textParagraphs) == 0 {
		textParagraphs = append(textParagraphs, centered("", 22, false))
	}

	if w, h := logoSize(logo); w > 0 && h > 0 {
		logoWidth := 1350
		logoCell := docgen.Cell{
			VAlign: "center",
			Paragraphs: []docgen.Paragraph{{
				Align: "center",
				Runs: []docgen.Run{{
					Image: &docgen.ImageData{Data: logo, WidthEMU: w, HeightEMU: h, Name: "logo.png"},
				}},
			}},
		}
		textCell := docgen.Cell{VAlign: "center", Paragraphs: textParagraphs}
		doc.AddTable(docgen.Table{
			Width:   total,
			Columns: []int{logoWidth, total - logoWidth},
			Rows:    []docgen.Row{{Cells: []docgen.Cell{logoCell, textCell}}},
			Border:  "none",
		})
	} else {
		doc.AddTable(docgen.Table{
			Width:   total,
			Columns: []int{total},
			Rows:    []docgen.Row{{Cells: []docgen.Cell{{Paragraphs: textParagraphs}}}},
			Border:  "none",
		})
	}
	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:  20,
		SpaceAfter:   140,
		BottomBorder: true,
	})
}

func nomorSurat(instansi *entity.PengaturanInstansi, pengajuan *entity.PengajuanCuti) string {
	kodeKlasifikasi := ""
	namaInstansi := ""
	nomor := ""
	tahun := 0
	if pengajuan != nil {
		kodeKlasifikasi = strings.TrimSpace(pengajuan.KodeKlasifikasiSurat)
		namaInstansi = strings.ToUpper(strings.TrimSpace(pengajuan.NamaInstansi))
		nomor = strings.TrimSpace(pengajuan.NomorSuratKeluar)
		tahun = pengajuan.TahunSurat
		if tahun == 0 && !pengajuan.TanggalSurat.IsZero() {
			tahun = pengajuan.TanggalSurat.Year()
		}
	}
	// Kompatibilitas data lama yang belum memiliki snapshot komponen nomor.
	if kodeKlasifikasi == "" && namaInstansi == "" && tahun == 0 && instansi != nil {
		kodeKlasifikasi = strings.TrimSpace(instansi.KodeKlasifikasiSurat)
		namaInstansi = strings.ToUpper(strings.TrimSpace(instansi.KodeInstansiSurat))
		if pengajuan != nil && !pengajuan.TanggalSurat.IsZero() {
			tahun = pengajuan.TanggalSurat.Year()
		}
	}
	if tahun == 0 {
		tahun = time.Now().Year()
	}
	if nomor == "" {
		nomor = "..........."
	}
	parts := make([]string, 0, 4)
	if kodeKlasifikasi != "" {
		parts = append(parts, kodeKlasifikasi)
	}
	parts = append(parts, nomor)
	if namaInstansi != "" {
		parts = append(parts, namaInstansi)
	}
	parts = append(parts, fmt.Sprintf("%d", tahun))
	return strings.Join(parts, "/")
}

func tanggalDenganKota(kota, tanggal string) string {
	kota = strings.TrimSpace(kota)
	if kota == "" {
		return tanggal
	}
	return kota + ", " + tanggal
}

func kategoriPegawaiText(data *Data) string {
	kategori := ""
	if data.PegawaiLengkap != nil {
		kategori = strings.ToUpper(strings.TrimSpace(data.PegawaiLengkap.GolonganKategori))
	}
	switch kategori {
	case "PPPK":
		return "Pegawai Pemerintah dengan Perjanjian Kerja"
	case "PJLP":
		return "Pegawai Jasa Layanan Publik"
	default:
		return "Pegawai Negeri Sipil"
	}
}
