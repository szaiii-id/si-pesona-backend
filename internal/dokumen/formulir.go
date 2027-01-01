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
var formColumns = []int{1100, 691, 425, 25, 942, 541, 556, 113, 46, 876, 65, 690, 670, 24, 44, 780, 970, 823, 1391}

func normalisasiJenisCutiFormulir(input []*entity.JenisCuti) []*entity.JenisCuti {
	out := make([]*entity.JenisCuti, 0, len(input))
	seen := make(map[string]bool, len(input))
	for _, jc := range input {
		if jc == nil {
			continue
		}
		kode := strings.ToUpper(strings.TrimSpace(jc.Kode))
		key := kode
		if key == "" {
			key = fmt.Sprintf("#%d", jc.ID)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		cp := *jc
		cp.Kode = strings.TrimSpace(cp.Kode)
		cp.Nama = strings.TrimSpace(cp.Nama)
		out = append(out, &cp)
	}
	return out
}

func cariIndeksJenisCutiTerpilih(list []*entity.JenisCuti, selected *entity.JenisCuti) int {
	if selected == nil {
		return -1
	}
	if selected.ID != 0 {
		for i, jc := range list {
			if jc.ID == selected.ID {
				return i
			}
		}
	}
	kode := strings.ToUpper(strings.TrimSpace(selected.Kode))
	if kode != "" {
		for i, jc := range list {
			if strings.EqualFold(strings.TrimSpace(jc.Kode), kode) {
				return i
			}
		}
	}
	return -1
}

func formulirNIPLine(raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return ""
	}
	for {
		trimmed := strings.TrimSpace(v)
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasPrefix(upper, "NIP."):
			v = strings.TrimSpace(trimmed[4:])
		case strings.HasPrefix(upper, "NIP "):
			v = strings.TrimSpace(trimmed[4:])
		case upper == "NIP":
			v = ""
		default:
			v = trimmed
			goto done
		}
	}
done:
	if v == "" {
		return ""
	}
	return "NIP. " + FormatNIPIndo(v)
}

func formulirNIPLineOrDash(raw string) string {
	if line := formulirNIPLine(raw); line != "" {
		return line
	}
	return "-"
}

