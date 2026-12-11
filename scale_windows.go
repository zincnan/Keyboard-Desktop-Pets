package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dialogBoxIndirect = user32.NewProc("DialogBoxIndirectParamW")
	endDialog         = user32.NewProc("EndDialog")
	getDlgItemText    = user32.NewProc("GetDlgItemTextW")
	sendDlgItem       = user32.NewProc("SendDlgItemMessageW")
	getDlgItem        = user32.NewProc("GetDlgItem")
	setFocus          = user32.NewProc("SetFocus")
	scaleCallback     = windows.NewCallback(scaleDialogProc)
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
	var module windows.Handle
	if err := windows.GetModuleHandleEx(2, nil, &module); err != nil {
		a.alert(a.text().resizeError + "\n" + err.Error())
		return
	}
	template := scaleDialogTemplate(a.text(), a.preferences.Scale)
	result, _, err := dialogBoxIndirect.Call(uintptr(module), uintptr(unsafe.Pointer(&template[0])), a.window, scaleCallback, 0)
	if result == ^uintptr(0) {
		a.alert(a.text().resizeError + "\n" + err.Error())
		return
	}
	if result != 0 {
		a.setScale(int(result))
	}
}

func scaleDialogProc(window uintptr, message uint32, wParam, _ uintptr) uintptr {
	switch message {
	case 0x0110: // WM_INITDIALOG
		selectScaleText(window)
		return 0 // Focus was set explicitly.
	case wmCommand:
		switch wParam & 0xffff {
		case 1: // IDOK
			var buffer [32]uint16
			length, _, _ := getDlgItemText.Call(window, scaleEditID, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
			scale, ok := parseScale(windows.UTF16ToString(buffer[:]))
			if ok && length < uintptr(len(buffer)-1) {
				endDialog.Call(window, uintptr(scale))
			} else if activeApp != nil {
				t := activeApp.text()
				showAlert(window, t.customScale, t.invalidScale)
				selectScaleText(window)
			}
			return 1
		case 2: // IDCANCEL, including Escape.
			endDialog.Call(window, 0)
			return 1
		}
	case wmClose:
		endDialog.Call(window, 0)
		return 1
	}
	return 0
}

func selectScaleText(dialog uintptr) {
	edit, _, _ := getDlgItem.Call(dialog, scaleEditID)
	setFocus.Call(edit)
	sendDlgItem.Call(dialog, scaleEditID, 0x00b1, 0, ^uintptr(0)) // EM_SETSEL
}

func scaleDialogTemplate(t menuText, scale int) []uint16 {
	const (
		childVisible = 0x50000000 // WS_CHILD | WS_VISIBLE
		tabStop      = 0x00010000
	)
	// Standard DLGTEMPLATE with a font and four DWORD-aligned DLGITEMTEMPLATE records.
	template := []uint16{0, 0, 0, 0, 4, 0, 0, 198, 72, 0, 0}
	putDialogDword(template, 0, wsPopup|0x00c808c0) // Caption, system menu, modal frame, center, set font.
	putDialogDword(template, 2, exTopmost)
	template = dialogString(template, t.customScale)
	template = dialogString(append(template, 9), "Segoe UI")
	template = dialogControl(template, childVisible, 0, 12, 10, 174, 16, 0xffff, 0x0082, fmt.Sprintf(t.scalePrompt, minScale, maxScale))
	template = dialogControl(template, childVisible|tabStop|0x0080, 0x0200, 12, 28, 86, 14, scaleEditID, 0x0081, percent(scale))
	template = dialogControl(template, childVisible|tabStop|1, 0, 80, 50, 50, 14, 1, 0x0080, t.apply)
	return dialogControl(template, childVisible|tabStop, 0, 136, 50, 50, 14, 2, 0x0080, t.cancel)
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
