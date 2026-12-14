package main

import (
	"fmt"
	"time"
	"unsafe"

	"desktop-pet/internal/pet"
)

type menuStyle string

const (
	styleWarm   menuStyle = "warm"
	styleDark   menuStyle = "dark"
	styleSystem menuStyle = "system"
)

var menuStyles = [...]menuStyle{styleWarm, styleDark, styleSystem}

func (s menuStyle) valid() bool {
	return s == styleWarm || s == styleDark || s == styleSystem
}

type menuEntry struct {
	id                uintptr
	label, shortcut   string
	checked, disabled bool
	children          []menuEntry
}

func (a *application) menuShortcut(id uintptr, label string) string {
	if a.hotkeys[id] {
		return label
	}
	return ""
}

func (a *application) menuEntries() []menuEntry {
	t := a.text()
	var characters []menuEntry
	for i, character := range pet.DesktopCharacters() {
		characters = append(characters, menuEntry{id: menuCharacterFirst + uintptr(i),
			label: t.characterName(character), checked: character == a.model.Character})
	}
	characters = append(characters, menuEntry{}, menuEntry{
		id: menuNextCharacter, label: t.next, shortcut: a.menuShortcut(hotSwitch, "Ctrl+Alt+R"),
	})

	inputToggle := t.pause
	if a.preferences.Paused {
		inputToggle = t.resume
	}
	actions := []menuEntry{
		{id: menuGreeting, label: t.greet},
		{id: menuSnack, label: t.snack, shortcut: a.menuShortcut(hotSnack, "Ctrl+Alt+F")},
	}
	if a.model.Character.Selectable() {
		music := t.listen
		if a.model.Listening(time.Now()) {
			music = t.stopMusic
		}
		actions = append(actions, menuEntry{id: menuMusic, label: music})
	}
	actions = append(actions,
		menuEntry{},
		menuEntry{id: menuPause, label: inputToggle, checked: a.preferences.Paused},
		menuEntry{id: menuReset, label: t.reset},
	)
	if !a.rawInput && !a.preferences.Paused {
		actions = append(actions, menuEntry{label: t.inputUnavailable, disabled: true})
	}

	languageItems := make([]menuEntry, len(languages))
	for i, lang := range languages {
		languageItems[i] = menuEntry{id: menuLanguageFirst + uintptr(i), label: lang.name,
			checked: a.preferences.Language == lang.id}
	}

	scaleItems := make([]menuEntry, 0, 6)
	custom := true
	for i, scale := range [...]int{75, 100, 125, 150} {
		selected := a.preferences.Scale == scale
		custom = custom && !selected
		scaleItems = append(scaleItems, menuEntry{id: menuScale75 + uintptr(i), label: percent(scale), checked: selected})
	}
	scaleItems = append(scaleItems, menuEntry{}, menuEntry{id: menuCustomScale, label: t.customScale, checked: custom})

	styleItems := make([]menuEntry, len(menuStyles))
	for i, name := range [...]string{t.warm, t.dark, t.system} {
		styleItems[i] = menuEntry{id: menuStyleFirst + uintptr(i), label: name, checked: a.preferences.MenuStyle == menuStyles[i]}
	}
	items := []menuEntry{
		{label: officeLabels[a.preferences.Language].title, children: a.officeItems(nil)},
		{},
		{label: t.characters, children: characters},
		{label: t.actions, children: actions},
	}
	if a.model.Character.Selectable() {
		items = append(items, menuEntry{label: t.outfit, children: a.outfitMenu(t)})
	}
	items = append(items,
		menuEntry{label: t.language, children: languageItems},
		menuEntry{label: t.scale + "  " + percent(a.preferences.Scale), children: scaleItems},
		menuEntry{label: t.appearance, children: styleItems},
		menuEntry{},
	)
	if a.tray || a.hotkeys[hotVisibility] {
		visibility := t.show
		if a.visible {
			visibility = t.hide
		}
		items = append(items, menuEntry{id: menuVisibility, label: visibility, shortcut: a.menuShortcut(hotVisibility, "Ctrl+Alt+P")})
	}
	return append(items, menuEntry{id: menuCredits, label: t.credits}, menuEntry{id: menuExit, label: t.quit})
}

func (a *application) outfitMenu(t menuText) []menuEntry {
	character := a.model.Character
	selected := pet.NormalizeOutfit(character, a.preferences.Outfits[character])
	headwear := []menuEntry{
		{id: menuHeadwearAuto, label: t.automatic, checked: selected.Headwear == pet.AutoAccessory},
		{id: menuHeadwearNone, label: t.emptySlot, checked: selected.Headwear == pet.NoAccessory},
		{},
	}
	eyewear := []menuEntry{
		{id: menuEyewearAuto, label: t.automatic, checked: selected.Eyewear == pet.AutoAccessory},
		{id: menuEyewearNone, label: t.emptySlot, checked: selected.Eyewear == pet.NoAccessory},
		{},
	}
	accessories, _ := pet.Accessories(character)
	for i, item := range accessories {
		row := menuEntry{id: menuAccessoryFirst + uintptr(i), label: item.Name(string(a.preferences.Language))}
		if item.Slot == pet.Headwear {
			row.checked = selected.Headwear == item.ID
			headwear = append(headwear, row)
		} else {
			row.checked = selected.Eyewear == item.ID
			eyewear = append(eyewear, row)
		}
	}
	return []menuEntry{{label: t.headwear, children: headwear}, {label: t.eyewear, children: eyewear}}
}

