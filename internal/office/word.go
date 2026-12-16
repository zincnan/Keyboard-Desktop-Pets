package office

import (
	"archive/zip"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/klippa-app/go-pdfium/enums"
	"github.com/klippa-app/go-pdfium/requests"
)

const (
	xmlHeader = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	docTypes  = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="png" ContentType="image/png"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`
	relations = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	relType   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	docStart  = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><w:body>`
	docEnd    = `<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="720" w:right="720" w:bottom="720" w:left="720"/></w:sectPr></w:body></w:document>`
)

type wordOutput struct {
	file                        *os.File
	archive                     *zip.Writer
	body, rels                  strings.Builder
	images                      int
	section                     string
	contentWidth, contentHeight float64
}

func newWord(dest string) (*wordOutput, error) {
	f, err := os.Create(dest)
	if err != nil {
		return nil, err
	}
	return &wordOutput{file: f, archive: zip.NewWriter(f)}, nil
}
func (w *wordOutput) close() {
	if w.file != nil {
		w.file.Close()
	}
}
func (w *wordOutput) save() error {
	end := docEnd
	if w.section != "" {
		end = w.section + "</w:body></w:document>"
	}
	parts := []struct{ name, xml string }{
		{"[Content_Types].xml", docTypes},
		{"_rels/.rels", relations + `<Relationship Id="rId1" Type="` + relType + `/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", docStart + w.body.String() + end},
		{"word/_rels/document.xml.rels", relations + w.rels.String() + "</Relationships>"},
	}
	for _, part := range parts {
		dst, err := w.archive.Create(part.name)
		if err != nil {
			return err
		}
		if _, err = io.WriteString(dst, xmlHeader+part.xml); err != nil {
			return err
		}
	}
	if err := w.archive.Close(); err != nil {
		return err
	}
	err := w.file.Close()
	w.file = nil
	return err
}

// Word can embed a PDF region or a crop of a standalone image.
type wordPage interface {
	paperSize() (float64, float64)
	dimensions() (float64, float64)
	render(io.Writer, int, *requests.RenderPageCrop) error
	illustrations() ([]requests.RenderPageCrop, error)
}

func (c *conversion) paperSize() (float64, float64)  { return c.dimensions() }
func (c *conversion) dimensions() (float64, float64) { return c.width, c.height }

func (w *wordOutput) picture(c wordPage, crop *requests.RenderPageCrop) error {
	w.images++
	id := w.images
	name := fmt.Sprintf("media/image%d.png", id)
	dst, err := w.archive.Create("word/" + name)
	if err != nil {
		return err
	}
	if err = c.render(dst, 144, crop); err != nil {
		return err
	}
	width, height := c.dimensions()
	if crop != nil {
		width, height = crop.Width, crop.Height
	}
	maxWidth, maxHeight := 518.0, 742.0
	if w.contentWidth > 0 {
		maxWidth, maxHeight = w.contentWidth, w.contentHeight
	}
	scale := math.Min(1, math.Min(maxWidth/width, maxHeight/height)) * 12700
	x, y := int(width*scale), int(height*scale)
	fmt.Fprintf(&w.rels, `<Relationship Id="rId%d" Type="%s/image" Target="%s"/>`, id, relType, name)
	fmt.Fprintf(&w.body, `<w:p><w:r><w:drawing><wp:inline><wp:extent cx="%[2]d" cy="%[3]d"/><wp:docPr id="%[1]d" name="Image %[1]d"/><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="%[1]d" name="image%[1]d.png"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="rId%[1]d"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%[2]d" cy="%[3]d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`, id, x, y)
	return nil
}

func (w *wordOutput) writePage(c *conversion, n int) error {
	lines, err := c.lines()
	if err != nil {
		return err
	}
	if w.body.Len() > 0 {
		w.body.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
	}
	if len(lines) == 0 {
		return w.picture(c, nil)
	}
	// Flow text as editable paragraphs. Retain inline raster illustrations, but
	// don't duplicate a full-page scan that already has a searchable text layer.
	images, err := c.illustrations()
	if err != nil {
		return err
	}
	for _, crop := range images {
		for len(lines) > 0 && lines[0].y < crop.Y {
			w.paragraph(lines[0])
			lines = lines[1:]
		}
		if err = w.picture(c, &crop); err != nil {
			return err
		}
	}
	for _, line := range lines {
		w.paragraph(line)
	}
	return nil
}
func (c *conversion) illustrations() ([]requests.RenderPageCrop, error) {
	count, err := c.engine.FPDFPage_CountObjects(&requests.FPDFPage_CountObjects{Page: c.page})
	if err != nil {
		return nil, err
	}
	var images []requests.RenderPageCrop
	for i := 0; i < count.Count; i++ {
		obj, err := c.engine.FPDFPage_GetObject(&requests.FPDFPage_GetObject{Page: c.page, Index: i})
		if err != nil {
			return nil, err
		}
		kind, err := c.engine.FPDFPageObj_GetType(&requests.FPDFPageObj_GetType{PageObject: obj.PageObject})
		if err != nil {
			return nil, err
		}
		if kind.Type != enums.FPDF_PAGEOBJ_IMAGE {
			continue
		}
		b, err := c.engine.FPDFPageObj_GetBounds(&requests.FPDFPageObj_GetBounds{PageObject: obj.PageObject})
		if err != nil {
			return nil, err
		}
		x := math.Max(0, float64(b.Left))
		y := math.Max(0, c.height-float64(b.Top))
		width := math.Min(c.width, float64(b.Right)) - x
		height := math.Min(c.height, c.height-float64(b.Bottom)) - y
		if !(width >= 4 && height >= 4 && width*height < c.width*c.height*.9) {
			continue
		}
		images = append(images, requests.RenderPageCrop{X: x, Y: y, Width: width, Height: height})
	}
	sort.SliceStable(images, func(i, j int) bool { return images[i].Y < images[j].Y })
	return images, nil
}
func (w *wordOutput) paragraph(line textLine) {
	size := min(64, max(16, int(math.Round(line.h*2.4))))
	fmt.Fprintf(&w.body, `<w:p><w:pPr><w:spacing w:after="40"/></w:pPr><w:r><w:rPr><w:sz w:val="%d"/></w:rPr>`, size)
	for i, cell := range line.cells {
		if i > 0 {
			w.body.WriteString("<w:tab/>")
		}
		w.body.WriteString("<w:t>" + html.EscapeString(cell.text) + "</w:t>")
	}
	w.body.WriteString("</w:r></w:p>")
}
