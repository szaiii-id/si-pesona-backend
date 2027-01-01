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
	"si-pesona-backend/internal/utils/cuti"
)

const (
	sptFont = "Arial"

	sptPageWidth    = 11906
	sptMarginTop    = 794
	sptMarginBottom = 907
	sptMarginLeft   = 1417
	sptMarginRight  = 1417
	sptContentWidth = 9071

	sptKopLogoWidth  = 1247 // 22 mm
	sptKopTextWidth  = 6577 // 116 mm
	sptKopRightWidth = 1247 // 22 mm

	sptLabelWidth = 1020 // 18 mm
	sptColonWidth = 227  // 4 mm
	sptNoWidth    = 340  // 6 mm
	sptFieldWidth = 1020 // 18 mm

	sptParafWidth = 3855 // 68 mm
	sptGapWidth   = 1020 // 18 mm
	sptSignWidth  = 4196 // 74 mm
	sptLogoMaxEMU = int64(20 * 36000)
	sptClosingTab = 720 // 12,7 mm (0,5 inci / 1 tab standar Word)
)

var bulanIndo = map[time.Month]string{
	time.January:   "Januari",
	time.February:  "Februari",
	time.March:     "Maret",
	time.April:     "April",
	time.May:       "Mei",
	time.June:      "Juni",
	time.July:      "Juli",
	time.August:    "Agustus",
	time.September: "September",
	time.October:   "Oktober",
	time.November:  "November",
	time.December:  "Desember",
}

// FormatRentangTanggalIndo memformat rentang tanggal sesuai gaya surat resmi.
// Contoh: "8 Oktober 2026", "8 s.d. 10 Oktober 2026",
// "30 September s.d. 2 Oktober 2026", atau lintas tahun.
func FormatRentangTanggalIndo(mulai, selesai time.Time) string {
	if mulai.IsZero() && selesai.IsZero() {
		return ""
	}
	if selesai.IsZero() {
		selesai = mulai
	}
	if mulai.IsZero() {
		mulai = selesai
	}
	if mulai.Equal(selesai) {
		return cuti.FormatTanggalIndo(mulai)
	}
	if mulai.Year() == selesai.Year() && mulai.Month() == selesai.Month() {
		return fmt.Sprintf("%d s.d. %d %s %d",
			mulai.Day(), selesai.Day(), bulanIndo[selesai.Month()], selesai.Year())
	}
	if mulai.Year() == selesai.Year() {
		return fmt.Sprintf("%d %s s.d. %d %s %d",
			mulai.Day(), bulanIndo[mulai.Month()],
			selesai.Day(), bulanIndo[selesai.Month()], selesai.Year())
	}
	return fmt.Sprintf("%s s.d. %s",
		cuti.FormatTanggalIndo(mulai), cuti.FormatTanggalIndo(selesai))
}

func bersihkanUntukItem(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), ". ")
}

// SusunDaftarUntuk menyusun daftar poin "Untuk" dari data baru (untuk_items)
// dengan fallback ke field legacy (untuk). Tempat dan rentang tanggal
// ditambahkan ke poin terakhir tanpa menggandakan bagian yang sudah tertulis.
func SusunDaftarUntuk(st *entity.SuratTugas) []string {
	items := make([]string, 0, len(st.UntukItems)+1)
	for _, item := range st.UntukItems {
		if v := bersihkanUntukItem(item); v != "" {
			items = append(items, v)
		}
	}
	if len(items) == 0 {
		if v := bersihkanUntukItem(st.Untuk); v != "" {
			items = append(items, v)
		}
	}
	if len(items) == 0 {
		items = append(items, "Melaksanakan tugas")
	}
	lowerAll := strings.ToLower(strings.Join(items, " "))
	suffix := ""
	rangeText := FormatRentangTanggalIndo(st.TanggalMulai, st.TanggalSelesai)
	if rangeText != "" && !strings.Contains(lowerAll, strings.ToLower(rangeText)) {
		suffix += " pada Tanggal " + rangeText
	}
	tempat := strings.TrimRight(strings.TrimSpace(st.TempatTujuan), ". ")
	if tempat != "" && !strings.Contains(lowerAll, strings.ToLower(tempat)) {
		suffix += " di " + tempat
	}
	items[len(items)-1] += suffix
	for i := range items {
		if !strings.HasSuffix(items[i], ".") {
			items[i] += "."
		}
	}
	return items
}

