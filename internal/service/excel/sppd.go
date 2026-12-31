package excel

import (
	"fmt"
	"sort"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/xuri/excelize/v2"
)

var sppdHeaders = []string{
	"NO SPPD", "PERIHAL", "TUJUAN", "TANGGAL PERJALANAN", "NAMA", "KETERANGAN",
}

type sppdStyles struct {
	title          int
	header         int
	data           int
	dataZebra      int
	text           int
	textZebra      int
	batal          int
	batalZebra     int
	textBatal      int
	textBatalZebra int
}

func buildSppdStyles(f *excelize.File) (*sppdStyles, error) {
	thin := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	makeData := func(fill, numFmt string, gray bool) (int, error) {
		font := &excelize.Font{Size: 10}
		if gray {
			font.Color = "808080"
			font.Italic = true
		}
		st := &excelize.Style{
			Font:      font,
			Border:    thin,
			Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
		}
		if fill != "" {
			st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{fill}}
		}
		if numFmt != "" {
			st.CustomNumFmt = &numFmt
		}
		return f.NewStyle(st)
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
		Border:    thin,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}
	data, err := makeData("", "", false)
	if err != nil {
		return nil, err
	}
	dataZebra, err := makeData("F2F7FB", "", false)
	if err != nil {
		return nil, err
	}
	text, err := makeData("", "@", false)
	if err != nil {
		return nil, err
	}
	textZebra, err := makeData("F2F7FB", "@", false)
	if err != nil {
		return nil, err
	}
	batal, err := makeData("D9D9D9", "", true)
	if err != nil {
		return nil, err
	}
	batalZebra, err := makeData("D9D9D9", "", true)
	if err != nil {
		return nil, err
	}
	textBatal, err := makeData("D9D9D9", "@", true)
	if err != nil {
		return nil, err
	}
	textBatalZebra, err := makeData("D9D9D9", "@", true)
	if err != nil {
		return nil, err
	}
	return &sppdStyles{
		title: title, header: header, data: data, dataZebra: dataZebra,
		text: text, textZebra: textZebra, batal: batal, batalZebra: batalZebra,
		textBatal: textBatal, textBatalZebra: textBatalZebra,
	}, nil
}

func BuildSppdExportFile(tahun int, rows []*entity.Sppd) (*excelize.File, error) {
	f := excelize.NewFile()
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, namaBulanNomorSurat[0]); err != nil {
		return nil, fmt.Errorf("gagal mengganti nama sheet: %w", err)
	}
	for _, name := range namaBulanNomorSurat[1:] {
		if _, err := f.NewSheet(name); err != nil {
			return nil, fmt.Errorf("gagal membuat sheet %s: %w", name, err)
		}
	}
	styles, err := buildSppdStyles(f)
	if err != nil {
		return nil, err
	}

	byMonth := make([][]*entity.Sppd, 12)
	for _, row := range rows {
		if row == nil || row.TanggalDikeluarkan.IsZero() || row.TanggalDikeluarkan.Year() != tahun {
			continue
		}
		month := int(row.TanggalDikeluarkan.Month()) - 1
		if month < 0 || month > 11 {
			continue
		}
		byMonth[month] = append(byMonth[month], row)
	}
	for i := range byMonth {
		sort.SliceStable(byMonth[i], func(a, b int) bool {
			ra, rb := byMonth[i][a], byMonth[i][b]
			if !ra.TanggalDikeluarkan.Equal(rb.TanggalDikeluarkan) {
				return ra.TanggalDikeluarkan.Before(rb.TanggalDikeluarkan)
			}
			return ra.ID < rb.ID
		})
	}
	for month := 0; month < 12; month++ {
		if err := fillSppdSheet(f, namaBulanNomorSurat[month], byMonth[month], styles); err != nil {
			return nil, err
		}
	}
	if idx, err := f.GetSheetIndex(namaBulanNomorSurat[0]); err == nil {
		f.SetActiveSheet(idx)
	}
	return f, nil
}

func fillSppdSheet(f *excelize.File, sheet string, rows []*entity.Sppd, st *sppdStyles) error {
	const lastCol = "F"
	if err := f.SetCellValue(sheet, "A1", "SURAT PERINTAH PERJALANAN DINAS"); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", "F1"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "F1", st.title); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 26); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 6); err != nil {
		return err
	}
	for i, h := range sppdHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", "F3", st.header); err != nil {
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
		styleDate := st.text
		if zebra {
			styleText = st.dataZebra
			styleDate = st.textZebra
		}
		if batal {
			styleText = st.batal
			styleDate = st.textBatal
			if zebra {
				styleText = st.batalZebra
				styleDate = st.textBatalZebra
			}
		}

		nomor := strings.TrimSpace(row.NomorLengkap)
		if nomor == "" && row.NomorUrut != nil {
			nomor = fmt.Sprintf("%d", *row.NomorUrut)
		}
		tujuan := strings.TrimSpace(row.TempatTujuan)
		if tujuan == "" {
			tujuan = strings.TrimSpace(row.LokasiTujuanLengkap)
		}
		keterangan := SanitizeExcelString(strings.TrimSpace(row.KeteranganLain))
		if batal {
			if keterangan != "" {
				keterangan = "[BATAL] " + keterangan
			} else {
				keterangan = "[BATAL]"
			}
		}
		values := []any{
			SanitizeExcelString(nomor),
			SanitizeExcelString(strings.TrimSpace(row.Perihal)),
			SanitizeExcelString(tujuan),
			FormatRentangTanggalPerjalanan(row.TanggalBerangkat, row.TanggalKembali),
			SanitizeExcelString(strings.TrimSpace(row.PegawaiNama)),
			keterangan,
		}
		for colIdx, val := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, excelRow)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return err
			}
			style := styleText
			if colIdx == 3 {
				style = styleDate
			}
			if err := f.SetCellStyle(sheet, cell, cell, style); err != nil {
				return err
			}
		}
		if err := f.SetRowHeight(sheet, excelRow, 22); err != nil {
			return err
		}
	}

	lastRow := len(rows) + 3
	if err := f.AutoFilter(sheet, fmt.Sprintf("A3:F%d", lastRow), []excelize.AutoFilterOptions{}); err != nil {
		return err
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 3, TopLeftCell: "A4", ActivePane: "bottomLeft",
	}); err != nil {
		return err
	}
	widths := map[string]float64{
		"A": 32, "B": 34, "C": 30, "D": 24, "E": 32, "F": 34,
	}
	for col, width := range widths {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return err
		}
	}
	size := 9
	orientation := "landscape"
	fitWidth := 1
	fitHeight := 0
	if err := f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size: &size, Orientation: &orientation, FitToWidth: &fitWidth, FitToHeight: &fitHeight,
	}); err != nil {
		return err
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("%s!$1:$3", sheet), Scope: sheet,
	}); err != nil {
		return err
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("%s!$A$1:$F$%d", sheet, lastRow), Scope: sheet,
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
