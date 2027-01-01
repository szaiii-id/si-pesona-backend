package dokumen

import (
	"fmt"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
	"si-pesona-backend/internal/utils/nomorurut"
)

const (
	rincianFontSize   = 20 // 10 pt
	rincianMarginSide = 1100
	rincianMarginTB   = 794
	rincianDocWidth   = 11906 - 2*rincianMarginSide
	rincianSignSpace  = 1100
	rincianBlankNilai = "Rp .................................."
)

func rincianParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Size: rincianFontSize, Font: sppdFont,
		}},
		Line: 240,
	}
}

func rincianAligned(text string, bold bool, align string) docgen.Paragraph {
	p := rincianParagraph(text, bold)
	p.Align = align
	return p
}

func rincianIndented(text string, bold bool, indent int) docgen.Paragraph {
	p := rincianParagraph(text, bold)
	p.IndentLeft = indent
	return p
}

func rincianNameParagraphAt(text, align string, indent int) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: strings.ToUpper(strings.TrimSpace(text)),
			Bold: true, Underline: true, Size: rincianFontSize, Font: sppdFont,
		}},
		Align:      align,
		Line:       240,
		IndentLeft: indent,
	}
}

func rincianNameParagraph(text, align string) docgen.Paragraph {
	return rincianNameParagraphAt(text, align, 0)
}

func rincianRupiah(n int64) string {
	return cuti.FormatRupiah(n) + ",-"
}

func rincianCell(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top"}
}

