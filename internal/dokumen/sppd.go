package dokumen

import (
	"fmt"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

const (
	sppdFont              = "Arial"
	sppdMarginSide        = 1100 // ~19 mm
	sppdMarginTop         = 794  // 14 mm
	sppdMarginBottom      = 850  // 15 mm
	sppdTableWidth        = 11906 - 2*sppdMarginSide
	sppdRowNoWidth        = 520
	sppdRowLblWidth       = 3300
	sppdTanggalLahirWidth = 2700
	sppdKeteranganWidth   = 3186
	sppdPrefixIndent      = 240
	sppdPengikutIndent    = 260
	sppdDocFontSize       = 20 // 10 pt
	sppdFontSize          = 18 // dipertahankan untuk dokumen perjalanan lain
)

func sppdParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Size: 18, Font: sppdFont,
		}},
		Line: 220,
	}
}

func sppdDocParagraph(text string, bold bool) docgen.Paragraph {
	return docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: text, Bold: bold, Size: sppdDocFontSize, Font: sppdFont,
		}},
		Line: 240,
	}
}

func sppdDocAligned(text string, bold bool, align string) docgen.Paragraph {
	p := sppdDocParagraph(text, bold)
	p.Align = align
	return p
}

func sppdDocLines(lines ...string) []docgen.Paragraph {
	out := make([]docgen.Paragraph, 0, len(lines))
	for _, line := range lines {
		out = append(out, sppdDocParagraph(line, false))
	}
	return out
}

func sppdCell(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top"}
}

func sppdBorderlessCell(paragraphs ...docgen.Paragraph) docgen.Cell {
	return docgen.Cell{Paragraphs: paragraphs, VAlign: "top", Borderless: true}
}

func sppdWithBorders(cell docgen.Cell, hideTop, hideBottom bool) docgen.Cell {
	cell.NoTopBorder = hideTop
	cell.NoBottomBorder = hideBottom
	cell.NoTopPadding = hideTop
	cell.NoBottomPadding = hideBottom
	return cell
}

func sppdValueOrDash(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "-"
	}
	return v
}

func sppdPrefixParagraph(prefix, value string, bold bool) docgen.Paragraph {
	p := sppdDocParagraph(prefix+"\t"+sppdValueOrDash(value), bold)
	p.IndentLeft = sppdPrefixIndent
	p.Hanging = sppdPrefixIndent
	p.Tabs = []docgen.TabStop{{Val: "left", Pos: sppdPrefixIndent}}
	return p
}

func sppdIndentedParagraph(text string, indent int, bold bool) docgen.Paragraph {
	p := sppdDocParagraph(text, bold)
	p.IndentLeft = indent
	return p
}

func sppdPengikutLine(no int, nama string) docgen.Paragraph {
	p := sppdDocParagraph(fmt.Sprintf("%d.\t%s", no, strings.TrimSpace(nama)), false)
	p.IndentLeft = sppdPengikutIndent
	p.Hanging = sppdPengikutIndent
	p.Tabs = []docgen.TabStop{{Val: "left", Pos: sppdPengikutIndent}}
	return p
}

