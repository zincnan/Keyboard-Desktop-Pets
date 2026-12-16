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
	"sync"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font/gofont/gobold"
)

const (
	Width, Height           = 450, 341
	sceneWidth, sceneHeight = 1536, 1024
	sceneLeft               = 183
	tableTop                = 625
)

//go:embed assets/usagi-workstation.png
var workstationPNG []byte

//go:embed assets/usagi-torso.png
var usagiTorsoPNG []byte

//go:embed assets/hachiware-workstation.png
var hachiwarePNG []byte

//go:embed assets/chiikawa-workstation.png
var chiikawaPNG []byte

type workstation struct {
	upper map[Character]*image.RGBA
	desk  *image.RGBA
}

type seatedLayers struct {
	upper  *image.RGBA
	cheeks *image.Alpha
}

var loadWorkstation = sync.OnceValues(func() (workstation, error) {
	scene, err := png.Decode(bytes.NewReader(workstationPNG))
	if err != nil {
		return workstation{}, fmt.Errorf("load workstation: %w", err)
	}
	if scene.Bounds().Dx() != sceneWidth || scene.Bounds().Dy() != sceneHeight {
		return workstation{}, fmt.Errorf("unexpected workstation dimensions %v", scene.Bounds().Size())
	}
	slice := func(y0, y1 int) *image.RGBA {
		layer := image.NewRGBA(image.Rect(0, 0, sceneWidth, y1-y0))
		draw.Draw(layer, layer.Bounds(), scene, image.Pt(0, y0), draw.Src)
		return layer
	}
	torso, err := png.Decode(bytes.NewReader(usagiTorsoPNG))
	if err != nil {
		return workstation{}, fmt.Errorf("load Usagi torso: %w", err)
	}
	const torsoX, torsoY = 568, 565
	torsoArea := image.Rect(torsoX, torsoY, 1078, tableTop)
	if torso.Bounds().Size() != torsoArea.Size() {
		return workstation{}, fmt.Errorf("unexpected Usagi torso dimensions %v", torso.Bounds().Size())
	}
	upper := slice(0, tableTop)
	// The original backdrop and face are retained outside the edited torso patch.
	draw.Draw(upper, torsoArea, torso, torso.Bounds().Min, draw.Src)
	if err := clearUsagiFeatures(upper); err != nil {
		return workstation{}, err
	}
	layers := map[Character]*image.RGBA{Usagi: upper}
	for _, asset := range []struct {
		character Character
		png       []byte
		x         int
	}{{Hachiware, hachiwarePNG, 12}, {Chiikawa, chiikawaPNG, 31}} {
		scene, err := png.Decode(bytes.NewReader(asset.png))
		if err != nil {
			return workstation{}, fmt.Errorf("load %s workstation: %w", asset.character, err)
		}
		if scene.Bounds().Size() != image.Pt(sceneWidth, sceneHeight) {
			return workstation{}, fmt.Errorf("unexpected %s workstation dimensions %v", asset.character, scene.Bounds().Size())
		}
		// Register the face and seat over the shared desktop.
		layer := image.NewRGBA(image.Rect(0, 0, sceneWidth, tableTop))
		draw.Draw(layer, layer.Bounds(), scene, image.Pt(-asset.x, 0), draw.Src)
		if err := clearFriendFeatures(layer, asset.character); err != nil {
			return workstation{}, fmt.Errorf("load %s face: %w", asset.character, err)
		}
		layers[asset.character] = layer
	}
	return workstation{upper: layers, desk: slice(tableTop, sceneHeight)}, nil
})

type Renderer struct {
	dc             *gg.Context
	base           workstation
	whale          artwork
	seated         map[Character]seatedLayers
	desktop        *image.RGBA
	whaleFrames    map[image.Image]*image.RGBA
	accessories    map[Character]map[string]accessoryLayers
	scaleX, scaleY float64
}

