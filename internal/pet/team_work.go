package pet

import (
	"math"

	"github.com/fogleman/gg"
)

// The attendants walk back with the stretcher. Other teams disembark at
// the desk. Keep using the journey clock while waiting for a long AI call.
func (s teamSprites) work(d *gg.Context, job Assignment, pair [2]teammate, t float64, walking bool) {
	wave := math.Sin(5 * t)
	step := math.Sin(15*t) * math.Sin(math.Pi*clamp(t/1.65, 0, 1))
	if !walking {
		step = 0
	}
	bounce := -3 * math.Abs(step)
	a, b := pair[0].character, pair[1].character
	for i, r := range pair {
		side := float64(2*i - 1)
		x := 180 + 95*side
		oval(d, x, 188, 53, 7, 0x56352c, .14)
		d.Push()
		d.Translate(x, 108+bounce)
		for _, leg := range []float64{-1, 1} {
			limb(d, r.character, leg*14+5*step*side, 70+4*leg*step, 11, 9, leg*.12)
		}
		s.put(d, r.coat, 0, 0, 1, 0)
		s.put(d, r.head, 0, 1.4*math.Sin(t*4+side), 1, -side*(.055+.035*wave)+.035*step)
		d.Pop()
	}
	d.Translate(0, bounce)
	hand := func(c Character, x, y, angle float64) { limb(d, c, x, y, 8, 10, angle) }
	switch job {
	case Ambulance:
		lift := smoothProgress((t + .45) / .45)
		s.put(d, "plus", 169, 68-5*wave, .9, -.2)
		s.put(d, "plus", 193, 45+4*wave, .52, .24)
		s.put(d, "stretcher", 180, 160, 1, 0)
		s.put(d, "patient", 180, 132-53*(1-lift)+wave, 1, .025*wave)
		s.put(d, "medbox", 39+3*step, 172, .87, .14+.14*step)
		hand(a, 56, 155, .24)
		hand(a, 114, 156, -.78)
		hand(b, 248, 156, .78)
		hand(b, 304, 159, -.31)
	case Detective:
		for i, pt := range []spot{{154, 79}, {188, 64}, {199, 31}} {
			u := .5 + .5*math.Cos(5*t-float64(i)*1.8)
			s.put(d, "tracks", pt.x, pt.y-4*u, .57+.48*u, -.2+.4*float64(i))
		}
		s.put(d, "folder", 176, 171, 1, 0)
		hand(a, 56, 159, .26)
		d.Push()
		d.Translate(109, 156)
		d.Rotate(-.23 + .21*wave)
		d.Scale(-1, 1)
		s.put(d, "lens", -29, -34, 1.14, 0)
		d.Pop()
		hand(a, 109, 156, .7)
		s.put(d, "notes", 262, 157+wave, 1, .05*wave)
		hand(b, 239, 157, .55)
		hand(b, 290+2*wave, 161+3*math.Cos(t*11), -.35)
	case Magic:
		rise := smoothProgress((t - 1.7) / .65)
		s.put(d, "circle", 180, 177, 1+.06*wave, 0)
		s.put(d, "word", 181, 151-57*rise+6*wave, .52+.48*rise, .08*wave)
		for i, pt := range []spot{{162, 148}, {211, 127}, {150, 64}, {206, 45}} {
			phase := 6*t + float64(i)*1.6
			s.put(d, "spark", pt.x, pt.y-6*math.Sin(phase), .75+.37*math.Cos(phase), .14*wave)
		}
		// Rotate around the palm so the wand never slides out of the grip.
		d.Push()
		d.Translate(121, 156)
		d.Rotate(.42 + .18*wave)
		s.put(d, "wand", 0, -51, 1, 0)
		d.Pop()
		hand(a, 56, 158, .26)
		hand(a, 121, 156, .55)
		s.put(d, "book", 271, 157+2*wave, .95, -.1+.04*wave)
		hand(b, 239, 158+2*wave, .4)
		hand(b, 304, 156+2*wave, -.4)
	case Vault:
		s.put(d, "safe", 178, 156, 1, 0)
		s.put(d, "dial", 178, 156, 1, .8*wave)
		// Feed the page into the slot, masking the part already inside.
		feed := math.Mod(math.Max(0, t-1.7), 2.4)
		y := 99 + 54*smoothProgress((feed-.45)/.92)
		d.DrawRectangle(148, 50, 61, 79)
		d.Clip()
		s.put(d, "doc", 179, y, 1.09*smoothProgress(feed/.18), 0)
		d.ResetClip()
		rail(d, 154, 129, 204, 129, 0x43251f, 4)
		s.put(d, "coin", 138, 180, .96, .2)
		s.put(d, "coin", 206, 56+7*wave, .85, .3+.24*wave)
		s.put(d, "spark", 147, 69, .79+.22*wave, 0)
		s.put(d, "spark", 226, 99, .61-.22*wave, 0)
		s.put(d, "ledger", 69, 156, .85, -.21)
		hand(a, 51, 153, .17)
		tap := smoothProgress(.5 + .5*math.Sin(12*t))
		hand(a, 100-14*tap, 157+4*wave, -.42)
		s.put(d, "coin", 249, 155+4*wave, .85, -.27)
		hand(b, 255, 163+4*wave, .62)
		hand(b, 304, 157, -.35)
	}
}
