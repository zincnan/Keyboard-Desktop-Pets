package pet

import (
	"crypto/sha256"
	"encoding/json"
	"testing"
)

func TestExpressionPreviewsAreDistinct(t *testing.T) {
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	for _, character := range DesktopCharacters() {
		t.Run(string(character), func(t *testing.T) {
			entries, err := Expressions(character)
			if err != nil || len(entries) == 0 {
				t.Fatalf("could not load expressions: %v", err)
			}
			seen := make(map[[32]byte]string, len(entries))
			for _, entry := range entries {
				frame, err := renderer.DrawExpression(character, entry.ID)
				if err != nil {
					t.Fatal(err)
				}
				digest := sha256.Sum256(frame.Pix)
				if first, repeated := seen[digest]; repeated {
					t.Fatalf("%q and %q rendered the same expression", first, entry.ID)
				}
				seen[digest] = entry.ID
			}
		})
	}
}

func TestUsagiExpressionPackSupportsAnotherIdleExpression(t *testing.T) {
	entries, err := UsagiExpressions()
	if err != nil {
		t.Fatal(err)
	}
	entries = append(entries, Expression{
		ID: "soft-smile", Name: "浅笑", Description: "略微上扬的嘴角。", Usage: "空闲时。",
		Face: faceFeatures{Smile: .4}, IdleWeight: 2,
	})
	data, err := json.Marshal(expressionPack{Version: 1, Character: Usagi, Expressions: entries})
	if err != nil {
		t.Fatal(err)
	}
	pack, err := decodeExpressionPack(data, Usagi)
	if err != nil {
		t.Fatal(err)
	}
	picked := pack.idleExpression(pack.idleWeight - 1)
	if picked != "soft-smile" || pack.byID[picked].Face.Smile != .4 {
		t.Fatalf("new profile didn't join the idle animation pool: %q", picked)
	}
	original, err := expressionLoaders[Usagi]()
	if err != nil {
		t.Fatal(err)
	}
	if _, found := original.byID[picked]; found {
		t.Fatal("editing a preview list changed the running expression pack")
	}
}

func TestUsagiHappyPreviewUsesAClosedMouth(t *testing.T) {
	pack, err := expressionLoaders[Usagi]()
	if err != nil {
		t.Fatal(err)
	}
	happy := pack.byID[happyExpression].Face
	if happy.Smile <= 0 || happy.MouthOpen != 0 {
		t.Fatalf("expected a closed-mouth smile, got %+v", happy)
	}
	renderer, err := NewRenderer(Width, Height)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := renderer.DrawUsagiExpression(happyExpression)
	if err != nil {
		t.Fatal(err)
	}
	bounds := frame.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := frame.RGBAAt(x, y)
			if pixel.R == 0x91 && pixel.G == 0x47 && pixel.B == 0x32 && pixel.A == 255 {
				t.Fatal("happy preview contains the open mouth fill")
			}
		}
	}
}
