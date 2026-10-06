package excel

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/dto"

	"github.com/xuri/excelize/v2"
)

// ==========================================
// KONSTANTA DEFAULT
// ==========================================
//
// Kuota awal cuti tahunan default = 12.
// Kalau sel Excel kosong ATAU 0 → pakai nilai ini.
const DefaultKuotaAwalTahunan = 12

// ==========================================
// PARSE IMPORT FILE
// ==========================================
//
// Baca file Excel → []KuotaCutiImportRow (mentah, belum validasi).
//
// Format sheet "Kuota Cuti" (Opsi B — 8 kolom, dinamis):
//
//	nip | nama | kuota_N2 | terpakai_N2 | kuota_N1 | terpakai_N1 | kuota_N | terpakai_N
//
// Keterangan:
//   - N  = tahun berjalan
//   - N1 = N - 1
//   - N2 = N - 2
//
// Aturan:
//   - kuota_YYYY kosong / 0 → default 12
//   - terpakai_YYYY kosong   → nil (jangan sentuh, pakai nilai DB)
func ParseKuotaCutiImportFile(file io.Reader) ([]dto.KuotaCutiImportRow, error) {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("buka file: %w", err)
	}
	defer f.Close()

	// Cari sheet "Kuota Cuti".
	// ⚠️ v2.11.0: GetSheetIndex return -1 kalau sheet tidak ada.
	sheetName := SheetKuotaCuti
	idx, err := f.GetSheetIndex(sheetName)
	if err != nil || idx < 0 {
		// Fallback ke sheet pertama
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("file Excel tidak punya sheet")
		}
		sheetName = sheets[0]
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("baca rows: %w", err)
	}

	if len(rows) < DataStartRow {
		// hanya header atau kosong
		return []dto.KuotaCutiImportRow{}, nil
	}

	var result []dto.KuotaCutiImportRow

	for i := DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]
		rowNumber := i + 1 // 1-based, sesuai Excel

		// Skip baris kosong total
		if isEmptyRow(row) {
			continue
		}

		item := dto.KuotaCutiImportRow{
			RowNumber: rowNumber,
			NIP:       getCell(row, 0),
			Nama:      getCell(row, 1),

			// Kuota: kosong / 0 → default 12
			KuotaN2: parseKuotaOrDefault(getCell(row, 2)),
			KuotaN1: parseKuotaOrDefault(getCell(row, 4)),
			KuotaN:  parseKuotaOrDefault(getCell(row, 6)),

			// Terpakai: kosong → nil (jangan sentuh)
			TerpakaiN2: parseExcelIntPtr(getCell(row, 3)),
			TerpakaiN1: parseExcelIntPtr(getCell(row, 5)),
			TerpakaiN:  parseExcelIntPtr(getCell(row, 7)),
		}

		result = append(result, item)
	}

	return result, nil
}

// ==========================================
// HELPER — parse int dari string Excel
// ==========================================
//
// Return 0 kalau kosong / bukan angka.
// Handle angka desimal (mis. "12.0") → 12.
func parseExcelInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	// Coba integer dulu
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}

	// Coba float (handle "12.0")
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(f)
	}

	return 0
}

// parseExcelIntOrDefault — kalau kosong, pakai default.
func parseExcelIntOrDefault(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}

	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int(f)
	}

	return def
}

// parseKuotaOrDefault — parse kuota dari Excel.
//
// Aturan:
//   - Kosong / bukan angka → default 12
//   - 0                    → default 12 (user tidak isi / tidak sengaja)
//   - > 0                  → pakai nilai
//
// Alasan: kuota cuti tahunan standar = 12.
// Kalau user sengaja mau 0, harus diubah manual via UI.
func parseKuotaOrDefault(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return DefaultKuotaAwalTahunan
	}

	var v int
	if i, err := strconv.Atoi(s); err == nil {
		v = i
	} else if f, err := strconv.ParseFloat(s, 64); err == nil {
		v = int(f)
	} else {
		return DefaultKuotaAwalTahunan
	}

	if v == 0 {
		return DefaultKuotaAwalTahunan
	}

	return v
}

