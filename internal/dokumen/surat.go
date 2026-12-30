package dokumen

import (
	"fmt"
	"strings"

	"si-pesona-backend/internal/docgen"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/utils/cuti"
)

func RenderSurat(data *Data, instansi *entity.PengaturanInstansi, logo []byte) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: 448, Right: 1440, Bottom: 567, Left: 1701, Header: 170, Footer: 709}
	doc.DefaultFont = fontSerif
	doc.DefaultSize = 22

	addKop(doc, instansi, logo)

	jenisNama := strings.ToUpper(strings.TrimSpace(data.JenisCuti.Nama))
	doc.AddParagraph(titleParagraph("SURAT IZIN " + jenisNama))
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Nomor: " + nomorSurat(instansi, data.Pengajuan.NomorUrutSurat, data.Pengajuan.TanggalSurat.Year()), Size: 22}},
		Align:      "center",
		SpaceAfter: 140,
	})

	doc.AddParagraph(docgen.Paragraph{
		Runs: []docgen.Run{{
			Text: fmt.Sprintf("Diberikan %s untuk Tahun %d kepada %s :",
				jenisNama, data.Pengajuan.TanggalMulai.Year(), kategoriPegawaiText(data)),
			Size: 22,
		}},
		Align:      "both",
		SpaceAfter: 60,
	})

	total := contentWidth(doc)
	labelWidth := 2600
	valueWidth := total - labelWidth
	dataRows := []struct{ label, value string }{
		{"Nama", data.NamaLengkap},
		{"NIP", data.Pegawai.NIP},
		{"Pangkat/Gol", data.Golongan},
		{"Jabatan", data.Jabatan},
		{"Satuan Organisasi", namaDinasLengkap(instansi)},
	}
	var rows []docgen.Row
	for _, r := range dataRows {
		rows = append(rows, docgen.Row{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left(r.label, 22, false)}},
			{Paragraphs: []docgen.Paragraph{left(": "+r.value, 22, false)}},
		}})
	}
	doc.AddTable(docgen.Table{
		Width:       total,
		Columns:     []int{labelWidth, valueWidth},
		Rows:        rows,
		Border:      "none",
		CellPadding: 30,
	})
	doc.AddParagraph(docgen.Paragraph{SpaceAfter: 60})

	poin := []struct {
		num  string
		text string
	}{
		{"1.", fmt.Sprintf("Selama %d (%s) HARI KERJA terhitung mulai %s sampai dengan %s",
			data.Pengajuan.JumlahHariKerja,
			cuti.AngkaKeHuruf(data.Pengajuan.JumlahHariKerja),
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
			cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai))},
		{"2.", "Sebelum menjalankan Cuti menyerahkan pekerjaan kepada atasan langsung atau pejabat yang ditentukan."},
		{"3.", "Setelah selesai menjalankan Cuti wajib melaporkan diri kepada atasan langsungnya dan bekerja kembali sebagaimana mestinya."},
		{"4.", fmt.Sprintf("Alamat selama cuti adalah di %s", data.Pengajuan.AlamatSelamaCuti)},
	}
	pointRows := make([]docgen.Row, 0, len(poin))
	for _, p := range poin {
		pointRows = append(pointRows, docgen.Row{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left(p.num, 22, false)}},
			{Paragraphs: []docgen.Paragraph{{
				Runs:       []docgen.Run{{Text: p.text, Size: 22}},
				Align:      "both",
				SpaceAfter: 20,
			}}},
		}})
	}
	numWidth := 360
	doc.AddTable(docgen.Table{
		Width:       total,
		Columns:     []int{numWidth, total - numWidth},
		Rows:        pointRows,
		Border:      "none",
		CellPadding: 20,
	})
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Nomor Telepon selama cuti adalah " + data.Pengajuan.TeleponSelamaCuti, Size: 22}},
		Align:      "both",
		SpaceAfter: 80,
	})
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Demikian Surat Izin Cuti ini dibuat untuk dapat digunakan sebagaimana mestinya.", Size: 22}},
		Align:      "both",
		SpaceAfter: 140,
	})

	sigWidth := 3600
	leftWidth := total - sigWidth
	sigParagraphs := []docgen.Paragraph{
		left(fmt.Sprintf("%s, %s", instansi.Kota, cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat)), 22, false),
		left("KEPALA DINAS,", 22, false),
		{SpaceAfter: 500},
		{Runs: []docgen.Run{{Text: data.NamaKadis, Bold: true, Underline: true, Size: 22}}},
		left(data.PangkatKadis, 22, false),
		left("NIP. "+data.NIPKadis, 22, false),
	}
	doc.AddTable(docgen.Table{
		Width:   total,
		Columns: []int{leftWidth, sigWidth},
		Rows: []docgen.Row{{
			Cells: []docgen.Cell{
				{},
				{Paragraphs: sigParagraphs},
			},
		}},
		Border: "none",
	})
	doc.AddParagraph(docgen.Paragraph{SpaceAfter: 160})
	parafRows := []docgen.Row{
		{Cells: []docgen.Cell{{
			ColSpan: 2,
			Paragraphs: []docgen.Paragraph{
				centered("PARAF HIERARKI", 22, true),
			},
		}}},
		{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left("SEKRETARIS", 22, false)}},
			{},
		}},
		{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left("KASUBBAG UMUM DAN KEPEGAWAIAN", 22, false)}},
			{},
		}},
	}
	doc.AddTable(docgen.Table{
		Width:   4800,
		Columns: []int{2800, 2000},
		Rows:    parafRows,
		Border:  "grid",
	})

	return doc.Bytes()
}
