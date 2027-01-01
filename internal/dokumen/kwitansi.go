package dokumen

import (
	"fmt"
	"strconv"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

const (
	kwitansiFontSize   = 20 // 10 pt
	kwitansiMarginSide = 1100
	kwitansiMarginTB   = 850
	kwitansiDocWidth   = 11906 - 2*kwitansiMarginSide
	kwitansiSignSpace  = 1250
)

func kwitansiDateText(k *entity.Kwitansi) string {
	if k.TanggalBKU != nil && !k.TanggalBKU.IsZero() {
		return cuti.FormatTanggalIndo(*k.TanggalBKU)
	}
	if k.TanggalKwitansi != nil && !k.TanggalKwitansi.IsZero() {
		return cuti.FormatTanggalIndo(*k.TanggalKwitansi)
	}
	return ""
}

func kwitansiTanggalTandaTerima(k *entity.Kwitansi) string {
	if k.TanggalKwitansi != nil && !k.TanggalKwitansi.IsZero() {
		return cuti.FormatTanggalIndo(*k.TanggalKwitansi)
	}
	return ".......... .......... " + strconv.Itoa(k.TahunAnggaran)
}

func kwitansiParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Size: kwitansiFontSize, Font: sppdFont,
		}},
		Line: 240,
	}
}

func kwitansiCell(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top"}
}

func kwitansiRupiah(n int64) string {
	return cuti.FormatRupiah(n) + ",-"
}

func kwitansiNilaiPajak(n int64) string {
	if n == 0 {
		return "Rp.-"
	}
	return kwitansiRupiah(n)
}

func kwitansiNamaParagraph(nama string) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: strings.ToUpper(strings.TrimSpace(nama)),
			Bold: true, Underline: true, Size: kwitansiFontSize, Font: sppdFont,
		}},
		Line: 240,
	}
}

func kwitansiNamaInstansi(inst *entity.PengaturanInstansi) string {
	if inst == nil {
		return ""
	}
	if v := strings.ToUpper(strings.TrimSpace(inst.Dinas)); v != "" {
		return v
	}
	return strings.ToUpper(strings.TrimSpace(inst.KodeInstansiSurat))
}

func kwitansiSubKegiatanText(k *entity.Kwitansi) string {
	nama := strings.TrimSpace(k.NamaSubKegiatan)
	kode := strings.TrimSpace(k.KodeSubKegiatan)
	switch {
	case nama != "" && kode != "":
		return fmt.Sprintf("Anggaran Diambil Dari Sub Kegiatan %s (%s).", nama, kode)
	case nama != "":
		return fmt.Sprintf("Anggaran Diambil Dari Sub Kegiatan %s.", nama)
	case kode != "":
		return fmt.Sprintf("Anggaran Diambil Dari Sub Kegiatan (%s).", kode)
	default:
		return ""
	}
}

