package office

import (
	"context"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/enums"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
)

// Cache the compiled code, never the document or the instance's working memory.
var pdfCode = wazero.NewCompilationCache()

type conversion struct {
	engine        pdfium.Pdfium
	page          requests.Page
	width, height float64
}

// PDFium resolves /usr/share/fonts relative to the WASI root. Mounting a
// subdirectory as a separate preopen loses fallback fonts on Windows.
// Expose only the installed font tree through a read-only virtual root.
type fontTree struct{ fonts fs.FS }

func (f fontTree) Open(name string) (fs.File, error) {
	const base = "usr/share/fonts"
	switch name {
	case ".", "usr", "usr/share", base:
		return f.fonts.Open(".")
	}
	rel, ok := strings.CutPrefix(name, base+"/")
	if !ok || !fs.ValidPath(rel) {
		return nil, fs.ErrNotExist
	}
	return f.fonts.Open(rel)
}

func (t Task) convertPDF(ctx context.Context, progress Progress) (Result, error) {
	src := t.Files[0]
	input, err := os.Open(src)
	if err != nil {
		return Result{}, err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return Result{}, err
	}
	if info.Size() == 0 {
		return Result{}, errors.New("PDF 文件为空")
	}
	progress("正在读取 PDF…")
	// Only fonts are mounted. The source is supplied via a read-only handle.
	mounts := wazero.NewFSConfig()
	fontDir := "/usr/share/fonts"
	if runtime.GOOS == "windows" {
		fontDir = filepath.Join(os.Getenv("SystemRoot"), "Fonts")
	}
	if fonts, e := os.OpenRoot(fontDir); e == nil {
		defer fonts.Close()
		mounts = mounts.WithFSMount(fontTree{fonts.FS()}, "/")
	}
	config := wazero.NewRuntimeConfig().WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling).WithCompilationCache(pdfCode).WithMemoryLimitPages(8192).WithCloseOnContextDone(true)
	pool, err := webassembly.Init(webassembly.Config{Context: ctx, MaxTotal: 1, FSConfig: mounts, RuntimeConfig: config, Stdout: io.Discard, Stderr: io.Discard})
	if err != nil {
		return Result{}, fmt.Errorf("无法启动 PDF 转换组件：%w", err)
	}
	defer pool.Close()
	engine, err := pool.GetInstanceWithContext(ctx)
	if err != nil {
		return Result{}, err
	}
	defer engine.Close()
	doc, err := engine.OpenDocument(&requests.OpenDocument{FileReader: input, FileReaderSize: info.Size()})
	if err != nil {
		return Result{}, fmt.Errorf("无法打开 PDF，请检查文件是否损坏或需要密码。%w", err)
	}
	defer engine.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	count, err := engine.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return Result{}, err
	}
	if len(t.Ranges) > 1 {
		return Result{}, errors.New("转换时只需填写一组页码")
	}
	pages, err := ConversionPages(strings.Join(t.Ranges, ""), count.PageCount)
	if err != nil {
		return Result{}, err
	}
	if t.OutputName == "" {
		t.OutputName = strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
	}
	filename, err := t.ConversionName()
	if err != nil {
		return Result{}, err
	}
	folder := t.Action == PDFPNG && len(pages) > 1
	if folder {
		filename = strings.TrimSuffix(filename, ".png") + "-PNG"
	}
	dest := filepath.Join(filepath.Dir(src), filename)
	path, err := produce(ctx, dest, folder, func(staged string) error {
		var out pageOutput
		var err error
		switch t.Action {
		case PDFWord, PDFWordAI:
			out, err = newWord(staged)
		case PDFExcel, PDFExcelAI:
			out = newWorkbook(staged)
		case PDFPNG:
			if t.DPI == 0 {
				t.DPI = 150
			}
			if t.DPI != 96 && t.DPI != 150 && t.DPI != 300 {
				return errors.New("请选择 96、150 或 300 DPI")
			}
			out = &pngOutput{staged, folder, t.DPI}
		}
		if err != nil {
			return err
		}
		if t.Action.AIConversion() {
			out = &aiOutput{out, ctx, t.AI, t.TextOnly}
		}
		defer out.close()
		for i, n := range pages {
			if err := ctx.Err(); err != nil {
				return err
			}
			if t.Action.AIConversion() {
				progress(fmt.Sprintf("AI 识别第 %d 页 · %d / %d", n, i+1, len(pages)))
			} else {
				progress(fmt.Sprintf("正在转换 %d / %d 页", i+1, len(pages)))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: n - 1}}
			size, e := engine.GetPageSize(&requests.GetPageSize{Page: page})
			if e != nil {
				return e
			}
			if !(size.Width > 0 && size.Width <= 100000 && size.Height > 0 && size.Height <= 100000) {
				return fmt.Errorf("第 %d 页尺寸异常", n)
			}
			if e = out.writePage(&conversion{engine, page, size.Width, size.Height}, n); e != nil {
				return fmt.Errorf("第 %d 页转换失败：%w", n, e)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return out.save()
	})
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	return Result{Path: path}, err
}

