package main

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestScriptFaceTextScalesWithWindow(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, time.UTC)
	dir := t.TempDir()
	bgPath := writeTestPNG(t, dir, "bg.png", color.RGBA{R: 0, G: 60, B: 200, A: 255})
	inkBox := func(size int) (inkW, inkH int) {
		wt := &widget{face: faceScript, lang: langEN, pinned: defaultPinned}
		wt.now = func(time.Time) time.Time { return now }
		if !wt.setWallpaperSpec(bgPath) {
			t.Fatalf("setWallpaperSpec(%q) failed", bgPath)
		}
		tt := ui.NewTesterWith(wt.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		img := tt.Image()
		minX, minY, maxX, maxY := -1, -1, -1, -1
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A < 200 {
					continue
				}
				dr, dg, db := int(c.R)-0, int(c.G)-60, int(c.B)-200
				if dr*dr+dg*dg+db*db > 60*60 {
					if minX < 0 || x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if minY < 0 || y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		if maxX < minX {
			t.Fatalf("size %d: no text ink pixels over the background", size)
		}
		return maxX - minX + 1, maxY - minY + 1
	}
	type sample struct {
		size           int
		wRatio, hRatio float64
	}
	samples := make([]sample, 0, 3)
	for _, size := range []int{130, 200, 320} {
		w, h := inkBox(size)
		t.Logf("size=%d ink %dx%d ratio w=%.3f h=%.3f", size, w, h, float64(w)/float64(size), float64(h)/float64(size))
		samples = append(samples, sample{size, float64(w) / float64(size), float64(h) / float64(size)})
	}
	const tol = 0.06
	for i := 1; i < len(samples); i++ {
		a, b := samples[i-1], samples[i]
		for _, dim := range []struct {
			name   string
			ra, rb float64
		}{{"width", a.wRatio, b.wRatio}, {"height", a.hRatio, b.hRatio}} {
			if math.Abs(dim.ra-dim.rb) > tol {
				t.Errorf("ink %s ratio not constant: %dpx %.3f vs %dpx %.3f, want within %.0f%%",
					dim.name, a.size, dim.ra, b.size, dim.rb, tol*100)
			}
		}
	}
}
