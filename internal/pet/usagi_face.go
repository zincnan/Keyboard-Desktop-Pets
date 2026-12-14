package pet

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"github.com/fogleman/gg"
)

//go:embed assets/usagi-face-patch.png
var usagiFacePNG []byte

const faceInk = 0x371a11

type facePatchOval struct{ x, y, width, height float64 }

func clearUsagiFeatures(upper *image.RGBA) error {
	area := image.Rect(659, 299, 1001, 530)
	eyebrows := []image.Rectangle{image.Rect(659, 299, 795, 403), image.Rect(871, 299, 1001, 403)}
	regions := []facePatchOval{{760, 413, 40, 40}, {903, 414, 41, 40}, {833, 480, 52, 40}}
	return blendFacePatch(upper, usagiFacePNG, area, eyebrows, regions)
}

func blendFacePatch(upper *image.RGBA, pixels []byte, area image.Rectangle, eyebrows []image.Rectangle, regions []facePatchOval) error {
	skin, err := png.Decode(bytes.NewReader(pixels))
	if err != nil {
		return fmt.Errorf("load face patch: %w", err)
	}
	if skin.Bounds().Size() != area.Size() {
		return fmt.Errorf("unexpected face patch dimensions %v", skin.Bounds().Size())
	}
	// Feather in the skin around individual features. The original cheeks,
	// silhouette and texture between the features stay on the seated layer.
	mask := image.NewAlpha(area)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			alpha := 0.0
			for _, brow := range eyebrows {
				edge := min(x-brow.Min.X, brow.Max.X-x, y-brow.Min.Y, brow.Max.Y-y)
				alpha = max(alpha, smoothProgress(float64(edge)/10))
			}
			for _, r := range regions {
				dist := math.Hypot((float64(x)-r.x)/r.width, (float64(y)-r.y)/r.height)
				alpha = max(alpha, smoothProgress((1-dist)/.19))
			}
			mask.SetAlpha(x, y, color.Alpha{A: uint8(alpha*255 + .5)})
		}
	}
	draw.DrawMask(upper, area, skin, skin.Bounds().Min, mask, area.Min, draw.Over)
	return nil
}

func drawUsagiFace(d *gg.Context, style seatedStyle, pose Pose) {
	face := pose.face
	for i, center := range style.eyes {
		side := float64(i*2 - 1)
		drawUsagiBrow(d, side, face)
		drawAnimatedEye(d, center, side, face, usagiEyes)
	}
	open := face.features.MouthOpen
	if pose.Mood == Yawn {
		open = max(open, face.blink*.72)
	}
	drawUsagiMouth(d, open, face.features)
}

func drawUsagiBrow(d *gg.Context, side float64, face facePose) {
	f := face.features
	p := func(dx, y float64) (float64, float64) {
		return faceCenterX + dx*side + face.gaze.x*1.5, y + face.gaze.y*3
	}
	lift := 15 * f.Surprise
	rest := 11 * f.EyeClosure * (1 - f.Smile)
	d.MoveTo(p(157, 388-17*f.Focus-6*f.Smile+face.blink*4-lift+rest+9*f.Frown))
	ax, ay := p(141, 349-11*f.Focus-9*f.Smile-7*f.Doubt*side-lift+rest+10*f.Frown)
	bx, by := p(101, 311-12*f.Smile-19*f.Doubt*side+14*f.Focus-lift+rest-3*f.Frown)
	cx, cy := p(57, 318+15*f.Focus-9*f.Smile-14*f.Doubt*side-lift+rest-14*f.Frown)
	d.CubicTo(ax, ay, bx, by, cx, cy)
	stroke(d, faceInk, 8)
}

type animatedEyes struct {
	radius, gaze, upperShine, lowerShine spot
	lidHalfWidth                         float64
}

var usagiEyes = animatedEyes{
	radius: spot{29, 29}, gaze: spot{14, 13}, upperShine: spot{10.5, 8.5}, lowerShine: spot{8.5, 4.1}, lidHalfWidth: 20,
}

