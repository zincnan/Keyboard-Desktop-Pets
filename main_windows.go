package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"desktop-pet/internal/pet"
	"golang.org/x/sys/windows"
)

const (
	timerAnimation = 1
	windowClassID  = "DesktopPet.Character.1"
)

const (
	hotMenu = iota + 12
	hotSwitch
	hotVisibility
	hotSnack
)

var activeApp *application

type application struct {
	configuringService           bool
	crew                         *pet.Crew
	job                          *officeJob
	holding                      bool
	window, icon, taskbarCreated uintptr
	model                        *pet.Model
	renderer                     *pet.Renderer
	surface                      *surface
	preferences                  preferences
	settingsPath                 string
	position, dragOrigin         point
	pressOrigin                  point
	lastInputCursor              point
	dpi                          uint32
	rawInput                     bool
	visible, tray, entered       bool
	pressed, dragged, double     bool
	menuOpen                     bool
	menuPainter                  *menuPainter
	previewSlot                  pet.AccessorySlot
	previewID                    string
	hotkeys                      map[uintptr]bool
	characterIcons               map[pet.Character]uintptr
	lastError                    error
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mutex, err := windows.CreateMutex(nil, false, wide("Local\\DesktopPet.Character.1"))
	if mutex != 0 {
		defer windows.CloseHandle(mutex)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if existing := lookupWindow(); existing != 0 {
			postMessage.Call(existing, wmRefresh, 1, 0)
		}
		return
	}
	if err == nil {
		app := &application{}
		err = app.run()
	}
	if err != nil {
		showAlert(0, translations[defaultLanguage].title, err.Error())
	}
}

func lookupWindow() uintptr {
	className := wide(windowClassID)
	window, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(className)), 0)
	if window != 0 {
		if owner, _, _ := user32.NewProc("GetAncestor").Call(window, 3); owner != 0 {
			return owner
		}
	}
	return window
}

func showAlert(window uintptr, title, description string) {
	body, caption := wide(description), wide(title)
	messageBox.Call(window, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(caption)), 0x30)
}

func (a *application) alert(description string) {
	showAlert(a.window, a.text().title, description)
}

func (a *application) run() error {
	if setDPIAwareness.Find() == nil {
		setDPIAwareness.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	}
	if err := a.initialize(); err != nil {
		return err
	}
	defer a.close()
	var message winMessage
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		switch int32(result) {
		case 0:
			return a.lastError
		case -1:
			return fmt.Errorf("GetMessage: %w", err)
		default:
			translateMessage.Call(uintptr(unsafe.Pointer(&message)))
			dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
		}
	}
}

func (a *application) initialize() (err error) {
	a.settingsPath, err = configurationPath()
	if err != nil {
		return err
	}
	a.preferences = readPreferences(a.settingsPath)
	now := time.Now()
	a.model = pet.New(a.preferences.Character, now)
	a.model.SetOutfit(a.preferences.Outfits[a.preferences.Character])
	a.model.SetPaused(a.preferences.Paused, now)
	a.dpi = 96
	a.characterIcons = make(map[pet.Character]uintptr)
	a.lastInputCursor = cursorPosition()
	a.position = defaultPosition(workArea(a.lastInputCursor), pet.Width, pet.Height)
	if a.preferences.Position != nil {
		a.position = *a.preferences.Position
	}
	taskbarMessage := wide("TaskbarCreated")
	a.taskbarCreated, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(taskbarMessage)))
	a.icon, _, _ = loadImage.Call(0, 32512, 1, 0, 0, 0x8040) // Shared application icon.
	cursor, _, _ := loadCursor.Call(0, 32649)
	var module windows.Handle
	if err := windows.GetModuleHandleEx(2, nil, &module); err != nil {
		return err
	}

	class := windowClass{
		Size: uint32(unsafe.Sizeof(windowClass{})), Style: 0x0008, // CS_DBLCLKS
		Proc: windows.NewCallback(windowProc), Instance: uintptr(module),
		Icon: a.icon, SmallIcon: a.icon, Cursor: cursor, ClassName: wide(windowClassID),
	}
	if ok, _, callErr := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return fmt.Errorf("RegisterClassEx: %w", callErr)
	}

	activeApp = a
	defer func() {
		if err != nil {
			a.close()
		}
	}()
	a.window, _, err = createWindow.Call(
		exLayered|exTopmost|exToolWindow|exNoActivate, uintptr(unsafe.Pointer(class.ClassName)), 0, wsPopup,
		uintptr(a.position.X), uintptr(a.position.Y), pet.Width, pet.Height,
		0, 0, uintptr(module), 0,
	)
	if a.window == 0 {
		return fmt.Errorf("CreateWindowEx: %w", err)
	}
	if getDPIForWindow.Find() == nil {
		if dpi, _, _ := getDPIForWindow.Call(a.window); dpi != 0 {
			a.dpi = uint32(dpi)
		}
	}
	if err = a.resize(a.displayArea()); err != nil {
		return err
	}
	if a.preferences.Position == nil {
		a.position = defaultPosition(workArea(a.position), a.surface.width, a.surface.height)
	} else {
		a.boundPosition()
	}
	if err = a.paint(now); err != nil {
		return err
	}
	if !a.preferences.Paused {
		a.registerInput(true)
	}
	a.registerShortcuts()
	a.addTray()
	if timer, _, callErr := setTimer.Call(a.window, timerAnimation, 16, 0); timer == 0 {
		return fmt.Errorf("SetTimer: %w", callErr)
	}
	shell32.NewProc("DragAcceptFiles").Call(a.window, 1)
	a.visible = true
	showWindow.Call(a.window, showNoActivate)
	return nil
}

