package main

import (
	"encoding/binary"
	"time"
	"unsafe"

	"desktop-pet/internal/pet"
	"golang.org/x/sys/windows"
)

const (
	menuGreeting = 103 + iota
	menuSnack
	menuPause
	menuVisibility
	menuReset
	menuExit
	menuScale75
	menuScale100
	menuScale125
	menuScale150
	menuCredits
	menuNextCharacter
	menuCustomScale
	menuMusic
	menuHeadwearAuto
	menuHeadwearNone
	menuEyewearAuto
	menuEyewearNone
)

const (
	menuCharacterFirst = 200
	menuLanguageFirst  = 220
	menuStyleFirst     = 240
	menuAccessoryFirst = 320
)

var (
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	mapVirtualKey    = user32.NewProc("MapVirtualKeyW")
)

func (a *application) registerInput(enabled bool) {
	flags, target := uint32(0x2100), a.window // RIDEV_INPUTSINK | RIDEV_DEVNOTIFY
	if !enabled {
		flags, target = 1, 0 // RIDEV_REMOVE
	}
	devices := [2]rawDevice{
		{Page: 1, Usage: 2, Flags: flags, Target: target},
		{Page: 1, Usage: 6, Flags: flags, Target: target},
	}
	ok, _, _ := registerRawInput.Call(uintptr(unsafe.Pointer(&devices[0])), 2, unsafe.Sizeof(devices[0]))
	if ok != 0 {
		a.rawInput = enabled
	}
}

func (a *application) handleInput(handle uintptr, now time.Time) {
	const headerSize = uint32(unsafe.Offsetof(rawInput{}.Data))
	input := rawInput{}
	size := uint32(unsafe.Sizeof(input))
	result, _, _ := getRawInput.Call(
		handle, 0x10000003, uintptr(unsafe.Pointer(&input)), uintptr(unsafe.Pointer(&size)), uintptr(headerSize),
	)
	if uint32(result) < headerSize || uint32(result) == 0xffffffff {
		return
	}
	switch {
	case input.Kind == 1 && uint32(result) >= headerSize+16:
		code := binary.LittleEndian.Uint16(input.Data[0:2])
		flags := binary.LittleEndian.Uint16(input.Data[2:4])
		virtualKey := binary.LittleEndian.Uint16(input.Data[6:8])
		if virtualKey == 0xff {
			return
		}
		if code == 0 {
			mapped, _, _ := mapVirtualKey.Call(uintptr(virtualKey), 4) // MAPVK_VK_TO_VSC_EX
			code = uint16(mapped & 0xff)
			if mapped&0xff00 == 0xe000 {
				flags |= 2
			}
		}
		index := pet.KeyIndex(code, flags, virtualKey)
		a.model.Key(index, flags&1 == 0, now)
	case input.Kind == 0 && uint32(result) >= headerSize+24:
		buttons := binary.LittleEndian.Uint16(input.Data[4:6])
		if binary.LittleEndian.Uint32(input.Data[12:16]) != 0 || binary.LittleEndian.Uint32(input.Data[16:20]) != 0 {
			a.model.MouseMove(now)
		}
		for _, button := range [...]struct {
			down uint16
			kind pet.MouseButton
		}{
			{0x0001, pet.Left}, {0x0004, pet.Right}, {0x0010, pet.Middle},
			{0x0040, pet.Back}, {0x0100, pet.Forward},
		} {
			if buttons&button.down != 0 {
				a.model.MouseButton(button.kind, true, now)
			}
			if buttons&(button.down<<1) != 0 {
				a.model.MouseButton(button.kind, false, now)
			}
		}
		if buttons&0x0c00 != 0 {
			delta := int16(binary.LittleEndian.Uint16(input.Data[6:8]))
			a.model.Scroll(int(delta), now)
		}
	}
}

func (a *application) pointerDown() {
	a.pressed, a.dragged, a.double = true, false, false
	a.pressOrigin = cursorPosition()
	a.dragOrigin = a.position
	setCapture.Call(a.window)
}

func (a *application) pointerMoved(now time.Time) {
	if a.pressed {
		a.moveDrag(cursorPosition(), now)
		return
	}
	if !a.entered {
		a.entered = true
		track := mouseTracking{
			Size: uint32(unsafe.Sizeof(mouseTracking{})), Flags: 2, Window: a.window,
		}
		trackMouseEvent.Call(uintptr(unsafe.Pointer(&track)))
		a.model.Hover(now)
	}
}

