package docgen

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddPageBreakMenulisXMLPageBreak(t *testing.T) {
	doc := NewA4()
	doc.AddParagraph(Paragraph{Runs: []Run{{Text: "Halaman satu"}}})
	doc.AddPageBreak()
	doc.AddParagraph(Paragraph{Runs: []Run{{Text: "Halaman dua"}}})

	buf, err := doc.Bytes()
	require.NoError(t, err)
	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	require.NoError(t, err)
	var xml string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			xml = string(b)
		}
	}
	require.Contains(t, xml, `<w:br w:type="page"/>`)
	require.Contains(t, xml, "Halaman satu")
	require.Contains(t, xml, "Halaman dua")
}

func TestBottomBorderThinMenulisGarisTipis(t *testing.T) {
	doc := NewA4()
	doc.AddParagraph(Paragraph{Runs: []Run{{Text: "Pemisah"}}, BottomBorderThin: true, BorderSpace: -1})
	buf, err := doc.Bytes()
	require.NoError(t, err)
	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	require.NoError(t, err)
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			require.Contains(t, string(b), `<w:bottom w:val="single" w:sz="4"`)
		}
	}
}

func TestTabsDanHangingIndentMenghasilkanXML(t *testing.T) {
	doc := NewA4()
	doc.AddParagraph(Paragraph{
		Runs:       []Run{{Text: "a.\tNilai"}},
		IndentLeft: 240,
		Hanging:    240,
		Tabs:       []TabStop{{Val: "left", Pos: 240}},
	})
	buf, err := doc.Bytes()
	require.NoError(t, err)
	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	require.NoError(t, err)
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			xml := string(b)
			require.Contains(t, xml, `<w:tabs><w:tab w:val="left" w:pos="240"/></w:tabs>`)
			require.Contains(t, xml, `<w:ind w:left="240" w:hanging="240"/>`)
			require.Contains(t, xml, `<w:t xml:space="preserve">a.</w:t><w:tab/><w:t xml:space="preserve">Nilai</w:t>`)
		}
	}
}

func bacaDocgenXML(t *testing.T, data []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			require.NoError(t, err)
			b, err := io.ReadAll(rc)
			require.NoError(t, err)
			_ = rc.Close()
			return string(b)
		}
	}
	t.Fatal("word/document.xml tidak ditemukan")
	return ""
}

func TestParagraphPageBreakKecilDanZeroSpacing(t *testing.T) {
	doc := NewA4()
	doc.AddParagraph(Paragraph{
		ZeroSpacing: true,
		ExactLine:   20,
		Runs:        []Run{{PageBreak: true, Size: 2, Font: "Arial"}},
	})
	buf, err := doc.Bytes()
	require.NoError(t, err)
	xml := bacaDocgenXML(t, buf)
	require.Contains(t, xml, `<w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/>`)
	require.Contains(t, xml, `<w:sz w:val="2"/>`)
	require.Contains(t, xml, `<w:br w:type="page"/>`)
}

func TestCellAfterTablesDanPaddingNolEksplisit(t *testing.T) {
	inner := Table{
		Width:           3900,
		Columns:         []int{3900},
		Border:          "none",
		CellPadding:     0,
		CellPaddingHSet: true,
		CellPaddingV:    0,
		CellPaddingVSet: true,
		Rows: []Row{{
			Cells: []Cell{{
				Paragraphs: []Paragraph{{Runs: []Run{{Text: "dalam"}}}},
			}},
		}},
	}
	doc := NewA4()
	doc.AddTable(Table{
		Width:   4000,
		Columns: []int{4000},
		Border:  "none",
		Rows: []Row{{
			Cells: []Cell{{
				Tables:      []Table{inner},
				AfterTables: []Paragraph{{Runs: []Run{{Text: "setelah tabel"}}}},
			}},
		}},
	})
	buf, err := doc.Bytes()
	require.NoError(t, err)
	xml := bacaDocgenXML(t, buf)
	require.Contains(t, xml, `<w:top w:w="0" w:type="dxa"/><w:left w:w="0" w:type="dxa"/><w:bottom w:w="0" w:type="dxa"/><w:right w:w="0" w:type="dxa"/></w:tblCellMar>`)
	idxTable := strings.Index(xml, "dalam")
	idxAfter := strings.Index(xml, "setelah tabel")
	require.Greater(t, idxAfter, idxTable)
}

func TestRowHeaderMenulisTblHeader(t *testing.T) {
	doc := NewA4()
	doc.AddTable(Table{
		Width:   3000,
		Columns: []int{3000},
		Rows: []Row{
			{Header: true, CantSplit: true, Cells: []Cell{{Paragraphs: []Paragraph{{Runs: []Run{{Text: "Header"}}}}}}},
			{Cells: []Cell{{Paragraphs: []Paragraph{{Runs: []Run{{Text: "Isi"}}}}}}},
		},
	})
	buf, err := doc.Bytes()
	require.NoError(t, err)
	xml := bacaDocgenXML(t, buf)
	require.Contains(t, xml, `<w:cantSplit/><w:tblHeader/>`)
}