func (a *application) close() {
	if a.window != 0 {
		destroyWindow.Call(a.window)
	}
	if a.surface != nil {
		a.surface.close()
		a.surface = nil
	}
	for _, icon := range a.characterIcons {
		if icon != 0 {
			destroyIcon.Call(icon)
		}
	}
	activeApp = nil
}

func (a *application) onDestroy() {
	if a.job != nil {
		a.job.close()
		a.job = nil
	}
	killTimer.Call(a.window, timerAnimation)
	if a.tray {
		data := a.trayData()
		notification(2, &data)
	}
	for id, registered := range a.hotkeys {
		if registered {
			unregisterHotKey.Call(a.window, id)
		}
	}
	if a.rawInput {
		a.registerInput(false)
	}
	a.window = 0
	postQuitMessage.Call(0)
}

func (a *application) resize(area rect) error {
	factor := int(a.dpi) * a.preferences.Scale
	width, height := (pet.Width*factor+4800)/9600, (pet.Height*factor+4800)/9600
	fit := min(1.0, float64(area.Right-area.Left)/float64(width), float64(area.Bottom-area.Top)/float64(height))
	width, height = max(1, int(float64(width)*fit)), max(1, int(float64(height)*fit))
	if a.surface != nil && a.surface.width == width && a.surface.height == height {
		return nil
	}
	next, err := newSurface(width, height)
	if err != nil {
		return err
	}
	renderer, err := pet.NewRenderer(width, height)
	if err != nil {
		next.close()
		return err
	}
	if a.surface != nil {
		a.surface.close()
	}
	a.surface, a.renderer = next, renderer
	return nil
}

func defaultPosition(work rect, width, height int) point {
	return point{work.Right - int32(width) - 12, work.Bottom - int32(height) - 7}
}

func (a *application) displayArea() rect {
	center := a.position
	if a.surface != nil {
		center.X += int32(a.surface.width / 2)
		center.Y += int32(a.surface.height / 2)
	}
	return workArea(center)
}

func (a *application) boundPosition() { a.boundTo(a.displayArea()) }

func (a *application) boundTo(area rect) {
	w, h := int32(a.surface.width), int32(a.surface.height)
	a.position.X = min(max(a.position.X, area.Left), max(area.Left, area.Right-w))
	a.position.Y = min(max(a.position.Y, area.Top), max(area.Top, area.Bottom-h))
}

func (a *application) paint(now time.Time) error {
	pointer := cursorPosition()
	if a.visible && pointer != a.lastInputCursor {
		dx := float64(pointer.X - a.lastInputCursor.X)
		dy := float64(pointer.Y - a.lastInputCursor.Y)
		a.model.MouseDelta(dx, dy, now)
	}
	a.lastInputCursor = pointer
	a.model.LookAtCursor(
		float64(pointer.X-a.position.X)/float64(a.surface.width),
		float64(pointer.Y-a.position.Y)/float64(a.surface.height),
	)
	pose := a.model.Frame(now)
	if a.previewSlot != "" {
		a.previewOutfit(&pose, now)
	} else {
		a.officePose(&pose)
	}
	return a.surface.present(a.window, a.position, a.renderer.Draw(a.model.Character, pose))
}

