package dokumen

import (
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
)

const (
	sppdLembar2OuterWidth    = 9706
	sppdLembar2HalfWidth     = sppdLembar2OuterWidth / 2
	sppdLembar2InnerWidth    = 4633 // 4853 - 110 - 110
	sppdLembar2FontSize      = 18   // 9 pt
	sppdLembar2TitleSize     = 18   // 9 pt bold
	sppdLembar2ClauseSize    = 17   // 8,5 pt
	sppdLembar2SublabelSize  = 15   // 7,5 pt italic
	sppdLembar2Line          = 225
	sppdLembar2NameLine      = 220
	sppdLembar2SignGap       = 680 // 34 pt
	sppdLembar2DetailGap     = 720 // 36 pt
	sppdLembar2SignBeforeV   = 440 // 22 pt
	sppdLembar2SignBeforeV2  = 200 // 10 pt
	sppdLembar2Dots47        = 47
	sppdLembar2Dots55        = 55
	sppdLembar2DotsFallback  = 30
	sppdLembar2Color         = "000000"
	sppdLembar2PerhatianText = "PA/KPA yang menerbitkan SPD, pegawai yang melakukan perjalanan dinas, para pejabat yang mengesahkan tanggal berangkat/tiba, serta bendahara pengeluaran bertanggung jawab berdasarkan peraturan-peraturan Keuangan Negara apabila negara/daerah menderita rugi akibat kesalahan, kelalaian, dan kealpaannya."
	sppdLembar2PeriksaText   = "Telah diperiksa, dengan keterangan bahwa perjalanan tersebut di atas benar dilakukan atas perintahnya dan semata-mata untuk kepentingan jabatan dalam waktu yang sesingkat-singkatnya."
)

type sppdPenandatanganLembar2 struct {
	Label string
	Nama  string
	NIP   string
}

type sppdLembar2Penandatangan struct {
	Berangkat sppdPenandatanganLembar2
	Kembali   sppdPenandatanganLembar2
}

type sppdLembar2KVRow struct {
	Roman string
	Label []docgen.Paragraph
	Colon string
	Value []docgen.Paragraph
}

func sppdLembar2Run(text string, bold, italic bool, size int) docgen.Run {
	return docgen.Run{
		Text: text, Bold: bold, Italic: italic,
		Size: size, Font: sppdFont, Color: sppdLembar2Color,
	}
}

func sppdLembar2Paragraph(text string, bold, italic bool, size, line int) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{sppdLembar2Run(text, bold, italic, size)},
		Line: line,
	}
}

func sppdLembar2Dots(n int) string {
	return strings.Repeat(".", n)
}

func sppdLembar2Label(raw string) string {
	label := strings.TrimSpace(raw)
	label = strings.TrimRight(label, ", \t\r\n")
	label = strings.ToUpper(strings.TrimSpace(label))
	if label == "" {
		return sppdLembar2Dots(sppdLembar2DotsFallback)
	}
	return label + ","
}

func sppdLembar2NIPLine(raw string) string {
	v := strings.TrimSpace(raw)
	for {
		trimmed := strings.TrimSpace(v)
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "NIP."):
			v = strings.TrimSpace(trimmed[4:])
		case strings.HasPrefix(upper, "NIP "):
			v = strings.TrimSpace(trimmed[4:])
		case upper == "NIP":
			v = ""
		default:
			v = trimmed
			goto done
		}
	}
done:
	if v == "" {
		return "NIP. " + sppdLembar2Dots(sppdLembar2Dots55)
	}
	return "NIP. " + FormatNIPIndo(v)
}

func sppdAmbilPenandatanganLembar2(s *entity.Sppd) sppdLembar2Penandatangan {
	label := strings.TrimSpace(s.PenandatanganLabel)
	if label == "" {
		label = strings.TrimSpace(s.PALabel)
	}
	nama := strings.ToUpper(strings.TrimSpace(s.PenandatanganNama))
	if nama == "" {
		nama = sppdLembar2Dots(sppdLembar2DotsFallback)
	}
	nip := sppdLembar2NIPLine(s.PenandatanganNIP)
	blok := sppdPenandatanganLembar2{
		Label: sppdLembar2Label(label),
		Nama:  nama,
		NIP:   nip,
	}
	return sppdLembar2Penandatangan{Berangkat: blok, Kembali: blok}
}

