package excel

import (
	"fmt"
	"sort"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/xuri/excelize/v2"
)

var headerBukuPengeluaranSPD = []string{
	"TANGGAL BKU",
	"NO BKU",
	"NO KWITANSI",
	"NO SPPD TERKAIT",
	"NOMOR SPPD TERKAIT",
	"TAHUN ANGGARAN",
	"PEGAWAI / NIP",
	"KODE REKENING",
	"KODE SUB KEGIATAN",
	"NAMA SUB KEGIATAN",
	"KEPERLUAN",
	"PENERIMA",
	"JUMLAH UANG",
	"PPN",
	"PPh",
	"JUMLAH DIBAYARKAN",
	"KUMULATIF PENGELUARAN",
	"STATUS",
}

type bukuMonthMeta struct {
	sheet   string
	hasData bool
	lastRow int
}

// BuildBukuPengeluaranSPDExportFile membuat workbook Buku Pengeluaran
// Perjalanan Dinas (1 baris = 1 kwitansi) dengan 12 sheet bulanan dan
// sheet Rekap Tahunan.
func BuildBukuPengeluaranSPDExportFile(rows []*entity.BukuPengeluaranSPDRow) (*excelize.File, error) {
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

	byMonth := make([][]*entity.BukuPengeluaranSPDRow, 12)
	for _, row := range rows {
		if row == nil || row.TanggalBKU.IsZero() {
			continue
		}
		month := int(row.TanggalBKU.Month()) - 1
		if month < 0 || month > 11 {
			continue
		}
		byMonth[month] = append(byMonth[month], row)
	}
	for month := 0; month < 12; month++ {
		sort.SliceStable(byMonth[month], func(a, b int) bool {
			ra, rb := byMonth[month][a], byMonth[month][b]
			if !ra.TanggalBKU.Equal(rb.TanggalBKU) {
				return ra.TanggalBKU.Before(rb.TanggalBKU)
			}
			return ra.KwitansiID < rb.KwitansiID
		})
	}

	meta := make([]bukuMonthMeta, 12)
	for month := 0; month < 12; month++ {
		m, err := fillBukuPengeluaranSPDSheet(f, namaBulanKeuangan[month], byMonth[month], styles)
		if err != nil {
			return nil, err
		}
		meta[month] = m
	}
	if err := fillRekapTahunanBukuPengeluaranSPD(f, meta, byMonth, styles); err != nil {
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

func fillBukuPengeluaranSPDSheet(
	f *excelize.File,
	sheet string,
	rows []*entity.BukuPengeluaranSPDRow,
	st *keuanganStyles,
) (bukuMonthMeta, error) {
	const lastCol = "R"
	meta := bukuMonthMeta{sheet: sheet, hasData: len(rows) > 0}
	if err := setSheetTitle(f, sheet, "BUKU PENGELUARAN PERJALANAN DINAS", lastCol, st.title); err != nil {
		return meta, err
	}
	for i, h := range headerBukuPengeluaranSPD {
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
		batal := isBatalStatus(row.Status)
		gaya := pilihGayaBaris(st, idx%2 == 1, batal)
		values := map[int]any{
			1:  normalizeSheetDate(row.TanggalBKU),
			2:  SanitizeExcelString(strings.TrimSpace(row.NoBKU)),
			3:  SanitizeExcelString(strings.TrimSpace(row.NoKwitansi)),
			4:  SanitizeExcelString(strings.TrimSpace(row.NoSPPDTerkait)),
			5:  SanitizeExcelString(strings.TrimSpace(row.NomorSPPDTerkait)),
			6:  row.TahunAnggaran,
			7:  SanitizeExcelString(strings.TrimSpace(row.PegawaiNIP)),
			8:  SanitizeExcelString(strings.TrimSpace(row.KodeRekening)),
			9:  SanitizeExcelString(strings.TrimSpace(row.KodeSubKegiatan)),
			10: SanitizeExcelString(strings.TrimSpace(row.NamaSubKegiatan)),
			11: SanitizeExcelString(strings.TrimSpace(row.Keperluan)),
			12: SanitizeExcelString(strings.TrimSpace(row.Penerima)),
			13: row.JumlahUang,
			14: row.PPN,
			15: row.PPh,
			16: row.JumlahDibayarkan,
			18: SanitizeExcelString(displayStatusBatal(row.Status)),
		}
		for col, val := range values {
			cell, _ := excelize.CoordinatesToCellName(col, excelRow)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return meta, err
			}
		}
		cumulative := fmt.Sprintf(
			"SUMIFS($P$4:P%d,$R$4:R%d,%s)",
			excelRow, excelRow, excelStringLiteral("<>[BATAL]"),
		)
		if err := f.SetCellFormula(sheet, fmt.Sprintf("Q%d", excelRow), cumulative); err != nil {
			return meta, err
		}
		for col := 1; col <= 18; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, excelRow)
			style := gaya.text
			switch {
			case col == 1:
				style = gaya.date
			case col == 6, col == 18:
				style = gaya.center
			case col >= 13 && col <= 17:
				style = gaya.rupiah
			}
			if err := f.SetCellStyle(sheet, cell, cell, style); err != nil {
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
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("%s%d", lastCol, totalRow), st.total); err != nil {
		return meta, err
	}
	for _, col := range []int{13, 14, 15, 16} {
		cell, _ := excelize.CoordinatesToCellName(col, totalRow)
		if len(rows) == 0 {
			if err := f.SetCellValue(sheet, cell, int64(0)); err != nil {
				return meta, err
			}
			continue
		}
		colName, _ := excelize.ColumnNumberToName(col)
		formula := sumifsFormula(sheet, colName, 4, meta.lastRow,
			[]string{"R"}, []string{"<>[BATAL]"})
		if err := f.SetCellFormula(sheet, cell, formula); err != nil {
			return meta, err
		}
	}
	if meta.hasData {
		if err := f.AutoFilter(sheet, fmt.Sprintf("A3:R%d", meta.lastRow), []excelize.AutoFilterOptions{}); err != nil {
			return meta, err
		}
	}
	if err := setPrintKeuanganSheet(f, sheet, lastCol, totalRow, "A4"); err != nil {
		return meta, err
	}
	widths := map[string]float64{
		"A": 13, "B": 16, "C": 14, "D": 18, "E": 36, "F": 12, "G": 30,
		"H": 14, "I": 16, "J": 28, "K": 34, "L": 24, "M": 15, "N": 14,
		"O": 14, "P": 16, "Q": 20, "R": 13,
	}
	for col, width := range widths {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return meta, err
		}
	}
	return meta, nil
}

