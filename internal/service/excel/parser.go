package excel

import (
	"fmt"
	"io"
	"strings"

	"si-pesona-backend/internal/dto"

	"github.com/xuri/excelize/v2"
)

// ==========================================
// PARSE IMPORT FILE
// ==========================================
// Baca file Excel → []PegawaiImportRow (mentah, belum validasi).
func ParseImportFile(file io.Reader) ([]dto.PegawaiImportRow, error) {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("buka file: %w", err)
	}
	defer f.Close()

	// Cari sheet "Data Pegawai".
	// ⚠️ v2.11.0: GetSheetIndex return -1 (bukan error) kalau sheet tidak ada.
	sheetName := SheetDataPegawai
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
		return []dto.PegawaiImportRow{}, nil
	}

	var result []dto.PegawaiImportRow

	for i := DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]
		rowNumber := i + 1 // 1-based, sesuai Excel

		// Skip baris kosong total
		if isEmptyRow(row) {
			continue
		}

		item := dto.PegawaiImportRow{
			RowNumber:       rowNumber,
			NIP:             getCell(row, 0),
			Nama:            getCell(row, 1),
			GelarDepan:      getCell(row, 2),
			GelarBelakang:   getCell(row, 3),
			NamaPanggilan:   getCell(row, 4),
			StatusPegawai:   getCell(row, 5),
			PendidikanAkhir: getCell(row, 6),
			Golongan:        getCell(row, 7),
			TMTGolongan:     getCell(row, 8),
			NomorSKGolongan: getCell(row, 9),
			Jabatan:         getCell(row, 10),
			SatuanKerja:     getCell(row, 11),
			TMTJabatan:      getCell(row, 12),
			NomorSKJabatan:  getCell(row, 13),
		}

		result = append(result, item)
	}

	return result, nil
}

// getCell — ambil cell dari row, return "" kalau index out of range
func getCell(row []string, idx int) string {
	if idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// isEmptyRow — cek baris kosong total
func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}