func NewRenderer(width, height int) (*Renderer, error) {
	whale, err := loadWhaleArtwork()
	if err != nil {
		return nil, err
	}
	base, err := loadWorkstation()
	if err != nil {
		return nil, err
	}
	font, err := truetype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	dc := gg.NewContext(width, height)
	board := gg.NewContext(width, height)
	scaleX, scaleY := float64(width)/(sceneWidth-sceneLeft), float64(height)/sceneHeight
	top := int(math.Round(tableTop * scaleY))
	desktop := board.Image().(*image.RGBA)
	xdraw.ApproxBiLinear.Scale(desktop, image.Rect(0, top, width, height), base.desk, visibleScene(base.desk.Bounds()), draw.Src, nil)
	for _, ctx := range []*gg.Context{dc, board} {
		ctx.SetLineCap(gg.LineCapRound)
		ctx.SetLineJoin(gg.LineJoinRound)
		ctx.SetFontFace(truetype.NewFace(font, &truetype.Options{Size: 14, DPI: 72}))
	}
	board.Scale(scaleX, scaleY)
	board.Translate(-sceneLeft, 0)
	drawKeyboard(board)
	seated := make(map[Character]seatedLayers, len(base.upper))
	accessories := make(map[Character]map[string]accessoryLayers, len(base.upper))
	for character, layer := range base.upper {
		if _, err := expressionLoaders[character](); err != nil {
			return nil, err
		}
		pack, err := accessoryLoaders[character]()
		if err != nil {
			return nil, err
		}
		accessories[character] = prepareAccessories(pack, scaleX, scaleY)
		upper := image.NewRGBA(image.Rect(0, 0, width, top))
		xdraw.ApproxBiLinear.Scale(upper, upper.Bounds(), layer, visibleScene(layer.Bounds()), draw.Src, nil)
		seated[character] = seatedLayers{upper, seatedCheekMask(seatedStyles[character], width, height, scaleX, scaleY)}
	}
	return &Renderer{
		dc: dc, base: base, whale: whale, seated: seated, desktop: desktop,
		whaleFrames: make(map[image.Image]*image.RGBA), scaleX: scaleX, scaleY: scaleY,
		accessories: accessories,
	}, nil
}

func visibleScene(bounds image.Rectangle) image.Rectangle {
	bounds.Min.X += sceneLeft
	return bounds
}

func (r *Renderer) Draw(character Character, pose Pose) *image.RGBA {
	d := r.dc
	canvas := d.Image().(*image.RGBA)
	clear(canvas.Pix)
	d.Push()
	d.Scale(r.scaleX, r.scaleY)
	d.Translate(-sceneLeft, 0)
	outfit := r.accessories[character]
	headwear, eyewear := outfit[pose.Outfit.Headwear], outfit[pose.Outfit.Eyewear]
	drawAccessoryLayer(canvas, headwear.back)
	layers, seated := r.seated[character]
	style := seatedStyles[character]
	if seated {
		upper := layers.upper.Bounds()
		upper.Min.Y = max(upper.Min.Y, headwear.coversAbove)
		draw.Draw(canvas, upper, layers.upper, upper.Min, draw.Over)
	} else {
		r.drawWhale(canvas, pose)
	}
	draw.Draw(canvas, canvas.Bounds(), r.desktop, image.Point{}, draw.Over)
	drawActiveKeys(d, character, pose.Input)

	rest := restingMouse(character)
	mouse := spot{rest.x + pose.Input.Mouse.x, rest.y + pose.Input.Mouse.y}
	drawMouse(d, mouse, pose.Input)
	drawArms(d, character, pose, mouse)
	if seated {
		cheeks := layers.cheeks.Bounds()
		draw.DrawMask(canvas, cheeks, layers.upper, cheeks.Min, layers.cheeks, cheeks.Min, draw.Over)
		drawAnimatedFace(d, character, style, pose)
		// Let the snack and paw pass in front of facial accessories.
		if pose.Outfit.Facewear != "medical-mask" || !seatedHasSnack(pose) {
			drawAccessoryLayer(canvas, outfit[pose.Outfit.Facewear].front)
		}
		if seatedHasSnack(pose) {
			drawSeatedSnack(d, character, style, pose)
			// Keep the shoulder behind the cheek, with the arm in front as it eats.
			shoulder := cheeks.Intersect(image.Rect(
				int((style.leftShoulder.x-32-sceneLeft)*r.scaleX), cheeks.Min.Y,
				cheeks.Max.X, int(606*r.scaleY),
			))
			draw.DrawMask(canvas, shoulder, layers.upper, shoulder.Min, layers.cheeks, shoulder.Min, draw.Over)
		}
	}
	drawAccessoryLayer(canvas, headwear.front)
	drawAccessoryLayer(canvas, eyewear.front)
	if pose.job == Holding {
		drawHeldDocument(d, character)
	}
	if pose.face.signal != noFaceSignal {
		drawFaceSignal(d, style.signal, pose.face)
	} else {
		if pose.Listening {
			drawMusic(d, character, pose.MusicTime)
		}
		drawSceneEffects(d, character, pose)
	}
	d.Pop()
	return canvas
}