func (a *application) save() {
	if err := writePreferences(a.settingsPath, a.preferences); err != nil {
		a.alert(a.text().saveError + "\n" + err.Error())
	}
}

func (a *application) setVisible(show bool) {
	if a.visible == show {
		return
	}
	a.visible = show
	if show {
		showWindow.Call(a.window, showNoActivate)
	} else {
		a.model.ClearInput()
		showWindow.Call(a.window, 0)
	}
}

func (a *application) tick(now time.Time) {
	a.updateJob(now)
	if !a.visible || a.surface == nil {
		return
	}
	a.pollDrag(now)
	if err := a.paint(now); err != nil {
		// Display topology can change while Windows is resuming or a screen is unplugged.
		// Retry on the next frame instead of closing the pet.
		a.lastError = err
		return
	}
	a.lastError = nil
}

func windowProc(window uintptr, message uint32, wParam, lParam uintptr) uintptr {
	a := activeApp
	if a != nil && a.bubbleEvent(window, message) {
		return 0
	}
	if a == nil || a.window != window {
		result, _, _ := defWindowProc.Call(window, uintptr(message), wParam, lParam)
		return result
	}
	if a.taskbarCreated != 0 && uintptr(message) == a.taskbarCreated {
		a.tray = false
		a.addTray()
		return 0
	}
	now := time.Now()
	switch message {
	case wmDropFiles:
		a.drop(wParam)
		return 0
	case 0x011f: // WM_MENUSELECT, including navigation with the arrow keys
		if a.menuOpen {
			id := wParam & 0xffff
			if lParam == 0 || (wParam>>16)&0x813 != 0 {
				id = 0
			} // popup, separator or disabled
			a.highlightAccessory(id, now)
		}
	case 0x0125: // WM_UNINITMENUPOPUP
		if a.menuOpen {
			a.highlightAccessory(0, now)
		}
	case wmMeasureItem:
		// Win32 holds these menu structures live for the duration of the callback.
		if a.menuPainter != nil && lParam != 0 && a.menuPainter.measure(*(**menuMeasureInfo)(unsafe.Pointer(&lParam))) {
			return 1
		}
	case wmDrawItem:
		if a.menuPainter != nil && lParam != 0 && a.menuPainter.draw(*(**menuDrawInfo)(unsafe.Pointer(&lParam))) {
			return 1
		}
	case wmDestroy:
		a.onDestroy()
		return 0
	case wmClose:
		destroyWindow.Call(window)
		return 0
	case wmTimer:
		if wParam == timerAnimation {
			a.tick(now)
		}
		return 0
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE
	case 0x00fe: // WM_INPUT_DEVICE_CHANGE
		if wParam == 2 { // GIDC_REMOVAL
			a.model.ClearInput()
		}
		return 0
	case wmInput:
		if a.rawInput && a.visible && !a.configuringService {
			a.handleInput(lParam, now)
		}
		// Foreground raw input still needs DefWindowProc for cleanup.
	case wmMouseMove:
		a.pointerMoved(now)
		return 0
	case wmMouseLeave:
		a.entered = false
		return 0
	case wmLeftDown:
		a.pointerDown()
		return 0
	case wmLeftUp:
		a.pointerUp(now)
		return 0
	case wmLeftDouble:
		a.double = true
		a.model.DoubleClick(now)
		return 0
	case wmRightUp:
		a.openMenu(cursorPosition())
		return 0
	case wmCaptureChange:
		a.cancelDrag(now)
		return 0
	case wmTray:
		a.trayEvent(wParam, lParam)
		return 0
	case wmHotkey:
		a.shortcut(wParam, now)
		return 0
	case wmCommand:
		a.command(wParam&0xffff, now)
		return 0
	case wmDPIChanged:
		a.dpi = uint32(wParam & 0xffff)
		postMessage.Call(window, wmRefresh, 0, 0)
		return 0
	case wmDisplayChange:
		postMessage.Call(window, wmRefresh, 0, 0)
		return 0
	case wmRefresh:
		if wParam == 1 {
			a.setVisible(true)
		}
		area := a.displayArea()
		if err := a.resize(area); err == nil && !a.dragged {
			a.boundTo(area)
		}
		return 0
	}
	result, _, _ := defWindowProc.Call(window, uintptr(message), wParam, lParam)
	return result
}
