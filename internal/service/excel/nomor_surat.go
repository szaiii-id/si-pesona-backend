package excel

import (
	"fmt"
	"sort"
	"strings"

	"si-pesona-backend/internal/entity"

	"github.com/xuri/excelize/v2"
)

var namaBulanNomorSurat = []string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

type nomorSuratBookConfig struct {
	judul   string
	headers []string
	file    string
}

var nomorSuratBooks = map[string]nomorSuratBookConfig{
	"nota_dinas": {
		judul: "NOTA DINAS",
		headers: []string{
			"NO NOTA DINAS", "PERIHAL", "BIDANG (DIVISI)", "KETERANGAN",
		},
		file: "Nota_Dinas",
	},
	"surat_keluar": {
		judul: "SURAT KELUAR",
		headers: []string{
			"TANGGAL", "KODE KLASIFIKASI", "NO SURAT KELUAR", "PERIHAL", "BIDANG", "KETERANGAN",
		},
		file: "Surat_Keluar",
	},
	"sk": {
		judul: "SURAT KEPUTUSAN",
		headers: []string{
			"NO SK", "PERIHAL", "BIDANG", "KETERANGAN",
		},
		file: "SK",
	},
	"order": {
		judul: "ORDER",
		headers: []string{
			"NO ORDER", "PERIHAL", "BIDANG", "KETERANGAN",
		},
		file: "Order",
	},
}

func NomorSuratExportFilename(jenisKode string, tahun int) string {
	kode := strings.ToLower(strings.TrimSpace(jenisKode))
	if kode == "sppd" {
		return fmt.Sprintf("SPPD_%d.xlsx", tahun)
	}
	cfg, ok := nomorSuratBooks[kode]
	if !ok {
		return fmt.Sprintf("%s_%d.xlsx", strings.TrimSpace(jenisKode), tahun)
	}
	return fmt.Sprintf("%s_%d.xlsx", cfg.file, tahun)
}

type nomorSuratStyles struct {
	title            int
	header           int
	data             int
	dataZebra        int
	number           int
	numberZebra      int
	numberBatal      int
	numberBatalZebra int
	batas            int
	batasZebra       int
	date             int
	dateZebra        int
	dateBatal        int
	dateBatalZebra   int
}

func buildNomorSuratStyles(f *excelize.File) (*nomorSuratStyles, error) {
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
	styles := &nomorSuratStyles{title: title, header: header}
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
		{&styles.number, "", "0000", false, "center"},
		{&styles.numberZebra, "F2F7FB", "0000", false, "center"},
		{&styles.numberBatal, "D9D9D9", "0000", true, "center"},
		{&styles.numberBatalZebra, "D9D9D9", "0000", true, "center"},
		{&styles.batas, "D9D9D9", "", true, ""},
		{&styles.batasZebra, "D9D9D9", "", true, ""},
		{&styles.date, "", "dd/mm/yyyy", false, "center"},
		{&styles.dateZebra, "F2F7FB", "dd/mm/yyyy", false, "center"},
		{&styles.dateBatal, "D9D9D9", "dd/mm/yyyy", true, "center"},
		{&styles.dateBatalZebra, "D9D9D9", "dd/mm/yyyy", true, "center"},
	}
	for _, d := range defs {
		id, err := makeData(d.fill, d.numFmt, d.gray, d.horizontal)
		if err != nil {
			return nil, err
		}
		*d.target = id
	}
	return styles, nil
}

// BuildNomorSuratExportFile membuat file Excel 12 sheet bulanan untuk satu buku.
func BuildNomorSuratExportFile(jenisKode string, tahun int, rows []*entity.NomorSurat) (*excelize.File, error) {
	jenisKode = strings.ToLower(strings.TrimSpace(jenisKode))
	cfg, ok := nomorSuratBooks[jenisKode]
	if !ok {
		return nil, fmt.Errorf("jenis surat %q belum didukung untuk export Excel", jenisKode)
	}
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
	styles, err := buildNomorSuratStyles(f)
	if err != nil {
		return nil, err
	}

	byMonth := make([][]*entity.NomorSurat, 12)
	for _, row := range rows {
		if row == nil || row.TanggalSurat.IsZero() || row.TanggalSurat.Year() != tahun {
			continue
		}
		month := int(row.TanggalSurat.Month()) - 1
		if month < 0 || month > 11 {
			continue
		}
		byMonth[month] = append(byMonth[month], row)
	}
	for i := range byMonth {
		sort.SliceStable(byMonth[i], func(a, b int) bool {
			ra, rb := byMonth[i][a], byMonth[i][b]
			if !ra.TanggalSurat.Equal(rb.TanggalSurat) {
				return ra.TanggalSurat.Before(rb.TanggalSurat)
			}
			return ra.ID < rb.ID
		})
	}
	for month := 0; month < 12; month++ {
		if err := fillNomorSuratSheet(f, namaBulanNomorSurat[month], cfg, byMonth[month], styles); err != nil {
			return nil, err
		}
	}
	if idx, err := f.GetSheetIndex(namaBulanNomorSurat[0]); err == nil {
		f.SetActiveSheet(idx)
	}
	return f, nil
}