func percent(scale int) string { return fmt.Sprintf("%d%%", scale) }

func (a *application) openMenu(at point) {
	a.showMenu(at, a.menuEntries(), nil)
}

func (a *application) showMenu(at point, items []menuEntry, paths []string) {
	if a.menuOpen {
		return
	}
	a.menuOpen = true
	defer func() { a.menuOpen = false }()

	painter := newMenuPainter(a.preferences.MenuStyle, a.dpi)
	menu := popupMenu(items, painter)
	if painter != nil {
		defer painter.close()
		if menu == 0 {
			menu = popupMenu(items, nil)
			painter = nil
		}
	}
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)

	previous, _, _ := getForegroundWindow.Call()
	setForegroundWindow.Call(a.window)
	a.menuPainter = painter
	const returnCommand = 0x0100 | 0x0002
	id, _, _ := trackPopupMenu.Call(menu, returnCommand, uintptr(at.X), uintptr(at.Y), 0, a.window, 0)
	a.menuPainter = nil
	a.highlightAccessory(0, time.Now())
	// Let Explorer dismiss consecutive tray menus and return focus to the prior app.
	postMessage.Call(a.window, 0, 0, 0)
	if current, _, _ := getForegroundWindow.Call(); current == a.window && previous != 0 && previous != a.window {
		setForegroundWindow.Call(previous)
	}
	a.holding = false
	if id >= officeFirst {
		a.officeCommand(id, paths)
	} else {
		a.command(id, time.Now())
	}
}

var insertMenuItem = user32.NewProc("InsertMenuItemW")

type menuItemInfo struct {
	Size, Mask, Type, State, ID uint32
	Submenu, Checked, Unchecked uintptr
	Data                        uintptr
	Text                        *uint16
	TextLength                  uint32
	Bitmap                      uintptr
}

func popupMenu(items []menuEntry, painter *menuPainter) uintptr {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return 0
	}
	if painter != nil {
		painter.setBackground(menu)
	}
	for index, item := range items {
		if !insertPopupItem(menu, index, item, painter) {
			destroyMenu.Call(menu)
			return 0
		}
	}
	return menu
}

func insertPopupItem(menu uintptr, index int, item menuEntry, painter *menuPainter) bool {
	const (
		infoState   = 1
		infoID      = 2
		infoSubmenu = 4
		infoData    = 0x20
		infoString  = 0x40
		infoType    = 0x100
	)
	info := menuItemInfo{Size: uint32(unsafe.Sizeof(menuItemInfo{})), Mask: infoType}
	if item.label == "" {
		info.Type = menuSeparator
	} else {
		label := item.label
		if item.shortcut != "" {
			label += "\t" + item.shortcut
		}
		info.Mask |= infoID | infoState | infoString
		info.ID, info.Text = uint32(item.id), wide(label)
		if item.checked {
			info.State |= menuChecked
		}
		if item.disabled {
			info.State |= menuDisabled
		}
		if item.children != nil {
			info.Submenu = popupMenu(item.children, painter)
			if info.Submenu == 0 {
				return false
			}
			info.Mask |= infoSubmenu
		}
		if painter != nil {
			info.Mask |= infoData
			info.Type |= 0x0100 // MFT_OWNERDRAW
			painter.items = append(painter.items, item)
			info.Data = uintptr(len(painter.items))
		}
	}
	ok, _, _ := insertMenuItem.Call(menu, uintptr(index), 1, uintptr(unsafe.Pointer(&info)))
	if ok == 0 && info.Submenu != 0 {
		destroyMenu.Call(info.Submenu)
	}
	return ok != 0
}

func (a *application) menuAccessory(id uintptr) (pet.AccessorySlot, string) {
	switch id {
	case menuHeadwearAuto:
		return pet.Headwear, pet.AutoAccessory
	case menuHeadwearNone:
		return pet.Headwear, pet.NoAccessory
	case menuEyewearAuto:
		return pet.Eyewear, pet.AutoAccessory
	case menuEyewearNone:
		return pet.Eyewear, pet.NoAccessory
	}
	if id >= menuAccessoryFirst && id < officeFirst {
		items, _ := pet.Accessories(a.model.Character)
		if index := id - menuAccessoryFirst; index < uintptr(len(items)) {
			return items[index].Slot, items[index].ID
		}
	}
	return "", ""
}

func (a *application) previewOutfit(p *pet.Pose, now time.Time) {
	switch a.previewSlot {
	case pet.Headwear:
		p.Outfit.Headwear = a.previewID
	case pet.Eyewear:
		p.Outfit.Eyewear = a.previewID
	default:
		return
	}
	p.Outfit = a.model.ResolveOutfit(p.Outfit, now)
}

// TrackPopupMenu runs a modal loop which may suspend our animation timer.
// Repaint immediately on a highlight change, without committing a selection.
func (a *application) highlightAccessory(id uintptr, now time.Time) {
	slot, item := a.menuAccessory(id)
	if slot == a.previewSlot && item == a.previewID {
		return
	}
	a.previewSlot, a.previewID = slot, item
	if a.visible && a.surface != nil {
		if err := a.paint(now); err != nil {
			a.lastError = err
		}
	}
}
