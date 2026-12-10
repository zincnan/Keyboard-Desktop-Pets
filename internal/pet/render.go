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

type workstation struct {
	upper, desk *image.RGBA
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
	return workstation{upper: upper, desk: slice(tableTop, sceneHeight)}, nil
})

type Renderer struct {
	dc             *gg.Context
	base           workstation
	whale          artwork
	upper          *image.RGBA
	cheeks         *image.Alpha
	desktop        *image.RGBA
	whaleFrames    map[image.Image]*image.RGBA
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
	upper := image.NewRGBA(image.Rect(0, 0, width, top))
	xdraw.ApproxBiLinear.Scale(upper, upper.Bounds(), base.upper, visibleScene(base.upper.Bounds()), draw.Src, nil)
	return &Renderer{
		dc: dc, base: base, whale: whale, upper: upper, desktop: desktop,
		cheeks:      usagiCheekMask(width, height, scaleX, scaleY),
		whaleFrames: make(map[image.Image]*image.RGBA), scaleX: scaleX, scaleY: scaleY,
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
	if character == Usagi {
		draw.Draw(canvas, r.upper.Bounds(), r.upper, image.Point{}, draw.Src)
	} else {
		r.drawWhale(canvas, pose)
	}
	draw.Draw(canvas, canvas.Bounds(), r.desktop, image.Point{}, draw.Over)
	drawActiveKeys(d, character, pose.Input)

	mouse := spot{430 + pose.Input.Mouse.x, 748 + pose.Input.Mouse.y}
	if character == Usagi {
		mouse.x += 17
		mouse.y -= 10
	}
	drawMouse(d, mouse, pose.Input)
	drawArms(d, character, pose, mouse)
	if character == Usagi {
		cheeks := r.cheeks.Bounds()
		draw.DrawMask(canvas, cheeks, r.upper, cheeks.Min, r.cheeks, cheeks.Min, draw.Over)
		drawUsagiFace(d, pose)
	}
	drawSceneEffects(d, character, pose)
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
	if character == Usagi {
		d.Scale(float64(d.Width())/590, float64(d.Height())/590)
		d.DrawImage(r.base.upper, -536, -18)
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
