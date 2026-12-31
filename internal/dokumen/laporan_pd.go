package dokumen

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
)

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
		Top: perjalananMarginTB, Bottom: perjalananMarginTB,
		Left: perjalananMarginSide, Right: perjalananMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = 19

	addKopSPT(doc, inst, logo)
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "LAPORAN PERJALANAN DINAS", Bold: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 40,
		SpaceAfter:  160,
	})

	section := func(title, body string) {
		doc.AddParagraph(docgen.Paragraph{
			Runs:        []docgen.Run{{Text: title, Bold: true, Size: 19, Font: sppdFont}},
			SpaceBefore: 100,
		})
		body = strings.TrimSpace(body)
		if body == "" {
			body = "-"
		}
		for _, line := range strings.Split(body, "\n") {
			doc.AddParagraph(docgen.Paragraph{
				Runs:  []docgen.Run{{Text: strings.TrimSpace(line), Size: 18, Font: sppdFont}},
				Align: "both",
				Line:  240,
			})
		}
	}

	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "I. Dasar", Bold: true, Size: 19, Font: sppdFont}},
		SpaceBefore: 80,
	})
	if len(l.DasarItems) == 0 {
		doc.AddParagraph(docgen.Paragraph{Runs: []docgen.Run{{Text: "-", Size: 18, Font: sppdFont}}, Line: 240})
	} else {
		for i, d := range l.DasarItems {
			doc.AddParagraph(docgen.Paragraph{
				Runs: []docgen.Run{{Text: fmt.Sprintf("%d. %s", i+1, strings.TrimSpace(d)), Size: 18, Font: sppdFont}},
				Line: 240,
			})
		}
	}
	section("II. Tanggal/Tempat", l.TanggalTempat)
	section("III. Keperluan", l.Keperluan)
	hasil := strings.TrimSpace(l.HasilLaporan)
	if tindak := strings.TrimSpace(l.TindakLanjut); tindak != "" {
		if hasil != "" {
			hasil += "\n"
		}
		hasil += "Tindak lanjut: " + tindak
	}
	section("IV. Hasil", hasil)

	// Daftar peserta yang membuat laporan.
	peserta := l.PenandatanganPeserta
	if len(peserta) == 0 && spt != nil {
		for _, p := range spt.Peserta {
			peserta = append(peserta, entity.LaporanPenandatangan{Nama: p.Nama})
		}
	}
	if len(peserta) > 0 {
		doc.AddParagraph(docgen.Paragraph{
			Runs:        []docgen.Run{{Text: "Yang membuat laporan:", Bold: true, Size: 19, Font: sppdFont}},
			SpaceBefore: 180,
			SpaceAfter:  80,
		})
		rows := make([]docgen.Row, 0, len(peserta))
		for idx, p := range peserta {
			nama := strings.TrimSpace(p.Nama)
			if nama == "" {
				nama = fmt.Sprintf("Peserta %d", idx+1)
			}
			rows = append(rows, docgen.Row{
				CantSplit: true,
				Height:    500,
				Cells: []docgen.Cell{
					{
						Borderless: true,
						VAlign:     "bottom",
						Paragraphs: []docgen.Paragraph{sppdParagraph(nama, false)},
					},
					{
						Borderless: true,
						VAlign:     "bottom",
						Paragraphs: []docgen.Paragraph{{
							Align: "right",
							Runs:  []docgen.Run{{Text: "(               )", Size: sppdFontSize, Font: sppdFont}},
							Line:  220,
						}},
					},
				},
			})
		}
		doc.AddTable(docgen.Table{
			Width: perjalananDocWidth, Columns: []int{5200, 3872},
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
				if len(data) > 0 {
					w, h := laporanFotoSize(data, maxW, maxH)
					if w > 0 && h > 0 {
						name := fmt.Sprintf("foto_%d.png", fotoIndex)
						if strings.Contains(strings.ToLower(f.MimeType), "jpeg") || strings.Contains(strings.ToLower(f.MimeType), "jpg") {
							name = fmt.Sprintf("foto_%d.jpg", fotoIndex)
						}
						doc.AddParagraph(docgen.Paragraph{
							Align: "center",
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