func drawAnimatedEye(d *gg.Context, center spot, side float64, face facePose, style animatedEyes) {
	const white = 0xfff9f5
	f := face.features
	closure := max(face.blink, f.EyeClosure)
	if side > 0 {
		closure = max(closure, f.Wink)
	}
	open := 1 - closure
	x := center.x + style.gaze.x*face.gaze.x
	y := center.y + style.gaze.y*face.gaze.y - 5*f.Smile + 7*f.EyeClosure*(1-f.Smile)
	rx := style.radius.x + 1.5*f.Doubt + 4*f.Surprise
	ry := (style.radius.y - 6*f.Focus - 4*f.Smile + 3*f.Doubt + 6*f.Surprise) * open
	if ry > 4 {
		oval(d, x, y, rx, ry, faceInk, 1)
		shine := smoothProgress((open - .22) / .45)
		oval(d, x-3+face.gaze.x*3, y-ry*.32, (style.upperShine.x+3*f.Frown)*shine, (style.upperShine.y+2*f.Frown)*open*shine, white, 1)
		oval(d, x+1+face.gaze.x*2, y+ry*.42, (style.lowerShine.x+3*f.Frown)*shine, (style.lowerShine.y+2*f.Frown)*open*shine, white, 1)
	}
	if open < .29 {
		// Return the eyelid to the eye socket as the dark shape closes.
		untilClosed := smoothProgress(open / .29)
		x = blend(center.x, x, untilClosed)
		y = blend(center.y, y, untilClosed)
		d.MoveTo(x-style.lidHalfWidth, y+4)
		d.QuadraticTo(x, y+16-23*f.Smile, x+style.lidHalfWidth, y+4)
		stroke(d, faceInk, blend(7, 3.2, untilClosed))
	}
}

func drawUsagiMouth(d *gg.Context, open float64, features faceFeatures) {
	const x, y = 834.0, 462.0
	round := features.Surprise
	frown := features.Frown
	cornerX := blend(35+3*features.Smile-6*features.Focus-8*features.Doubt-9*frown, 14, round)
	cornerY := y + blend(7-10*features.Smile+4*features.Doubt+20*frown, 28, round)
	bendY := y + blend(23-8*frown, 12, round)
	innerY := y + blend(27-13*frown, 13, round)
	centerY := y + blend(5+8*frown, 13, round)
	oval(d, x, y, 7.6, 8.3, faceInk, 1)
	d.MoveTo(x-cornerX, cornerY)
	d.CubicTo(x-cornerX+2, bendY, x-6, innerY, x, centerY)
	d.CubicTo(x+7, innerY, x+cornerX-2, bendY, x+cornerX, cornerY)
	if open > .13 {
		d.CubicTo(x+cornerX*.8, y+23+25*open+10*round, x-16, y+29+23*open+5*round, x-cornerX, cornerY)
		d.ClosePath()
		fillStroke(d, 0x914732, faceInk, 7.8)
		if open > .54 {
			oval(d, x+1, y+21+9*open, 11, 4.2, 0xf69889, 1)
		}
		return
	}
	stroke(d, faceInk, 7.8)
	curl := (1 - .72*features.Smile) * (1 - frown)
	d.MoveTo(x-8+5*frown, y+21-7*frown)
	d.QuadraticTo(x-8+5*frown-4*curl, y+21-7*frown+18*curl, x-8+5*frown+13*curl, y+21-7*frown+21*curl)
	stroke(d, faceInk, 7.2)
}

func drawFaceSignal(d *gg.Context, at spot, face facePose) {
	if face.signal == noFaceSignal {
		return
	}
	p := face.signalProgress
	alpha := smoothProgress(p/.19) * smoothProgress((1-p)/.27)
	x, y := at.x, at.y-30*p
	label := "?"
	tint := uint32(0xffe59c)
	if face.signal == surpriseSignal {
		label, tint = "!", 0xffbf91
	}
	bubble := 25 + 10*smoothProgress(p/.21)
	oval(d, x, y, bubble, bubble, faceInk, alpha*.82)
	oval(d, x, y, bubble-4, bubble-4, tint, alpha)
	d.Push()
	d.Translate(x, y-2)
	d.Scale(3.4, 3.4)
	d.SetColor(rgba(faceInk, alpha))
	d.DrawStringAnchored(label, 0, 0, .5, .5)
	d.Pop()
}
