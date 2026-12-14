package main

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"desktop-pet/internal/office"
	"golang.org/x/sys/windows"
)

var (
	accessibleFromWindow = windows.NewLazySystemDLL("oleacc.dll").NewProc("AccessibleObjectFromWindow")
	freeBSTR             = windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysFreeString")
)

// Explorer's SysListView32 exposes the displayed icon names and their physical
// screen rectangles via MSAA, even when its UI Automation tree has no children.
func desktopCenters(ctx context.Context, list uintptr, name, stem, bin string) (out [2]point) {
	if list == 0 {
		return
	}
	iid := windows.GUID{Data1: 0x618736e0, Data2: 0x3c3d, Data3: 0x11cf, Data4: [8]byte{0x81, 0x0c, 0, 0xaa, 0, 0x38, 0x9b, 0x71}}
	type accessible struct{ v *[28]uintptr }
	var acc *accessible
	hr, _, _ := accessibleFromWindow.Call(list, 0xfffffffc, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&acc)))
	if int32(hr) < 0 || acc == nil {
		return
	}
	self := uintptr(unsafe.Pointer(acc))
	defer syscall.SyscallN(acc.v[2], self)
	var count int32
	syscall.SyscallN(acc.v[8], self, uintptr(unsafe.Pointer(&count)))
	for i := int32(1); i <= count && ctx.Err() == nil; i++ {
		// VARIANTs larger than 8 bytes are passed indirectly on Win64.
		child := [3]uint64{3, uint64(i), 0}
		var text *uint16
		hr, _, _ = syscall.SyscallN(acc.v[10], self, uintptr(unsafe.Pointer(&child)), uintptr(unsafe.Pointer(&text)))
		if int32(hr) < 0 || text == nil {
			continue
		}
		title := windows.UTF16PtrToString(text)
		freeBSTR.Call(uintptr(unsafe.Pointer(text)))
		idx := 0
		if title == bin && bin != "" {
			idx = 1
		} else if title == "" || !(strings.EqualFold(title, name) || strings.EqualFold(title, stem)) {
			continue
		}
		var x, y, w, h int32
		hr, _, _ = syscall.SyscallN(acc.v[22], self, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)), uintptr(unsafe.Pointer(&w)), uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&child)))
		if int32(hr) >= 0 && w > 0 && h > 0 {
			out[idx] = point{x + w/2, y + h/2}
		}
		if (name == "" || out[0] != (point{})) && (bin == "" || out[1] != (point{})) {
			break
		}
	}
	return
}

const taskbarScript = `
$ErrorActionPreference='SilentlyContinue'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$bar=[System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]([long]$env:PET_BAR))
foreach($e in $bar.FindAll([System.Windows.Automation.TreeScope]::Descendants,[System.Windows.Automation.Condition]::TrueCondition)){
 if($e.Current.AutomationId -like '*Explorer*' -or $e.Current.Name -match '^(文件资源管理器|檔案總管|File Explorer|エクスプローラー|파일 탐색기)'){
 $r=$e.Current.BoundingRectangle
 if($r.Width -gt 0 -and $r.Height -gt 0){"$([int]($r.X+$r.Width/2)) $([int]($r.Y+$r.Height/2))";break}
 }
}`

func locate(parent context.Context, path string, bin bool) (out [2]point) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); e != nil {
		return
	}
	defer windows.CoUninitialize()
	ctx, cancel := context.WithTimeout(parent, 2400*time.Millisecond)
	defer cancel()
	find := func(parent, after uintptr, name string) uintptr {
		h, _, _ := user32.NewProc("FindWindowExW").Call(parent, after, uintptr(unsafe.Pointer(wide(name))), 0)
		return h
	}
	bar := find(0, 0, "Shell_TrayWnd")
	view := find(find(0, 0, "Progman"), 0, "SHELLDLL_DefView")
	for w := find(0, 0, "WorkerW"); view == 0 && w != 0; w = find(0, w, "WorkerW") {
		view = find(w, 0, "SHELLDLL_DefView")
	}
	var list uintptr
	if view != 0 {
		list = find(view, 0, "SysListView32")
	}
	name, stem, trash := "", "", ""
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop} {
		dir, e := windows.KnownFolderPath(id, 0)
		if e != nil {
			continue
		}
		if rel, e := filepath.Rel(dir, path); e == nil && filepath.IsLocal(rel) {
			name, _, _ = strings.Cut(rel, "\\")
			stem = strings.TrimSuffix(name, filepath.Ext(name))
			break
		}
	}
	if bin {
		var info struct {
			Icon       uintptr
			Index      int32
			Attributes uint32
			Display    [260]uint16
			Type       [80]uint16
		}
		var pidl unsafe.Pointer
		shell32.NewProc("SHGetSpecialFolderLocation").Call(0, 10, uintptr(unsafe.Pointer(&pidl)))
		if pidl != nil {
			shell32.NewProc("SHGetFileInfoW").Call(uintptr(pidl), 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0x208)
			windows.CoTaskMemFree(pidl)
			trash = windows.UTF16ToString(info.Display[:])
		}
	}
	if name != "" || trash != "" {
		out = desktopCenters(ctx, list, name, stem, trash)
	}
	if out[0] == (point{}) && bar != 0 {
		b, e := office.PowerShell(ctx, taskbarScript, "PET_BAR="+strconv.FormatUint(uint64(bar), 10))
		if e == nil {
			fmt.Sscan(string(b), &out[0].X, &out[0].Y)
		}
	}
	return
}
