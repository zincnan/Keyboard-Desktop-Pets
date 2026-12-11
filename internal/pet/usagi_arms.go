package pet

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

var usagiArmPalette = armPalette{0xfde5ce, 0x45251e, 0xffeedb}

// The two arms share a profile, with the shoulder hidden inside the body.
// The curved stroke follows the face from the inside before the forearm appears.
func drawSeatedArms(d *gg.Context, style seatedStyle, keyTip, mouseTip spot, eating bool) {
	mouse := newUsagiArm(style.mouseShoulder, mouseTip, -1)
	drawUsagiArm(d, mouse, style.palette)
	if !eating {
		key := newUsagiArm(style.keyShoulder, keyTip, 1)
		drawUsagiArm(d, key, style.palette)
	}
}

type armCurve [4]spot

type usagiArm struct {
	upper, forearm  armCurve
	palm, direction spot
}

const usagiPalmRadius = 34.0
const elbowPosition = .46

func newUsagiArm(start, tip spot, outside float64) usagiArm {
	length := math.Hypot(tip.x-start.x, tip.y-start.y)
	bow := min(length*.22, 58)
	elbowLine := spot{
		blend(start.x, tip.x, .37) + outside*bow,
		blend(start.y, tip.y, .36),
	}
	wristLine := spot{
		blend(start.x, tip.x, .71) + outside*bow*.47,
		blend(start.y, tip.y, .67),
	}
	direction := unitDirection(wristLine, tip)
	cross := 0.0
	if outside > 0 {
		cross = clamp((943-tip.x)/220, 0, 1)
		cross = cross * cross * (3 - 2*cross)
		direction = unitDirection(spot{}, mixSpot(direction, spot{-.98, .2}, cross))
	}
	palm := spot{tip.x - direction.x*usagiPalmRadius, tip.y - direction.y*usagiPalmRadius}
	distance := math.Hypot(tip.x-wristLine.x, tip.y-wristLine.y)
	pull := clamp(distance-usagiPalmRadius, 14, 110)
	tangent := spot{palm.x - direction.x*pull, palm.y - direction.y*pull}
	upper, forearm := armCurve{start, elbowLine, tangent, palm}.split(elbowPosition)

	if cross > 0 {
		// For the numpad, keep the shoulder at the outer cheek. Then round the
		// elbow and bring the wrist back across the desk below the face.
		crossElbow := spot{start.x + 15, 640}
		crossUpper := armCurve{start, {start.x + 33, start.y + 12}, {start.x + 40, 624}, crossElbow}
		crossForearm := armCurve{crossElbow, {start.x - 21, 660}, {palm.x - 91*direction.x, palm.y - 91*direction.y}, palm}
		for i := range upper {
			upper[i] = mixSpot(upper[i], crossUpper[i], cross)
			forearm[i] = mixSpot(forearm[i], crossForearm[i], cross)
		}
	}
	return usagiArm{upper, forearm, palm, direction}
}

func mixSpot(a, b spot, t float64) spot {
	return spot{blend(a.x, b.x, t), blend(a.y, b.y, t)}
}

func (c armCurve) split(t float64) (armCurve, armCurve) {
	a, b, d := mixSpot(c[0], c[1], t), mixSpot(c[1], c[2], t), mixSpot(c[2], c[3], t)
	e, f := mixSpot(a, b, t), mixSpot(b, d, t)
	p := mixSpot(e, f, t)
	return armCurve{c[0], a, e, p}, armCurve{p, f, d, c[3]}
}

func (a usagiArm) section(t float64) (spot, spot) {
	c := a.upper
	if t >= elbowPosition {
		c, t = a.forearm, (t-elbowPosition)/(1-elbowPosition)
	} else {
		t /= elbowPosition
	}
	u := 1 - t
	w0, w1, w2, w3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	point := spot{
		c[0].x*w0 + c[1].x*w1 + c[2].x*w2 + c[3].x*w3,
		c[0].y*w0 + c[1].y*w1 + c[2].y*w2 + c[3].y*w3,
	}
	tangent := spot{
		u*u*(c[1].x-c[0].x) + 2*u*t*(c[2].x-c[1].x) + t*t*(c[3].x-c[2].x),
		u*u*(c[1].y-c[0].y) + 2*u*t*(c[2].y-c[1].y) + t*t*(c[3].y-c[2].y),
	}
	return point, unitDirection(spot{}, tangent)
}

