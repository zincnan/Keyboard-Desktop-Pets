package office

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// A separate section keeps portrait/landscape changes and the original
// page dimensions. Word can still reflow text when fonts differ.
func (w *wordOutput) layout(c wordPage, p pageLayout) error {
	if w.section != "" {
		w.body.WriteString(`<w:p><w:pPr><w:spacing w:line="20" w:lineRule="exact"/>` + w.section + `</w:pPr></w:p>`)
	}
	wpt, hpt := c.paperSize()
	scale := math.Min(1, 1584/math.Max(wpt, hpt))
	width, height := int(wpt*scale*20), int(hpt*scale*20)
	orient := "portrait"
	if width > height {
		orient = "landscape"
	}
	margin := min(540, min(width, height)/16)
	// Keep the original whitespace above the first heading or table.
	top := margin
	if len(p.Rows) > 0 && p.Rows[0].y > 0 {
		top = min(height/3, max(0, p.Rows[0].y*height/1000-p.Rows[0].Size*12))
	}
	w.section = fmt.Sprintf(`<w:sectPr><w:type w:val="nextPage"/><w:pgSz w:w="%d" w:h="%d" w:orient="%s"/><w:pgMar w:top="%[5]d" w:right="%[4]d" w:bottom="%[4]d" w:left="%[4]d" w:header="0" w:footer="0" w:gutter="0"/></w:sectPr>`, width, height, orient, margin, top)
	w.contentWidth = float64(width-2*margin) / 20
	w.contentHeight = float64(height-top-margin) / 20 * .95
	if len(p.Rows) == 0 {
		return w.picture(c, nil)
	}
	table, hasImage := false, false
	for _, r := range p.Rows {
		isTable := r.table() || r.Kind != "image" && len(r.Cells) > 1
		if table && !isTable {
			w.body.WriteString("</w:tbl>")
		}
		if !table && isTable {
			fmt.Fprintf(&w.body, `<w:tbl><w:tblPr><w:tblW w:w="%d" w:type="dxa"/><w:tblBorders>`, width-2*margin)
			for _, edge := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
				fmt.Fprintf(&w.body, `<w:%s w:val="single" w:sz="4" w:color="A0A0A0"/>`, edge)
			}
			w.body.WriteString(`</w:tblBorders><w:tblLayout w:type="fixed"/></w:tblPr><w:tblGrid>`)
			for _, ratio := range p.Widths {
				fmt.Fprintf(&w.body, `<w:gridCol w:w="%d"/>`, int(ratio*float64(width-2*margin)))
			}
			w.body.WriteString("</w:tblGrid>")
		}
		table = isTable
		if r.Kind == "image" {
			hasImage = true
			if err := w.picture(c, r.crop(c)); err != nil {
				return err
			}
			continue
		}
		if table {
			w.body.WriteString("<w:tr>")
		}
		col := 0
		for _, v := range r.Cells {
			if table {
				w.body.WriteString("<w:tc><w:tcPr>")
				ratio := 0.0
				for _, part := range p.Widths[col : col+v.Span] {
					ratio += part
				}
				col += v.Span
				fmt.Fprintf(&w.body, `<w:tcW w:w="%d" w:type="dxa"/>`, int(ratio*float64(width-2*margin)))
				if v.Span > 1 {
					fmt.Fprintf(&w.body, `<w:gridSpan w:val="%d"/>`, v.Span)
				}
				if r.Fill != "" {
					fmt.Fprintf(&w.body, `<w:shd w:fill="%s"/>`, r.Fill)
				}
				w.body.WriteString("</w:tcPr>")
			}
			indent := 0
			if !table && v.Align == "left" && r.x > 0 {
				indent = min(width/2, max(0, r.x*width/1000-margin))
			}
			w.styledParagraph(r, v, indent)
			if table {
				w.body.WriteString("</w:tc>")
			}
		}
		if table {
			w.body.WriteString("</w:tr>")
		}
	}
	if table {
		w.body.WriteString("</w:tbl><w:p/>")
	}
	if !hasImage {
		images, err := c.illustrations()
		if err != nil {
			return err
		}
		for _, crop := range images {
			if err = w.picture(c, &crop); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *wordOutput) styledParagraph(r layoutRow, v layoutCell, indent int) {
	w.body.WriteString("<w:p><w:pPr>")
	if r.Fill != "" && !r.table() {
		fmt.Fprintf(&w.body, `<w:shd w:fill="%s"/>`, r.Fill)
	}
	fmt.Fprintf(&w.body, `<w:spacing w:before="0" w:after="40"/><w:ind w:left="%d"/><w:jc w:val="%s"/>`, indent, v.Align)
	if r.Kind == "title" {
		w.body.WriteString(`<w:outlineLvl w:val="0"/>`)
	}
	w.body.WriteString("</w:pPr><w:r><w:rPr>")
	if r.Bold {
		w.body.WriteString("<w:b/>")
	}
	if r.Color != "" {
		fmt.Fprintf(&w.body, `<w:color w:val="%s"/>`, r.Color)
	}
	fmt.Fprintf(&w.body, `<w:sz w:val="%d"/></w:rPr>`, r.Size*2)
	for i, line := range strings.Split(strings.ReplaceAll(v.Text, "\r\n", "\n"), "\n") {
		if i > 0 {
			w.body.WriteString("<w:br/>")
		}
		w.body.WriteString(`<w:t xml:space="preserve">` + html.EscapeString(line) + "</w:t>")
	}
	w.body.WriteString("</w:r></w:p>")
}