func sppdLembar2Tanggal(t time.Time) string {
	return sppdValueOrDash(FormatRentangTanggalIndo(t, t))
}

func sppdLembar2LabelParagraphs(label, sublabel string) []docgen.Paragraph {
	paras := []docgen.Paragraph{sppdLembar2Paragraph(label, false, false, sppdLembar2FontSize, sppdLembar2Line)}
	if strings.TrimSpace(sublabel) != "" {
		paras = append(paras, sppdLembar2Paragraph(sublabel, false, true, sppdLembar2SublabelSize, sppdLembar2Line))
	}
	return paras
}

func sppdLembar2EmptyText() []docgen.Paragraph {
	return []docgen.Paragraph{sppdLembar2Paragraph("", false, false, sppdLembar2FontSize, sppdLembar2Line)}
}

func sppdLembar2KVTable(rows []sppdLembar2KVRow) docgen.Table {
	outRows := make([]docgen.Row, 0, len(rows))
	for _, row := range rows {
		label := row.Label
		if len(label) == 0 {
			label = sppdLembar2EmptyText()
		}
		value := row.Value
		if len(value) == 0 {
			value = sppdLembar2EmptyText()
		}
		outRows = append(outRows, docgen.Row{
			Cells: []docgen.Cell{
				{Paragraphs: sppdLembar2EmptyText(), VAlign: "top"},
				{Paragraphs: label, VAlign: "top"},
				{Paragraphs: sppdLembar2EmptyText(), VAlign: "top"},
				{Paragraphs: value, VAlign: "top"},
			},
		})
		if strings.TrimSpace(row.Roman) != "" {
			outRows[len(outRows)-1].Cells[0].Paragraphs = []docgen.Paragraph{
				sppdLembar2Paragraph(row.Roman, false, false, sppdLembar2FontSize, sppdLembar2Line),
			}
		}
		if strings.TrimSpace(row.Colon) != "" {
			outRows[len(outRows)-1].Cells[2].Paragraphs = []docgen.Paragraph{
				sppdLembar2Paragraph(row.Colon, false, false, sppdLembar2FontSize, sppdLembar2Line),
			}
		}
	}
	return docgen.Table{
		Width:           sppdLembar2InnerWidth,
		Columns:         []int{340, 1580, 160, 2553},
		Rows:            outRows,
		Border:          "none",
		CellPadding:     0,
		CellPaddingHSet: true,
		CellPaddingV:    10,
		CellPaddingVSet: true,
	}
}

func sppdLembar2ValueParagraphs(text string) []docgen.Paragraph {
	return []docgen.Paragraph{sppdLembar2Paragraph(text, false, false, sppdLembar2FontSize, sppdLembar2Line)}
}

func sppdLembar2SignatureBlock(p sppdPenandatanganLembar2, spaceBeforeLabel, gap int) []docgen.Paragraph {
	return []docgen.Paragraph{
		{
			Runs:        []docgen.Run{sppdLembar2Run(p.Label, false, false, sppdLembar2FontSize)},
			Align:       "center",
			Line:        sppdLembar2Line,
			SpaceBefore: spaceBeforeLabel,
		},
		{ExactLine: gap},
		{
			Runs:  []docgen.Run{sppdLembar2Run(p.Nama, true, false, sppdLembar2FontSize)},
			Align: "center",
			Line:  sppdLembar2NameLine,
		},
		{
			Runs:  []docgen.Run{sppdLembar2Run(p.NIP, false, false, sppdLembar2FontSize)},
			Align: "center",
			Line:  sppdLembar2NameLine,
		},
	}
}

func sppdLembar2ManualSignatureBlock() []docgen.Paragraph {
	dots := sppdLembar2Dots(sppdLembar2Dots55)
	return []docgen.Paragraph{
		{
			Runs:  []docgen.Run{sppdLembar2Run("Kepala "+dots, false, false, sppdLembar2FontSize)},
			Align: "center",
			Line:  sppdLembar2Line,
		},
		{ExactLine: sppdLembar2DetailGap},
		{
			Runs:  []docgen.Run{sppdLembar2Run("( "+dots+" )", false, false, sppdLembar2FontSize)},
			Align: "center",
			Line:  sppdLembar2NameLine,
		},
		{
			Runs:  []docgen.Run{sppdLembar2Run("NIP. "+dots, false, false, sppdLembar2FontSize)},
			Align: "center",
			Line:  sppdLembar2NameLine,
		},
	}
}

