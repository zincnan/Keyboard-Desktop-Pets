package pet

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

type Assignment string

const (
	Holding   Assignment = "hold"
	Ambulance Assignment = "aid"
	Printer   Assignment = "print"
	Notebook  Assignment = "summary"
	Binder    Assignment = "merge"
	Scissors  Assignment = "split"
	Garbage   Assignment = "bin"
	Parcel    Assignment = "zip"
	Unpack    Assignment = "unzip"
)

// Work only changes the rendered frame, never the saved outfit or real keys.
func (p *Pose) Work(job Assignment, t float64) {
	p.job = job
	p.Mood = Typing
	p.Listening = false
	p.face.features = faceFeatures{Focus: .76}
	p.face.gaze = spot{.12, .68}
	p.face.signal = noFaceSignal
	if job == Holding {
		p.Input.LeftHand = HandFeedback{spot{962, 650}, NoKey}
		p.Input.RightHand = HandFeedback{spot{706, 650}, NoKey}
		p.face.features = faceFeatures{Doubt: .85}
		p.face.gaze = spot{}
		return
	}
	// Each team shares a uniform. This pose is a copy, so neither automatic
	// choices nor the user's saved accessories are overwritten.
	switch job {
	case Ambulance:
		p.Outfit = Outfit{"nurse-cap", NoAccessory}
	case Printer, Notebook, Binder, Scissors:
		p.Outfit = Outfit{"beret", NoAccessory}
	case Parcel, Unpack, Garbage:
		p.Outfit = Outfit{"hard-hat", NoAccessory}
	}
	if t < .94 {
		p.face.signal = surpriseSignal
		p.face.signalProgress = t / .94
		p.Mood = Greeting
		p.Progress = t / .94
	} else if p.Input.LeftHand.Key == NoKey {
		// Reach each cap, press, then lift before sliding to the next key.
		keys := [...]uint16{0x24, 0x16, 0x31, 0x23, 0x32, 0x25}
		beat := (t - .94) * 4.4
		i := int(beat) % len(keys)
		phase := beat - math.Floor(beat)
		k := physicalKeys[keys[i]]
		prev := keyCenter(physicalKeys[keys[(i+len(keys)-1)%len(keys)]])
		if beat < 1 {
			prev = p.Input.LeftHand.Position
		}
		tip := mixSpot(prev, keyCenter(k), smoothProgress(phase/.62))
		tip.y -= math.Sin(phase*math.Pi*1.5) * 14
		p.Input.LeftHand.Position = tip
		if phase > .62 {
			p.Input.Keys[k] = float32(math.Sin(math.Pi * (phase - .62) / .38))
		}

	}
}

func drawWork(d *gg.Context, job Assignment, c Character) {
	if job == Ambulance {
		d.Push()
		d.Translate(831, 508)
		for _, side := range []float64{-1, 1} {
			d.MoveTo(side*72, -24)
			d.QuadraticTo(side*193, -27, side*233, -94)
			d.MoveTo(side*72, 36)
			d.QuadraticTo(side*201, 16, side*232, -76)
			stroke(d, 0x68433d, 6)
		}
		d.MoveTo(-92, -35)
		d.QuadraticTo(0, -60, 92, -35)
		d.LineTo(87, 36)
		d.QuadraticTo(0, 81, -87, 36)
		d.ClosePath()
		fillStroke(d, 0xc6f2f3, 0x583535, 8)
		for _, y := range []float64{-12, 10, 30} {
			d.MoveTo(-69, y)
			d.QuadraticTo(0, y+8, 69, y)
			stroke(d, 0x71b8c5, 5)
		}
		d.Pop()
	}
	if job == Holding {
		d.Push()
		d.Translate(832, 653)
		d.Scale(4.5, 4.5)
		paper(d, 0, 0)
		d.Pop()
		for _, x := range []float64{715, 949} {
			d.DrawEllipse(x, 655, 34, 29)
			fillStroke(d, seatedStyles[c].palette.fill, officeInk, 8)
		}
	}
}

const officeInk = 0x58362e

