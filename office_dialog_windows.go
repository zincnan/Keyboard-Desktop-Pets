package main

import (
	"context"
	"fmt"
	"strings"
	"unsafe"

	"desktop-pet/internal/office"
	"golang.org/x/sys/windows"
)

// Dialogs run on the window thread. A single permanent callback avoids
// allocating a new syscall callback (which cannot be freed) per invocation.
type form struct {
	parent  *form
	primary uint16
	lists   []int
	edits   []int
	drop    func([]string)
	theme   *formTheme
	buttons []int
	tick    func()
	ready   bool
	data    []uint16
	hwnd    uintptr
	init    func()
	command func(id, event uintptr) bool
}

var currentForm *form
var formCallback = windows.NewCallback(func(w uintptr, msg uint32, wp, lp uintptr) uintptr {
	f := currentForm
	if msg != 0x110 {
		f = formForWindow(w)
	}
	if f == nil {
		return 0
	}
	switch msg {
	case 0x110:
		f.hwnd = w
		f.setupFields()
		if f.drop != nil {
			shell32.NewProc("DragAcceptFiles").Call(w, 1)
		}
		if f.init != nil {
			f.init()
		}
		f.ready = true
		if f.tick != nil {
			setTimer.Call(w, 2, 90, 0)
		}
		return 1
	case wmDropFiles:
		if f.drop != nil {
			f.drop(droppedPaths(wp))
			return 1
		}
	case wmTimer:
		if f.tick != nil && wp == 2 {
			f.tick()
			return 1
		}
	case wmDrawItem:
		if f.theme != nil && lp != 0 {
			return f.paintButton(*(**menuDrawInfo)(unsafe.Pointer(&lp)))
		}
	case 0x133, 0x134, 0x136, 0x138:
		if f.theme != nil {
			return f.theme.control(msg, wp, lp)
		}
	case wmCommand:
		if !f.ready || f != currentForm {
			return 0
		}
		id := wp & 0xffff
		if id != 2 && f.command != nil && f.command(id, wp>>16) {
			return 1
		}
		if id != 1 && id != 2 {
			return 0
		}
		endDialog.Call(w, id)
		return 1
	case wmClose:
		endDialog.Call(w, 2)
		return 1
	}
	return 0
})