func sppdLembar2ManualRows(roman string) docgen.Table {
	dots := sppdLembar2Dots(sppdLembar2Dots47)
	return sppdLembar2KVTable([]sppdLembar2KVRow{
		{
			Roman: roman,
			Label: sppdLembar2LabelParagraphs("Tiba di", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(dots),
		},
		{
			Label: sppdLembar2LabelParagraphs("Pada tanggal", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(dots),
		},
		{},
	})
}

func sppdLembar2ManualRightRows() docgen.Table {
	dots := sppdLembar2Dots(sppdLembar2Dots47)
	return sppdLembar2KVTable([]sppdLembar2KVRow{
		{
			Label: sppdLembar2LabelParagraphs("Berangkat dari", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(dots),
		},
		{
			Label: sppdLembar2LabelParagraphs("Ke", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(dots),
		},
		{
			Label: sppdLembar2LabelParagraphs("Pada tanggal", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(dots),
		},
	})
}

func sppdLembar2KiriAtas(s *entity.Sppd) docgen.Table {
	return sppdLembar2KVTable([]sppdLembar2KVRow{
		{
			Roman: "I.",
			Label: sppdLembar2LabelParagraphs("Berangkat dari", "(Tempat Kedudukan)"),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(sppdValueOrDash(strings.TrimSpace(s.TempatBerangkat))),
		},
		{
			Label: sppdLembar2LabelParagraphs("Ke", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(sppdValueOrDash(strings.TrimSpace(s.TempatTujuan))),
		},
		{
			Label: sppdLembar2LabelParagraphs("Pada tanggal", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(sppdLembar2Tanggal(s.TanggalBerangkat)),
		},
	})
}

func sppdLembar2KiriTibaKembali(s *entity.Sppd) docgen.Table {
	return sppdLembar2KVTable([]sppdLembar2KVRow{
		{
			Roman: "V.",
			Label: sppdLembar2LabelParagraphs("Tiba kembali di", "(Tempat Kedudukan)"),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(sppdValueOrDash(strings.TrimSpace(s.TempatBerangkat))),
		},
		{
			Label: sppdLembar2LabelParagraphs("Pada tanggal", ""),
			Colon: ":",
			Value: sppdLembar2ValueParagraphs(sppdLembar2Tanggal(s.TanggalKembali)),
		},
	})
}

func addSppdLembar2(doc *docgen.Document, s *entity.Sppd) error {
	if s == nil {
		return fmt.Errorf("data SPPD kosong")
	}
	pa := sppdAmbilPenandatanganLembar2(s)
	if pa.Berangkat.Label == "" {
		pa.Berangkat = sppdPenandatanganLembar2{Label: sppdLembar2Dots(sppdLembar2DotsFallback), Nama: sppdLembar2Dots(sppdLembar2DotsFallback), NIP: "NIP. " + sppdLembar2Dots(sppdLembar2Dots55)}
	}
	if pa.Kembali.Label == "" {
		pa.Kembali = pa.Berangkat
	}

	spacerAfterTable := []docgen.Paragraph{{ExactLine: 80}}

	manualContentRow := func(roman string) docgen.Row {
		return docgen.Row{
			Height:    860,
			CantSplit: true,
			Cells: []docgen.Cell{
				{
					VAlign:         "top",
					NoBottomBorder: true,
					Tables:         []docgen.Table{sppdLembar2ManualRows(roman)},
					AfterTables:    spacerAfterTable,
				},
				{
					VAlign:         "top",
					NoBottomBorder: true,
					Tables:         []docgen.Table{sppdLembar2ManualRightRows()},
					AfterTables:    spacerAfterTable,
				},
			},
		}
	}
	manualSignatureRow := func() docgen.Row {
		return docgen.Row{
			Height:    1280,
			CantSplit: true,
			Cells: []docgen.Cell{
				{
					VAlign:      "top",
					NoTopBorder: true,
					Paragraphs:  sppdLembar2ManualSignatureBlock(),
				},
				{
					VAlign:      "top",
					NoTopBorder: true,
					Paragraphs:  sppdLembar2ManualSignatureBlock(),
				},
			},
		}
	}

	periksaParas := append(
		[]docgen.Paragraph{{
			Runs:       []docgen.Run{sppdLembar2Run(sppdLembar2PeriksaText, false, false, sppdLembar2FontSize)},
			Align:      "both",
			Line:       sppdLembar2Line,
			SpaceAfter: 80,
		}},
		sppdLembar2SignatureBlock(pa.Kembali, 0, sppdLembar2SignGap)...,
	)

	rows := []docgen.Row{
		// Baris 0: Bagian I.
		{
			Height:    2100,
			CantSplit: true,
			Cells: []docgen.Cell{
				{},
				{
					VAlign:      "top",
					Tables:      []docgen.Table{sppdLembar2KiriAtas(s)},
					AfterTables: sppdLembar2SignatureBlock(pa.Berangkat, 0, sppdLembar2SignGap),
				},
			},
		},
		// Baris 1-3: Bagian II, III, IV (konten dan tanda tangan dipisah agar sejajar).
		manualContentRow("II."),
		manualSignatureRow(),
		manualContentRow("III."),
		manualSignatureRow(),
		manualContentRow("IV."),
		manualSignatureRow(),
		// Baris 4: Bagian V (konten dan tanda tangan dipisah agar sejajar).
		{
			Height:    960,
			CantSplit: true,
			Cells: []docgen.Cell{
				{
					VAlign:         "top",
					NoBottomBorder: true,
					Tables:         []docgen.Table{sppdLembar2KiriTibaKembali(s)},
					AfterTables:    spacerAfterTable,
				},
				{
					VAlign:         "top",
					NoBottomBorder: true,
					Paragraphs:     periksaParas[:1],
				},
			},
		},
		{
			Height:    1360,
			CantSplit: true,
			Cells: []docgen.Cell{
				{
					VAlign:      "top",
					NoTopBorder: true,
					Paragraphs:  sppdLembar2SignatureBlock(pa.Kembali, 0, sppdLembar2SignGap),
				},
				{
					VAlign:      "top",
					NoTopBorder: true,
					Paragraphs:  sppdLembar2SignatureBlock(pa.Kembali, 0, sppdLembar2SignGap),
				},
			},
		},
		// Baris 5: Bagian VI.
		{
			Height:    840,
			CantSplit: true,
			Cells: []docgen.Cell{{
				ColSpan: 2,
				VAlign:  "top",
				Paragraphs: []docgen.Paragraph{
					sppdLembar2Paragraph("VI.   Catatan Lain-Lain", false, false, sppdLembar2FontSize, sppdLembar2Line),
				},
			}},
		},
		// Baris 6: Bagian VII.
		{
			Height:    860,
			CantSplit: true,
			Cells: []docgen.Cell{{
				ColSpan: 2,
				VAlign:  "top",
				Paragraphs: []docgen.Paragraph{
					sppdLembar2Paragraph("VII.  PERHATIAN:", true, false, sppdLembar2TitleSize, sppdLembar2Line),
					{
						Runs:  []docgen.Run{sppdLembar2Run(sppdLembar2PerhatianText, false, false, sppdLembar2ClauseSize)},
						Align: "both",
						Line:  sppdLembar2Line,
					},
				},
			}},
		},
	}

	doc.AddTable(docgen.Table{
		Width:           sppdLembar2OuterWidth,
		Columns:         []int{sppdLembar2HalfWidth, sppdLembar2HalfWidth},
		Rows:            rows,
		Border:          "grid",
		Align:           "center",
		CellPadding:     110,
		CellPaddingV:    65,
		CellPaddingVSet: true,
		CellPaddingHSet: true,
	})

	// Paragraf super kecil agar tidak muncul halaman kosong setelah tabel.
	doc.AddParagraph(docgen.Paragraph{
		ZeroSpacing: true,
		ExactLine:   20,
		Runs:        []docgen.Run{{Size: 2, Font: sppdFont, Color: sppdLembar2Color}},
	})
	return nil
}