func sppdPengikutHeaderParagraph() docgen.Paragraph {
	p := sppdDocParagraph("", false)
	p.Tabs = []docgen.TabStop{{Val: "center", Pos: 2200}}
	p.Runs = []docgen.Run{
		{Text: "Pengikut :\t", Size: sppdDocFontSize, Font: sppdFont},
		{Text: "Nama", Bold: true, Size: sppdDocFontSize, Font: sppdFont},
	}
	return p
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

func newSppdDocument() *docgen.Document {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{
		Top: sppdMarginTop, Right: sppdMarginSide,
		Bottom: sppdMarginBottom, Left: sppdMarginSide,
		Header: 400, Footer: 400,
	}
	doc.DefaultFont = sppdFont
	doc.DefaultSize = sppdDocFontSize
	return doc
}

func addSppdLembar1(doc *docgen.Document, s *entity.Sppd, instansi *entity.PengaturanInstansi, logo []byte) error {
	if s == nil {
		return fmt.Errorf("data SPPD kosong")
	}
	if instansi == nil {
		instansi = &entity.PengaturanInstansi{}
	}

	addKopSPT(doc, instansi, logo)

	// Pojok kanan atas: label | titik dua | nilai. Kolom titik dua tunggal
	// menjaga ketiga titik dua sejajar vertikal.
	metaRows := []docgen.Row{
		{Cells: []docgen.Cell{
			sppdCell(sppdDocParagraph("Lembar Ke", false)),
			sppdCell(sppdDocParagraph(":", false)),
			sppdCell(sppdDocParagraph(strings.TrimSpace(s.LembarKe), false)),
		}},
		{Cells: []docgen.Cell{
			sppdCell(sppdDocParagraph("Kode No.", false)),
			sppdCell(sppdDocParagraph(":", false)),
			sppdCell(sppdDocParagraph(strings.TrimSpace(s.KodeKlasifikasi), false)),
		}},
		{Cells: []docgen.Cell{
			sppdCell(sppdDocParagraph("Nomor", false)),
			sppdCell(sppdDocParagraph(":", false)),
			sppdCell(sppdDocParagraph(strings.TrimSpace(s.NomorLengkap), false)),
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        5600,
		Columns:      []int{1400, 160, 4040},
		Rows:         metaRows,
		Border:       "none",
		Align:        "right",
		CellPadding:  20,
		CellPaddingV: 20,
	})

	judul := judulSppd(instansi)
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: judul, Bold: true, Underline: true, Size: 24, Font: sppdFont}},
		Align:       "center",
		SpaceBefore: 220,
		SpaceAfter:  200,
	})

	// Butir 1: nama pengguna anggaran / pemberi perintah.
	butir1 := strings.TrimSpace(s.PemberiPerintah)
	if butir1 == "" {
		butir1 = strings.TrimSpace(s.PALabel)
	}
	if butir1 == "" {
		butir1 = "-"
	}

	// Butir 2: nama dan identitas pegawai (NIP. konsisten untuk label NIP).
	namaPegawai := strings.ToUpper(strings.TrimSpace(s.PegawaiNama))
	labelIdentitas := strings.TrimSpace(s.PegawaiLabelIdentitas)
	if labelIdentitas == "" {
		labelIdentitas = "NIP"
	}
	identitasLine := identitasPegawaiLine(labelIdentitas, s.PegawaiNomorIdentitas)
	butir2 := []string{namaPegawai, identitasLine}

	pangkatGolongan := sppdValueOrDash(teksOpsional(s.PegawaiPangkatGolongan))
	jabatan := sppdValueOrDash(s.PegawaiJabatan)
	tingkatBiaya := sppdValueOrDash(s.TingkatBiaya)

	tempatBerangkat := sppdValueOrDash(s.TempatBerangkat)
	tempatTujuan := sppdValueOrDash(s.TempatTujuan)
	lokasiTujuan := strings.TrimSpace(s.LokasiTujuanLengkap)
	if strings.EqualFold(lokasiTujuan, strings.TrimSpace(s.TempatTujuan)) {
		lokasiTujuan = ""
	}

	tanggalBerangkat := FormatRentangTanggalIndo(s.TanggalBerangkat, s.TanggalBerangkat)
	tanggalKembali := FormatRentangTanggalIndo(s.TanggalKembali, s.TanggalKembali)
	lamaHari := s.LamaHari
	if lamaHari < 1 {
		lamaHari = 1
	}

	akunLine := fmt.Sprintf("(%s) (%s)", strings.TrimSpace(s.KodeSubKegiatan), strings.TrimSpace(s.KodeRekening))

	rows := make([]docgen.Row, 0, 24)

	// Baris 1
	rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{
		sppdCell(sppdDocParagraph("1.", false)),
		sppdCell(sppdDocParagraph("Pengguna Anggaran", false)),
		{ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdDocParagraph(butir1, false)}},
	}})

	// Baris 2
	rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{
		sppdCell(sppdDocParagraph("2.", false)),
		sppdCell(sppdDocParagraph("Nama/NIP Pegawai yang melaksanakan perjalanan dinas", false)),
		{ColSpan: 2, VAlign: "top", Paragraphs: sppdDocLines(butir2...)},
	}})

	// Baris 3: sub-baris a./b./c. dengan nomor di-vMerge dan garis dalam disembunyikan.
	row3 := []struct{ prefix, label, value string }{
		{"a.", "Pangkat dan Golongan", pangkatGolongan},
		{"b.", "Jabatan", jabatan},
		{"c.", "Tingkat Biaya Perjalanan Dinas", tingkatBiaya},
	}
	for i, it := range row3 {
		noCell := docgen.Cell{VAlign: "top"}
		if i == 0 {
			noCell.Paragraphs = []docgen.Paragraph{sppdDocParagraph("3.", false)}
			noCell.VMerge = "restart"
		} else {
			noCell.VMerge = "continue"
		}
		hideTop, hideBottom := i > 0, i < len(row3)-1
		noCell = sppdWithBorders(noCell, hideTop, hideBottom)
		labelCell := sppdWithBorders(sppdCell(sppdPrefixParagraph(it.prefix, it.label, false)), hideTop, hideBottom)
		valueCell := sppdWithBorders(docgen.Cell{
			ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdPrefixParagraph(it.prefix, it.value, false)},
		}, hideTop, hideBottom)
		rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{noCell, labelCell, valueCell}})
	}

	// Baris 4
	rows = append(rows, docgen.Row{
		Height:    780,
		CantSplit: true,
		Cells: []docgen.Cell{
			sppdCell(sppdDocParagraph("4.", false)),
			sppdCell(sppdDocParagraph("Maksud Perjalanan Dinas", false)),
			{ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdDocParagraph(sppdValueOrDash(s.Maksud), false)}},
		},
	})

	// Baris 5
	rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{
		sppdCell(sppdDocParagraph("5.", false)),
		sppdCell(sppdDocParagraph("Alat angkut yang dipergunakan", false)),
		{ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdDocParagraph(sppdValueOrDash(s.AlatAngkut), false)}},
	}})

	// Baris 6: dua sub-baris a./b. dengan hanging indent; alamat tujuan memakai left indent 240.
	row6 := []struct {
		prefix, label, value, extra string
	}{
		{prefix: "a.", label: "Tempat berangkat", value: tempatBerangkat},
		{prefix: "b.", label: "Tempat tujuan", value: tempatTujuan, extra: lokasiTujuan},
	}
	for i, it := range row6 {
		noCell := docgen.Cell{VAlign: "top"}
		if i == 0 {
			noCell.Paragraphs = []docgen.Paragraph{sppdDocParagraph("6.", false)}
			noCell.VMerge = "restart"
		} else {
			noCell.VMerge = "continue"
		}
		hideTop, hideBottom := i > 0, i < len(row6)-1
		noCell = sppdWithBorders(noCell, hideTop, hideBottom)
		labelCell := sppdWithBorders(sppdCell(sppdPrefixParagraph(it.prefix, it.label, false)), hideTop, hideBottom)
		valueParas := []docgen.Paragraph{sppdPrefixParagraph(it.prefix, it.value, false)}
		if it.extra != "" {
			valueParas = append(valueParas, sppdIndentedParagraph(it.extra, sppdPrefixIndent, false))
		}
		valueCell := sppdWithBorders(docgen.Cell{ColSpan: 2, VAlign: "top", Paragraphs: valueParas}, hideTop, hideBottom)
		rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{noCell, labelCell, valueCell}})
	}

	// Baris 7: tiga sub-baris a./b./c.
	row7 := []struct{ prefix, label, value string }{
		{"a.", "Lamanya Perjalanan Dinas", sppdLamaHariText(lamaHari)},
		{"b.", "Tanggal berangkat", tanggalBerangkat},
		{"c.", "Tanggal harus kembali", tanggalKembali},
	}
	for i, it := range row7 {
		noCell := docgen.Cell{VAlign: "top"}
		if i == 0 {
			noCell.Paragraphs = []docgen.Paragraph{sppdDocParagraph("7.", false)}
			noCell.VMerge = "restart"
		} else {
			noCell.VMerge = "continue"
		}
		hideTop, hideBottom := i > 0, i < len(row7)-1
		noCell = sppdWithBorders(noCell, hideTop, hideBottom)
		labelCell := sppdWithBorders(sppdCell(sppdPrefixParagraph(it.prefix, it.label, false)), hideTop, hideBottom)
		valueCell := sppdWithBorders(docgen.Cell{
			ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdPrefixParagraph(it.prefix, it.value, false)},
		}, hideTop, hideBottom)
		rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{noCell, labelCell, valueCell}})
	}

	// Baris 8: pengikut menyatu dengan grid utama; kolom 1 hanya nomor 8 (vMerge),
	// kolom 2 memuat Pengikut : / Nama dan daftar pengikut bernomor.
	rows = append(rows, docgen.Row{
		Height:    360,
		CantSplit: true,
		Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{sppdDocParagraph("8.", false)}, VAlign: "top", VMerge: "restart"},
			sppdCell(sppdPengikutHeaderParagraph()),
			sppdCell(sppdDocAligned("Tanggal Lahir", true, "center")),
			sppdCell(sppdDocAligned("Keterangan", true, "center")),
		},
	})
	jumlahPengikut := len(s.Pengikut)
	if jumlahPengikut < 2 {
		jumlahPengikut = 2
	}
	for i := 0; i < jumlahPengikut; i++ {
		nama, tglLahir, ket := "", "", ""
		if i < len(s.Pengikut) {
			nama = strings.TrimSpace(s.Pengikut[i].Nama)
			tglLahir = strings.TrimSpace(s.Pengikut[i].TanggalLahir)
			ket = strings.TrimSpace(s.Pengikut[i].Keterangan)
		}
		rows = append(rows, docgen.Row{
			Height:    360,
			CantSplit: true,
			Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{{}}, VAlign: "top", VMerge: "continue"},
				sppdCell(sppdPengikutLine(i+1, nama)),
				sppdCell(sppdDocParagraph(tglLahir, false)),
				sppdCell(sppdDocParagraph(ket, false)),
			},
		})
	}

	// Baris 9: Pembebanan Anggaran (3 baris sejajar).
	row9 := []struct{ prefix, label, value string }{
		{"", "Pembebanan Anggaran", ""},
		{"a.", "SKPD", s.PembebananSKPD},
		{"b.", "Akun", akunLine},
	}
	for i, it := range row9 {
		noCell := docgen.Cell{VAlign: "top"}
		if i == 0 {
			noCell.Paragraphs = []docgen.Paragraph{sppdDocParagraph("9.", false)}
			noCell.VMerge = "restart"
		} else {
			noCell.VMerge = "continue"
		}
		hideTop, hideBottom := i > 0, i < len(row9)-1
		noCell = sppdWithBorders(noCell, hideTop, hideBottom)
		var labelPara docgen.Paragraph
		if it.prefix == "" {
			labelPara = sppdDocParagraph(it.label, false)
		} else {
			labelPara = sppdPrefixParagraph(it.prefix, it.label, false)
		}
		labelCell := sppdWithBorders(sppdCell(labelPara), hideTop, hideBottom)
		var valueParas []docgen.Paragraph
		if it.value == "" && it.prefix == "" {
			valueParas = []docgen.Paragraph{{}}
		} else if it.prefix == "" {
			valueParas = []docgen.Paragraph{sppdDocParagraph(it.value, false)}
		} else {
			valueParas = []docgen.Paragraph{sppdPrefixParagraph(it.prefix, it.value, false)}
		}
		valueCell := sppdWithBorders(docgen.Cell{ColSpan: 2, VAlign: "top", Paragraphs: valueParas}, hideTop, hideBottom)
		rows = append(rows, docgen.Row{CantSplit: true, Cells: []docgen.Cell{noCell, labelCell, valueCell}})
	}

	// Baris 10
	rows = append(rows, docgen.Row{
		Height:    640,
		CantSplit: true,
		Cells: []docgen.Cell{
			sppdCell(sppdDocParagraph("10.", false)),
			sppdCell(sppdDocParagraph("Keterangan lain-lain", false)),
			{ColSpan: 2, VAlign: "top", Paragraphs: []docgen.Paragraph{sppdDocParagraph(sppdValueOrDash(s.KeteranganLain), false)}},
		},
	})

	// Pengikut lebih dari dua baris memadatkan padding dan jarak tanda tangan
	// agar formulir tetap muat dalam satu halaman A4.
	cellPaddingV := 80
	signSpacer := 480
	if len(s.Pengikut) > 2 {
		cellPaddingV = 60
		signSpacer = 240
	}
	doc.AddTable(docgen.Table{
		Width:        sppdTableWidth,
		Columns:      []int{sppdRowNoWidth, sppdRowLblWidth, sppdTanggalLahirWidth, sppdKeteranganWidth},
		Rows:         rows,
		Border:       "grid",
		CellPadding:  110,
		CellPaddingV: cellPaddingV,
	})

	if v := strings.TrimSpace(instansi.TeksPerhatianSPPD); v != "" {
		doc.AddParagraph(docgen.Paragraph{
			Runs:        []docgen.Run{{Text: v, Italic: true, Size: 16, Font: sppdFont}},
			SpaceBefore: 80,
			Line:        200,
		})
	}

	// Jarak lega antara tabel dan blok tanda tangan.
	doc.AddParagraph(docgen.Paragraph{ExactLine: signSpacer})

	tempatDikeluarkan := strings.TrimSpace(s.TempatDikeluarkan)
	labelTTD := strings.TrimSpace(s.PenandatanganLabel)
	if labelTTD == "" {
		labelTTD = strings.TrimSpace(s.PALabel)
	}
	if labelTTD == "" {
		labelTTD = "Pengguna Anggaran"
	}

	// Blok tanda tangan mulai sekitar 57% lebar area cetak.
	signLeftWidth := 5500
	metaLabelWidth := 1700
	metaColonWidth := 160
	metaValueWidth := sppdTableWidth - signLeftWidth - metaLabelWidth - metaColonWidth

	signParas := []docgen.Paragraph{
		sppdDocParagraph(strings.ToUpper(labelTTD)+",", false),
		{ExactLine: 1020},
		{
			Runs: []docgen.Run{{
				Text: strings.ToUpper(strings.TrimSpace(s.PenandatanganNama)),
				Bold: true, Size: sppdDocFontSize, Font: sppdFont,
			}},
			Line: 240,
		},
	}
	if instansi.TampilkanPangkatPASPPD && s.PenandatanganPangkat != nil {
		if v := strings.TrimSpace(*s.PenandatanganPangkat); v != "" {
			signParas = append(signParas, sppdDocParagraph(v, false))
		}
	}
	if nip := FormatNIPIndo(strings.TrimSpace(s.PenandatanganNIP)); nip != "" {
		signParas = append(signParas, sppdDocParagraph("NIP. "+nip, false))
	}

	keepRow := func(p docgen.Paragraph) docgen.Paragraph {
		p.KeepNext = true
		return p
	}
	signRows := []docgen.Row{
		{CantSplit: true, Cells: []docgen.Cell{
			{Borderless: true},
			sppdBorderlessCell(keepRow(sppdDocParagraph("Dikeluarkan di", false))),
			sppdBorderlessCell(keepRow(sppdDocParagraph(":", false))),
			sppdBorderlessCell(keepRow(sppdDocParagraph(tempatDikeluarkan, false))),
		}},
		{CantSplit: true, Cells: []docgen.Cell{
			{Borderless: true},
			sppdBorderlessCell(keepRow(sppdDocParagraph("pada tanggal", false))),
			sppdBorderlessCell(keepRow(sppdDocParagraph(":", false))),
			sppdBorderlessCell(keepRow(sppdDocParagraph(cuti.FormatTanggalIndo(s.TanggalDikeluarkan), false))),
		}},
		{CantSplit: true, Cells: []docgen.Cell{
			{Borderless: true},
			{Borderless: true, ColSpan: 3, VAlign: "top", Paragraphs: signParas},
		}},
	}
	doc.AddTable(docgen.Table{
		Width:        sppdTableWidth,
		Columns:      []int{signLeftWidth, metaLabelWidth, metaColonWidth, metaValueWidth},
		Rows:         signRows,
		Border:       "none",
		CellPadding:  0,
		CellPaddingV: 0,
	})

	return nil
}

