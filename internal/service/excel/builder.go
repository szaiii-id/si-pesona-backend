package excel

import (
	"fmt"

	"si-pesona-backend/internal/dto"

	"github.com/xuri/excelize/v2"
)

// ==========================================
// HELPER — pointer
// ==========================================
func strPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

// ==========================================
// BUILD EXPORT FILE
// ==========================================
// Generate file Excel dengan 2 sheet:
//  1. "Data Pegawai" — 14 kolom
//  2. "Referensi"    — data master
//
// Caller bertanggung jawab menutup file (f.Close()).
func BuildExportFile(
	rows []dto.PegawaiExportRow,
	ref dto.ReferensiData,
) (*excelize.File, error) {
	f := excelize.NewFile()

	defaultSheet := f.GetSheetName(0)

	// ==========================================
	// SHEET 1: Data Pegawai
	// ==========================================
	if err := f.SetSheetName(defaultSheet, SheetDataPegawai); err != nil {
		return nil, fmt.Errorf("set sheet name: %w", err)
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	// Header
	for colIdx, header := range HeaderDataPegawai {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetDataPegawai, cell, header); err != nil {
			return nil, fmt.Errorf("set header: %w", err)
		}
	}
	lastCol, _ := excelize.CoordinatesToCellName(len(HeaderDataPegawai), 1)
	_ = f.SetCellStyle(SheetDataPegawai, "A1", lastCol, headerStyle)

	// Data
	for rowIdx, row := range rows {
		excelRow := rowIdx + DataStartRow
		values := []any{
			row.NIP,
			row.Nama,
			row.GelarDepan,
			row.GelarBelakang,
			row.NamaPanggilan,
			row.StatusPegawai,
			row.PendidikanAkhir,
			row.Golongan,
			row.TMTGolongan,
			row.NomorSKGolongan,
			row.Jabatan,
			row.SatuanKerja,
			row.TMTJabatan,
			row.NomorSKJabatan,
		}
		for colIdx, val := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			if err := f.SetCellValue(SheetDataPegawai, cell, val); err != nil {
				return nil, fmt.Errorf("set cell %s: %w", cell, err)
			}
		}
	}

	// Auto-width
	for colIdx := range HeaderDataPegawai {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetDataPegawai, colLetter, colLetter, 18)
	}

	// ==========================================
	// SHEET 2: Referensi
	// ==========================================
	if _, err := f.NewSheet(SheetReferensi); err != nil {
		return nil, fmt.Errorf("new sheet referensi: %w", err)
	}

	for colIdx, header := range HeaderReferensi {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetReferensi, cell, header); err != nil {
			return nil, fmt.Errorf("set ref header: %w", err)
		}
	}
	lastColRef, _ := excelize.CoordinatesToCellName(len(HeaderReferensi), 1)
	_ = f.SetCellStyle(SheetReferensi, "A1", lastColRef, headerStyle)

	refColumns := [][]string{
		ref.StatusPegawai,
		ref.Golongan,
		ref.GolonganKategori,
		ref.Jabatan,
		ref.SatuanKerja,
	}
	for colIdx, items := range refColumns {
		for rowIdx, item := range items {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+DataStartRow)
			if err := f.SetCellValue(SheetReferensi, cell, item); err != nil {
				return nil, fmt.Errorf("set ref cell: %w", err)
			}
		}
	}

	for colIdx := range HeaderReferensi {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetReferensi, colLetter, colLetter, 30)
	}

	// Aktifkan sheet Data Pegawai
	if idxData, err := f.GetSheetIndex(SheetDataPegawai); err == nil {
		f.SetActiveSheet(idxData)
	}

	return f, nil
}

