package main

import "unsafe"

var (
	setMenuInfo          = user32.NewProc("SetMenuInfo")
	fillRect             = user32.NewProc("FillRect")
	drawText             = user32.NewProc("DrawTextW")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	createFont           = gdi32.NewProc("CreateFontW")
	createSolidBrush     = gdi32.NewProc("CreateSolidBrush")
	setTextColor         = gdi32.NewProc("SetTextColor")
	setBkMode            = gdi32.NewProc("SetBkMode")
	getStockObject       = gdi32.NewProc("GetStockObject")
	ellipse              = gdi32.NewProc("Ellipse")
)

const (
	wmDrawItem    = 0x002b
	wmMeasureItem = 0x002c
	ownerDrawMenu = 1
)

type menuMeasureInfo struct {
	Type, Control, ID, Width, Height uint32
	Data                             uintptr
}

type menuDrawInfo struct {
	Type, Control, ID, Action, State uint32
	Window, DC                       uintptr
	Bounds                           rect
	Data                             uintptr
}

type menuBackgroundInfo struct {
	Size, Mask, Style, MaxHeight uint32
	Brush                        uintptr
	HelpID                       uint32
	Data                         uintptr
}

type menuPalette struct {
	background, highlight, text, secondary, accent uint32
}

var warmMenu = menuPalette{0xfff6ea, 0xffe2ca, 0x402e29, 0x775c51, 0xa74935}
var darkMenu = menuPalette{0x27252b, 0x453943, 0xfff0ea, 0xccb9bf, 0xffb699}

type menuPainter struct {
	items                                  []menuEntry
	palette                                menuPalette
	dpi                                    uint32
	font, dc, background, hover, arrowWell uintptr
}

func highContrast() bool {
	state := struct {
		size, flags uint32
		scheme      uintptr
	}{}
	state.size = uint32(unsafe.Sizeof(state))
	ok, _, _ := systemParametersInfo.Call(0x0042, uintptr(state.size), uintptr(unsafe.Pointer(&state)), 0)
	return ok != 0 && state.flags&1 != 0
}

func newMenuPainter(style menuStyle, dpi uint32) *menuPainter {
	if style == styleSystem || highContrast() {
		return nil
	}
	p := &menuPainter{palette: warmMenu, dpi: max(dpi, 96)}
	if style == styleDark {
		p.palette = darkMenu
		p.arrowWell, _, _ = createSolidBrush.Call(colorRef(0x9d858e))
	}
	fontName := wide("Segoe UI")
	p.font, _, _ = createFont.Call(uintptr(-p.px(15)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(fontName)))
	p.dc, _, _ = createCompatibleDC.Call(0)
	p.background, _, _ = createSolidBrush.Call(colorRef(p.palette.background))
	p.hover, _, _ = createSolidBrush.Call(colorRef(p.palette.highlight))
	if p.font == 0 || p.dc == 0 || p.background == 0 || p.hover == 0 {
		p.close()
		return nil
	}
	return p
}

func (p *menuPainter) px(value int32) int32 {
	return (value*int32(p.dpi) + 48) / 96
}

func (p *menuPainter) close() {
	if p.dc != 0 {
		deleteDC.Call(p.dc)
	}
	for _, handle := range [...]uintptr{p.font, p.background, p.hover, p.arrowWell} {
		if handle != 0 {
			deleteObject.Call(handle)
		}
	}
}

func colorRef(rgb uint32) uintptr {
	return uintptr((rgb&0xff)<<16 | rgb&0xff00 | rgb>>16)
}

func (p *menuPainter) setBackground(menu uintptr) {
	info := menuBackgroundInfo{Size: uint32(unsafe.Sizeof(menuBackgroundInfo{})), Mask: 2, Brush: p.background}
	setMenuInfo.Call(menu, uintptr(unsafe.Pointer(&info)))
}

