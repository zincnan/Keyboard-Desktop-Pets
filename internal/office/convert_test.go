package office

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func tablePDF() string {
	stream := "BT /F1 12 Tf 30 330 Td (Product name) Tj 200 0 Td (Amount) Tj -200 -30 Td (Blue & Red) Tj 200 0 Td (123.45) Tj -200 -30 Td (0012) Tj 200 0 Td (=1+1) Tj ET"
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Count 2 /Kids [3 0 R 4 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 360 432] /Resources << /Font << /F1 5 0 R >> >> /Contents 6 0 R >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 360 432] /Resources << >> >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
	}
	return buildTestPDF(objs)
}
func buildTestPDF(objs []string) string {
	s := "%PDF-1.4\n"
	refs := "0000000000 65535 f \n"
	for i, o := range objs {
		refs += fmt.Sprintf("%010d 00000 n \n", len(s))
		s += fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	return s + fmt.Sprintf("xref\n0 7\n%strailer\n<< /Size 7 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", refs, len(s))
}

func TestConvertPDF(t *testing.T) {
	src := file(t, filepath.Join(t.TempDir(), "清单.pdf"), tablePDF())
	task := Task{Action: PDFWord, Files: []string{src}}
	doc := run(t, task).Path
	d, err := readDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.archive.Open("word/media/image1.png"); err != nil {
		t.Fatal("missing fallback page", err)
	}
	if !strings.Contains(d.text, "Product name") || !strings.Contains(d.text, "Blue & Red") {
		t.Errorf("docx text: %q", d.text)
	}
	task.Action = PDFExcel
	book := run(t, task).Path
	f, err := excelize.OpenFile(book)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows("第1页")
	if err != nil || !reflect.DeepEqual(rows, [][]string{{"Product name", "Amount"}, {"Blue & Red", "123.45"}, {"0012", "=1+1"}}) {
		t.Errorf("xlsx rows: %q %v", rows, err)
	}
	if v, _ := f.GetCellFormula("第1页", "B3"); v != "" {
		t.Fatal(v)
	}
	if typ, _ := f.GetCellType("第1页", "B2"); typ == excelize.CellTypeSharedString {
		t.Fatal("text amount")
	}
	task.Ranges = []string{"2"}
	if _, e := task.Run(t.Context(), nil); e == nil || !strings.Contains(e.Error(), "文字") {
		t.Fatal(e)
	}
	task.Action = PDFPNG
	task.DPI = 96
	task.Ranges = nil
	dir := run(t, task).Path
	for _, p := range []string{"第0001页.png", "第0002页.png"} {
		f, err := os.Open(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		img, e := png.Decode(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if img.Bounds().Dx() != 480 || img.Bounds().Dy() != 576 {
			t.Fatal(e, img.Bounds())
		}
	}
	task.Ranges = []string{"1"}
	first := run(t, task).Path
	{
		path := run(t, task).Path
		if path == first {
			t.Fatal("overwrote previous export")
		}
		if filepath.Dir(path) != OutputDir(src) || filepath.Ext(path) != ".png" {
			t.Fatal(path)
		}
	}
	if data(t, src) != tablePDF() {
		t.Fatal("source changed")
	}
}

func TestConversionValidation(t *testing.T) {
	for _, s := range []string{"1;2", "1,1", "4-2", "0", "5"} {
		if _, err := ConversionPages(s, 4); err == nil {
			t.Fatal(s)
		}
	}
	pages, err := ConversionPages("1，3-4", 4)
	if err != nil || !reflect.DeepEqual(pages, []int{1, 3, 4}) {
		t.Fatal(pages, err)
	}
	for _, name := range []string{"../img", "D:\\img", "O?K", "."} {
		if _, err := (Task{OutputName: name, Action: PDFPNG}).ConversionName(); err == nil {
			t.Fatal(name)
		}
	}
	for _, op := range []Action{PDFWord, PDFExcel, PDFPNG} {
		if op.Accepts([]string{"one.pdf", "two.pdf"}) || op.Accepts([]string{"a.txt"}) || !op.Accepts([]string{"a.PDF"}) {
			t.Fatal(op)
		}
	}
}

func TestConversionCancel(t *testing.T) {
	src := file(t, filepath.Join(t.TempDir(), "中途取消.pdf"), tablePDF())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	task := Task{Action: PDFPNG, Files: []string{src}, DPI: 96}
	_, err := task.Run(ctx, func(s string) {
		if strings.Contains(s, "2 / 2") {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(OutputDir(src))
	if err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
}

// A non-embedded CJK font requires PDFium's WASI font lookup to work.
// An otherwise valid PNG can have a completely blank text area.
func TestChineseFontFallback(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows font lookup")
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "simsun.ttc")); err != nil {
		t.Skip("no installed Chinese fonts")
	}
	stream := "BT /F1 22 Tf 15 40 Td <4E2D6587> Tj ET"
	pdf := buildTestPDF([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Resources << /Font << /F1 4 0 R >> >> /Contents 6 0 R >>",
		"<< /Type /Font /Subtype /Type0 /BaseFont /Heiti /Encoding /UniGB-UTF16-H /DescendantFonts [5 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType0 /BaseFont /Heiti /CIDSystemInfo << /Registry (Adobe) /Ordering (GB1) /Supplement 5 >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
	})
	src := file(t, filepath.Join(t.TempDir(), "中文.pdf"), pdf)
	dst := run(t, Task{Action: PDFPNG, Files: []string{src}, DPI: 96}).Path
	f, err := os.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	ink := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				ink++
			}
		}
	}
	if ink < 80 {
		t.Fatal("missing Chinese glyphs", ink)
	}
}
