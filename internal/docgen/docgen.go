package docgen

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// Document adalah dokumen DOCX minimal yang dibangun langsung dari kode.
type Document struct {
	PageWidth   int // twips
	PageHeight  int // twips
	Margins     Margins
	DefaultFont string
	DefaultSize int // half-points
	blocks      []any
}

type Margins struct {
	Top, Right, Bottom, Left, Header, Footer, Gutter int
}

type Paragraph struct {
	Runs             []Run
	Align            string
	SpaceBefore      int
	SpaceAfter       int
	ZeroSpacing      bool
	Line             int // 240 = single
	ExactLine        int // twips, lineRule="exact"
	IndentLeft       int
	FirstLine        int
	Hanging          int
	Tabs             []TabStop
	KeepNext         bool
	BottomBorder     bool
	BottomBorderThin bool
	BorderSpace      int // jarak teks ke border bawah (pt); default 4
	Shading          string
}

type TabStop struct {
	Val string // "left", "center", "right", "decimal" (default "left")
	Pos int    // twips from left margin
}

type Run struct {
	Text      string
	Bold      bool
	Italic    bool
	Underline bool
	Size      int // half-points
	Font      string
	Color     string
	PageBreak bool
	Image     *ImageData
}

type ImageData struct {
	Data      []byte
	WidthEMU  int64
	HeightEMU int64
	Name      string
}

type Table struct {
	Width           int
	Columns         []int
	Rows            []Row
	Border          string // "grid" (default) atau "none"
	CellPadding     int
	CellPaddingHSet bool // izinkan CellPadding=0 tanpa fallback default
	CellPaddingV    int  // padding atas/bawah dalam twips; <=0 memakai default 30
	CellPaddingVSet bool // izinkan CellPaddingV=0 tanpa fallback default
	Align           string
}

type Row struct {
	Cells      []Cell
	Height     int
	Borderless bool
	CantSplit  bool
	Header     bool // ulangi baris ini sebagai header tabel di halaman berikutnya
}

type Cell struct {
	Paragraphs      []Paragraph
	Tables          []Table
	AfterTables     []Paragraph
	ColSpan         int
	VAlign          string
	Shading         string
	VMerge          string // "restart" atau "continue"
	Borderless      bool
	NoTopBorder     bool
	NoBottomBorder  bool
	BottomBorder    bool
	NoTopPadding    bool
	NoBottomPadding bool
}

func NewA4() *Document {
	return &Document{
		PageWidth:   11906,
		PageHeight:  16838,
		Margins:     Margins{Top: 1440, Right: 1440, Bottom: 1440, Left: 1440, Header: 709, Footer: 709},
		DefaultFont: "Times New Roman",
		DefaultSize: 22,
	}
}

func (d *Document) AddParagraph(p Paragraph) {
	d.blocks = append(d.blocks, p)
}

func (d *Document) AddTable(t Table) {
	d.blocks = append(d.blocks, t)
}

type PageBreak struct{}

func (d *Document) AddPageBreak() {
	d.blocks = append(d.blocks, PageBreak{})
}

