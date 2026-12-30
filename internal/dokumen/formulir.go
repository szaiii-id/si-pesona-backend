package dokumen

import (
	"fmt"
	"strconv"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

func RenderFormulir(data *Data, instansi *entity.PengaturanInstansi) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: 454, Right: 567, Bottom: 454, Left: 567, Header: 709, Footer: 709}
	doc.DefaultFont = fontSerif
	doc.DefaultSize = 18
	total := contentWidth(doc)

	tanggalSurat := cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat)
	doc.AddParagraph(docgen.Paragraph{
		Runs:  []docgen.Run{{Text: fmt.Sprintf("%s, %s", instansi.Kota, tanggalSurat), Size: 18}},
		Align: "right",
	})
	headIndent := 5600
	for _, line := range []string{
		"Kepada :",
		"Yth. GUBERNUR KALIMANTAN SELATAN",
		"Cq. Kepala BKD Prov. Kalsel",
		"Di –",
		"Banjarbaru",
	} {
		doc.AddParagraph(docgen.Paragraph{
			Runs:       []docgen.Run{{Text: line, Size: 18}},
			IndentLeft: headIndent,
		})
	}
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "FORMULIR PERMINTAAN DAN PEMBERIAN CUTI", Bold: true, Size: 28}},
		Align:       "center",
		SpaceBefore: 60,
		SpaceAfter:  50,
	})

	rows := make([]docgen.Row, 0, 40)

	// I. DATA PEGAWAI
	rows = append(rows, sectionHeaderRow("I.   DATA PEGAWAI", 12))
	rows = append(rows, infoRow(
		textCellSpan(2, "Nama", 18, false, "left"), textCellSpan(4, data.NamaLengkap, 18, false, "left"),
		textCellSpan(2, "N I P", 18, false, "left"), textCellSpan(4, data.Pegawai.NIP, 18, false, "left"),
	))
	rows = append(rows, infoRow(
		textCellSpan(2, "Jabatan", 18, false, "left"), textCellSpan(4, data.Jabatan, 18, false, "left"),
		textCellSpan(2, "Pangkat / Gol.", 18, false, "left"), textCellSpan(4, data.Golongan, 18, false, "left"),
	))
	rows = append(rows, infoRow(
		textCellSpan(2, "Unit Kerja", 18, false, "left"), textCellSpan(6, namaDinasLengkap(instansi), 18, false, "left"),
		textCellSpan(2, "Masa Kerja", 18, false, "left"), textCellSpan(2, data.MasaKerja, 18, false, "left"),
	))

	// II. JENIS CUTI
	rows = append(rows, sectionHeaderRow("II.   JENIS CUTI YANG DIAMBIL *", 12))
	selectedID := data.JenisCuti.ID
	jenisList := data.JenisCutiList
	if len(jenisList) == 0 {
		jenisList = []*entity.JenisCuti{data.JenisCuti}
	}
	for i := 0; i < len(jenisList); i += 2 {
		var cells []docgen.Cell
		for j := i; j < i+2; j++ {
			if j >= len(jenisList) {
				cells = append(cells, emptyCellSpan(6))
				continue
			}
			jc := jenisList[j]
			symbol := "☐"
			if jc.ID == selectedID || strings.EqualFold(jc.Kode, data.JenisCuti.Kode) {
				symbol = "☑"
			}
			p := docgen.Paragraph{Runs: []docgen.Run{
				{Text: symbol, Size: 18, Font: fontSymbol},
				{Text: fmt.Sprintf(" %d. %s", j+1, jc.Nama), Size: 18},
			}}
			cells = append(cells, docgen.Cell{ColSpan: 6, Paragraphs: []docgen.Paragraph{p}})
		}
		rows = append(rows, docgen.Row{Cells: cells})
	}

	// III. ALASAN CUTI
	rows = append(rows, sectionHeaderRow("III.   ALASAN CUTI", 12))
	rows = append(rows, docgen.Row{Height: 260, Cells: []docgen.Cell{{
		ColSpan:    12,
		Paragraphs: []docgen.Paragraph{left(data.Pengajuan.Alasan, 18, false)},
	}}})

	// IV. LAMANYA CUTI
	rows = append(rows, sectionHeaderRow("IV.   LAMANYA CUTI", 12))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{{
		ColSpan: 12,
		Paragraphs: []docgen.Paragraph{left(fmt.Sprintf(
			"Selama %d (%s) HARI KERJA", data.Pengajuan.JumlahHariKerja, cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja),
		), 18, false)},
	}}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{{
		ColSpan: 12,
		Paragraphs: []docgen.Paragraph{left(fmt.Sprintf(
			"Mulai tanggal %s s.d %s",
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai),
		), 18, false)},
	}}})

	// V. CATATAN CUTI
	rows = append(rows, sectionHeaderRow("V.   CATATAN CUTI **", 12))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "Jenis Cuti", 18, true, "center"),
		textCellSpan(2, "Tahun", 18, true, "center"),
		textCellSpan(2, "Sisa", 18, true, "center"),
		textCellSpan(5, "Keterangan", 18, true, "center"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "1. Cuti Tahunan", 18, false, "left"),
		textCellSpan(2, "N–2", 18, false, "center"),
		textCellSpan(2, strconv.Itoa(data.Pengajuan.SisaN2), 18, false, "center"),
		textCellSpan(5, strconv.Itoa(data.Pengajuan.CarryN2), 18, false, "center"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "", 18, false, "left"),
		textCellSpan(2, "N–1", 18, false, "center"),
		textCellSpan(2, strconv.Itoa(data.Pengajuan.SisaN1), 18, false, "center"),
		textCellSpan(5, strconv.Itoa(data.Pengajuan.CarryN1), 18, false, "center"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "", 18, false, "left"),
		textCellSpan(2, "N", 18, false, "center"),
		textCellSpan(2, strconv.Itoa(data.Pengajuan.SisaN), 18, false, "center"),
		textCellSpan(5, data.Pengajuan.SisaNRumus, 18, false, "center"),
	}})
	kuotaTahunan := 12
	if data.Kuota != nil && data.Kuota.KuotaAwal > 0 {
		kuotaTahunan = data.Kuota.KuotaAwal
	}
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{{
		ColSpan: 12,
		Paragraphs: []docgen.Paragraph{left(fmt.Sprintf(
			"Catatan : Cuti Tahunan %d (%s) hari kerja / Tahun",
			kuotaTahunan, cuti.AngkaKeHuruf(kuotaTahunan),
		), 18, false)},
	}}})
	for idx, jc := range jenisList {
		if strings.EqualFold(jc.Kode, "TAHUNAN") {
			continue
		}
		rows = append(rows, docgen.Row{Cells: []docgen.Cell{{
			ColSpan:    12,
			Paragraphs: []docgen.Paragraph{left(fmt.Sprintf("%d. %s", idx+1, jc.Nama), 18, false)},
		}}})
	}

	// VI. ALAMAT SELAMA CUTI + TANDA TANGAN PEGAWAI
	rows = append(rows, sectionHeaderRow("VI.   ALAMAT SELAMA MENJALANKAN CUTI", 12))
	rows = append(rows, docgen.Row{Height: 600, Cells: []docgen.Cell{
		{ColSpan: 4, Paragraphs: []docgen.Paragraph{
			left("Alamat Lengkap", 18, false),
			left(data.Pengajuan.AlamatSelamaCuti, 18, false),
		}},
		{ColSpan: 3, Paragraphs: []docgen.Paragraph{
			left("Telepon", 18, false),
			left(data.Pengajuan.TeleponSelamaCuti, 18, false),
		}},
		{ColSpan: 5, VAlign: "top", Paragraphs: []docgen.Paragraph{
			centered("Hormat Saya,", 18, false),
			{SpaceAfter: 300},
			centered(data.NamaLengkap, 18, true),
			centered("NIP "+data.Pegawai.NIP, 18, false),
		}},
	}})

	// VII. PERTIMBANGAN ATASAN LANGSUNG
	rows = append(rows, sectionHeaderRow("VII.   PERTIMBANGAN ATASAN LANGSUNG", 12))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "Disetujui ***", 18, false, "center"),
		textCellSpan(3, "Perubahan ***", 18, false, "center"),
		textCellSpan(3, "Ditangguhkan ***", 18, false, "center"),
		textCellSpan(3, "Tidak Disetujui ***", 18, false, "center"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		{ColSpan: 6, VAlign: "top", Paragraphs: signatureBlock(data.JabatanAtasan1, data.NamaAtasan1, data.NIPAtasan1)},
		{ColSpan: 6, VAlign: "top", Paragraphs: signatureBlock(data.JabatanAtasan2, data.NamaAtasan2, data.NIPAtasan2)},
	}})

	// VIII. KEPUTUSAN PEJABAT
	rows = append(rows, sectionHeaderRow("VIII.   KEPUTUSAN PEJABAT YANG BERWENANG MEMBERIKAN CUTI", 12))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "Disetujui ***", 18, false, "center"),
		textCellSpan(3, "Perubahan ***", 18, false, "center"),
		textCellSpan(3, "Ditangguhkan ***", 18, false, "center"),
		textCellSpan(3, "Tidak Disetujui ***", 18, false, "center"),
	}})
	rows = append(rows, docgen.Row{Height: 1100, Cells: []docgen.Cell{
		{ColSpan: 8},
		{ColSpan: 4, VAlign: "top", Paragraphs: []docgen.Paragraph{
			centered("KEPALA DINAS", 18, false),
			{SpaceAfter: 300},
			centered(data.NamaKadis, 18, true),
			centered("NIP. "+data.NIPKadis, 18, false),
		}},
	}})

	cols := make([]int, 12)
	base := total / 12
	for i := range cols {
		if i == len(cols)-1 {
			cols[i] = total - base*11
		} else {
			cols[i] = base
		}
	}
	doc.AddTable(docgen.Table{
		Width:       total,
		Columns:     cols,
		Rows:        rows,
		Border:      "grid",
		CellPadding: 60,
	})

	return doc.Bytes()
}