func newForm(title string, w, h uint16) *form {
	b := []uint16{0, 0, 0, 0, 0, 0, 0, w, h, 0, 0}
	// Owned popups need their own taskbar button to restore after minimizing.
	const wsMinimizeBox = 0x20000
	const exAppWindow = 0x40000
	putDialogDword(b, 0, wsPopup|0x00c808c0|wsMinimizeBox)
	putDialogDword(b, 2, exTopmost|exAppWindow)
	b = dialogString(b, title)
	return &form{primary: 1, data: dialogString(append(b, 9), "Segoe UI")}
}
func (f *form) add(kind, id, x, y, w, h uint16, style, ex uint32, s string) {
	if kind == 0x83 {
		f.lists = append(f.lists, (len(f.data)+1)&^1)
	}
	if kind == 0x81 {
		f.edits = append(f.edits, (len(f.data)+1)&^1)
	}
	if kind == 0x80 {
		f.buttons = append(f.buttons, (len(f.data)+1)&^1)
	}
	f.data[4]++
	f.data = dialogControl(f.data, 0x50000000|style, ex, x, y, w, h, id, kind, s)
}
func (f *form) label(x, y, w, h uint16, text string) { f.add(0x82, 0xffff, x, y, w, h, 0x80, 0, text) }
func (f *form) edit(id, x, y, w, h uint16, text string, style uint32) {
	if style&0x800 == 0 {
		style |= 0x10000
	} // keep initial focus off read-only text
	f.add(0x81, id, x, y, w, h, style, 0x200, text)
}
func (f *form) button(id, x, y, w uint16, text string) {
	style := uint32(0x10000)
	if id == 1 {
		style++
	}
	f.add(0x80, id, x, y, w, rowH, style, 0, text)
}
func (f *form) show(a *application) bool {
	f.style(a.preferences.MenuStyle)
	defer f.theme.close()
	old := currentForm
	owner := a.window
	if old != nil {
		owner = old.hwnd
		f.parent = old
	}
	currentForm = f
	defer func() { currentForm = old }()
	result, _, e := dialogBoxIndirect.Call(0, uintptr(unsafe.Pointer(&f.data[0])), owner, formCallback, 0)
	if result == ^uintptr(0) {
		a.alert(e.Error())
	}
	return result == 1
}
func (f *form) get(id uintptr) string {
	h, _, _ := getDlgItem.Call(f.hwnd, id)
	size, _, _ := user32.NewProc("GetWindowTextLengthW").Call(h)
	b := make([]uint16, size+1)
	getDlgItemText.Call(f.hwnd, id, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return windows.UTF16ToString(b)
}
func (f *form) set(id uintptr, value string) {
	user32.NewProc("SetDlgItemTextW").Call(f.hwnd, id, uintptr(unsafe.Pointer(wide(value))))
}
func (f *form) send(id, msg, arg, lp uintptr) int {
	v, _, _ := sendDlgItem.Call(f.hwnd, id, msg, arg, lp)
	return int(int32(v))
}
func crlf(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
func (a *application) textDialog(title, desc, value string) {
	height := uint16(min(160, 48+12*(strings.Count(value, "\n")+len([]rune(value))/44)))
	f := newForm(title, panelWidth, 70+height)
	f.line(0xffff, gutter, 6, innerWidth, desc)
	f.edit(10, gutter, 29, innerWidth, height, crlf(value), 0x200844)
	f.button(1, 294, 39+height, buttonW, "关闭")
	f.show(a)
}

type officeSettings struct {
	VehicleSpeed float64         `json:"vehicle_speed,omitempty"`
	Endpoint     string          `json:"endpoint,omitempty"`
	Model        string          `json:"model,omitempty"`
	Secret       []byte          `json:"protected_token,omitempty"`
	Protocol     office.Protocol `json:"protocol,omitempty"`
	ExactURL     bool            `json:"exact_url,omitempty"`
	NoStory      bool            `json:"skip_animation,omitempty"`
}

func protectKey(b []byte, decrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, nil
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
func (a *application) review(r *office.Report, files []string) {
	if len(r.Issues) == 0 {
		a.notice(r.Mode + "\n未发现疑似错别字。")
		return
	}
	f := newForm("校对报告 · "+r.Mode, panelWidth, 271)
	f.line(0xffff, gutter, 7, innerWidth, fmt.Sprintf("共 %d 处疑似错字，选中查看详情，双击采用或忽略。", len(r.Issues)))
	f.add(0x83, 10, gutter, 29, innerWidth, 90, 0x210101, 0x200, "")
	f.edit(11, gutter, 125, innerWidth, 78, "", 0x200844)
	f.button(12, gutter, 210, 114, "采用 / 忽略")
	f.button(13, 132, 210, 114, "全部采用")
	f.button(14, 252, 210, 114, "全部忽略")
	f.line(30, gutter, 240, 198, "副本保存到「乌萨奇事务所」")
	f.footer(240, "另存校对副本", "关闭")
	checks := make([]bool, len(r.Issues))
	refresh := func(n int) {
		f.send(10, 0x184, 0, 0)
		anySelected := false
		for i, x := range r.Issues {
			mark := "□"
			if checks[i] {
				mark = "☑"
				anySelected = true
			}
			f.addRow(10, mark+"  "+x.Location()+"     "+x.Change())
		}
		f.enable(1, anySelected)
		f.send(10, 0x186, uintptr(n), 0)
		x := r.Issues[n]
		f.set(11, crlf(x.Details()))
	}
	f.init = func() { refresh(0) }
	f.command = func(id, event uintptr) bool {
		i := f.send(10, 0x188, 0, 0)
		if i < 0 || i >= len(checks) {
			return true
		}
		switch id {
		case 10:
			x := r.Issues[i]
			f.set(11, crlf(x.Details()))
			if event != 2 {
				return true
			}
			fallthrough
		case 12:
			checks[i] = !checks[i]
			refresh(i)
		case 13, 14:
			for j := range checks {
				checks[j] = id == 13
			}
			refresh(i)
		case 1:
			for _, ok := range checks {
				if ok {
					return false
				}
			}
			showAlert(f.hwnd, "校对报告", "请至少采用一条建议。")
		}
		return true
	}
	if f.show(a) {
		a.runJob(office.Check, files, false, func(ctx context.Context, p office.Progress) (office.Result, error) {
			path, e := r.Save(ctx, checks)
			return office.Result{Path: path}, e
		})
	}
}
