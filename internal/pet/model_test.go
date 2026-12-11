package pet

import (
	"image"
	"image/draw"
	"math"
	"testing"
	"time"
)

func TestModelTransitions(t *testing.T) {
	start := time.Now()
	model := New(Fish, start)
	expect := func(offset time.Duration, expected Mood) {
		t.Helper()
		if actual := model.Frame(start.Add(offset)).Mood; actual != expected {
			t.Fatalf("at %s, got mood %d, want %d", offset, actual, expected)
		}
	}
	expect(0, Idle)
	model.Key(KeyIndex(0x1e, 0, 0x41), true, start.Add(time.Second))
	expect(1100*time.Millisecond, Typing)
	model.Key(KeyIndex(0x1e, 0, 0x41), false, start.Add(1150*time.Millisecond))
	model.Scroll(-1, start.Add(2*time.Second))
	expect(2100*time.Millisecond, Scrolled)
	model.React(Snack, start.Add(3*time.Second))
	model.Key(KeyIndex(0x1e, 0, 0x41), true, start.Add(3100*time.Millisecond))
	model.MouseButton(Left, true, start.Add(3150*time.Millisecond))
	expect(3200*time.Millisecond, Snack)
	model.Key(KeyIndex(0x1e, 0, 0x41), false, start.Add(3240*time.Millisecond))
	model.MouseButton(Left, false, start.Add(3240*time.Millisecond))
	model.Drag(true, start.Add(5*time.Second))
	expect(5*time.Second, Dragged)
	model.Drag(false, start.Add(6*time.Second))
	expect(30*time.Second, Yawn)
	expect(34*time.Second, Sleeping)
	model.MouseMove(start.Add(35 * time.Second))
	expect(35100*time.Millisecond, Waking)
	model.SetPaused(true, start.Add(37*time.Second))
	model.Key(KeyIndex(0x1e, 0, 0x41), true, start.Add(70*time.Second))
	model.MouseMove(start.Add(70 * time.Second))
	expect(71*time.Second, Idle)
	model.Select(Usagi, start.Add(72*time.Second))
	expect(73*time.Second, Greeting)
	if model.Character != Usagi {
		t.Fatal("selection did not update the character")
	}
}

func TestCharactersFitCanvas(t *testing.T) {
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	characters := DesktopCharacters()
	for _, character := range append(characters[:], Fish) {
		for _, mood := range []Mood{Clicked, Scrolled, Curious, Greeting, Snack, Waking} {
			model := New(character, start)
			model.React(mood, start)
			length := reactionLength(mood)
			for timeOffset := time.Duration(0); timeOffset < length; timeOffset += 40 * time.Millisecond {
				frame := model.Frame(start.Add(timeOffset))
				checkBounds(t, renderer.Draw(character, frame), character, mood)
			}
		}
	}
}

func TestDesktopCharacterCycle(t *testing.T) {
	for _, pair := range [][2]Character{{Usagi, Hachiware}, {Hachiware, Chiikawa}, {Chiikawa, Usagi}} {
		if !pair[0].Selectable() || pair[0].Next() != pair[1] {
			t.Fatalf("expected %q to cycle to %q", pair[0], pair[1])
		}
	}
	if Fish.Selectable() || Fish.Next() != Usagi {
		t.Fatal("the legacy character should fall back to Usagi")
	}
}

func checkBounds(t *testing.T, frame *image.RGBA, character Character, mood Mood) {
	t.Helper()
	bounds := frame.Bounds()
	drawn := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			alpha := frame.RGBAAt(x, y).A
			if alpha >= 220 {
				drawn++
				if x == bounds.Min.X || x == bounds.Max.X-1 || y == bounds.Min.Y || y == bounds.Max.Y-1 {
					t.Fatalf("%s mood %d clips at (%d, %d)", character, mood, x, y)
				}
			}
		}
	}
	if drawn < 2000 {
		t.Fatalf("%s mood %d did not render a character", character, mood)
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, character := range []Character{Fish, Usagi} {
		b.Run(string(character), func(b *testing.B) {
			b.ReportAllocs()
			renderer, err := NewRenderer(Width, Height)
			if err != nil {
				b.Fatal(err)
			}
			start := time.Now()
			model := New(character, start)
			for i := 0; i < b.N; i++ {
				frame := model.Frame(start.Add(time.Duration(i) * 32 * time.Millisecond))
				renderer.Draw(character, frame)
			}
		})
	}
}

