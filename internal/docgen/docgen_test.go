package docgen

import (
	"archive/zip"
	"bytes"
	"io"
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
