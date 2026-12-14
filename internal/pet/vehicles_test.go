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
		for _, selected := range []Outfit{
			{"headphones", "sunglasses"},
			{NoAccessory, NoAccessory},
			{AutoAccessory, AutoAccessory},
		} {
			m.SetOutfit(selected)
			current := m.Frame(now).Outfit
			for _, job := range []Assignment{Ambulance, Printer, Notebook, Binder, Scissors, Garbage, Parcel, Unpack, Holding} {
				want := current
				if job == Ambulance {
					want = Outfit{"nurse-cap", NoAccessory}
				}
				for _, elapsed := range []float64{.3, 2.4} {
					p := m.Frame(now)
					p.Work(job, elapsed)
					if p.Outfit != want || NormalizeOutfit(actor, p.Outfit) != want {
						t.Fatalf("%s %s at %.1fs: got %v, want %v", actor, job, elapsed, p.Outfit, want)
					}
				}
				if m.Frame(now).Outfit != current || m.outfit.selection != selected {
					t.Fatal("changed saved outfit", actor, job)
				}
			}
		}
	}
}
