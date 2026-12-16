package main

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Use the selected menu palette for all office dialogs. System and high
// contrast modes leave all painting to Windows.
type formTheme struct {
	palette                                             menuPalette
	paper, field, action, muted, fill, border, disabled uintptr
	fieldRGB                                            uint32
	active                                              map[uintptr]bool
}

func (f *form) style(style menuStyle) {
	if style == styleSystem || highContrast() {
		return
	}
	p := warmMenu
	field := uint32(0xfffdf9)
	edge, disabled := uint32(0xe4cdbd), uint32(0xf2e8dd)
	if style == styleDark {
		p = darkMenu
		field = 0x36343d
		edge, disabled = 0x675763, 0x39343a
	}
	brush := func(c uint32) uintptr { h, _, _ := createSolidBrush.Call(colorRef(c)); return h }
	f.theme = &formTheme{palette: p, paper: brush(p.background), field: brush(field), action: brush(p.accent), muted: brush(p.highlight), fill: brush(p.secondary), fieldRGB: field, border: brush(edge), disabled: brush(disabled)}
	for _, i := range f.lists {
		putDialogDword(f.data, i+2, 0)
		f.data[i] |= 0x50
	} // LBS_OWNERDRAWFIXED | LBS_HASSTRINGS
	for _, i := range f.edits {
		putDialogDword(f.data, i+2, 0)
	}
	for _, i := range f.buttons {
		putDialogDword(f.data, i, 0x5001000b) // BS_OWNERDRAW
	}
}
func (t *formTheme) close() {
	if t == nil {
		return
	}
	for _, h := range []uintptr{t.paper, t.field, t.action, t.muted, t.fill, t.border, t.disabled} {
		deleteObject.Call(h)
	}
}
func (t *formTheme) control(msg uint32, dc, h uintptr) uintptr {
	rgb, brush := t.palette.background, t.paper
	id, _, _ := user32.NewProc("GetDlgCtrlID").Call(h)
	text := t.palette.text
	if id >= 30 && id <= 39 {
		text = t.palette.secondary
	}
	if msg == 0x133 || msg == 0x134 || msg == 0x138 && id >= 10 && id < 20 {
		rgb, brush = t.fieldRGB, t.field
	}
	setTextColor.Call(dc, colorRef(text))
	gdi32.NewProc("SetBkColor").Call(dc, colorRef(rgb))
	return brush
}
func (f *form) paintButton(info *menuDrawInfo) uintptr {
	if info.Type == 2 {
		return f.paintRow(info)
	}
	if info.Type != 4 {
		return 0
	}
	t := f.theme
	text, brush := t.palette.text, t.muted
	if uint16(info.Control) == f.primary || t.active[uintptr(info.Control)] {
		text, brush = t.palette.background, t.action
	}
	if info.State&1 != 0 {
		brush, text = t.fill, t.palette.background
	}
	if info.State&4 != 0 {
		brush, text = t.disabled, t.palette.secondary
	}
	b := info.Bounds
	fillRect.Call(info.DC, uintptr(unsafe.Pointer(&b)), t.paper)
	roundBox(info.DC, b, brush, (b.Bottom-b.Top)/3)
	setBkMode.Call(info.DC, 1)
	setTextColor.Call(info.DC, colorRef(text))
	var label [128]uint16
	user32.NewProc("GetWindowTextW").Call(info.Window, uintptr(unsafe.Pointer(&label[0])), 128)
	drawText.Call(info.DC, uintptr(unsafe.Pointer(&label[0])), ^uintptr(0), uintptr(unsafe.Pointer(&b)), 0x825)
	if info.State&16 != 0 && info.State&0x200 == 0 {
		b.Left += 4
		b.Top += 3
		b.Right -= 4
		b.Bottom -= 3
		user32.NewProc("DrawFocusRect").Call(info.DC, uintptr(unsafe.Pointer(&b)))
	}
	return 1
}
func (f *form) enable(id uintptr, enabled bool) {
	h, _, _ := getDlgItem.Call(f.hwnd, id)
	var v uintptr
	if enabled {
		v = 1
	}
	user32.NewProc("EnableWindow").Call(h, v)
}
func (f *form) cue(id uintptr, hint string) {
	sendDlgItem.Call(f.hwnd, id, 0x1501, 1, uintptr(unsafe.Pointer(wide(hint))))
}
func (f *form) selectMode(id uintptr, labels map[uintptr]string) {
	if f.theme != nil {
		if f.theme.active == nil {
			f.theme.active = make(map[uintptr]bool)
		}
		for k := range labels {
			f.theme.active[k] = k == id
		}
	}
	for k, s := range labels {
		if k == id && f.theme == nil {
			s = "✓ " + s
		}
		f.set(k, s)
		w, _, _ := getDlgItem.Call(f.hwnd, k)
		invalidate.Call(w, 0, 1)
	}
}
func (f *form) note(id, x, y, w, h uint16, s string) { f.add(0x82, id, x, y, w, h, 0x80, 0, s) }

// Owner-drawn list rows keep the same selection colors as the popup menu.
func (f *form) paintRow(info *menuDrawInfo) uintptr {
	if info.ID == ^uint32(0) {
		return 1
	}
	control, index := uintptr(info.Control), uintptr(info.ID)
	length := f.send(control, 0x18a, index, 0)
	if length < 0 {
		return 1
	}
	text := make([]uint16, length+1)
	sendDlgItem.Call(f.hwnd, control, 0x189, index, uintptr(unsafe.Pointer(&text[0])))
	b := info.Bounds
	t := f.theme
	brush, ink := t.field, t.palette.text
	if info.State&1 != 0 {
		brush, ink = t.muted, t.palette.accent
	}
	fillRect.Call(info.DC, uintptr(unsafe.Pointer(&b)), brush)
	pad := (b.Bottom - b.Top) / 3
	b.Left += pad
	b.Right -= pad
	setBkMode.Call(info.DC, 1)
	label, caption, hasCaption := strings.Cut(windows.UTF16ToString(text), "\t")
	draw := func(s string, box rect, color uint32, align uintptr) {
		setTextColor.Call(info.DC, colorRef(color))
		drawText.Call(info.DC, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&box)), 0x8824|align)
	}
	if hasCaption {
		tag := b
		tag.Left = b.Right - (b.Right-b.Left)/3
		draw(caption, tag, t.palette.secondary, 2)
		b.Right = tag.Left - pad
	}
	draw(label, b, ink, 0)
	return 1
}
