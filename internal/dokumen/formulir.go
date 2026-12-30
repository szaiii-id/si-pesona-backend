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
		Runs:        []docgen.Run{{Text: "FORMULIR PERMINTAAN DAN PEMBERIAN CUTI", Bold: true, Size: 24}},
		Align:       "center",
		SpaceBefore: 80,
		SpaceAfter:  80,
	})

	// I. DATA PEGAWAI
	ivCols := []int{1800, 3600, 1900, total - 7300}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: ivCols,
		Rows: []docgen.Row{
			sectionHeaderRow("I.   DATA PEGAWAI", 4),
			{Cells: []docgen.Cell{
				cellText("Nama", 18, false, "left"),
				cellText(data.NamaLengkap, 18, false, "left"),
				cellText("N I P", 18, false, "left"),
				cellText(data.Pegawai.NIP, 18, false, "left"),
			}},
			{Cells: []docgen.Cell{
				cellText("Jabatan", 18, false, "left"),
				cellText(data.Jabatan, 18, false, "left"),
				cellText("Pangkat / Gol.", 18, false, "left"),
				cellText(data.Golongan, 18, false, "left"),
			}},
			{Cells: []docgen.Cell{
				cellText("Unit Kerja", 18, false, "left"),
				cellText(namaDinasLengkap(instansi), 18, false, "left"),
				cellText("Masa Kerja", 18, false, "left"),
				cellText(data.MasaKerja, 18, false, "left"),
			}},
		},
		Border: "grid",
	})

	// II. JENIS CUTI
	selectedID := data.JenisCuti.ID
	checkRows := []docgen.Row{sectionHeaderRow("II.   JENIS CUTI YANG DIAMBIL *", 2)}
	jenisList := data.JenisCutiList
	if len(jenisList) == 0 {
		jenisList = []*entity.JenisCuti{data.JenisCuti}
	}
	half := total / 2
	for i := 0; i < len(jenisList); i += 2 {
		var cells []docgen.Cell
		for j := i; j < i+2; j++ {
			if j >= len(jenisList) {
				cells = append(cells, docgen.Cell{Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Size: 18}}}}})
				continue
			}
			jc := jenisList[j]
			symbol := "☐"
			if jc.ID == selectedID || strings.EqualFold(jc.Kode, data.JenisCuti.Kode) {
				symbol = "☑"
			}
			cells = append(cells, docgen.Cell{Paragraphs: []docgen.Paragraph{{
				Runs: []docgen.Run{
					{Text: symbol, Size: 18, Font: fontSymbol},
					{Text: fmt.Sprintf(" %d. %s", j+1, jc.Nama), Size: 18},
				},
			}}})
		}
		checkRows = append(checkRows, docgen.Row{Cells: cells})
	}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{half, total - half},
		Rows:    checkRows,
		Border:  "grid",
	})

	// III. ALASAN CUTI
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{total},
		Rows: []docgen.Row{
			sectionHeaderRow("III.   ALASAN CUTI", 1),
			{Height: 420, Cells: []docgen.Cell{{
				Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Text: data.Pengajuan.Alasan, Size: 18}}}},
			}}},
		},
		Border: "grid",
	})

	// IV. LAMANYA CUTI
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{total},
		Rows: []docgen.Row{
			sectionHeaderRow("IV.   LAMANYA CUTI", 1),
			{Cells: []docgen.Cell{{Paragraphs: []docgen.Paragraph{{
				Runs: []docgen.Run{{Text: fmt.Sprintf("Selama %d (%s) HARI KERJA", data.Pengajuan.JumlahHariKerja, cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja)), Size: 18}},
			}}}}},
			{Cells: []docgen.Cell{{Paragraphs: []docgen.Paragraph{{
				Runs: []docgen.Run{{Text: fmt.Sprintf("Mulai tanggal %s s.d %s", cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai), cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai)), Size: 18}},
			}}}}},
		},
		Border: "grid",
	})

	// V. CATATAN CUTI
	catatanRows := []docgen.Row{
		sectionHeaderRow("V.   CATATAN CUTI **", 4),
		{Cells: []docgen.Cell{
			cellText("Jenis Cuti", 18, true, "center"),
			cellText("Tahun", 18, true, "center"),
			cellText("Sisa", 18, true, "center"),
			cellText("Keterangan", 18, true, "center"),
		}},
		{Cells: []docgen.Cell{
			cellText("1. Cuti Tahunan", 18, false, "left"),
			cellText("N–2", 18, false, "center"),
			cellText(strconv.Itoa(data.Pengajuan.SisaN2), 18, false, "center"),
			cellText(strconv.Itoa(data.Pengajuan.CarryN2), 18, false, "center"),
		}},
		{Cells: []docgen.Cell{
			cellText("", 18, false, "left"),
			cellText("N–1", 18, false, "center"),
			cellText(strconv.Itoa(data.Pengajuan.SisaN1), 18, false, "center"),
			cellText(strconv.Itoa(data.Pengajuan.CarryN1), 18, false, "center"),
		}},
		{Cells: []docgen.Cell{
			cellText("", 18, false, "left"),
			cellText("N", 18, false, "center"),
			cellText(strconv.Itoa(data.Pengajuan.SisaN), 18, false, "center"),
			cellText(data.Pengajuan.SisaNRumus, 18, false, "center"),
		}},
	}
	kuotaTahunan := 12
	if data.Kuota != nil && data.Kuota.KuotaAwal > 0 {
		kuotaTahunan = data.Kuota.KuotaAwal
	}
	catatanRows = append(catatanRows, docgen.Row{Cells: []docgen.Cell{{
		ColSpan: 4,
		Paragraphs: []docgen.Paragraph{{
			Runs: []docgen.Run{{Text: fmt.Sprintf("Catatan : Cuti Tahunan %d (%s) hari kerja / Tahun", kuotaTahunan, cuti.AngkaKeHuruf(kuotaTahunan)), Size: 18}},
		}},
	}}})
	for idx, jc := range jenisList {
		if strings.EqualFold(jc.Kode, "TAHUNAN") {
			continue
		}
		catatanRows = append(catatanRows, docgen.Row{Cells: []docgen.Cell{{
			ColSpan:    4,
			Paragraphs: []docgen.Paragraph{{Runs: []docgen.Run{{Text: fmt.Sprintf("%d. %s", idx+1, jc.Nama), Size: 18}}}},
		}}})
	}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{2800, 1500, 1500, total - 5800},
		Rows:    catatanRows,
		Border:  "grid",
	})

	// VI. ALAMAT SELAMA CUTI
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{2200, total - 2200},
		Rows: []docgen.Row{
			sectionHeaderRow("VI.   ALAMAT SELAMA MENJALANKAN CUTI", 2),
			{Cells: []docgen.Cell{cellText("Alamat Lengkap", 18, false, "left"), cellText(data.Pengajuan.AlamatSelamaCuti, 18, false, "left")}},
			{Cells: []docgen.Cell{cellText("Telepon", 18, false, "left"), cellText(data.Pengajuan.TeleponSelamaCuti, 18, false, "left")}},
		},
		Border: "grid",
	})

	// Tanda tangan pegawai
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{total - 4000, 4000},
		Rows: []docgen.Row{{Cells: []docgen.Cell{
			{},
			{Paragraphs: []docgen.Paragraph{
				centered("Hormat Saya,", 18, false),
				{SpaceAfter: 120},
				centered(data.NamaLengkap, 18, true),
				centered("NIP "+data.Pegawai.NIP, 18, false),
			}},
		}}},
		Border: "none",
	})

	// VII. PERTIMBANGAN ATASAN LANGSUNG
	quarter := total / 4
	cols4 := []int{quarter, quarter, quarter, total - 3*quarter}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: cols4,
		Rows: []docgen.Row{
			sectionHeaderRow("VII.   PERTIMBANGAN ATASAN LANGSUNG", 4),
			{Cells: []docgen.Cell{
				cellText("Disetujui ***", 18, false, "center"),
				cellText("Perubahan ***", 18, false, "center"),
				cellText("Ditangguhkan ***", 18, false, "center"),
				cellText("Tidak Disetujui ***", 18, false, "center"),
			}},
			{Cells: []docgen.Cell{
				{ColSpan: 2, VAlign: "top", Paragraphs: signatureBlock(data.JabatanAtasan1, data.NamaAtasan1, data.NIPAtasan1)},
				{ColSpan: 2, VAlign: "top", Paragraphs: signatureBlock(data.JabatanAtasan2, data.NamaAtasan2, data.NIPAtasan2)},
			}},
		},
		Border: "grid",
	})

	// VIII. KEPUTUSAN PEJABAT
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: cols4,
		Rows: []docgen.Row{
			sectionHeaderRow("VIII.   KEPUTUSAN PEJABAT YANG BERWENANG MEMBERIKAN CUTI", 4),
			{Cells: []docgen.Cell{
				cellText("Disetujui ***", 18, false, "center"),
				cellText("Perubahan ***", 18, false, "center"),
				cellText("Ditangguhkan ***", 18, false, "center"),
				cellText("Tidak Disetujui ***", 18, false, "center"),
			}},
		},
		Border: "grid",
	})
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{total - 4000, 4000},
		Rows: []docgen.Row{{Height: 600, Cells: []docgen.Cell{
			{},
			{VAlign: "top", Paragraphs: []docgen.Paragraph{
				centered("KEPALA DINAS", 18, false),
				{SpaceAfter: 120},
				centered(data.NamaKadis, 18, true),
				centered("NIP. "+data.NIPKadis, 18, false),
			}},
		}}},
		Border: "grid",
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

func cellText(text string, size int, bold bool, align string) docgen.Cell {
	return docgen.Cell{Paragraphs: []docgen.Paragraph{{
		Runs:  []docgen.Run{{Text: text, Bold: bold, Size: size}},
		Align: align,
	}}}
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
		{SpaceAfter: 120},
		centered(nama, 18, true),
		centered("NIP. "+nip, 18, false),
	}
}
