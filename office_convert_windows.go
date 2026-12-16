package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"desktop-pet/internal/office"
)

func (a *application) convertDialog(task *office.Task) bool {
	path := task.Files[0]
	ai := task.Action.AIConversion()
	isPNG := task.Action == office.PDFPNG
	bottom := uint16(145)
	if ai {
		bottom += 48
	}
	if isPNG {
		bottom += 27
	}
	f := newForm(officeLabels[a.preferences.Language].actions[task.Action], panelWidth, bottom+31)
	f.line(30, gutter, 6, innerWidth, compactName(filepath.Base(path), 48))
	hint := map[office.Action]string{
		office.PDFWordAI:  "按原页尺寸重建可编辑的标题、段落和表格。请核对识别结果。",
		office.PDFExcelAI: "每页一个可编辑工作表，另附原页供核对。请复核金额与编号。",
		office.PDFWord:    "文字可编辑，扫描页保留为图片。复杂版式可能需要调整。",
		office.PDFExcel:   "每页一个工作表，按文字位置分列。扫描件请先识别文字。",
		office.PDFPNG:     "每页一张 PNG 图片。多页会存入同一个文件夹，按原页码命名。",
	}[task.Action]
	f.line(0xffff, gutter, 25, innerWidth, hint)
	f.field(14, 49, "转换页码", "", 0)
	f.line(32, fieldX, 69, fieldWidth, "")
	modes := map[uintptr]string{11: "96 DPI · 小图", 12: "150 DPI · 标准", 13: "300 DPI · 高清"}
	if isPNG {
		f.line(0xffff, gutter, 91, 52, "清晰度")
		for i := uintptr(11); i <= 13; i++ {
			f.button(uint16(i), fieldX+uint16(i-11)*101, 91, 95, modes[i])
		}
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if ai {
		name += "-AI"
		modes = map[uintptr]string{17: "图文识别 · 推荐", 18: "仅文字"}
		f.line(0xffff, gutter, 91, 52, "识别方式")
		f.button(17, fieldX, 91, 146, modes[17])
		f.button(18, 220, 91, 146, modes[18])
		f.line(34, fieldX, 111, fieldWidth, "")
	}
	choose := func(id uintptr) {
		task.TextOnly = id == 18
		f.selectMode(id, modes)
		tip := "需要支持图片的模型。按页发送图片和文字，支持扫描件。"
		if task.TextOnly {
			tip = "仅发送文字和坐标，适合纯文本模型。扫描件请选择图文识别。"
		}
		f.set(34, tip)
	}
	f.field(16, bottom-54, "输出名称", name, 0)
	f.line(0xffff, gutter, bottom-31, 52, "保存位置")
	f.line(0xffff, fieldX, bottom-31, fieldWidth, compactName(office.OutputDir(path), 42))
	f.line(33, gutter, bottom, 198, "")
	f.footer(bottom, "开始转换", a.text().cancel)
	count := 0
	validate := func() bool {
		task.OutputName = strings.TrimSpace(f.get(16))
		pages := strings.TrimSpace(f.get(14))
		task.Ranges = []string{pages}
		var err error
		var status string
		if count > 0 {
			var nums []int
			nums, err = office.ConversionPages(pages, count)
			if err == nil {
				status = fmt.Sprintf("已选 %d 页", len(nums))
			}
		}
		if err == nil {
			_, err = task.ConversionName()
		}
		if err != nil {
			f.set(32, err.Error())
		} else {
			f.set(32, "留空转换全部页面。输入 1,3-5 可转换第 1、3、4、5 页。")
		}
		f.set(33, status)
		f.enable(1, err == nil)
		return err == nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan int, 1)
	f.init = func() {
		f.cue(14, "全部页面")
		if ai {
			choose(17)
		}
		if isPNG {
			task.DPI = 150
			f.selectMode(12, modes)
		}
		validate()
		// Page count is advisory. A PDF rejected by pdfcpu can still be
		// understood by PDFium, which validates the selection before output.
		go func() { n, _ := office.PageCount(ctx, path); ready <- n }()
	}
	f.tick = func() {
		select {
		case count = <-ready:
			if count > 0 {
				f.set(30, fmt.Sprintf("共 %d 页    ·    %s", count, compactName(filepath.Base(path), 48)))
				validate()
			}
		default:
		}
	}
	f.command = func(id, event uintptr) bool {
		switch id {
		case 17, 18:
			choose(id)
		case 11, 12, 13:
			task.DPI = [...]int{96, 150, 300}[id-11]
			f.selectMode(id, modes)
		case 14, 16:
			if event == 0x300 {
				validate()
			}
		case 1:
			return !validate()
		}
		return true
	}
	return f.show(a)
}

// A single picture needs neither a PDF page range nor a text-only mode.
func (a *application) imageDialog(task *office.Task) bool {
	path := task.Files[0]
	name := filepath.Base(path)
	f := newForm(officeLabels[a.preferences.Language].actions[task.Action], panelWidth, 148)
	f.line(30, gutter, 6, innerWidth, compactName(name, 48))
	hint := "识别标题、段落和表格，生成可编辑的 Word 文档。"
	if task.Action == office.ImageExcelAI {
		hint = "识别行列和表头，生成可编辑的 Excel 表格，另附原图供核对。"
	}
	f.line(0xffff, gutter, 25, innerWidth, hint)
	f.field(16, 51, "输出名称", strings.TrimSuffix(name, filepath.Ext(name))+"-AI", 0)
	f.line(0xffff, gutter, 74, 52, "保存位置")
	f.line(0xffff, fieldX, 74, fieldWidth, compactName(office.OutputDir(path), 42))
	f.line(32, gutter, 94, innerWidth, "")
	f.footer(117, "下一步", a.text().cancel)
	validate := func() bool {
		task.OutputName = strings.TrimSpace(f.get(16))
		_, err := task.ConversionName()
		hint := "需要支持图片的模型。下一步确认发送图片。"
		if err != nil {
			hint = err.Error()
		}
		f.set(32, hint)
		f.enable(1, err == nil)
		return err == nil
	}
	f.init = func() { validate() }
	f.command = func(id, event uintptr) bool {
		if id == 16 && event == 0x300 {
			validate()
		}
		if id == 1 {
			return !validate()
		}
		return true
	}
	return f.show(a)
}