func TestFullSizePhysicalKeyboard(t *testing.T) {
	if len(keyboard) != KeyCount || len(physicalKeys) != KeyCount {
		t.Fatalf("layout contains %d caps and %d distinct physical keys", len(keyboard), len(physicalKeys))
	}
	for _, match := range []struct {
		scan, flags, vk uint16
		expected        string
	}{
		{0x1e, 0, 0x41, "A"}, {0x52, 0, 0x60, "0"}, {0x52, 2, 0x2d, "Ins"},
		{0x1c, 0, 0x0d, "Enter"}, {0x1c, 2, 0x0d, "Ent"}, {0x45, 2, 0x90, "Num"},
		{0x45, 4, 0x13, "Pau"}, {0x37, 2, 0x2c, "Prt"}, {0x58, 0, 0x7b, "F12"},
		{0x48, 2, 0x26, "↑"}, {0x35, 0, 0xbf, "/"}, {0x35, 2, 0x6f, "/"},
	} {
		index := KeyIndex(match.scan, match.flags, match.vk)
		if index == NoKey || keyboard[index].label != match.expected {
			t.Fatalf("scan %02x, flags %d: want %q, got index %d", match.scan, match.flags, match.expected, index)
		}
	}
	if keyCenter(KeyIndex(0x52, 0, 0x60)).x >= keyCenter(KeyIndex(0x39, 0, 0x20)).x {
		t.Fatal("numeric keypad should be on the viewer's left")
	}
}

func TestKeyChordAndMouseAnimateIndependently(t *testing.T) {
	start := time.Now()
	model := New(Usagi, start)
	model.React(Greeting, start)
	a := KeyIndex(0x1e, 0, 'A')
	ctrl := KeyIndex(0x1d, 0, 0x11)
	pressAt := start.Add(40 * time.Millisecond)

	model.Key(ctrl, true, pressAt)
	model.Key(a, true, pressAt.Add(time.Millisecond))
	model.MouseDelta(-15, 8, pressAt)
	model.MouseButton(Right, true, pressAt)
	model.Scroll(-120, pressAt)
	pose := model.Frame(pressAt.Add(75 * time.Millisecond))
	if pose.Mood != Greeting ||
		pose.Input.Keys[a] != 1 || pose.Input.Keys[ctrl] != 1 || pose.Input.Target != a ||
		pose.Input.Buttons[Right] != 1 || pose.Input.WheelDirection != -1 ||
		pose.Input.Mouse.x >= 0 || pose.Input.Mouse.y <= 0 {
		t.Fatalf("keyboard and mouse did not animate independently: %+v", pose.Input)
	}
	target := keyCenter(a)
	if math.Hypot(pose.Input.Hand.x-target.x, pose.Input.Hand.y-target.y) > 20 {
		t.Fatalf("paw missed its target: got %+v, want %+v", pose.Input.Hand, target)
	}

	model.Key(a, true, start.Add(time.Second)) // Typematic repeat should keep a steady hold.
	pose = model.Frame(start.Add(time.Second + 2*time.Millisecond))
	if pose.Input.Keys[a] != 1 || pose.Input.Target != a {
		t.Fatal("repeated key-down reset a held cap")
	}
	model.Key(a, false, start.Add(time.Second+20*time.Millisecond))
	model.MouseButton(Right, false, start.Add(time.Second+20*time.Millisecond))
	pose = model.Frame(start.Add(time.Second + 125*time.Millisecond))
	if pose.Input.Keys[a] != 0 || pose.Input.Keys[ctrl] != 1 ||
		pose.Input.Target != ctrl || pose.Input.Buttons[Right] != 0 {
		t.Fatalf("releasing A disturbed the modifier or mouse state: %+v", pose.Input)
	}

	model.SetPaused(true, start.Add(2*time.Second))
	pose = model.Frame(start.Add(2*time.Second + 35*time.Millisecond))
	if pose.Input.Target != NoKey || pose.Input.Keys[ctrl] != 0 || pose.Input.Mouse != (spot{}) {
		t.Fatalf("pause left a held input: %+v", pose.Input)
	}
}