func (r *Renderer) drawWhale(canvas *image.RGBA, pose Pose) {
	switch pose.Mood {
	case Greeting, Snack, Sleeping:
	default:
		pose.Mood = Idle
		pose.MoodElapsed = pose.Time
	}
	const whaleScale = 4.15
	frame := r.whale.frame(pose.Mood, pose.MoodElapsed)
	prepared, ok := r.whaleFrames[frame]
	if !ok {
		w := int(math.Round(float64(spriteWidth) * whaleScale * r.scaleX))
		h := int(math.Round(float64(spriteHeight) * whaleScale * r.scaleY))
		prepared = image.NewRGBA(image.Rect(0, 0, w, h))
		xdraw.ApproxBiLinear.Scale(prepared, prepared.Bounds(), frame, frame.Bounds(), draw.Src, nil)
		r.whaleFrames[frame] = prepared
	}
	x := int(math.Round((835 - sceneLeft - whaleScale*spriteWidth*.5) * r.scaleX))
	y := int(math.Round((738 - whaleScale*float64(r.whale.ground)) * r.scaleY))
	draw.Draw(canvas, prepared.Bounds().Add(image.Pt(x, y)), prepared, image.Point{}, draw.Src)
}

func (r *Renderer) DrawIcon(character Character) *image.RGBA {
	d := r.dc
	canvas := d.Image().(*image.RGBA)
	clear(canvas.Pix)
	d.Push()
	if style, ok := seatedStyles[character]; ok {
		crop := style.icon
		d.Scale(float64(d.Width())/float64(crop.Dx()), float64(d.Height())/float64(crop.Dy()))
		d.DrawImage(r.base.upper[character], -crop.Min.X, -crop.Min.Y)
		d.Translate(-float64(crop.Min.X), -float64(crop.Min.Y))
		pack, _ := expressionLoaders[character]()
		drawAnimatedFace(d, character, style, Pose{face: facePose{features: pack.byID[neutralExpression].Face}})
	} else {
		f := r.whale.frame(Idle, 0)
		b := f.Bounds().Min
		d.Scale(float64(d.Width())/137, float64(d.Height())/155)
		d.DrawImage(f, -b.X-28, -b.Y-39)
	}
	d.Pop()
	return canvas
}

func rgba(c uint32, a float64) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: uint8(clamp(a, 0, 1)*255 + .5)}
}

func oval(d *gg.Context, x, y, rx, ry float64, tint uint32, opacity float64) {
	d.DrawEllipse(x, y, rx, ry)
	d.SetColor(rgba(tint, opacity))
	d.Fill()
}

func stroke(d *gg.Context, tint uint32, width float64) {
	x0, y0 := d.TransformPoint(0, 0)
	x1, y1 := d.TransformPoint(1, 0)
	d.SetLineWidth(width * math.Hypot(x1-x0, y1-y0))
	d.SetColor(rgba(tint, 1))
	d.Stroke()
}

func fillStroke(d *gg.Context, fill, ink uint32, width float64) {
	d.SetColor(rgba(fill, 1))
	d.FillPreserve()
	stroke(d, ink, width)
}

func star(d *gg.Context, x, y, length float64, tint uint32, opacity float64) {
	d.MoveTo(x, y-length)
	d.QuadraticTo(x+length*.19, y-length*.2, x+length, y)
	d.QuadraticTo(x+length*.19, y+length*.2, x, y+length)
	d.QuadraticTo(x-length*.19, y+length*.2, x-length, y)
	d.QuadraticTo(x-length*.19, y-length*.2, x, y-length)
	d.ClosePath()
	d.SetColor(rgba(tint, opacity))
	d.Fill()
}
