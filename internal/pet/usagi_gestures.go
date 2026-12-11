package pet

import (
	"math"

	"github.com/fogleman/gg"
)

const (
	snackPickupAt = .19
	snackAtMouth  = .51
	snackLowerAt  = .75
	snackTint     = 0xf09850
)

var snackPickup = spot{1082, 654}

func seatedWaveHand(rest, wave spot, progress float64) spot {
	const raiseEnd, lowerStart = .23, .77
	raise := smoothProgress(min(progress/raiseEnd, (1-progress)/(1-lowerStart)))
	swing := clamp((progress-raiseEnd)/(lowerStart-raiseEnd), 0, 1)
	raised := spot{
		wave.x + math.Sin(swing*4*math.Pi)*22,
		wave.y - math.Pow(math.Sin(swing*2*math.Pi), 2)*8,
	}
	hand := mixSpot(rest, raised, raise)
	hand.x += 23 * math.Sin(math.Pi*raise)
	return hand
}

func seatedSnackHand(rest, bite spot, progress float64) spot {
	switch {
	case progress < snackPickupAt:
		return mixSpot(rest, snackPickup, smoothProgress(progress/snackPickupAt))
	case progress < snackAtMouth:
		t := smoothProgress((progress - snackPickupAt) / (snackAtMouth - snackPickupAt))
		return snackArc(snackPickup, spot{1057, bite.y + 49}, bite, t)
	case progress < snackLowerAt:
		t := (progress - snackAtMouth) / (snackLowerAt - snackAtMouth)
		return spot{bite.x, bite.y + 4*math.Pow(math.Sin(t*2*math.Pi), 2)}
	default:
		t := smoothProgress((progress - snackLowerAt) / (1 - snackLowerAt))
		return snackArc(bite, spot{1017, bite.y + 63}, rest, t)
	}
}

func snackArc(start, control, end spot, t float64) spot {
	return mixSpot(mixSpot(start, control, t), mixSpot(control, end, t), t)
}

func smoothProgress(t float64) float64 {
	t = clamp(t, 0, 1)
	return t * t * (3 - 2*t)
}

func seatedHasSnack(p Pose) bool {
	return p.Mood == Snack && p.Input.LeftHand.Key == NoKey
}

func usagiSnackSize(progress float64) float64 {
	firstBite := smoothProgress((progress - .55) / .065)
	secondBite := smoothProgress((progress - .65) / .065)
	return (1 - .43*firstBite) * (1 - secondBite)
}

func seatedEatingArm(shoulder, tip spot, progress float64) usagiArm {
	arm := newUsagiArm(shoulder, tip, 1)
	bend := smoothProgress((1040-tip.x)/115) * smoothProgress((1-progress)/.21)
	if bend <= 0 {
		return arm
	}

	// Keep the elbow low as the paw comes up in front of the lower cheek.
	elbow := spot{shoulder.x - 2, 627}
	direction := unitDirection(spot{}, mixSpot(arm.direction, spot{-.76, -.65}, bend))
	palm := spot{tip.x - direction.x*usagiPalmRadius, tip.y - direction.y*usagiPalmRadius}
	upper := armCurve{shoulder, {shoulder.x + 26, shoulder.y + 21}, {shoulder.x + 22, 625}, elbow}
	forearm := armCurve{elbow, {shoulder.x - 28, 629}, {palm.x - 51*direction.x, palm.y - 51*direction.y}, palm}
	for i := range upper {
		arm.upper[i] = mixSpot(arm.upper[i], upper[i], bend)
		arm.forearm[i] = mixSpot(arm.forearm[i], forearm[i], bend)
	}
	arm.forearm[3] = palm
	tangentLength := math.Hypot(arm.forearm[2].x-palm.x, arm.forearm[2].y-palm.y)
	arm.forearm[2] = spot{palm.x - tangentLength*direction.x, palm.y - tangentLength*direction.y}
	arm.palm, arm.direction = palm, direction
	return arm
}

func drawSeatedSnack(d *gg.Context, character Character, style seatedStyle, p Pose) {
	arm := seatedEatingArm(style.leftShoulder, leftPaw(p, character), p.Progress)
	drawEatingArm(d, arm, style.palette)

	size := usagiSnackSize(p.Progress)
	if size <= .01 {
		return
	}
	if p.Progress < snackPickupAt {
		// The snack waits on the desk until the paw reaches the pickup point.
		arm = seatedEatingArm(style.leftShoulder, snackPickup, snackPickupAt)
	}
	tip := usagiSnackCenter(arm)
	oval(d, tip.x, tip.y, 14*size, 12*size, snackTint, 1)
	oval(d, tip.x+3*size, tip.y-10*size, 7*size, 3.5*size, 0x8eaa60, 1)
}

func usagiSnackCenter(arm usagiArm) spot {
	return spot{
		arm.palm.x + arm.direction.x*(usagiPalmRadius+8),
		arm.palm.y + arm.direction.y*(usagiPalmRadius+8),
	}
}

// A continuous round stroke keeps the inner elbow clear when the wrist folds
// toward the mouth. The outline is the union of the same circles as the fill.
func drawEatingArm(d *gg.Context, arm usagiArm, palette armPalette) {
	d.Push()
	defer d.Pop()
	d.SetFillRule(gg.FillRuleWinding)
	for i, tint := range []uint32{palette.ink, palette.fill} {
		outline := 4.2 * float64(1-2*i)
		for j := 0; j <= 48; j++ {
			t := float64(j) / 48
			center, _ := arm.section(t)
			d.DrawCircle(center.x, center.y, usagiArmRadius(t)+outline)
		}
		d.SetColor(rgba(tint, 1))
		d.Fill()
	}
}
