// Package office runs explicit file selections. It never watches directories.
package office

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Action int

const (
	Check Action = iota
	Print
	Summary
	Merge
	Split
	Compress
	Extract
	Delete
	PDFWord
	PDFExcel
	PDFPNG
	PDFWordAI
	PDFExcelAI
	ImageWordAI
	ImageExcelAI
	Count
)

func (a Action) ImageConversion() bool { return a == ImageWordAI || a == ImageExcelAI }
func (a Action) AIConversion() bool    { return a == PDFWordAI || a == PDFExcelAI || a.ImageConversion() }
func (a Action) NeedsAI() bool         { return a == Check || a == Summary || a.AIConversion() }

func (a Action) Filter() string {
	switch a {
	case Check, Summary:
		return "*.docx;*.txt;*.md"
	case Print:
		return "*.docx;*.xlsx;*.pptx"
	case Merge, Split, PDFWord, PDFExcel, PDFPNG, PDFWordAI, PDFExcelAI:
		return "*.pdf"
	case ImageWordAI, ImageExcelAI:
		return "*.png;*.jpg;*.jpeg;*.webp;*.bmp"
	case Extract:
		return "*.zip"
	default:
		return "*.*"
	}
}
func (a Action) Multiple() bool { return a == Merge || a == Compress || a == Delete }
func (a Action) Accepts(paths []string) bool {
	if a < 0 || a >= Count || len(paths) == 0 || len(paths) > 1 && !a.Multiple() || a == Merge && len(paths) < 2 {
		return false
	}
	for _, path := range paths {
		if filter := a.Filter(); filter != "*.*" && !strings.Contains(";"+filter+";", ";*"+strings.ToLower(filepath.Ext(path))+";") {
			return false
		}
	}
	return true
}

type Task struct {
	Ranges     []string
	OutputName string
	Action     Action
	Files      []string
	Span       int
	DPI        int
	TextOnly   bool
	AI         *Service
	Export     func(context.Context, string, string) error
	Recycle    func(context.Context, []string) error
}
type Result struct {
	Path, Message string
	Report        *Report
}
type Progress func(string)

func (t Task) Run(ctx context.Context, progress Progress) (res Result, err error) {
	if progress == nil {
		progress = func(string) {}
	}
	if !t.Action.Accepts(t.Files) {
		return res, errors.New("文件类型或数量不符合要求")
	}
	for _, path := range t.Files {
		if err = ctx.Err(); err != nil {
			return
		}
		info, e := os.Lstat(path)
		if e != nil {
			return res, e
		}
		if !info.Mode().IsRegular() && !(t.Action == Delete && info.IsDir()) {
			return res, fmt.Errorf("仅支持普通文件，不能选择文件夹或链接\n%s", path)
		}
	}
	path := t.Files[0]
	stem := strings.TrimSuffix(path, filepath.Ext(path))
	if stem == filepath.Dir(path)+string(os.PathSeparator) {
		stem = path
	}
	progress("正在处理…")
	switch t.Action {
	case Check, Summary:
		return t.processText(ctx, progress)
	case Delete:
		if t.Recycle == nil {
			return res, errors.New("回收站不可用")
		}
		if err = t.Recycle(ctx, t.Files); err == nil {
			res.Message = fmt.Sprintf("%d 项已移入回收站", len(t.Files))
		}
		return
	case Print:
		if t.Export == nil {
			return res, errors.New("无法调用 Microsoft Office")
		}
		res.Path, err = produce(ctx, stem+".pdf", false, func(dest string) error { return t.Export(ctx, path, dest) })
	case Compress:
		res.Path, err = produce(ctx, stem+".zip", false, func(dest string) error { return compress(ctx, t.Files, dest, progress) })
	case Extract:
		res.Path, err = produce(ctx, stem+"-解压", true, func(dest string) error { return extract(ctx, path, dest, progress) })
	case Merge, Split:
		return t.pdf(ctx, progress)
	case PDFWord, PDFExcel, PDFPNG, PDFWordAI, PDFExcelAI, ImageWordAI, ImageExcelAI:
		if t.Action.AIConversion() {
			if t.AI == nil {
				return res, errors.New("请先配置 AI 服务")
			}
			if err = t.AI.Validate(); err != nil {
				return res, err
			}
		}
		if t.Action.ImageConversion() {
			return t.convertImage(ctx, progress)
		}
		return t.convertPDF(ctx, progress)
	}
	return
}

