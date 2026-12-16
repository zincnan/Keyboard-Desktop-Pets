package pet

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"
)

func TestVehicleHeading(t *testing.T) {
	crew := NewCrew()
	if crew == nil {
		t.Fatal("missing artwork")
	}
	for _, job := range []Assignment{Ambulance, Detective, Magic, Vault, Printer, Notebook, Binder, Scissors, Parcel, Unpack, Garbage} {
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
			{"headphones", "sunglasses", "mustache"},
			{NoAccessory, NoAccessory, NoAccessory},
			{AutoAccessory, AutoAccessory, AutoAccessory},
		} {
			m.SetOutfit(selected)
			current := m.Frame(now).Outfit
			for _, job := range []Assignment{Ambulance, Detective, Magic, Vault, Printer, Notebook, Binder, Scissors, Garbage, Parcel, Unpack, Holding} {
				want := current
				switch job {
				case Detective:
					want = Outfit{"detective-cap", "monocle", NoAccessory}
				case Magic:
					want = Outfit{"wizard-hat", "round-gold", NoAccessory}
				case Vault:
					want = Outfit{"banker-hat", "monocle", "mustache"}
				case Ambulance:
					want = Outfit{"nurse-cap", NoAccessory, "medical-mask"}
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

func TestTeamJourney(t *testing.T) {
	crew := NewCrew()
	if crew == nil {
		t.Fatal("missing crew sprites")
	}
	r, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, actor := range DesktopCharacters() {
		model := New(actor, now)
		model.SetOutfit(Outfit{"headphones", "sunglasses", NoAccessory})
		plain := model.Frame(now)
		saved := bytes.Clone(r.Draw(actor, plain).Pix)
		for _, job := range []Assignment{Ambulance, Detective, Magic, Vault} {
			pair := teammates(actor, job)
			if pair[0].character == actor || pair[1].character == actor || pair[0].character == pair[1].character {
				t.Fatalf("%s %s: duplicate team %v", actor, job, pair)
			}
			if job.Flies() != (job == Magic) {
				t.Fatalf("%s: wrong travel path", job)
			}
			pose := plain
			pose.Work(job, 2)
			bare := pose
			bare.job = ""
			bare.Outfit = Outfit{NoAccessory, NoAccessory, NoAccessory}
			without := bytes.Clone(r.Draw(actor, bare).Pix)
			if bytes.Equal(without, r.Draw(actor, pose).Pix) {
				t.Fatalf("%s %s: missing outfit", actor, job)
			}
			if !bytes.Equal(saved, r.Draw(actor, plain).Pix) {
				t.Fatalf("%s %s: leaked outfit", actor, job)
			}
			var last *image.RGBA
			for _, elapsed := range []float64{.7, 1.1, 2.42, 2.8, 3.5, 4.57, 4.8, 5.2, 6.4, 42.6} {
				frame := crew.Journey(240, 150, actor, job, elapsed, false, true)
				if last != nil && bytes.Equal(last.Pix, frame.Pix) {
					t.Fatalf("%s %s: frozen scene at %.2f", actor, job, elapsed)
				}
				last = frame
				for _, area := range []image.Rectangle{image.Rect(0, 0, 120, 150), image.Rect(120, 0, 240, 150)} {
					count := 0
					for y := area.Min.Y; y < area.Max.Y; y++ {
						for x := area.Min.X; x < area.Max.X; x++ {
							if frame.RGBAAt(x, y).A > 128 {
								count++
							}
						}
					}
					if count < 1200 {
						t.Fatalf("%s %s: incomplete scene at %.2f, %s has %d opaque pixels", actor, job, elapsed, area, count)
					}
				}
			}
		}
	}
}
