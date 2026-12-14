package main

import (
	"fmt"
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	registerClass       = user32.NewProc("RegisterClassExW")
	createWindow        = user32.NewProc("CreateWindowExW")
	defWindowProc       = user32.NewProc("DefWindowProcW")
	destroyWindow       = user32.NewProc("DestroyWindow")
	showWindow          = user32.NewProc("ShowWindow")
	setWindowPos        = user32.NewProc("SetWindowPos")
	getMessage          = user32.NewProc("GetMessageW")
	translateMessage    = user32.NewProc("TranslateMessage")
	dispatchMessage     = user32.NewProc("DispatchMessageW")
	postMessage         = user32.NewProc("PostMessageW")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	loadCursor          = user32.NewProc("LoadCursorW")
	createIconIndirect  = user32.NewProc("CreateIconIndirect")
	destroyIcon         = user32.NewProc("DestroyIcon")
	loadImage           = user32.NewProc("LoadImageW")
	setTimer            = user32.NewProc("SetTimer")
	killTimer           = user32.NewProc("KillTimer")
	registerRawInput    = user32.NewProc("RegisterRawInputDevices")
	getRawInput         = user32.NewProc("GetRawInputData")
	getCursorPos        = user32.NewProc("GetCursorPos")
	setCapture          = user32.NewProc("SetCapture")
	releaseCapture      = user32.NewProc("ReleaseCapture")
	trackMouseEvent     = user32.NewProc("TrackMouseEvent")
	registerHotKey      = user32.NewProc("RegisterHotKey")
	unregisterHotKey    = user32.NewProc("UnregisterHotKey")
	updateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	registerMessage     = user32.NewProc("RegisterWindowMessageW")
	monitorFromPoint    = user32.NewProc("MonitorFromPoint")
	getMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	setDPIAwareness     = user32.NewProc("SetProcessDpiAwarenessContext")
	getDPIForWindow     = user32.NewProc("GetDpiForWindow")
	createPopupMenu     = user32.NewProc("CreatePopupMenu")
	trackPopupMenu      = user32.NewProc("TrackPopupMenu")
	destroyMenu         = user32.NewProc("DestroyMenu")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	messageBox          = user32.NewProc("MessageBoxW")

	createCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	createBitmap       = gdi32.NewProc("CreateBitmap")
	createDIBSection   = gdi32.NewProc("CreateDIBSection")
	selectObject       = gdi32.NewProc("SelectObject")
	deleteObject       = gdi32.NewProc("DeleteObject")
	deleteDC           = gdi32.NewProc("DeleteDC")

	notifyIcon = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmMouseActivate = 0x0021
	wmDisplayChange = 0x007E
	wmInput         = 0x00FF
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLeftDown      = 0x0201
	wmLeftUp        = 0x0202
	wmLeftDouble    = 0x0203
	wmRightUp       = 0x0205
	wmCaptureChange = 0x0215
	wmDPIChanged    = 0x02E0
	wmMouseLeave    = 0x02A3
	wmHotkey        = 0x0312
	wmTray          = 0x8001
	wmRefresh       = 0x8002

	wsPopup        = 0x80000000
	exLayered      = 0x00080000
	exTopmost      = 0x00000008
	exToolWindow   = 0x00000080
	exNoActivate   = 0x08000000
	showNoActivate = 4

	menuSeparator = 0x0800
	menuChecked   = 0x0008
	menuDisabled  = 0x0003
)

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

type winMessage struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          point
	Private        uint32
}

type windowClass struct {
	Size, Style             uint32
	Proc                    uintptr
	ClassExtra, WindowExtra int32
	Instance, Icon, Cursor  uintptr
	Background              uintptr
	MenuName, ClassName     *uint16
	SmallIcon               uintptr
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

type mouseTracking struct {
	Size, Flags uint32
	Window      uintptr
	HoverTime   uint32
}

type rawDevice struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}

type rawInput struct {
	Kind, Size     uint32
	Device, WParam uintptr
	Data           [24]byte
}

type trayData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, StateMask   uint32
	Info               [256]uint16
	Version            uint32
	InfoTitle          [64]uint16
	InfoFlags          uint32
	GUID               windows.GUID
	BalloonIcon        uintptr
}

