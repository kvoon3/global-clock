package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestEyedropPreviewPosition(t *testing.T) {
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1040}
	cases := []struct {
		name       string
		cx, cy     int
		work       mygo.Rectangle
		wantX      int
		wantY      int
		checkClear bool
	}{
		{"inside", 500, 400, work, 518, 418, true},
		{"right edge flip", 1900, 400, work, 1752, 418, true},
		{"bottom edge flip", 500, 1030, work, 518, 838, true},
		{"bottom right flip", 1900, 1030, work, 1752, 838, true},
		{"secondary display", 2650, 300, mygo.Rectangle{X: 1920, Y: 40, Width: 1920, Height: 1040}, 2668, 318, true},
		{"clamp left top", -200, -300, work, 0, 0, false},
		{"clamp right bottom", 3000, 2000, work, 1790, 866, false},
		{"clamp flipped right", 2200, 400, work, 1790, 418, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := eyedropPreviewPosition(tc.cx, tc.cy, previewW, previewH, tc.work)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("position = (%d, %d), want (%d, %d)", x, y, tc.wantX, tc.wantY)
			}
			if x < tc.work.X || y < tc.work.Y || x+previewW > tc.work.X+tc.work.Width || y+previewH > tc.work.Y+tc.work.Height {
				t.Errorf("preview (%d, %d, %d, %d) outside work area %+v", x, y, previewW, previewH, tc.work)
			}
			if tc.checkClear {
				overlapX := x < tc.cx+6 && x+previewW > tc.cx-5
				overlapY := y < tc.cy+6 && y+previewH > tc.cy-5
				if overlapX && overlapY {
					t.Errorf("preview at (%d, %d) overlaps sample region around cursor (%d, %d)", x, y, tc.cx, tc.cy)
				}
			}
		})
	}
}

func previewTestFrame() eyedropPreviewFrame {
	var grid [11][11]ui.Color
	for y := 0; y < 11; y++ {
		for x := 0; x < 11; x++ {
			grid[y][x] = ui.RGB(uint8(20+x*17), uint8(30+y*16), uint8(150+x*5))
		}
	}
	grid[0][0] = ui.RGB(0x12, 0x34, 0x56)
	grid[10][10] = ui.RGB(0x65, 0x43, 0x21)
	grid[5][5] = ui.RGB(0xef, 0x44, 0x44)
	return eyedropPreviewFrame{X: 1420, Y: 860, Center: ui.RGB(0xef, 0x44, 0x44), Grid: grid}
}

func renderPreview(t *testing.T, p *eyedropperPreviewWindow) *image.RGBA {
	t.Helper()
	tt := ui.NewTesterWith(p.view, previewW, previewH, ui.TesterOptions{Now: time.Now()})
	tt.Frame()
	return tt.Image()
}

func rgbMatches(c color.RGBA, want ui.Color) bool {
	return c.R == want.R && c.G == want.G && c.B == want.B && c.A == 255
}

