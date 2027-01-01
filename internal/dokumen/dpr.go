package dokumen

import (
	"fmt"
	"strings"
	"time"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

const (
	dprMarginSide = 1100
	dprMarginTB   = 794
	dprDocWidth   = 11906 - 2*dprMarginSide
	dprFontSize   = 20 // 10 pt
	dprSignHeight = 1040
)

func dprParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{Text: text, Bold: bold, Size: dprFontSize, Font: sppdFont}},
		Line: 240,
	}
}

func dprAligned(text string, bold bool, align string) docgen.Paragraph {
	p := dprParagraph(text, bold)
	p.Align = align
	return p
}

func dprRupiah(n int64) string {
	return cuti.FormatRupiah(n) + ",-"
}

func dprNIPBersih(raw string) string {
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
		return ""
	}
	return FormatNIPIndo(v)
}

func dprNIPValue(raw string) string {
	v := dprNIPBersih(raw)
	if v == "" {
		return "-"
	}
	return v
}

func dprNIPLine(raw string) string {
	v := dprNIPBersih(raw)
	if v == "" {
		return ""
	}
	return "NIP. " + v
}

func dprLabelPA(raw string) string {
	return sppdLembar2Label(raw)
}

func dprNama(raw string) string {
	v := strings.ToUpper(strings.TrimSpace(raw))
	if v == "" {
		return strings.Repeat(".", 30)
	}
	return v
}

func dprTanggalIndo(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	v := cuti.FormatTanggalIndo(t)
	if v == "" {
		return "-"
	}
	return v
}

func dprQtyText(qty float64) string {
	v := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", qty), "0"), ".")
	if v == "" {
		return "0"
	}
	return v
}

func dprUraianItem(it entity.SppdRincianBiayaItem) string {
	uraian := strings.TrimSpace(it.UraianBiaya)
	if uraian == "" {
		uraian = strings.TrimSpace(it.Keterangan)
	}
	if uraian == "" {
		uraian = "-"
	}
	satuan := strings.TrimSpace(it.Satuan)
	if it.Qty > 1 || satuan != "" {
		detail := dprQtyText(it.Qty)
		if satuan != "" {
			detail += " " + satuan
		}
		detail += " x " + dprRupiah(it.TarifSatuan)
		uraian = fmt.Sprintf("%s (%s)", uraian, detail)
	}
	return uraian
}

func dprItemTableRowNo(i int) docgen.Paragraph {
	return dprAligned(fmt.Sprintf("%d.", i), false, "center")
}

func dprSignatureDate(r *entity.SppdRincianBiaya, sp *entity.Sppd) string {
	kota := strings.TrimSpace(r.KotaTandaTerima)
	if kota == "" {
		kota = strings.TrimSpace(sp.TempatDikeluarkan)
	}
	tgl := r.TanggalLampiran
	if tgl.IsZero() {
		tgl = sp.TanggalDikeluarkan
	}
	tanggal := dprTanggalIndo(tgl)
	if tanggal == "-" && sp.TahunSurat > 0 {
		tanggal = fmt.Sprintf("... .......... %d", sp.TahunSurat)
	}
	if kota != "" {
		return kota + ", " + tanggal
	}
	return tanggal
}

func dprPANama(r *entity.SppdRincianBiaya, sp *entity.Sppd) string {
	v := strings.TrimSpace(r.PANama)
	if v == "" {
		v = strings.TrimSpace(sp.PenandatanganNama)
	}
	return dprNama(v)
}

func dprPANIP(r *entity.SppdRincianBiaya, sp *entity.Sppd) string {
	v := strings.TrimSpace(r.PANIP)
	if v == "" {
		v = strings.TrimSpace(sp.PenandatanganNIP)
	}
	return dprNIPLine(v)
}

func dprPALabel(r *entity.SppdRincianBiaya, sp *entity.Sppd) string {
	v := strings.TrimSpace(r.PALabel)
	if v == "" {
		v = strings.TrimSpace(sp.PALabel)
	}
	return dprLabelPA(v)
}

