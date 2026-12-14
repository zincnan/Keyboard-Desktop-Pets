package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unsafe"

	"desktop-pet/internal/office"
)

type pdfRow struct {
	path, selection string
	pages           int
	err             error
}

func (f *form) addRow(id uintptr, s string) {
	sendDlgItem.Call(f.hwnd, id, 0x180, 0, uintptr(unsafe.Pointer(wide(s))))
}

// Keep both ends so similarly named exports can be distinguished without
// making the list wider than the dialog. Never shorten the actual path.
func compactName(name string, limit int) string {
	r := []rune(name)
	if len(r) <= limit {
		return name
	}
	tail := min(11, limit/3)
	return string(r[:limit-tail-1]) + "…" + string(r[len(r)-tail:])
}

func (f *form) fileRow(id uintptr, name, caption string) {
	if f.theme == nil {
		f.addRow(id, caption+"    "+compactName(name, 25))
		return
	}
	f.addRow(id, compactName(name, 44)+"\t"+caption)
}

func pageLabel(selection string) string {
	return "第 " + strings.NewReplacer(",", "、", "-", "–").Replace(selection) + " 页"
}

func (a *application) choosePages(row pdfRow, index int) (string, bool) {
	f := newForm("选择合并页面", 310, 126)
	f.line(0xffff, 12, 8, 286, fmt.Sprintf("第 %d 份  ·  共 %d 页     %s", index+1, row.pages, compactName(filepath.Base(row.path), 28)))
	f.line(0xffff, 12, 32, 48, "保留页面")
	f.edit(16, 64, 32, 234, rowH, row.selection, 0x80)
	help := "留空合并整份。输入 1-3,5 可只合并第 1、2、3、5 页。"
	if row.pages < 5 {
		help = "留空合并整份。只需要第 1 页时，输入 1。"
	}
	f.line(30, 12, 53, 286, help)
	f.line(31, 12, 70, 286, "")
	f.button(18, 12, 95, buttonW, "使用全部")
	f.footer(95, "确定", a.text().cancel)
	value := ""
	validate := func() bool {
		input := strings.TrimSpace(f.get(16))
		groups, n, e := office.PageGroups(input, row.pages)
		if e != nil || len(groups) != 1 {
			f.set(31, fmt.Sprintf("请输入 1 到 %d 之间的页码，按从小到大排列，不要重复。", row.pages))
			f.enable(1, false)
			return false
		}
		value = groups[0]
		if n == row.pages {
			value = ""
		}
		f.set(31, fmt.Sprintf("此文件将合并 %d 页，共 %d 页。", n, row.pages))
		f.enable(1, true)
		return true
	}
	f.init = func() { f.cue(16, "全部页面"); validate() }
	f.command = func(id, event uintptr) bool {
		switch id {
		case 16:
			if event == 0x300 {
				validate()
			}
		case 18:
			f.set(16, "")
			validate()
		case 1:
			return !validate()
		}
		return true
	}
	ok := f.show(a)
	return value, ok
}

