package excel

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

var namaBulanKeuangan = []string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

// keuanganStyles adalah style bersama untuk laporan keuangan (Rekap
// Rincian Biaya dan Buku Pengeluaran SPD).
type keuanganStyles struct {
	title       int
	header      int
	total       int
	section     int
	text        int
	textZebra   int
	textBatal   int
	center      int
	centerZebra int
	centerBatal int
	date        int
	dateZebra   int
	dateBatal   int
	number      int
	numberZebra int
	numberBatal int
	rupiah      int
	rupiahZebra int
	rupiahBatal int
	qty         int
	qtyZebra    int
	qtyBatal    int
}

func buildKeuanganStyles(f *excelize.File) (*keuanganStyles, error) {
	thin := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	makeStyle := func(fill, numFmt string, gray, bold bool, horizontal string, wrap bool) (int, error) {
		font := &excelize.Font{Size: 10, Bold: bold}
		if gray {
			font.Color = "808080"
			font.Italic = true
		}
		st := &excelize.Style{
			Font:   font,
			Border: thin,
			Alignment: &excelize.Alignment{
				Horizontal: horizontal,
				Vertical:   "center",
				WrapText:   wrap,
			},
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
	total, err := makeStyle("D9E1F2", "", false, true, "", true)
	if err != nil {
		return nil, err
	}
	section, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "1F4E78"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}

	st := &keuanganStyles{title: title, header: header, total: total, section: section}
	type def struct {
		target     *int
		fill       string
		numFmt     string
		gray       bool
		horizontal string
		wrap       bool
	}
	defs := []def{
		{&st.text, "", "", false, "", true},
		{&st.textZebra, "F2F7FB", "", false, "", true},
		{&st.textBatal, "D9D9D9", "", true, "", true},
		{&st.center, "", "", false, "center", true},
		{&st.centerZebra, "F2F7FB", "", false, "center", true},
		{&st.centerBatal, "D9D9D9", "", true, "center", true},
		{&st.date, "", "dd/mm/yyyy", false, "center", true},
		{&st.dateZebra, "F2F7FB", "dd/mm/yyyy", false, "center", true},
		{&st.dateBatal, "D9D9D9", "dd/mm/yyyy", true, "center", true},
		{&st.number, "", "0000", false, "center", true},
		{&st.numberZebra, "F2F7FB", "0000", false, "center", true},
		{&st.numberBatal, "D9D9D9", "0000", true, "center", true},
		{&st.rupiah, "", `"Rp"#,##0`, false, "right", true},
		{&st.rupiahZebra, "F2F7FB", `"Rp"#,##0`, false, "right", true},
		{&st.rupiahBatal, "D9D9D9", `"Rp"#,##0`, true, "right", true},
		{&st.qty, "", "#,##0.##", false, "right", true},
		{&st.qtyZebra, "F2F7FB", "#,##0.##", false, "right", true},
		{&st.qtyBatal, "D9D9D9", "#,##0.##", true, "right", true},
	}
	for _, d := range defs {
		id, err := makeStyle(d.fill, d.numFmt, d.gray, false, d.horizontal, d.wrap)
		if err != nil {
			return nil, err
		}
		*d.target = id
	}
	return st, nil
}

type keuanganRowStyle struct {
	text   int
	center int
	date   int
	number int
	rupiah int
	qty    int
}

func pilihGayaBaris(st *keuanganStyles, zebra, batal bool) keuanganRowStyle {
	switch {
	case batal:
		return keuanganRowStyle{
			text: st.textBatal, center: st.centerBatal, date: st.dateBatal,
			number: st.numberBatal, rupiah: st.rupiahBatal, qty: st.qtyBatal,
		}
	case zebra:
		return keuanganRowStyle{
			text: st.textZebra, center: st.centerZebra, date: st.dateZebra,
			number: st.numberZebra, rupiah: st.rupiahZebra, qty: st.qtyZebra,
		}
	default:
		return keuanganRowStyle{
			text: st.text, center: st.center, date: st.date,
			number: st.number, rupiah: st.rupiah, qty: st.qty,
		}
	}
}

func displayStatusBatal(status string) string {
	if strings.EqualFold(strings.TrimSpace(status), "batal") {
		return "[BATAL]"
	}
	return status
}

func isBatalStatus(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "batal")
}

// sumifsFormula menyusun formula SUMIFS untuk satu sheet. Mengembalikan "0"
// jika rentang data kosong agar tidak menghasilkan rentang terbalik.
func sumifsFormula(sheet, sumCol string, startRow, endRow int, criteriaCols, criteriaVals []string) string {
	if endRow < startRow {
		return "0"
	}
	args := []string{
		fmt.Sprintf("'%s'!$%s$%d:$%s$%d", sheet, sumCol, startRow, sumCol, endRow),
	}
	for i, col := range criteriaCols {
		args = append(args,
			fmt.Sprintf("'%s'!$%s$%d:$%s$%d", sheet, col, startRow, col, endRow),
			excelStringLiteral(criteriaVals[i]),
		)
	}
	return "SUMIFS(" + strings.Join(args, ",") + ")"
}

func excelStringLiteral(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func sumFormulaAxis(sumCol string, startRow, endRow int) string {
	if endRow < startRow {
		return "0"
	}
	return fmt.Sprintf("SUM(%s%d:%s%d)", sumCol, startRow, sumCol, endRow)
}

func setSheetTitle(f *excelize.File, sheet, title string, lastCol string, styleTitle int) error {
	if err := f.SetCellValue(sheet, "A1", title); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", lastCol+"1"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", lastCol+"1", styleTitle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 26); err != nil {
		return err
	}
	return f.SetRowHeight(sheet, 2, 6)
}

func setPrintKeuanganSheet(f *excelize.File, sheet, lastCol string, lastRow int, freezeCell string) error {
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 3, TopLeftCell: freezeCell, ActivePane: "bottomLeft",
	}); err != nil {
		return err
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
		Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$1:$3", sheet), Scope: sheet,
	}); err != nil {
		return err
	}
	if err := f.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Area", RefersTo: fmt.Sprintf("'%s'!$A$1:$%s$%d", sheet, lastCol, lastRow), Scope: sheet,
	}); err != nil {
		return err
	}
	return f.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{
		OddFooter: fmt.Sprintf("&L%s&R Halaman &P dari &N", sheet),
	})
}
