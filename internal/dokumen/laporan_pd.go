package dokumen

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/imageutil"
)

const (
	laporanMarginTB    = 1134 // 2,0 cm
	laporanFontSize    = 22   // 11 pt
	laporanLineSpacing = 276  // 1,15x
	laporanDasarAfter  = 80
	laporanHasilAfter  = 100
)

func laporanParagraph(text, align string, spaceAfter int) docgen.Paragraph {
	return docgen.Paragraph{
		Runs:       []docgen.Run{{Text: text, Size: laporanFontSize, Font: sppdFont}},
		Align:      align,
		Line:       laporanLineSpacing,
		SpaceAfter: spaceAfter,
	}
}

func laporanTextParagraphs(body, align string, spaceAfter int) []docgen.Paragraph {
	body = strings.TrimSpace(body)
	if body == "" {
		body = "-"
	}
	lines := strings.Split(body, "\n")
	paras := make([]docgen.Paragraph, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		paras = append(paras, laporanParagraph(line, align, spaceAfter))
	}
	if len(paras) == 0 {
		paras = append(paras, laporanParagraph("-", align, spaceAfter))
	}
	return paras
}

func laporanDasarParagraphs(items []string) []docgen.Paragraph {
	paras := make([]docgen.Paragraph, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		paras = append(paras, laporanParagraph(item, "both", laporanDasarAfter))
	}
	if len(paras) == 0 {
		paras = append(paras, laporanParagraph("-", "both", laporanDasarAfter))
	}
	return paras
}

func laporanHasilParagraphs(hasil, tindakLanjut string) []docgen.Paragraph {
	paras := make([]docgen.Paragraph, 0, 2)
	for _, line := range strings.Split(strings.TrimSpace(hasil), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		paras = append(paras, laporanParagraph(line, "both", laporanHasilAfter))
	}
	if tindak := strings.TrimSpace(tindakLanjut); tindak != "" {
		paras = append(paras, laporanParagraph("Tindak lanjut: "+tindak, "both", laporanHasilAfter))
	}
	if len(paras) == 0 {
		paras = append(paras, laporanParagraph("-", "both", laporanHasilAfter))
	}
	return paras
}

func laporanSectionRow(label string, valueParas []docgen.Paragraph) docgen.Row {
	return docgen.Row{
		Cells: []docgen.Cell{
			{
				VAlign: "top",
				Paragraphs: []docgen.Paragraph{{
					Runs: []docgen.Run{{Text: label, Size: laporanFontSize, Font: sppdFont}},
					Line: laporanLineSpacing,
				}},
			},
			{
				VAlign: "top",
				Paragraphs: []docgen.Paragraph{{
					Runs:  []docgen.Run{{Text: ":", Size: laporanFontSize, Font: sppdFont}},
					Align: "center",
					Line:  laporanLineSpacing,
				}},
			},
			{
				VAlign:     "top",
				Paragraphs: valueParas,
			},
		},
	}
}

func laporanFotoSize(data []byte, maxW, maxH int64) (int64, int64) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0
	}
	w := maxW
	h := w * int64(cfg.Height) / int64(cfg.Width)
	if h > maxH {
		h = maxH
		w = h * int64(cfg.Width) / int64(cfg.Height)
	}
	return w, h
}

