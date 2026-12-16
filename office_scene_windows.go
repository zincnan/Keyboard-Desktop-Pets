package main

import (
	"context"
	"image"
	"math"
	"time"
	"unsafe"

	"desktop-pet/internal/office"
	"desktop-pet/internal/pet"
	"github.com/fogleman/gg"
	"golang.org/x/sys/windows"
)

const storyDuration = 5.8

var assignment = [office.Count]pet.Assignment{
	office.Check: pet.Ambulance, office.Print: pet.Printer, office.Summary: pet.Notebook,
	office.Merge: pet.Binder, office.Split: pet.Scissors, office.Compress: pet.Parcel,
	office.Extract: pet.Unpack, office.Delete: pet.Garbage,
	office.ImageWordAI: pet.Binder, office.ImageExcelAI: pet.Notebook,
	office.PDFWordAI: pet.Binder, office.PDFExcelAI: pet.Notebook, office.PDFWord: pet.Binder, office.PDFExcel: pet.Notebook, office.PDFPNG: pet.Printer,
}

type overlay struct {
	window uintptr
	*surface
}
type officeScene struct {
	crew, bubble    overlay
	targets         chan [2]point
	pickup, dropoff point
	label           string
	updated         time.Time
	dismissed       bool
}

func (a *application) newOverlay(w, h int, transparent bool) overlay {
	s, e := newSurface(w, h)
	if e != nil {
		return overlay{}
	}
	style := uintptr(exLayered | exTopmost | exToolWindow | exNoActivate)
	if transparent {
		style |= 0x20
	}
	var m windows.Handle
	windows.GetModuleHandleEx(2, nil, &m)
	handle, _, _ := createWindow.Call(style, uintptr(unsafe.Pointer(wide(windowClassID))), 0, wsPopup, 0, 0, uintptr(w), uintptr(h), a.window, 0, uintptr(m), 0)
	if handle == 0 {
		s.close()
		return overlay{}
	}
	return overlay{handle, s}
}
func (o overlay) close() {
	if o.window != 0 {
		destroyWindow.Call(o.window)
		o.surface.close()
	}
}
func (o overlay) hide() {
	if o.window != 0 {
		showWindow.Call(o.window, 0)
	}
}
func (s *officeScene) close() { s.bubble.close(); s.crew.close() }

func (a *application) newOfficeScene(ctx context.Context, op office.Action, path string, story bool) *officeScene {
	px := func(n int) int { return n * int(a.dpi) / 96 }
	s := &officeScene{bubble: a.newOverlay(px(246), px(61), false)}
	if story {
		if a.crew == nil {
			a.crew = pet.NewCrew()
		}
		scale := float64(a.dpi) / 96 * math.Max(.72, math.Min(1.5, float64(a.preferences.Scale)/100))
		s.crew = a.newOverlay(int(240*scale), int(150*scale), true)
		area := a.displayArea()
		s.pickup = point{area.Left + (area.Right-area.Left)/2, area.Bottom}
		s.dropoff = point{area.Left + int32(px(130)), area.Bottom}
		s.targets = make(chan [2]point, 1)
		go func(dest chan<- [2]point) { dest <- locate(ctx, path, op == office.Delete) }(s.targets)
	}
	return s
}

// Integrate speed changes from the current frame. The crew waits at home for
// Explorer, so a late icon position can never move the target mid-journey.
func (j *officeJob) advance(now time.Time, speed float64) {
	dt := min(.08, max(0., now.Sub(j.lastFrame).Seconds()))
	j.lastFrame = now
	j.elapsed += dt * speed / 1.5
	if s := j.scene; s != nil && s.targets != nil {
		select {
		case pt := <-s.targets:
			if pt[0] != (point{}) {
				s.pickup = pt[0]
			}
			if pt[1] != (point{}) {
				s.dropoff = pt[1]
			}
			s.targets = nil
		default:
			if now.Sub(j.started) < 2500*time.Millisecond {
				j.elapsed = min(j.elapsed, .54)
			} else {
				s.targets = nil
			}
		}
	}
}

func (a *application) officePose(p *pet.Pose) {
	if a.holding {
		p.Work(pet.Holding, 0)
		return
	}
	if j := a.job; j != nil && j.story && !j.done {
		p.Work(assignment[j.op], j.elapsed)
	}
}

