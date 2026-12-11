package pet

import "math"

const KeyCount = 104
const NoKey = -1

const (
	extended = 0x100
	pauseKey = 0x200
)

type spot struct{ x, y float64 }

type keycap struct {
	code       uint16
	label      string
	x, y, w, h float64
	modifier   bool
	accent     bool
}

type handSide uint8

const (
	leftHand handSide = iota
	rightHand
)

func (k keycap) hand() handSide {
	// These are the typist's coordinates, before the keyboard is rotated.
	// The splits fall between 5/6, T/Y, G/H and B/N; space goes to the left thumb.
	split := 7.0
	switch k.y {
	case 0:
		split = 8.5
	case 1.35:
		split = 6
	case 5.35:
		split = 10
	}
	if k.x+k.w*.5 < split {
		return leftHand
	}
	return rightHand
}

const layoutWidth, layoutDepth = 23.4, 6.35

var keyboard = makeKeyboard()

var physicalKeys = func() map[uint16]int {
	index := make(map[uint16]int, len(keyboard))
	for i, key := range keyboard {
		index[key.code] = i
	}
	return index
}()

// KeyIndex resolves a set 1 make code and its raw Windows extended flags.
// VK_NUMLOCK and VK_PAUSE are normalized before the extended bit is applied.
func KeyIndex(scan, flags, virtualKey uint16) int {
	switch virtualKey {
	case 0x90:
		scan = 0x45
	case 0x03, 0x13:
		scan = pauseKey
	default:
		if flags&4 != 0 {
			return NoKey
		}
		if flags&2 != 0 {
			scan |= extended
		}
	}
	if index, ok := physicalKeys[scan]; ok {
		return index
	}
	return NoKey
}

func IsMomentaryKey(index int) bool {
	return index >= 0 && index < len(keyboard) && keyboard[index].code == pauseKey
}

func makeKeyboard() []keycap {
	keys := make([]keycap, 0, KeyCount)
	add := func(code uint16, label string, x, y, w, h float64, accent, modifier bool) {
		keys = append(keys, keycap{code, label, x, y, w, h, modifier, accent})
	}
	row := func(x, y float64, codes []uint16, labels ...string) {
		for i, label := range labels {
			add(codes[i], label, x+float64(i), y, 1, 1, false, false)
		}
	}

	add(0x01, "Esc", 0, 0, 1, 1, true, false)
	row(2, 0, []uint16{0x3b, 0x3c, 0x3d, 0x3e}, "F1", "F2", "F3", "F4")
	row(6.5, 0, []uint16{0x3f, 0x40, 0x41, 0x42}, "F5", "F6", "F7", "F8")
	row(11, 0, []uint16{0x43, 0x44, 0x57, 0x58}, "F9", "F10", "F11", "F12")
	row(15.7, 0, []uint16{0x137, 0x46, pauseKey}, "Prt", "Scr", "Pau")

	row(0, 1.35, []uint16{0x29, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d}, "`", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0", "-", "=")
	add(0x0e, "Back", 13, 1.35, 2, 1, true, false)
	add(0x0f, "Tab", 0, 2.35, 1.5, 1, true, false)
	row(1.5, 2.35, []uint16{0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b}, "Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P", "[", "]")
	add(0x2b, "\\", 13.5, 2.35, 1.5, 1, false, false)
	add(0x3a, "Caps", 0, 3.35, 1.75, 1, true, false)
	row(1.75, 3.35, []uint16{0x1e, 0x1f, 0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28}, "A", "S", "D", "F", "G", "H", "J", "K", "L", ";", "'")
	add(0x1c, "Enter", 12.75, 3.35, 2.25, 1, true, false)
	add(0x2a, "Shift", 0, 4.35, 2.25, 1, true, true)
	row(2.25, 4.35, []uint16{0x2c, 0x2d, 0x2e, 0x2f, 0x30, 0x31, 0x32, 0x33, 0x34, 0x35}, "Z", "X", "C", "V", "B", "N", "M", ",", ".", "/")
	add(0x36, "Shift", 12.25, 4.35, 2.75, 1, true, true)

	x := 0.0
	for _, k := range []struct {
		code    uint16
		label   string
		w       float64
		heldMod bool
	}{
		{0x1d, "Ctrl", 1.25, true}, {0x15b, "Win", 1.25, true}, {0x38, "Alt", 1.25, true},
		{0x39, "", 6.25, false},
		{0x138, "Alt", 1.25, true}, {0x15c, "Win", 1.25, true}, {0x15d, "Menu", 1.25, false}, {0x11d, "Ctrl", 1.25, true},
	} {
		add(k.code, k.label, x, 5.35, k.w, 1, true, k.heldMod)
		x += k.w
	}

	row(15.7, 1.35, []uint16{0x152, 0x147, 0x149}, "Ins", "Home", "PgUp")
	row(15.7, 2.35, []uint16{0x153, 0x14f, 0x151}, "Del", "End", "PgDn")
	add(0x148, "↑", 16.7, 4.35, 1, 1, true, false)
	add(0x14b, "←", 15.7, 5.35, 1, 1, true, false)
	add(0x150, "↓", 16.7, 5.35, 1, 1, true, false)
	add(0x14d, "→", 17.7, 5.35, 1, 1, true, false)

	row(19.4, 1.35, []uint16{0x45, 0x135, 0x37, 0x4a}, "Num", "/", "*", "-")
	row(19.4, 2.35, []uint16{0x47, 0x48, 0x49}, "7", "8", "9")
	add(0x4e, "+", 22.4, 2.35, 1, 2, true, false)
	row(19.4, 3.35, []uint16{0x4b, 0x4c, 0x4d}, "4", "5", "6")
	row(19.4, 4.35, []uint16{0x4f, 0x50, 0x51}, "1", "2", "3")
	add(0x11c, "Ent", 22.4, 4.35, 1, 2, true, false)
	add(0x52, "0", 19.4, 5.35, 2, 1, false, false)
	add(0x53, ".", 21.4, 5.35, 1, 1, false, false)
	return keys
}

var keyboardCorners = [4]spot{{597, 675}, {1335, 676}, {1414, 815}, {577, 818}}

func keyboardProjection(x, y float64) spot {
	// Rotate the physical keyboard, including all legends, to face the character.
	u, v := 1-x/layoutWidth, 1-y/layoutDepth
	topL, topR, bottomR, bottomL := keyboardCorners[0], keyboardCorners[1], keyboardCorners[2], keyboardCorners[3]
	return spot{
		blend(blend(topL.x, topR.x, u), blend(bottomL.x, bottomR.x, u), v),
		blend(blend(topL.y, topR.y, u), blend(bottomL.y, bottomR.y, u), v),
	}
}

func keyCenter(i int) spot {
	k := keyboard[i]
	return keyboardProjection(k.x+k.w*.5, k.y+k.h*.5)
}

func legendAngle(k keycap) float64 {
	a := keyboardProjection(k.x, k.y+k.h*.5)
	b := keyboardProjection(k.x+k.w, k.y+k.h*.5)
	return math.Atan2(b.y-a.y, b.x-a.x)
}
