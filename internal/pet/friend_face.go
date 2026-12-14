package pet

import (
	_ "embed"
	"image"

	"github.com/fogleman/gg"
)

//go:embed assets/hachiware-face-patch.png
var hachiwareFacePNG []byte

//go:embed assets/chiikawa-face-patch.png
var chiikawaFacePNG []byte

func clearFriendFeatures(upper *image.RGBA, character Character) error {
	switch character {
	case Hachiware:
		regions := []facePatchOval{
			{754, 373, 18, 15}, {898, 373, 18, 15},
			{750, 426, 40, 39}, {905, 426, 40, 39}, {829, 495, 54, 46},
		}
		return blendFacePatch(upper, hachiwareFacePNG, image.Rect(697, 352, 959, 546), nil, regions)
	case Chiikawa:
		brows := []image.Rectangle{image.Rect(714, 320, 788, 369), image.Rect(871, 320, 949, 369)}
		regions := []facePatchOval{{754, 412, 40, 39}, {910, 413, 40, 39}, {833, 476, 54, 42}}
		return blendFacePatch(upper, chiikawaFacePNG, image.Rect(698, 316, 962, 518), brows, regions)
	}
	return nil
}

type friendFaceStyle struct {
	eyes  animatedEyes
	brows [2]spot
	mouth spot
	dots  bool
}

var friendFaces = map[Character]friendFaceStyle{
	Hachiware: {
		eyes: animatedEyes{
			radius: spot{33, 32}, gaze: spot{13, 11}, upperShine: spot{15.5, 12.5},
			lowerShine: spot{13, 4.3}, lidHalfWidth: 24,
		},
		brows: [2]spot{{754, 373}, {898, 373}}, mouth: spot{829, 467}, dots: true,
	},
	Chiikawa: {
		eyes: animatedEyes{
			radius: spot{33, 32}, gaze: spot{10, 10}, upperShine: spot{15, 11.6},
			lowerShine: spot{13, 4.5}, lidHalfWidth: 23,
		},
		brows: [2]spot{{751, 344}, {908, 344}}, mouth: spot{833, 461},
	},
}

func drawAnimatedFace(d *gg.Context, character Character, seated seatedStyle, pose Pose) {
	if character == Usagi {
		drawUsagiFace(d, seated, pose)
		return
	}
	style := friendFaces[character]
	face := pose.face
	for i, center := range seated.eyes {
		side := float64(i*2 - 1)
		drawFriendBrow(d, style.brows[i], side, face.features, style.dots)
		drawAnimatedEye(d, center, side, face, style.eyes)
	}
	open := face.features.MouthOpen
	if pose.Mood == Yawn {
		open = max(open, face.blink*.68)
	}
	drawFriendMouth(d, style.mouth, open, face.features)
}

func drawFriendBrow(d *gg.Context, center spot, side float64, f faceFeatures, dots bool) {
	x := center.x
	y := center.y - 12*f.Surprise + 6*f.Focus + 5*f.Doubt*side - 7*f.Frown
	if dots {
		radius := 6.8 + 4*f.Focus + 1.5*f.Doubt
		oval(d, x, y, radius, 4.4-.7*f.Focus, faceInk, 1)
		return
	}
	d.MoveTo(x-20*side, y+6*f.Frown+4*f.Focus)
	d.QuadraticTo(x+2*side, y-3-6*f.Frown-5*f.Doubt*side, x+20*side, y+10-3*f.Smile)
	stroke(d, faceInk, 8.2)
}

func drawFriendMouth(d *gg.Context, mouth spot, open float64, f faceFeatures) {
	x, y := mouth.x, mouth.y
	halfWidth := blend(36+4*f.Smile-5*f.Focus-7*f.Doubt-6*f.Frown, 15, f.Surprise)
	corner := y + 1 - 6*f.Smile + 13*f.Frown + 5*f.Doubt
	dip := y + 16 - 6*f.Frown
	open = smoothProgress((open - .1) / .53)
	if open > .015 {
		height, width := 27*open, halfWidth*.58
		d.MoveTo(x-width, y+9)
		d.CubicTo(x-width*.9, y+13+height, x+width*.9, y+13+height, x+width, y+9)
		d.ClosePath()
		fillStroke(d, 0x8e483b, faceInk, blend(5, 8, open))
		oval(d, x, y+11+height*.61, 10.5*open, 5.6*open, 0xffa89c, open)
	}
	d.MoveTo(x-halfWidth, corner)
	d.CubicTo(x-halfWidth+5, dip, x-7, dip+4, x, y-4)
	d.CubicTo(x+7, dip+4, x+halfWidth-5, dip, x+halfWidth, corner)
	stroke(d, faceInk, 8.6)
	oval(d, x, y-5, 6.9, 7.2, faceInk, 1)
	chin := y + 33 + 19*open
	d.MoveTo(x-8, chin)
	d.QuadraticTo(x, chin+5, x+8, chin)
	stroke(d, faceInk, 7)
}