// parseExcelIntPtr — return nil kalau kosong.
//
// Ini penting: nil (kosong) ≠ 0 (user isi 0).
func parseExcelIntPtr(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	var v int
	if i, err := strconv.Atoi(s); err == nil {
		v = i
	} else if f, err := strconv.ParseFloat(s, 64); err == nil {
		v = int(f)
	} else {
		// Bukan angka → anggap kosong
		return nil
	}

	return &v
}

// ==========================================
// BUILD EXPORT FILE
// ==========================================
//
// Generate file Excel dengan 2 sheet:
//  1. "Kuota Cuti" — 8 kolom (kuota + terpakai untuk tiap tahun)
//  2. "Referensi"  — daftar pegawai (NIP + nama)
//
// Caller bertanggung jawab menutup file (f.Close()).
func BuildKuotaCutiExportFile(
	rows []dto.KuotaCutiExportRow,
	ref dto.KuotaCutiReferensiData,
) (*excelize.File, error) {
	tahunSekarang := time.Now().Year()
	header := BuildHeaderKuotaCuti(tahunSekarang)

	f := excelize.NewFile()

	defaultSheet := f.GetSheetName(0)

	// ==========================================
	// SHEET 1: Kuota Cuti
	// ==========================================
	if err := f.SetSheetName(defaultSheet, SheetKuotaCuti); err != nil {
		return nil, fmt.Errorf("set sheet name: %w", err)
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Header
	for colIdx, h := range header {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetKuotaCuti, cell, h); err != nil {
			return nil, fmt.Errorf("set header: %w", err)
		}
	}
	lastCol, _ := excelize.CoordinatesToCellName(len(header), 1)
	_ = f.SetCellStyle(SheetKuotaCuti, "A1", lastCol, headerStyle)

	// Data — Opsi B (8 kolom)
	for rowIdx, row := range rows {
		excelRow := rowIdx + DataStartRow
		values := []any{
			row.NIP,
			row.Nama,
			row.KuotaN2,
			row.TerpakaiN2,
			row.KuotaN1,
			row.TerpakaiN1,
			row.KuotaN,
			row.TerpakaiN,
		}
		for colIdx, val := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			if err := f.SetCellValue(SheetKuotaCuti, cell, val); err != nil {
				return nil, fmt.Errorf("set cell %s: %w", cell, err)
			}
		}
	}

	// Auto-width
	for colIdx := range header {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetKuotaCuti, colLetter, colLetter, 18)
	}

	// ==========================================
	// SHEET 2: Referensi
	// ==========================================
	if _, err := f.NewSheet(SheetReferensiKuota); err != nil {
		return nil, fmt.Errorf("new sheet referensi: %w", err)
	}

	for colIdx, h := range HeaderReferensiKuota {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetReferensiKuota, cell, h); err != nil {
			return nil, fmt.Errorf("set ref header: %w", err)
		}
	}
	lastColRef, _ := excelize.CoordinatesToCellName(len(HeaderReferensiKuota), 1)
	_ = f.SetCellStyle(SheetReferensiKuota, "A1", lastColRef, headerStyle)

	// Referensi — 2 kolom: NIP + Nama
	refColumns := [][]string{
		ref.NIPs,
		ref.Namas,
	}
	for colIdx, items := range refColumns {
		for rowIdx, item := range items {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+DataStartRow)
			if err := f.SetCellValue(SheetReferensiKuota, cell, item); err != nil {
				return nil, fmt.Errorf("set ref cell: %w", err)
			}
		}
	}

	for colIdx := range HeaderReferensiKuota {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetReferensiKuota, colLetter, colLetter, 30)
	}

	// Aktifkan sheet Kuota Cuti
	if idxData, err := f.GetSheetIndex(SheetKuotaCuti); err == nil {
		f.SetActiveSheet(idxData)
	}

	return f, nil
}