func TestEyedropPreviewRendersGridHighlightAndInfo(t *testing.T) {
	frame := previewTestFrame()
	p := &eyedropperPreviewWindow{}
	if !p.setFrame(frame) {
		t.Fatal("setFrame rejected frame on open preview")
	}
	img := renderPreview(t, p)
	if c := pixelAt(img, 0, 0); c.A != 0 {
		t.Errorf("rounded corner pixel = %v, want transparent", c)
	}
	edge := pixelAt(img, previewW/2, 2)
	if edge.A < 150 || edge.R > 12 || edge.G > 12 || edge.B > 12 {
		t.Errorf("top edge pixel = %v, want pure black translucent without border", edge)
	}
	for y := 0; y < previewGridN; y++ {
		for x := 0; x < previewGridN; x++ {
			px := previewPad + x*previewCell + previewCell/2
			py := previewPad + y*previewCell + previewCell/2
			if c := pixelAt(img, px, py); !rgbMatches(c, frame.Grid[y][x]) {
				t.Errorf("grid[%d][%d] at (%d, %d) = %v, want %v", y, x, px, py, c, frame.Grid[y][x])
			}
		}
	}
	dark, light := 0, 0
	for y := 56; y <= 74; y++ {
		for x := 56; x <= 74; x++ {
			c := pixelAt(img, x, y)
			if c.R < 30 && c.G < 30 && c.B < 30 && c.A > 100 {
				dark++
			}
			if c.R > 240 && c.G > 240 && c.B > 240 && c.A > 200 {
				light++
			}
		}
	}
	if dark == 0 {
		t.Error("center cell has no dark outer stroke pixels")
	}
	if light == 0 {
		t.Error("center cell has no white inner stroke pixels")
	}
	swatchX := previewPad + previewSwatch/2
	swatchY := previewPad + previewGridN*previewCell + 10 + previewSwatch/2
	if c := pixelAt(img, swatchX, swatchY); !rgbMatches(c, frame.Center) {
		t.Errorf("swatch center = %v, want %v", c, frame.Center)
	}
	hexBright := 0
	for y := 124; y <= 142; y++ {
		for x := 42; x < previewW-2; x++ {
			c := pixelAt(img, x, y)
			if c.R > 180 && c.G > 180 && c.B > 180 {
				hexBright++
			}
		}
	}
	if hexBright == 0 {
		t.Error("hex label area has no text pixels")
	}
	coordsText := 0
	for y := 143; y <= 160; y++ {
		for x := 42; x < previewW-2; x++ {
			c := pixelAt(img, x, y)
			if c.R > 40 && c.G > 40 && c.B > 40 && c.A > 100 {
				coordsText++
			}
		}
	}
	if coordsText == 0 {
		t.Error("coordinate label area has no text pixels")
	}
}

func TestEyedropPreviewWithoutFrameAndFrameUpdates(t *testing.T) {
	empty := &eyedropperPreviewWindow{}
	img := renderPreview(t, empty)
	if c := pixelAt(img, 0, 0); c.A != 0 {
		t.Errorf("empty preview corner = %v, want transparent", c)
	}
	center := pixelAt(img, previewW/2, previewH/2)
	if center.A < 150 || center.R > 12 || center.G > 12 || center.B > 12 {
		t.Errorf("empty preview center = %v, want pure black translucent panel", center)
	}
	p := &eyedropperPreviewWindow{}
	first := previewTestFrame()
	p.setFrame(first)
	tt := ui.NewTesterWith(p.view, previewW, previewH, ui.TesterOptions{Now: time.Now()})
	tt.Frame()
	cellX := previewPad + previewCell/2
	cellY := previewPad + previewCell/2
	if c := pixelAt(tt.Image(), cellX, cellY); !rgbMatches(c, first.Grid[0][0]) {
		t.Fatalf("first frame cell = %v, want %v", c, first.Grid[0][0])
	}
	second := previewTestFrame()
	second.Grid[0][0] = ui.RGB(0x00, 0xff, 0x00)
	second.Center = ui.RGB(0x00, 0xff, 0x00)
	second.Grid[5][5] = second.Center
	second.X = 10
	second.Y = 20
	p.setFrame(second)
	tt.Frame()
	if c := pixelAt(tt.Image(), cellX, cellY); !rgbMatches(c, second.Grid[0][0]) {
		t.Errorf("updated frame cell = %v, want %v", c, second.Grid[0][0])
	}
	swatchX := previewPad + previewSwatch/2
	swatchY := previewPad + previewGridN*previewCell + 10 + previewSwatch/2
	if c := pixelAt(tt.Image(), swatchX, swatchY); !rgbMatches(c, second.Center) {
		t.Errorf("updated swatch center = %v, want %v", c, second.Center)
	}
}

func TestEyedropPreviewCloseIsIdempotent(t *testing.T) {
	p := &eyedropperPreviewWindow{}
	if !p.setFrame(previewTestFrame()) {
		t.Fatal("setFrame rejected frame on open preview")
	}
	p.close()
	p.close()
	if p.setFrame(previewTestFrame()) {
		t.Error("setFrame accepted a frame after close")
	}
	p.update(eyedropPreviewFrame{X: 1, Y: 2})
}