func RenderRincianBiaya(r *entity.SppdRincianBiaya, sp *entity.Sppd, inst *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	if r == nil || sp == nil {
		return nil, fmt.Errorf("data rincian biaya kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: rincianMarginTB, Bottom: rincianMarginTB,
		Left: rincianMarginSide, Right: rincianMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = rincianFontSize

	addKopSPT(doc, inst, logo)

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "RINCIAN BIAYA PERJALANAN DINAS", Bold: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 80,
	})
	if subjudul := rincianSubjudul(sp); subjudul != "" {
		doc.AddParagraph(docgen.Paragraph{
			Runs:  []docgen.Run{{Text: subjudul, Bold: true, Size: rincianFontSize, Font: sppdFont}},
			Align: "center",
			Line:  240,
		})
	}
	doc.AddParagraph(docgen.Paragraph{ExactLine: 140})

	lampiran := strings.TrimSpace(sp.NomorLengkap)
	if lampiran == "" && sp.NomorUrut != nil {
		lampiran = nomorurut.Format(*sp.NomorUrut)
	}
	tglLampiran := cuti.FormatTanggalIndo(r.TanggalLampiran)
	if tglLampiran == "" {
		tglLampiran = "-"
	}
	metaRows := []docgen.Row{
		{Cells: []docgen.Cell{
			rincianCell(rincianParagraph("Lampiran SPD Nomor", false)),
			rincianCell(rincianParagraph(":", false)),
			rincianCell(rincianParagraph(lampiran, false)),
		}},
		{Cells: []docgen.Cell{
			rincianCell(rincianParagraph("Tanggal", false)),
			rincianCell(rincianParagraph(":", false)),
			rincianCell(rincianParagraph(tglLampiran, false)),
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        rincianDocWidth,
		Columns:      []int{2200, 180, rincianDocWidth - 2380},
		Rows:         metaRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 10,
	})
	doc.AddParagraph(docgen.Paragraph{ExactLine: 180})

	// Tabel utama 4 kolom: No | Perincian biaya (Rp) | Jumlah (Rp) | Keterangan.
	cols := []int{560, 2900, 1850, 4396}
	headerTexts := []string{"No", "Perincian biaya\n(Rp)", "Jumlah (Rp)", "Keterangan"}
	headerCells := make([]docgen.Cell, 0, len(headerTexts))
	for _, h := range headerTexts {
		headerCells = append(headerCells, docgen.Cell{
			VAlign: "center",
			Paragraphs: []docgen.Paragraph{{
				Align: "center",
				Runs:  []docgen.Run{{Text: h, Bold: true, Size: rincianFontSize, Font: sppdFont}},
				Line:  240,
			}},
		})
	}
	rows := []docgen.Row{{Cells: headerCells, Height: 420}}
	if len(r.Items) == 0 {
		rows = append(rows, docgen.Row{Height: 360, Cells: []docgen.Cell{
			rincianCell(rincianParagraph("", false)),
			rincianCell(rincianParagraph("", false)),
			rincianCell(rincianParagraph("", false)),
			rincianCell(rincianParagraph("", false)),
		}})
	}
	for i, it := range r.Items {
		uraian := strings.TrimSpace(it.UraianBiaya)
		rincian := uraian
		if it.Qty > 0 || it.TarifSatuan > 0 {
			qtyText := strings.TrimSpace(strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", it.Qty), "0"), "."))
			satuan := strings.TrimSpace(it.Satuan)
			if satuan != "" {
				satuan = " " + satuan
			}
			rincian = fmt.Sprintf("%s%s x %s", qtyText, satuan, rincianRupiah(it.TarifSatuan))
		}
		keterangan := uraian
		if keterangan == "" {
			keterangan = "-"
		}
		rows = append(rows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				rincianCell(rincianAligned(fmt.Sprintf("%d.", i+1), false, "center")),
				rincianCell(rincianParagraph(rincian, false)),
				rincianCell(rincianAligned(rincianRupiah(it.Jumlah), false, "right")),
				rincianCell(rincianParagraph(keterangan, false)),
			},
		})
	}
	rows = append(rows, docgen.Row{
		CantSplit: true,
		Cells: []docgen.Cell{
			{
				ColSpan: 2,
				VAlign:  "center",
				Paragraphs: []docgen.Paragraph{
					rincianAligned("Jumlah", true, "center"),
				},
			},
			{
				VAlign: "center",
				Paragraphs: []docgen.Paragraph{
					rincianAligned(rincianRupiah(r.TotalBiaya), true, "right"),
				},
			},
			{Paragraphs: []docgen.Paragraph{rincianParagraph("", false)}},
		},
	})
	doc.AddTable(docgen.Table{
		Width: rincianDocWidth, Columns: cols, Rows: rows,
		Border: "grid", CellPadding: 90, CellPaddingV: 80,
	})

	// Terbilang tegak; nominal huruf tebal; garis pemisah tipis di bawahnya.
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{
			{Text: "Terbilang : ", Size: rincianFontSize, Font: sppdFont},
			{Text: cuti.TerbilangRupiah(r.TotalBiaya), Bold: true, Size: rincianFontSize, Font: sppdFont},
		},
		Align:            "left",
		Line:             240,
		SpaceBefore:      200,
		SpaceAfter:       200,
		BottomBorderThin: true,
		BorderSpace:      4,
	})

	tglTT := r.TanggalLampiran
	if r.TanggalTandaTerima != nil && !r.TanggalTandaTerima.IsZero() {
		tglTT = *r.TanggalTandaTerima
	}
	tempatTanggal := strings.TrimSpace(r.KotaTandaTerima)
	if tanggal := cuti.FormatTanggalIndo(tglTT); tanggal != "" {
		if tempatTanggal != "" {
			tempatTanggal += ", " + tanggal
		} else {
			tempatTanggal = tanggal
		}
	}
	if tempatTanggal == "" {
		tempatTanggal = "... .......... " + fmt.Sprintf("%d", sp.TahunSurat)
	}

	// Blok tanda tangan atas: baris 1 teks/jabatan dengan vAlign bottom,
	// baris 2 ruang TTD + nama + identitas agar nama kiri dan kanan sejajar.
	leftTop := []docgen.Paragraph{
		rincianParagraph("Telah dibayar sejumlah", false),
		rincianParagraph(rincianRupiah(r.TotalBiaya), true),
		rincianParagraph("Bendahara pengeluaran,", false),
	}
	rightIndent := 400
	rightTop := []docgen.Paragraph{
		rincianIndented(tempatTanggal, false, rightIndent),
		rincianIndented("Telah menerima jumlah uang sebesar", false, rightIndent),
		rincianIndented(rincianRupiah(r.TotalBiaya), true, rightIndent),
		rincianIndented("yang menerima,", false, rightIndent),
	}
	bendaharaNameParas := []docgen.Paragraph{{ExactLine: rincianSignSpace}}
	bendaharaNameParas = append(bendaharaNameParas, rincianNameParagraph(r.BendaharaNama, "left"))
	if nip := strings.TrimSpace(r.BendaharaNIP); nip != "" {
		bendaharaNameParas = append(bendaharaNameParas, rincianParagraph("NIP. "+FormatNIPIndo(nip), false))
	}
	penerimaNameParas := []docgen.Paragraph{{ExactLine: rincianSignSpace}}
	penerimaNameParas = append(penerimaNameParas, rincianNameParagraphAt(r.PenerimaNama, "left", rightIndent))
	if strings.TrimSpace(r.PenerimaNomorIdentitas) != "" {
		penerimaNameParas = append(penerimaNameParas,
			rincianIndented(identitasPegawaiLine(r.PenerimaLabelIdentitas, r.PenerimaNomorIdentitas), false, rightIndent))
	}
	doc.AddTable(docgen.Table{
		Width: rincianDocWidth, Columns: []int{4950, 4756},
		Rows: []docgen.Row{
			{CantSplit: true, Cells: []docgen.Cell{
				{VAlign: "bottom", Paragraphs: leftTop},
				{VAlign: "bottom", Paragraphs: rightTop},
			}},
			{CantSplit: true, Cells: []docgen.Cell{
				{VAlign: "top", Paragraphs: bendaharaNameParas},
				{VAlign: "top", Paragraphs: penerimaNameParas},
			}},
		},
		Border: "none", CellPadding: 0, CellPaddingV: 0,
	})

	// Garis pemisah tipis antara blok tanda tangan atas dan blok perhitungan.
	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:      220,
		SpaceAfter:       200,
		ExactLine:        20,
		BottomBorderThin: true,
		BorderSpace:      -1,
	})

	// Judul perhitungan di tengah atas blok.
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Perhitungan SPD rampung", Bold: true, Size: rincianFontSize, Font: sppdFont}},
		Align:      "center",
		Line:       240,
		SpaceAfter: 180,
	})

	uangSemulaText := rincianBlankNilai
	sisaText := rincianBlankNilai
	if r.UangDibayarSemula != 0 {
		uangSemulaText = rincianRupiah(r.UangDibayarSemula)
		sisaText = rincianRupiah(r.SisaKurangLebih)
	}
	hitungRows := []docgen.Row{
		{Cells: []docgen.Cell{
			rincianCell(rincianParagraph("Ditetapkan sejumlah", false)),
			rincianCell(rincianParagraph(":", false)),
			rincianCell(rincianParagraph(rincianRupiah(r.TotalBiaya), false)),
		}},
		{Cells: []docgen.Cell{
			rincianCell(rincianParagraph("Uang telah dibayar semula", false)),
			rincianCell(rincianParagraph(":", false)),
			rincianCell(rincianParagraph(uangSemulaText, false)),
		}},
		{Cells: []docgen.Cell{
			rincianCell(rincianParagraph("Sisa kurang/lebih", false)),
			rincianCell(rincianParagraph(":", false)),
			rincianCell(rincianParagraph(sisaText, false)),
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        rincianDocWidth,
		Columns:      []int{3100, 180, 6426},
		Rows:         hitungRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 10,
	})

	// Pengguna anggaran di tengah bawah blok perhitungan.
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "Pengguna anggaran,", Size: rincianFontSize, Font: sppdFont}},
		Align:       "center",
		Line:        240,
		SpaceBefore: 340,
	})
	doc.AddParagraph(docgen.Paragraph{ExactLine: rincianSignSpace})
	doc.AddParagraph(rincianNameParagraph(r.PANama, "center"))
	if nip := strings.TrimSpace(r.PANIP); nip != "" {
		doc.AddParagraph(rincianAligned("NIP. "+FormatNIPIndo(nip), false, "center"))
	}
	return doc.Bytes()
}