func fillNomorSuratSheet(f *excelize.File, sheet string, cfg nomorSuratBookConfig, rows []*entity.NomorSurat, st *nomorSuratStyles) error {
	colCount := len(cfg.headers)
	lastCol, _ := excelize.ColumnNumberToName(colCount)
	if err := f.SetCellValue(sheet, "A1", cfg.judul); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", fmt.Sprintf("%s1", lastCol)); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", fmt.Sprintf("%s1", lastCol), st.title); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 26); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 6); err != nil {
		return err
	}
	for i, h := range cfg.headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", fmt.Sprintf("%s3", lastCol), st.header); err != nil {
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
		styleNumber := st.number
		styleDate := st.date
		if zebra {
			styleText = st.dataZebra
			styleNumber = st.numberZebra
			styleDate = st.dateZebra
		}
		if batal {
			styleText = st.batas
			styleNumber = st.numberBatal
			styleDate = st.dateBatal
			if zebra {
				styleText = st.batasZebra
				styleNumber = st.numberBatalZebra
				styleDate = st.dateBatalZebra
			}
		}

		keterangan := SanitizeExcelString(strings.TrimSpace(row.Keterangan))
		if batal {
			if keterangan != "" {
				keterangan = "[BATAL] " + keterangan
			} else {
				keterangan = "[BATAL]"
			}
		}
		perihal := SanitizeExcelString(strings.TrimSpace(row.Perihal))
		bidang := SanitizeExcelString(strings.TrimSpace(row.BidangNama))

		if cfg.judul == "SURAT KELUAR" {
			cellTanggal := fmt.Sprintf("A%d", excelRow)
			if err := f.SetCellValue(sheet, cellTanggal, normalizeSheetDate(row.TanggalSurat)); err != nil {
				return err
			}
			if err := f.SetCellStyle(sheet, cellTanggal, cellTanggal, styleDate); err != nil {
				return err
			}
			values := []any{
				SanitizeExcelString(strings.TrimSpace(row.KodeKlasifikasi)),
				nil, // C diisi terpisah agar nomor surat keluar tetap angka
				perihal,
				bidang,
				keterangan,
			}
			for col, val := range values {
				if col == 1 {
					continue
				}
				cell, _ := excelize.CoordinatesToCellName(col+2, excelRow)
				if err := f.SetCellValue(sheet, cell, val); err != nil {
					return err
				}
			}
			if row.NomorUrut != nil {
				if err := f.SetCellValue(sheet, fmt.Sprintf("C%d", excelRow), *row.NomorUrut); err != nil {
					return err
				}
			}
			if err := f.SetCellStyle(sheet, fmt.Sprintf("C%d", excelRow), fmt.Sprintf("C%d", excelRow), styleNumber); err != nil {
				return err
			}
		} else {
			nomorCell := fmt.Sprintf("A%d", excelRow)
			if strings.TrimSpace(row.NomorLengkap) != "" {
				if err := f.SetCellValue(sheet, nomorCell, SanitizeExcelString(strings.TrimSpace(row.NomorLengkap))); err != nil {
					return err
				}
			} else if row.NomorUrut != nil {
				if err := f.SetCellValue(sheet, nomorCell, *row.NomorUrut); err != nil {
					return err
				}
			}
			if err := f.SetCellStyle(sheet, nomorCell, nomorCell, styleNumber); err != nil {
				return err
			}
			values := []any{perihal, bidang, keterangan}
			for col, val := range values {
				cell, _ := excelize.CoordinatesToCellName(col+2, excelRow)
				if err := f.SetCellValue(sheet, cell, val); err != nil {
					return err
				}
			}
		}
		if cfg.judul == "SURAT KELUAR" {
			if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("B%d", excelRow), styleText); err != nil {
				return err
			}
			if err := f.SetCellStyle(sheet, fmt.Sprintf("D%d", excelRow), fmt.Sprintf("%s%d", lastCol, excelRow), styleText); err != nil {
				return err
			}
		} else if err := f.SetCellStyle(sheet, fmt.Sprintf("B%d", excelRow), fmt.Sprintf("%s%d", lastCol, excelRow), styleText); err != nil {
			return err
		}
		height := float64(22)
		if n := len(strings.Split(perihal, "\n")); n > 1 {
			height = float64(n*15 + 4)
			if height < 22 {
				height = 22
			}
		}
		if err := f.SetRowHeight(sheet, excelRow, height); err != nil {
			return err
		}
	}

	lastRow := len(rows) + 3
	if err := f.AutoFilter(sheet, fmt.Sprintf("A3:%s%d", lastCol, lastRow), []excelize.AutoFilterOptions{}); err != nil {
		return err
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 3, TopLeftCell: "A4", ActivePane: "bottomLeft",
	}); err != nil {
		return err
	}
	widths := map[int]float64{1: 28}
	for i := 2; i <= colCount; i++ {
		widths[i] = 32
	}
	if cfg.judul == "SURAT KELUAR" {
		widths = map[int]float64{1: 20, 2: 18, 3: 38, 4: 38, 5: 28, 6: 26}
	}
	for col, width := range widths {
		letter, _ := excelize.ColumnNumberToName(col)
		if err := f.SetColWidth(sheet, letter, letter, width); err != nil {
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