func (d *Document) Bytes() ([]byte, error) {
	st := &renderState{doc: d}
	var body strings.Builder
	for _, b := range d.blocks {
		switch v := b.(type) {
		case Paragraph:
			body.WriteString(st.paragraph(v))
		case Table:
			body.WriteString(st.table(v))
		case PageBreak:
			body.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
		}
	}
	var docXML strings.Builder
	docXML.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	docXML.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><w:body>`)
	docXML.WriteString(body.String())
	fmt.Fprintf(&docXML, `<w:sectPr><w:pgSz w:w="%d" w:h="%d"/><w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="%d" w:footer="%d" w:gutter="%d"/></w:sectPr>`,
		d.PageWidth, d.PageHeight,
		d.Margins.Top, d.Margins.Right, d.Margins.Bottom, d.Margins.Left,
		d.Margins.Header, d.Margins.Footer, d.Margins.Gutter)
	docXML.WriteString(`</w:body></w:document>`)

	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Default Extension="png" ContentType="image/png"/>` +
		`<Default Extension="jpg" ContentType="image/jpeg"/>` +
		`<Default Extension="jpeg" ContentType="image/jpeg"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
		`</Types>`

	rootRels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`

	var docRels strings.Builder
	docRels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	docRels.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	docRels.WriteString(`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`)
	for i := range st.images {
		fmt.Fprintf(&docRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/%s"/>`, i+2, st.images[i].Name)
	}
	docRels.WriteString(`</Relationships>`)

	styles := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
		`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`+
		`<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="%s" w:hAnsi="%s" w:eastAsia="%s" w:cs="%s"/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr></w:rPrDefault>`+
		`<w:pPrDefault><w:pPr><w:spacing w:after="0" w:line="240" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>`+
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>`+
		`</w:styles>`,
		xmlEscape(d.DefaultFont), xmlEscape(d.DefaultFont), xmlEscape(d.DefaultFont), xmlEscape(d.DefaultFont),
		d.DefaultSize, d.DefaultSize)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	entries := []struct {
		name string
		data []byte
	}{
		{"[Content_Types].xml", []byte(contentTypes)},
		{"_rels/.rels", []byte(rootRels)},
		{"word/document.xml", []byte(docXML.String())},
		{"word/_rels/document.xml.rels", []byte(docRels.String())},
		{"word/styles.xml", []byte(styles)},
	}
	for _, e := range entries {
		if err := zipWrite(zw, e.name, e.data); err != nil {
			return nil, err
		}
	}
	for _, img := range st.images {
		if err := zipWrite(zw, "word/media/"+img.Name, img.Data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return zipBuf.Bytes(), nil
}

func zipWrite(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

type renderState struct {
	doc     *Document
	images  []ImageData
	docPrID int
}

func (s *renderState) paragraph(p Paragraph) string {
	var b strings.Builder
	b.WriteString("<w:p>")
	props := s.paragraphProps(p)
	if props != "" {
		b.WriteString("<w:pPr>")
		b.WriteString(props)
		b.WriteString("</w:pPr>")
	}
	for _, run := range p.Runs {
		b.WriteString(s.run(run))
	}
	b.WriteString("</w:p>")
	return b.String()
}

func (s *renderState) paragraphProps(p Paragraph) string {
	var b strings.Builder
	if p.KeepNext {
		b.WriteString("<w:keepNext/>")
	}
	if p.BottomBorder || p.BottomBorderThin {
		space := p.BorderSpace
		if space == 0 {
			space = 4
		} else if space < 0 {
			space = 0
		}
		val := "double"
		size := 6
		if p.BottomBorderThin {
			val = "single"
			size = 4
		}
		fmt.Fprintf(&b, `<w:pBdr><w:bottom w:val="%s" w:sz="%d" w:space="%d" w:color="000000"/></w:pBdr>`, val, size, space)
	}
	if p.Shading != "" {
		fmt.Fprintf(&b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, xmlEscape(p.Shading))
	}
	if len(p.Tabs) > 0 {
		b.WriteString(`<w:tabs>`)
		for _, tab := range p.Tabs {
			val := tab.Val
			if val == "" {
				val = "left"
			}
			fmt.Fprintf(&b, `<w:tab w:val="%s" w:pos="%d"/>`, xmlEscape(val), tab.Pos)
		}
		b.WriteString(`</w:tabs>`)
	}
	if p.SpaceBefore > 0 || p.SpaceAfter > 0 || p.ZeroSpacing || p.Line > 0 || p.ExactLine > 0 {
		b.WriteString("<w:spacing")
		if p.SpaceBefore > 0 {
			fmt.Fprintf(&b, ` w:before="%d"`, p.SpaceBefore)
		} else if p.ZeroSpacing {
			b.WriteString(` w:before="0"`)
		}
		if p.SpaceAfter > 0 {
			fmt.Fprintf(&b, ` w:after="%d"`, p.SpaceAfter)
		} else if p.ZeroSpacing {
			b.WriteString(` w:after="0"`)
		}
		if p.ExactLine > 0 {
			fmt.Fprintf(&b, ` w:line="%d" w:lineRule="exact"`, p.ExactLine)
		} else if p.Line > 0 {
			fmt.Fprintf(&b, ` w:line="%d" w:lineRule="auto"`, p.Line)
		}
		b.WriteString("/>")
	}
	if p.IndentLeft > 0 || p.FirstLine > 0 || p.Hanging > 0 {
		b.WriteString("<w:ind")
		if p.IndentLeft > 0 {
			fmt.Fprintf(&b, ` w:left="%d"`, p.IndentLeft)
		} else if p.FirstLine > 0 {
			b.WriteString(` w:left="0"`)
		}
		if p.FirstLine > 0 {
			fmt.Fprintf(&b, ` w:firstLine="%d"`, p.FirstLine)
		}
		if p.Hanging > 0 {
			fmt.Fprintf(&b, ` w:hanging="%d"`, p.Hanging)
		}
		b.WriteString("/>")
	}
	if p.Align != "" {
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, xmlEscape(p.Align))
	}
	return b.String()
}

func (s *renderState) run(r Run) string {
	if r.Image != nil {
		return s.imageRun(r.Image)
	}
	font := r.Font
	if font == "" {
		font = s.doc.DefaultFont
	}
	size := r.Size
	if size == 0 {
		size = s.doc.DefaultSize
	}
	var b strings.Builder
	b.WriteString("<w:r><w:rPr>")
	fmt.Fprintf(&b, `<w:rFonts w:ascii="%s" w:hAnsi="%s" w:eastAsia="%s" w:cs="%s"/>`,
		xmlEscape(font), xmlEscape(font), xmlEscape(font), xmlEscape(font))
	if r.Bold {
		b.WriteString("<w:b/><w:bCs/>")
	}
	if r.Italic {
		b.WriteString("<w:i/><w:iCs/>")
	}
	if r.Color != "" {
		fmt.Fprintf(&b, `<w:color w:val="%s"/>`, xmlEscape(r.Color))
	}
	fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, size, size)
	if r.Underline {
		b.WriteString(`<w:u w:val="single"/>`)
	}
	b.WriteString("</w:rPr>")
	if r.PageBreak {
		b.WriteString(`<w:br w:type="page"/>`)
	}
	if r.Text != "" {
		lines := strings.Split(r.Text, "\n")
		for i, line := range lines {
			if i > 0 {
				b.WriteString("<w:br/>")
			}
			parts := strings.Split(line, "\t")
			for j, part := range parts {
				if j > 0 {
					b.WriteString("<w:tab/>")
				}
				if part != "" {
					b.WriteString(`<w:t xml:space="preserve">`)
					b.WriteString(xmlEscape(part))
					b.WriteString(`</w:t>`)
				}
			}
		}
	}
	b.WriteString("</w:r>")
	return b.String()
}

func (s *renderState) imageRun(img *ImageData) string {
	name := img.Name
	if name == "" {
		name = fmt.Sprintf("image%d.png", len(s.images)+1)
	}
	idx := len(s.images)
	s.images = append(s.images, ImageData{Data: img.Data, Name: name})
	rID := idx + 2
	s.docPrID++
	docPrID := s.docPrID
	extentW, extentH := img.WidthEMU, img.HeightEMU
	var b strings.Builder
	b.WriteString("<w:r><w:drawing>")
	b.WriteString(`<wp:inline distT="0" distB="0" distL="0" distR="0">`)
	fmt.Fprintf(&b, `<wp:extent cx="%d" cy="%d"/>`, extentW, extentH)
	fmt.Fprintf(&b, `<wp:docPr id="%d" name="Picture %d"/>`, docPrID, docPrID)
	b.WriteString(`<wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"/></wp:cNvGraphicFramePr>`)
	b.WriteString(`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	fmt.Fprintf(&b, `<pic:nvPicPr><pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/></pic:nvPicPr>`, docPrID, xmlEscape(name))
	fmt.Fprintf(&b, `<pic:blipFill><a:blip r:embed="rId%d"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`, rID)
	fmt.Fprintf(&b, `<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`, extentW, extentH)
	b.WriteString(`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`)
	return b.String()
}

func (s *renderState) table(t Table) string {
	if t.Width <= 0 {
		t.Width = s.doc.PageWidth - s.doc.Margins.Left - s.doc.Margins.Right
	}
	if len(t.Columns) == 0 {
		return ""
	}
	if t.CellPadding <= 0 && !t.CellPaddingHSet {
		t.CellPadding = 60
	}
	vPad := t.CellPaddingV
	if vPad <= 0 && !t.CellPaddingVSet {
		vPad = 30
	}
	border := t.Border
	if border == "" {
		border = "grid"
	}
	var b strings.Builder
	b.WriteString("<w:tbl><w:tblPr>")
	fmt.Fprintf(&b, `<w:tblW w:w="%d" w:type="dxa"/>`, t.Width)
	if t.Align != "" {
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, xmlEscape(t.Align))
	}
	if border == "none" {
		b.WriteString(`<w:tblBorders><w:top w:val="nil"/><w:left w:val="nil"/><w:bottom w:val="nil"/><w:right w:val="nil"/><w:insideH w:val="nil"/><w:insideV w:val="nil"/></w:tblBorders>`)
	} else {
		b.WriteString(`<w:tblBorders>`)
		for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
			fmt.Fprintf(&b, `<w:%s w:val="single" w:sz="4" w:space="0" w:color="000000"/>`, side)
		}
		b.WriteString(`</w:tblBorders>`)
	}
	b.WriteString(`<w:tblLayout w:type="fixed"/>`)
	fmt.Fprintf(&b, `<w:tblCellMar><w:top w:w="%d" w:type="dxa"/><w:left w:w="%d" w:type="dxa"/><w:bottom w:w="%d" w:type="dxa"/><w:right w:w="%d" w:type="dxa"/></w:tblCellMar>`, vPad, t.CellPadding, vPad, t.CellPadding)
	b.WriteString(`</w:tblPr><w:tblGrid>`)
	for _, w := range t.Columns {
		fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, w)
	}
	b.WriteString(`</w:tblGrid>`)
	for _, row := range t.Rows {
		b.WriteString("<w:tr>")
		if row.Height > 0 || row.CantSplit || row.Header {
			b.WriteString("<w:trPr>")
			if row.CantSplit {
				b.WriteString("<w:cantSplit/>")
			}
			if row.Height > 0 {
				fmt.Fprintf(&b, `<w:trHeight w:val="%d" w:hRule="atLeast"/>`, row.Height)
			}
			if row.Header {
				b.WriteString("<w:tblHeader/>")
			}
			b.WriteString("</w:trPr>")
		}
		col := 0
		for _, cell := range row.Cells {
			span := cell.ColSpan
			if span < 1 {
				span = 1
			}
			width := 0
			for i := col; i < col+span && i < len(t.Columns); i++ {
				width += t.Columns[i]
			}
			col += span
			b.WriteString("<w:tc><w:tcPr>")
			fmt.Fprintf(&b, `<w:tcW w:w="%d" w:type="dxa"/>`, width)
			if span > 1 {
				fmt.Fprintf(&b, `<w:gridSpan w:val="%d"/>`, span)
			}
			if cell.VMerge == "restart" {
				b.WriteString(`<w:vMerge w:val="restart"/>`)
			} else if cell.VMerge == "continue" {
				b.WriteString(`<w:vMerge/>`)
			}
			if row.Borderless || cell.Borderless {
				b.WriteString(`<w:tcBorders><w:top w:val="nil"/><w:left w:val="nil"/><w:bottom w:val="nil"/><w:right w:val="nil"/></w:tcBorders>`)
			} else if cell.NoTopBorder || cell.NoBottomBorder || cell.BottomBorder {
				b.WriteString(`<w:tcBorders>`)
				if cell.NoTopBorder {
					b.WriteString(`<w:top w:val="nil"/>`)
				}
				if cell.BottomBorder {
					b.WriteString(`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="000000"/>`)
				} else if cell.NoBottomBorder {
					b.WriteString(`<w:bottom w:val="nil"/>`)
				}
				b.WriteString(`</w:tcBorders>`)
			}
			if cell.Shading != "" {
				fmt.Fprintf(&b, `<w:shd w:val="clear" w:color="auto" w:fill="%s"/>`, xmlEscape(cell.Shading))
			}
			if cell.NoTopPadding || cell.NoBottomPadding {
				b.WriteString(`<w:tcMar>`)
				if cell.NoTopPadding {
					b.WriteString(`<w:top w:w="0" w:type="dxa"/>`)
				} else {
					fmt.Fprintf(&b, `<w:top w:w="%d" w:type="dxa"/>`, vPad)
				}
				if cell.NoBottomPadding {
					b.WriteString(`<w:bottom w:w="0" w:type="dxa"/>`)
				} else {
					fmt.Fprintf(&b, `<w:bottom w:w="%d" w:type="dxa"/>`, vPad)
				}
				b.WriteString(`</w:tcMar>`)
			}
			if cell.VAlign != "" {
				fmt.Fprintf(&b, `<w:vAlign w:val="%s"/>`, xmlEscape(cell.VAlign))
			}
			b.WriteString("</w:tcPr>")
			if len(cell.Paragraphs) == 0 && len(cell.Tables) == 0 && len(cell.AfterTables) == 0 {
				b.WriteString("<w:p/>")
			} else {
				for _, p := range cell.Paragraphs {
					b.WriteString(s.paragraph(p))
				}
				for _, nt := range cell.Tables {
					b.WriteString(s.table(nt))
				}
				for _, p := range cell.AfterTables {
					b.WriteString(s.paragraph(p))
				}
				if len(cell.Tables) > 0 && len(cell.AfterTables) == 0 {
					b.WriteString("<w:p/>")
				}
			}
			b.WriteString("</w:tc>")
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	return b.String()
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}