type bukuRekKey struct {
	KodeRekening    string
	KodeSubKegiatan string
	NamaSubKegiatan string
}

func fillRekapTahunanBukuPengeluaranSPD(
	f *excelize.File,
	meta []bukuMonthMeta,
	byMonth [][]*entity.BukuPengeluaranSPDRow,
	st *keuanganStyles,
) error {
	const sheet = "Rekap Tahunan"
	if err := setSheetTitle(f, sheet, "REKAP TAHUNAN BUKU PENGELUARAN PERJALANAN DINAS", "G", st.title); err != nil {
		return err
	}
	monthHeaders := []string{"BULAN", "JUMLAH UANG", "PPN", "PPh", "JUMLAH DIBAYARKAN"}
	for i, h := range monthHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", "E3", st.header); err != nil {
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
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", excelRow), fmt.Sprintf("E%d", excelRow), st.text); err != nil {
			return err
		}
		m := meta[i]
		if !m.hasData {
			for _, col := range []string{"B", "C", "D", "E"} {
				if err := f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, excelRow), int64(0)); err != nil {
					return err
				}
			}
		} else {
			for colIdx, sumCol := range []string{"M", "N", "O", "P"} {
				cell, _ := excelize.CoordinatesToCellName(colIdx+2, excelRow)
				formula := sumifsFormula(name, sumCol, 4, m.lastRow,
					[]string{"R"}, []string{"<>[BATAL]"})
				if err := f.SetCellFormula(sheet, cell, formula); err != nil {
					return err
				}
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("E%d", excelRow), st.rupiah); err != nil {
			return err
		}
	}
	totalRow := 16
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "TOTAL"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("E%d", totalRow), st.total); err != nil {
		return err
	}
	for _, col := range []string{"B", "C", "D", "E"} {
		cell := fmt.Sprintf("%s%d", col, totalRow)
		if anyData {
			if err := f.SetCellFormula(sheet, cell, sumFormulaAxis(col, 4, 15)); err != nil {
				return err
			}
		} else {
			if err := f.SetCellValue(sheet, cell, int64(0)); err != nil {
				return err
			}
		}
	}

	keysMap := map[bukuRekKey]bool{}
	for _, rows := range byMonth {
		for _, r := range rows {
			keysMap[bukuRekKey{
				KodeRekening:    strings.TrimSpace(r.KodeRekening),
				KodeSubKegiatan: strings.TrimSpace(r.KodeSubKegiatan),
				NamaSubKegiatan: strings.TrimSpace(r.NamaSubKegiatan),
			}] = true
		}
	}
	keys := make([]bukuRekKey, 0, len(keysMap))
	for k := range keysMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].KodeRekening != keys[j].KodeRekening {
			return keys[i].KodeRekening < keys[j].KodeRekening
		}
		if keys[i].KodeSubKegiatan != keys[j].KodeSubKegiatan {
			return keys[i].KodeSubKegiatan < keys[j].KodeSubKegiatan
		}
		return keys[i].NamaSubKegiatan < keys[j].NamaSubKegiatan
	})
	startRow := 19
	if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", startRow), "RINGKASAN PER KODE REKENING / SUB KEGIATAN"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("G%d", startRow), st.section); err != nil {
		return err
	}
	headers := []string{"KODE REKENING", "KODE SUB KEGIATAN", "NAMA SUB KEGIATAN", "JUMLAH UANG", "PPN", "PPh", "JUMLAH DIBAYARKAN"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, startRow+1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow+1), fmt.Sprintf("G%d", startRow+1), st.header); err != nil {
		return err
	}
	rowIdx := startRow + 2
	for _, key := range keys {
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), SanitizeExcelString(key.KodeRekening)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), SanitizeExcelString(key.KodeSubKegiatan)); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), SanitizeExcelString(key.NamaSubKegiatan)); err != nil {
			return err
		}
		for colIdx, sumCol := range []string{"M", "N", "O", "P"} {
			cell, _ := excelize.CoordinatesToCellName(colIdx+4, rowIdx)
			formula := bukuSumAcrossMonths(meta, sumCol,
				[]string{"H", "I"}, []string{key.KodeRekening, key.KodeSubKegiatan})
			if err := f.SetCellFormula(sheet, cell, formula); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("G%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIdx), fmt.Sprintf("G%d", rowIdx), st.rupiah); err != nil {
			return err
		}
		rowIdx++
	}
	if len(keys) == 0 {
		if err := f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), "Tidak ada data"); err != nil {
			return err
		}
		for _, col := range []string{"D", "E", "F", "G"} {
			if err := f.SetCellValue(sheet, fmt.Sprintf("%s%d", col, rowIdx), int64(0)); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIdx), fmt.Sprintf("G%d", rowIdx), st.text); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIdx), fmt.Sprintf("G%d", rowIdx), st.rupiah); err != nil {
			return err
		}
	}
	for col, width := range map[string]float64{"A": 30, "B": 22, "C": 34, "D": 18, "E": 18, "F": 18, "G": 20} {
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

func bukuSumAcrossMonths(meta []bukuMonthMeta, sumCol string, critCols, critVals []string) string {
	cols := append(append([]string{}, critCols...), "R")
	vals := append(append([]string{}, critVals...), "<>[BATAL]")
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
