package pet

import (
	"math"

	"github.com/fogleman/gg"
)

type teammate struct {
	character  Character
	head, coat string
}

// Preserve the gallery's role order when the player changes the desk pet.
func teammates(actor Character, job Assignment) [2]teammate {
	var pair [2]teammate
	n := 0
	for _, c := range DesktopCharacters() {
		if c == actor {
			continue
		}
		role := [2]string{"1", "2"}[n]
		pair[n] = teammate{c, string(job) + "-" + role + "-" + string(c), string(job) + "-coat" + role}
		n++
		if n == len(pair) {
			break
		}
	}
	return pair
}

func (s teamSprites) draw(d *gg.Context, actor Character, job Assignment, t float64, returning, working bool) {
	// Share one 360 x 225 design space between the ride, pickup and tools.
	d.Scale(2.0/3, 2.0/3)
	d.Translate(-180, -179)
	pair := teammates(actor, job)
	if working || (job == Ambulance && returning) {
		s.work(d, job, pair, t, !working)
		return
	}
	u := clamp(t/1.65, 0, 1)
	speed := math.Sin(math.Pi * u)
	// During the stop the document rises into view, then travels back with us.
	load := smoothProgress((t - 1.65) / .4)
	if returning {
		load = 1
	}
	if job == Magic {
		s.broom(d, pair, t, speed, load)
		return
	}
	oval(d, 181, 196, 152, 8, 0x56352c, .16)
	d.Push()
	d.Translate(180, 150+1.7*math.Sin(19*t)*speed)
	d.Rotate(.02 * math.Sin(math.Pi*2*u))
	d.Translate(-180, -150)
	s.put(d, string(job)+"-rear", 0, 0, 1, 0)
	nod := .045 * math.Sin(7*t)
	if job == Detective {
		s.put(d, pair[0].head, 113, 95, .72, nod)
		s.put(d, pair[1].head, 187, 95, .7, -nod)
	} else {
		s.put(d, pair[0].head, 191, 103, .55, nod)
		s.put(d, pair[1].head, 253, 103, .55, -nod)
	}
	s.put(d, string(job)+"-front", 0, 0, 1, 0)
	switch job {
	case Ambulance:
		s.put(d, "siren", 206, 50, 1.04, 0)
		bright := .5 + .5*math.Cos(15*t)
		oval(d, 206, 39, 29, 23, 0xff4846, .28*bright)
		oval(d, 206, 41, 11, 9, 0xffefad, .74*bright)
		s.put(d, "plus", 311, 81, .65+.15*bright, .18)
		s.put(d, "plus", 327, 61, .52-.15*bright, -.21)
	case Detective:
		s.put(d, "spark", 336, 103, .74+.22*math.Sin(7*t), 0)
	case Vault:
		s.put(d, "spark", 127, 42, .72+.25*math.Cos(6*t), 0)
		s.put(d, "spark", 310, 77, .9+.26*math.Sin(6*t), 0)
	}
	if load > 0 && job != Ambulance {
		y := 60.0
		if job == Detective {
			y = 98
		}
		s.put(d, "doc", 64, y-31*load, .82*load, -.13+.06*math.Sin(8*t))
	}
	d.Pop()
	for _, x := range []float64{81, 274} {
		s.put(d, "wheel", x, 172, 1, 25*smoothProgress(u))
	}
	for i := range 3 {
		phase := math.Mod(math.Max(t, 0)*3+float64(i)/3, 1)
		oval(d, 35-23*phase, 184-10*phase, 5+4*phase, 3+3*phase, 0xf1d5ad, speed*(1-phase))
	}
}

func limb(d *gg.Context, c Character, x, y, w, h, angle float64) {
	d.Push()
	d.Translate(x, y)
	d.Rotate(angle)
	d.DrawEllipse(0, 0, w, h)
	fillStroke(d, seatedStyles[c].palette.fill, 0x43251f, 3)
	d.Pop()
}

func (s teamSprites) broom(d *gg.Context, pair [2]teammate, t, speed, load float64) {
	oval(d, 189, 207, 100-34*speed, 5, 0x583932, .14*(1-speed))
	d.Translate(180, 139-4*math.Sin(6*t)*speed)
	d.Rotate(.042 * math.Sin(4*t) * speed)
	d.Translate(-180, -139)
	s.put(d, "trail", -3*math.Sin(t*9), 0, 1, 0)
	for i := range 5 {
		v := math.Mod(math.Max(t, 0)*1.4+float64(i)/5, 1)
		s.put(d, "spark", 106-92*v, 115+19*math.Sin(9*v+4*t), .8*math.Sin(math.Pi*v), v)
	}
	s.put(d, "star", 306, 60, .86+.1*math.Cos(8*t), -.2)
	s.put(d, "star", 42, 93, .62, -.24)
	s.put(d, "spark", 319, 155, .73, 0)
	s.put(d, "spark", 274, 181, .74, 0)
	// The feet straddle the same shaft. The near knee, robe and hand stay
	// attached to the seat as the far foot swings behind it.
	seat := func(i int) {
		d.Push()
		if i == 0 {
			d.Translate(143, 158)
			d.Scale(.8, .8)
		} else {
			d.Translate(236, 139)
			d.Scale(.84, .84)
		}
		d.Rotate(-.199)
	}
	for i, r := range pair {
		seat(i)
		limb(d, r.character, 17, 10, 9, 13, -.43+.15*math.Sin(8*t+float64(i)))
		d.Pop()
	}
	s.put(d, "broom", 0, 0, 1, 0)
	if load > 0 {
		s.put(d, "doc", 67, 163-20*load, .76*load, -.24+.1*math.Cos(5*t))
	}
	for i, r := range pair {
		seat(i)
		phase := t*7 + float64(i)
		s.put(d, [2]string{"cape1", "cape2"}[i], 0, 0, 1, .025*math.Sin(phase))
		foot := "foot1"
		if r.character != Usagi {
			foot = "foot2"
		}
		s.put(d, foot, 0, 0, 1, .15*math.Sin(phase))
		s.put(d, r.head, 15, -61+1.3*math.Sin(phase), 1, .14+.12*float64(i)+.032*math.Cos(phase))
		limb(d, r.character, 36, -2, 8, 10, .28)
		d.Pop()
	}
	s.put(d, "spark", 337, 83, 1+.25*math.Sin(9*t), 0)
}
