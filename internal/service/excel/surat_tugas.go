package excel

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"si-pesona-backend/internal/dto"

	"github.com/xuri/excelize/v2"
)

var namaBulanSPT = []string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var headerSPT = []string{
	"TANGGAL",
	"NO SPT",
	"PERIHAL",
	"TUJUAN",
	"TANGGAL BERANGKAT",
	"NAMA PESERTA",
	"KETERANGAN",
}

// BuildSuratTugasExportFile membuat daftar SPT 12 sheet bulanan.
// Pengelompokan memakai bulan tanggal_surat, sedangkan nomor urut diambil
// langsung dari data tahunan agar tetap kontinu lintas bulan.
func BuildSuratTugasExportFile(rows []dto.SuratTugasExportRow) (*excelize.File, error) {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, namaBulanSPT[0]); err != nil {
		return nil, fmt.Errorf("gagal mengganti nama sheet: %w", err)
	}
	for _, name := range namaBulanSPT[1:] {
		if _, err := f.NewSheet(name); err != nil {
			return nil, fmt.Errorf("gagal membuat sheet %s: %w", name, err)
		}
	}

	styles, err := buildSPTStyles(f)
	if err != nil {
		return nil, err
	}

	byMonth := make([][]dto.SuratTugasExportRow, 12)
	for _, row := range rows {
		month := int(row.TanggalSurat.Month()) - 1
		if month < 0 || month > 11 {
			continue
		}
		byMonth[month] = append(byMonth[month], row)
	}
	for i := range byMonth {
		sort.SliceStable(byMonth[i], func(a, b int) bool {
			ra, rb := byMonth[i][a], byMonth[i][b]
			if ra.NomorUrut != nil && rb.NomorUrut != nil {
				if *ra.NomorUrut != *rb.NomorUrut {
					return *ra.NomorUrut < *rb.NomorUrut
				}
				return ra.ID < rb.ID
			}
			if ra.NomorUrut != nil {
				return true
			}
			if rb.NomorUrut != nil {
				return false
			}
			if !ra.TanggalSurat.Equal(rb.TanggalSurat) {
				return ra.TanggalSurat.Before(rb.TanggalSurat)
			}
			return ra.ID < rb.ID
		})
	}

	for month := 0; month < 12; month++ {
		if err := fillSPTSheet(f, namaBulanSPT[month], byMonth[month], styles); err != nil {
			return nil, err
		}
	}
	if idx, err := f.GetSheetIndex(namaBulanSPT[0]); err == nil {
		f.SetActiveSheet(idx)
	}
	return f, nil
}

type sptStyles struct {
	title            int
	header           int
	data             int
	dataZebra        int
	date             int
	dateZebra        int
	number           int
	numberZebra      int
	batal            int
	batalZebra       int
	dateBatal        int
	dateBatalZebra   int
	numberBatal      int
	numberBatalZebra int
}

func buildSPTStyles(f *excelize.File) (*sptStyles, error) {
	thinBorder := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	makeData := func(fill, numFmt string, center, gray bool) (int, error) {
		font := &excelize.Font{Size: 10}
		if gray {
			font.Color = "808080"
			font.Italic = true
		}
		style := &excelize.Style{
			Font:      font,
			Border:    thinBorder,
			Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
		}
		if fill != "" {
			style.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fill}}
		}
		if numFmt != "" {
			style.CustomNumFmt = &numFmt
		}
		if center {
			style.Alignment.Horizontal = "center"
		}
		return f.NewStyle(style)
	}

	title, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	header, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F4E78"}},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}
	data, err := makeData("", "", false, false)
	if err != nil {
		return nil, err
	}
	dataZebra, err := makeData("F2F7FB", "", false, false)
	if err != nil {
		return nil, err
	}
	date, err := makeData("", "dd/mm/yyyy", true, false)
	if err != nil {
		return nil, err
	}
	dateZebra, err := makeData("F2F7FB", "dd/mm/yyyy", true, false)
	if err != nil {
		return nil, err
	}
	number, err := makeData("", "0000", true, false)
	if err != nil {
		return nil, err
	}
	numberZebra, err := makeData("F2F7FB", "0000", true, false)
	if err != nil {
		return nil, err
	}
	batal, err := makeData("D9D9D9", "", false, true)
	if err != nil {
		return nil, err
	}
	batalZebra, err := makeData("D9D9D9", "", false, true)
	if err != nil {
		return nil, err
	}
	dateBatal, err := makeData("D9D9D9", "dd/mm/yyyy", true, true)
	if err != nil {
		return nil, err
	}
	dateBatalZebra, err := makeData("D9D9D9", "dd/mm/yyyy", true, true)
	if err != nil {
		return nil, err
	}
	numberBatal, err := makeData("D9D9D9", "0000", true, true)
	if err != nil {
		return nil, err
	}
	numberBatalZebra, err := makeData("D9D9D9", "0000", true, true)
	if err != nil {
		return nil, err
	}
	return &sptStyles{
		title: title, header: header, data: data, dataZebra: dataZebra,
		date: date, dateZebra: dateZebra, number: number, numberZebra: numberZebra,
		batal: batal, batalZebra: batalZebra,
		dateBatal: dateBatal, dateBatalZebra: dateBatalZebra,
		numberBatal: numberBatal, numberBatalZebra: numberBatalZebra,
	}, nil
}

func normalizeSheetDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func fillSPTSheet(f *excelize.File, sheet string, rows []dto.SuratTugasExportRow, st *sptStyles) error {
	const lastCol = "G"
	if err := f.SetCellValue(sheet, "A1", "SURAT PERINTAH TUGAS"); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", "G1"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "G1", st.title); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 26); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 6); err != nil {
		return err
	}
	for colIdx, header := range headerSPT {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 3)
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", "G3", st.header); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 3, 38); err != nil {
		return err
	}

	for idx, row := range rows {
		excelRow := idx + 4
		zebra := idx%2 == 1
		batal := row.Status == "batal"
		styleText := st.data
		styleDate := st.date
		styleNumber := st.number
		if zebra {
			styleText = st.dataZebra
			styleDate = st.dateZebra
			styleNumber = st.numberZebra
		}
		if batal {
			styleText = st.batal
			styleDate = st.dateBatal
			styleNumber = st.numberBatal
			if zebra {
				styleText = st.batalZebra
				styleDate = st.dateBatalZebra
				styleNumber = st.numberBatalZebra
			}
		}

		peserta := ""
		if len(row.Peserta) == 1 {
			peserta = SanitizeExcelString(strings.TrimSpace(row.Peserta[0]))
		} else if len(row.Peserta) > 1 {
			lines := make([]string, 0, len(row.Peserta))
			for i, nama := range row.Peserta {
				lines = append(lines, fmt.Sprintf("%d. %s", i+1, SanitizeExcelString(strings.TrimSpace(nama))))
			}
			peserta = strings.Join(lines, "\n")
		}
		keterangan := SanitizeExcelString(strings.TrimSpace(row.PengajuNama))
		if batal {
			if keterangan != "" {
				keterangan = "[BATAL] " + keterangan
			} else {
				keterangan = "[BATAL]"
			}
		}
		values := []any{
			normalizeSheetDate(row.TanggalSurat),
			nil, // B diisi terpisah agar nomor SPT tetap angka
			SanitizeExcelString(strings.TrimSpace(row.Perihal)),
			SanitizeExcelString(strings.TrimSpace(row.TujuanDaerah)),
			normalizeSheetDate(row.TanggalMulai),
			peserta,
			keterangan,
		}
		for colIdx, val := range values {
			if colIdx == 1 {
				continue
			}
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return err
			}
		}
		if row.NomorUrut != nil {
			cell := fmt.Sprintf("B%d", excelRow)
			if err := f.SetCellValue(sheet, cell, *row.NomorUrut); err != nil {
				return err
			}
		}
		cellA := fmt.Sprintf("A%d", excelRow)
		if err := f.SetCellStyle(sheet, cellA, cellA, styleDate); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("B%d", excelRow), styleNumber); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("C%d", excelRow), fmt.Sprintf("D%d", excelRow), styleText); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("E%d", excelRow), fmt.Sprintf("E%d", excelRow), styleDate); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("F%d", excelRow), fmt.Sprintf("G%d", excelRow), styleText); err != nil {
			return err
		}

		lineCount := 1
		if len(row.Peserta) > 0 {
			lineCount = len(row.Peserta)
		}
		height := float64(lineCount*15 + 4)
		if height < 22 {
			height = 22
		}
		if err := f.SetRowHeight(sheet, excelRow, height); err != nil {
			return err
		}
	}

	lastRow := len(rows) + 3
	filterRange := fmt.Sprintf("A3:G%d", lastRow)
	if err := f.AutoFilter(sheet, filterRange, []excelize.AutoFilterOptions{}); err != nil {
		return err
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      3,
		TopLeftCell: "A4",
		ActivePane:  "bottomLeft",
	}); err != nil {
		return err
	}
	widths := map[string]float64{
		"A": 20, "B": 10, "C": 34, "D": 22, "E": 19, "F": 38, "G": 34,
	}
	for col, width := range widths {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return err
		}
	}
	size := 9 // A4
	orientation := "landscape"
	fitWidth := 1
	fitHeight := 0
	if err := f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size:        &size,
		Orientation: &orientation,
		FitToWidth:  &fitWidth,
		FitToHeight: &fitHeight,
	}); err != nil {
		return err
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name:     "_xlnm.Print_Titles",
		RefersTo: fmt.Sprintf("%s!$1:$3", sheet),
		Scope:    sheet,
	}); err != nil {
		return err
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name:     "_xlnm.Print_Area",
		RefersTo: fmt.Sprintf("%s!$A$1:$%s$%d", sheet, lastCol, lastRow),
		Scope:    sheet,
	}); err != nil {
		return err
	}
	if err := f.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{
		OddFooter: fmt.Sprintf("&L%s&R Halaman &P dari &N", sheet),
	}); err != nil {
		return err
	}
	return nil
}