// RenderSppd merender SPPD 1 lembar A4 portrait (halaman depan saja).
func RenderSppd(s *entity.Sppd, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	doc := newSppdDocument()
	if err := addSppdLembar1(doc, s, instansi, logo); err != nil {
		return nil, err
	}
	return doc.Bytes()
}

// RenderSppdLembar2 merender halaman belakang SPPD (visum tiba-berangkat).
func RenderSppdLembar2(s *entity.Sppd, _ *entity.PengaturanInstansi) ([]byte, error) {
	doc := newSppdDocument()
	if err := addSppdLembar2(doc, s); err != nil {
		return nil, err
	}
	return doc.Bytes()
}

// RenderSppdLengkap merender Lembar 1 dan Lembar 2 dalam satu dokumen.
func RenderSppdLengkap(s *entity.Sppd, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	doc := newSppdDocument()
	if err := addSppdLembar1(doc, s, instansi, logo); err != nil {
		return nil, err
	}
	// Page break kecil di antara Lembar 1 dan Lembar 2 agar tidak membuat halaman kosong.
	doc.AddParagraph(docgen.Paragraph{
		ZeroSpacing: true,
		ExactLine:   20,
		Runs:        []docgen.Run{{PageBreak: true, Size: 2, Font: sppdFont}},
	})
	if err := addSppdLembar2(doc, s); err != nil {
		return nil, err
	}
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
