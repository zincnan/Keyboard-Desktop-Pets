package office

import (
	"math"
	"sort"
	"strings"

	"github.com/klippa-app/go-pdfium/requests"
)

type glyph struct {
	x, right, y, h float64
	text           string
	space          bool
}
type textCell struct {
	x, right float64
	text     string
}
type textLine struct {
	y, h  float64
	cells []textCell
}

// PDF strings may be stored column first, character by character or in
// arbitrary drawing order. Reconstruct visual lines before finding gutters.
func (c *conversion) lines() ([]textLine, error) {
	page, err := c.engine.GetPageTextStructured(&requests.GetPageTextStructured{Page: c.page, Mode: requests.GetPageTextStructuredModeChars})
	if err != nil {
		return nil, err
	}
	chars := make([]glyph, 0, len(page.Chars))
	space := false
	for _, ch := range page.Chars {
		if strings.TrimSpace(ch.Text) == "" || ch.Text < " " || ch.Text == "\ufffe" || ch.Text == "\uffff" {
			space = true
			continue
		}
		b := ch.PointPosition
		h := math.Abs(b.Top - b.Bottom)
		y := c.height - (b.Top+b.Bottom)/2
		if !(h >= 0 && h <= c.height && math.Abs(y) < 2*c.height && math.Abs(b.Left) < 2*c.width && math.Abs(b.Right) < 2*c.width) {
			continue
		}
		chars = append(chars, glyph{b.Left, b.Right, y, h, ch.Text, space})
		space = false
	}
	sort.SliceStable(chars, func(i, j int) bool { return chars[i].y < chars[j].y })
	var lines []textLine
	for len(chars) > 0 {
		row := textLine{y: chars[0].y, h: chars[0].h}
		n := 1
		for n < len(chars) {
			g := chars[n]
			if g.y-row.y > math.Max(2.5, .58*math.Max(row.h, g.h)) {
				break
			}
			if g.h > row.h {
				row.h = g.h
				row.y = g.y
			}
			n++
		}
		run := chars[:n]
		chars = chars[n:]
		sort.SliceStable(run, func(i, j int) bool { return run[i].x < run[j].x })
		var buf strings.Builder
		start, right := run[0].x, run[0].x
		for _, g := range run {
			gap := g.x - right
			if gap > math.Max(6, 1.1*row.h) {
				row.cells = append(row.cells, textCell{start, right, buf.String()})
				buf.Reset()
				start = g.x
			} else if buf.Len() > 0 && g.space {
				buf.WriteByte(' ')
			}
			buf.WriteString(g.text)
			right = math.Max(right, g.right)
		}
		row.cells = append(row.cells, textCell{start, right, buf.String()})
		lines = append(lines, row)
	}
	return lines, nil
}
