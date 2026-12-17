package pet

import (
	"encoding/json"
	"testing"
	"time"
)

func TestUsagiDefaultsToEmptyAccessorySlots(t *testing.T) {
	start := time.Now()
	m := New(Usagi, start)
	m.outfit.nextHeadwear = start
	m.outfit.nextEyewear = start
	empty := Outfit{NoAccessory, NoAccessory, NoAccessory}
	if got := m.Frame(start).Outfit; got != empty {
		t.Fatalf("new Usagi has outfit %+v, want %+v", got, empty)
	}
	m.SetOutfit(Outfit{})
	m.ToggleMusic(start)
	frame := m.Frame(start)
	if !frame.Listening || frame.Outfit != empty {
		t.Fatalf("music filled a default empty slot: %+v", frame)
	}
	explicitAuto := Outfit{Headwear: AutoAccessory}
	if got := NormalizeOutfit(Usagi, explicitAuto); got != (Outfit{AutoAccessory, NoAccessory, NoAccessory}) {
		t.Fatalf("normalizing %+v lost an explicit selection or filled an unset slot: %+v", explicitAuto, got)
	}
}

func TestMusicAndAccessoriesComposeWithInput(t *testing.T) {
	for _, character := range DesktopCharacters() {
		t.Run(string(character), func(t *testing.T) { verifyMusicAndOutfit(t, character) })
	}
}

func verifyMusicAndOutfit(t *testing.T, character Character) {
	t.Helper()
	start := time.Now()
	m := New(character, start)
	m.outfit.nextHeadwear = start.Add(10 * time.Millisecond)
	m.SetOutfit(Outfit{Headwear: AutoAccessory, Eyewear: "sunglasses"})
	rest := m.Frame(start.Add(50 * time.Millisecond))
	if rest.Outfit != (Outfit{"beret", "sunglasses", NoAccessory}) {
		t.Fatalf("unexpected outfit before listening: %+v", rest.Outfit)
	}

	m.ToggleMusic(start.Add(100 * time.Millisecond))
	key := KeyIndex(0x24, 0, 'J')
	m.Key(key, true, start.Add(110*time.Millisecond))
	m.MouseButton(Left, true, start.Add(115*time.Millisecond))
	playing := m.Frame(start.Add(190 * time.Millisecond))
	if !playing.Listening || playing.Outfit != (Outfit{"headphones", "sunglasses", NoAccessory}) ||
		playing.Input.LeftHand.Key != key || playing.Input.Buttons[Left] <= .9 || playing.face.features.Focus <= 0 {
		t.Fatalf("listening did not compose with typing, mouse and the focused face: %+v", playing)
	}

	m.SetOutfit(Outfit{Headwear: "beret", Eyewear: NoAccessory})
	manual := m.Frame(start.Add(210 * time.Millisecond))
	if !manual.Listening || manual.Outfit != (Outfit{"beret", NoAccessory, NoAccessory}) {
		t.Fatalf("music overwrote a manual outfit: %+v", manual.Outfit)
	}
	m.SetOutfit(Outfit{Headwear: AutoAccessory, Eyewear: "sunglasses"})
	if got := m.Frame(start.Add(225 * time.Millisecond)).Outfit.Headwear; got != "headphones" {
		t.Fatalf("returning to automatic headwear did not show the headphones: %q", got)
	}
	m.outfit.musicEnd = start.Add(250 * time.Millisecond)
	after := m.Frame(start.Add(260 * time.Millisecond))
	if after.Listening || after.Outfit != rest.Outfit || after.Input.LeftHand.Key != key {
		t.Fatalf("ending music failed to restore the prior headwear while typing: %+v", after)
	}
}

func TestUsagiStartsMusicAutomaticallyAndKeepsSlotsIndependent(t *testing.T) {
	start := time.Now()
	m := New(Usagi, start)
	m.outfit.nextMusic = start.Add(10 * time.Millisecond)
	m.SetOutfit(Outfit{Headwear: NoAccessory, Eyewear: "sunglasses"})
	frame := m.Frame(start.Add(100 * time.Millisecond))
	if !frame.Listening || frame.Outfit != (Outfit{NoAccessory, "sunglasses", NoAccessory}) {
		t.Fatalf("automatic music failed or overrode the empty headwear slot: %+v", frame)
	}
	if got := NormalizeOutfit(Usagi, Outfit{Headwear: "sunglasses", Eyewear: "headphones"}); got != (Outfit{NoAccessory, NoAccessory, NoAccessory}) {
		t.Fatalf("wrong-slot IDs were accepted: %+v", got)
	}
	m.Select(Hachiware, start.Add(150*time.Millisecond))
	frame = m.Frame(start.Add(200 * time.Millisecond))
	if frame.Listening || frame.Outfit != (Outfit{NoAccessory, NoAccessory, NoAccessory}) {
		t.Fatal("changing character carried over Usagi's music or outfit")
	}
}