func rincianSubjudul(sp *entity.Sppd) string {
	maksud := strings.TrimSpace(sp.Maksud)
	tujuan := strings.TrimSpace(sp.TempatTujuan)
	lokasi := strings.TrimSpace(sp.LokasiTujuanLengkap)

	var parts []string
	if maksud != "" {
		upper := strings.ToUpper(maksud)
		if !strings.HasPrefix(upper, "DALAM RANGKA") {
			maksud = "Dalam rangka " + maksud
		}
		parts = append(parts, maksud)
	}
	if tujuan != "" {
		parts = append(parts, "di "+tujuan)
	}
	if lokasi != "" && !strings.EqualFold(lokasi, tujuan) {
		if maksud == "" && tujuan == "" {
			parts = append(parts, lokasi)
		} else {
			parts = append(parts, "bertempat di "+lokasi)
		}
	}
	if !sp.TanggalBerangkat.IsZero() {
		tanggal := "pada tanggal " + cuti.FormatTanggalIndo(sp.TanggalBerangkat)
		if !sp.TanggalKembali.IsZero() && sp.TanggalKembali.Format("2006-01-02") != sp.TanggalBerangkat.Format("2006-01-02") {
			tanggal += " s.d. " + cuti.FormatTanggalIndo(sp.TanggalKembali)
		}
		parts = append(parts, tanggal)
	}
	return strings.ToUpper(strings.Join(parts, " "))
}
