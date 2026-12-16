package pet

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func (job Assignment) Flies() bool { return job == Notebook || job == Scissors || job == Magic }

func rail(d *gg.Context, x, y, x2, y2 float64, c uint32, w float64) {
	d.DrawLine(x, y, x2, y2)
	stroke(d, c, w)
}

func wheel(d *gg.Context, x float64, t float64) {
	d.Push()
	d.Translate(x, -9)
	d.Rotate(25 * smoothProgress(t/1.65))
	d.DrawCircle(0, 0, 15)
	fillStroke(d, 0x48404c, officeInk, 3.2)
	d.DrawCircle(0, 0, 9)
	fillStroke(d, 0xffdfa5, officeInk, 2.4)
	oval(d, 0, 0, 3, 3, 0xb7856e, 1)
	for range 3 {
		d.Rotate(math.Pi * 2 / 3)
		oval(d, 0, 6, 1.6, 1.6, 0x874d3c, 1)
	}
	d.Pop()
}

func (crew *Crew) truck(d *gg.Context, driver, passenger Character, job Assignment, t float64, loaded bool) {
	ride := math.Sin(math.Pi * clamp(t/1.65, 0, 1))
	suspension := math.Sin(20*t) * 1.35 * ride
	d.Push()
	d.Translate(0, suspension)
	d.Rotate(.024 * math.Sin(2*math.Pi*clamp(t/1.65, 0, 1)))
	paint, trim, panel := uint32(0xffbe60), uint32(0xdb6944), uint32(0xffde95)
	switch job {
	case Ambulance:
		paint, trim, panel = 0xfff9eb, 0xf36867, 0xfff9eb
	case Printer:
		paint, trim, panel = 0xa1dbef, 0x578ab0, 0xe7f5fa
	case Garbage:
		paint, trim, panel = 0xffdb7b, 0xe08140, 0x8ed2a8
	case Binder:
		paint, trim, panel = 0xd2bcf3, 0x9577cc, 0xfff1dc
	case Unpack:
		paint, trim, panel = 0x94d6d0, 0x488e9f, 0xffebbb
	}
	// Long rear box, short bonnet and raked windshield make the heading clear
	// even when the entire vehicle is only a hundred screen pixels wide.
	sticker(d, -99, -33, 199, 20, 7, trim)
	if loaded || t > 1.65 {
		d.Push()
		lift := 1.
		if !loaded {
			lift = smoothProgress((t - 1.65) / .45)
		}
		d.Translate(-62, -48-49*lift-3*math.Cos(4*t)*ride)
		d.Rotate(-.13)
		paper(d, 0, 0)
		d.Pop()
	}
	switch job {
	case Garbage:
		d.MoveTo(-106, -75)
		d.LineTo(-30, -75)
		d.LineTo(-30, -25)
		d.LineTo(-92, -25)
		d.ClosePath()
		fillStroke(d, panel, officeInk, 3)
		sticker(d, -110, -79, 83, 9, 4, 0x4c9582)
		for _, x := range []float64{-89, -79, -47} {
			rail(d, x, -62, x+5, -36, 0x59a38b, 4)
		}
		oval(d, -64, -50, 11, 11, 0xfff9dc, 1)
		d.MoveTo(-71, -44)
		d.QuadraticTo(-73, -58, -56, -58)
		d.QuadraticTo(-54, -43, -71, -44)
		fillStroke(d, 0x65b980, 0x40796d, 1.6)
	case Parcel, Unpack:
		for _, box := range []struct{ x, y, w, h float64 }{{-100, -58, 36, 33}, {-62, -65, 34, 40}, {-87, -89, 44, 30}} {
			sticker(d, box.x, box.y, box.w, box.h, 3, 0xf8ba75)
			sticker(d, box.x+box.w/2-4, box.y, 8, 12, 1, 0xffe6a3)
		}
		sticker(d, -104, -41, 82, 18, 4, panel)
		rail(d, -97, -34, -36, -34, trim, 2)
	default:
		sticker(d, -101, -88, 82, 66, 9, panel)
		rail(d, -92, -80, -29, -80, 0xffffff, 3)
		sticker(d, -101, -41, 81, 13, 3, trim)
		d.Push()
		d.Translate(-62, -57)
		d.Scale(.67, .67)
		if job == Binder {
			paper(d, -5, 1)
		}
		paper(d, 4, -3)
		d.Pop()
		sticker(d, -103, -31, 8, 10, 2, 0xff7566)
	}
	// Windscreen, dashboard, side door and small steering wheel.
	d.MoveTo(-27, -25)
	d.LineTo(-27, -74)
	d.QuadraticTo(-26, -85, -15, -85)
	d.LineTo(49, -85)
	d.QuadraticTo(63, -85, 69, -72)
	d.LineTo(82, -48)
	d.LineTo(99, -44)
	d.QuadraticTo(108, -42, 108, -31)
	d.LineTo(108, -22)
	d.QuadraticTo(105, -16, 94, -16)
	d.LineTo(-27, -16)
	d.ClosePath()
	fillStroke(d, paint, officeInk, 3.2)
	d.MoveTo(-18, -44)
	d.LineTo(-18, -70)
	d.QuadraticTo(-18, -77, -10, -77)
	d.LineTo(48, -77)
	d.QuadraticTo(57, -77, 61, -69)
	d.LineTo(73, -44)
	d.ClosePath()
	fillStroke(d, 0xbfe4eb, officeInk, 2.4)
	rail(d, 51, -74, 68, -47, 0xf6fdfc, 4)
	crew.head(d, passenger, 1, -56, 43, .03*math.Sin(6*t))
	crew.head(d, driver, 42, -56, 43, -.035*math.Sin(9*t))
	rail(d, 58, -41, 65, -50, officeInk, 4)
	rail(d, 60, -52, 68, -46, officeInk, 4)
	sticker(d, -26, -45, 87, 26, 4, paint)
	rail(d, 18, -43, 18, -21, officeInk, 2)
	rail(d, -26, -34, 68, -34, trim, 7)
	rail(d, 25, -39, 33, -39, officeInk, 2.4)
	d.DrawEllipse(51, -44, 6, 4)
	fillStroke(d, seatedStyles[driver].palette.fill, officeInk, 2)
	sticker(d, 75, -58, 9, 15, 4, trim)
	sticker(d, 96, -39, 11, 12, 4, 0xffeb9a)
	oval(d, 102, -35, 2.6, 2.6, 0xffffeb, 1)
	sticker(d, 85, -23, 25, 8, 3, 0xffe7bf)
	sticker(d, -105, -24, 26, 8, 3, 0xffe7bf)
	if job == Garbage {
		bright := .5 + .5*math.Sin(15*t)
		oval(d, 22, -95, 21, 17, trim, .34*bright)
		sticker(d, 10, -98, 24, 12, 5, trim)
		oval(d, 16, -94, 3, 2, 0xffffdb, .35+.65*bright)
		rail(d, 9, -86, 35, -86, officeInk, 4)
		if bright > .5 {
			for i := range 3 {
				rail(d, 7+float64(i)*15, -102, 4+float64(i)*18, -107, 0xffb547, 3)
			}
		}
	}
	d.Pop()
	for _, x := range []float64{-65, 70} {
		d.DrawArc(x, -10, 18, math.Pi, 2*math.Pi)
		stroke(d, officeInk, 5)
		wheel(d, x, t)
	}
	for i := range 3 {
		u := math.Mod(math.Max(0, t)*3+float64(i)/3, 1)
		oval(d, -99-u*17, -5-u*8, 3+3*u, 2+3*u, 0xffefd3, ride*(1-u))
	}
}

