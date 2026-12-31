package dokumen

import (
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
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

// SusunParagrafUntuk menyusun satu paragraf "Untuk" dari uraian tugas, tempat,
// dan rentang tanggal tanpa menggandakan bagian yang sudah tertulis di uraian.
func SusunParagrafUntuk(st *entity.SuratTugas) string {
	base := strings.TrimSpace(st.Untuk)
	base = strings.TrimRight(base, ". ")
	if base == "" {
		base = "Melaksanakan tugas"
	}
	lowerBase := strings.ToLower(base)
	suffix := ""
	rangeText := FormatRentangTanggalIndo(st.TanggalMulai, st.TanggalSelesai)
	if rangeText != "" && !strings.Contains(lowerBase, strings.ToLower(rangeText)) {
		suffix += " pada Tanggal " + rangeText
	}
	tempat := strings.TrimSpace(st.TempatTujuan)
	if tempat != "" && !strings.Contains(lowerBase, strings.ToLower(tempat)) {
		suffix += " di " + strings.TrimRight(tempat, ". ")
	}
	return base + suffix + "."
}

func titleSuratTugas(text string) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: true, Underline: true, Size: 24, Font: fontSerif,
		}},
		Align:       "center",
		SpaceBefore: 40,
		SpaceAfter:  30,
	}
}

func rightParagraph(text string, bold, underline bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Underline: underline, Size: 22, Font: fontSerif,
		}},
	}
}

func tanggalSuratTugas(st *entity.SuratTugas) string {
	if st.NomorSurat != nil {
		if v := strings.TrimSpace(*st.NomorSurat); v != "" {
			return v
		}
	}
	return "........................................"
}

