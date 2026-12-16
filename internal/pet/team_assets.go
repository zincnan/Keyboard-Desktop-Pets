package pet

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"sync"

	"github.com/fogleman/gg"
)

//go:embed assets/teams/crew.png
var teamPNG []byte

//go:embed assets/teams/crew.json
var teamIndex []byte

func (job Assignment) themed() bool {
	return job == Ambulance || job == Detective || job == Magic || job == Vault
}

// crew.json stores [x,y,width,height,pivotX,pivotY] in design units.
// Sprite bounds are relative to their pivot, e.g. eye centre or axle.
type teamSprites map[string]*image.RGBA

var loadTeamSprites = sync.OnceValues(func() (teamSprites, error) {
	sheet, err := png.Decode(bytes.NewReader(teamPNG))
	if err != nil {
		return nil, err
	}
	var index map[string][6]int
	if err := json.Unmarshal(teamIndex, &index); err != nil {
		return nil, err
	}
	sprites := make(teamSprites, len(index))
	for name, v := range index {
		at := image.Pt(v[0], v[1]).Mul(2)
		size := image.Pt(v[2], v[3]).Mul(2)
		pivot := image.Pt(v[4], v[5]).Mul(2)
		rect := image.Rectangle{Max: size}
		if rect.Empty() || !rect.Add(at).In(sheet.Bounds()) {
			return nil, fmt.Errorf("invalid team sprite %q", name)
		}
		sprite := image.NewRGBA(rect.Sub(pivot))
		draw.Draw(sprite, sprite.Bounds(), sheet, at, draw.Src)
		sprites[name] = sprite
	}
	return sprites, nil
})

func (s teamSprites) put(d *gg.Context, name string, x, y, scale, angle float64) {
	if scale <= 0 {
		return
	}
	img := s[name]
	d.Push()
	d.Translate(x, y)
	d.Rotate(angle)
	d.Scale(scale/2, scale/2)
	d.DrawImage(img, 0, 0)
	d.Pop()
}