func RenderFormulir(data *Data, instansi *entity.PengaturanInstansi) ([]byte, error) {
	doc := docgen.NewA4()
	doc.Margins = docgen.Margins{Top: 300, Right: 567, Bottom: 300, Left: 567, Header: 709, Footer: 709}
	doc.DefaultFont = fontSerif
	doc.DefaultSize = 18
	tableWidth := 0
	for _, w := range formColumns {
		tableWidth += w
	}

	tanggalSurat := cuti.FormatTanggalIndo(data.Pengajuan.TanggalSurat)
	doc.AddParagraph(docgen.Paragraph{
		Runs:  []docgen.Run{{Text: tanggalDenganKota(instansi.Kota, tanggalSurat), Size: 18}},
		Align: "right",
		Line:  200,
	})
	tujuanKepada := strings.TrimSpace(instansi.FormulirKepada)
	tujuanCq := strings.TrimSpace(instansi.FormulirCq)
	tujuanKota := strings.TrimSpace(instansi.FormulirKotaTujuan)
	if tujuanKepada != "" || tujuanCq != "" || tujuanKota != "" {
		headLines := []string{"Kepada :"}
		if tujuanKepada != "" {
			headLines = append(headLines, tujuanKepada)
		}
		if tujuanCq != "" {
			headLines = append(headLines, tujuanCq)
		}
		if tujuanKota != "" {
			headLines = append(headLines, "Di –", tujuanKota)
		}
		headIndent := 5600
		for _, line := range headLines {
			doc.AddParagraph(docgen.Paragraph{
				Runs:       []docgen.Run{{Text: line, Size: 18}},
				IndentLeft: headIndent,
				Line:       200,
			})
		}
	}
	doc.AddParagraph(docgen.Paragraph{
		Runs:        []docgen.Run{{Text: "FORMULIR PERMINTAAN DAN PEMBERIAN CUTI", Bold: true, Size: 28}},
		Align:       "center",
		SpaceBefore: 0,
		SpaceAfter:  0,
	})

	jenisList := normalisasiJenisCutiFormulir(data.JenisCutiList)
	if len(jenisList) == 0 && data.JenisCuti != nil {
		jenisList = normalisasiJenisCutiFormulir([]*entity.JenisCuti{data.JenisCuti})
	}
	selectedIdx := cariIndeksJenisCutiTerpilih(jenisList, data.JenisCuti)
	if selectedIdx < 0 && data.JenisCuti != nil {
		cp := *data.JenisCuti
		cp.Kode = strings.TrimSpace(cp.Kode)
		cp.Nama = strings.TrimSpace(cp.Nama)
		jenisList = append(jenisList, &cp)
		selectedIdx = len(jenisList) - 1
	}
	selectedKode := jenisKode(data)
	if selectedIdx >= 0 {
		selectedKode = strings.ToUpper(strings.TrimSpace(jenisList[selectedIdx].Kode))
	}
	jenisLabel := func(i int) string {
		if i < 0 || i >= len(jenisList) {
			return ""
		}
		return fmt.Sprintf("%d. %s", i+1, jenisList[i].Nama)
	}
	checkMark := func(i int) string {
		if i == selectedIdx {
			return "✓"
		}
		return ""
	}

	rows := make([]docgen.Row, 0, 48)
	addSection := func(section ...docgen.Row) {
		if len(rows) > 0 {
			rows = append(rows, formSpacerRow())
		}
		rows = append(rows, section...)
	}

	// I. DATA PEGAWAI
	addSection(
		sectionHeaderRow("I.   DATA PEGAWAI", 19),
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(1, "Nama", 18, false, "left"),
			textCellSpan(11, data.NamaLengkap, 18, false, "left"),
			textCellSpan(4, "N I P", 18, false, "left"),
			textCellSpan(3, data.Pegawai.NIP, 18, false, "left"),
		}},
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(1, "Jabatan", 18, false, "left"),
			textCellSpan(11, data.Jabatan, 18, false, "left"),
			textCellSpan(4, "Pangkat / Gol.", 18, false, "left"),
			textCellSpan(3, data.Golongan, 18, false, "left"),
		}},
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(1, "Unit Kerja", 18, false, "left"),
			textCellSpan(11, namaDinasLengkap(instansi), 18, false, "left"),
			textCellSpan(4, "Masa Kerja", 18, false, "left"),
			textCellSpan(3, data.MasaKerja, 18, false, "left"),
		}},
	)

	// II. JENIS CUTI — format 4 kolom seperti template resmi: label | checkbox | label | checkbox
	sectionII := []docgen.Row{sectionHeaderRow("II.   JENIS CUTI YANG DIAMBIL *", 19)}
	for i := 0; i < len(jenisList); i += 2 {
		var c1, c2, chk1, chk2 string
		if i < len(jenisList) {
			c1 = jenisLabel(i)
			chk1 = checkMark(i)
		}
		if i+1 < len(jenisList) {
			c2 = jenisLabel(i + 1)
			chk2 = checkMark(i + 1)
		}
		sectionII = append(sectionII, docgen.Row{Cells: []docgen.Cell{
			textCellSpan(5, c1, 18, false, "left"),
			textCellSpan(5, chk1, 18, false, "left"),
			textCellSpan(7, c2, 18, false, "left"),
			textCellSpan(2, chk2, 18, false, "left"),
		}})
	}
	addSection(sectionII...)

	// III. ALASAN CUTI
	addSection(
		sectionHeaderRow("III.   ALASAN CUTI", 19),
		docgen.Row{Height: 300, Cells: []docgen.Cell{{
			ColSpan: 19, Paragraphs: []docgen.Paragraph{left(data.Pengajuan.Alasan, 18, false)},
		}}},
	)

	// IV. LAMANYA CUTI
	addSection(
		sectionHeaderRow("IV.   LAMANYA CUTI", 19),
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(1, "Selama", 18, false, "left"),
			textCellSpan(10, durasiTampil(data), 18, false, "left"),
			textCellSpan(8, fmt.Sprintf("Mulai tanggal %s s.d %s",
				cuti.FormatTanggalIndo(data.Pengajuan.TanggalMulai),
				cuti.FormatTanggalIndo(data.Pengajuan.TanggalSelesai)), 18, false, "left"),
		}},
	)

	// V. CATATAN CUTI — kiri tabel kuota (tahunan), kanan daftar jenis + catatan khusus jenis terpilih
	nilaiSisa := func(v int) string { return strconv.Itoa(v) }
	nilaiKeterangan := func(v int) string { return strconv.Itoa(v) }
	if selectedKode != "TAHUNAN" {
		nilaiSisa = func(int) string { return "-" }
		nilaiKeterangan = func(int) string { return "-" }
	}
	nKeterangan := data.Pengajuan.SisaNRumus
	if selectedKode != "TAHUNAN" {
		nKeterangan = "Tidak memotong Cuti Tahunan"
		if selectedKode == "BESAR" {
			nKeterangan = "Tidak berhak Cuti Tahunan"
		}
	}
	catatanKanan := func(targetKode string) string {
		if targetKode != selectedKode {
			return "-"
		}
		switch selectedKode {
		case "BESAR":
			return "Masa kerja ≥ 5 th"
		case "SAKIT":
			return "Ada SK dokter"
		case "MELAHIRKAN":
			return "Anak ke-1/2/3"
		case "ALASAN_PENTING":
			return "Maks. 1 bulan"
		case "LUAR_TANGGUNGAN":
			return "SK PPK & BKN"
		default:
			return "-"
		}
	}
	kodeJenis := func(i int) string {
		if i < 0 || i >= len(jenisList) {
			return ""
		}
		return strings.ToUpper(strings.TrimSpace(jenisList[i].Kode))
	}
	sectionV := []docgen.Row{
		sectionHeaderRow("V.   CATATAN CUTI **", 19),
		{Cells: []docgen.Cell{
			textCellSpan(11, jenisLabel(0), 18, false, "left"),
			textCellSpan(7, jenisLabel(1), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(1)), 18, false, "left"),
		}},
		{Cells: []docgen.Cell{
			textCellSpan(1, "Tahun", 18, false, "center"),
			textCellSpan(3, "Sisa", 18, false, "center"),
			textCellSpan(7, "Keterangan", 18, false, "center"),
			textCellSpan(7, jenisLabel(2), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(2)), 18, false, "left"),
		}},
		{Cells: []docgen.Cell{
			textCellSpan(1, "N – 2", 18, false, "left"),
			textCellSpan(3, nilaiSisa(data.Pengajuan.SisaN2), 18, false, "left"),
			textCellSpan(7, nilaiKeterangan(data.Pengajuan.CarryN2), 18, false, "left"),
			textCellSpan(7, jenisLabel(3), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(3)), 18, false, "left"),
		}},
		{Cells: []docgen.Cell{
			textCellSpan(1, "N – 1", 18, false, "left"),
			textCellSpan(3, nilaiSisa(data.Pengajuan.SisaN1), 18, false, "left"),
			textCellSpan(7, nilaiKeterangan(data.Pengajuan.CarryN1), 18, false, "left"),
			textCellSpan(7, jenisLabel(4), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(4)), 18, false, "left"),
		}},
		{Cells: []docgen.Cell{
			textCellSpan(1, "N", 18, false, "left"),
			textCellSpan(3, nilaiSisa(data.Pengajuan.SisaN), 18, false, "left"),
			textCellSpan(7, nKeterangan, 18, false, "center"),
			textCellSpan(7, jenisLabel(5), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(5)), 18, false, "left"),
		}},
	}
	for i := 6; i < len(jenisList); i++ {
		sectionV = append(sectionV, docgen.Row{Cells: []docgen.Cell{
			textCellSpan(11, "", 18, false, "left"),
			textCellSpan(7, jenisLabel(i), 18, false, "left"),
			textCellSpan(1, catatanKanan(kodeJenis(i)), 18, false, "left"),
		}})
	}
	sectionV = append(sectionV, docgen.Row{Cells: []docgen.Cell{{
		ColSpan:    19,
		Paragraphs: []docgen.Paragraph{left(catatanCuti(data, selectedKode), 18, false)},
	}}})
	addSection(sectionV...)

	// VI. ALAMAT SELAMA CUTI + tanda tangan pegawai.
	// Label dan isian berada pada baris tabel terpisah; kolom tanda tangan digabung vertikal.
	addSection(
		sectionHeaderRow("VI.   ALAMAT SELAMA MENJALANKAN CUTI", 19),
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(7, "Alamat Lengkap", 18, false, "center"),
			textCellSpan(7, "Telepon", 18, false, "center"),
			{
				ColSpan: 5,
				VAlign:  "top",
				VMerge:  "restart",
				Paragraphs: []docgen.Paragraph{
					{
						Runs:       []docgen.Run{{Text: "Hormat Saya,", Size: 18}},
						Align:      "center",
						SpaceAfter: 1418,
					},
					centered(data.NamaLengkap, 18, true),
					centered(formulirNIPLineOrDash(data.Pegawai.NIP), 18, false),
				},
			},
		}},
		docgen.Row{Height: 900, Cells: []docgen.Cell{
			{ColSpan: 7, Paragraphs: []docgen.Paragraph{left(data.Pengajuan.AlamatSelamaCuti, 18, false)}},
			{ColSpan: 7, Paragraphs: []docgen.Paragraph{left(data.Pengajuan.TeleponSelamaCuti, 18, false)}},
			{ColSpan: 5, VMerge: "continue"},
		}},
	)

	// VII. PERTIMBANGAN ATASAN LANGSUNG
	atasanParagraphs := append(
		signatureLines(data.JabatanAtasan1, data.NamaAtasan1, data.NIPAtasan1, 1040, 80),
		signatureLines(data.JabatanAtasan2, data.NamaAtasan2, data.NIPAtasan2, 1040, 0)...,
	)
	addSection(
		sectionHeaderRow("VII.   PERTIMBANGAN ATASAN LANGSUNG", 19),
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(3, "Disetujui ***", 18, false, "left"),
			textCellSpan(5, "Perubahan ***", 18, false, "left"),
			textCellSpan(5, "Ditangguhkan ***", 18, false, "left"),
			textCellSpan(6, "Tidak Disetujui ***", 18, false, "left"),
		}},
		docgen.Row{Height: 180, Cells: []docgen.Cell{
			emptyCellSpan(3), emptyCellSpan(5), emptyCellSpan(5), emptyCellSpan(6),
		}},
		docgen.Row{Cells: []docgen.Cell{
			{ColSpan: 13},
			{ColSpan: 6, VAlign: "top", Paragraphs: atasanParagraphs},
		}},
	)

	// VIII. KEPUTUSAN PEJABAT
	addSection(
		sectionHeaderRow("VIII.   KEPUTUSAN PEJABAT YANG BERWENANG MEMBERIKAN CUTI", 19),
		docgen.Row{Cells: []docgen.Cell{
			textCellSpan(5, "Disetujui ***", 18, false, "left"),
			textCellSpan(5, "Perubahan ***", 18, false, "left"),
			textCellSpan(6, "Ditangguhkan ***", 18, false, "left"),
			textCellSpan(4, "Tidak Disetujui ***", 18, false, "left"),
		}},
		docgen.Row{Height: 180, Cells: []docgen.Cell{
			emptyCellSpan(5), emptyCellSpan(5), emptyCellSpan(6), emptyCellSpan(4),
		}},
		docgen.Row{Height: 1000, Cells: []docgen.Cell{
			{ColSpan: 16},
			{ColSpan: 4, VAlign: "top", Paragraphs: formulirPejabatBerwenangParagraphs(data)},
		}},
	)

	doc.AddTable(docgen.Table{
		Width:        tableWidth,
		Columns:      formColumns,
		Rows:         rows,
		Border:       "grid",
		CellPadding:  60,
		CellPaddingV: 3,
	})

	return doc.Bytes()
}

