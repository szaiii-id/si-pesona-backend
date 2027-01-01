package excel

import (
	"fmt"
	"sort"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/xuri/excelize/v2"
)

var sppdHeaders = []string{
	"TANGGAL",
	"NO SPPD",
	"PERIHAL",
	"TUJUAN",
	"TANGGAL PERJALANAN",
	"NAMA",
	"KETERANGAN",
}

type sppdStyles struct {
	title            int
	header           int
	data             int
	dataZebra        int
	center           int
	centerZebra      int
	date             int
	dateZebra        int
	number           int
	numberZebra      int
	batal            int
	batalZebra       int
	centerBatal      int
	centerBatalZebra int
	dateBatal        int
	dateBatalZebra   int
	numberBatal      int
	numberBatalZebra int
}

func buildSppdStyles(f *excelize.File) (*sppdStyles, error) {
	thin := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	makeData := func(fill, numFmt string, gray bool, horizontal string) (int, error) {
		font := &excelize.Font{Size: 10}
		if gray {
			font.Color = "808080"
			font.Italic = true
		}
		st := &excelize.Style{
			Font:      font,
			Border:    thin,
			Alignment: &excelize.Alignment{Horizontal: horizontal, Vertical: "center", WrapText: true},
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
	styles := &sppdStyles{title: title, header: header}
	build := func(target *int, fill, numFmt string, gray bool, horizontal string) error {
		id, err := makeData(fill, numFmt, gray, horizontal)
		if err != nil {
			return err
		}
		*target = id
		return nil
	}
	type styleDef struct {
		target     *int
		fill       string
		numFmt     string
		gray       bool
		horizontal string
	}
	defs := []styleDef{
		{&styles.data, "", "", false, ""},
		{&styles.dataZebra, "F2F7FB", "", false, ""},
		{&styles.center, "", "@", false, "center"},
		{&styles.centerZebra, "F2F7FB", "@", false, "center"},
		{&styles.date, "", "dd/mm/yyyy", false, "center"},
		{&styles.dateZebra, "F2F7FB", "dd/mm/yyyy", false, "center"},
		{&styles.number, "", "0000", false, "center"},
		{&styles.numberZebra, "F2F7FB", "0000", false, "center"},
		{&styles.batal, "D9D9D9", "", true, ""},
		{&styles.batalZebra, "D9D9D9", "", true, ""},
		{&styles.centerBatal, "D9D9D9", "@", true, "center"},
		{&styles.centerBatalZebra, "D9D9D9", "@", true, "center"},
		{&styles.dateBatal, "D9D9D9", "dd/mm/yyyy", true, "center"},
		{&styles.dateBatalZebra, "D9D9D9", "dd/mm/yyyy", true, "center"},
		{&styles.numberBatal, "D9D9D9", "0000", true, "center"},
		{&styles.numberBatalZebra, "D9D9D9", "0000", true, "center"},
	}
	for _, d := range defs {
		if err := build(d.target, d.fill, d.numFmt, d.gray, d.horizontal); err != nil {
			return nil, err
		}
	}
	return styles, nil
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
	const lastCol = "G"
	if err := f.SetCellValue(sheet, "A1", "SURAT PERINTAH PERJALANAN DINAS"); err != nil {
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
	for i, h := range sppdHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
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
		styleCenter := st.center
		styleDate := st.date
		styleNumber := st.number
		if zebra {
			styleText = st.dataZebra
			styleCenter = st.centerZebra
			styleDate = st.dateZebra
			styleNumber = st.numberZebra
		}
		if batal {
			styleText = st.batal
			styleCenter = st.centerBatal
			styleDate = st.dateBatal
			styleNumber = st.numberBatal
			if zebra {
				styleText = st.batalZebra
				styleCenter = st.centerBatalZebra
				styleDate = st.dateBatalZebra
				styleNumber = st.numberBatalZebra
			}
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
			normalizeSheetDate(row.TanggalDikeluarkan),
			nil, // B diisi terpisah agar nomor SPPD tetap angka
			SanitizeExcelString(strings.TrimSpace(row.Perihal)),
			SanitizeExcelString(tujuan),
			FormatRentangTanggalPerjalananLengkap(row.TanggalBerangkat, row.TanggalKembali),
			SanitizeExcelString(strings.TrimSpace(row.PegawaiNama)),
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
			if err := f.SetCellValue(sheet, fmt.Sprintf("B%d", excelRow), *row.NomorUrut); err != nil {
				return err
			}
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("A%d", excelRow), fmt.Sprintf("A%d", excelRow), styleDate); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("B%d", excelRow), styleNumber); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("C%d", excelRow), fmt.Sprintf("D%d", excelRow), styleText); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("E%d", excelRow), fmt.Sprintf("E%d", excelRow), styleCenter); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, fmt.Sprintf("F%d", excelRow), fmt.Sprintf("G%d", excelRow), styleText); err != nil {
			return err
		}
		if err := f.SetRowHeight(sheet, excelRow, 22); err != nil {
			return err
		}
	}

	lastRow := len(rows) + 3
	if err := f.AutoFilter(sheet, fmt.Sprintf("A3:G%d", lastRow), []excelize.AutoFilterOptions{}); err != nil {
		return err
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 3, TopLeftCell: "A4", ActivePane: "bottomLeft",
	}); err != nil {
		return err
	}
	widths := map[string]float64{
		"A": 20, "B": 12, "C": 34, "D": 26, "E": 26, "F": 24, "G": 28,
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
		Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("%s!$A$1:$%s$%d", sheet, lastCol, lastRow), Scope: sheet,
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