// SusunParagrafUntuk menyusun paragraf "Untuk" untuk kompatibilitas tampilan
// satu uraian. Untuk multi-poin gunakan SusunDaftarUntuk.
func SusunParagrafUntuk(st *entity.SuratTugas) string {
	items := SusunDaftarUntuk(st)
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items, " ")
}

// FormatNIPIndo menormalkan NIP 18 digit menjadi format 8-6-1-3.
// Nilai non-18-digit dikembalikan apa adanya (trim) agar data lama tetap aman.
func FormatNIPIndo(value string) string {
	var digits strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if len(d) == 18 {
		return d[:8] + " " + d[8:14] + " " + d[14:15] + " " + d[15:]
	}
	return strings.TrimSpace(value)
}

func sptParagraph(text string, size int, bold, italic, underline bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Italic: italic, Underline: underline,
			Size: size, Font: sptFont,
		}},
	}
}

func sptLeft(text string) docgen.Paragraph {
	return sptParagraph(text, 22, false, false, false)
}

func sptTitle(text string) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: true, Underline: true, Size: 24, Font: sptFont,
		}},
		Align:       "center",
		SpaceBefore: 0,
		SpaceAfter:  30,
	}
}

func logoSizeSPT(data []byte) (int64, int64) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0
	}
	h := sptLogoMaxEMU
	w := h * int64(cfg.Width) / int64(cfg.Height)
	if w > sptLogoMaxEMU {
		w = sptLogoMaxEMU
		h = w * int64(cfg.Height) / int64(cfg.Width)
	}
	return w, h
}

// addKopSPT membuat kop 3 kolom (logo | teks | spacer) agar blok teks benar-benar
// berada di tengah kertas, bukan bergeser karena logo.
func addKopSPT(doc *docgen.Document, instansi *entity.PengaturanInstansi, logo []byte) {
	total := contentWidth(doc)
	logoCell := docgen.Cell{VAlign: "center"}
	if w, h := logoSizeSPT(logo); w > 0 && h > 0 {
		logoCell.Paragraphs = []docgen.Paragraph{{
			Align: "center",
			Runs: []docgen.Run{{
				Image: &docgen.ImageData{Data: logo, WidthEMU: w, HeightEMU: h, Name: "logo.png"},
			}},
		}}
	}

	textParagraphs := make([]docgen.Paragraph, 0, 5)
	addCentered := func(text string, size int, bold bool) {
		textParagraphs = append(textParagraphs, docgen.Paragraph{
			Align: "center",
			Runs: []docgen.Run{{
				Text: text, Bold: bold, Size: size, Font: sptFont,
			}},
		})
	}
	if v := strings.ToUpper(strings.TrimSpace(instansi.Pemprov)); v != "" {
		addCentered(v, 24, true)
	}
	if v := strings.ToUpper(strings.TrimSpace(instansi.Dinas)); v != "" {
		addCentered(v, 28, true)
	}
	if v := strings.TrimSpace(instansi.Alamat); v != "" {
		addCentered(v, 18, false)
	}
	if v := strings.TrimSpace(instansi.Telepon); v != "" {
		addCentered("Telepon: "+v, 18, false)
	}
	website := strings.TrimSpace(instansi.Website)
	email := strings.TrimSpace(instansi.Email)
	if website != "" || email != "" {
		runs := make([]docgen.Run, 0, 4)
		if website != "" {
			runs = append(runs,
				docgen.Run{Text: "Laman: ", Size: 18, Font: sptFont},
				docgen.Run{Text: website, Size: 18, Font: sptFont, Underline: true},
			)
		}
		if email != "" {
			if len(runs) > 0 {
				runs = append(runs, docgen.Run{Text: ", ", Size: 18, Font: sptFont})
			}
			runs = append(runs,
				docgen.Run{Text: "Pos-el: ", Size: 18, Font: sptFont},
				docgen.Run{Text: email, Size: 18, Font: sptFont, Underline: true},
			)
		}
		textParagraphs = append(textParagraphs, docgen.Paragraph{Runs: runs, Align: "center"})
	}
	if len(textParagraphs) == 0 {
		textParagraphs = append(textParagraphs, docgen.Paragraph{Align: "center"})
	}

	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{sptKopLogoWidth, total - sptKopLogoWidth - sptKopRightWidth, sptKopRightWidth},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				logoCell,
				{Paragraphs: textParagraphs, VAlign: "center"},
				{},
			},
		}},
		Border:       "none",
		CellPadding:  1,
		CellPaddingV: 0,
	})
	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:  60,
		SpaceAfter:   200,
		ExactLine:    20,
		BottomBorder: true,
		BorderSpace:  -1,
	})
}

