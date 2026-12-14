package office

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func pdfConfig() *model.Configuration {
	c := model.NewStatelessConfiguration()
	c.Offline = true
	return c
}
func PageCount(ctx context.Context, path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := api.PageCount(ctx, f, pdfConfig())
	if err != nil {
		return 0, fmt.Errorf("无法读取 %s 的页数，请检查文件是否损坏或加密。%w", filepath.Base(path), err)
	}
	if n < 1 {
		return 0, errors.New("PDF 没有可用页面")
	}
	return n, nil
}

// A comma joins pages in one output, a semicolon starts the next output.
func PageGroups(input string, total int) ([]string, int, error) {
	normalized := strings.NewReplacer("，", ",", "；", ";", "–", "-", "—", "-", " ", "", "\n", ";", "\r", "").Replace(strings.TrimSpace(input))
	if normalized == "" {
		return []string{fmt.Sprintf("1-%d", total)}, total, nil
	}
	groups := strings.Split(normalized, ";")
	if len(groups) > 500 {
		return nil, 0, errors.New("自定义拆分每次最多 500 份")
	}
	count := 0
	for i, group := range groups {
		last := 0
		fields := strings.Split(group, ",")
		for k, field := range fields {
			lo, hi, matched := strings.Cut(field, "-")
			if !matched {
				hi = lo
			}
			a, e1 := strconv.Atoi(lo)
			b, e2 := strconv.Atoi(hi)
			if e1 != nil || e2 != nil || a < 1 || b < a || b > total {
				return nil, 0, fmt.Errorf("第 %d 组页码无效，请填写 1 到 %d 之间的页码", i+1, total)
			}
			if a <= last {
				return nil, 0, fmt.Errorf("第 %d 组有重复或倒序的页码", i+1)
			}
			last = b
			count += b - a + 1
			fields[k] = strconv.Itoa(a)
			if a != b {
				fields[k] += "-" + strconv.Itoa(b)
			}
		}
		groups[i] = strings.Join(fields, ",")
	}
	return groups, count, nil
}
func PDFName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if strings.EqualFold(filepath.Ext(name), ".pdf") {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	return validName(name)
}
func validName(name string) (string, error) {
	if name == "" || strings.HasSuffix(name, ".") || strings.ContainsAny(name, "/\\:*?\"<>|\r\n") || !filepath.IsLocal(name+".pdf") {
		return "", errors.New("请输入有效的输出名称，不要包含路径")
	}
	return name, nil
}

func trimPages(ctx context.Context, path, dst, selection string) error {
	in, e := os.Open(path)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.Create(dst)
	if e != nil {
		return e
	}
	defer out.Close()
	if e = api.Trim(ctx, in, out, strings.Split(selection, ","), pdfConfig()); e != nil {
		return e
	}
	if n, e := out.Seek(0, 1); e != nil || n == 0 {
		return errors.New("没有提取到所选页面，请检查页码")
	}
	return out.Close()
}

func (t Task) pdf(ctx context.Context, progress Progress) (Result, error) {
	first := t.Files[0]
	name := t.OutputName
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(first), filepath.Ext(first))
		if t.Action == Merge {
			name += "-合并"
		} else {
			name += "-拆分"
		}
	}
	stem, err := PDFName(name)
	if err != nil {
		return Result{}, err
	}
	dest := filepath.Join(filepath.Dir(first), stem)
	if t.Action == Merge {
		path, err := produce(ctx, dest+".pdf", false, func(dst string) error {
			files := append([]string(nil), t.Files...)
			for i, file := range t.Files {
				if i >= len(t.Ranges) || t.Ranges[i] == "" {
					continue
				}
				n, e := PageCount(ctx, file)
				if e != nil {
					return e
				}
				groups, _, e := PageGroups(t.Ranges[i], n)
				if e != nil {
					return e
				}
				if len(groups) != 1 {
					return errors.New("合并时每个文件只能指定一组页码")
				}
				progress(fmt.Sprintf("提取页面 %d / %d", i+1, len(files)))
				files[i] = filepath.Join(filepath.Dir(dst), fmt.Sprintf("input-%d.pdf", i))
				if e = trimPages(ctx, file, files[i], groups[0]); e != nil {
					return e
				}
			}
			progress(fmt.Sprintf("正在合并 %d 份 PDF", len(files)))
			out, e := os.Create(dst)
			if e != nil {
				return e
			}
			defer out.Close()
			if e = api.Merge(ctx, "", files, out, pdfConfig(), false); e != nil {
				return e
			}
			return out.Close()
		})
		return Result{Path: path}, err
	}
	if t.Span > 0 {
		path, e := produce(ctx, dest, true, func(dir string) error {
			f, e := os.Open(first)
			if e != nil {
				return e
			}
			defer f.Close()
			return api.Split(ctx, f, dir, stem+".pdf", t.Span, pdfConfig())
		})
		return Result{Path: path}, e
	}
	if len(t.Ranges) == 0 {
		return Result{}, errors.New("请指定每份页数或页码范围")
	}
	n, e := PageCount(ctx, first)
	if e != nil {
		return Result{}, e
	}
	groups, _, e := PageGroups(strings.Join(t.Ranges, ";"), n)
	if e != nil {
		return Result{}, e
	}
	if len(groups) == 1 {
		path, e := produce(ctx, dest+".pdf", false, func(dst string) error { return trimPages(ctx, first, dst, groups[0]) })
		return Result{Path: path}, e
	}
	path, e := produce(ctx, dest, true, func(dir string) error {
		for i, selection := range groups {
			progress(fmt.Sprintf("拆分中 %d / %d", i+1, len(groups)))
			dst := filepath.Join(dir, fmt.Sprintf("%s_%03d.pdf", stem, i+1))
			if e := trimPages(ctx, first, dst, selection); e != nil {
				return e
			}
		}
		return nil
	})
	return Result{Path: path}, e
}
