package office

import (
	"fmt"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/width"
)

func (w *workbook) layout(n int, p pageLayout, img []byte, dpi int, landscape bool) error {
	// Keep each original PDF page together when printing wide tables.
	addPage := func(sheet string) error {
		if err := w.addSheet(sheet); err != nil {
			return err
		}
		fit, one := true, 1
		if err := w.file.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}); err != nil {
			return err
		}
		orientation := "portrait"
		if landscape {
			orientation = "landscape"
		}
		return w.file.SetPageLayout(sheet, &excelize.PageLayoutOptions{Orientation: &orientation, FitToWidth: &one, FitToHeight: &one})
	}
	sheet := fmt.Sprintf("第%d页", n)
	if err := addPage(sheet); err != nil {
		return err
	}
	w.hasText = true
	widths := make([]float64, len(p.Widths))
	for i, f := range p.Widths {
		col, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			return err
		}
		widths[i] = min(100, max(10, f*max(92, float64(len(widths))*13)))
		if err = w.file.SetColWidth(sheet, col, col, widths[i]); err != nil {
			return err
		}
	}
	row := 0
	for _, r := range p.Rows {
		if r.Kind == "image" {
			continue
		}
		row++
		col := 1
		height := float64(r.Size)*1.6 + 4
		for _, v := range r.Cells {
			start, err := excelize.CoordinatesToCellName(col, row)
			if err != nil {
				return err
			}
			end, err := excelize.CoordinatesToCellName(col+v.Span-1, row)
			if err != nil {
				return err
			}
			if start != end {
				if err = w.file.MergeCell(sheet, start, end); err != nil {
					return err
				}
			}
			if err = w.set(sheet, start, v.Text); err != nil {
				return err
			}
			style := excelize.Style{Font: &excelize.Font{Bold: r.Bold, Size: float64(r.Size), Color: r.Color}, Alignment: &excelize.Alignment{Horizontal: v.Align, Vertical: "center", WrapText: true}}
			if r.Fill != "" {
				style.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{r.Fill}}
			}
			if r.table() {
				for _, side := range []string{"left", "right", "top", "bottom"} {
					style.Border = append(style.Border, excelize.Border{Type: side, Color: "A0A0A0", Style: 1})
				}
			}
			// Preserve displayed precision as well as numeric values.
			if _, fraction, ok := strings.Cut(v.Text, "."); ok && decimalCell.MatchString(v.Text) && len(fraction) <= 15 {
				format := "0." + strings.Repeat("0", len(fraction))
				style.CustomNumFmt = &format
			}
			id, err := w.file.NewStyle(&style)
			if err != nil {
				return err
			}
			if err = w.file.SetCellStyle(sheet, start, end, id); err != nil {
				return err
			}
			available := 0.0
			for _, n := range widths[col-1 : col-1+v.Span] {
				available += n
			}
			lines := 0.0
			for _, line := range strings.Split(v.Text, "\n") {
				units := 0
				for _, ch := range line {
					units++
					switch width.LookupRune(ch).Kind() {
					case width.EastAsianWide, width.EastAsianFullwidth:
						units++
					}
				}
				lines += max(1, math.Ceil(float64(units*r.Size)/10/(available-2)))
			}
			height = max(height, lines*float64(r.Size)*1.55+4)
			col += v.Span
		}
		if err := w.file.SetRowHeight(sheet, row, min(height, 409)); err != nil {
			return err
		}
	}
	// The second sheet preserves charts, stamps and exact physical layout.
	if row > 0 {
		sheet = fmt.Sprintf("原图%d", n)
		if err := addPage(sheet); err != nil {
			return err
		}
	}
	scale := 96 / float64(dpi)
	return w.file.AddPictureFromBytes(sheet, "A1", &excelize.Picture{Extension: ".png", File: img, Format: &excelize.GraphicOptions{ScaleX: scale, ScaleY: scale, LockAspectRatio: true, AltText: fmt.Sprintf("原 PDF 第 %d 页", n)}})
}
