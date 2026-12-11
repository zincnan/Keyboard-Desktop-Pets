package pet

import (
	"math"

	"github.com/fogleman/gg"
)

type armPalette struct {
	fill, ink, light uint32
}

func drawArms(d *gg.Context, character Character, p Pose, mouse spot) {
	leftTip := leftPaw(p, character)
	rightTip := p.Input.RightHand.Position
	if rightTip == (spot{}) {
		rightTip = mouseHand(mouse, max(p.Input.Buttons[Left], p.Input.Buttons[Right]))
	}
	if p.Input.RightHand.Key != NoKey {
		rightTip.y--
	}
	if style, ok := seatedStyles[character]; ok {
		drawSeatedArms(d, style, leftTip, rightTip, seatedHasSnack(p))
		return
	}

	sleeve := armPalette{0x435784, 0x27243e, 0x879aba}
	leftShoulder, rightShoulder := spot{976, 557}, spot{713, 559}
	drawArm(d, rightShoulder, rightTip, 26, 23, -22, sleeve)
	drawArm(d, leftShoulder, leftTip, 25, 19, 19, sleeve)
	drawCuff(d, leftShoulder, leftTip, 19, sleeve)
	drawCuff(d, rightShoulder, rightTip, 23, sleeve)
	drawMouseFingers(d, rightTip, p.Input, sleeve.ink)
}

func leftPaw(p Pose, character Character) spot {
	hand := p.Input.LeftHand.Position
	if hand == (spot{}) {
		hand = restingLeftHand(character)
	}
	if p.Input.LeftHand.Key != NoKey {
		hand.y--
		return hand
	}
	hop := math.Sin(math.Pi * p.Progress)
	style, seated := seatedStyles[character]
	switch p.Mood {
	case Greeting:
		if seated {
			return seatedWaveHand(hand, style.wave, p.Progress)
		}
		hand.x += hop * (33 + math.Sin(p.Progress*26)*24)
		hand.y -= hop * 126
	case Snack:
		if seated {
			return seatedSnackHand(hand, style.bite, p.Progress)
		}
		hand.x -= hop * 61
		hand.y -= hop * 119
	case Curious:
		hand.y -= hop * 33
	case Dragged:
		hand.x -= 45
		hand.y += 24
	case Sleeping:
		hand.y += math.Sin(p.Time*2)*3 + 12
	}
	return hand
}

func drawMouseFingers(d *gg.Context, mouseTip spot, input InputFeedback, ink uint32) {
	for _, finger := range []struct {
		x    float64
		kind MouseButton
	}{{mouseTip.x + 20, Left}, {mouseTip.x - 19, Right}} {
		depth := input.Buttons[finger.kind]
		if depth > .10 {
			d.MoveTo(finger.x-6, mouseTip.y-14+depth*5)
			d.QuadraticTo(finger.x, mouseTip.y-19+depth*5, finger.x+5, mouseTip.y-12+depth*5)
			stroke(d, ink, 3.4)
		}
	}
}

func drawArm(d *gg.Context, shoulder, tip spot, rootRadius, tipRadius, bend float64, palette armPalette) {
	dx, dy := tip.x-shoulder.x, tip.y-shoulder.y
	length := math.Max(1, math.Hypot(dx, dy))
	direction := spot{dx / length, dy / length}
	normal := spot{-direction.y, direction.x}
	// The round wrist reaches the target and the rest of the arm follows through a curved elbow.
	start := shoulder
	end := spot{tip.x - direction.x*tipRadius*.67, tip.y - direction.y*tipRadius*.67}
	offset := func(p spot, direction spot, amount float64) spot {
		return spot{p.x + direction.x*amount, p.y + direction.y*amount}
	}
	s0, s1 := offset(start, normal, rootRadius), offset(start, normal, -rootRadius)
	e0, e1 := offset(end, normal, tipRadius), offset(end, normal, -tipRadius)
	front0, front1 := offset(e0, direction, tipRadius*1.27), offset(e1, direction, tipRadius*1.27)
	curve := bend * clamp((length-45)/185, 0, 1)
	control := func(a, b spot, t, amount float64) spot {
		return offset(spot{blend(a.x, b.x, t), blend(a.y, b.y, t)}, normal, curve*amount)
	}
	sh0, sh1 := control(s0, e0, .29, 1), control(s0, e0, .77, .48)
	st0, st1 := control(s1, e1, .77, .7), control(s1, e1, .29, 1.15)
	d.MoveTo(s0.x, s0.y)
	d.CubicTo(sh0.x, sh0.y, sh1.x, sh1.y, e0.x, e0.y)
	d.CubicTo(front0.x, front0.y, front1.x, front1.y, e1.x, e1.y)
	d.CubicTo(st0.x, st0.y, st1.x, st1.y, s1.x, s1.y)
	// The shoulder edge is covered by the body color to avoid a cut line on the chest.
	d.SetColor(rgba(palette.fill, 1))
	d.FillPreserve()
	stroke(d, palette.ink, 8.4)
	d.DrawEllipse(end.x, end.y-4, tipRadius*.57, tipRadius*.41)
	d.SetColor(rgba(palette.light, .28))
	d.Fill()
}

