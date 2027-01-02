package excel

import (
	"fmt"
	"sort"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/xuri/excelize/v2"
)

var headerRekapRincianBiaya = []string{
	"NO",
	"TANGGAL SPPD",
	"NO SPPD",
	"NOMOR SPPD",
	"PEGAWAI",
	"NIP",
	"SATUAN KERJA",
	"KODE REKENING",
	"KODE SUB KEGIATAN",
	"NAMA SUB KEGIATAN",
	"URAIAN BIAYA",
	"QTY",
	"SATUAN",
	"TARIF SATUAN",
	"JUMLAH",
	"NILAI BUKTI RIIL",
	"STATUS SPPD",
	"STATUS RINCIAN",
	"NO BKU",
	"TGL LUNAS / BKU",
	"STATUS KWITANSI",
}

type rekapMonthMeta struct {
	sheet   string
	hasData bool
	lastRow int
}

// BuildRekapRincianBiayaExportFile membuat workbook Rekap Rincian Biaya
// dengan 12 sheet bulanan dan sheet Rekap Tahunan.
func BuildRekapRincianBiayaExportFile(rows []*entity.RekapRincianBiayaRow) (*excelize.File, error) {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, namaBulanKeuangan[0]); err != nil {
		return nil, fmt.Errorf("gagal mengganti nama sheet: %w", err)
	}
	for _, name := range namaBulanKeuangan[1:] {
		if _, err := f.NewSheet(name); err != nil {
			return nil, fmt.Errorf("gagal membuat sheet %s: %w", name, err)
		}
	}
	if _, err := f.NewSheet("Rekap Tahunan"); err != nil {
		return nil, fmt.Errorf("gagal membuat sheet Rekap Tahunan: %w", err)
	}

	styles, err := buildKeuanganStyles(f)
	if err != nil {
		return nil, err
	}

	byMonth := make([][]*entity.RekapRincianBiayaRow, 12)
	for _, row := range rows {
		if row == nil || row.TanggalSPPD.IsZero() {
			continue
		}
		month := int(row.TanggalSPPD.Month()) - 1
		if month < 0 || month > 11 {
			continue
		}
		byMonth[month] = append(byMonth[month], row)
	}
	for month := 0; month < 12; month++ {
		sort.SliceStable(byMonth[month], func(a, b int) bool {
			ra, rb := byMonth[month][a], byMonth[month][b]
			if !ra.TanggalSPPD.Equal(rb.TanggalSPPD) {
				return ra.TanggalSPPD.Before(rb.TanggalSPPD)
			}
			if ra.SPPDID != rb.SPPDID {
				return ra.SPPDID < rb.SPPDID
			}
			if ra.RincianID != rb.RincianID {
				return ra.RincianID < rb.RincianID
			}
			return ra.ItemID < rb.ItemID
		})
	}

	meta := make([]rekapMonthMeta, 12)
	for month := 0; month < 12; month++ {
		metas, err := fillRekapRincianBiayaSheet(f, namaBulanKeuangan[month], byMonth[month], styles)
		if err != nil {
			return nil, err
		}
		meta[month] = metas
	}

	if err := fillRekapTahunanRincianBiaya(f, meta, byMonth, styles); err != nil {
		return nil, err
	}
	if idx, err := f.GetSheetIndex(namaBulanKeuangan[0]); err == nil {
		f.SetActiveSheet(idx)
	}
	if err := f.UpdateLinkedValue(); err != nil {
		return nil, err
	}
	return f, nil
}

