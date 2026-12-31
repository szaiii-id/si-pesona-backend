package excel

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

const SheetHariLibur = "Hari Libur"

var HeaderHariLibur = []string{"tanggal", "nama", "jenis"}

type HariLiburRow struct {
	Baris   int
	Tanggal string
	Nama    string
	Jenis   string
}

func BuildHariLiburTemplate() (*excelize.File, error) {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, SheetHariLibur); err != nil {
		return nil, fmt.Errorf("set sheet name: %w", err)
	}
	headerStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	for i, h := range HeaderHariLibur {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellValue(SheetHariLibur, cell, h); err != nil {
			return nil, err
		}
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(SheetHariLibur, col, col, 24)
	}
	lastCol, _ := excelize.CoordinatesToCellName(len(HeaderHariLibur), 1)
	_ = f.SetCellStyle(SheetHariLibur, "A1", lastCol, headerStyle)

	contoh := []any{"2027-01-01", "Contoh Hari Libur", "nasional"}
	for i, v := range contoh {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		if err := f.SetCellValue(SheetHariLibur, cell, v); err != nil {
			return nil, err
		}
	}

	// Dropdown jenis pada baris data.
	dv := excelize.NewDataValidation(true)
	dv.Sqref = "C2:C1000"
	_ = dv.SetDropList([]string{"nasional", "cuti_bersama"})
	_ = f.AddDataValidation(SheetHariLibur, dv)
	return f, nil
}

func ParseHariLiburFile(r io.Reader) ([]HariLiburRow, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file Excel: %w", err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("file Excel tidak memiliki sheet")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("gagal membaca sheet Excel: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("sheet Excel kosong")
	}
	for i, h := range HeaderHariLibur {
		if i >= len(rows[0]) || !strings.EqualFold(strings.TrimSpace(rows[0][i]), h) {
			return nil, fmt.Errorf("header tidak sesuai: kolom %d harus %q", i+1, h)
		}
	}
	out := make([]HariLiburRow, 0, len(rows)-1)
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		get := func(col int) string {
			if col < len(row) {
				return strings.TrimSpace(row[col])
			}
			return ""
		}
		t, n, j := get(0), get(1), get(2)
		if t == "" && n == "" && j == "" {
			continue
		}
		out = append(out, HariLiburRow{
			Baris:   i + 1,
			Tanggal: t,
			Nama:    n,
			Jenis:   j,
		})
	}
	return out, nil
}