func RenderKwitansi(k *entity.Kwitansi, inst *entity.PengaturanInstansi, _ ...[]byte) ([]byte, error) {
	if k == nil {
		return nil, fmt.Errorf("data kwitansi kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: kwitansiMarginTB, Bottom: kwitansiMarginTB,
		Left: kwitansiMarginSide, Right: kwitansiMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = kwitansiFontSize

	// 1. Meta atas: Kiri (Kode Rekening/Tahun Anggaran) | gutter | Kanan (No. BKU/Tanggal).
	metaRows := []docgen.Row{
		{Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Kode Rekening", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(strings.TrimSpace(k.KodeRekening), false)),
			{Paragraphs: []docgen.Paragraph{{}}},
			kwitansiCell(kwitansiParagraph("No. BKU", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(strings.TrimSpace(k.NoBKU), false)),
		}},
		{Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Tahun Anggaran", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(strconv.Itoa(k.TahunAnggaran), false)),
			{Paragraphs: []docgen.Paragraph{{}}},
			kwitansiCell(kwitansiParagraph("Tanggal", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiDateText(k), false)),
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        kwitansiDocWidth,
		Columns:      []int{1850, 160, 2800, 786, 1050, 160, 2900},
		Rows:         metaRows,
		Border:       "none",
		CellPadding:  20,
		CellPaddingV: 10,
	})

	// 2. Judul KWITANSI di bawah meta atas.
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "KWITANSI", Bold: true, Underline: true, Size: 32, Font: sppdFont}},
		Align:       "center",
		Line:        240,
		SpaceBefore: 240,
		SpaceAfter:  300,
	})

	// 3. Blok info utama.
	keperluanParas := []docgen.Paragraph{kwitansiParagraph(strings.TrimSpace(k.Keperluan), false)}
	if sub := kwitansiSubKegiatanText(k); sub != "" {
		p := kwitansiParagraph(sub, false)
		p.SpaceBefore = 160
		keperluanParas = append(keperluanParas, p)
	}
	terbilang := "= " + cuti.TerbilangRupiah(k.JumlahUang) + " ="
	bodyRows := []docgen.Row{
		{Height: 520, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Sudah Terima Dari", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(strings.TrimSpace(k.SudahTerimaDari), false)),
		}},
		{Height: 520, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Uang Sejumlah", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiRupiah(k.JumlahUang), true)),
		}},
		{Height: 520, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Terbilang", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(terbilang, false)),
		}},
		{Height: 520, CantSplit: true, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Keperluan", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(keperluanParas...),
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        kwitansiDocWidth,
		Columns:      []int{2200, 180, 7326},
		Rows:         bodyRows,
		Border:       "none",
		CellPadding:  40,
		CellPaddingV: 120,
	})

	// Garis horizontal tipis di atas band perhitungan.
	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:      200,
		SpaceAfter:       200,
		ExactLine:        20,
		BottomBorderThin: true,
		BorderSpace:      -1,
	})

	// 4. Band perhitungan (kiri) + kotak PPK-SKPD (kanan).
	taxRows := []docgen.Row{
		{Height: 400, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Jumlah Uang", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiRupiah(k.JumlahUang), true)),
		}},
		{Height: 400, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("PPN", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiNilaiPajak(k.PPN), false)),
		}},
		{Height: 400, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Sisa", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiRupiah(k.Sisa), false)),
		}},
		{Height: 400, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("PPh", false)),
			kwitansiCell(kwitansiParagraph(":", false)),
			kwitansiCell(kwitansiParagraph(kwitansiNilaiPajak(k.PPh), false)),
		}},
		{Height: 400, Cells: []docgen.Cell{
			kwitansiCell(kwitansiParagraph("Jumlah Dibayarkan", true)),
			kwitansiCell(kwitansiParagraph(":", true)),
			kwitansiCell(kwitansiParagraph(kwitansiRupiah(k.JumlahDibayarkan), true)),
		}},
	}
	taxTable := docgen.Table{
		Width:        5200,
		Columns:      []int{2300, 180, 2720},
		Rows:         taxRows,
		Border:       "none",
		CellPadding:  30,
		CellPaddingV: 75,
	}

	rightCell := docgen.Cell{Borderless: true, VAlign: "top"}
	if k.TampilkanKotakParafPPK {
		headerParas := []docgen.Paragraph{
			{
				Align: "center",
				Runs:  []docgen.Run{{Text: "PPK-SKPD", Bold: true, Size: 18, Font: sppdFont}},
				Line:  220,
			},
		}
		if namaInstansi := kwitansiNamaInstansi(inst); namaInstansi != "" {
			headerParas = append(headerParas, docgen.Paragraph{
				Align: "center",
				Runs:  []docgen.Run{{Text: namaInstansi, Size: 16, Font: sppdFont}},
				Line:  220,
			})
		}
		headerParas = append(headerParas, docgen.Paragraph{
			Align: "center",
			Runs:  []docgen.Run{{Text: "PARAF", Bold: true, Size: 16, Font: sppdFont}},
			Line:  220,
		})
		rightCell.Tables = []docgen.Table{{
			Width: 4056, Columns: []int{2028, 2028},
			Rows: []docgen.Row{
				{
					Height: 520,
					Cells: []docgen.Cell{{
						ColSpan:    2,
						Paragraphs: headerParas,
						VAlign:     "center",
					}},
				},
				{
					Height: 1350,
					Cells: []docgen.Cell{
						{Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Text: "I", Size: 18, Font: sppdFont}}, Line: 220}}, VAlign: "top"},
						{Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Text: "II", Size: 18, Font: sppdFont}}, Line: 220}}, VAlign: "top"},
					},
				},
			},
			Border: "grid", CellPadding: 60, CellPaddingV: 30,
		}}
	}
	doc.AddTable(docgen.Table{
		Width:   kwitansiDocWidth,
		Columns: []int{5200, 450, 4056},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Borderless: true, VAlign: "top", Tables: []docgen.Table{taxTable}},
				{Borderless: true, VAlign: "top"},
				rightCell,
			},
		}},
		Border: "none", CellPadding: 0, CellPaddingV: 0,
	})

	// Garis horizontal tipis di bawah band perhitungan.
	doc.AddParagraph(docgen.Paragraph{
		SpaceBefore:      160,
		SpaceAfter:       180,
		ExactLine:        20,
		BottomBorderThin: true,
		BorderSpace:      -1,
	})

	// 5. Empat blok tanda tangan, dua pasang dengan baseline nama sejajar.
	kota := strings.TrimSpace(k.KotaKwitansi)
	tanggalTT := kwitansiTanggalTandaTerima(k)
	if kota != "" {
		tanggalTT = kota + ", " + tanggalTT
	}
	tanggalLunas := ""
	if k.TanggalLunas != nil && !k.TanggalLunas.IsZero() {
		tanggalLunas = cuti.FormatTanggalIndo(*k.TanggalLunas)
	}

	bendaharaNIP := ""
	if strings.TrimSpace(k.BendaharaNIP) != "" {
		bendaharaNIP = "NIP. " + FormatNIPIndo(k.BendaharaNIP)
	}
	paLabel := strings.TrimSpace(k.PALabel)
	if paLabel == "" {
		paLabel = "Pengguna Anggaran"
	}
	paNIP := ""
	if strings.TrimSpace(k.PANIP) != "" {
		paNIP = "NIP. " + FormatNIPIndo(k.PANIP)
	}
	pptkNIP := ""
	if strings.TrimSpace(k.PPTKNIP) != "" {
		pptkNIP = "NIP. " + FormatNIPIndo(k.PPTKNIP)
	}

	leftBendaharaHeader := []docgen.Paragraph{
		kwitansiParagraph("Lunas dibayar", false),
		kwitansiParagraph("Tanggal : "+tanggalLunas, false),
		kwitansiParagraph("Bendahara Pengeluaran,", false),
	}
	rightPenerimaHeader := []docgen.Paragraph{
		kwitansiParagraph(tanggalTT, false),
		kwitansiParagraph("Penerima,", false),
	}
	leftBendaharaTTD := []docgen.Paragraph{{ExactLine: kwitansiSignSpace}, kwitansiNamaParagraph(k.BendaharaNama)}
	if bendaharaNIP != "" {
		leftBendaharaTTD = append(leftBendaharaTTD, kwitansiParagraph(bendaharaNIP, false))
	}
	rightPenerimaTTD := []docgen.Paragraph{{ExactLine: kwitansiSignSpace}, kwitansiNamaParagraph(k.PenerimaNama)}
	if strings.TrimSpace(k.PenerimaNomorIdentitas) != "" {
		rightPenerimaTTD = append(rightPenerimaTTD,
			kwitansiParagraph(identitasPegawaiLine(k.PenerimaLabelIdentitas, k.PenerimaNomorIdentitas), false))
	}

	leftPAHeader := []docgen.Paragraph{
		kwitansiParagraph("Setuju dibayar", false),
		kwitansiParagraph(paLabel+",", false),
	}
	rightPPTKHeader := []docgen.Paragraph{
		kwitansiParagraph("Pejabat Pelaksana Teknis Kegiatan,", false),
	}
	leftPATTD := []docgen.Paragraph{{ExactLine: kwitansiSignSpace}, kwitansiNamaParagraph(k.PANama)}
	if paNIP != "" {
		leftPATTD = append(leftPATTD, kwitansiParagraph(paNIP, false))
	}
	rightPPTKTTD := []docgen.Paragraph{{ExactLine: kwitansiSignSpace}, kwitansiNamaParagraph(k.PPTKNama)}
	if pptkNIP != "" {
		rightPPTKTTD = append(rightPPTKTTD, kwitansiParagraph(pptkNIP, false))
	}

	emptyCell := docgen.Cell{Borderless: true}
	doc.AddTable(docgen.Table{
		Width:   kwitansiDocWidth,
		Columns: []int{4850, 400, 4456},
		Rows: []docgen.Row{
			{Cells: []docgen.Cell{
				{VAlign: "bottom", Paragraphs: leftBendaharaHeader},
				emptyCell,
				{VAlign: "bottom", Paragraphs: rightPenerimaHeader},
			}},
			{Cells: []docgen.Cell{
				{VAlign: "top", Paragraphs: leftBendaharaTTD},
				emptyCell,
				{VAlign: "top", Paragraphs: rightPenerimaTTD},
			}},
			{
				Height:     440,
				Borderless: true,
				CantSplit:  true,
				Cells: []docgen.Cell{{
					ColSpan:    3,
					Borderless: true,
					Paragraphs: []docgen.Paragraph{{}},
				}},
			},
			{Cells: []docgen.Cell{
				{VAlign: "bottom", Paragraphs: leftPAHeader},
				emptyCell,
				{VAlign: "bottom", Paragraphs: rightPPTKHeader},
			}},
			{Cells: []docgen.Cell{
				{VAlign: "top", Paragraphs: leftPATTD},
				emptyCell,
				{VAlign: "top", Paragraphs: rightPPTKTTD},
			}},
		},
		Border: "none", CellPadding: 0, CellPaddingV: 0,
	})

	return doc.Bytes()
}
