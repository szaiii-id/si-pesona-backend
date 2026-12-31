package dokumen

import (
	"fmt"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

func RenderRincianBiaya(r *entity.SppdRincianBiaya, sp *entity.Sppd, inst *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	if r == nil || sp == nil {
		return nil, fmt.Errorf("data rincian biaya kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: perjalananMarginTB, Bottom: perjalananMarginTB,
		Left: perjalananMarginSide, Right: perjalananMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = 18

	addKopSPT(doc, inst, logo)

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "RINCIAN BIAYA PERJALANAN DINAS", Bold: true, Size: 22, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 60,
	})
	if subjudul := rincianSubjudul(sp); subjudul != "" {
		doc.AddParagraph(docgen.Paragraph{
			Runs:  []docgen.Run{{Text: subjudul, Bold: true, Size: 20, Font: sppdFont}},
			Align: "center",
			Line:  240,
		})
	}
	doc.AddParagraph(docgen.Paragraph{SpaceAfter: 80})
	lampiran := strings.TrimSpace(sp.NomorLengkap)
	if lampiran == "" && sp.NomorUrut != nil {
		lampiran = fmt.Sprintf("%d", *sp.NomorUrut)
	}
	doc.AddParagraph(docgen.Paragraph{Runs: []docgen.Run{{Text: "Lampiran SPD Nomor : " + lampiran, Size: 18, Font: sppdFont}}})
	tglLampiran := cuti.FormatTanggalIndo(r.TanggalLampiran)
	if tglLampiran == "" {
		tglLampiran = "-"
	}
	doc.AddParagraph(docgen.Paragraph{Runs: []docgen.Run{{Text: "Tanggal : " + tglLampiran, Size: 18, Font: sppdFont}}, SpaceAfter: 200})

	// Tabel 4 kolom: No | Perincian biaya (Rp) | Jumlah (Rp) | Keterangan.
	cols := []int{640, 3550, 2200, 2682}
	headers := []string{"No", "Perincian biaya (Rp)", "Jumlah (Rp)", "Keterangan"}
	headerCells := make([]docgen.Cell, 0, len(headers))
	for _, h := range headers {
		headerCells = append(headerCells, docgen.Cell{
			Paragraphs: []docgen.Paragraph{{
				Align: "center",
				Runs:  []docgen.Run{{Text: h, Bold: true, Size: 17, Font: sppdFont}},
			}},
			VAlign: "center",
		})
	}
	rows := []docgen.Row{{Cells: headerCells, Height: 300}}
	if len(r.Items) == 0 {
		rows = append(rows, docgen.Row{Height: 300, Cells: []docgen.Cell{
			sppdCell(sppdParagraph("", false)),
			sppdCell(sppdParagraph("", false)),
			sppdCell(sppdParagraph("", false)),
			sppdCell(sppdParagraph("", false)),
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
			rincian = fmt.Sprintf("%s%s x %s", qtyText, satuan, cuti.FormatRupiah(it.TarifSatuan))
		}
		keterangan := uraian
		if keterangan == "" {
			keterangan = "-"
		}
		rows = append(rows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph(fmt.Sprintf("%d.", i+1), false)),
				sppdCell(sppdParagraph(rincian, false)),
				sppdCell(sppdParagraph(cuti.FormatRupiah(it.Jumlah), false)),
				sppdCell(sppdParagraph(keterangan, false)),
			},
		})
	}
	rows = append(rows, docgen.Row{
		CantSplit: true,
		Cells: []docgen.Cell{
			{
				ColSpan: 2,
				VAlign:  "center",
				Paragraphs: []docgen.Paragraph{{
					Align: "right",
					Runs:  []docgen.Run{{Text: "Jumlah", Bold: true, Size: 18, Font: sppdFont}},
				}},
			},
			sppdCell(sppdParagraph(cuti.FormatRupiah(r.TotalBiaya), true)),
			{Paragraphs: []docgen.Paragraph{sppdParagraph("", false)}},
		},
	})
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: cols, Rows: rows,
		Border: "grid", CellPadding: 80, CellPaddingV: 35,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "Terbilang : " + cuti.TerbilangRupiah(r.TotalBiaya), Italic: true, Size: 18, Font: sppdFont}},
		Align:       "left",
		Line:        220,
		SpaceBefore: 200,
		SpaceAfter:  220,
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

	bendaharaLines := []docgen.Paragraph{
		sppdParagraph("Telah dibayar sejumlah", false),
		sppdParagraph(cuti.FormatRupiah(r.TotalBiaya), false),
		sppdParagraph("Bendahara pengeluaran,", false),
		{ExactLine: perjalananSignSpace},
		sppdParagraph(strings.TrimSpace(r.BendaharaNama), true),
	}
	if nip := strings.TrimSpace(r.BendaharaNIP); nip != "" {
		bendaharaLines = append(bendaharaLines, sppdParagraph("NIP. "+FormatNIPIndo(nip), false))
	}

	tanggalLines := []docgen.Paragraph{}
	if tempatTanggal != "" {
		tanggalLines = append(tanggalLines, docgen.Paragraph{
			Align: "right",
			Runs:  []docgen.Run{{Text: tempatTanggal, Size: sppdFontSize, Font: sppdFont}},
			Line:  220,
		})
	}
	penerimaLines := append(tanggalLines,
		sppdParagraph("Telah menerima jumlah uang sebesar", false),
		sppdParagraph(cuti.FormatRupiah(r.TotalBiaya), false),
		sppdParagraph("yang menerima,", false),
		docgen.Paragraph{ExactLine: perjalananSignSpace},
		sppdParagraph(strings.TrimSpace(r.PenerimaNama), true),
		sppdParagraph(identitasPegawaiLine(r.PenerimaLabelIdentitas, r.PenerimaNomorIdentitas), false),
	)
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4536, 4536},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Borderless: true, VAlign: "top", Paragraphs: bendaharaLines},
				{Borderless: true, VAlign: "top", Paragraphs: penerimaLines},
			},
		}},
		Border: "none", CellPadding: 40, CellPaddingV: 10,
	})

	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:      200,
		SpaceAfter:       200,
		ExactLine:        20,
		BottomBorderThin: true,
		BorderSpace:      -1,
	})

	uangSemulaText := "-"
	sisaText := "-"
	if r.UangDibayarSemula != 0 {
		uangSemulaText = cuti.FormatRupiah(r.UangDibayarSemula)
	}
	if r.UangDibayarSemula != 0 && r.SisaKurangLebih != r.TotalBiaya {
		sisaText = cuti.FormatRupiah(r.SisaKurangLebih)
	}
	perhitunganLines := []docgen.Paragraph{
		sppdParagraph("Ditetapkan sejumlah : "+cuti.FormatRupiah(r.TotalBiaya), false),
		sppdParagraph("Uang telah dibayar semula : "+uangSemulaText, false),
		sppdParagraph("Sisa kurang/lebih : "+sisaText, false),
		sppdParagraph("Perhitungan SPD rampung", false),
	}
	paLines := []docgen.Paragraph{
		sppdParagraph("Pengguna anggaran,", false),
		{ExactLine: perjalananSignSpace},
		sppdParagraph(strings.TrimSpace(r.PANama), true),
	}
	if nip := strings.TrimSpace(r.PANIP); nip != "" {
		paLines = append(paLines, sppdParagraph("NIP. "+FormatNIPIndo(nip), false))
	}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4536, 4536},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Borderless: true, VAlign: "top", Paragraphs: perhitunganLines},
				{Borderless: true, VAlign: "top", Paragraphs: paLines},
			},
		}},
		Border: "none", CellPadding: 40, CellPaddingV: 10,
	})
	return doc.Bytes()
}

func rincianSubjudul(sp *entity.Sppd) string {
	maksud := strings.TrimSpace(sp.Maksud)
	tujuan := strings.TrimSpace(sp.TempatTujuan)
	lokasi := strings.TrimSpace(sp.LokasiTujuanLengkap)

	var parts []string
	if maksud != "" {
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
