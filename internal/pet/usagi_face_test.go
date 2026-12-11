package pet

import (
	"testing"
	"time"
)

func TestUsagiGazePrefersHeldKeysThenReturnsToCursor(t *testing.T) {
	start := time.Now()
	model := New(Usagi, start)
	model.LookAtCursor(-.8, .39)
	model.MouseMove(start)
	frame := func(ms int) Pose {
		return model.Frame(start.Add(time.Duration(ms) * time.Millisecond))
	}
	cursor := frame(80)
	if cursor.face.gaze.x >= -.3 || cursor.face.gaze.y > .1 {
		t.Fatalf("expected a look toward the cursor on the left: %+v", cursor.face.gaze)
	}
	key := KeyIndex(0x24, 0, 'J')
	model.Key(key, true, start.Add(100*time.Millisecond))
	var typing Pose
	for ms := 160; ms <= 480; ms += 80 {
		model.MouseMove(start.Add(time.Duration(ms) * time.Millisecond))
		typing = frame(ms)
	}
	if typing.Input.LeftHand.Key != key || typing.face.gaze.y < .35 || typing.face.gaze.x <= 0 || typing.face.features.Focus < .7 {
		t.Fatalf("expected focused eyes toward the keyboard with the left paw typing: %+v", typing.face)
	}
	model.Key(key, false, start.Add(500*time.Millisecond))
	model.MouseMove(start.Add(790 * time.Millisecond))
	for ms := 800; ms <= 1040; ms += 80 {
		cursor = frame(ms)
	}
	if cursor.face.gaze.x >= -.3 {
		t.Fatalf("released key prevented the gaze from returning to the cursor: %+v", cursor.face.gaze)
	}
	for ms := 1840; ms <= 2240; ms += 80 {
		cursor = frame(ms)
	}
	if cursor.face.gaze.x < -.07 || cursor.face.gaze.y > .07 {
		t.Fatalf("idle gaze did not settle: %+v", cursor.face.gaze)
	}
}

func TestUsagiAutomaticFaceAndTransientSignals(t *testing.T) {
	start := time.Now()
	model := New(Usagi, start)
	model.face.nextBlink = start.Add(100 * time.Millisecond)
	model.face.nextExpression = start.Add(100 * time.Millisecond)
	model.Frame(start.Add(80 * time.Millisecond))
	idle := model.Frame(start.Add(175 * time.Millisecond))
	if idle.Mood != Idle || model.face.expression == neutralExpression ||
		idle.face.features == (faceFeatures{}) || idle.face.blink < .8 {
		t.Fatalf("automatic idle expression and blink did not overlap: %+v", idle.face)
	}

	model.Frame(start.Add(2400 * time.Millisecond))
	model.Hover(start.Add(3 * time.Second))
	if got := model.Frame(start.Add(3150 * time.Millisecond)).face.signal; got != questionSignal {
		t.Fatalf("curiosity should show a question mark, got %v", got)
	}
	model.DoubleClick(start.Add(3200 * time.Millisecond))
	surprised := model.Frame(start.Add(3320 * time.Millisecond))
	if surprised.face.signal != surpriseSignal || surprised.Mood != Greeting || surprised.face.features.Surprise < .6 {
		t.Fatalf("double-click should greet and show an exclamation: %+v", surprised.face)
	}
	model.DoubleClick(start.Add(3400 * time.Millisecond))
	if expired := model.Frame(start.Add(4170 * time.Millisecond)); expired.face.signal != noFaceSignal || model.face.expression != happyExpression {
		t.Fatalf("repeated clicks restarted a transient signal: %+v", expired.face)
	}
	if yawning := model.Frame(start.Add(28 * time.Second)); yawning.Mood != Yawn || model.face.expression != sleepyExpression {
		t.Fatalf("expected a sleepy expression before falling asleep: %+v", yawning.face)
	}
	late := start.Add(32 * time.Second)
	if asleep := model.Frame(late); asleep.Mood != Sleeping || asleep.face.blink != 1 {
		t.Fatalf("expected Usagi to sleep with closed eyes: %+v", asleep.face)
	}
	model.MouseMove(late.Add(25 * time.Millisecond))
	if wake := model.Frame(late.Add(180 * time.Millisecond)); wake.Mood != Waking || wake.face.signal != surpriseSignal {
		t.Fatalf("input did not wake Usagi with an exclamation: %+v", wake.face)
	}
}
