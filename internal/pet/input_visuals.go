package pet

import (
	"math"

	"github.com/fogleman/gg"
)

const boardTint = 0xd7a28a

func drawKeyboard(d *gg.Context) {
	keyShape(d, -.28, -.29, layoutWidth+.56, layoutDepth+.58, .37, 14)
	d.SetColor(rgba(0x4d241a, .18))
	d.Fill()
	keyShape(d, -.27, -.27, layoutWidth+.54, layoutDepth+.54, .36, 8)
	fillStroke(d, 0x835443, 0x422725, 5)
	keyShape(d, -.27, -.27, layoutWidth+.54, layoutDepth+.54, .36, 0)
	fillStroke(d, boardTint, 0x422725, 4)

	for _, k := range keyboard {
		drawKey(d, k, 0, Usagi)
	}
}

func drawActiveKeys(d *gg.Context, character Character, p InputFeedback) {
	for i, depth := range p.Keys {
		if depth > .035 {
			drawKey(d, keyboard[i], float64(depth), character)
		}
	}
}

func drawKey(d *gg.Context, k keycap, depth float64, character Character) {
	const gap = .068
	x, y, w, h := k.x+gap, k.y+gap, k.w-2*gap, k.h-2*gap
	travel := depth * 4
	keyShape(d, x, y, w, h, .095, 4)
	d.SetColor(rgba(0x916151, 1))
	d.Fill()
	if travel > 0 {
		// Erase the idle rim before drawing the depressed face lower on the base.
		keyShape(d, x-.037, y-.025, w+.075, h+.055, .105, -.5)
		d.SetColor(rgba(boardTint, 1))
		d.Fill()
	}
	keyShape(d, x, y, w, h, .12, travel)
	tint := uint32(0xfff2d5)
	if k.accent {
		tint = 0xe9ab92
	}
	if depth > .12 {
		tint = 0xf4af64
		if character == Fish {
			tint = 0xa3d6ef
		}
	}
	fillStroke(d, tint, 0x9a6253, 1.45)

	center := keyboardProjection(k.x+k.w*.5, k.y+k.h*.5)
	d.Push()
	d.Translate(center.x, center.y+travel)
	d.Rotate(legendAngle(k))
	sx := 1.0
	if textWidth, _ := d.MeasureString(k.label); textWidth > 24*k.w {
		sx = 24 * k.w / textWidth
	}
	d.Scale(sx, 1)
	d.SetColor(rgba(0x673d37, 1))
	d.DrawStringAnchored(k.label, 0, 0, .5, .52)
	d.Pop()
}

func keyShape(d *gg.Context, x, y, w, h, radius, offset float64) {
	p := func(x, y float64) (float64, float64) {
		pos := keyboardProjection(x, y)
		return pos.x, pos.y + offset
	}
	d.MoveTo(p(x+radius, y))
	d.LineTo(p(x+w-radius, y))
	a, b := p(x+w, y)
	c, f := p(x+w, y+radius)
	d.QuadraticTo(a, b, c, f)
	d.LineTo(p(x+w, y+h-radius))
	a, b = p(x+w, y+h)
	c, f = p(x+w-radius, y+h)
	d.QuadraticTo(a, b, c, f)
	d.LineTo(p(x+radius, y+h))
	a, b = p(x, y+h)
	c, f = p(x, y+h-radius)
	d.QuadraticTo(a, b, c, f)
	d.LineTo(p(x, y+radius))
	a, b = p(x, y)
	c, f = p(x+radius, y)
	d.QuadraticTo(a, b, c, f)
	d.ClosePath()
}

func drawMouse(d *gg.Context, at spot, p InputFeedback) {
	x, y := at.x, at.y
	oval(d, x+2, y+47, 63, 15, 0x755040, .19)
	d.Push()
	d.Translate(x, y)
	d.MoveTo(-65, 4)
	d.CubicTo(-63, -37, -38, -65, 0, -64)
	d.CubicTo(40, -62, 67, -33, 65, 9)
	d.CubicTo(63, 50, 36, 53, 2, 55)
	d.CubicTo(-34, 55, -67, 43, -65, 4)
	d.ClosePath()
	fillStroke(d, 0xb8c786, 0x452822, 8)

	for _, side := range []struct {
		sign   float64
		button MouseButton
	}{{-1, Right}, {1, Left}} {
		h := side.sign
		press := p.Buttons[side.button]
		d.MoveTo(3*h, 16+press*4)
		d.LineTo(h*60, 10+press*4)
		d.CubicTo(h*62, 34, h*39, 48, h*4, 50)
		d.ClosePath()
		fill := uint32(0xc9d69b)
		if press > .15 {
			fill = 0xe2edaa
		}
		fillStroke(d, fill, 0x452822, 4.5)
	}
	d.DrawRoundedRectangle(-11, -6, 22, 29, 10)
	fillStroke(d, 0xebedbb, 0x452822, 4.6)
	phase := math.Mod(p.WheelTravel, 6)
	for i := 0; i < 5; i++ {
		lineY := -4 + float64(i)*5.7 + phase
		if lineY > -2 && lineY < 20 {
			d.DrawLine(-4.5, lineY, 4.5, lineY)
			stroke(d, 0x6f7651, 1.9)
		}
	}
	if p.Buttons[Middle] > .15 || p.WheelPulse > .07 {
		oval(d, 0, 8, 5, 6, 0xfff8d2, math.Max(p.Buttons[Middle], p.WheelPulse)*.66)
	}
	for i, kind := range []MouseButton{Back, Forward} {
		oval(d, -59, -9-float64(i)*12, 4.5, 5.5, 0xf9efb5, .30+.70*p.Buttons[kind])
	}
	d.Pop()
}