func RenderLaporanPD(l *entity.LaporanPD, spt *entity.SuratTugas, inst *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	if l == nil {
		return nil, fmt.Errorf("data laporan PD kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: laporanMarginTB, Bottom: laporanMarginTB,
		Left: perjalananMarginSide, Right: perjalananMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = laporanFontSize

	addKopSPT(doc, inst, logo)
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "LAPORAN PERJALANAN DINAS", Bold: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 40,
		SpaceAfter:  160,
	})

	// Bagian I-IV dalam satu tabel 3 kolom tanpa border agar titik dua sejajar.
	doc.AddTable(docgen.Table{
		Width:   perjalananDocWidth,
		Columns: []int{2400, 220, 6452},
		Rows: []docgen.Row{
			laporanSectionRow("I. Dasar", laporanDasarParagraphs(l.DasarItems)),
			laporanSectionRow("II. Tanggal / Tempat", laporanTextParagraphs(l.TanggalTempat, "both", laporanHasilAfter)),
			laporanSectionRow("III. Keperluan", laporanTextParagraphs(l.Keperluan, "both", laporanHasilAfter)),
			laporanSectionRow("IV. Hasil", laporanHasilParagraphs(l.HasilLaporan, l.TindakLanjut)),
		},
		Border:       "none",
		CellPadding:  60,
		CellPaddingV: 100,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: "Demikian laporan hasil perjalanan dinas ini dibuat dan disampaikan, untuk diketahui dan menjadi bahan sebagaimana mestinya.",
			Size: laporanFontSize, Font: sppdFont,
		}},
		Align:       "both",
		SpaceBefore: 200,
		SpaceAfter:  240,
		Line:        laporanLineSpacing,
		FirstLine:   567,
	})

	// Daftar peserta yang membuat laporan.
	peserta := l.PenandatanganPeserta
	if len(peserta) == 0 && spt != nil {
		for _, p := range spt.Peserta {
			peserta = append(peserta, entity.LaporanPenandatangan{Nama: p.Nama})
		}
	}
	if len(peserta) > 0 {
		doc.AddParagraph(docgen.Paragraph{
			Runs:        []docgen.Run{{Text: "Yang membuat laporan:", Size: laporanFontSize, Font: sppdFont}},
			SpaceBefore: 120,
			SpaceAfter:  160,
			KeepNext:    true,
		})
		rows := make([]docgen.Row, 0, len(peserta))
		for idx, p := range peserta {
			nama := strings.TrimSpace(p.Nama)
			if nama == "" {
				nama = fmt.Sprintf("Peserta %d", idx+1)
			}
			rows = append(rows, docgen.Row{
				CantSplit: true,
				Height:    850,
				Cells: []docgen.Cell{
					{
						Borderless: true,
						VAlign:     "bottom",
						Paragraphs: []docgen.Paragraph{laporanParagraph(nama, "", 0)},
					},
					{
						Borderless: true,
						VAlign:     "bottom",
						Paragraphs: []docgen.Paragraph{{
							Runs: []docgen.Run{{Text: "( .............................. )", Size: laporanFontSize, Font: sppdFont}},
							Line: laporanLineSpacing,
						}},
					},
				},
			})
		}
		doc.AddTable(docgen.Table{
			Width: perjalananDocWidth, Columns: []int{4600, 4472},
			Rows: rows, Border: "none", CellPadding: 60, CellPaddingV: 20,
		})
	}

	// Halaman lampiran foto dokumentasi.
	if len(l.Foto) > 0 {
		const perPage = 3
		maxW := int64(perjalananDocWidth) * 635
		maxH := int64(2.25 * float64(inchEMU))
		fotoIndex := 0
		for start := 0; start < len(l.Foto); start += perPage {
			end := start + perPage
			if end > len(l.Foto) {
				end = len(l.Foto)
			}
			doc.AddPageBreak()
			doc.AddParagraph(docgen.Paragraph{
				Runs:       []docgen.Run{{Text: "LAMPIRAN FOTO DOKUMENTASI", Bold: true, Size: 22, Font: sppdFont}},
				Align:      "center",
				SpaceAfter: 240,
			})
			for _, f := range l.Foto[start:end] {
				fotoIndex++
				data := f.Data
				mimeType := f.MimeType
				if len(data) > 0 {
					if normalized, normalizedMime, err := imageutil.NormalizeOrientation(data); err == nil {
						data = normalized
						mimeType = normalizedMime
					}
					w, h := laporanFotoSize(data, maxW, maxH)
					if w > 0 && h > 0 {
						name := fmt.Sprintf("foto_%d.png", fotoIndex)
						if strings.Contains(strings.ToLower(mimeType), "jpeg") || strings.Contains(strings.ToLower(mimeType), "jpg") {
							name = fmt.Sprintf("foto_%d.jpg", fotoIndex)
						}
						doc.AddParagraph(docgen.Paragraph{
							Align:    "center",
							KeepNext: true,
							Runs: []docgen.Run{{
								Image: &docgen.ImageData{
									Data: data, WidthEMU: w, HeightEMU: h, Name: name,
								},
							}},
						})
					}
				}
				ket := strings.TrimSpace(f.KeteranganFoto)
				if ket == "" {
					ket = fmt.Sprintf("Foto %d", fotoIndex)
				}
				doc.AddParagraph(docgen.Paragraph{
					Align:       "center",
					Runs:        []docgen.Run{{Text: ket, Italic: true, Size: 17, Font: sppdFont}},
					SpaceBefore: 40,
					SpaceAfter:  160,
				})
			}
		}
	}
	return doc.Bytes()
}
