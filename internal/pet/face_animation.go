package pet

import (
	"math"
	"math/rand/v2"
	"time"
)

type faceSignal uint8

const (
	noFaceSignal faceSignal = iota
	questionSignal
	surpriseSignal
)

type facePose struct {
	gaze           spot
	features       faceFeatures
	blink          float64
	signal         faceSignal
	signalProgress float64
}

type faceAnimation struct {
	pack                *expressionPack
	center, typingGaze  spot
	daydreamGaze        spot
	tempo               float64
	cursor, gaze        spot
	ambient, expression string
	features            faceFeatures
	nextExpression      time.Time
	nextBlink           time.Time
	signal              faceSignal
	signalAt            time.Time
}

const (
	faceCenterX    = 832
	faceCenterY    = 414
	signalLifetime = 940 * time.Millisecond
	signalCooldown = 2800 * time.Millisecond
	blinkDuration  = 185 * time.Millisecond
)

func newFaceAnimation(pack *expressionPack, character Character) faceAnimation {
	style := seatedStyles[character]
	center := spot{faceCenterX, faceCenterY}
	tempo, daydream := 1.0, spot{}
	switch character {
	case Hachiware:
		center, tempo, daydream = mixSpot(style.eyes[0], style.eyes[1], .5), .86, spot{.65, -.55}
	case Chiikawa:
		center, tempo, daydream = mixSpot(style.eyes[0], style.eyes[1], .5), 1.2, spot{-.55, -.42}
	}
	target := keyboardProjection(7.5, layoutDepth*.5)
	return faceAnimation{
		pack: pack, center: center, tempo: tempo, daydreamGaze: daydream,
		typingGaze: eyeDirection(target.x-center.x, target.y-center.y),
		ambient:    neutralExpression, expression: neutralExpression, features: pack.byID[neutralExpression].Face,
	}
}

// LookAtCursor takes the cursor position in fractions of the pet window.
// The cursor can be outside its bounds.
func (m *Model) LookAtCursor(x, y float64) {
	if m.face.pack != nil && !m.paused {
		m.face.cursor = eyeDirection(
			sceneLeft+x*(sceneWidth-sceneLeft)-m.face.center.x,
			y*sceneHeight-m.face.center.y,
		)
	}
}

func eyeDirection(dx, dy float64) spot {
	distance := math.Hypot(dx, dy)
	const deadZone = 38.0
	weight := clamp((distance-deadZone)/390, 0, 1) / max(1, distance)
	return spot{dx * weight, dy * weight}
}

func (f *faceAnimation) announce(signal faceSignal, now time.Time) {
	if f.pack == nil {
		return
	}
	since := now.Sub(f.signalAt)
	if since < signalCooldown && (signal != surpriseSignal || f.signal == surpriseSignal) {
		return
	}
	f.signal, f.signalAt = signal, now
}

func (f *faceAnimation) frame(now time.Time, step float64, pose Pose, typing, pointerMoved bool) facePose {
	if f.pack == nil {
		return facePose{}
	}
	if f.nextExpression.IsZero() {
		f.nextExpression = now.Add(f.interval(2500, 4800))
	}
	if !now.Before(f.nextExpression) {
		f.advanceExpression(now)
	}
	if f.nextBlink.IsZero() {
		f.nextBlink = now.Add(f.interval(1600, 3400))
	}

	target := spot{}
	switch {
	case pose.Mood == Sleeping || pose.Mood == Yawn:
	case typing:
		target = f.typingGaze
	case pointerMoved:
		target = f.cursor
	case pose.Mood == Daydreaming:
		target = f.daydreamGaze
	}
	f.gaze = mixSpot(f.gaze, target, 1-math.Exp(-9*step))

	expression := f.ambient
	switch {
	case pose.Mood == Sleeping || pose.Mood == Yawn:
		expression = sleepyExpression
	case pose.Mood == Waking || (pose.Mood == Greeting && f.signal == surpriseSignal && now.Sub(f.signalAt) < signalLifetime):
		expression = surprisedExpression
	case pose.Mood == Snack:
		expression = contentExpression
	case pose.Mood == Greeting || pose.Mood == Stretching:
		expression = happyExpression
	case pose.Mood == Daydreaming:
		if _, found := f.pack.byID[dreamyExpression]; found {
			expression = dreamyExpression
		}
	case typing && !f.pack.byID[f.ambient].WhileTyping:
		expression = focusedExpression
	case pose.Mood == Curious:
		expression = curiousExpression
	}
	if expression == curiousExpression && f.expression != expression {
		f.announce(questionSignal, now)
	}
	f.expression = expression
	f.features = f.features.toward(f.pack.byID[expression].Face, 1-math.Exp(-14*step))

	out := facePose{gaze: f.gaze, features: f.features, blink: f.blink(now)}
	switch pose.Mood {
	case Sleeping:
		out.blink = 1
	case Yawn:
		yawn := smoothProgress((pose.Progress-.15)/.17) * smoothProgress((.89-pose.Progress)/.17)
		out.blink = max(out.blink, yawn)
	}
	if elapsed := now.Sub(f.signalAt); f.signal != noFaceSignal && elapsed >= 0 && elapsed < signalLifetime {
		out.signal, out.signalProgress = f.signal, float64(elapsed)/float64(signalLifetime)
	}
	return out
}

func (f *faceAnimation) advanceExpression(now time.Time) {
	if f.ambient != neutralExpression {
		f.ambient = neutralExpression
		f.nextExpression = now.Add(f.interval(3100, 5400))
		return
	}
	f.ambient = f.pack.idleExpression(rand.IntN(f.pack.idleWeight))
	f.nextExpression = now.Add(f.interval(1100, 2050))
}

func (f *faceAnimation) blink(now time.Time) float64 {
	elapsed := now.Sub(f.nextBlink)
	if elapsed < 0 {
		return 0
	}
	if elapsed >= blinkDuration {
		f.nextBlink = now.Add(f.interval(3100, 5650))
		return 0
	}
	return smoothProgress(float64(elapsed)/float64(57*time.Millisecond)) *
		smoothProgress(float64(blinkDuration-elapsed)/float64(105*time.Millisecond))
}

func (f *faceAnimation) interval(minMS, maxMS int) time.Duration {
	return time.Duration(float64(randomInterval(minMS, maxMS)) * f.tempo)
}

func randomInterval(minMS, maxMS int) time.Duration {
	return time.Duration(minMS+rand.IntN(maxMS-minMS)) * time.Millisecond
}