func usagiArmRadius(t float64) float64 {
	// Level out at the end so the shaft flows into the circular cap.
	return blend(22, usagiPalmRadius, t*t*(3-2*t))
}

func drawUsagiArm(d *gg.Context, arm usagiArm, palette armPalette) {
	const slices = 16
	var outside, inside [slices + 1]spot
	for i := range outside {
		t := float64(i) / slices
		center, direction := arm.section(t)
		outside[i], inside[i] = flanks(center, direction, usagiArmRadius(t))
	}

	dir := arm.direction
	start := outside[0]
	d.MoveTo(start.x, start.y)
	drawCurveSide(d, outside[:], unitDirection(start, outside[1]), dir)
	drawUsagiPalmCap(d, arm.palm, dir, outside[slices], inside[slices])
	for i, j := 0, slices; i < j; i, j = i+1, j-1 {
		inside[i], inside[j] = inside[j], inside[i]
	}
	drawCurveSide(d, inside[:], spot{-dir.x, -dir.y}, unitDirection(inside[slices-1], inside[slices]))
	fillStroke(d, palette.fill, palette.ink, 8.4)
}

func drawUsagiPalmCap(d *gg.Context, center, dir, outside, inside spot) {
	// Two tangent quarter-circle arcs keep the dome smooth at the tip and forearm.
	const kappa = .5522847498307936
	control := usagiPalmRadius * kappa
	tip := spot{center.x + dir.x*usagiPalmRadius, center.y + dir.y*usagiPalmRadius}
	nx, ny := -dir.y*control, dir.x*control
	d.CubicTo(outside.x+dir.x*control, outside.y+dir.y*control,
		tip.x+nx, tip.y+ny, tip.x, tip.y)
	d.CubicTo(tip.x-nx, tip.y-ny,
		inside.x+dir.x*control, inside.y+dir.y*control, inside.x, inside.y)
}

func drawCurveSide(d *gg.Context, points []spot, startDir, endDir spot) {
	start, next := points[0], points[1]
	length := math.Hypot(next.x-start.x, next.y-start.y) * .27
	d.QuadraticTo(start.x+startDir.x*length, start.y+startDir.y*length, (start.x+next.x)*.5, (start.y+next.y)*.5)
	for i := 1; i < len(points)-1; i++ {
		p, next := points[i], points[i+1]
		d.QuadraticTo(p.x, p.y, (p.x+next.x)*.5, (p.y+next.y)*.5)
	}
	last, prev := points[len(points)-1], points[len(points)-2]
	length = math.Hypot(last.x-prev.x, last.y-prev.y) * .27
	d.QuadraticTo(last.x-endDir.x*length, last.y-endDir.y*length, last.x, last.y)
}

func seatedCheekMask(style seatedStyle, width, height int, scaleX, scaleY float64) *image.Alpha {
	d := gg.NewContext(width, height)
	d.Scale(scaleX, scaleY)
	d.Translate(-sceneLeft, 0)
	// Trace the lower outline of the baked face so the shoulders meet it from behind.
	first := style.cheeks[0][0]
	last := style.cheeks[len(style.cheeks)-1][3]
	d.MoveTo(first.x, first.y)
	for _, curve := range style.cheeks {
		d.CubicTo(curve[1].x, curve[1].y, curve[2].x, curve[2].y, curve[3].x, curve[3].y)
	}
	d.ClosePath()
	d.SetRGB(1, 1, 1)
	d.Fill()
	bounds := image.Rect(
		int((first.x-3-sceneLeft)*scaleX), int((min(first.y, last.y)-2)*scaleY),
		int(math.Ceil((last.x+3-sceneLeft)*scaleX)), int(math.Ceil(tableTop*scaleY)),
	)
	return d.AsMask().SubImage(bounds).(*image.Alpha)
}
