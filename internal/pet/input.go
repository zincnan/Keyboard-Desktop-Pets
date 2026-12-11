package pet

import (
	"math"
	"time"
)

type MouseButton uint8

const (
	Left MouseButton = iota
	Right
	Middle
	Back
	Forward
	mouseButtonCount
)

const minPress = 55 * time.Millisecond

type press struct {
	down, up time.Time
	held     bool
}

func (p *press) change(held bool, now time.Time) bool {
	if held == p.held {
		return false
	}
	p.held = held
	if held {
		p.down = now
	} else {
		p.up = now
	}
	return true
}

func (p press) depth(now time.Time, momentary bool) float64 {
	if p.down.IsZero() {
		return 0
	}
	since := now.Sub(p.down)
	if since < 28*time.Millisecond {
		return clamp(float64(since)/float64(28*time.Millisecond), 0, 1)
	}
	var release time.Time
	switch {
	case momentary:
		release = p.down.Add(140 * time.Millisecond)
	case p.held:
		return 1
	default:
		release = maxTime(p.down.Add(minPress), p.up)
	}
	return fade(now, release, 93*time.Millisecond)
}

type InputFeedback struct {
	Keys                    [KeyCount]float32
	Buttons                 [mouseButtonCount]float64
	Hand, Mouse             spot
	Target                  int
	WheelTravel, WheelPulse float64
	WheelDirection          int
}

type inputActivity struct {
	keys        [KeyCount]press
	buttons     [mouseButtonCount]press
	hand, mouse spot
	rest        spot
	mouseTarget spot
	motionAt    time.Time
	wheelAt     time.Time
	direction   int
	wheelTarget float64
	wheelTravel float64
}

func restingHand(character Character) spot {
	if style, ok := seatedStyles[character]; ok {
		return style.rest
	}
	return spot{970, 649}
}

func newInputActivity(character Character) inputActivity {
	rest := restingHand(character)
	return inputActivity{hand: rest, rest: rest}
}

func (a *inputActivity) move(dx, dy float64, now time.Time) {
	a.mouseTarget.x = clamp(a.mouseTarget.x+dx*1.4, -42, 42)
	a.mouseTarget.y = clamp(a.mouseTarget.y+dy*1.4, -29, 29)
	a.motionAt = now
}

func (a *inputActivity) scroll(amount int, now time.Time) {
	a.wheelAt = now
	a.direction = 1
	if amount < 0 {
		a.direction = -1
	}
	a.wheelTarget += clamp(float64(amount)/120, -4, 4) * 7.2
}

func (a *inputActivity) hasHeldInput() bool {
	for i, p := range a.keys {
		if p.held && !IsMomentaryKey(i) {
			return true
		}
	}
	for _, p := range a.buttons {
		if p.held {
			return true
		}
	}
	return false
}

func (a *inputActivity) frame(now time.Time, dt float64) InputFeedback {
	p := InputFeedback{Target: NoKey, WheelDirection: a.direction, WheelPulse: fade(now, a.wheelAt, 430*time.Millisecond)}
	var primaryAt time.Time
	for i, press := range a.keys {
		depth := press.depth(now, IsMomentaryKey(i))
		p.Keys[i] = float32(depth)
		if depth == 0 {
			continue
		}
		if p.Target == NoKey ||
			(!keyboard[i].modifier && keyboard[p.Target].modifier) ||
			(keyboard[i].modifier == keyboard[p.Target].modifier && press.down.After(primaryAt)) {
			primaryAt, p.Target = press.down, i
		}
	}
	for i, press := range a.buttons {
		p.Buttons[i] = press.depth(now, false)
	}

	target := a.rest
	if p.Target != NoKey {
		target = keyCenter(p.Target)
		target.y -= 5 - 5*float64(p.Keys[p.Target])
	}
	handWeight := 1 - math.Exp(-47*dt)
	a.hand.x = blend(a.hand.x, target.x, handWeight)
	a.hand.y = blend(a.hand.y, target.y, handWeight)

	if now.Sub(a.motionAt) > 155*time.Millisecond {
		relax := math.Exp(-5.4 * dt)
		a.mouseTarget.x *= relax
		a.mouseTarget.y *= relax
	}
	mouseWeight := 1 - math.Exp(-42*dt)
	a.mouse.x = blend(a.mouse.x, a.mouseTarget.x, mouseWeight)
	a.mouse.y = blend(a.mouse.y, a.mouseTarget.y, mouseWeight)
	a.wheelTravel = blend(a.wheelTravel, a.wheelTarget, mouseWeight)
	p.Hand, p.Mouse, p.WheelTravel = a.hand, a.mouse, a.wheelTravel
	return p
}

func maxTime(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

func fade(now, since time.Time, lifetime time.Duration) float64 {
	weight := clamp(1-float64(now.Sub(since))/float64(lifetime), 0, 1)
	return weight * weight
}