func (crew *Crew) helicopter(d *gg.Context, driver, passenger Character, job Assignment, t float64, loaded bool) {
	paint, trim := uint32(0x85cddd), uint32(0x377f99)
	if job == Scissors {
		paint, trim = 0xffb284, 0xdc6753
	}
	u := clamp(t/1.65, 0, 1)
	air := math.Sin(math.Pi * u)
	d.Push()
	d.Translate(0, -1.8*math.Sin(8*t)*air)
	d.Rotate(.057 * math.Sin(2*math.Pi*u))
	// Landing skids and tail boom.
	for _, x := range []float64{0, 55} {
		rail(d, x, -30, x-6, -10, officeInk, 5)
	}
	d.MoveTo(-26, -9)
	d.LineTo(72, -9)
	d.QuadraticTo(82, -9, 84, -15)
	stroke(d, officeInk, 5)
	d.MoveTo(-24, -56)
	d.LineTo(-81, -67)
	d.LineTo(-94, -89)
	d.LineTo(-104, -88)
	d.LineTo(-99, -54)
	d.LineTo(-27, -35)
	d.ClosePath()
	fillStroke(d, paint, officeInk, 3)
	rail(d, -77, -64, -79, -51, 0xfff3d2, 6)
	d.Push()
	d.Translate(-94, -61)
	d.Rotate(t * 27)
	for range 3 {
		rail(d, 0, 0, 17, 0, officeInk, 6)
		rail(d, 12, 0, 17, 0, 0xffbd55, 3)
		d.Rotate(2 * math.Pi / 3)
	}
	d.DrawCircle(0, 0, 5)
	fillStroke(d, 0xffe9b9, officeInk, 2)
	d.Pop()
	rail(d, 16, -84, 16, -104, officeInk, 6)
	sticker(d, -6, -92, 45, 14, 6, trim)
	d.MoveTo(-36, -52)
	d.QuadraticTo(-36, -84, -2, -84)
	d.LineTo(43, -84)
	d.CubicTo(76, -84, 108, -49, 91, -33)
	d.QuadraticTo(78, -19, 36, -19)
	d.LineTo(0, -19)
	d.QuadraticTo(-36, -19, -36, -52)
	d.ClosePath()
	fillStroke(d, paint, officeInk, 3.5)
	d.MoveTo(-24, -46)
	d.QuadraticTo(-28, -77, -3, -77)
	d.LineTo(39, -77)
	d.QuadraticTo(70, -77, 86, -46)
	d.ClosePath()
	fillStroke(d, 0xd9f5f6, officeInk, 2.5)
	crew.head(d, passenger, -1, -58, 43, .07*math.Sin(6*t))
	crew.head(d, driver, 44, -58, 43, -.05*math.Sin(7*t))
	rail(d, 20, -76, 20, -45, officeInk, 3)
	rail(d, 69, -60, 77, -51, 0xffffff, 3)
	rail(d, -23, -45, 86, -45, officeInk, 3)
	rail(d, -18, -34, 58, -34, trim, 7)
	oval(d, 83, -36, 5, 4, 0xffefab, 1)
	if loaded || t > 1.65 {
		rail(d, -46, -40, -62, -23, officeInk, 2)
		d.Push()
		lift := 1.
		if !loaded {
			lift = smoothProgress((t - 1.65) / .45)
		}
		d.Translate(-61, 9-27*lift)
		d.Rotate(-.14 + .08*math.Sin(7*t))
		d.Scale(.85, .85)
		paper(d, 0, 0)
		d.Pop()
	}
	// Foreshortened main rotor projected into the plane of the screen.
	oval(d, 16, -103, 85, 5, 0xceeef8, .32)
	for range 2 {
		x, y := 84*math.Cos(t*22), 4*math.Sin(t*22)
		rail(d, 16-x, -103-y, 16+x, -103+y, officeInk, 4)
		rail(d, 16+x*.87, -103+y*.87, 16+x, -103+y, 0xffda78, 3)
		t += math.Pi / 44
	}
	sticker(d, 8, -108, 16, 9, 4, 0xffe7b4)
	d.Pop()
}

