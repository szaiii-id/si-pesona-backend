package dokumen

import (
	"fmt"
	"strconv"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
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

func RenderKwitansi(k *entity.Kwitansi, inst *entity.PengaturanInstansi, _ ...[]byte) ([]byte, error) {
	if k == nil {
		return nil, fmt.Errorf("data kwitansi kosong")
	}
	if inst == nil {
		inst = &entity.PengaturanInstansi{}
	}
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: 1134, Bottom: 1134, Left: perjalananMarginSide, Right: perjalananMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = 19

	// Header kiri | tengah | kanan (tanpa kop surat).
	left := []docgen.Paragraph{
		sppdParagraph("Kode Rekening : "+strings.TrimSpace(k.KodeRekening), false),
		sppdParagraph("Tahun Anggaran : "+strconv.Itoa(k.TahunAnggaran), false),
	}
	center := []docgen.Paragraph{{
		Align: "center",
		Runs:  []docgen.Run{{Text: "KWITANSI", Bold: true, Underline: true, Size: 30, Font: sppdFont}},
	}}
	right := []docgen.Paragraph{
		sppdParagraph("No. BKU : "+strings.TrimSpace(k.NoBKU), false),
		sppdParagraph("Tanggal : "+kwitansiDateText(k), false),
	}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{3100, 2872, 3100},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Paragraphs: left, VAlign: "center"},
				{Paragraphs: center, VAlign: "center"},
				{Paragraphs: right, VAlign: "center"},
			},
		}},
		Border: "none", CellPadding: 20, CellPaddingV: 10,
	})
	doc.AddParagraph(docgen.Paragraph{ExactLine: 240})

	// Identitas transaksi.
	valueCell := func(paras ...docgen.Paragraph) docgen.Cell {
		return docgen.Cell{Paragraphs: paras, VAlign: "top"}
	}
	bodyRows := []docgen.Row{}
	bodyRows = append(bodyRows, docgen.Row{Cells: []docgen.Cell{
		sppdCell(sppdParagraph("Sudah Terima Dari", false)),
		sppdCell(sppdParagraph(":", false)),
		valueCell(sppdParagraph(strings.TrimSpace(k.SudahTerimaDari), false)),
	}})
	bodyRows = append(bodyRows, docgen.Row{Cells: []docgen.Cell{
		sppdCell(sppdParagraph("Uang Sejumlah", false)),
		sppdCell(sppdParagraph(":", false)),
		valueCell(sppdParagraph(cuti.FormatRupiah(k.JumlahUang), true)),
	}})
	terbilang := "= " + cuti.TerbilangRupiah(k.JumlahUang) + " ="
	bodyRows = append(bodyRows, docgen.Row{Cells: []docgen.Cell{
		sppdCell(sppdParagraph("Terbilang", false)),
		sppdCell(sppdParagraph(":", false)),
		valueCell(docgen.Paragraph{
			Runs: []docgen.Run{{Text: terbilang, Italic: true, Size: 18, Font: sppdFont}},
			Line: 220,
		}),
	}})
	keperluanParas := []docgen.Paragraph{sppdParagraph(strings.TrimSpace(k.Keperluan), false)}
	if strings.TrimSpace(k.KodeSubKegiatan) != "" || strings.TrimSpace(k.NamaSubKegiatan) != "" {
		sub := strings.TrimSpace(strings.TrimSpace(k.KodeSubKegiatan) + " " + strings.TrimSpace(k.NamaSubKegiatan))
		keperluanParas = append(keperluanParas, docgen.Paragraph{
			IndentLeft: 200,
			Runs:       []docgen.Run{{Text: "Sub Kegiatan: " + strings.TrimSpace(sub), Size: 18, Font: sppdFont}},
			Line:       220,
		})
	}
	bodyRows = append(bodyRows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{
		sppdCell(sppdParagraph("Keperluan", false)),
		sppdCell(sppdParagraph(":", false)),
		valueCell(keperluanParas...),
	}})
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{2600, 180, 6292},
		Rows: bodyRows, Border: "none", CellPadding: 40, CellPaddingV: 70,
	})
	doc.AddParagraph(docgen.Paragraph{ExactLine: 200})

	// Tabel pajak kiri + kotak paraf PPK kanan.
	nilaiPajak := func(n int64) string {
		if n == 0 {
			return "Rp. -"
		}
		return cuti.FormatRupiah(n)
	}
	taxTable := docgen.Table{
		Width: 4850, Columns: []int{2800, 2050},
		Rows: []docgen.Row{
			{Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Jumlah Uang", false)),
				sppdCell(sppdParagraph(cuti.FormatRupiah(k.JumlahUang), false)),
			}},
			{Cells: []docgen.Cell{
				sppdCell(sppdParagraph("PPN", false)),
				sppdCell(sppdParagraph(nilaiPajak(k.PPN), false)),
			}},
			{Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Sisa", false)),
				sppdCell(sppdParagraph(cuti.FormatRupiah(k.Sisa), false)),
			}},
			{Cells: []docgen.Cell{
				sppdCell(sppdParagraph("PPh", false)),
				sppdCell(sppdParagraph(nilaiPajak(k.PPh), false)),
			}},
			{Cells: []docgen.Cell{
				sppdCell(sppdParagraph("Jumlah Dibayarkan", true)),
				sppdCell(sppdParagraph(cuti.FormatRupiah(k.JumlahDibayarkan), true)),
			}},
		},
		Border: "grid", CellPadding: 60, CellPaddingV: 30,
	}
	rightCell := docgen.Cell{Borderless: true, VAlign: "top"}
	if k.TampilkanKotakParafPPK {
		headerParas := []docgen.Paragraph{
			{
				Align: "center",
				Runs:  []docgen.Run{{Text: "PPK-SKPD", Bold: true, Size: 18, Font: sppdFont}},
			},
		}
		if kode := strings.ToUpper(strings.TrimSpace(inst.KodeInstansiSurat)); kode != "" {
			headerParas = append(headerParas, docgen.Paragraph{
				Align: "center",
				Runs:  []docgen.Run{{Text: kode, Size: 16, Font: sppdFont}},
			})
		}
		headerParas = append(headerParas, docgen.Paragraph{
			Align: "center",
			Runs:  []docgen.Run{{Text: "PARAF", Bold: true, Size: 16, Font: sppdFont}},
		})
		rightCell.Tables = []docgen.Table{{
			Width: 3872, Columns: []int{1936, 1936},
			Rows: []docgen.Row{
				{
					Height: 420,
					Cells: []docgen.Cell{{
						ColSpan:    2,
						Paragraphs: headerParas,
						VAlign:     "center",
					}},
				},
				{
					Height: 1100,
					Cells: []docgen.Cell{
						{Paragraphs: []docgen.Paragraph{sppdParagraph("I", false)}, VAlign: "top"},
						{Paragraphs: []docgen.Paragraph{sppdParagraph("II", false)}, VAlign: "top"},
					},
				},
			},
			Border: "grid", CellPadding: 80, CellPaddingV: 30,
		}}
	}
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4850, 350, 3872},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{Borderless: true, VAlign: "top", Tables: []docgen.Table{taxTable}},
				{Borderless: true, VAlign: "top"},
				rightCell,
			},
		}},
		Border: "none", CellPadding: 0, CellPaddingV: 0,
	})
	doc.AddParagraph(docgen.Paragraph{ExactLine: 180})

	kota := strings.TrimSpace(k.KotaKwitansi)
	tanggalTT := kwitansiTanggalTandaTerima(k)
	if kota != "" {
		tanggalTT = kota + ", " + tanggalTT
	}
	tanggalLunas := ""
	if k.TanggalLunas != nil && !k.TanggalLunas.IsZero() {
		tanggalLunas = cuti.FormatTanggalIndo(*k.TanggalLunas)
	}

	namaTebalGarisBawah := func(nama string) docgen.Paragraph {
		return docgen.Paragraph{
			Runs: []docgen.Run{{
				Text: strings.TrimSpace(nama), Bold: true, Underline: true, Size: sppdFontSize, Font: sppdFont,
			}},
			Line: 220,
		}
	}
	signCell := func(topLines []docgen.Paragraph, label, nama, identitas string) docgen.Cell {
		paras := append([]docgen.Paragraph{}, topLines...)
		paras = append(paras,
			sppdParagraph(label, false),
			docgen.Paragraph{ExactLine: 620},
			namaTebalGarisBawah(nama),
		)
		if strings.TrimSpace(identitas) != "" {
			paras = append(paras, sppdParagraph(identitas, false))
		}
		return docgen.Cell{Borderless: true, VAlign: "top", Paragraphs: paras}
	}
	bendaharaNIP := ""
	if strings.TrimSpace(k.BendaharaNIP) != "" {
		bendaharaNIP = "NIP. " + FormatNIPIndo(k.BendaharaNIP)
	}
	bendaharaTop := []docgen.Paragraph{
		sppdParagraph("Lunas dibayar", false),
		sppdParagraph("Tanggal : "+tanggalLunas, false),
	}
	penerimaTop := []docgen.Paragraph{{
		Align: "right",
		Runs:  []docgen.Run{{Text: tanggalTT, Size: 18, Font: sppdFont}},
		Line:  220,
	}}
	penerimaCell := signCell(penerimaTop, "Penerima,", k.PenerimaNama,
		identitasPegawaiLine(k.PenerimaLabelIdentitas, k.PenerimaNomorIdentitas))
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
	bottomLeft := signCell([]docgen.Paragraph{sppdParagraph("Setuju dibayar", false)}, paLabel+",", k.PANama, paNIP)
	bottomRight := signCell(nil, "Pejabat Pelaksana Teknis Kegiatan,", k.PPTKNama, pptkNIP)
	topLeft := signCell(bendaharaTop, "Bendahara Pengeluaran,", k.BendaharaNama, bendaharaNIP)
	doc.AddTable(docgen.Table{
		Width: perjalananDocWidth, Columns: []int{4200, 672, 4200},
		Rows: []docgen.Row{
			{Cells: []docgen.Cell{
				topLeft,
				{Borderless: true},
				penerimaCell,
			}},
			{
				Height:     300,
				Borderless: true,
				CantSplit:  true,
				Cells: []docgen.Cell{{
					ColSpan:    3,
					Borderless: true,
					Paragraphs: []docgen.Paragraph{{}},
				}},
			},
			{Cells: []docgen.Cell{
				bottomLeft,
				{Borderless: true},
				bottomRight,
			}},
		},
		Border: "none", CellPadding: 60, CellPaddingV: 20,
	})
	return doc.Bytes()
}
