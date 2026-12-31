package dokumen

import (
	"fmt"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

const (
	sppdFont        = "Arial"
	sppdMarginSide  = 1417 // 25 mm
	sppdMarginTB    = 794
	sppdTableWidth  = 9072
	sppdRowNoWidth  = 680
	sppdRowLblWidth = 3650
	sppdRowValWidth = sppdTableWidth - sppdRowNoWidth - sppdRowLblWidth
	sppdFontSize    = 18
)

func sppdParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Size: sppdFontSize, Font: sppdFont,
		}},
		Line: 220,
	}
}

func sppdCell(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top"}
}

func sppdLinesCell(lines ...string) docgen.Cell {
	paras := make([]docgen.Paragraph, 0, len(lines))
	for _, line := range lines {
		paras = append(paras, sppdParagraph(line, false))
	}
	return sppdCell(paras...)
}

func sppdMainRow(no string, labelLines, valueLines []string) docgen.Row {
	return docgen.Row{
		CantSplit: true,
		Cells: []docgen.Cell{
			sppdCell(sppdParagraph(no, false)),
			sppdLinesCell(labelLines...),
			sppdLinesCell(valueLines...),
		},
	}
}

func angkaKeKataIndo(n int) string {
	if n <= 0 {
		return "Nol"
	}
	satuan := []string{"", "Satu", "Dua", "Tiga", "Empat", "Lima", "Enam", "Tujuh", "Delapan", "Sembilan", "Sepuluh", "Sebelas"}
	var words func(int) string
	words = func(v int) string {
		switch {
		case v < 12:
			return satuan[v]
		case v < 20:
			return satuan[v-10] + " Belas"
		case v < 100:
			res := satuan[v/10] + " Puluh"
			if v%10 != 0 {
				res += " " + words(v%10)
			}
			return res
		case v < 200:
			res := "Seratus"
			if v%100 != 0 {
				res += " " + words(v%100)
			}
			return res
		case v < 1000:
			res := satuan[v/100] + " Ratus"
			if v%100 != 0 {
				res += " " + words(v%100)
			}
			return res
		case v < 2000:
			res := "Seribu"
			if v%1000 != 0 {
				res += " " + words(v%1000)
			}
			return res
		case v < 1000000:
			res := words(v/1000) + " Ribu"
			if v%1000 != 0 {
				res += " " + words(v%1000)
			}
			return res
		default:
			return fmt.Sprintf("%d", v)
		}
	}
	return strings.TrimSpace(words(n))
}

func sppdLamaHariText(lama int) string {
	if lama < 1 {
		lama = 1
	}
	return fmt.Sprintf("%d (%s) hari", lama, angkaKeKataIndo(lama))
}

func sppdPengikutTable(pengikut []entity.SppdPengikut) docgen.Table {
	cols := []int{2200, 1200, 1100}
	rows := []docgen.Row{{
		Cells: []docgen.Cell{
			sppdCell(docgen.Paragraph{
				Align: "center",
				Runs:  []docgen.Run{{Text: "Nama", Bold: true, Size: 16, Font: sppdFont}},
			}),
			sppdCell(docgen.Paragraph{
				Align: "center",
				Runs:  []docgen.Run{{Text: "Tanggal Lahir", Bold: true, Size: 16, Font: sppdFont}},
			}),
			sppdCell(docgen.Paragraph{
				Align: "center",
				Runs:  []docgen.Run{{Text: "Keterangan", Bold: true, Size: 16, Font: sppdFont}},
			}),
		},
		Height: 250,
	}}
	if len(pengikut) == 0 {
		for i := 0; i < 2; i++ {
			rows = append(rows, docgen.Row{
				Height: 280,
				Cells: []docgen.Cell{
					sppdCell(docgen.Paragraph{Runs: []docgen.Run{{Text: "", Size: 16, Font: sppdFont}}}),
					sppdCell(docgen.Paragraph{Runs: []docgen.Run{{Text: "", Size: 16, Font: sppdFont}}}),
					sppdCell(docgen.Paragraph{Runs: []docgen.Run{{Text: "", Size: 16, Font: sppdFont}}}),
				},
			})
		}
	} else {
		for _, p := range pengikut {
			rows = append(rows, docgen.Row{
				Cells: []docgen.Cell{
					sppdCell(sppdParagraph(strings.TrimSpace(p.Nama), false)),
					sppdCell(sppdParagraph(strings.TrimSpace(p.TanggalLahir), false)),
					sppdCell(sppdParagraph(strings.TrimSpace(p.Keterangan), false)),
				},
			})
		}
	}
	return docgen.Table{
		Width:        4500,
		Columns:      cols,
		Rows:         rows,
		Border:       "grid",
		CellPadding:  60,
		CellPaddingV: 30,
	}
}