func (a *application) moveDrag(pointer point, now time.Time) {
	dx, dy := pointer.X-a.pressOrigin.X, pointer.Y-a.pressOrigin.Y
	deadZone := int32(4*a.dpi/96 + 1)
	if !a.dragged && dx > -deadZone && dx < deadZone && dy > -deadZone && dy < deadZone {
		return
	}
	a.dragged = true
	a.position = point{a.dragOrigin.X + dx, a.dragOrigin.Y + dy}
	a.model.Drag(true, now)
}

func (a *application) pointerUp(now time.Time) {
	if a.double {
		a.double = false
		return
	}
	if a.pressed {
		a.moveDrag(cursorPosition(), now)
		if !a.dragged {
			a.model.React(pet.Clicked, now)
		}
		a.cancelDrag(now)
		releaseCapture.Call()
	}
}

func (a *application) cancelDrag(now time.Time) {
	dragged := a.dragged
	a.pressed, a.dragged = false, false
	a.model.Drag(false, now)
	if dragged {
		area := a.displayArea()
		_ = a.resize(area)
		a.boundTo(area)
		position := a.position
		a.preferences.Position = &position
		a.save()
	}
}

func (a *application) pollDrag(now time.Time) {
	if a.pressed {
		state, _, _ := getAsyncKeyState.Call(1) // VK_LBUTTON
		if uint16(state)&0x8000 == 0 {
			a.pointerUp(now)
		} else {
			a.moveDrag(cursorPosition(), now)
		}
	}
}

func (a *application) registerShortcuts() {
	a.hotkeys = make(map[uintptr]bool)
	for _, shortcut := range []struct{ id, key uintptr }{
		{hotMenu, 'M'}, {hotSwitch, 'R'}, {hotVisibility, 'P'}, {hotSnack, 'F'},
	} {
		const controlAltNoRepeat = 0x4003
		ok, _, _ := registerHotKey.Call(a.window, shortcut.id, controlAltNoRepeat, shortcut.key)
		a.hotkeys[shortcut.id] = ok != 0
	}
}

func (a *application) shortcut(id uintptr, now time.Time) {
	switch id {
	case hotMenu:
		a.openMenu(a.menuAnchor())
	case hotSwitch:
		a.command(menuNextCharacter, now)
	case hotVisibility:
		a.command(menuVisibility, now)
	case hotSnack:
		a.command(menuSnack, now)
	}
}

func (a *application) menuAnchor() point {
	if a.visible && a.surface != nil {
		return point{a.position.X + int32(a.surface.width/2), a.position.Y + int32(a.surface.height*2/3)}
	}
	return cursorPosition()
}

func (a *application) trayData() trayData {
	return trayData{
		Size: uint32(unsafe.Sizeof(trayData{})), Window: a.window, ID: 1,
		Flags: 1 | 2 | 4 | 0x80, Message: wmTray, Icon: a.icon,
	}
}

func (a *application) addTray() {
	data := a.trayData()
	tip, _ := windows.UTF16FromString(a.text().title + " — " + a.text().characterName(a.model.Character))
	copy(data.Tip[:], tip)
	character := a.model.Character
	icon, known := a.characterIcons[character]
	if !known {
		const size = 40
		if renderer, err := pet.NewRenderer(size, size); err == nil {
			icon = iconFromImage(renderer.DrawIcon(character))
		}
		a.characterIcons[character] = icon
	}
	if icon != 0 {
		data.Icon = icon
	}
	if a.tray && notification(1, &data) {
		return
	}
	a.tray = notification(0, &data) // NIM_ADD, including Explorer restart.
	if a.tray {
		data.Version = 4
		notification(4, &data) // NIM_SETVERSION
	}
}