// ==========================================
// BUILD TEMPLATE FILE
// ==========================================
// Generate template import kosong:
//   - Sheet "Data Pegawai" — header + 1 baris contoh
//   - Sheet "Referensi"    — data master (live dari DB)
//   - Data Validation (dropdown) di kolom status, golongan, jabatan, satker
func BuildTemplateFile(ref dto.ReferensiData) (*excelize.File, error) {
	f := excelize.NewFile()

	defaultSheet := f.GetSheetName(0)

	// ==========================================
	// SHEET 1: Data Pegawai
	// ==========================================
	if err := f.SetSheetName(defaultSheet, SheetDataPegawai); err != nil {
		return nil, fmt.Errorf("set sheet name: %w", err)
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})

	for colIdx, header := range HeaderDataPegawai {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetDataPegawai, cell, header); err != nil {
			return nil, fmt.Errorf("set header: %w", err)
		}
	}
	lastCol, _ := excelize.CoordinatesToCellName(len(HeaderDataPegawai), 1)
	_ = f.SetCellStyle(SheetDataPegawai, "A1", lastCol, headerStyle)

	// Baris contoh
	contoh := []any{
		"199001012020011001",
		"Contoh Pegawai",
		"",
		"",
		"Contoh",
		"Aktif",
		"Pendidikan Terakhir",
		"III/a",
		"2020-01-01",
		"800/SK-GOL/2020",
		"Jabatan Contoh",
		"Satuan Kerja Contoh",
		"2020-01-01",
		"800/SK-JAB/2020",
	}
	for colIdx, val := range contoh {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, DataStartRow)
		if err := f.SetCellValue(SheetDataPegawai, cell, val); err != nil {
			return nil, fmt.Errorf("set contoh: %w", err)
		}
	}

	// Auto-width
	for colIdx := range HeaderDataPegawai {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetDataPegawai, colLetter, colLetter, 18)
	}

	// ==========================================
	// SHEET 2: Referensi
	// ==========================================
	if _, err := f.NewSheet(SheetReferensi); err != nil {
		return nil, fmt.Errorf("new sheet referensi: %w", err)
	}

	for colIdx, header := range HeaderReferensi {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		if err := f.SetCellValue(SheetReferensi, cell, header); err != nil {
			return nil, fmt.Errorf("set ref header: %w", err)
		}
	}
	lastColRef, _ := excelize.CoordinatesToCellName(len(HeaderReferensi), 1)
	_ = f.SetCellStyle(SheetReferensi, "A1", lastColRef, headerStyle)

	refColumns := [][]string{
		ref.StatusPegawai,
		ref.Golongan,
		ref.GolonganKategori,
		ref.Jabatan,
		ref.SatuanKerja,
	}
	for colIdx, items := range refColumns {
		for rowIdx, item := range items {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+DataStartRow)
			if err := f.SetCellValue(SheetReferensi, cell, item); err != nil {
				return nil, fmt.Errorf("set ref cell: %w", err)
			}
		}
	}

	for colIdx := range HeaderReferensi {
		colLetter, _ := excelize.ColumnNumberToName(colIdx + 1)
		_ = f.SetColWidth(SheetReferensi, colLetter, colLetter, 30)
	}

	// ==========================================
	// DATA VALIDATION (dropdown) di sheet Data Pegawai
	// ==========================================
	type dvConfig struct {
		refColLetter string
		dataColIdx   int
		refCount     int
	}

	configs := []dvConfig{
		{"A", 6, len(ref.StatusPegawai)},
		{"B", 8, len(ref.Golongan)},
		{"D", 11, len(ref.Jabatan)},
		{"E", 12, len(ref.SatuanKerja)},
	}

	for _, cfg := range configs {
		if cfg.refCount == 0 {
			continue
		}

		dataColLetter, _ := excelize.ColumnNumberToName(cfg.dataColIdx)

		refRange := fmt.Sprintf(
			"'%s'!$%s$%d:$%s$%d",
			SheetReferensi,
			cfg.refColLetter,
			DataStartRow,
			cfg.refColLetter,
			DataStartRow+cfg.refCount-1,
		)

		dv := excelize.NewDataValidation(true)
		dv.Sqref = fmt.Sprintf("%s%d:%s1048576", dataColLetter, DataStartRow, dataColLetter)

		// v2.11.0: SetSqrefDropList tanpa return value
		dv.SetSqrefDropList(refRange)

		// v2.11.0: field-field berikut bertipe *string / *int
		dv.Error = strPtr("Pilih nilai dari dropdown")
		dv.ErrorTitle = strPtr("Nilai tidak valid")
		dv.ErrorStyle = strPtr("1")
		dv.ShowErrorMessage = true

		_ = f.AddDataValidation(SheetDataPegawai, dv)
	}

	// Aktifkan sheet Data Pegawai
	if idxData, err := f.GetSheetIndex(SheetDataPegawai); err == nil {
		f.SetActiveSheet(idxData)
	}

	return f, nil
}
