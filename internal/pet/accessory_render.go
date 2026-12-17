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
	coversAbove int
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
		layer := accessoryLayers{
			front: img, coversAbove: int(math.Round(float64(item.CoversAboveY) * scaleY)),
		}
		if item.BrimDrop > 0 {
			layer.back, layer.front = splitBrim(img, float64(item.BehindBelowY)*scaleY, float64(item.BrimDrop)*scaleY)
		} else if boundary := max(item.BehindUntilY, item.BehindBelowY); boundary > 0 {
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

// The front rim follows the upper half of an ellipse. Separate it from
// the underside once per renderer size so the head occludes only the rear.
func splitBrim(img *image.RGBA, centerY, drop float64) (back, front image.Image) {
	b := img.Bounds()
	rear := image.NewRGBA(image.Rect(b.Min.X, int(math.Round(centerY)), b.Max.X, b.Max.Y))
	for y := rear.Rect.Min.Y; y < b.Max.Y; y++ {
		v := math.Max(0, 1-(float64(y)+.5-centerY)/drop)
		inset := int(math.Round(.5 * float64(b.Dx()) * (1 - math.Sqrt(1-v*v))))
		left, right := b.Min.X+inset, b.Max.X-inset
		row := img.Pix[img.PixOffset(left, y):img.PixOffset(right, y)]
		copy(rear.Pix[rear.PixOffset(left, y):], row)
		clear(row)
	}
	return rear, img.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, int(math.Ceil(centerY+drop))))
}

func drawAccessoryLayer(canvas *image.RGBA, layer image.Image) {
	if layer != nil {
		draw.Draw(canvas, layer.Bounds(), layer, layer.Bounds().Min, draw.Over)
	}
}

// DrawUsagiOutfit renders a fixed combination through the same layers as the pet.
func (r *Renderer) DrawUsagiOutfit(outfit Outfit, listening bool) (*image.RGBA, error) {
	return r.DrawOutfit(Usagi, outfit, listening)
}

// DrawOutfit renders a character with fixed accessories and a neutral face.
func (r *Renderer) DrawOutfit(character Character, outfit Outfit, listening bool) (*image.RGBA, error) {
	if outfit.Headwear == "" {
		outfit.Headwear = NoAccessory
	}
	if outfit.Facewear == "" {
		outfit.Facewear = NoAccessory
	}
	if outfit.Eyewear == "" {
		outfit.Eyewear = NoAccessory
	}
	if normalized := NormalizeOutfit(character, outfit); normalized != outfit || outfit.Headwear == AutoAccessory || outfit.Eyewear == AutoAccessory || outfit.Facewear == AutoAccessory {
		return nil, fmt.Errorf("the outfit preview needs fixed accessories or empty slots")
	}
	pack, err := expressionLoaders[character]()
	if err != nil {
		return nil, err
	}
	return r.Draw(character, Pose{
		Input:  InputFeedback{LeftHand: HandFeedback{Key: NoKey}, RightHand: HandFeedback{Key: NoKey}},
		Outfit: outfit, Listening: listening, MusicTime: .42,
		face: facePose{features: pack.byID[neutralExpression].Face},
	}), nil
}

func drawMusic(d *gg.Context, character Character, elapsed float64) {
	tint := uint32(0xb46c8c)
	if character == Hachiware {
		tint = 0x668bb9
	}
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

// DrawAccessoryOverlay supplies the gallery with a transparent, full-size
// layer. Headwear needs the desk pet behind it and uses DrawOutfit instead.
func (r *Renderer) DrawAccessoryOverlay(character Character, id string) (*image.RGBA, error) {
	layer, ok := r.accessories[character][id]
	if !ok {
		return nil, fmt.Errorf("unknown accessory %q", id)
	}
	frame := image.NewRGBA(r.desktop.Bounds())
	drawAccessoryLayer(frame, layer.front)
	return frame, nil
}