func sticker(d *gg.Context, x, y, w, h, r float64, fill uint32) {
	d.DrawRoundedRectangle(x, y, w, h, r)
	fillStroke(d, fill, officeInk, 2.7)
}
func paper(d *gg.Context, x, y float64) {
	sticker(d, x-22, y-18, 44, 36, 5, 0xfffdf1)
	for i, w := range []float64{17, 29, 25, 19} {
		d.DrawLine(x-14, y-10+float64(i)*6, x-14+w, y-10+float64(i)*6)
		stroke(d, []uint32{0xe98465, 0x92b3c5, 0x92b3c5, 0x92b3c5}[i], 2.6)
	}
}
func badge(d *gg.Context, x, y float64) {
	oval(d, x, y, 11, 11, 0xfff9ee, 1)
	d.DrawLine(x-5, y, x+5, y)
	d.DrawLine(x, y-5, x, y+5)
	stroke(d, 0xec625c, 5)
}

// Crew uses each installed pet's original head art and animated face. It is
// drawn on a small independent, click-through window traveling across monitors.
type Crew struct{ heads map[Character]image.Image }

func NewCrew() *Crew {
	r, e := NewRenderer(160, 160)
	if e != nil {
		return nil
	}
	heads := map[Character]image.Image{}
	for _, c := range DesktopCharacters() {
		src := r.DrawIcon(c)
		d := gg.NewContext(160, 160)
		crop := seatedStyles[c].icon
		scale := 160 / float64(crop.Dx())
		d.Push()
		d.Scale(scale, scale)
		d.Translate(-float64(crop.Min.X), -float64(crop.Min.Y))
		d.MoveTo(574, 0)
		d.LineTo(1074, 0)
		d.LineTo(1074, 374)
		d.CubicTo(1126, 520, 1033, 619, 832, 618)
		d.CubicTo(613, 620, 532, 520, 574, 374)
		d.ClosePath()
		d.Clip()
		d.Identity()
		d.DrawImage(src, 0, 0)
		d.Scale(scale, scale)
		d.Translate(-float64(crop.Min.X), -float64(crop.Min.Y))
		d.MoveTo(592, 506)
		d.CubicTo(650, 650, 1006, 652, 1065, 506)
		stroke(d, officeInk, 18)
		d.Pop()
		heads[c] = d.Image()
	}
	return &Crew{heads}
}
func (crew *Crew) head(d *gg.Context, c Character, x, y, w, angle float64) {
	d.Push()
	d.Translate(x, y)
	d.Rotate(angle)
	dx := w * float64(seatedStyles[c].icon.Dx()) / 510
	d.Scale(dx/160, dx/160)
	mid := int(160 * (430 - seatedStyles[c].icon.Min.Y) / seatedStyles[c].icon.Dy())
	d.DrawImage(crew.heads[c], -80, -mid)
	d.Pop()
}