func (p *menuPainter) measure(info *menuMeasureInfo) bool {
	if info.Type != ownerDrawMenu || info.Data == 0 || info.Data > uintptr(len(p.items)) {
		return false
	}
	item := p.items[info.Data-1]
	previous, _, _ := selectObject.Call(p.dc, p.font)
	label := p.textSize(item.label)
	width := label.X + p.px(39)
	if item.shortcut != "" {
		width += p.textSize(item.shortcut).X + p.px(18)
	}
	selectObject.Call(p.dc, previous)
	info.Width = uint32(max(width, p.px(104)))
	info.Height = uint32(max(label.Y+p.px(10), p.px(29)))
	return true
}

func (p *menuPainter) textSize(value string) point {
	s := wide(value)
	// DrawText with DT_CALCRECT measures Unicode text and applies font fallback.
	var bounds rect
	drawText.Call(p.dc, uintptr(unsafe.Pointer(s)), ^uintptr(0), uintptr(unsafe.Pointer(&bounds)), 0x0c20)
	return point{bounds.Right, bounds.Bottom}
}

func (p *menuPainter) draw(info *menuDrawInfo) bool {
	if info.Type != ownerDrawMenu || info.Data == 0 || info.Data > uintptr(len(p.items)) {
		return false
	}
	item := p.items[info.Data-1]
	fillRect.Call(info.DC, uintptr(unsafe.Pointer(&info.Bounds)), p.background)
	if info.State&1 != 0 && !item.disabled {
		b := info.Bounds
		b.Left += p.px(3)
		b.Right -= p.px(3)
		b.Top += p.px(1)
		b.Bottom -= p.px(1)
		roundBox(info.DC, b, p.hover, p.px(9))
	}
	if item.children != nil && p.arrowWell != 0 {
		// Windows paints the submenu arrow in its own color after this callback.
		// A lighter background keeps that arrow visible in the dark menu.
		x := info.Bounds.Right - p.px(8)
		y := (info.Bounds.Top+info.Bounds.Bottom)/2 - p.px(2)
		radius := p.px(6)
		pen, _, _ := getStockObject.Call(8) // NULL_PEN
		oldPen, _, _ := selectObject.Call(info.DC, pen)
		oldBrush, _, _ := selectObject.Call(info.DC, p.arrowWell)
		ellipse.Call(info.DC, uintptr(x-radius), uintptr(y-radius), uintptr(x+radius), uintptr(y+radius))
		selectObject.Call(info.DC, oldBrush)
		selectObject.Call(info.DC, oldPen)
	}
	oldFont, _, _ := selectObject.Call(info.DC, p.font)
	oldBk, _, _ := setBkMode.Call(info.DC, 1) // TRANSPARENT
	oldColor, _, _ := setTextColor.Call(info.DC, colorRef(p.palette.text))
	ink := p.palette.text
	if item.disabled {
		ink = p.palette.secondary
	}

	label := info.Bounds
	label.Left += p.px(25)
	label.Right -= p.px(10)
	p.textIn(info.DC, item.label, label, ink, 0)
	if item.checked {
		check := info.Bounds
		check.Left += p.px(7)
		check.Right = check.Left + p.px(17)
		p.textIn(info.DC, "✓", check, p.palette.accent, 1)
	}
	if item.shortcut != "" {
		p.textIn(info.DC, item.shortcut, label, p.palette.secondary, 2)
	}
	setTextColor.Call(info.DC, oldColor)
	setBkMode.Call(info.DC, oldBk)
	selectObject.Call(info.DC, oldFont)
	return true
}

func (p *menuPainter) textIn(dc uintptr, text string, bounds rect, ink uint32, align uintptr) {
	setTextColor.Call(dc, colorRef(ink))
	s := wide(text)
	const singleLineCenter = 0x0824 // DT_NOPREFIX | DT_SINGLELINE | DT_VCENTER
	drawText.Call(dc, uintptr(unsafe.Pointer(s)), ^uintptr(0), uintptr(unsafe.Pointer(&bounds)), align|singleLineCenter)
}
