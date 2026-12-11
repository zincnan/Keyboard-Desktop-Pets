package pet

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"math"
	"sync"
)

const (
	neutralExpression   = "neutral"
	focusedExpression   = "focused"
	happyExpression     = "happy"
	curiousExpression   = "curious"
	contentExpression   = "content"
	sleepyExpression    = "sleepy"
	surprisedExpression = "surprised"
)

type faceFeatures struct {
	Focus      float64 `json:"focus"`
	Smile      float64 `json:"smile"`
	Doubt      float64 `json:"doubt"`
	MouthOpen  float64 `json:"mouth_open"`
	EyeClosure float64 `json:"eye_closure"`
	Wink       float64 `json:"wink"`
	Surprise   float64 `json:"surprise"`
	Frown      float64 `json:"frown"`
}

func (f faceFeatures) toward(to faceFeatures, weight float64) faceFeatures {
	return faceFeatures{
		Focus:      blend(f.Focus, to.Focus, weight),
		Smile:      blend(f.Smile, to.Smile, weight),
		Doubt:      blend(f.Doubt, to.Doubt, weight),
		MouthOpen:  blend(f.MouthOpen, to.MouthOpen, weight),
		EyeClosure: blend(f.EyeClosure, to.EyeClosure, weight),
		Wink:       blend(f.Wink, to.Wink, weight),
		Surprise:   blend(f.Surprise, to.Surprise, weight),
		Frown:      blend(f.Frown, to.Frown, weight),
	}
}

type Expression struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Usage       string       `json:"usage"`
	IdleWeight  int          `json:"idle_weight"`
	WhileTyping bool         `json:"while_typing"`
	Face        faceFeatures `json:"face"`
}

type expressionPack struct {
	Version     int          `json:"version"`
	Character   Character    `json:"character"`
	Expressions []Expression `json:"expressions"`
	byID        map[string]Expression
	idleWeight  int
}

//go:embed assets/expressions/usagi.json
var usagiExpressions []byte

var loadUsagiExpressions = sync.OnceValues(func() (*expressionPack, error) {
	pack, err := decodeExpressionPack(usagiExpressions, Usagi)
	if err != nil {
		return nil, fmt.Errorf("load Usagi expression pack: %w", err)
	}
	return pack, nil
})

func decodeExpressionPack(data []byte, character Character) (*expressionPack, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var pack expressionPack
	if err := decoder.Decode(&pack); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected exactly one expression pack")
	}
	if pack.Version != 1 || pack.Character != character {
		return nil, fmt.Errorf("unsupported pack version %d or character %q", pack.Version, pack.Character)
	}
	pack.byID = make(map[string]Expression, len(pack.Expressions))
	for i, profile := range pack.Expressions {
		if profile.ID == "" || profile.Name == "" || profile.Description == "" || profile.Usage == "" {
			return nil, fmt.Errorf("expression %d needs an ID, name, description and usage", i+1)
		}
		if _, known := pack.byID[profile.ID]; known {
			return nil, fmt.Errorf("duplicate expression ID %q", profile.ID)
		}
		f := profile.Face
		for _, value := range [...]float64{f.Focus, f.Smile, f.Doubt, f.MouthOpen, f.EyeClosure, f.Wink, f.Surprise, f.Frown} {
			if value < 0 || value > 1 {
				return nil, fmt.Errorf("expression %q has a face parameter outside 0–1", profile.ID)
			}
		}
		if profile.IdleWeight < 0 || profile.IdleWeight > 100 {
			return nil, fmt.Errorf("expression %q has an idle weight outside 0–100", profile.ID)
		}
		pack.byID[profile.ID] = profile
		pack.idleWeight += profile.IdleWeight
	}
	for _, id := range [...]string{
		neutralExpression, focusedExpression, happyExpression, curiousExpression,
		contentExpression, sleepyExpression, surprisedExpression,
	} {
		if _, known := pack.byID[id]; !known {
			return nil, fmt.Errorf("expression pack is missing %q", id)
		}
	}
	if pack.byID[neutralExpression].IdleWeight != 0 || pack.idleWeight == 0 {
		return nil, fmt.Errorf("ambient expressions need a positive weight except for the neutral fallback")
	}
	return &pack, nil
}

func (p *expressionPack) idleExpression(choice int) string {
	for _, profile := range p.Expressions {
		if choice < profile.IdleWeight {
			return profile.ID
		}
		choice -= profile.IdleWeight
	}
	return neutralExpression
}

// UsagiExpressions lists the profiles used by the desktop pet and its gallery.
func UsagiExpressions() ([]Expression, error) {
	pack, err := loadUsagiExpressions()
	if err != nil {
		return nil, err
	}
	return append([]Expression(nil), pack.Expressions...), nil
}

// DrawUsagiExpression previews one expression with the same renderer as the pet.
func (r *Renderer) DrawUsagiExpression(id string) (*image.RGBA, error) {
	pack, err := loadUsagiExpressions()
	if err != nil {
		return nil, err
	}
	profile, found := pack.byID[id]
	if !found {
		return nil, fmt.Errorf("unknown Usagi expression %q", id)
	}
	frame := r.Draw(Usagi, Pose{
		Input: InputFeedback{LeftHand: HandFeedback{Key: NoKey}, RightHand: HandFeedback{Key: NoKey}},
		face:  facePose{features: profile.Face},
	})
	head := seatedStyles[Usagi].icon
	crop := image.Rect(
		int(math.Floor(float64(head.Min.X-sceneLeft)*r.scaleX)), int(math.Floor(float64(head.Min.Y)*r.scaleY)),
		int(math.Ceil(float64(head.Max.X-sceneLeft)*r.scaleX)), int(math.Ceil(float64(head.Max.Y)*r.scaleY)),
	)
	return frame.SubImage(crop).(*image.RGBA), nil
}
