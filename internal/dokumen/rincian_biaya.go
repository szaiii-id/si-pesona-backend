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
	if lokasi := strings.TrimSpace(sp.LokasiTujuanLengkap); lokasi != "" {
		doc.AddParagraph(docgen.Paragraph{
			Runs:  []docgen.Run{{Text: strings.ToUpper(lokasi), Bold: true, Size: 20, Font: sppdFont}},
			Align: "center",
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
	doc.AddParagraph(docgen.Paragraph{Runs: []docgen.Run{{Text: "Tanggal : " + tglLampiran, Size: 18, Font: sppdFont}}, SpaceAfter: 100})

	// Tabel 4 kolom: No | Perincian biaya (Rp) | Jumlah (Rp) | Keterangan.
	cols := []int{620, 3650, 2200, 2602}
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
		rincianLines := []string{strings.TrimSpace(it.UraianBiaya)}
		if it.Qty > 0 || it.TarifSatuan > 0 {
			qtyText := strings.TrimSpace(strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", it.Qty), "0"), "."))
			rincianLines = append(rincianLines, fmt.Sprintf("%s %s x %s", qtyText, strings.TrimSpace(it.Satuan), cuti.FormatRupiah(it.TarifSatuan)))
		}
		rows = append(rows, docgen.Row{
			CantSplit: true,
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph(fmt.Sprintf("%d.", i+1), false)),
				sppdLinesCell(rincianLines...),
				sppdCell(sppdParagraph(cuti.FormatRupiah(it.Jumlah), false)),
				sppdCell(sppdParagraph(strings.TrimSpace(it.Keterangan), false)),
			},
		})
	}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: cols, Rows: rows,
		Border: "grid", CellPadding: 80, CellPaddingV: 35,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "Jumlah : " + cuti.FormatRupiah(r.TotalBiaya), Bold: true, Size: 18, Font: sppdFont}},
		Align:       "right",
		SpaceBefore: 80,
	})
	doc.AddParagraph(docgen.Paragraph{
		Runs:  []docgen.Run{{Text: "Terbilang : " + cuti.TerbilangRupiah(r.TotalBiaya), Italic: true, Size: 18, Font: sppdFont}},
		Align: "left",
		Line:  220,
	})

	signTop := []docgen.Row{{
		Cells: []docgen.Cell{
			docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: []docgen.Paragraph{
				sppdParagraph("Bendahara pengeluaran", false),
				{ExactLine: 520},
				sppdParagraph(strings.TrimSpace(r.BendaharaNama), true),
				sppdParagraph("NIP. "+FormatNIPIndo(strings.TrimSpace(r.BendaharaNIP)), false),
			}},
			docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: []docgen.Paragraph{
				sppdParagraph("yang menerima", false),
				{ExactLine: 520},
				sppdParagraph(strings.TrimSpace(r.PenerimaNama), true),
				sppdParagraph(identitasPegawaiLine(r.PenerimaLabelIdentitas, r.PenerimaNomorIdentitas), false),
			}},
		},
	}}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4536, 4536}, Rows: signTop,
		Border: "none", CellPadding: 40, CellPaddingV: 10,
	})

	paLines := []docgen.Paragraph{
		sppdParagraph("Pengguna anggaran", false),
		{ExactLine: 520},
		sppdParagraph(strings.TrimSpace(r.PANama), true),
	}
	if p := teksOpsional(r.PAPangkatGolongan); p != "" {
		paLines = append(paLines, sppdParagraph(p, false))
	}
	if nip := strings.TrimSpace(r.PANIP); nip != "" {
		paLines = append(paLines, sppdParagraph("NIP. "+FormatNIPIndo(nip), false))
	}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4536, 4536},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: []docgen.Paragraph{
					sppdParagraph("Perhitungan SPD rampung", false),
				}},
				docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: paLines},
			},
		}},
		Border: "none", CellPadding: 40, CellPaddingV: 10,
	})
	return doc.Bytes()
}