func TestFastTapRendersDepressedCap(t *testing.T) {
	start := time.Now()
	model := New(Usagi, start)
	key := KeyIndex(0x48, 2, 0x26)
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	keyPosition := keyCenter(key)
	x, y := int((keyPosition.x-sceneLeft)*Width/(sceneWidth-sceneLeft)), int(keyPosition.y*Height/sceneHeight)
	before := renderer.Draw(Usagi, model.Frame(start)).RGBAAt(x, y)

	model.Key(key, true, start.Add(2*time.Millisecond))
	model.Key(key, false, start.Add(7*time.Millisecond))
	frame := model.Frame(start.Add(42 * time.Millisecond))
	if frame.Input.Keys[key] < .9 {
		t.Fatal("tap between two frames was not visible")
	}
	after := renderer.Draw(Usagi, frame).RGBAAt(x, y)
	if before == after {
		t.Fatal("pressed key did not change the rendered cap")
	}
}

func TestSeatedCharactersAndChairStayPutWhileReaching(t *testing.T) {
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	for _, character := range DesktopCharacters() {
		t.Run(string(character), func(t *testing.T) {
			testStableTyping(t, renderer, character)
		})
	}
}

func testStableTyping(t *testing.T, renderer *Renderer, character Character) {
	t.Helper()
	start := time.Now()
	model := New(character, start)
	regions := []image.Rectangle{
		image.Rect(670, 65, 991, 300),    // ears and top of head
		image.Rect(688, 300, 960, 488),   // face
		image.Rect(515, 540, 565, 609),   // exposed chair on the mouse side
		image.Rect(1085, 492, 1100, 520), // exposed chair on the keyboard side
	}
	rest := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(rest, rest.Bounds(), renderer.Draw(character, model.Frame(start)), image.Point{}, draw.Src)
	for i, k := range []int{
		KeyIndex(0x01, 0, 0x1b), // Escape at the far edge, viewed from the front.
		KeyIndex(0x1c, 2, 0x0d), // Numpad Enter at the opposite edge.
	} {
		when := start.Add(time.Duration(50+i*260) * time.Millisecond)
		model.Key(k, true, when)
		var pose Pose
		for offset := 16 * time.Millisecond; offset <= 128*time.Millisecond; offset += 16 * time.Millisecond {
			pose = model.Frame(when.Add(offset))
		}
		target := keyCenter(k)
		if pose.Input.Target != k || math.Hypot(pose.Input.Hand.x-target.x, pose.Input.Hand.y-target.y) > 5 {
			t.Fatalf("paw missed %q at %+v: %+v", keyboard[k].label, target, pose.Input.Hand)
		}
		pressed := renderer.Draw(character, pose)
		for _, region := range regions {
			for y := (region.Min.Y * Height) / sceneHeight; y < (region.Max.Y*Height)/sceneHeight; y++ {
				for x := ((region.Min.X - sceneLeft) * Width) / (sceneWidth - sceneLeft); x < ((region.Max.X-sceneLeft)*Width)/(sceneWidth-sceneLeft); x++ {
					if rest.RGBAAt(x, y) != pressed.RGBAAt(x, y) {
						t.Fatalf("typing %q moved static scene region %v at %d,%d", keyboard[k].label, region, x, y)
					}
				}
			}
		}
		model.Key(k, false, when.Add(145*time.Millisecond))
	}
}

func TestUsagiPawProfilesAndOutwardReach(t *testing.T) {
	for _, side := range []struct {
		start, tip spot
		outside    float64
	}{
		{spot{661, 545}, spot{431, 727}, -1},
		{spot{991, 548}, spot{1310, 752}, 1},
	} {
		arm := newUsagiArm(side.start, side.tip, side.outside)
		middle, _ := arm.section(.5)
		if side.outside*(middle.x-(side.start.x+arm.palm.x)*.5) <= 0 {
			t.Errorf("arm on side %v did not bow outward", side.outside)
		}
		reach := spot{arm.palm.x + arm.direction.x*usagiPalmRadius, arm.palm.y + arm.direction.y*usagiPalmRadius}
		if math.Hypot(reach.x-side.tip.x, reach.y-side.tip.y) > .01 {
			t.Errorf("paw stops at %+v, want %+v", reach, side.tip)
		}
	}
	if shoulder, wrist, palm := usagiArmRadius(0), usagiArmRadius(.7), usagiArmRadius(1); !(shoulder < wrist && wrist < palm) {
		t.Fatalf("paw should be widest: shoulder %v, wrist %v, palm %v", shoulder, wrist, palm)
	}

	start := spot{991, 548}
	tip := keyCenter(KeyIndex(0x1c, 2, 0x0d))
	crossBody := newUsagiArm(start, tip, 1)
	elbow, _ := crossBody.section(elbowPosition)
	if elbow.x <= start.x || elbow.y <= tableTop {
		t.Fatalf("cross-body reach folded into chest: elbow at %+v", elbow)
	}
}