// RenderSuratTugas merender dokumen Surat Perintah Tugas sesuai format resmi.
func RenderSuratTugas(st *entity.SuratTugas, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: 448, Right: 1440, Bottom: 567, Left: 1701, Header: 170, Footer: 709}
	doc.DefaultFont = fontSerif
	doc.DefaultSize = 22

	addKop(doc, instansi, logo)

	doc.AddParagraph(titleSuratTugas("SURAT PERINTAH TUGAS"))
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Nomor : " + tanggalSuratTugas(st), Bold: true, Italic: true, Size: 22, Font: fontSerif,
		}},
		Align:      "center",
		SpaceAfter: 160,
	})

	total := contentWidth(doc)
	labelWidth := 1050

	// Bagian Dasar.
	dasarParagraphs := make([]docgen.Paragraph, 0, len(st.Dasar))
	for _, item := range st.Dasar {
		text := strings.TrimSpace(item)
		if text == "" {
			continue
		}
		dasarParagraphs = append(dasarParagraphs, docgen.Paragraph{
			Runs:       []docgen.Run{{Text: "- " + text, Size: 22, Font: fontSerif}},
			Align:      "both",
			IndentLeft: 300,
			Hanging:    300,
			SpaceAfter: 100,
		})
	}
	if len(dasarParagraphs) == 0 {
		dasarParagraphs = append(dasarParagraphs, docgen.Paragraph{
			Runs:  []docgen.Run{{Text: "-", Size: 22, Font: fontSerif}},
			Align: "both",
		})
	}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{labelWidth, total - labelWidth},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{left("Dasar       :", 22, false)}},
				{Paragraphs: dasarParagraphs},
			},
		}},
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 0,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "MEMERINTAHKAN :", Bold: true, Size: 22, Font: fontSerif}},
		Align:       "center",
		SpaceBefore: 180,
		SpaceAfter:  80,
	})

	// Bagian Kepada: satu baris tabel per peserta agar CantSplit bekerja.
	kepadaWidths := []int{labelWidth, 420, 1000, 180, total - labelWidth - 420 - 1000 - 180}
	kepadaRows := make([]docgen.Row, 0, len(st.Peserta))
	for i, peserta := range st.Peserta {
		labelCell := ""
		if i == 0 {
			labelCell = "Kepada:"
		}
		nama := strings.TrimSpace(peserta.Nama)
		nip := strings.TrimSpace(peserta.NIP)
		jabatan := strings.TrimSpace(peserta.Jabatan)
		if jabatan == "" {
			jabatan = "-"
		}
		last := func(p docgen.Paragraph) docgen.Paragraph {
			p.SpaceAfter = 90
			return p
		}
		kepadaRows = append(kepadaRows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{last(left(labelCell, 22, false))}, VAlign: "top", Borderless: true},
				{Paragraphs: []docgen.Paragraph{last(left(fmt.Sprintf("%d.", i+1), 22, false))}, VAlign: "top", Borderless: true},
				{Paragraphs: []docgen.Paragraph{
					last(left("Nama", 22, false)),
					last(left("NIP", 22, false)),
					last(left("Jabatan", 22, false)),
				}, VAlign: "top", Borderless: true},
				{Paragraphs: []docgen.Paragraph{
					last(left(":", 22, false)),
					last(left(":", 22, false)),
					last(left(":", 22, false)),
				}, VAlign: "top", Borderless: true},
				{Paragraphs: []docgen.Paragraph{
					last(left(nama, 22, false)),
					last(left(nip, 22, false)),
					last(left(jabatan, 22, false)),
				}, VAlign: "top", Borderless: true},
			},
		})
	}
	if len(kepadaRows) == 0 {
		kepadaRows = append(kepadaRows, docgen.Row{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left("Kepada:", 22, false)}, Borderless: true},
			{Paragraphs: []docgen.Paragraph{left("-", 22, false)}, ColSpan: 4, Borderless: true},
		}})
	}
	doc.AddTable(docgen.Table{
		Width:        total,
		Columns:      kepadaWidths,
		Rows:         kepadaRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 0,
	})

	// Bagian Untuk.
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{labelWidth, total - labelWidth},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{left("Untuk       :", 22, false)}, VAlign: "top", Borderless: true},
				{
					Paragraphs: []docgen.Paragraph{{
						Runs:  []docgen.Run{{Text: SusunParagrafUntuk(st), Size: 22, Font: fontSerif}},
						Align: "both",
						Line:  264,
					}},
					VAlign: "top", Borderless: true,
				},
			},
		}},
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 40,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Demikian Surat Perintah Tugas Ini dibuat untuk dilaksanakan sebagaimana mestinya.",
			Size: 22, Font: fontSerif,
		}},
		Align:       "both",
		IndentLeft:  labelWidth,
		SpaceBefore: 100,
		SpaceAfter:  160,
	})

	// Blok bawah: paraf hierarki (kiri) dan tanda tangan (kanan).
	ditetapkanDi := strings.TrimSpace(st.DitetapkanDi)
	ditetapkanText := "Ditetapkan di"
	if ditetapkanDi != "" {
		ditetapkanText += " " + ditetapkanDi
	}
	signature := []docgen.Paragraph{
		rightParagraph(ditetapkanText, false, false),
		rightParagraph("Pada tanggal, "+cuti.FormatTanggalIndo(st.TanggalSurat), false, false),
	}
	if label := strings.TrimSpace(st.PenandatanganLabel); label != "" {
		signature = append(signature, rightParagraph(label+",", false, false))
	}
	signature = append(signature, docgen.Paragraph{SpaceAfter: 900})
	if v := strings.TrimSpace(st.PenandatanganNama); v != "" {
		signature = append(signature, rightParagraph(v, true, true))
	}
	if st.PenandatanganPangkat != nil {
		if v := strings.TrimSpace(*st.PenandatanganPangkat); v != "" {
			signature = append(signature, rightParagraph(v, false, false))
		}
	}
	if v := strings.TrimSpace(st.PenandatanganNIP); v != "" {
		signature = append(signature, rightParagraph("NIP. "+v, false, false))
	}

	leftWidth := 4450
	gapWidth := 300
	sigWidth := total - leftWidth - gapWidth
	leftCell := docgen.Cell{Borderless: true, VAlign: "top"}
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
					Runs:  []docgen.Run{{Text: "Paraf Hierarki", Size: 22, Font: fontSerif}},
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
							Runs:  []docgen.Run{{Text: jabatan, Size: 22, Font: fontSerif}},
							Align: "left",
						}},
						VAlign: "center",
					},
					{},
				},
				Height:    540,
				CantSplit: true,
			})
		}
		leftCell.Tables = []docgen.Table{{
			Width:        leftWidth,
			Columns:      []int{2950, leftWidth - 2950},
			Rows:         rows,
			Border:       "grid",
			CellPadding:  100,
			CellPaddingV: 40,
		}}
	}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{leftWidth, gapWidth, sigWidth},
		Rows: []docgen.Row{{
			CantSplit: true,
			Cells: []docgen.Cell{
				leftCell,
				{Borderless: true},
				{Paragraphs: signature, Borderless: true, VAlign: "top"},
			},
		}},
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 0,
	})

	return doc.Bytes()
}