func (a *application) trayEvent(wParam, lParam uintptr) {
	switch lParam & 0xffff {
	case 0x007b: // WM_CONTEXTMENU in version 4, including the keyboard.
		p := point{int32(int16(wParam)), int32(int16(wParam >> 16))}
		if p.X == -1 && p.Y == -1 {
			p = cursorPosition()
		}
		a.openMenu(p)
	case wmRightUp: // Fallback if Explorer is using the legacy callback format.
		a.openMenu(cursorPosition())
	case wmLeftDouble, 0x0400, 0x0401: // Double-click, NIN_SELECT or NIN_KEYSELECT.
		if !a.visible {
			a.setVisible(true)
		} else {
			a.openMenu(cursorPosition())
		}
	}
}

func (a *application) command(id uintptr, now time.Time) {
	characters := pet.DesktopCharacters()
	if id >= menuCharacterFirst && id < menuCharacterFirst+uintptr(len(characters)) {
		a.selectCharacter(characters[id-menuCharacterFirst], now)
		return
	}
	if id >= menuLanguageFirst && id < menuLanguageFirst+uintptr(len(languages)) {
		a.preferences.Language = languages[id-menuLanguageFirst].id
		a.addTray()
		a.save()
		return
	}
	if id >= menuStyleFirst && id < menuStyleFirst+uintptr(len(menuStyles)) {
		a.preferences.MenuStyle = menuStyles[id-menuStyleFirst]
		a.save()
		return
	}
	if id >= menuAccessoryFirst && a.model.Character.Selectable() {
		accessories, _ := pet.Accessories(a.model.Character)
		if index := id - menuAccessoryFirst; index < uintptr(len(accessories)) {
			item := accessories[index]
			a.selectAccessory(item.Slot, item.ID)
		}
		return
	}
	switch id {
	case menuNextCharacter:
		a.selectCharacter(a.model.Character.Next(), now)
	case menuGreeting:
		a.setVisible(true)
		a.model.React(pet.Greeting, now)
	case menuSnack:
		a.setVisible(true)
		a.model.React(pet.Snack, now)
	case menuMusic:
		a.setVisible(true)
		a.model.ToggleMusic(now)
	case menuHeadwearAuto:
		a.selectAccessory(pet.Headwear, pet.AutoAccessory)
	case menuHeadwearNone:
		a.selectAccessory(pet.Headwear, pet.NoAccessory)
	case menuEyewearAuto:
		a.selectAccessory(pet.Eyewear, pet.AutoAccessory)
	case menuEyewearNone:
		a.selectAccessory(pet.Eyewear, pet.NoAccessory)
	case menuPause:
		a.preferences.Paused = !a.preferences.Paused
		a.registerInput(!a.preferences.Paused)
		a.model.SetPaused(a.preferences.Paused, now)
		a.save()
	case menuVisibility:
		a.setVisible(!a.visible)
	case menuReset:
		area := workArea(cursorPosition())
		if err := a.resize(area); err != nil {
			a.alert(a.text().resizeError + "\n" + err.Error())
			return
		}
		a.position = defaultPosition(area, a.surface.width, a.surface.height)
		a.boundTo(area)
		position := a.position
		a.preferences.Position = &position
		a.setVisible(true)
		a.save()
	case menuScale75, menuScale100, menuScale125, menuScale150:
		a.setScale(75 + int(id-menuScale75)*25)
	case menuCustomScale:
		a.askScale()
	case menuCredits:
		a.alert(pet.AssetCredits())
	case menuExit:
		destroyWindow.Call(a.window)
	}
}

func (a *application) selectCharacter(character pet.Character, now time.Time) {
	if a.model.Character != character {
		a.preferences.Character = character
		a.model.Select(character, now)
		a.model.SetOutfit(a.preferences.Outfits[character])
		a.model.SetPaused(a.preferences.Paused, now)
		a.addTray()
		a.save()
	} else {
		a.model.React(pet.Greeting, now)
	}
	a.setVisible(true)
}

func (a *application) selectAccessory(slot pet.AccessorySlot, id string) {
	character := a.model.Character
	if !character.Selectable() {
		return
	}
	outfit := pet.NormalizeOutfit(character, a.preferences.Outfits[character])
	if slot == pet.Headwear {
		outfit.Headwear = id
	} else {
		outfit.Eyewear = id
	}
	if a.preferences.Outfits == nil {
		a.preferences.Outfits = make(map[pet.Character]pet.Outfit)
	}
	a.preferences.Outfits[character] = outfit
	a.model.SetOutfit(outfit)
	a.setVisible(true)
	a.save()
}