func fillRekapRincianBiayaSheet(
	f *excelize.File,
	sheet string,
	rows []*entity.RekapRincianBiayaRow,
	st *keuanganStyles,
) (rekapMonthMeta, error) {
	const lastCol = "U"
	meta := rekapMonthMeta{sheet: sheet, hasData: len(rows) > 0}
	if err := setSheetTitle(f, sheet, "REKAP RINCIAN BIAYA PERJALANAN DINAS", lastCol, st.title); err != nil {
		return meta, err
	}
	for i, h := range headerRekapRincianBiaya {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return meta, err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", lastCol+"3", st.header); err != nil {
		return meta, err
	}
	if err := f.SetRowHeight(sheet, 3, 38); err != nil {
		return meta, err
	}

	for idx, row := range rows {
		excelRow := idx + 4
		batal := isBatalStatus(row.StatusSPPD) || isBatalStatus(row.StatusKwitansi)
		gaya := pilihGayaBaris(st, idx%2 == 1, batal)
		values := map[int]any{
			1:  idx + 1,
			2:  normalizeSheetDate(row.TanggalSPPD),
			4:  SanitizeExcelString(strings.TrimSpace(row.NomorSPPD)),
			5:  SanitizeExcelString(strings.TrimSpace(row.PegawaiNama)),
			6:  SanitizeExcelString(strings.TrimSpace(row.PegawaiNomorIdentitas)),
			7:  SanitizeExcelString(strings.TrimSpace(row.SatuanKerja)),
			8:  SanitizeExcelString(strings.TrimSpace(row.KodeRekening)),
			9:  SanitizeExcelString(strings.TrimSpace(row.KodeSubKegiatan)),
			10: SanitizeExcelString(strings.TrimSpace(row.NamaSubKegiatan)),
			11: SanitizeExcelString(strings.TrimSpace(row.UraianBiaya)),
			12: row.Qty,
			13: SanitizeExcelString(strings.TrimSpace(row.Satuan)),
			14: row.TarifSatuan,
			15: row.Jumlah,
			17: SanitizeExcelString(displayStatusBatal(row.StatusSPPD)),
			18: SanitizeExcelString(displayStatusBatal(row.StatusRincian)),
			19: SanitizeExcelString(strings.TrimSpace(row.NoBKU)),
			21: SanitizeExcelString(displayStatusBatal(row.StatusKwitansi)),
		}
		if row.NomorUrut != nil {
			values[3] = *row.NomorUrut
		}
		if row.NilaiBuktiRiil != nil {
			values[16] = *row.NilaiBuktiRiil
		}
		if row.TanggalLunas != nil && !row.TanggalLunas.IsZero() {
			values[20] = normalizeSheetDate(*row.TanggalLunas)
		}
		for col, val := range values {
			cell, _ := excelize.CoordinatesToCellName(col, excelRow)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return meta, err
			}
		}

		styleByCol := func(col int, cell string) error {
			style := gaya.text
			switch col {
			case 1:
				style = gaya.center
			case 2, 20:
				style = gaya.date
			case 3:
				style = gaya.number
			case 12:
				style = gaya.qty
			case 14, 15, 16:
				style = gaya.rupiah
			case 18:
				style = gaya.center
			}
			return f.SetCellStyle(sheet, cell, cell, style)
		}
		for col := 1; col <= 21; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, excelRow)
			if err := styleByCol(col, cell); err != nil {
				return meta, err
			}
		}
		if err := f.SetRowHeight(sheet, excelRow, 22); err != nil {
			return meta, err
		}
	}

	meta.lastRow = 3 + len(rows)
	totalRow := meta.lastRow + 1
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "TOTAL"); err != nil {
		return meta, err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("U%d", totalRow), st.total); err != nil {
		return meta, err
	}
	for _, col := range []int{15, 16} {
		cell, _ := excelize.CoordinatesToCellName(col, totalRow)
		if len(rows) == 0 {
			if err := f.SetCellValue(sheet, cell, int64(0)); err != nil {
				return meta, err
			}
			continue
		}
		colName, _ := excelize.ColumnNumberToName(col)
		formula := sumifsFormula(
			sheet, colName, 4, meta.lastRow,
			[]string{"Q", "U"}, []string{"<>[BATAL]", "<>[BATAL]"},
		)
		if err := f.SetCellFormula(sheet, cell, formula); err != nil {
			return meta, err
		}
	}

	if meta.hasData {
		if err := f.AutoFilter(sheet, fmt.Sprintf("A3:U%d", meta.lastRow), []excelize.AutoFilterOptions{}); err != nil {
			return meta, err
		}
	}
	if err := setPrintKeuanganSheet(f, sheet, lastCol, totalRow, "A4"); err != nil {
		return meta, err
	}

	widths := map[string]float64{
		"A": 6, "B": 13, "C": 10, "D": 28, "E": 26, "F": 20, "G": 26,
		"H": 14, "I": 16, "J": 28, "K": 32, "L": 9, "M": 11, "N": 15,
		"O": 15, "P": 15, "Q": 12, "R": 13, "S": 14, "T": 14, "U": 16,
	}
	for col, width := range widths {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return meta, err
		}
	}
	return meta, nil
}