func isDigitsOnly(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// normalizeNomorTampil memastikan segmen kode instansi pada nomor surat tampil
// kapital, termasuk untuk data lama yang mungkin tersimpan dengan huruf kecil.
func normalizeNomorTampil(nomor string) string {
	parts := strings.Split(nomor, "/")
	if len(parts) >= 4 {
		parts[2] = strings.ToUpper(strings.TrimSpace(parts[2]))
		return strings.Join(parts, "/")
	}
	if len(parts) == 3 && isDigitsOnly(strings.TrimSpace(parts[0])) &&
		isDigitsOnly(strings.TrimSpace(parts[2])) && !isDigitsOnly(strings.TrimSpace(parts[1])) {
		parts[1] = strings.ToUpper(strings.TrimSpace(parts[1]))
		return strings.Join(parts, "/")
	}
	return nomor
}

func nomorTampilSuratTugas(st *entity.SuratTugas) string {
	if st.NomorSurat != nil {
		if v := strings.TrimSpace(*st.NomorSurat); v != "" {
			return normalizeNomorTampil(v)
		}
	}
	return "........................................"
}

func cellParagraphs(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top", Borderless: true}
}

func emptyCell() docgen.Cell {
	return docgen.Cell{Borderless: true}
}

// RenderSuratTugas merender dokumen Surat Perintah Tugas sesuai format resmi.
func RenderSuratTugas(st *entity.SuratTugas, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: sptMarginTop, Right: sptMarginRight,
		Bottom: sptMarginBottom, Left: sptMarginLeft,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sptFont
	doc.DefaultSize = 22

	addKopSPT(doc, instansi, logo)

	doc.AddParagraph(sptTitle("SURAT PERINTAH TUGAS"))
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Nomor : " + nomorTampilSuratTugas(st),
			Bold: true, Italic: false, Size: 22, Font: sptFont,
		}},
		Align:      "center",
		SpaceAfter: 320,
	})

	total := sptContentWidth

	// Bagian Dasar: [label 18mm | : 4mm | - 6mm | isi 132mm].
	dasarItems := make([]string, 0, len(st.Dasar))
	for _, item := range st.Dasar {
		if v := strings.TrimSpace(item); v != "" {
			dasarItems = append(dasarItems, v)
		}
	}
	if len(dasarItems) == 0 {
		dasarItems = append(dasarItems, "")
	}
	dasarContentWidth := total - sptLabelWidth - sptColonWidth - sptNoWidth
	dasarRows := make([]docgen.Row, 0, len(dasarItems))
	for i, item := range dasarItems {
		label := ""
		colon := ""
		if i == 0 {
			label = "Dasar"
			colon = ":"
		}
		contentParagraph := docgen.Paragraph{
			Runs:  []docgen.Run{{Text: item, Size: 22, Font: sptFont}},
			Align: "both",
			Line:  240,
		}
		if i < len(dasarItems)-1 {
			contentParagraph.SpaceAfter = 260
		}
		dasarRows = append(dasarRows, docgen.Row{
			Cells: []docgen.Cell{
				cellParagraphs(sptLeft(label)),
				cellParagraphs(sptLeft(colon)),
				cellParagraphs(sptLeft("-")),
				cellParagraphs(contentParagraph),
			},
		})
	}
	doc.AddTable(docgen.Table{
		Width:        total,
		Columns:      []int{sptLabelWidth, sptColonWidth, sptNoWidth, dasarContentWidth},
		Rows:         dasarRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 20,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "MEMERINTAHKAN :", Bold: true, Size: 22, Font: sptFont}},
		Align:       "center",
		SpaceBefore: 360,
		SpaceAfter:  280,
	})

	// Bagian Kepada: [Kepada 18mm | : 4mm | 1. 6mm | field 18mm | : 4mm | nilai 110mm].
	kepadaValueWidth := total - sptLabelWidth - sptColonWidth - sptNoWidth - sptFieldWidth - sptColonWidth
	kepadaRows := make([]docgen.Row, 0, len(st.Peserta))
	for i, peserta := range st.Peserta {
		label := ""
		nomor := fmt.Sprintf("%d.", i+1)
		colon := ""
		if i == 0 {
			label = "Kepada"
			colon = ":"
		}
		fields := []struct{ label, value string }{
			{"Nama", strings.TrimSpace(peserta.Nama)},
			{"NIP", FormatNIPIndo(peserta.NIP)},
			{"Jabatan", strings.TrimSpace(peserta.Jabatan)},
		}
		if strings.TrimSpace(fields[2].value) == "" {
			fields[2].value = "-"
		}
		if peserta.PangkatGolongan != nil {
			if v := strings.TrimSpace(*peserta.PangkatGolongan); v != "" {
				fields = append(fields, struct{ label, value string }{"Pangkat", v})
			}
		}
		fieldParas := make([]docgen.Paragraph, 0, len(fields))
		colonParas := make([]docgen.Paragraph, 0, len(fields))
		valueParas := make([]docgen.Paragraph, 0, len(fields))
		for _, f := range fields {
			fieldParas = append(fieldParas, sptLeft(f.label))
			colonParas = append(colonParas, sptLeft(":"))
			valueParas = append(valueParas, sptLeft(f.value))
		}
		if i < len(st.Peserta)-1 {
			valueParas[len(valueParas)-1].SpaceAfter = 240
		}
		kepadaRows = append(kepadaRows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				cellParagraphs(sptLeft(label)),
				cellParagraphs(sptLeft(colon)),
				cellParagraphs(sptLeft(nomor)),
				cellParagraphs(fieldParas...),
				cellParagraphs(colonParas...),
				cellParagraphs(valueParas...),
			},
		})
	}
	if len(kepadaRows) == 0 {
		kepadaRows = append(kepadaRows, docgen.Row{
			Cells: []docgen.Cell{
				cellParagraphs(sptLeft("Kepada")),
				cellParagraphs(sptLeft(":")),
				cellParagraphs(sptLeft("-")),
				{ColSpan: 3, Borderless: true},
			},
		})
	}
	doc.AddTable(docgen.Table{
		Width:        total,
		Columns:      []int{sptLabelWidth, sptColonWidth, sptNoWidth, sptFieldWidth, sptColonWidth, kepadaValueWidth},
		Rows:         kepadaRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 10,
	})

	// Bagian Untuk: satu uraian [Untuk 18mm | : 4mm | isi 138mm];
	// multi-poin [Untuk 18mm | : 4mm | 1. 6mm | isi 132mm].
	untukItems := SusunDaftarUntuk(st)
	untukContentWidth := total - sptLabelWidth - sptColonWidth
	if len(untukItems) == 1 {
		untukLabel := sptLeft("Untuk")
		untukLabel.SpaceBefore = 300
		untukColon := sptLeft(":")
		untukColon.SpaceBefore = 300
		doc.AddTable(docgen.Table{
			Width:   total,
			Columns: []int{sptLabelWidth, sptColonWidth, untukContentWidth},
			Rows: []docgen.Row{{
				Cells: []docgen.Cell{
					cellParagraphs(untukLabel),
					cellParagraphs(untukColon),
					cellParagraphs(docgen.Paragraph{
						Runs:        []docgen.Run{{Text: untukItems[0], Size: 22, Font: sptFont}},
						Align:       "both",
						IndentLeft:  110,
						Line:        264,
						SpaceBefore: 300,
					}),
				},
			}},
			Border:       "none",
			CellPadding:  20,
			CellPaddingV: 40,
		})
	} else {
		isiWidth := total - sptLabelWidth - sptColonWidth - sptNoWidth
		rows := make([]docgen.Row, 0, len(untukItems))
		for i, item := range untukItems {
			label := ""
			colon := ""
			if i == 0 {
				label = "Untuk"
				colon = ":"
			}
			labelPara := sptLeft(label)
			colonPara := sptLeft(colon)
			nomorPara := sptLeft(fmt.Sprintf("%d.", i+1))
			contentPara := docgen.Paragraph{
				Runs:  []docgen.Run{{Text: item, Size: 22, Font: sptFont}},
				Align: "both",
				Line:  264,
			}
			if i == 0 {
				labelPara.SpaceBefore = 300
				colonPara.SpaceBefore = 300
				nomorPara.SpaceBefore = 300
				contentPara.SpaceBefore = 300
			}
			if i < len(untukItems)-1 {
				contentPara.SpaceAfter = 120
			}
			rows = append(rows, docgen.Row{
				Cells: []docgen.Cell{
					cellParagraphs(labelPara),
					cellParagraphs(colonPara),
					cellParagraphs(nomorPara),
					cellParagraphs(contentPara),
				},
			})
		}
		doc.AddTable(docgen.Table{
			Width:        total,
			Columns:      []int{sptLabelWidth, sptColonWidth, sptNoWidth, isiWidth},
			Rows:         rows,
			Border:       "none",
			CellPadding:  20,
			CellPaddingV: 40,
		})
	}

	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Demikian Surat Perintah Tugas ini dibuat untuk dilaksanakan sebagaimana mestinya.",
			Size: 22, Font: sptFont,
		}},
		Align:       "left",
		FirstLine:   sptClosingTab,
		SpaceBefore: 300,
		SpaceAfter:  380,
	})

	// Blok bawah: paraf hierarki | jarak 18mm | penetapan & tanda tangan.
	signature := []docgen.Paragraph{}
	ditetapkanDi := strings.TrimSpace(st.DitetapkanDi)
	ditetapkanText := "Ditetapkan di"
	if ditetapkanDi != "" {
		ditetapkanText += " " + ditetapkanDi
	}
	signature = append(signature, sptLeft(ditetapkanText))
	signature = append(signature, sptLeft("Pada tanggal, "+cuti.FormatTanggalIndo(st.TanggalSurat)))
	if label := strings.TrimSpace(st.PenandatanganLabel); label != "" {
		signature = append(signature, sptLeft(label+","))
	}
	signature = append(signature, docgen.Paragraph{SpaceAfter: 820})
	if v := strings.TrimSpace(st.PenandatanganNama); v != "" {
		signature = append(signature, sptParagraph(v, 22, true, false, true))
	}
	if st.PenandatanganPangkat != nil {
		if v := strings.TrimSpace(*st.PenandatanganPangkat); v != "" {
			signature = append(signature, sptLeft(v))
		}
	}
	if v := strings.TrimSpace(st.PenandatanganNIP); v != "" {
		signature = append(signature, sptLeft("NIP. "+FormatNIPIndo(v)))
	}

	leftCell := docgen.Cell{Borderless: true, VAlign: "top"}
	// Turunkan kotak paraf sekitar dua baris agar sejajar dengan baris label penandatangan.
	leftCell.Paragraphs = []docgen.Paragraph{
		{ExactLine: 240},
		{ExactLine: 240},
	}
	parafRows := make([]string, 0, len(st.ParafHierarki))
	for _, jabatan := range st.ParafHierarki {
		if v := strings.TrimSpace(jabatan); v != "" {
			parafRows = append(parafRows, v)
		}
	}
	if len(parafRows) > 0 {
		rows := []docgen.Row{{
			Cells: []docgen.Cell{{
				ColSpan: 2,
				Paragraphs: []docgen.Paragraph{{
					Runs:  []docgen.Run{{Text: "Paraf Hierarki", Size: 22, Font: sptFont}},
					Align: "center",
				}},
				VAlign: "center",
			}},
			Height: 380,
		}}
		for _, jabatan := range parafRows {
			rows = append(rows, docgen.Row{
				Cells: []docgen.Cell{
					{
						Paragraphs: []docgen.Paragraph{{
							Runs:  []docgen.Run{{Text: jabatan, Size: 22, Font: sptFont}},
							Align: "left",
						}},
						VAlign: "center",
					},
					{},
				},
				Height:    500,
				CantSplit: true,
			})
		}
		leftCell.Tables = []docgen.Table{{
			Width:        sptParafWidth,
			Columns:      []int{2555, sptParafWidth - 2555},
			Rows:         rows,
			Border:       "grid",
			CellPadding:  100,
			CellPaddingV: 40,
		}}
	}

	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{sptParafWidth, sptGapWidth, sptSignWidth},
		Rows: []docgen.Row{{
			CantSplit: true,
			Cells: []docgen.Cell{
				leftCell,
				emptyCell(),
				{Paragraphs: signature, Borderless: true, VAlign: "top"},
			},
		}},
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 0,
	})

	return doc.Bytes()
}