func sectionHeaderRow(text string, span int) docgen.Row {
	return docgen.Row{Cells: []docgen.Cell{{
		ColSpan: span,
		Paragraphs: []docgen.Paragraph{{
			Runs: []docgen.Run{{Text: text, Bold: true, Size: 18}},
		}},
	}}}
}

func textCellSpan(span int, text string, size int, bold bool, align string) docgen.Cell {
	return docgen.Cell{
		ColSpan: span,
		Paragraphs: []docgen.Paragraph{{
			Runs:  []docgen.Run{{Text: text, Bold: bold, Size: size}},
			Align: align,
		}},
	}
}

func emptyCellSpan(span int) docgen.Cell {
	return docgen.Cell{
		ColSpan:    span,
		Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Size: 18}}}},
	}
}

func infoRow(cells ...docgen.Cell) docgen.Row {
	return docgen.Row{Cells: cells}
}

func signatureBlock(jabatan, nama, nip string) []docgen.Paragraph {
	if strings.TrimSpace(jabatan) == "" {
		jabatan = "-"
	}
	if strings.TrimSpace(nama) == "" {
		nama = "-"
	}
	if strings.TrimSpace(nip) == "" {
		nip = "-"
	}
	return []docgen.Paragraph{
		centered(jabatan, 18, false),
		{SpaceAfter: 300},
		centered(nama, 18, true),
		centered("NIP. "+nip, 18, false),
	}
}