func TestAccessoryLibraryCanRegisterAnotherItem(t *testing.T) {
	items, err := Accessories(Usagi)
	if err != nil {
		t.Fatal(err)
	}
	bonus := items[0]
	bonus.ID = "spare-beret"
	items = append(items, bonus)
	data, err := json.Marshal(accessoryPack{Version: 1, Character: Usagi, MusicHeadwear: "headphones", Items: items})
	if err != nil {
		t.Fatal(err)
	}
	pack, err := decodeAccessories(data, Usagi, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := pack.autoHeadwear[len(pack.autoHeadwear)-1]; got != bonus.ID {
		t.Fatalf("new item did not join the end of the automatic headwear rotation: %q", got)
	}
}

func TestAccessoryRearLayerDirections(t *testing.T) {
	r, err := NewRenderer(600, 455)
	if err != nil {
		t.Fatal(err)
	}
	for _, character := range DesktopCharacters() {
		items := r.accessories[character]
		hat, headphones := items["red-conical"], items["headphones"]
		if hat.back == nil || hat.front == nil || !hat.back.Bounds().Overlaps(hat.front.Bounds()) {
			t.Fatalf("%s: curved brim needs both layers at the sides of the forehead", character)
		}
		if headphones.back == nil || headphones.front == nil || headphones.back.Bounds().Max.Y != headphones.front.Bounds().Min.Y {
			t.Fatalf("%s: upper headband must draw behind the ears and meet the earcups", character)
		}
	}
}

func TestFacewearRotationAndMixing(t *testing.T) {
	now := time.Now()
	for _, c := range DesktopCharacters() {
		m := New(c, now)
		mix := Outfit{"wizard-hat", "monocle", AutoAccessory}
		m.SetOutfit(mix)
		for _, want := range []string{"medical-mask", "mustache", NoAccessory} {
			m.outfit.nextFacewear = now
			got, _, _ := m.outfit.frame(now, Idle)
			if got != (Outfit{mix.Headwear, mix.Eyewear, want}) {
				t.Fatalf("%s: got %v, want facewear %s", c, got, want)
			}
		}
		wrong := Outfit{"medical-mask", "mustache", "monocle"}
		if got := NormalizeOutfit(c, wrong); got != (Outfit{NoAccessory, NoAccessory, NoAccessory}) {
			t.Fatalf("%s accepted wrong slots: %v", c, got)
		}
	}
}

// The brown underside used to cut two horizontal notches in the outline.
// At the same height the outer tips should still be in front of the head.
func TestConicalHatTempleOcclusion(t *testing.T) {
	for _, c := range DesktopCharacters() {
		pack, err := accessoryLoaders[c]()
		if err != nil {
			t.Fatal(err)
		}
		hat := accessoryPack{Items: []Accessory{pack.byID["red-conical"]}}
		for _, width := range []int{225, 450, 600, 675, 900, 1353} {
			scale := float64(width) / (sceneWidth - sceneLeft)
			layers := prepareAccessories(&hat, scale, scale)["red-conical"]
			b := layers.front.Bounds().Union(layers.back.Bounds())
			y := b.Min.Y + b.Dy()*77/100
			for _, side := range []int{-1, 1} {
				x := b.Min.X + b.Dx()/2 + side*(b.Dx()*38/100)
				_, _, _, front := layers.front.At(x, y).RGBA()
				_, _, _, back := layers.back.At(x, y).RGBA()
				if front != 0 || back == 0 {
					t.Fatalf("%s at width %d: underside overlays temple (%d,%d)", c, width, x, y)
				}
				tip := b.Min.X + b.Dx()/2 + side*(b.Dx()*47/100)
				_, _, _, edge := layers.front.At(tip, y).RGBA()
				if edge == 0 {
					t.Fatalf("%s at width %d: missing front edge at (%d,%d)", c, width, tip, y)
				}
			}
		}
	}
}
