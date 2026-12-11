package pet

import (
	"math"
	"testing"
)

func TestUsagiWaveRisesBesideFaceAndReturns(t *testing.T) {
	rest := restingLeftHand(Usagi)
	wave := seatedStyles[Usagi].wave
	if seatedWaveHand(rest, wave, 0) != rest || seatedWaveHand(rest, wave, 1) != rest {
		t.Fatal("wave does not start and end at the resting paw")
	}
	in, out := seatedWaveHand(rest, wave, .4325), seatedWaveHand(rest, wave, .2975)
	if in.x < 1120 || out.x-in.x < 35 || out.y > 470 {
		t.Fatalf("the lifted paw should sweep beside the cheek, got %+v and %+v", in, out)
	}
}

func TestUsagiSnackReachesMouthAndIsEaten(t *testing.T) {
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	input := InputFeedback{LeftHand: HandFeedback{Key: NoKey}, RightHand: HandFeedback{Key: NoKey}}
	bite := Pose{Mood: Snack, Progress: snackAtMouth, Input: input}
	arm := seatedEatingArm(seatedStyles[Usagi].leftShoulder, leftPaw(bite, Usagi), bite.Progress)
	food := usagiSnackCenter(arm)
	if math.Hypot(food.x-834, food.y-494) > 21 {
		t.Fatalf("snack did not arrive near the mouth: %+v", food)
	}
	frame := renderer.Draw(Usagi, bite)
	x := int((food.x - sceneLeft) * Width / (sceneWidth - sceneLeft))
	y := int(food.y * Height / sceneHeight)
	wantR, wantG, wantB, _ := rgba(snackTint, 1).RGBA()
	r, g, b, _ := frame.At(x, y).RGBA()
	if r != wantR || g != wantG || b != wantB {
		t.Fatal("snack was not drawn in front of the cheek")
	}

	after := Pose{Mood: Snack, Progress: .74, Input: input}
	if usagiSnackSize(after.Progress) != 0 {
		t.Fatal("snack should be gone before the paw lowers")
	}
	r, g, b, _ = renderer.Draw(Usagi, after).At(x, y).RGBA()
	if r == wantR && g == wantG && b == wantB {
		t.Fatal("snack remained visible after both bites")
	}
}

func TestUsagiGesturesYieldToKeyPress(t *testing.T) {
	key := KeyIndex(0x1e, 0, 'A')
	hand := keyCenter(key)
	for _, mood := range []Mood{Greeting, Snack} {
		p := Pose{Mood: mood, Progress: snackAtMouth, Input: InputFeedback{LeftHand: HandFeedback{Position: hand, Key: key}}}
		want := spot{hand.x, hand.y - 1}
		if got := leftPaw(p, Usagi); got != want || seatedHasSnack(p) {
			t.Fatalf("gesture %v overrode the physical key: %+v", mood, got)
		}
	}
}
