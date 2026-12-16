package pet

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"sync"

	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
)

//go:embed assets/teams/leaders.png
var leaderPNG []byte

//go:embed assets/teams/crew.png
var teamPNG []byte

//go:embed assets/teams/crew.json
var teamIndex []byte

func (job Assignment) themed() bool {
	return job == Ambulance || job == Detective || job == Magic || job == Vault
}

// The nurse uses the existing cap and mask. The three extra rows are
// transparent overlays, registered to the midpoint between the eyes.
var leaderRows = map[Assignment]int{Detective: 0, Magic: 1, Vault: 2}
var leaderColumns = map[Character]int{Usagi: 0, Hachiware: 1, Chiikawa: 2}
var loadLeaders = sync.OnceValues(func() (image.Image, error) {
	return png.Decode(bytes.NewReader(leaderPNG))
})

type leaderLayer struct {
	job   Assignment
	actor Character
	front *image.RGBA
}

// Keep just the current scaled overlay. A new renderer owns each DPI/size.
func (r *Renderer) drawLeader(dst *image.RGBA, job Assignment, actor Character) {
	row, ok := leaderRows[job]
	if !ok {
		return
	}
	col, ok := leaderColumns[actor]
	if !ok {
		return
	}
	if r.workwear.job != job || r.workwear.actor != actor {
		sheet, err := loadLeaders()
		if err != nil {
			return
		}
		const w, h = 600, 620
		src := image.Rect(0, 0, w, h).Add(image.Pt(col*w, row*h))
		eyes := seatedStyles[actor].eyes
		x := (eyes[0].x+eyes[1].x)/2 - sceneLeft - 300
		y := eyes[0].y - 420
		bounds := image.Rect(int(math.Round(x*r.scaleX)), int(math.Round(y*r.scaleY)), int(math.Round((x+w)*r.scaleX)), int(math.Round((y+h)*r.scaleY)))
		front := image.NewRGBA(bounds)
		xdraw.ApproxBiLinear.Scale(front, bounds, sheet, src, draw.Src, nil)
		r.workwear = leaderLayer{job, actor, front}
	}
	drawAccessoryLayer(dst, r.workwear.front)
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