type rekapKey struct {
	KodeRekening    string
	KodeSubKegiatan string
	NamaSubKegiatan string
}

func fillRekapTahunanRincianBiaya(
	f *excelize.File,
	meta []rekapMonthMeta,
	byMonth [][]*entity.RekapRincianBiayaRow,
	st *keuanganStyles,
) error {
	const sheet = "Rekap Tahunan"
	if err := setSheetTitle(f, sheet, "REKAP TAHUNAN RINCIAN BIAYA PERJALANAN DINAS", "E", st.title); err != nil {
		return err
	}
	// Tabel 1: ringkasan 12 bulan.
	headers := []string{"BULAN", "TOTAL JUMLAH", "TOTAL NILAI BUKTI RIIL"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", "C3", st.header); err != nil {
		return err
	}
	anyData := false
	for _, m := range meta {
		if m.hasData {
			anyData = true
			break
		}
	}
	for i, name := range namaBulanKeuangan {
		excelRow := i + 4
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", excelRow), name); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", excelRow), fmt.Sprintf("C%d", excelRow), st.text); err != nil {
			return err
		}
		m := meta[i]
		if !m.hasData {
			if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", excelRow), int64(0)); err != nil {
				return err
			}
			if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", excelRow), int64(0)); err != nil {
				return err
			}
		} else {
			for colIdx, sumCol := range []string{"O", "P"} {
				cell, _ := excelize.CoordinatesToCellName(colIdx+2, excelRow)
				formula := sumifsFormula(name, sumCol, 4, m.lastRow,
					[]string{"Q", "U"}, []string{"<>[BATAL]", "<>[BATAL]"})
				if err := f.SetCellFormula(sheet, cell, formula); err != nil {
					return err
				}
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("C%d", excelRow), st.rupiah); err != nil {
			return err
		}
	}
	totalRow := 16
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "TOTAL"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("C%d", totalRow), st.total); err != nil {
		return err
	}
	if anyData {
		for _, col := range []string{"B", "C"} {
			if err := f.SetCellFormula(sheet, fmt.Sprintf("%s%d", col, totalRow), sumFormulaAxis(col, 4, 15)); err != nil {
				return err
			}
		}
	} else {
		for _, col := range []string{"B", "C"} {
			if err := f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, totalRow), int64(0)); err != nil {
				return err
			}
		}
	}

	// Tabel 2: per kode rekening / sub kegiatan.
	rekKeysMap := map[rekapKey]bool{}
	satkerMap := map[string]bool{}
	for _, rows := range byMonth {
		for _, r := range rows {
			key := rekapKey{
				KodeRekening:    strings.TrimSpace(r.KodeRekening),
				KodeSubKegiatan: strings.TrimSpace(r.KodeSubKegiatan),
				NamaSubKegiatan: strings.TrimSpace(r.NamaSubKegiatan),
			}
			rekKeysMap[key] = true
			satkerMap[strings.TrimSpace(r.SatuanKerja)] = true
		}
	}
	rekKeys := make([]rekapKey, 0, len(rekKeysMap))
	for k := range rekKeysMap {
		rekKeys = append(rekKeys, k)
	}
	sort.Slice(rekKeys, func(i, j int) bool {
		if rekKeys[i].KodeRekening != rekKeys[j].KodeRekening {
			return rekKeys[i].KodeRekening < rekKeys[j].KodeRekening
		}
		if rekKeys[i].KodeSubKegiatan != rekKeys[j].KodeSubKegiatan {
			return rekKeys[i].KodeSubKegiatan < rekKeys[j].KodeSubKegiatan
		}
		return rekKeys[i].NamaSubKegiatan < rekKeys[j].NamaSubKegiatan
	})
	satkers := make([]string, 0, len(satkerMap))
	for s := range satkerMap {
		satkers = append(satkers, s)
	}
	sort.Strings(satkers)

	startRow := 19
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", startRow), "RINGKASAN PER KODE REKENING / SUB KEGIATAN"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("E%d", startRow), st.section); err != nil {
		return err
	}
	rekHeaders := []string{"KODE REKENING", "KODE SUB KEGIATAN", "NAMA SUB KEGIATAN", "TOTAL JUMLAH", "TOTAL NILAI BUKTI RIIL"}
	for i, h := range rekHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, startRow+1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow+1), fmt.Sprintf("E%d", startRow+1), st.header); err != nil {
		return err
	}
	rowIdx := startRow + 2
	for _, key := range rekKeys {
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), SanitizeExcelString(key.KodeRekening)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), SanitizeExcelString(key.KodeSubKegiatan)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), SanitizeExcelString(key.NamaSubKegiatan)); err != nil {
			return err
		}
		for colIdx, sumCol := range []string{"O", "P"} {
			cell, _ := excelize.CoordinatesToCellName(colIdx+4, rowIdx)
			formula := rekapSumAcrossMonths(meta, sumCol,
				[]string{"H", "I"}, []string{key.KodeRekening, key.KodeSubKegiatan})
			if err := f.SetCellFormula(sheet, cell, formula); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("E%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIdx), fmt.Sprintf("E%d", rowIdx), st.rupiah); err != nil {
			return err
		}
		rowIdx++
	}
	if len(rekKeys) == 0 {
		// Tetap tulis 0 pada baris kosong pertama agar struktur tabel jelas.
		if err := f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), int64(0)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), int64(0)); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("E%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIdx), fmt.Sprintf("E%d", rowIdx), st.rupiah); err != nil {
			return err
		}
		rowIdx++
	}

	// Tabel 3: per satuan kerja.
	satkerSection := rowIdx + 1
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", satkerSection), "RINGKASAN PER SATUAN KERJA"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", satkerSection), fmt.Sprintf("C%d", satkerSection), st.section); err != nil {
		return err
	}
	satkerHeaders := []string{"SATUAN KERJA", "TOTAL JUMLAH", "TOTAL NILAI BUKTI RIIL"}
	for i, h := range satkerHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, satkerSection+1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", satkerSection+1), fmt.Sprintf("C%d", satkerSection+1), st.header); err != nil {
		return err
	}
	rowIdx = satkerSection + 2
	for _, satker := range satkers {
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), SanitizeExcelString(satker)); err != nil {
			return err
		}
		for colIdx, sumCol := range []string{"O", "P"} {
			cell, _ := excelize.CoordinatesToCellName(colIdx+2, rowIdx)
			formula := rekapSumAcrossMonths(meta, sumCol,
				[]string{"G"}, []string{satker})
			if err := f.SetCellFormula(sheet, cell, formula); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("C%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowIdx), fmt.Sprintf("C%d", rowIdx), st.rupiah); err != nil {
			return err
		}
		rowIdx++
	}
	if len(satkers) == 0 {
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), "Tidak ada data"); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), int64(0)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), int64(0)); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("C%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowIdx), fmt.Sprintf("C%d", rowIdx), st.rupiah); err != nil {
			return err
		}
		rowIdx++
	}

	for col, width := range map[string]float64{"A": 30, "B": 22, "C": 34, "D": 18, "E": 20} {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return err
		}
	}
	size := 9
	orientation := "landscape"
	fitWidth := 1
	fitHeight := 0
	return f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size: &size, Orientation: &orientation, FitToWidth: &fitWidth, FitToHeight: &fitHeight,
	})
}

func rekapSumAcrossMonths(meta []rekapMonthMeta, sumCol string, critCols, critVals []string) string {
	cols := append(append([]string{}, critCols...), "Q", "U")
	vals := append(append([]string{}, critVals...), "<>[BATAL]", "<>[BATAL]")
	terms := make([]string, 0, len(meta))
	for _, m := range meta {
		if !m.hasData {
			continue
		}
		terms = append(terms, sumifsFormula(m.sheet, sumCol, 4, m.lastRow, cols, vals))
	}
	if len(terms) == 0 {
		return "0"
	}
	if len(terms) == 1 {
		return terms[0]
	}
	return "SUM(" + strings.Join(terms, ",") + ")"
}