func (a *application) bubbleEvent(w uintptr, msg uint32) bool {
	j := a.job
	if j == nil || j.scene == nil || w == 0 || w != j.scene.bubble.window {
		return false
	}
	switch msg {
	case wmLeftUp:
		s := j.scene
		if j.done {
			s.dismissed = true
			s.bubble.hide()
			a.openResult()
		} else {
			j.skip()
		}
		return true
	case wmRightUp:
		if j.done {
			j.scene.dismissed = true
			j.scene.bubble.hide()
		} else {
			a.openMenu(cursorPosition())
		}
		return true
	}
	return false
}
func (a *application) showScene(j *officeJob, t float64) {
	s := j.scene
	if j.done && s.dismissed {
		return
	}
	if !a.visible {
		s.crew.hide()
		s.bubble.hide()
		return
	}
	area := a.displayArea()
	home := point{a.position.X + int32(a.surface.width/2), a.position.Y + int32(a.surface.height*4/5)}
	if o := s.bubble; o.window != 0 && !s.dismissed {
		w, h := int32(o.width), int32(o.height)
		x := min(max(area.Left, home.X-w/2), area.Right-w)
		y := max(area.Top, a.position.Y-h)
		if y == area.Top && a.position.Y < area.Top+h && a.position.Y+int32(a.surface.height)+h <= area.Bottom {
			y = a.position.Y + int32(a.surface.height)
		}
		label := j.status
		if j.story && !j.done && j.result != nil && j.result.err == nil {
			label = "处理完成 · 点击跳过动画"
		}
		if j.story && !j.done && t < 1.2 {
			label = "收到委托，出发！"
		}
		if j.done && s.label == label && time.Since(s.updated) > 20*time.Second {
			s.dismissed = true
			o.hide()
		} else {
			if s.label != label {
				s.updated = time.Now()
				s.label = label
				o.paintLabel(officeLabels[a.preferences.Language].actions[j.op], label, j.done, j.done && j.result.err != nil, a.preferences.MenuStyle)
			}
			o.moveTo(o.window, point{x, y})
			showWindow.Call(o.window, showNoActivate)
		}
	}
	if !j.story || j.done || s.crew.window == 0 || a.crew == nil || t < .55 {
		s.crew.hide()
		return
	}
	o := s.crew
	// Fit each endpoint before interpolation so the vehicle eases all the
	// way to the screen edge instead of stopping abruptly against it.
	fit := func(p point) point {
		area := workArea(p)
		w, h := int32(o.width), int32(o.height)
		return point{min(max(p.X-w/2, area.Left), area.Right-w), min(max(p.Y-h*4/5, area.Top), area.Bottom-h)}
	}
	origin, pickup := fit(home), fit(s.pickup)
	delivery := origin
	if j.op == office.Delete {
		delivery = fit(s.dropoff)
	}
	start, end, phase := origin, pickup, t-.7
	if t >= 2.8 {
		start, end, phase = pickup, delivery, t-2.8
	}
	part := min(1., max(0., phase/1.65))
	part = part * part * (3 - 2*part)
	interp := func(a, b int32) int32 { return a + int32(math.Round(float64(b-a)*part)) }
	pos := point{interp(start.X, end.X), interp(start.Y, end.Y)}
	if assignment[j.op].Flies() {
		top := workArea(pos).Top
		lift := min(float64(o.height)*1.2, .8*float64(max(0, pos.Y-top)))
		pos.Y -= int32(math.Round(math.Sin(math.Pi*part) * lift))
	}
	frame := a.crew.Journey(o.width, o.height, a.model.Character, assignment[j.op], t, pickup.X < origin.X, delivery.X < pickup.X)
	opacity := min(1., max(0., (t-.55)/.15))
	if j.result != nil || j.op == office.Delete {
		opacity = min(opacity, max(0., (storyDuration-t)/.18))
	}
	o.copyPixels(frame)
	o.moveWithAlpha(o.window, pos, byte(opacity*255))
	showWindow.Call(o.window, showNoActivate)
}

func (o overlay) paintLabel(title, label string, done, failed bool, style menuStyle) {
	d := gg.NewContext(o.width, o.height)
	scale := float64(o.width) / 246
	d.Scale(scale, scale)
	d.DrawRoundedRectangle(2, 2, 242, 56, 17)
	palette := warmMenu
	if style == styleDark {
		palette = darkMenu
	}
	setRGB := func(col uint32) { d.SetRGB255(int(col>>16), int(col>>8&255), int(col&255)) }
	setRGB(palette.background)
	d.FillPreserve()
	setRGB(palette.text)
	d.SetLineWidth(2.5 * scale)
	d.Stroke()
	d.DrawCircle(23, 30, 12)
	if failed {
		d.SetHexColor("#C64F42")
	} else if done {
		d.SetHexColor("#459584")
	} else {
		d.SetHexColor("#E77754")
	}
	d.Fill()
	d.SetLineWidth(2.6 * scale)
	d.SetHexColor("#FFF9EE")
	if failed {
		d.DrawLine(23, 23, 23, 30)
		d.DrawLine(23, 35, 23, 36)
	} else if done {
		d.MoveTo(17, 30)
		d.LineTo(21, 34)
		d.LineTo(29, 26)
	} else {
		d.DrawLine(23, 23, 23, 31)
		d.DrawLine(23, 31, 28, 33)
	}
	d.Stroke()
	o.copyPixels(d.Image().(*image.RGBA))
	setBkMode.Call(o.dc, 1)
	px := func(x int) int32 { return int32(scale * float64(x)) }
	for i, s := range []string{title, label} {
		font, _, _ := createFont.Call(uintptr(-px(14)), 0, 0, 0, uintptr(650-250*i), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Microsoft YaHei UI"))))
		old, _, _ := selectObject.Call(o.dc, font)
		setTextColor.Call(o.dc, colorRef([]uint32{palette.text, palette.secondary}[i]))
		r := rect{px(44), px(9 + i*20), px(231), px(29 + i*20)}
		drawText.Call(o.dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x8824)
		selectObject.Call(o.dc, old)
		deleteObject.Call(font)
	}
	gdi32.NewProc("GdiFlush").Call()
	for y := int(px(8)); y < int(px(51)); y++ {
		for x := int(px(42)); x < int(px(233)); x++ {
			o.pixels[4*(o.width*y+x)+3] = 255
		}
	}
}