// RenderSppd merender SPPD 1 lembar A4 portrait (halaman depan saja).
func RenderSppd(s *entity.Sppd, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("data SPPD kosong")
	}
	if instansi == nil {
		instansi = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: sppdMarginTB, Right: sppdMarginSide,
		Bottom: sppdMarginTB, Left: sppdMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = sppdFontSize

	addKopSPT(doc, instansi, logo)

	// Pojok kanan atas: Lembar Ke / Kode No. / Nomor.
	topRows := []docgen.Row{
		{
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Lembar Ke", false)),
				sppdCell(sppdParagraph(":", false)),
				sppdCell(sppdParagraph(strings.TrimSpace(s.LembarKe), false)),
			},
		},
		{
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Kode No.", false)),
				sppdCell(sppdParagraph(":", false)),
				sppdCell(sppdParagraph(strings.TrimSpace(s.KodeKlasifikasi), false)),
			},
		},
		{
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Nomor", false)),
				sppdCell(sppdParagraph(":", false)),
				sppdCell(sppdParagraph(strings.TrimSpace(s.NomorLengkap), false)),
			},
		},
	}
	doc.AddTable(docgen.Table{
		Width:        3900,
		Columns:      []int{1000, 160, 2740},
		Rows:         topRows,
		Border:       "none",
		Align:        "right",
		CellPadding:  20,
		CellPaddingV: 10,
	})

	judul := judulSppd(instansi)
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: judul, Bold: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 80,
		SpaceAfter:  160,
	})

	// Butir 1
	butir1 := []string{}
	if v := strings.TrimSpace(s.PemberiPerintah); v != "" {
		butir1 = append(butir1, v)
	}
	if v := strings.TrimSpace(s.PALabel); v != "" {
		butir1 = append(butir1, v)
	}
	if len(butir1) == 0 {
		butir1 = []string{""}
	}

	// Butir 2
	namaPegawai := strings.ToUpper(strings.TrimSpace(s.PegawaiNama))
	labelIdentitas := strings.TrimSpace(s.PegawaiLabelIdentitas)
	if labelIdentitas == "" {
		labelIdentitas = "NIP"
	}
	nomorIdentitas := FormatNIPIndo(strings.TrimSpace(s.PegawaiNomorIdentitas))
	identitasLine := strings.TrimSpace(strings.TrimSpace(labelIdentitas) + " " + nomorIdentitas)
	butir2 := []string{namaPegawai, identitasLine}

	// Butir 3
	pangkatGolongan := ""
	if s.PegawaiPangkatGolongan != nil {
		pangkatGolongan = strings.TrimSpace(*s.PegawaiPangkatGolongan)
	}

	// Butir 6
	tempatTujuan := []string{strings.TrimSpace(s.TempatTujuan)}
	if lokasi := strings.TrimSpace(s.LokasiTujuanLengkap); lokasi != "" && lokasi != strings.TrimSpace(s.TempatTujuan) {
		tempatTujuan = append(tempatTujuan, lokasi)
	}

	// Butir 7
	tanggalBerangkat := FormatRentangTanggalIndo(s.TanggalBerangkat, s.TanggalBerangkat)
	tanggalKembali := FormatRentangTanggalIndo(s.TanggalKembali, s.TanggalKembali)
	lamaHari := s.LamaHari
	if lamaHari < 1 {
		lamaHari = 1
	}

	// Butir 9
	akunLine := fmt.Sprintf("(%s) (%s)", strings.TrimSpace(s.KodeSubKegiatan), strings.TrimSpace(s.KodeRekening))
	butir9 := []string{strings.TrimSpace(s.PembebananSKPD), akunLine}

	pengikutCell := docgen.Cell{
		VAlign: "top",
		Tables: []docgen.Table{sppdPengikutTable(s.Pengikut)},
	}

	rows := []docgen.Row{
		sppdMainRow("1.", []string{"Pengguna Anggaran"}, butir1),
		sppdMainRow("2.", []string{"Nama/NIP Pegawai yang melaksanakan perjalanan dinas"}, butir2),
		sppdMainRow("3.",
			[]string{"a. Pangkat dan Golongan", "b. Jabatan", "c. Tingkat Biaya Perjalanan Dinas"},
			[]string{pangkatGolongan, strings.TrimSpace(s.PegawaiJabatan), strings.TrimSpace(s.TingkatBiaya)},
		),
		sppdMainRow("4.", []string{"Maksud Perjalanan Dinas"}, []string{strings.TrimSpace(s.Maksud)}),
		sppdMainRow("5.", []string{"Alat angkut yang dipergunakan"}, []string{strings.TrimSpace(s.AlatAngkut)}),
		sppdMainRow("6.",
			[]string{"a. Tempat berangkat", "b. Tempat tujuan"},
			append([]string{strings.TrimSpace(s.TempatBerangkat)}, tempatTujuan...),
		),
		sppdMainRow("7.",
			[]string{"a. Lamanya Perjalanan Dinas", "b. Tanggal berangkat", "c. Tanggal harus kembali"},
			[]string{sppdLamaHariText(lamaHari), tanggalBerangkat, tanggalKembali},
		),
		{
			CantSplit: true,
			Cells: []docgen.Cell{
				sppdCell(sppdParagraph("8.", false)),
				sppdCell(sppdParagraph("Pengikut:", false)),
				pengikutCell,
			},
		},
		sppdMainRow("9.",
			[]string{"a. SKPD", "b. Akun:"},
			butir9,
		),
		sppdMainRow("10.", []string{"Keterangan lain-lain"}, []string{strings.TrimSpace(s.KeteranganLain)}),
	}

	doc.AddTable(docgen.Table{
		Width:        sppdTableWidth,
		Columns:      []int{sppdRowNoWidth, sppdRowLblWidth, sppdRowValWidth},
		Rows:         rows,
		Border:       "grid",
		CellPadding:  80,
		CellPaddingV: 35,
	})

	if v := strings.TrimSpace(instansi.TeksPerhatianSPPD); v != "" {
		doc.AddParagraph(docgen.Paragraph{
			Runs:        []docgen.Run{{Text: v, Italic: true, Size: 16, Font: sppdFont}},
			SpaceBefore: 80,
			Line:        200,
		})
	}

	tempatDikeluarkan := strings.TrimSpace(s.TempatDikeluarkan)
	signature := []docgen.Paragraph{}
	signature = append(signature, sppdParagraph("Dikeluarkan di : "+tempatDikeluarkan, false))
	signature = append(signature, sppdParagraph("pada tanggal : "+cuti.FormatTanggalIndo(s.TanggalDikeluarkan), false))
	labelTTD := strings.TrimSpace(s.PenandatanganLabel)
	if labelTTD == "" {
		labelTTD = strings.TrimSpace(s.PALabel)
	}
	if labelTTD == "" {
		labelTTD = "Pengguna Anggaran"
	}
	signature = append(signature, sppdParagraph(labelTTD+",", false))
	signature = append(signature, docgen.Paragraph{ExactLine: 560})
	signature = append(signature, docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: strings.TrimSpace(s.PenandatanganNama), Bold: true, Size: sppdFontSize, Font: sppdFont,
		}},
		Line: 220,
	})
	if instansi.TampilkanPangkatPASPPD && s.PenandatanganPangkat != nil {
		if v := strings.TrimSpace(*s.PenandatanganPangkat); v != "" {
			signature = append(signature, sppdParagraph(v, false))
		}
	}
	nipTTD := FormatNIPIndo(strings.TrimSpace(s.PenandatanganNIP))
	if nipTTD != "" {
		signature = append(signature, sppdParagraph("NIP. "+nipTTD, false))
	}

	blankCell := docgen.Cell{Borderless: true}
	signCell := docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: signature}
	doc.AddTable(docgen.Table{
		Width:        sppdTableWidth,
		Columns:      []int{4600, sppdTableWidth - 4600},
		Rows:         []docgen.Row{{CantSplit: true, Cells: []docgen.Cell{blankCell, signCell}}},
		Border:       "none",
		CellPadding:  0,
		CellPaddingV: 0,
	})

	return doc.Bytes()
}

// RenderSPPD adalah alias nama fungsi render SPPD.
func RenderSPPD(s *entity.Sppd, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	return RenderSppd(s, instansi, logo)
}

func judulSppd(instansi *entity.PengaturanInstansi) string {
	if instansi == nil {
		return "SURAT PERINTAH PERJALANAN DINAS (SPD)"
	}
	judul := strings.TrimSpace(instansi.JudulSPPD)
	if judul == "" || strings.EqualFold(judul, "SPD") {
		return "SURAT PERINTAH PERJALANAN DINAS (SPD)"
	}
	return judul
}