// Journey keeps movement, loading, turning and unloading on one clock. The
// pickup and delivery poses briefly overlap while the vehicle is stationary.
func (crew *Crew) Journey(width, height int, actor Character, job Assignment, t float64, outLeft, backLeft bool) *image.RGBA {
	outbound := func() *image.RGBA { return crew.Frame(width, height, actor, job, t-.7, false, false, outLeft) }
	inbound := func() *image.RGBA { return crew.Frame(width, height, actor, job, t-2.8, true, false, backLeft) }
	finish := func() *image.RGBA { return crew.Frame(width, height, actor, job, t-2.8, true, true, false) }
	pickup := 2.8
	if job == Ambulance {
		pickup = 2.35
	}
	switch {
	case t < pickup:
		return outbound()
	case t < pickup+.14:
		return mixFrames(outbound(), inbound(), smoothProgress((t-pickup)/.14))
	case job == Ambulance || t < 4.5:
		// The stretcher is already carried by both attendants. Keep them on
		// the same sides when they stop, including on a leftward return.
		return inbound()
	case t < 4.68:
		return mixFrames(inbound(), finish(), smoothProgress((t-4.5)/.18))
	default:
		return finish()
	}
}

func mixFrames(from, to *image.RGBA, amount float64) *image.RGBA {
	weight := int(amount * 256)
	for i, v := range from.Pix {
		from.Pix[i] = byte((int(v)*(256-weight) + int(to.Pix[i])*weight + 128) >> 8)
	}
	return from
}