func (a *application) mergePDF(task *office.Task) bool {
	f := newForm("PDF 合并", panelWidth, 206)
	for i, b := range []struct {
		id    uint16
		label string
	}{{11, "添加 PDF"}, {16, "选择页面"}, {14, "↑ 上移"}, {15, "↓ 下移"}, {12, "移除"}, {13, "清空"}} {
		f.button(b.id, gutter+uint16(i)*60, 12, 54, b.label)
	}
	f.line(30, gutter, 35, innerWidth, "")
	f.add(0x83, 10, gutter, 55, innerWidth, 63, 0x210101, 0x200, "")
	f.field(17, 126, "输出名称", "合并文档.pdf", 0)
	f.line(0xffff, gutter, 148, 52, "保存位置")
	f.line(31, fieldX, 148, fieldWidth, "")
	f.line(32, gutter, 175, 198, "")
	f.footer(175, "开始合并", a.text().cancel)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type info struct {
		path string
		n    int
		err  error
	}
	ready := make(chan info, 8)
	var rows []pdfRow
	current := -1
	loading := false
	selectionChanged := func() {
		hint := "按列表顺序合并，默认使用每份 PDF 的全部页面。"
		if current >= 0 && rows[current].err != nil {
			hint = "文件读取失败，请确认 PDF 未损坏或加密，再重新添加。"
		}
		f.set(30, hint)
		f.enable(12, current >= 0)
		f.enable(13, len(rows) > 0)
		f.enable(14, current > 0)
		f.enable(15, current >= 0 && current+1 < len(rows))
		f.enable(16, current >= 0 && rows[current].pages > 1)
	}
	refresh := func() {
		loading = true
		defer func() { loading = false }()
		valid := len(rows) >= 2
		total := 0
		var issue string
		top := f.send(10, 0x18e, 0, 0)
		f.send(10, 0x000b, 0, 0)
		f.send(10, 0x184, 0, 0)
		for i, r := range rows {
			caption := "正在读取…"
			if r.err != nil {
				caption = "读取失败"
				valid = false
				issue = "请移除读取失败的文件"
			} else if r.pages > 0 {
				caption = fmt.Sprintf("全部 %d 页", r.pages)
				if r.selection != "" {
					caption = pageLabel(r.selection)
				}
				groups, n, err := office.PageGroups(r.selection, r.pages)
				if err != nil || len(groups) != 1 {
					valid = false
					issue = fmt.Sprintf("第 %d 个文件的页码范围无效", i+1)
					caption = "请重新选择页面"
				} else {
					total += n
				}
			} else {
				valid = false
			}
			f.fileRow(10, fmt.Sprintf("%02d    %s", i+1, filepath.Base(r.path)), caption)
		}
		if current >= 0 {
			f.send(10, 0x197, uintptr(max(0, top)), 0)
			f.send(10, 0x186, uintptr(current), 0)
		} else {
			f.addRow(10, "拖入 PDF，或点击「添加 PDF」选择文件")
		}
		selectionChanged()
		f.send(10, 0x000b, 1, 0)
		list, _, _ := getDlgItem.Call(f.hwnd, 10)
		invalidate.Call(list, 0, 1)
		if len(rows) > 0 {
			f.set(31, compactName(office.OutputDir(rows[0].path), 42))
		} else {
			f.set(31, "首份 PDF 所在目录下的「乌萨奇事务所」")
		}
		if _, err := office.PDFName(f.get(17)); err != nil {
			issue = err.Error()
			valid = false
		}
		if issue == "" {
			issue = fmt.Sprintf("共 %d 个文件，已选 %d 页", len(rows), total)
		}
		if len(rows) < 2 {
			issue = "请至少添加两份 PDF 文件"
		}
		f.set(32, issue)
		f.enable(1, valid)

	}
	add := func(paths []string) {
		var pending []string
		for _, path := range paths {
			if !office.Split.Accepts([]string{path}) {
				continue
			}
			rows = append(rows, pdfRow{path: path})
			pending = append(pending, path)
		}
		if len(pending) > 0 {
			current = len(rows) - len(pending)
		}
		refresh()
		if len(pending) == 0 && len(paths) > 0 {
			f.set(32, "请选择 PDF 文件")
		}
		go func() {
			for _, path := range pending {
				n, e := office.PageCount(ctx, path)
				select {
				case ready <- info{path, n, e}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	f.drop = add
	f.init = func() { add(task.Files) }
	f.tick = func() {
		changed := false
		for {
			select {
			case data := <-ready:
				for i := range rows {
					if rows[i].path == data.path {
						rows[i].pages = data.n
						rows[i].err = data.err
						changed = true
					}
				}
			default:
				if changed {
					refresh()
				}
				return
			}
		}
	}
	f.command = func(id, event uintptr) bool {
		if loading {
			return true
		}
		switch id {
		case 10:
			if event == 1 {
				n := f.send(10, 0x188, 0, 0)
				if n >= 0 && n < len(rows) {
					current = n
					selectionChanged()
				}
			}
			if event != 2 {
				return true
			}
			if len(rows) == 0 {
				return f.command(11, 0)
			}
			fallthrough
		case 16:
			if current >= 0 && rows[current].pages > 1 {
				if value, ok := a.choosePages(rows[current], current); ok {
					rows[current].selection = value
					refresh()
				}
			}
		case 11:
			paths, e := a.pick(f.hwnd, office.Merge)
			if e != nil {
				f.set(32, e.Error())
			} else if len(paths) > 0 {
				add(paths)
			}
		case 12:
			if current >= 0 {
				rows = append(rows[:current], rows[current+1:]...)
				current = min(current, len(rows)-1)
				refresh()
			}
		case 13:
			rows = nil
			current = -1
			refresh()
		case 14, 15:
			next := current - 1
			if id == 15 {
				next = current + 1
			}
			if current >= 0 && next >= 0 && next < len(rows) {
				rows[current], rows[next] = rows[next], rows[current]
				current = next
				refresh()
			}
		case 17:
			if event == 0x300 {
				refresh()
			}
		case 1:
			if _, err := office.PDFName(f.get(17)); len(rows) < 2 || err != nil {
				return true
			}
			task.Files = nil
			task.Ranges = nil
			task.OutputName = f.get(17)
			for _, r := range rows {
				g, _, e := office.PageGroups(r.selection, r.pages)
				if r.pages < 1 || e != nil || len(g) != 1 {
					return true
				}
				task.Files = append(task.Files, r.path)
				task.Ranges = append(task.Ranges, r.selection)
			}
			return false
		}
		return true
	}
	return f.show(a)
}

func (a *application) splitPDF(task *office.Task) bool {
	path := task.Files[0]
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	f := newForm("PDF 拆分与提取", panelWidth, 254)
	f.line(30, gutter, 6, innerWidth, "正在读取 PDF…")
	modes := map[uintptr]string{11: "按页数拆分", 12: "按范围拆分", 13: "提取指定页"}
	for i := uintptr(11); i <= 13; i++ {
		f.button(uint16(i), gutter+uint16(i-11)*120, 28, 114, modes[i])
	}
	f.line(31, gutter, 55, 52, "")
	f.edit(14, fieldX, 55, fieldWidth, rowH, "1", 0x80)
	f.line(32, fieldX, 75, fieldWidth, "")
	f.line(33, gutter, 94, innerWidth, "输出预览")
	f.add(0x83, 15, gutter, 114, innerWidth, 56, 0x210100, 0x200, "")
	f.field(16, 178, "输出名称", base+"-拆分", 0)
	f.line(0xffff, gutter, 200, 52, "保存位置")
	f.line(34, fieldX, 200, fieldWidth, compactName(office.OutputDir(path), 42))
	f.footer(223, "开始拆分", a.text().cancel)
	var count int
	var mode uintptr
	examples := map[uintptr]string{11: "1"}
	refresh := func() bool {
		if count == 0 {
			return false
		}
		f.enable(1, false)
		input := strings.TrimSpace(f.get(14))
		name, e := office.PDFName(f.get(16))
		f.send(15, 0x184, 0, 0)
		if e != nil {
			f.set(33, e.Error())
			return false
		}
		task.OutputName = name
		task.Ranges = nil
		task.Span = 0
		var n int
		var preview []string
		if mode == 11 {
			span, e := strconv.Atoi(input)
			if e != nil || span < 1 || span > count {
				f.set(33, fmt.Sprintf("每份页数必须在 1 至 %d 之间", count))
				return false
			}
			task.Span = span
			n = (count + span - 1) / span
			for i := 0; i < min(n, 200); i++ {
				lo, hi := i*span+1, min(count, (i+1)*span)
				label := fmt.Sprintf("第 %d 页", lo)
				if lo != hi {
					label = fmt.Sprintf("第 %d–%d 页", lo, hi)
				}
				preview = append(preview, label)
			}
		} else {
			groups, _, err := office.PageGroups(input, count)
			if err != nil {
				f.set(33, err.Error())
				return false
			}
			if input == "" || mode == 13 && len(groups) != 1 {
				f.set(33, "请按示例填写有效的页码范围")
				return false
			}
			task.Ranges = groups
			n = len(groups)
			for _, group := range groups {
				preview = append(preview, pageLabel(group))
			}
		}
		f.set(33, fmt.Sprintf("输出预览    ·    共 %d 份 PDF", n))
		for i, p := range preview {
			filename := name + ".pdf"
			if mode == 11 {
				filename = fmt.Sprintf("第 %d 份", i+1)
			} else if n > 1 {
				filename = fmt.Sprintf("%s_%03d.pdf", name, i+1)
			}
			f.fileRow(15, filename, p)
		}
		if n > len(preview) {
			f.addRow(15, "  … 预览仅显示前 200 份")
		}
		f.enable(1, true)
		return true
	}
	activate := func(id uintptr) {
		if mode != 0 {
			examples[mode] = f.get(14)
		}
		mode = id
		f.selectMode(mode, modes)
		f.set(1, "开始拆分")
		switch mode {
		case 11:
			f.set(31, "每份页数")
			f.set(32, "输入 2，每两页生成一份 PDF，不足两页的单独保存。")
		case 12:
			f.set(31, "页码分组")
			f.set(32, "用分号分成多份，例如 1-3;4,6;7-9 会生成三份 PDF。")
		case 13:
			f.set(31, "提取页码")
			f.set(32, "输入 1,3-5,8，将这五页保存到同一份 PDF。")
			f.set(1, "开始提取")
		}
		f.set(14, examples[mode])
		refresh()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan pdfRow, 1)
	f.init = func() {
		activate(11)
		f.enable(1, false)
		go func() { n, e := office.PageCount(ctx, path); ready <- pdfRow{pages: n, err: e} }()
	}
	f.tick = func() {
		select {
		case data := <-ready:
			if data.err != nil {
				f.set(30, "无法打开 "+filepath.Base(path))
				f.set(32, data.err.Error())
				return
			}
			count = data.pages
			f.set(30, fmt.Sprintf("共 %d 页    ·    %s", count, compactName(filepath.Base(path), 48)))
			refresh()
		default:
		}
	}
	f.command = func(id, event uintptr) bool {
		switch id {
		case 11, 12, 13:
			activate(id)
		case 14, 16:
			if event == 0x300 {
				refresh()
			}
		case 1:
			return !refresh()
		}
		return true
	}
	return f.show(a)
}