func unitDirection(from, to spot) spot {
	dx, dy := to.x-from.x, to.y-from.y
	length := math.Max(1, math.Hypot(dx, dy))
	return spot{dx / length, dy / length}
}

func flanks(center, direction spot, radius float64) (spot, spot) {
	dx, dy := -direction.y*radius, direction.x*radius
	return spot{center.x + dx, center.y + dy}, spot{center.x - dx, center.y - dy}
}

func drawCuff(d *gg.Context, shoulder, tip spot, radius float64, palette armPalette) {
	angle := math.Atan2(tip.y-shoulder.y, tip.x-shoulder.x)
	d.Push()
	d.Translate(tip.x, tip.y)
	d.Rotate(angle)
	d.DrawEllipse(-radius*.64, 0, radius*.66, radius*.93)
	fillStroke(d, 0xffe9d8, palette.ink, 4.1)
	d.MoveTo(-radius*1.17, -radius*.77)
	d.QuadraticTo(-radius*1.40, 0, -radius*1.17, radius*.77)
	stroke(d, 0xc0d3ee, 4.0)
	d.Pop()
}

func drawSeatedFace(d *gg.Context, style seatedStyle, p Pose) {
	phase := math.Mod(p.Time+4.5, 5.6)
	if phase < 5.42 && p.Mood != Sleeping && p.Mood != Yawn {
		return
	}
	if p.Mood == Yawn && (p.Progress < .27 || p.Progress > .77) {
		return
	}
	for i, pos := range style.eyes {
		x, y := pos.x, pos.y
		magnitude := style.eyeCover.x / 33
		oval(d, x, y, style.eyeCover.x, style.eyeCover.y, style.eyeTint[i], 1)
		d.MoveTo(x-20*magnitude, y+5)
		d.QuadraticTo(x, y+21*magnitude, x+20*magnitude, y+5)
		stroke(d, style.palette.ink, 7)
	}
}

func drawSceneEffects(d *gg.Context, character Character, p Pose) {
	tint := uint32(0xffb951)
	if character == Fish {
		tint = 0x80ccef
	}
	switch p.Mood {
	case Greeting, Waking:
		t := p.Progress
		for i := 0; i < 4; i++ {
			x := 1020 + float64(i)*44 + t*34
			y := 365 + math.Sin(float64(i)*2)*66 - t*37
			star(d, x, y, (11+float64(i)*2)*math.Sin(t*math.Pi), tint, .9)
		}
	case Snack:
		if character == Fish && p.Input.LeftHand.Key == NoKey {
			hand := leftPaw(p, character)
			x, y := hand.x+16, hand.y-22
			oval(d, x, y, 13, 12, 0xffae6d, .95)
			oval(d, x+3, y-10, 8, 3.4, 0x9fa869, .95)
		}
	case Sleeping:
		for i := 0; i < 3; i++ {
			t := math.Mod(p.Time*.47+float64(i)*.28, 1)
			d.Push()
			d.Translate(1030+t*135, 336-t*145)
			d.Scale(.75+t*.52, .75+t*.52)
			d.Rotate(-.13)
			d.MoveTo(-12, -12)
			d.LineTo(12, -12)
			d.LineTo(-12, 12)
			d.LineTo(12, 12)
			d.SetColor(rgba(tint, math.Sin(t*math.Pi)))
			x0, _ := d.TransformPoint(0, 0)
			x1, _ := d.TransformPoint(1, 0)
			d.SetLineWidth((x1 - x0) * 5)
			d.Stroke()
			d.Pop()
		}
	}
}
