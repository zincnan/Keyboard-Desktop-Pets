package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"desktop-pet/internal/office"
)

// Suppress duplicate drops. Require an explicit choice for a parent and
// its contents, so removing a child from the list cannot be misleading.
func recycleSelection(current, extra []string) ([]string, error) {
	paths := append([]string(nil), current...)
	seen := make(map[string]bool)
	for _, p := range current {
		seen[strings.ToLower(p)] = true
	}
	for _, p := range extra {
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		paths = append(paths, p)
	}
	for _, path := range paths {
		for p := filepath.Dir(path); p != filepath.Dir(p); p = filepath.Dir(p) {
			if seen[strings.ToLower(p)] {
				return nil, fmt.Errorf("请勿同时选择文件夹和里面的项目。\n%s\n%s", p, path)
			}
		}
	}
	return paths, nil
}

func (a *application) selectRecycle(initial []string) ([]string, *office.RecyclePlan, bool) {
	t := officeLabels[a.preferences.Language]
	f := newForm(t.actions[office.Delete], panelWidth, 221)
	f.primary = 15
	for i, label := range []string{"添加文件", t.addFolder, "移除", "清空"} {
		f.button(uint16(i+11), gutter+uint16(i)*90, 12, 84, label)
	}
	f.line(30, gutter, 35, innerWidth, "")
	f.add(0x83, 10, gutter, 55, innerWidth, 65, 0x210101, 0x200, "")
	f.edit(31, gutter, 126, innerWidth, 35, "", 0x844)
	f.line(32, gutter, 165, innerWidth, "文件夹中的内容也会移入回收站。无法回收时停止。")
	// Cancel remains the default. Only the explicit recycle button starts a job.
	f.add(0x80, 2, 294, 190, buttonW, rowH, 0x10001, 0, a.text().cancel)
	f.add(0x80, 15, 188, 190, 100, rowH, 0x10000, 0, t.recycle)
	var paths []string
	var plan *office.RecyclePlan
	selected := func() int { return f.send(10, 0x188, 0, 0) }
	detail := func() {
		i := selected()
		valid := i >= 0 && i < len(paths)
		f.enable(13, valid)
		if valid {
			f.set(31, paths[i])
		} else {
			f.set(31, "")
		}
	}
	refresh := func(index int) {
		f.send(10, 0x184, 0, 0)
		folders := 0
		for _, p := range paths {
			kind := "文件"
			if plan.IsFolder(p) {
				kind = "文件夹"
				folders++
			}
			f.fileRow(10, filepath.Base(p), kind)
		}
		if len(paths) == 0 {
			f.set(30, "添加文件或文件夹，也可以直接拖到这里。")
		} else {
			f.set(30, fmt.Sprintf("准备移入回收站    ·    %d 个文件，%d 个文件夹", len(paths)-folders, folders))
			f.send(10, 0x186, uintptr(min(index, len(paths)-1)), 0)
		}
		f.enable(14, len(paths) > 0)
		f.enable(15, len(paths) > 0)
		detail()
	}
	add := func(extra []string) {
		next, err := recycleSelection(paths, extra)
		if err != nil {
			a.alert(err.Error())
			return
		}
		if len(next) == len(paths) {
			return
		}
		update, err := office.PrepareRecycle(next)
		if err != nil {
			a.alert(err.Error())
			return
		}
		paths, plan = next, update
		refresh(len(paths) - 1)
	}
	f.init = func() { refresh(0); add(initial) }
	f.drop = add
	f.command = func(id, event uintptr) bool {
		switch id {
		case 10:
			if event == 1 {
				detail()
			}
		case 11:
			files, e := a.pick(f.hwnd, office.Delete)
			if e != nil {
				a.alert(e.Error())
			} else {
				add(files)
			}
		case 12:
			folder, e := office.PickFolder(f.hwnd, t.addFolder)
			if e != nil {
				a.alert(e.Error())
			} else if folder != "" {
				add([]string{folder})
			}
		case 13:
			i := selected()
			if i >= 0 && i < len(paths) {
				paths = append(paths[:i], paths[i+1:]...)
				refresh(i)
			}
		case 14:
			paths, plan = nil, nil
			refresh(0)
		case 15:
			if len(paths) > 0 && plan != nil {
				endDialog.Call(f.hwnd, 1)
			}
		}
		return true
	}
	ok := f.show(a)
	return paths, plan, ok && len(paths) > 0 && plan != nil
}