// formSpacerRow memberi jarak vertikal tanpa garis antar bagian formulir.
func formSpacerRow() docgen.Row {
	return docgen.Row{
		Height:     120,
		Borderless: true,
		Cells: []docgen.Cell{{
			ColSpan:    19,
			Paragraphs: []docgen.Paragraph{{ExactLine: 10, Runs: []docgen.Run{{Size: 2}}}},
		}},
	}
}

// signatureLines menyusun blok tanda tangan dengan jarak ruang tanda tangan di atas nama.
func signatureLines(jabatan, nama, nip string, gapAfterTitle, gapAfterNIP int) []docgen.Paragraph {
	jabatan = strings.TrimSpace(jabatan)
	nama = strings.TrimSpace(nama)
	nip = strings.TrimSpace(nip)
	if jabatan == "" && nama == "" && nip == "" {
		return nil
	}
	if jabatan == "" {
		jabatan = "-"
	}
	paras := []docgen.Paragraph{
		{
			Runs:       []docgen.Run{{Text: strings.ToUpper(jabatan), Size: 18}},
			Align:      "center",
			SpaceAfter: gapAfterTitle,
		},
	}
	if nama != "" {
		paras = append(paras, centered(nama, 18, true))
	}
	if nip != "" {
		if line := formulirNIPLine(nip); line != "" {
			paras = append(paras, docgen.Paragraph{
				Runs:       []docgen.Run{{Text: line, Size: 18}},
				Align:      "center",
				SpaceAfter: gapAfterNIP,
			})
		}
	}
	return paras
}