func RenderDPR(r *entity.SppdRincianBiaya, sp *entity.Sppd, inst *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	if r == nil || sp == nil {
		return nil, fmt.Errorf("data rincian biaya kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	items := make([]entity.SppdRincianBiayaItem, 0, len(r.Items))
	var total int64
	for _, it := range r.Items {
		if !it.IsPengeluaranRiil {
			continue
		}
		items = append(items, it)
		total += it.Jumlah
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("tidak ada item pengeluaran riil pada rincian biaya ini")
	}

	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: dprMarginTB, Bottom: dprMarginTB,
		Left: dprMarginSide, Right: dprMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = dprFontSize

	// 1. Kop surat white-label (tabel 1247 | 7212 | 1247 + garis ganda).
	addKopSPT(doc, inst, logo)

	// 2. Judul.
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "DAFTAR PENGELUARAN RIIL", Bold: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 80,
		SpaceAfter:  280,
	})

	// 3. Identitas pelaksana dari snapshot SPPD.
	doc.AddParagraph(dprParagraph("Yang bertanda tangan di bawah ini:", false))
	namaPelaksana := strings.TrimSpace(sp.PegawaiNama)
	if namaPelaksana == "" {
		namaPelaksana = "-"
	}
	jabatan := strings.TrimSpace(sp.PegawaiJabatan)
	if jabatan == "" {
		jabatan = "-"
	}
	identitasRows := []docgen.Row{
		{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{dprParagraph("Nama", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(":", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(namaPelaksana, true)}, VAlign: "top"},
		}},
		{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{dprParagraph("NIP", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(":", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(dprNIPValue(sp.PegawaiNomorIdentitas), false)}, VAlign: "top"},
		}},
		{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{dprParagraph("Jabatan", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(":", false)}, VAlign: "top"},
			{Paragraphs: []docgen.Paragraph{dprParagraph(jabatan, false)}, VAlign: "top"},
		}},
	}
	doc.AddTable(docgen.Table{
		Width:           dprDocWidth,
		Columns:         []int{1800, 200, dprDocWidth - 2000},
		Rows:            identitasRows,
		Border:          "none",
		CellPadding:     0,
		CellPaddingHSet: true,
		CellPaddingV:    0,
		CellPaddingVSet: true,
	})

	// 4. Kalimat rujukan SPD.
	nomorSPD := strings.TrimSpace(sp.NomorLengkap)
	if nomorSPD == "" {
		nomorSPD = "-"
	}
	tglSPD := dprTanggalIndo(sp.TanggalDikeluarkan)
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: fmt.Sprintf("Berdasarkan Surat Perjalanan Dinas (SPD) Nomor %s tanggal %s, bersama ini kami menyatakan dengan sesungguhnya bahwa:", nomorSPD, tglSPD),
			Size: dprFontSize, Font: sppdFont,
		}},
		Align:       "both",
		SpaceBefore: 240,
		SpaceAfter:  160,
		Line:        276,
	})

	// 5. Poin 1.
	dprPoint := func(no, text string) {
		doc.AddTable(docgen.Table{
			Width: dprDocWidth, Columns: []int{380, dprDocWidth - 380},
			Border:          "none",
			CellPadding:     0,
			CellPaddingHSet: true,
			CellPaddingV:    0,
			CellPaddingVSet: true,
			Rows: []docgen.Row{{Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{dprParagraph(no, false)}, VAlign: "top"},
				{
					Paragraphs: []docgen.Paragraph{{
						Runs:  []docgen.Run{{Text: text, Size: dprFontSize, Font: sppdFont}},
						Align: "both",
						Line:  240,
					}},
					VAlign: "top",
				},
			}}},
		})
	}
	dprPoint("1.", "Biaya transportasi pegawai dan/atau biaya penginapan di bawah ini tidak dapat diperoleh bukti-bukti pengeluarannya, yang meliputi:")
	// Pemisah paragraf agar tabel poin 1 tidak menempel/merge dengan tabel item.
	doc.AddParagraph(docgen.Paragraph{ExactLine: 80})

	// 6. Tabel item pengeluaran riil: No | Uraian | Jumlah (Rp).
	headerCells := []docgen.Cell{
		{VAlign: "center", Paragraphs: []docgen.Paragraph{dprAligned("No", true, "center")}},
		{VAlign: "center", Paragraphs: []docgen.Paragraph{dprAligned("Uraian", true, "center")}},
		{VAlign: "center", Paragraphs: []docgen.Paragraph{dprAligned("Jumlah (Rp)", true, "center")}},
	}
	rows := []docgen.Row{{Header: true, CantSplit: true, Cells: headerCells}}
	for i, it := range items {
		rows = append(rows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				{VAlign: "top", Paragraphs: []docgen.Paragraph{dprItemTableRowNo(i + 1)}},
				{VAlign: "top", Paragraphs: []docgen.Paragraph{dprParagraph(dprUraianItem(it), false)}},
				{VAlign: "top", Paragraphs: []docgen.Paragraph{dprAligned(dprRupiah(it.Jumlah), false, "right")}},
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
					dprAligned("Jumlah", true, "right"),
				},
			},
			{
				VAlign: "center",
				Paragraphs: []docgen.Paragraph{
					dprAligned(dprRupiah(total), true, "right"),
				},
			},
		},
	})
	doc.AddTable(docgen.Table{
		Width:        dprDocWidth,
		Columns:      []int{600, 6706, 2400},
		Rows:         rows,
		Border:       "grid",
		CellPadding:  110,
		CellPaddingV: 80,
	})

	// 7. Terbilang dengan garis tipis.
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{
			{Text: "Terbilang : ", Size: dprFontSize, Font: sppdFont},
			{Text: cuti.TerbilangRupiah(total), Bold: true, Size: dprFontSize, Font: sppdFont},
		},
		Align:            "left",
		Line:             240,
		SpaceBefore:      160,
		SpaceAfter:       240,
		BottomBorderThin: true,
		BorderSpace:      4,
	})

	// 8. Poin 2.
	dprPoint("2.", "Jumlah uang tersebut di atas benar-benar dikeluarkan untuk pelaksanaan perjalanan dinas dimaksud dan apabila di kemudian hari terdapat kelebihan pembayaran, kami bersedia menyetorkan kembali kelebihan tersebut ke Kas Daerah.")

	// 9. Penutup; keepNext agar menempel pada blok tanda tangan.
	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Demikian pernyataan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.",
			Size: dprFontSize, Font: sppdFont,
		}},
		Align:       "both",
		Line:        240,
		SpaceBefore: 200,
		SpaceAfter:  400,
		KeepNext:    true,
	})

	// 10. Tanda tangan 2 kolom, sejajar per baris.
	paNama := dprPANama(r, sp)
	paNIP := dprPANIP(r, sp)
	pelaksanaNama := dprNama(sp.PegawaiNama)
	pelaksanaNIP := dprNIPLine(sp.PegawaiNomorIdentitas)

	emptyKeep := []docgen.Paragraph{{KeepNext: true}}
	leftHeader := []docgen.Paragraph{
		{Runs: []docgen.Run{{Text: "Mengetahui / Menyetujui,", Size: dprFontSize, Font: sppdFont}}, Align: "center", Line: 240, KeepNext: true},
		{Runs: []docgen.Run{{Text: dprPALabel(r, sp), Size: dprFontSize, Font: sppdFont}}, Align: "center", Line: 240, KeepNext: true},
	}
	rightHeader := []docgen.Paragraph{
		{Runs: []docgen.Run{{Text: "Pelaksana SPD,", Size: dprFontSize, Font: sppdFont}}, Align: "center", Line: 240, KeepNext: true},
	}
	leftSign := []docgen.Paragraph{
		{Runs: []docgen.Run{{Text: paNama, Bold: true, Underline: true, Size: dprFontSize, Font: sppdFont}}, Align: "center", Line: 240},
	}
	if paNIP != "" {
		leftSign = append(leftSign, dprAligned(paNIP, false, "center"))
	}
	rightSign := []docgen.Paragraph{
		{Runs: []docgen.Run{{Text: pelaksanaNama, Bold: true, Underline: true, Size: dprFontSize, Font: sppdFont}}, Align: "center", Line: 240},
	}
	if pelaksanaNIP != "" {
		rightSign = append(rightSign, dprAligned(pelaksanaNIP, false, "center"))
	}

	signRows := []docgen.Row{
		{CantSplit: true, Cells: []docgen.Cell{
			{VAlign: "bottom", Paragraphs: emptyKeep},
			{VAlign: "bottom", Paragraphs: []docgen.Paragraph{{
				Runs:     []docgen.Run{{Text: dprSignatureDate(r, sp), Size: dprFontSize, Font: sppdFont}},
				Align:    "center",
				Line:     240,
				KeepNext: true,
			}}},
		}},
		{CantSplit: true, Cells: []docgen.Cell{
			{VAlign: "bottom", Paragraphs: leftHeader},
			{VAlign: "bottom", Paragraphs: rightHeader},
		}},
		{Height: dprSignHeight, CantSplit: true, Cells: []docgen.Cell{
			{VAlign: "top", Paragraphs: emptyKeep},
			{VAlign: "top", Paragraphs: emptyKeep},
		}},
		{CantSplit: true, Cells: []docgen.Cell{
			{VAlign: "top", Paragraphs: leftSign},
			{VAlign: "top", Paragraphs: rightSign},
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        dprDocWidth,
		Columns:      []int{dprDocWidth / 2, dprDocWidth - dprDocWidth/2},
		Rows:         signRows,
		Border:       "none",
		CellPadding:  60,
		CellPaddingV: 20,
	})

	return doc.Bytes()
}
