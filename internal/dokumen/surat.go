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

	kode := jenisKode(data)
	judulCuti := jenisJudulCuti(data)
	doc.AddParagraph(titleParagraph("SURAT IZIN " + judulCuti))
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Nomor: " + nomorSurat(instansi, data.Pengajuan.NomorUrutSurat, data.Pengajuan.TanggalSurat.Year()), Size: 22}},
		Align:      "center",
		SpaceAfter: 140,
	})

	pembuka := ""
	switch kode {
	case "SAKIT":
		nomor := dataTambahan(data, "nomor_surat_dokter")
		if nomor == "" {
			nomor = "..........."
		}
		pembuka = fmt.Sprintf(
			"Berdasarkan Surat Keterangan Dokter Nomor: %s tanggal %s, diberikan CUTI SAKIT kepada %s :",
			nomor, tanggalTambahanIndo(data, "tanggal_surat_dokter"), kategoriPegawaiText(data),
		)
	case "MELAHIRKAN":
		nomor := dataTambahan(data, "nomor_surat_bidan")
		if nomor == "" {
			nomor = "..........."
		}
		pembuka = fmt.Sprintf(
			"Berdasarkan Surat Keterangan Dokter/Bidan Nomor: %s tanggal %s, diberikan CUTI MELAHIRKAN kepada %s :",
			nomor, tanggalTambahanIndo(data, "tanggal_surat_bidan"), kategoriPegawaiText(data),
		)
	case "LUAR_TANGGUNGAN":
		pembuka = fmt.Sprintf(
			"Diberikan CUTI DI LUAR TANGGUNGAN NEGARA kepada %s (selanjutnya ditetapkan melalui Keputusan Gubernur/PPK setelah mendapat persetujuan BKN) :",
			kategoriPegawaiText(data),
		)
	case "TAHUNAN":
		pembuka = fmt.Sprintf(
			"Diberikan CUTI TAHUNAN untuk Tahun %d kepada %s :",
			data.Pengajuan.TanggalMulai.Year(), kategoriPegawaiText(data),
		)
	default:
		pembuka = fmt.Sprintf("Diberikan %s kepada %s :", judulCuti, kategoriPegawaiText(data))
	}
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: pembuka, Size: 22}},
		Align:      "both",
		SpaceAfter: 60,
	})
	if kode == "LUAR_TANGGUNGAN" {
		var refs []string
		if v := dataTambahan(data, "nomor_sk_ppk"); v != "" {
			refs = append(refs, "SK PPK/Gubernur Nomor: "+v+" tanggal "+tanggalTambahanIndo(data, "tanggal_sk_ppk"))
		}
		if v := dataTambahan(data, "nomor_pertek_bkn"); v != "" {
			refs = append(refs, "Persetujuan Teknis BKN Nomor: "+v+" tanggal "+tanggalTambahanIndo(data, "tanggal_pertek_bkn"))
		}
		if len(refs) > 0 {
			doc.AddParagraph(docgen.Paragraph{
				Runs:       []docgen.Run{{Text: "Dokumen pendukung: " + strings.Join(refs, "; ") + ".", Size: 22}},
				Align:      "both",
				SpaceAfter: 40,
			})
		}
	}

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
	doc.AddParagraph(docgen.Paragraph{SpaceAfter: 40})
	doc.AddParagraph(docgen.Paragraph{
		Runs:       []docgen.Run{{Text: "Dengan ketentuan sebagai berikut:", Size: 22}},
		SpaceAfter: 40,
	})

	mulai := cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai)
	selesai := cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai)
	poinTeks := []string{
		fmt.Sprintf("Selama %s terhitung mulai %s sampai dengan %s.", durasiTampil(data), mulai, selesai),
	}
	switch kode {
	case "BESAR":
		poinTeks = append(poinTeks,
			"Selama menjalankan Cuti Besar, PNS yang bersangkutan tidak berhak atas Cuti Tahunan pada tahun yang bersangkutan.",
		)
	case "LUAR_TANGGUNGAN":
		poinTeks = append(poinTeks,
			"Selama menjalankan Cuti Di Luar Tanggungan Negara, PNS yang bersangkutan tidak menerima penghasilan dari negara dan tidak diperhitungkan sebagai masa kerja PNS.",
		)
	}

	if kode == "LUAR_TANGGUNGAN" {
		poinTeks = append(poinTeks,
			"Sebelum menjalankan Cuti menyerahkan pekerjaan serta aset dinas kepada atasan langsung atau pejabat yang ditentukan.",
			"Setelah selesai menjalankan Cuti wajib melaporkan diri secara tertulis kepada instansi paling lambat 1 (satu) bulan sebelum berakhirnya masa cuti.",
			alamatTelpCuti(data),
		)
	} else {
		poinTeks = append(poinTeks,
			"Sebelum menjalankan Cuti menyerahkan pekerjaan kepada atasan langsung atau pejabat yang ditentukan.",
			"Setelah selesai menjalankan Cuti wajib melaporkan diri kepada atasan langsungnya dan bekerja kembali sebagaimana mestinya.",
			alamatTelpCuti(data),
		)
	}

	pointRows := make([]docgen.Row, 0, len(poinTeks))
	for i, teks := range poinTeks {
		pointRows = append(pointRows, docgen.Row{Cells: []docgen.Cell{
			{Paragraphs: []docgen.Paragraph{left(fmt.Sprintf("%d.", i+1), 22, false)}},
			{Paragraphs: []docgen.Paragraph{{
				Runs:       []docgen.Run{{Text: teks, Size: 22}},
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
		Runs:       []docgen.Run{{Text: fmt.Sprintf("Demikian Surat Izin %s ini dibuat untuk dapat digunakan sebagaimana mestinya.", titleCaseKata(judulCuti)), Size: 22}},
		Align:      "both",
		SpaceAfter: 140,
	})

	sigWidth := 3600
	leftWidth := total - sigWidth
	jabatanBerwenang := strings.TrimSpace(data.JabatanPejabatBerwenang)
	if jabatanBerwenang == "" {
		jabatanBerwenang = "KEPALA DINAS"
	}
	sigParagraphs := []docgen.Paragraph{
		left(fmt.Sprintf("%s, %s", instansi.Kota, cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat)), 22, false),
		left(strings.ToUpper(jabatanBerwenang)+",", 22, false),
		{SpaceAfter: 500},
	}
	if strings.TrimSpace(data.NamaPejabatBerwenang) != "" {
		sigParagraphs = append(sigParagraphs, docgen.Paragraph{
			Runs: []docgen.Run{{Text: data.NamaPejabatBerwenang, Bold: true, Underline: true, Size: 22}},
		})
	}
	if strings.TrimSpace(data.PangkatPejabatBerwenang) != "" {
		sigParagraphs = append(sigParagraphs, left(data.PangkatPejabatBerwenang, 22, false))
	}
	if strings.TrimSpace(data.NIPPejabatBerwenang) != "" {
		sigParagraphs = append(sigParagraphs, left("NIP. "+data.NIPPejabatBerwenang, 22, false))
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
	if len(data.ParafHierarki) > 0 {
		parafRows := []docgen.Row{
			{Cells: []docgen.Cell{{
				ColSpan: 2,
				Paragraphs: []docgen.Paragraph{
					centered("PARAF HIERARKI", 22, true),
				},
			}}},
		}
		for _, pejabat := range data.ParafHierarki {
			jabatan := strings.ToUpper(strings.TrimSpace(pejabat.Jabatan))
			if jabatan == "" {
				continue
			}
			parafRows = append(parafRows, docgen.Row{Cells: []docgen.Cell{
				{Paragraphs: []docgen.Paragraph{left(jabatan, 22, false)}},
				{},
			}})
		}
		if len(parafRows) > 1 {
			doc.AddTable(docgen.Table{
				Width:   4800,
				Columns: []int{2800, 2000},
				Rows:    parafRows,
				Border:  "grid",
			})
		}
	}

	return doc.Bytes()
}

func titleCaseKata(s string) string {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
