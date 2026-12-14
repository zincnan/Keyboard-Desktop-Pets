package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

var (
	dialogBoxIndirect = user32.NewProc("DialogBoxIndirectParamW")
	endDialog         = user32.NewProc("EndDialog")
	getDlgItemText    = user32.NewProc("GetDlgItemTextW")
	sendDlgItem       = user32.NewProc("SendDlgItemMessageW")
	getDlgItem        = user32.NewProc("GetDlgItem")
	setFocus          = user32.NewProc("SetFocus")
)

const scaleEditID = 101

func parseScale(value string) (int, bool) {
	value = strings.Map(func(r rune) rune {
		switch {
		case r >= '０' && r <= '９':
			return r - '０' + '0'
		case r == '％':
			return '%'
		}
		return r
	}, value)
	value = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "%"))
	scale, err := strconv.Atoi(value)
	return scale, err == nil && validScale(scale)
}

func (a *application) setScale(scale int) {
	if !validScale(scale) || scale == a.preferences.Scale {
		return
	}
	area := a.displayArea()
	old := a.preferences.Scale
	a.preferences.Scale = scale
	if err := a.resize(area); err != nil {
		a.preferences.Scale = old
		a.alert(a.text().resizeError + "\n" + err.Error())
		return
	}
	a.boundTo(area)
	position := a.position
	a.preferences.Position = &position
	a.save()
}

func (a *application) askScale() {
	t := a.text()
	f := newForm(t.customScale, 234, 88)
	f.note(30, 12, 9, 210, 18, fmt.Sprintf(t.scalePrompt, minScale, maxScale))
	f.edit(scaleEditID, gutter, 29, 210, rowH, percent(a.preferences.Scale), 0x80)
	f.footer(57, t.apply, t.cancel)
	scale := a.preferences.Scale
	f.command = func(id, event uintptr) bool {
		if id != 1 {
			return false
		}
		n, ok := parseScale(f.get(scaleEditID))
		if !ok {
			f.set(30, t.invalidScale)
			edit, _, _ := getDlgItem.Call(f.hwnd, scaleEditID)
			setFocus.Call(edit)
			f.send(scaleEditID, 0xb1, 0, ^uintptr(0))
			return true
		}
		scale = n
		return false
	}
	if f.show(a) {
		a.setScale(scale)
	}
}

func putDialogDword(dst []uint16, index int, value uint32) {
	dst[index], dst[index+1] = uint16(value), uint16(value>>16)
}

func dialogString(dst []uint16, value string) []uint16 {
	return append(append(dst, utf16.Encode([]rune(value))...), 0)
}

func dialogControl(dst []uint16, style, extended uint32, x, y, w, h, id, class uint16, text string) []uint16 {
	if len(dst)%2 != 0 {
		dst = append(dst, 0)
	}
	start := len(dst)
	dst = append(dst, 0, 0, 0, 0, x, y, w, h, id, 0xffff, class)
	putDialogDword(dst, start, style)
	putDialogDword(dst, start+2, extended)
	return append(dialogString(dst, text), 0) // Empty control creation data.
}