// ==========================================
// BUILD TEMPLATE FILE
// ==========================================
//
// Generate template import:
//   - Sheet "Kuota Cuti" — header + NIP + nama SEMUA pegawai
//     (kolom kuota_YYYY & terpakai_YYYY KOSONG)
//   - Sheet "Referensi"  — daftar pegawai
//
// User tinggal isi kolom kuota_XXXX & terpakai_XXXX.
func BuildKuotaCutiTemplateFile(ref dto.KuotaCutiReferensiData) (*excelize.File, error) {
	tahunSekarang := time.Now().Year()
	header := BuildHeaderKuotaCuti(tahunSekarang)

	f := excelize.NewFile()

	defaultSheet := f.GetSheetName(0)

	// ==========================================
	// SHEET 1: Kuota Cuti
	// ==========================================
	if err := f.SetSheetName(defaultSheet, SheetKuotaCuti); err != nil {
		return nil, fmt.Errorf("set sheet name: %w", err)
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Header
	for colIdx, h := range header {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetKuotaCuti, cell, h); err != nil {
			return nil, fmt.Errorf("set header: %w", err)
		}
	}
	lastCol, _ := excelize.CoordinatesToCellName(len(header), 1)
	_ = f.SetCellStyle(SheetKuotaCuti, "A1", lastCol, headerStyle)

	// ✅ Isi otomatis NIP + nama SEMUA pegawai
	// Kolom C..H (kuota & terpakai) DIKOSONGKAN — user isi manual
	for i := 0; i < len(ref.NIPs); i++ {
		excelRow := i + DataStartRow

		nip := ref.NIPs[i]
		nama := ""
		if i < len(ref.Namas) {
			nama = ref.Namas[i]
		}

		// Kolom A: NIP
		cellA, _ := excelize.CoordinatesToCellName(1, excelRow)
		_ = f.SetCellValue(SheetKuotaCuti, cellA, nip)

		// Kolom B: Nama
		cellB, _ := excelize.CoordinatesToCellName(2, excelRow)
		_ = f.SetCellValue(SheetKuotaCuti, cellB, nama)

		// Kolom C..H: kuota_YYYY & terpakai_YYYY → KOSONG
	}

	// Auto-width
	for colIdx := range header {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetKuotaCuti, colLetter, colLetter, 25)
	}

	// ==========================================
	// SHEET 2: Referensi
	// ==========================================
	if _, err := f.NewSheet(SheetReferensiKuota); err != nil {
		return nil, fmt.Errorf("new sheet referensi: %w", err)
	}

	for colIdx, h := range HeaderReferensiKuota {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetReferensiKuota, cell, h); err != nil {
			return nil, fmt.Errorf("set ref header: %w", err)
		}
	}
	lastColRef, _ := excelize.CoordinatesToCellName(len(HeaderReferensiKuota), 1)
	_ = f.SetCellStyle(SheetReferensiKuota, "A1", lastColRef, headerStyle)

	// Referensi — 2 kolom
	refColumns := [][]string{
		ref.NIPs,
		ref.Namas,
	}
	for colIdx, items := range refColumns {
		for rowIdx, item := range items {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+DataStartRow)
			if err := f.SetCellValue(SheetReferensiKuota, cell, item); err != nil {
				return nil, fmt.Errorf("set ref cell: %w", err)
			}
		}
	}

	for colIdx := range HeaderReferensiKuota {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetReferensiKuota, colLetter, colLetter, 30)
	}

	// Aktifkan sheet Kuota Cuti
	if idxData, err := f.GetSheetIndex(SheetKuotaCuti); err == nil {
		f.SetActiveSheet(idxData)
	}

	return f, nil
}