type pageOutput interface {
	writePage(*conversion, int) error
	save() error
	close()
}

func (t Task) ConversionName() (string, error) {
	ext := map[Action]string{PDFWord: ".docx", PDFExcel: ".xlsx", PDFWordAI: ".docx", PDFExcelAI: ".xlsx", ImageWordAI: ".docx", ImageExcelAI: ".xlsx", PDFPNG: ".png"}[t.Action]
	name := strings.TrimSpace(t.OutputName)
	if strings.EqualFold(filepath.Ext(name), ext) {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	if _, err := validName(name); err != nil {
		return "", err
	}
	return name + ext, nil
}

// ConversionPages returns the original, one-based page numbers in output order.
func ConversionPages(value string, total int) ([]int, error) {
	groups, n, err := PageGroups(value, total)
	if err != nil {
		return nil, err
	}
	if len(groups) != 1 || n < 1 {
		return nil, errors.New("用逗号连接页码，例如 1-3,5")
	}
	if n > 10000 {
		return nil, errors.New("请分批转换，每次最多 10000 页")
	}
	pages := make([]int, 0, n)
	for _, part := range strings.Split(groups[0], ",") {
		a, b, rangeGiven := strings.Cut(part, "-")
		lo, _ := strconv.Atoi(a)
		hi := lo
		if rangeGiven {
			hi, _ = strconv.Atoi(b)
		}
		for i := 0; i <= hi-lo; i++ {
			pages = append(pages, lo+i)
		}
	}
	return pages, nil
}

func (c *conversion) render(w io.Writer, dpi int, crop *requests.RenderPageCrop) error {
	width, height := c.width, c.height
	if crop != nil {
		width, height = crop.Width, crop.Height
	}
	x, y := math.Ceil(width*float64(dpi)/72), math.Ceil(height*float64(dpi)/72)
	if !(x >= 1 && y >= 1 && x <= 20000 && y <= 20000 && x*y <= 32e6) {
		return errors.New("页面图像过大，请降低分辨率或缩小页面")
	}
	pic, err := c.engine.RenderPageInDPI(&requests.RenderPageInDPI{Page: c.page, DPI: dpi, Crop: crop, RenderFlags: enums.FPDF_RENDER_FLAG_ANNOT, RenderForm: true})
	if err != nil {
		return err
	}
	defer pic.Cleanup()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(w, pic.Result.RenderedImage)
}

type pngOutput struct {
	dest   string
	folder bool
	dpi    int
}

func (p *pngOutput) writePage(c *conversion, n int) error {
	dst := p.dest
	if p.folder {
		dst = filepath.Join(dst, fmt.Sprintf("第%04d页.png", n))
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	e := c.render(f, p.dpi, nil)
	return errors.Join(e, f.Close())
}
func (*pngOutput) save() error { return nil }
func (*pngOutput) close()      {}
