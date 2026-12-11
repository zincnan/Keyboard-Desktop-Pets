package pet

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
)

type accessoryLayers struct {
	back, front image.Image
}

func prepareAccessories(pack *accessoryPack, scaleX, scaleY float64) map[string]accessoryLayers {
	layers := make(map[string]accessoryLayers, len(pack.Items))
	for _, item := range pack.Items {
		x, y, w, h := item.Bounds[0], item.Bounds[1], item.Bounds[2], item.Bounds[3]
		bounds := image.Rect(
			int(math.Floor(float64(x-sceneLeft)*scaleX)), int(math.Floor(float64(y)*scaleY)),
			int(math.Ceil(float64(x+w-sceneLeft)*scaleX)), int(math.Ceil(float64(y+h)*scaleY)),
		)
		img := image.NewRGBA(bounds)
		xdraw.ApproxBiLinear.Scale(img, bounds, item.sprite, item.sprite.Bounds(), draw.Src, nil)
		layer := accessoryLayers{front: img}
		if boundary := max(item.BehindUntilY, item.BehindBelowY); boundary > 0 {
			split := int(math.Round(float64(boundary) * scaleY))
			layer.back = img.SubImage(image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, split))
			layer.front = img.SubImage(image.Rect(bounds.Min.X, split, bounds.Max.X, bounds.Max.Y))
			if item.BehindBelowY > 0 {
				layer.back, layer.front = layer.front, layer.back
			}
		}
		layers[item.ID] = layer
	}
	return layers
}

func drawAccessoryLayer(canvas *image.RGBA, layer image.Image) {
	if layer != nil {
		draw.Draw(canvas, layer.Bounds(), layer, layer.Bounds().Min, draw.Over)
	}
}

// DrawUsagiOutfit renders a fixed combination through the same layers as the pet.
func (r *Renderer) DrawUsagiOutfit(outfit Outfit, listening bool) (*image.RGBA, error) {
	if outfit.Headwear == "" {
		outfit.Headwear = NoAccessory
	}
	if outfit.Eyewear == "" {
		outfit.Eyewear = NoAccessory
	}
	if normalized := NormalizeOutfit(Usagi, outfit); normalized != outfit || outfit.Headwear == AutoAccessory || outfit.Eyewear == AutoAccessory {
		return nil, fmt.Errorf("the outfit preview needs fixed accessories or empty slots")
	}
	return r.Draw(Usagi, Pose{
		Input:  InputFeedback{LeftHand: HandFeedback{Key: NoKey}, RightHand: HandFeedback{Key: NoKey}},
		Outfit: outfit, Listening: listening, MusicTime: .42,
	}), nil
}

func drawUsagiMusic(d *gg.Context, elapsed float64) {
	const tint = 0xb46c8c
	for i := 0; i < 2; i++ {
		t := math.Mod(elapsed*.88+float64(i)*.53, 1)
		alpha := math.Sin(math.Pi * t)
		x := 512 - t*37 - float64(i)*24
		y := 334 - t*82 + float64(i)*23
		oval(d, x-4, y, 10, 6, tint, alpha)
		d.DrawRoundedRectangle(x+.5, y-31, 6, 33, 3)
		d.DrawRoundedRectangle(x+2, y-31, 13, 6, 3)
		d.SetColor(rgba(tint, alpha))
		d.Fill()
	}
}