type bitmapHeader struct {
	Size                  uint32
	Width, Height         int32
	Planes, BitCount      uint16
	Compression, SizeData uint32
	XPerMeter, YPerMeter  int32
	Used, Important       uint32
}

type surface struct {
	dc, bitmap, previous uintptr
	pixels               []byte
	width, height        int
}

func newSurface(width, height int) (*surface, error) {
	dc, _, err := createCompatibleDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC: %w", err)
	}
	header := bitmapHeader{
		Size: uint32(unsafe.Sizeof(bitmapHeader{})), Width: int32(width), Height: -int32(height),
		Planes: 1, BitCount: 32,
	}
	var bits *byte
	bitmap, _, err := createDIBSection.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		deleteDC.Call(dc)
		return nil, fmt.Errorf("CreateDIBSection: %w", err)
	}
	previous, _, err := selectObject.Call(dc, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		deleteObject.Call(bitmap)
		deleteDC.Call(dc)
		return nil, fmt.Errorf("SelectObject: %w", err)
	}
	return &surface{dc, bitmap, previous, unsafe.Slice(bits, width*height*4), width, height}, nil
}

func (s *surface) close() {
	selectObject.Call(s.dc, s.previous)
	deleteObject.Call(s.bitmap)
	deleteDC.Call(s.dc)
}

func (s *surface) copyPixels(img *image.RGBA) {
	// image.RGBA is already premultiplied. Win32 expects the same pixels in BGRA order.
	src := img.Pix
	for i := 0; i < len(s.pixels); i += 4 {
		s.pixels[i] = src[i+2]
		s.pixels[i+1] = src[i+1]
		s.pixels[i+2] = src[i]
		s.pixels[i+3] = src[i+3]
	}
}

func (s *surface) present(window uintptr, origin point, img *image.RGBA) error {
	s.copyPixels(img)
	return s.moveTo(window, origin)
}
func (s *surface) moveTo(window uintptr, origin point) error {
	return s.moveWithAlpha(window, origin, 255)
}

func (s *surface) moveWithAlpha(window uintptr, origin point, alpha byte) error {
	size := point{int32(s.width), int32(s.height)}
	blend := [4]byte{0, 0, alpha, 1}
	ok, _, err := updateLayeredWindow.Call(window, 0, uintptr(unsafe.Pointer(&origin)), uintptr(unsafe.Pointer(&size)), s.dc, uintptr(unsafe.Pointer(&point{})), 0, uintptr(unsafe.Pointer(&blend)), 2)
	if ok == 0 {
		return fmt.Errorf("UpdateLayeredWindow: %w", err)
	}
	return nil
}

type iconInfo struct {
	IsIcon, XHotspot, YHotspot int32
	Mask, Color                uintptr
}

func iconFromImage(img *image.RGBA) uintptr {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	bitmap, err := newSurface(width, height)
	if err != nil {
		return 0
	}
	defer bitmap.close()
	bitmap.copyPixels(img)
	selectObject.Call(bitmap.dc, bitmap.previous)
	// CreateIconIndirect needs a word-aligned, 1-bit AND mask alongside the alpha bitmap.
	maskStride := ((width + 15) / 16) * 2
	maskBits := make([]byte, maskStride*height)
	mask, _, _ := createBitmap.Call(uintptr(width), uintptr(height), 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	if mask == 0 {
		return 0
	}
	defer deleteObject.Call(mask)
	data := iconInfo{IsIcon: 1, Mask: mask, Color: bitmap.bitmap}
	icon, _, _ := createIconIndirect.Call(uintptr(unsafe.Pointer(&data)))
	return icon
}

func wide(value string) *uint16 {
	result, err := windows.UTF16PtrFromString(value)
	if err != nil {
		panic(err)
	}
	return result
}

func notification(operation uintptr, data *trayData) bool {
	ok, _, _ := notifyIcon.Call(operation, uintptr(unsafe.Pointer(data)))
	return ok != 0
}

func cursorPosition() point {
	var p point
	getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

func workArea(at point) rect {
	packed := uintptr(uint64(uint32(at.X)) | uint64(uint32(at.Y))<<32)
	monitor, _, _ := monitorFromPoint.Call(packed, 2)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		return info.Work
	}
	return rect{0, 0, 1024, 768}
}