func (crew *Crew) Frame(width, height int, actor Character, job Assignment, t float64, returning, working, reverse bool) *image.RGBA {
	d := gg.NewContext(width, height)
	d.Scale(float64(width)/240, float64(height)/150)
	d.SetLineJoin(gg.LineJoinRound)
	d.SetLineCap(gg.LineCapRound)
	if reverse {
		d.Translate(240, 0)
		d.Scale(-1, 1)
	}
	d.Translate(120, 122)
	if !returning && t < 0 {
		u := smoothProgress((t + .15) / .15)
		d.Scale(.66+.34*u, .66+.34*u)
	}
	if returning && job != Ambulance && t < .26 {
		// Settle the suspension after the direction change.
		d.Translate(0, -3*math.Sin(math.Pi*clamp(t/.26, 0, 1)))
	}
	a, b := actor.Next(), actor.Next().Next()
	bob := math.Sin(18 * t)
	if !job.Flies() || working {
		oval(d, 0, 6, 97, 8, 0x532e23, .17)
	}
	if working || returning && job == Ambulance {
		for i, c := range []Character{a, b} {
			side := float64(2*i - 1)
			d.Push()
			stance := smoothProgress((t - 1.7) / .24)
			if job == Ambulance {
				stance = smoothProgress((t + .45) / .23)
			}
			d.Translate((54+15*stance)*side, bob*side*2)
			if !working {
				d.Rotate(.04 * side * math.Sin(13*t))
			}

			if working {
				d.Translate(0, -5*math.Max(0, math.Sin((t-1.7)*6)))
			}
			palette := seatedStyles[c].palette
			for _, leg := range []float64{-1, 1} {
				d.DrawEllipse(leg*(10+4*math.Sin(t*14)), -2+leg*4*bob, 8, 6)
				fillStroke(d, palette.fill, officeInk, 2.5)
			}
			d.DrawEllipse(0, -20, 21, 20)
			fillStroke(d, palette.fill, officeInk, 2.8)
			crew.head(d, c, 0, -44, 66, .06*side*bob)
			reach := .5 + .5*math.Sin(5*t+side)
			if job == Ambulance {
				reach = 0
			}
			d.DrawEllipse(-side*(20+6*reach), -20-6*reach, 7+3*reach, 6)
			fillStroke(d, palette.fill, officeInk, 2.5)
			d.Pop()
		}
		tool(d, job, t)
		if working && t >= 1.7 && t <= 2.16 {
			u := (t - 1.7) / .46
			for _, side := range []float64{-1, 1} {
				star(d, side*(47+45*u), -66-22*math.Sin(math.Pi*u), 7*(1-u), 0xffc654, 1-u)
			}
		}
	} else {
		if job.Flies() {
			crew.helicopter(d, a, b, job, t, returning)
		} else {
			crew.truck(d, a, b, job, t, returning)
		}
	}
	return d.Image().(*image.RGBA)
}
func tool(d *gg.Context, job Assignment, t float64) {
	phase := (1 - math.Cos(5*t)) / 2
	switch job {
	case Ambulance:
		sticker(d, -55, -22, 110, 7, 3, 0xf9a496)
		for _, x := range []float64{-32, 32} {
			sticker(d, x-3, -15, 6, 11, 2, 0xfadbb3)
			oval(d, x, -4, 5, 5, officeInk, 1)
		}
		lift := smoothProgress((t + .45) / .45)
		y := -41 - 2*phase - 49*(1-lift)
		paper(d, 0, y)
		badge(d, 0, y)
	case Printer:
		paper(d, 0, -45+12*phase)
		sticker(d, -38, -41, 76, 36, 7, 0xa1cdd6)
		sticker(d, -29, -26, 58, 7, 2, 0x72717c)
		oval(d, 27, -33, 3, 3, 0xffdf76, 1)
		sticker(d, -22, -21, 44, 6+19*phase, 2, 0xfff8e6)
	case Scissors:
		paper(d, 0, -27)
		for _, side := range []float64{-1, 1} {
			d.Push()
			d.Translate(5, -36)
			d.Rotate(side * (.12 + .48*phase))
			d.DrawLine(-19, 0, 28, 0)
			stroke(d, officeInk, 7)
			d.DrawLine(-19, 0, 28, 0)
			stroke(d, 0xe5f5f4, 3)
			d.DrawCircle(-23, 0, 6)
			fillStroke(d, 0xf58c75, officeInk, 2.5)
			d.Pop()
		}
	case Binder, Notebook:
		paper(d, -5, -20)
		paper(d, 2, -27-5*phase)
		if job == Binder {
			sticker(d, -29, -54+10*phase, 13, 43, 5, 0xfba77a)
		} else {
			d.DrawCircle(10+8*phase, -34, 14)
			fillStroke(d, 0xb1e4eb, officeInk, 3)
			d.DrawLine(20+8*phase, -24, 33+8*phase, -11)
			stroke(d, officeInk, 6)
		}
	case Garbage:
		phase = smoothProgress((t - 1.8) / .83)
		paper(d, 0, -75+60*phase)
		sticker(d, -26, -41, 52, 40, 6, 0x8fcdb8)
		sticker(d, -31, -54+10*phase, 62, 8, 3, 0xcbe8cd)
		for _, x := range []float64{-12, 0, 12} {
			d.DrawLine(x, -31, x, -12)
			stroke(d, 0x589380, 3)
		}
	default:
		if job == Unpack {
			phase = 1 - phase
		}
		paper(d, 0, -51+28*phase)
		sticker(d, -29, -36, 58, 36, 4, 0xf7b572)
		for _, side := range []float64{-1, 1} {
			d.Push()
			d.Translate(side*29, -36)
			d.Rotate(side * (phase - 1) * 1.9)
			sticker(d, min(0, -side*29), -4, 29, 7, 2, 0xffd195)
			d.Pop()
		}
		sticker(d, -6, -35, 12, 21, 1, 0xffefc3)
	}
	star(d, 34, -62, 4+4*phase, 0xffc84d, 1)
}
