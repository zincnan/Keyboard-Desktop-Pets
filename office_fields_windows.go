package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Coordinates are dialog units. Labels and single-line editors share a
// centerline, including when Windows substitutes a CJK font at higher DPI.
const (
	panelWidth = 378
	gutter     = 12
	innerWidth = panelWidth - 2*gutter
	fieldX     = 68
	fieldWidth = panelWidth - gutter - fieldX
	rowH       = 19
	buttonW    = 72
	buttonGap  = 6
)

func (f *form) line(id, x, y, w uint16, text string) {
	f.add(0x82, id, x, y, w, rowH, 0x4280, 0, text) // NOPREFIX | CENTERIMAGE | ENDELLIPSIS
}
func (f *form) field(id, y uint16, label, value string, style uint32) {
	f.line(0xffff, gutter, y, fieldX-gutter-4, label)
	f.edit(id, fieldX, y, fieldWidth, rowH, value, style|0x80)
}
func (f *form) footer(y uint16, primary, secondary string) {
	right := f.data[7] - gutter - buttonW
	f.button(1, right-buttonW-buttonGap, y, buttonW, primary)
	f.button(2, right, y, buttonW, secondary)
}

var (
	commonControls  = windows.NewLazySystemDLL("comctl32.dll")
	setSubclass     = commonControls.NewProc("SetWindowSubclass")
	defaultSubclass = commonControls.NewProc("DefSubclassProc")
	getWindowRect   = user32.NewProc("GetWindowRect")
	getClientRect   = user32.NewProc("GetClientRect")
	getWindowDC     = user32.NewProc("GetWindowDC")
	releaseDC       = user32.NewProc("ReleaseDC")
	invalidate      = user32.NewProc("InvalidateRect")
)

func (f *form) setupFields() {
	dpi := uintptr(96)
	if getDPIForWindow.Find() == nil {
		dpi, _, _ = getDPIForWindow.Call(f.hwnd)
	}
	for _, i := range f.lists {
		id := uintptr(f.data[i+8])
		if f.theme != nil {
			h, _, _ := getDlgItem.Call(f.hwnd, id)
			var bounds rect
			getClientRect.Call(h, uintptr(unsafe.Pointer(&bounds)))
			// Fit whole rows at fractional display scales.
			rows := max(1, (bounds.Bottom*96+int32(15*dpi))/int32(30*dpi))
			f.send(id, 0x1a0, 0, uintptr(bounds.Bottom/rows))
		}
	}
	for _, i := range f.edits {
		id := uintptr(f.data[i+8])
		h, _, _ := getDlgItem.Call(f.hwnd, id)
		margin := 7 * dpi / 96
		f.send(id, 0xd3, 3, margin|margin<<16)
		if f.data[i]&4 != 0 {
			if f.theme != nil {
				var b rect
				getClientRect.Call(h, uintptr(unsafe.Pointer(&b)))
				inset := int32(margin)
				b.Left, b.Top = inset, inset
				b.Right -= inset
				b.Bottom -= inset
				sendDlgItem.Call(f.hwnd, id, 0xb3, 0, uintptr(unsafe.Pointer(&b)))
				if f.tick == nil && f.send(id, 0xba, 0, 0)*int(18*dpi/96) < int(b.Bottom-b.Top) && id == 10 {
					user32.NewProc("ShowScrollBar").Call(h, 1, 0)
				}
			}
			continue
		}
		// Measure the actual edit font. EM_SETRECT does not work for native
		// single-line edits and converting them to multiline breaks passwords.
		dc, _, _ := getWindowDC.Call(h)
		font, _, _ := sendDlgItem.Call(f.hwnd, id, 0x31, 0, 0)
		prev, _, _ := selectObject.Call(dc, font)
		var extent point
		gdi32.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(wide("Mg"))), 2, uintptr(unsafe.Pointer(&extent)))
		selectObject.Call(dc, prev)
		releaseDC.Call(h, dc)
		if extent.Y <= 0 {
			continue
		}
		if f.theme == nil {
			var b rect
			getWindowRect.Call(h, uintptr(unsafe.Pointer(&b)))
			user32.NewProc("MapWindowPoints").Call(0, f.hwnd, uintptr(unsafe.Pointer(&b)), 2)
			height := extent.Y + int32(6*dpi/96)
			y := b.Top + (b.Bottom-b.Top-height)/2
			setWindowPos.Call(h, 0, uintptr(b.Left), uintptr(y), uintptr(b.Right-b.Left), uintptr(height), 0x14)
			continue
		}
		setSubclass.Call(h, editProc, 1, uintptr(extent.Y))
		setWindowPos.Call(h, 0, 0, 0, 0, 0, 0x37) // SWP_FRAMECHANGED, no move/resize
	}
}

func formForWindow(h uintptr) *form {
	for f := currentForm; f != nil; f = f.parent {
		if f.hwnd == h {
			return f
		}
	}
	return nil
}

// Only the padding belongs to the subclass. The native edit retains IME,
// selection, accessibility, cue banners, keyboard and password behavior.
var editProc = windows.NewCallback(func(h uintptr, msg uint32, wp, lp, id, height uintptr) uintptr {
	switch msg {
	case 0x83: // WM_NCCALCSIZE, first field is always the proposed client RECT
		b := *(**rect)(unsafe.Pointer(&lp))
		inset := max(0, (b.Bottom-b.Top-int32(height))/2)
		b.Top += inset
		b.Bottom = min(b.Bottom, b.Top+int32(height))
		b.Left += 2
		b.Right -= 2
		return 0
	case 0x85: // WM_NCPAINT
		parent, _, _ := user32.NewProc("GetParent").Call(h)
		if f := formForWindow(parent); f != nil && f.theme != nil {
			dc, _, _ := getWindowDC.Call(h)
			defer releaseDC.Call(h, dc)
			var bounds rect
			getWindowRect.Call(h, uintptr(unsafe.Pointer(&bounds)))
			w, b := bounds.Right-bounds.Left, bounds.Bottom-bounds.Top
			y := max(0, (b-int32(height))/2)
			gdi32.NewProc("ExcludeClipRect").Call(dc, 2, uintptr(y), uintptr(w-2), uintptr(y)+height)
			t := f.theme
			edge := t.border
			if focus, _, _ := user32.NewProc("GetFocus").Call(); focus == h {
				edge = t.action
			}
			field := rect{0, 0, w, b}
			fillRect.Call(dc, uintptr(unsafe.Pointer(&field)), t.paper)
			roundBox(dc, field, edge, b/3)
			roundBox(dc, rect{1, 1, w - 1, b - 1}, t.field, b/3-1)
			return 0
		}
	}
	r, _, _ := defaultSubclass.Call(h, uintptr(msg), wp, lp)
	if msg == 7 || msg == 8 {
		user32.NewProc("RedrawWindow").Call(h, 0, 0, 0x401)
	}
	return r
})

func roundBox(dc uintptr, b rect, brush uintptr, r int32) {
	pen, _, _ := getStockObject.Call(8)
	oldPen, _, _ := selectObject.Call(dc, pen)
	oldBrush, _, _ := selectObject.Call(dc, brush)
	gdi32.NewProc("RoundRect").Call(dc, uintptr(b.Left), uintptr(b.Top), uintptr(b.Right), uintptr(b.Bottom), uintptr(r), uintptr(r))
	selectObject.Call(dc, oldPen)
	selectObject.Call(dc, oldBrush)
}
