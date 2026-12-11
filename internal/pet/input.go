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

type HandFeedback struct {
	Position spot
	Key      int
}

type InputFeedback struct {
	Keys                    [KeyCount]float32
	Buttons                 [mouseButtonCount]float64
	LeftHand, RightHand     HandFeedback
	Mouse                   spot
	WheelTravel, WheelPulse float64
	WheelDirection          int
}

type inputActivity struct {
	keys                [KeyCount]press
	buttons             [mouseButtonCount]press
	left, right         spot
	leftRest, mouseRest spot
	mouse, mouseTarget  spot
	motionAt, wheelAt   time.Time
	direction           int
	wheelTarget         float64
	wheelTravel         float64
}

func restingLeftHand(character Character) spot {
	if style, ok := seatedStyles[character]; ok {
		return style.rest
	}
	return spot{970, 649}
}

func restingMouse(character Character) spot {
	if _, seated := seatedStyles[character]; seated {
		return spot{447, 738}
	}
	return spot{430, 748}
}

func mouseHand(mouse spot, press float64) spot {
	return spot{mouse.x + 1.5, mouse.y - 21 + 7*press}
}

func newInputActivity(character Character) inputActivity {
	left, mouse := restingLeftHand(character), restingMouse(character)
	return inputActivity{left: left, right: mouseHand(mouse, 0), leftRest: left, mouseRest: mouse}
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
	p := InputFeedback{}
	targets := [2]int{NoKey, NoKey}
	for i, press := range a.keys {
		depth := press.depth(now, IsMomentaryKey(i))
		p.Keys[i] = float32(depth)
		if depth == 0 {
			continue
		}
		hand := keyboard[i].hand()
		current := targets[hand]
		if current == NoKey ||
			(!keyboard[i].modifier && keyboard[current].modifier) ||
			(keyboard[i].modifier == keyboard[current].modifier && press.down.After(a.keys[current].down)) {
			targets[hand] = i
		}
	}

	if targets[rightHand] == NoKey {
		a.animateMouse(&p, now, dt)
	} else {
		// The right paw is on the keyboard. Drop any queued mouse motion or scroll.
		a.mouseTarget = a.mouse
		a.wheelTarget = a.wheelTravel
		a.wheelAt, a.direction = time.Time{}, 0
	}
	handWeight := 1 - math.Exp(-47*dt)
	a.left = mixSpot(a.left, p.handTarget(targets[leftHand], a.leftRest), handWeight)
	mouse := spot{a.mouseRest.x + a.mouse.x, a.mouseRest.y + a.mouse.y}
	rightRest := mouseHand(mouse, max(p.Buttons[Left], p.Buttons[Right]))
	a.right = mixSpot(a.right, p.handTarget(targets[rightHand], rightRest), handWeight)
	p.LeftHand = HandFeedback{Position: a.left, Key: targets[leftHand]}
	p.RightHand = HandFeedback{Position: a.right, Key: targets[rightHand]}
	p.Mouse, p.WheelTravel = a.mouse, a.wheelTravel
	return p
}

func (p *InputFeedback) handTarget(key int, rest spot) spot {
	if key == NoKey {
		return rest
	}
	target := keyCenter(key)
	target.y -= 5 - 5*float64(p.Keys[key])
	return target
}

func (a *inputActivity) animateMouse(p *InputFeedback, now time.Time, dt float64) {
	for i, press := range a.buttons {
		p.Buttons[i] = press.depth(now, false)
	}
	p.WheelDirection = a.direction
	p.WheelPulse = fade(now, a.wheelAt, 430*time.Millisecond)
	if now.Sub(a.motionAt) > 155*time.Millisecond {
		relax := math.Exp(-5.4 * dt)
		a.mouseTarget.x *= relax
		a.mouseTarget.y *= relax
	}
	mouseWeight := 1 - math.Exp(-42*dt)
	a.mouse = mixSpot(a.mouse, a.mouseTarget, mouseWeight)
	a.wheelTravel = blend(a.wheelTravel, a.wheelTarget, mouseWeight)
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