func formulirPejabatBerwenangParagraphs(data *Data) []docgen.Paragraph {
	jabatan := strings.ToUpper(strings.TrimSpace(data.JabatanPejabatBerwenang))
	if jabatan == "" {
		jabatan = "KEPALA DINAS"
	}
	paras := []docgen.Paragraph{
		{
			Runs:       []docgen.Run{{Text: jabatan, Size: 18}},
			Align:      "center",
			SpaceAfter: 1418,
		},
	}
	if strings.TrimSpace(data.NamaPejabatBerwenang) != "" {
		paras = append(paras, centered(data.NamaPejabatBerwenang, 18, true))
	}
	if line := formulirNIPLine(data.NIPPejabatBerwenang); line != "" {
		paras = append(paras, centered(line, 18, false))
	}
	return paras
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

func catatanCuti(data *Data, kode string) string {
	switch kode {
	case "TAHUNAN":
		kuotaTahunan := 12
		if data.Kuota != nil && data.Kuota.KuotaAwal > 0 {
			kuotaTahunan = data.Kuota.KuotaAwal
		}
		return fmt.Sprintf("Catatan : Cuti Tahunan %d (%s) hari kerja / Tahun", kuotaTahunan, cuti.AngkaKeHuruf(kuotaTahunan))
	case "BESAR":
		return "Catatan : Jenis cuti ini menggunakan satuan BULAN."
	case "SAKIT":
		return "Catatan : Satuan HARI KALENDER. Lampiran wajib: Surat Keterangan Dokter."
	case "MELAHIRKAN":
		return "Catatan : Satuan BULAN. Lampiran wajib: Surat Keterangan Dokter/Bidan (HPL)."
	case "ALASAN_PENTING":
		return "Catatan : Satuan HARI KERJA. Lampiran wajib: Bukti pendukung alasan penting (jika ada)."
	case "LUAR_TANGGUNGAN":
		catatan := "Catatan : Satuan TAHUN. Lampiran wajib: Dokumen pendukung & Pertek BKN."
		var refs []string
		if v := dataTambahan(data, "nomor_sk_ppk"); v != "" {
			refs = append(refs, "SK PPK: "+v)
		}
		if v := dataTambahan(data, "nomor_pertek_bkn"); v != "" {
			refs = append(refs, "Pertek BKN: "+v)
		}
		if len(refs) > 0 {
			catatan += " " + strings.Join(refs, "; ") + "."
		}
		return catatan
	default:
		return "Catatan : -"
	}
}
