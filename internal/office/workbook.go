package office

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type workbook struct {
	dest             string
	file             *excelize.File
	started, hasText bool
}

func newWorkbook(dest string) *workbook { return &workbook{dest: dest, file: excelize.NewFile()} }
func (w *workbook) close()              { w.file.Close() }
func (w *workbook) save() error {
	if !w.hasText {
		return errors.New("所选页面没有可提取的文字。扫描件请先进行文字识别，或改用 PDF 转 PNG 图片。")
	}
	return w.file.SaveAs(w.dest)
}

// Use the fullest line as column anchors. A shorter row can skip empty
// columns, including right-aligned amounts, but cannot reuse a column.
func nearestColumn(cell textCell, cols []textCell, first, last int) int {
	best := first
	distance := math.Inf(1)
	for i := first; i <= last; i++ {
		d := math.Min(math.Abs(cell.x-cols[i].x), math.Abs(cell.right-cols[i].right))
		if d < distance {
			best, distance = i, d
		}
	}
	return best
}

var decimalCell = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

func (w *workbook) set(sheet, addr, s string) error {
	// Keep identifiers with leading zeros and long numbers intact. Never
	// interpret strings beginning with '=' as formulas from an untrusted PDF.
	if len(strings.TrimLeft(strings.ReplaceAll(s, ".", ""), "-0")) <= 15 && decimalCell.MatchString(s) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return w.file.SetCellFloat(sheet, addr, v, -1, 64)
		}
	}
	if len([]rune(s)) > 32767 {
		return errors.New("单元格文字超出 Excel 长度限制")
	}
	return w.file.SetCellStr(sheet, addr, s)
}

func (w *workbook) addSheet(sheet string) error {
	if !w.started {
		if err := w.file.SetSheetName("Sheet1", sheet); err != nil {
			return err
		}
		w.started = true
	} else if _, err := w.file.NewSheet(sheet); err != nil {
		return err
	}
	return nil
}
func (w *workbook) writePage(c *conversion, n int) error {
	sheet := fmt.Sprintf("第%d页", n)
	if err := w.addSheet(sheet); err != nil {
		return err
	}
	lines, err := c.lines()
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return w.file.SetCellStr(sheet, "A1", "本页没有可提取的文字")
	}
	w.hasText = true
	var cols []textCell
	for _, row := range lines {
		if len(row.cells) > len(cols) {
			cols = row.cells
		}
	}
	widths := make([]int, len(cols))
	for r, row := range lines {
		next := 0
		for k, cell := range row.cells {
			col := nearestColumn(cell, cols, next, len(cols)-len(row.cells)+k)
			addr, err := excelize.CoordinatesToCellName(col+1, r+1)
			if err != nil {
				return err
			}
			if err = w.set(sheet, addr, cell.text); err != nil {
				return err
			}
			widths[col] = max(widths[col], len(cell.text)+2)
			next = col + 1
		}
	}
	for i, width := range widths {
		col, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			return err
		}
		if err = w.file.SetColWidth(sheet, col, col, float64(min(max(width, 12), 80))); err != nil {
			return err
		}
	}
	return nil
}
