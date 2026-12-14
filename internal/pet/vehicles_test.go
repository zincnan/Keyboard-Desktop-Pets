package pet

import (
	"math"
	"testing"
	"time"
)

func TestVehicleHeading(t *testing.T) {
	crew := NewCrew()
	if crew == nil {
		t.Fatal("missing artwork")
	}
	for _, job := range []Assignment{Ambulance, Printer, Notebook, Binder, Scissors, Parcel, Unpack, Garbage} {
		for _, actor := range DesktopCharacters() {
			right := crew.Frame(240, 150, actor, job, .7, false, false, false)
			left := crew.Frame(240, 150, actor, job, .7, false, false, true)
			var mirrored, unchanged float64
			for y := 0; y < 150; y++ {
				for x := 0; x < 240; x++ {
					ref := float64(right.RGBAAt(x, y).A)
					mirrored += math.Abs(ref - float64(left.RGBAAt(239-x, y).A))
					unchanged += math.Abs(ref - float64(left.RGBAAt(x, y).A))
				}
			}
			if unchanged < 30000 || mirrored > unchanged*.1 {
				t.Fatalf("%s %s: orientation %v / %v", job, actor, mirrored, unchanged)
			}
		}
	}
}

func TestTemporaryWorkOutfits(t *testing.T) {
	now := time.Now()
	for _, actor := range DesktopCharacters() {
		m := New(actor, now)
		selected := Outfit{"headphones", "sunglasses"}
		m.SetOutfit(selected)
		for job, hat := range map[Assignment]string{
			Ambulance: "nurse-cap", Printer: "beret", Notebook: "beret", Binder: "beret", Scissors: "beret",
			Garbage: "hard-hat", Parcel: "hard-hat", Unpack: "hard-hat",
		} {
			p := m.Frame(now)
			p.Work(job, 2.4)
			if p.Outfit != (Outfit{hat, NoAccessory}) || NormalizeOutfit(actor, p.Outfit) != p.Outfit {
				t.Fatal(actor, job, p.Outfit)
			}
			if m.Frame(now).Outfit != selected {
				t.Fatal("changed saved outfit", actor, job)
			}
		}
	}
}
