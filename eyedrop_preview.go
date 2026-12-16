package main

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type eyedropPreviewFrame struct {
	X, Y   int
	Center ui.Color
	Grid   [11][11]ui.Color
}

type colorSampler func(publish func(eyedropPreviewFrame)) (ui.Color, bool)

type eyedropPreview interface {
	update(eyedropPreviewFrame)
	close()
}

const (
	previewW            = 130
	previewH            = 174
	previewGridN        = 11
	previewCell         = 10
	previewPad          = 10
	previewOffset       = 18
	previewSwatch       = 24
	previewFont         = "SF Pro Text, Segoe UI, Arial"
	previewCornerRadius = 12
)

type eyedropperPreviewWindow struct {
	w      *widget
	win    *mygo.Window
	mu     sync.Mutex
	frame  eyedropPreviewFrame
	has    bool
	shown  bool
	closed bool
}

func newEyedropperPreview(w *widget) *eyedropperPreviewWindow {
	p := &eyedropperPreviewWindow{w: w}
	p.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "",
		Width:             previewW,
		Height:            previewH,
		UseContentSize:    true,
		Frameless:         true,
		Transparent:       true,
		Hidden:            true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		IgnoreMouseEvents: true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		Content:           ui.View(p.view),
	})
	return p
}

func (p *eyedropperPreviewWindow) setFrame(frame eyedropPreviewFrame) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return false
	}
	p.frame = frame
	p.has = true
	return true
}

func (p *eyedropperPreviewWindow) snapshot() (eyedropPreviewFrame, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.frame, p.has
}

func (p *eyedropperPreviewWindow) update(frame eyedropPreviewFrame) {
	if !p.setFrame(frame) {
		return
	}
	cursor := mygo.Screen.CursorScreenPoint()
	display := mygo.Screen.DisplayNearestPoint(cursor)
	work := display.WorkArea
	if work.Width <= 0 || work.Height <= 0 {
		work = display.Bounds
	}
	x, y := eyedropPreviewPosition(cursor.X, cursor.Y, previewW, previewH, work)
	win := p.win
	if win == nil {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	show := !p.shown
	if show {
		p.shown = true
	}
	p.mu.Unlock()
	win.SetBounds(mygo.Rectangle{X: x, Y: y, Width: previewW, Height: previewH})
	if show {
		win.ShowInactive()
	}
	win.Invalidate()
}

func (p *eyedropperPreviewWindow) close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	win := p.win
	p.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (p *eyedropperPreviewWindow) view(c *ui.Context) {
	frame, has := p.snapshot()
	c.Root().Background(ui.Transparent)
	ui.Box(c).Fill().Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Fill(r, pillColor, previewCornerRadius)
		if !has {
			return
		}
		gx, gy := r.X+previewPad, r.Y+previewPad
		for y := 0; y < previewGridN; y++ {
			for x := 0; x < previewGridN; x++ {
				pt.Fill(ui.Rect{
					X: gx + float32(x)*previewCell,
					Y: gy + float32(y)*previewCell,
					W: previewCell,
					H: previewCell,
				}, frame.Grid[y][x], 0)
			}
		}
		cx := gx + float32(previewGridN/2)*previewCell
		cy := gy + float32(previewGridN/2)*previewCell
		pt.Stroke(ui.Rect{X: cx + 0.5, Y: cy + 0.5, W: previewCell - 1, H: previewCell - 1}, ui.RGB(0, 0, 0), 0, 3)
		pt.Stroke(ui.Rect{X: cx, Y: cy, W: previewCell, H: previewCell}, ui.RGB(255, 255, 255), 0, 1.6)
		iy := gy + previewGridN*previewCell + 10
		sx := r.X + previewPad
		pt.Fill(ui.Rect{X: sx, Y: iy, W: previewSwatch, H: previewSwatch}, frame.Center, 6)
		pt.Stroke(ui.Rect{X: sx, Y: iy, W: previewSwatch, H: previewSwatch}, ui.RGBA(255, 255, 255, 0.35), 6, 1)
		hex := fmt.Sprintf("#%02x%02x%02x", frame.Center.R, frame.Center.G, frame.Center.B)
		pt.RichText(sx+32, iy-1, 0, ui.Span{Text: hex, Font: previewFont, Size: 12, Weight: 700, Color: uiTextColor})
		coords := fmt.Sprintf("%d, %d · 10×", frame.X, frame.Y)
		pt.RichText(sx+32, iy+13, 0, ui.Span{Text: coords, Font: previewFont, Size: 9, Weight: 600, Color: idleLabelColor.Alpha(0.55)})
	})
}

func eyedropPreviewPosition(cursorX, cursorY, width, height int, work mygo.Rectangle) (int, int) {
	x := cursorX + previewOffset
	if x+width > work.X+work.Width {
		x = cursorX - previewOffset - width
	}
	y := cursorY + previewOffset
	if y+height > work.Y+work.Height {
		y = cursorY - previewOffset - height
	}
	if maxX := work.X + work.Width - width; x > maxX {
		x = maxX
	}
	if x < work.X {
		x = work.X
	}
	if maxY := work.Y + work.Height - height; y > maxY {
		y = maxY
	}
	if y < work.Y {
		y = work.Y
	}
	return x, y
}