const OutputFolder = "乌萨奇事务所"

func OutputDir(path string) string {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == OutputFolder {
		return dir
	}
	return filepath.Join(dir, OutputFolder)
}

// Finish in a private staging directory. Publish only a complete result, never
// replacing the original or a previous export.
func produce(ctx context.Context, name string, folder bool, build func(string) error) (string, error) {
	dir := OutputDir(name)
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("输出目录不可用，请检查乌萨奇事务所文件夹")
	}
	name = filepath.Join(dir, filepath.Base(name))
	tmp, err := os.MkdirTemp(dir, ".pet-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "output")
	ext := ""
	if folder {
		if err = os.Mkdir(staged, 0700); err != nil {
			return "", err
		}
	} else {
		ext = filepath.Ext(name)
		staged += ext
	}
	if err = build(staged); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		if err = ctx.Err(); err != nil {
			return "", err
		}
		dst := name
		if i > 1 {
			dst = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext)
		}
		if err = publish(staged, dst); os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		return dst, nil
	}
}

type reader struct {
	ctx context.Context
	io.Reader
}

func (r reader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.Reader.Read(p)
}

func compress(ctx context.Context, paths []string, dest string, progress Progress) error {
	f, e := os.Create(dest)
	if e != nil {
		return e
	}
	defer f.Close()
	z := zip.NewWriter(f)
	seen := map[string]bool{}
	for i, path := range paths {
		progress(fmt.Sprintf("正在打包 %d / %d", i+1, len(paths)))
		name := filepath.Base(path)
		if seen[strings.ToLower(name)] {
			return fmt.Errorf("压缩包中有同名文件 %s", name)
		}
		seen[strings.ToLower(name)] = true
		if e := func() error {
			in, e := os.Open(path)
			if e != nil {
				return e
			}
			defer in.Close()
			info, e := in.Stat()
			if e != nil {
				return e
			}
			h, e := zip.FileInfoHeader(info)
			if e != nil {
				return e
			}
			h.Method = zip.Deflate
			out, e := z.CreateHeader(h)
			if e != nil {
				return e
			}
			_, e = io.Copy(out, reader{ctx, in})
			return e
		}(); e != nil {
			return e
		}
	}
	if e = z.Close(); e != nil {
		return e
	}
	return f.Close()
}

func extract(ctx context.Context, path, dest string, progress Progress) error {
	z, e := zip.OpenReader(path)
	if e != nil {
		return e
	}
	defer z.Close()
	if len(z.File) > 10000 {
		return errors.New("ZIP 超过 10000 项")
	}
	root, e := os.OpenRoot(dest)
	if e != nil {
		return e
	}
	defer root.Close()
	remaining := int64(4 << 30)
	for i, item := range z.File {
		if e = ctx.Err(); e != nil {
			return e
		}
		name := strings.TrimSuffix(item.Name, "/")
		if !filepath.IsLocal(name) || strings.ContainsAny(name, "\\:") || strings.Contains("/"+name+"/", "/../") || item.Mode()&os.ModeSymlink != 0 {
			return errors.New("ZIP 中存在不安全的文件路径或链接")
		}
		if item.UncompressedSize64 > uint64(remaining) {
			return errors.New("解压后总大小超过 4 GiB")
		}
		remaining -= int64(item.UncompressedSize64)
		if i%10 == 0 {
			progress(fmt.Sprintf("正在解压 %d / %d", i+1, len(z.File)))
		}
		if item.FileInfo().IsDir() {
			if e = root.MkdirAll(name, 0700); e != nil {
				return e
			}
			continue
		}
		if e = root.MkdirAll(filepath.Dir(name), 0700); e != nil {
			return e
		}
		if e := func() error {
			in, e := item.Open()
			if e != nil {
				return e
			}
			defer in.Close()
			out, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			defer out.Close()
			if _, e = io.Copy(out, reader{ctx, in}); e != nil {
				return e
			}
			return out.Close()
		}(); e != nil {
			return e
		}
	}
	return nil
}
