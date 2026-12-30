package dokumen

import (
	"fmt"
	"strconv"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

// Grid mengikuti proporsi kolom template formulir resmi (19 kolom, total 11057 twips).
var formColumns = []int{1129, 709, 436, 26, 967, 555, 571, 116, 47, 899, 67, 708, 688, 25, 45, 801, 996, 845, 1427}

func RenderFormulir(data *Data, instansi *entity.PengaturanInstansi) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: 454, Right: 567, Bottom: 454, Left: 567, Header: 709, Footer: 709}
	doc.DefaultFont = fontSerif
	doc.DefaultSize = 18
	tableWidth := 0
	for _, w := range formColumns {
		tableWidth += w
	}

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
		SpaceAfter:  60,
	})

	jenisList := data.JenisCutiList
	if len(jenisList) == 0 {
		jenisList = []*entity.JenisCuti{data.JenisCuti}
	}
	selectedID := data.JenisCuti.ID
	jenisLabel := func(i int) string {
		if i < 0 || i >= len(jenisList) {
			return ""
		}
		return fmt.Sprintf("%d. %s", i+1, jenisList[i].Nama)
	}
	checkbox := func(jc *entity.JenisCuti) string {
		if jc.ID == selectedID || strings.EqualFold(jc.Kode, data.JenisCuti.Kode) {
			return "v"
		}
		return ""
	}

	rows := make([]docgen.Row, 0, 40)

	// I. DATA PEGAWAI
	rows = append(rows, sectionHeaderRow("I.   DATA PEGAWAI", 19))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(1, "Nama", 18, false, "left"),
		textCellSpan(11, data.NamaLengkap, 18, false, "left"),
		textCellSpan(4, "N I P", 18, false, "left"),
		textCellSpan(3, data.Pegawai.NIP, 18, false, "left"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(1, "Jabatan", 18, false, "left"),
		textCellSpan(11, data.Jabatan, 18, false, "left"),
		textCellSpan(4, "Pangkat / Gol.", 18, false, "left"),
		textCellSpan(3, data.Golongan, 18, false, "left"),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(1, "Unit Kerja", 18, false, "left"),
		textCellSpan(11, namaDinasLengkap(instansi), 18, false, "left"),
		textCellSpan(4, "Masa Kerja", 18, false, "left"),
		textCellSpan(3, data.MasaKerja, 18, false, "left"),
	}})

	// II. JENIS CUTI — format 4 kolom seperti template resmi: label | checkbox | label | checkbox
	rows = append(rows, sectionHeaderRow("II.   JENIS CUTI YANG DIAMBIL *", 19))
	for i := 0; i < len(jenisList); i += 2 {
		var c1, c2, chk1, chk2 string
		if i < len(jenisList) {
			c1 = jenisLabel(i)
			chk1 = checkbox(jenisList[i])
		}
		if i+1 < len(jenisList) {
			c2 = jenisLabel(i + 1)
			chk2 = checkbox(jenisList[i+1])
		}
		rows = append(rows, docgen.Row{Cells: []docgen.Cell{
			textCellSpan(5, c1, 18, false, "left"),
			textCellSpan(5, chk1, 18, false, "left"),
			textCellSpan(7, c2, 18, false, "left"),
			textCellSpan(2, chk2, 18, false, "left"),
		}})
	}

	// III. ALASAN CUTI
	rows = append(rows, sectionHeaderRow("III.   ALASAN CUTI", 19))
	rows = append(rows, docgen.Row{Height: 300, Cells: []docgen.Cell{{
		ColSpan: 19, Paragraphs: []docgen.Paragraph{left(data.Pengajuan.Alasan, 18, false)},
	}}})

	// IV. LAMANYA CUTI
	rows = append(rows, sectionHeaderRow("IV.   LAMANYA CUTI", 19))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(1, "Selama", 18, false, "left"),
		textCellSpan(10, fmt.Sprintf("%d (%s) HARI KERJA", data.Pengajuan.JumlahHariKerja, cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja)), 18, false, "left"),
		textCellSpan(8, fmt.Sprintf("Mulai tanggal %s s.d %s",
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai)), 18, false, "left"),
	}})

	// V. CATATAN CUTI — replika layout template lama (kiri tabel kuota, kanan daftar jenis cuti)
	rows = append(rows, sectionHeaderRow("V.   CATATAN CUTI **", 19))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(11, jenisLabel(0), 18, false, "left"),
		textCellSpan(7, jenisLabel(1), 18, false, "left"),
		emptyCellSpan(1),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(2, "Tahun", 18, false, "center"),
		textCellSpan(4, "Sisa", 18, false, "center"),
		textCellSpan(5, "Keterangan", 18, false, "center"),
		textCellSpan(7, jenisLabel(2), 18, false, "left"),
		emptyCellSpan(1),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(2, "N – 2", 18, false, "left"),
		textCellSpan(4, strconv.Itoa(data.Pengajuan.SisaN2), 18, false, "left"),
		textCellSpan(5, strconv.Itoa(data.Pengajuan.CarryN2), 18, false, "left"),
		textCellSpan(7, jenisLabel(3), 18, false, "left"),
		emptyCellSpan(1),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(2, "N – 1", 18, false, "left"),
		textCellSpan(4, strconv.Itoa(data.Pengajuan.SisaN1), 18, false, "left"),
		textCellSpan(5, strconv.Itoa(data.Pengajuan.CarryN1), 18, false, "left"),
		textCellSpan(7, jenisLabel(4), 18, false, "left"),
		emptyCellSpan(1),
	}})
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(2, "N", 18, false, "left"),
		textCellSpan(4, strconv.Itoa(data.Pengajuan.SisaN), 18, false, "left"),
		textCellSpan(5, data.Pengajuan.SisaNRumus, 18, false, "center"),
		textCellSpan(7, jenisLabel(5), 18, false, "left"),
		emptyCellSpan(1),
	}})
	kuotaTahunan := 12
	if data.Kuota != nil && data.Kuota.KuotaAwal > 0 {
		kuotaTahunan = data.Kuota.KuotaAwal
	}
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{{
		ColSpan: 19,
		Paragraphs: []docgen.Paragraph{left(fmt.Sprintf(
			"Catatan : Cuti Tahunan %d (%s) hari kerja / Tahun",
			kuotaTahunan, cuti.AngkaKeHuruf(kuotaTahunan),
		), 18, false)},
	}}})

	// VI. ALAMAT SELAMA CUTI + tanda tangan pegawai
	rows = append(rows, sectionHeaderRow("VI.   ALAMAT SELAMA MENJALANKAN CUTI", 19))
	rows = append(rows, docgen.Row{Height: 700, Cells: []docgen.Cell{
		{ColSpan: 7, Paragraphs: []docgen.Paragraph{
			left("Alamat Lengkap", 18, false),
			left(data.Pengajuan.AlamatSelamaCuti, 18, false),
		}},
		{ColSpan: 7, Paragraphs: []docgen.Paragraph{
			left("Telepon", 18, false),
			left(data.Pengajuan.TeleponSelamaCuti, 18, false),
		}},
		{ColSpan: 5, VAlign: "top", Paragraphs: []docgen.Paragraph{
			centered("Hormat Saya,", 18, false),
			{SpaceAfter: 240},
			centered(data.NamaLengkap, 18, true),
			centered("NIP "+data.Pegawai.NIP, 18, false),
		}},
	}})

	// VII. PERTIMBANGAN ATASAN LANGSUNG
	rows = append(rows, sectionHeaderRow("VII.   PERTIMBANGAN ATASAN LANGSUNG", 19))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(3, "Disetujui ***", 18, false, "left"),
		textCellSpan(5, "Perubahan ***", 18, false, "left"),
		textCellSpan(5, "Ditangguhkan ***", 18, false, "left"),
		textCellSpan(6, "Tidak Disetujui ***", 18, false, "left"),
	}})
	rows = append(rows, docgen.Row{Height: 180, Cells: []docgen.Cell{
		emptyCellSpan(3), emptyCellSpan(5), emptyCellSpan(5), emptyCellSpan(6),
	}})
	atasanParagraphs := []docgen.Paragraph{
		centered(data.JabatanAtasan1, 18, false),
		{SpaceAfter: 120},
		centered(data.NamaAtasan1, 18, true),
		centered("NIP. "+data.NIPAtasan1, 18, false),
		{SpaceAfter: 120},
		centered(data.JabatanAtasan2, 18, false),
		{SpaceAfter: 120},
		centered(data.NamaAtasan2, 18, true),
		centered("NIP. "+data.NIPAtasan2, 18, false),
	}
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		{ColSpan: 13},
		{ColSpan: 6, VAlign: "top", Paragraphs: atasanParagraphs},
	}})
	rows = append(rows, docgen.Row{Height: 300, Cells: []docgen.Cell{
		{ColSpan: 13},
		{ColSpan: 6},
	}})

	// VIII. KEPUTUSAN PEJABAT
	rows = append(rows, sectionHeaderRow("VIII.   KEPUTUSAN PEJABAT YANG BERWENANG MEMBERIKAN CUTI", 19))
	rows = append(rows, docgen.Row{Cells: []docgen.Cell{
		textCellSpan(4, "Disetujui ***", 18, false, "left"),
		textCellSpan(5, "Perubahan ***", 18, false, "left"),
		textCellSpan(6, "Ditangguhkan ***", 18, false, "left"),
		textCellSpan(4, "Tidak Disetujui ***", 18, false, "left"),
	}})
	rows = append(rows, docgen.Row{Height: 180, Cells: []docgen.Cell{
		emptyCellSpan(4), emptyCellSpan(5), emptyCellSpan(6), emptyCellSpan(4),
	}})
	rows = append(rows, docgen.Row{Height: 1000, Cells: []docgen.Cell{
		{ColSpan: 15},
		{ColSpan: 4, VAlign: "top", Paragraphs: []docgen.Paragraph{
			centered("KEPALA DINAS", 18, false),
			{SpaceAfter: 240},
			centered(data.NamaKadis, 18, true),
			centered("NIP. "+data.NIPKadis, 18, false),
		}},
	}})

	doc.AddTable(docgen.Table{
		Width:       tableWidth,
		Columns:     formColumns,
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
