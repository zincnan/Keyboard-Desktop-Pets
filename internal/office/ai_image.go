package office

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/klippa-app/go-pdfium/requests"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

func (t Task) convertImage(ctx context.Context, progress Progress) (Result, error) {
	if t.TextOnly {
		return Result{}, errors.New("图片转换需要支持图片输入的模型")
	}
	path := t.Files[0]
	if t.OutputName == "" {
		t.OutputName = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + "-AI"
	}
	name, err := t.ConversionName()
	if err != nil {
		return Result{}, err
	}
	dest, err := produce(ctx, filepath.Join(filepath.Dir(path), name), false, func(staged string) error {
		progress("正在读取图片…")
		img, err := readPicture(ctx, path)
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		var picture bytes.Buffer
		if err = png.Encode(&picture, img); err != nil {
			return err
		}
		// Keep text screenshots lossless. Compress large photos for the request
		// only, keeping the PNG available for local Word crops and Excel.
		upload := picture.Bytes()
		if len(upload) > 4<<20 {
			var photo bytes.Buffer
			if err = jpeg.Encode(&photo, img, &jpeg.Options{Quality: 90}); err != nil {
				return err
			}
			upload = photo.Bytes()
		}
		excel := t.Action == ImageExcelAI
		progress("AI 正在识别文字与版式…")
		plan, err := t.AI.recognize(ctx, imagePrompt, "请识别所附图片。", upload, nil, excel)
		if err != nil {
			return err
		}
		if !plan.hasText() {
			return errors.New("未识别到可编辑的文字或表格，请换用清晰的正面图片，或检查模型是否支持图片识别")
		}
		if excel {
			progress("正在生成 Excel 表格…")
			book := newWorkbook(staged)
			defer book.close()
			b := img.Bounds()
			dpi := max(96, int(math.Ceil(float64(max(b.Dx(), b.Dy()))*96/1100)))
			if err = book.layout("识别结果", "原图", plan, picture.Bytes(), dpi, b.Dx() > b.Dy()); err != nil {
				return err
			}
			return book.save()
		}
		progress("正在生成 Word 文档…")
		doc, err := newWord(staged)
		if err != nil {
			return err
		}
		defer doc.close()
		if err = doc.layout(imagePage{img}, plan); err != nil {
			return err
		}
		return doc.save()
	})
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	return Result{Path: dest}, err
}

func (p pageLayout) hasText() bool {
	for _, row := range p.Rows {
		for _, cell := range row.Cells {
			if strings.TrimSpace(cell.Text) != "" {
				return true
			}
		}
	}
	return false
}

// Re-encode only visible pixels for the model. Discard EXIF, comments and
// other metadata after applying the camera's orientation.
func readPicture(ctx context.Context, path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 32 << 20
	raw, err := io.ReadAll(io.LimitReader(reader{ctx, f}, limit+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > limit {
		return nil, errors.New("图片超过 32 MiB，请先缩小图片")
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || (kind != "png" && kind != "jpeg" && kind != "webp" && kind != "bmp") {
		return nil, errors.New("无法读取图片，请选择有效的 PNG、JPG、WebP 或 BMP 图片")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 48000000/cfg.Height {
		return nil, errors.New("图片尺寸异常或超过 4800 万像素，请先裁剪图片")
	}
	src, _, err := image.Decode(reader{ctx, bytes.NewReader(raw)})
	if err != nil {
		return nil, errors.New("图片解码失败，请检查文件是否完整")
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	const longest = 2400
	scale := min(1, float64(longest)/float64(max(cfg.Width, cfg.Height)))
	w, h := max(1, int(math.Round(float64(cfg.Width)*scale))), max(1, int(math.Round(float64(cfg.Height)*scale)))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	if kind == "jpeg" {
		dst = orientPicture(dst, jpegOrientation(raw))
	}
	return dst, nil
}

// Locate the orientation tag in the first EXIF directory, without following
// pointers to thumbnails or other private metadata.
func jpegOrientation(data []byte) int {
	if len(data) < 2 || data[0] != 0xff || data[1] != 0xd8 {
		return 1
	}
	for data = data[2:]; len(data) >= 4 && data[0] == 0xff; {
		marker := data[1]
		if marker == 0xda || marker == 0xd9 {
			break
		}
		size := int(binary.BigEndian.Uint16(data[2:4]))
		if size < 2 || size > len(data)-2 {
			break
		}
		block := data[4 : 2+size]
		data = data[2+size:]
		if marker != 0xe1 || len(block) < 14 || string(block[:6]) != "Exif\x00\x00" {
			continue
		}
		header := block[6:]
		var order binary.ByteOrder
		switch string(header[:4]) {
		case "II\x2a\x00":
			order = binary.LittleEndian
		case "MM\x00\x2a":
			order = binary.BigEndian
		default:
			continue
		}
		off := order.Uint32(header[4:])
		if off > uint32(len(header)-2) {
			continue
		}
		entries := header[off:]
		count := int(order.Uint16(entries))
		entries = entries[2:]
		for i := 0; i < count && len(entries) >= 12; i++ {
			if order.Uint16(entries) == 0x112 && order.Uint16(entries[2:]) == 3 && order.Uint32(entries[4:]) == 1 {
				return int(order.Uint16(entries[8:]))
			}
			entries = entries[12:]
		}
	}
	return 1
}

func orientPicture(src *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if orientation >= 5 {
		w, h = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx, sy := x, y
			if orientation == 2 || orientation == 3 || orientation == 6 || orientation == 7 {
				sx = w - 1 - x
			}
			if orientation == 3 || orientation == 4 || orientation == 7 || orientation == 8 {
				sy = h - 1 - y
			}
			if orientation >= 5 {
				sx, sy = sy, sx
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}

type imagePage struct{ img *image.RGBA }

func (p imagePage) dimensions() (float64, float64) {
	// Preserve the image aspect ratio even when the paper has a different one.
	w, h := float64(p.img.Bounds().Dx()), float64(p.img.Bounds().Dy())
	pw, ph := p.paperSize()
	scale := min(pw/w, ph/h)
	return w * scale, h * scale
}
func (p imagePage) paperSize() (float64, float64) {
	// A screenshot has no reliable physical page size. Use a portrait or
	// landscape page with enough space for editable content.
	if p.img.Bounds().Dx() > p.img.Bounds().Dy() {
		return 842, 595
	}
	return 595, 842
}
func (p imagePage) illustrations() ([]requests.RenderPageCrop, error) { return nil, nil }
func (p imagePage) render(w io.Writer, _ int, crop *requests.RenderPageCrop) error {
	b := p.img.Bounds()
	if crop != nil {
		pw, ph := p.dimensions()
		x, y := float64(b.Dx())/pw, float64(b.Dy())/ph
		b = b.Intersect(image.Rect(int(crop.X*x), int(crop.Y*y), int(math.Ceil((crop.X+crop.Width)*x)), int(math.Ceil((crop.Y+crop.Height)*y))))
		if b.Empty() {
			return errors.New("插图位置超出图片范围")
		}
	}
	return png.Encode(w, p.img.SubImage(b))
}
