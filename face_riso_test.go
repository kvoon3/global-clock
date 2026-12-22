package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func risoTestNow() time.Time {
	return time.Date(2026, 12, 22, 16, 42, 10, 0, clock.Belgrade)
}

func risoCountInk(img image.Image, x0, y0, x1, y1 int, want ui.Color, tol int) int {
	b := img.Bounds()
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			if c.A < 200 {
				continue
			}
			dr := int(c.R) - int(want.R)
			dg := int(c.G) - int(want.G)
			db := int(c.B) - int(want.B)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr <= tol && dg <= tol && db <= tol {
				n++
			}
		}
	}
	return n
}

func TestRisoFaceRegistrationAndCopy(t *testing.T) {
	idx, ok := faceByName("riso")
	if !ok || idx != faceRiso {
		t.Fatalf("faceByName(riso) = %d, %v; want %d, true", idx, ok, faceRiso)
	}
	if faceRiso != faceCount-1 {
		t.Errorf("faceRiso = %d, want last face index %d", faceRiso, faceCount-1)
	}
	if faceSupportsBackground(faceRiso) {
		t.Error("riso face should not support wallpaper backgrounds")
	}
	if got := langEN.faceLabel(faceRiso); got != "Riso Christmas" {
		t.Errorf("EN riso label = %q", got)
	}
	if got := langZH.faceLabel(faceRiso); got != "孔版圣诞" {
		t.Errorf("ZH riso label = %q", got)
	}
	now := risoTestNow()
	cases := []struct {
		at     time.Time
		hour12 bool
		want   string
	}{
		{now, false, "16:42"},
		{now, true, "04:42"},
		{time.Date(2026, 12, 22, 0, 5, 0, 0, clock.Belgrade), false, "00:05"},
		{time.Date(2026, 12, 22, 0, 5, 0, 0, clock.Belgrade), true, "12:05"},
		{time.Date(2026, 12, 22, 12, 0, 0, 0, clock.Belgrade), true, "12:00"},
		{time.Date(2026, 12, 22, 23, 59, 0, 0, clock.Belgrade), false, "23:59"},
	}
	for _, tc := range cases {
		if got := risoTimeText(tc.at, tc.hour12); got != tc.want {
			t.Errorf("risoTimeText(%s, %v) = %q, want %q", tc.at.Format("15:04"), tc.hour12, got, tc.want)
		}
	}
	if got := risoDateText(now); got != "TUE · DEC 22 · 2026" {
		t.Errorf("risoDateText = %q", got)
	}
	if got := risoDateText(time.Date(2026, 12, 25, 9, 0, 0, 0, clock.Belgrade)); got != "FRI · DEC 25 · 2026" {
		t.Errorf("risoDateText christmas = %q", got)
	}
}

func TestRisoFaceThemesAndPoster(t *testing.T) {
	now := risoTestNow()
	light := renderFace(t, faceRiso, false, testSize, now).Image()
	dark := renderFace(t, faceRiso, true, testSize, now).Image()
	if bytes.Equal(light.Pix, dark.Pix) {
		t.Fatal("riso light and dark themes render identically")
	}
	lightPal := risoPaletteFor(false)
	darkPal := risoPaletteFor(true)
	if lightPal.paper == darkPal.paper || lightPal.ink == darkPal.ink {
		t.Error("riso palette paper and ink should swap between themes")
	}
	for name, pal := range map[string]risoPalette{"light": lightPal, "dark": darkPal} {
		if pal.red != lightPal.red || pal.lime != lightPal.lime || pal.cobalt != lightPal.cobalt {
			t.Errorf("%s palette changed an ink color", name)
		}
		if pal.dotAlpha <= 0 || pal.grainAlpha <= 0 {
			t.Errorf("%s palette textures are disabled", name)
		}
	}
	if risoOverlay(false) == nil || risoOverlay(true) == nil || risoOverlay(false) == risoOverlay(true) {
		t.Error("riso overlays missing or shared between themes")
	}
	lightCorner := pixelAt(light, 3, toolbarHeight+3)
	if lightCorner.A != 255 || lightCorner.R < 190 || lightCorner.R > 246 {
		t.Errorf("light poster corner = %v, want opaque light paper", lightCorner)
	}
	darkCorner := pixelAt(dark, 3, toolbarHeight+3)
	if darkCorner.A != 255 || darkCorner.R > 70 {
		t.Errorf("dark poster corner = %v, want opaque dark paper", darkCorner)
	}
	for name, img := range map[string]*image.RGBA{"light": light, "dark": dark} {
		opaque := 0
		for y := toolbarHeight; y < testSize; y += 2 {
			for x := 0; x < testSize; x += 2 {
				if pixelAt(img, x, y).A == 255 {
					opaque++
				}
			}
		}
		if opaque < 10000 {
			t.Errorf("%s poster has %d opaque sampled pixels, want full bleed", name, opaque)
		}
		for _, ink := range []struct {
			name string
			c    ui.Color
		}{{"red", lightPal.red}, {"lime", lightPal.lime}, {"cobalt", lightPal.cobalt}} {
			if n := countColorNear(img, 0, toolbarHeight, testSize, testSize, rgbaOf(ink.c), 36); n < 200 {
				t.Errorf("%s poster has %d %s pixels, want visible ink", name, n, ink.name)
			}
		}
	}
}

func TestRisoFace12HourTime(t *testing.T) {
	now := risoTestNow()
	h24 := renderFaceMode(t, faceRiso, false, false, testSize, now).Image()
	h12 := renderFaceMode(t, faceRiso, false, true, testSize, now).Image()
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("riso 12-hour and 24-hour faces render identically at 16:42")
	}
}

func TestRisoFaceMinuteChangeAndStamp(t *testing.T) {
	before := time.Date(2026, 12, 22, 16, 42, 10, 0, clock.Belgrade)
	after := time.Date(2026, 12, 22, 16, 43, 10, 0, clock.Belgrade)
	a := renderFace(t, faceRiso, false, testSize, before).Image()
	b := renderFace(t, faceRiso, false, testSize, after).Image()
	if bytes.Equal(a.Pix, b.Pix) {
		t.Error("riso face pixels did not change when the minute changed")
	}
	boundary := time.Date(2026, 12, 22, 16, 42, 0, 0, clock.Belgrade)
	t0 := risoClockSeconds(boundary)
	x0, _ := risoRegistrationOffset(boundary, t0)
	xMid, _ := risoRegistrationOffset(boundary.Add(90*time.Millisecond), t0)
	xLate, _ := risoRegistrationOffset(boundary.Add(300*time.Millisecond), t0)
	if x0 <= xLate+5 {
		t.Errorf("minute stamp x offset = %.2f at boundary, %.2f after 300ms; want about +6 decaying", x0, xLate)
	}
	if !(x0 > xMid && xMid > xLate) {
		t.Errorf("minute stamp did not decay: %.2f, %.2f, %.2f", x0, xMid, xLate)
	}
}

func TestRisoFaceMotionAndDeterminism(t *testing.T) {
	start := time.Date(2026, 12, 22, 10, 8, 42, 0, clock.Belgrade)
	fixedA := renderFace(t, faceRiso, false, testSize, start)
	fixedB := renderFace(t, faceRiso, false, testSize, start)
	if !bytes.Equal(fixedA.Image().Pix, fixedB.Image().Pix) {
		t.Error("riso fixed-time render is not deterministic")
	}
	if fixedA.FramePending() {
		t.Error("riso fixed-time render requested animation frames")
	}
	w := &widget{face: faceRiso, pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	if !tt.FramePending() {
		t.Error("live riso face did not request animation frames")
	}
	first := snapshotRGBA(tt.Image())
	tt.Advance(500 * time.Millisecond)
	second := snapshotRGBA(tt.Image())
	r := ui.Rect{X: 0, Y: toolbarHeight, W: testSize, H: testSize - toolbarHeight}
	if d := faceRectDiffCount(first, second, r); d < 100 {
		t.Errorf("live riso face changed %d pixels over 500ms, want animated motion", d)
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FramePending() {
		t.Error("hidden riso face kept requesting animation frames")
	}
}

func TestRisoFaceTimeReadableAtSizes(t *testing.T) {
	now := risoTestNow()
	for _, size := range []int{minSide, 320, 640, maxSide} {
		for _, dark := range []bool{false, true} {
			img := renderFace(t, faceRiso, dark, size, now).Image()
			r := ui.Rect{X: 0, Y: toolbarHeight, W: float32(size), H: float32(size - toolbarHeight)}
			l := risoLayoutFor(r)
			pal := risoPaletteFor(dark)
			x0 := int(math.Floor(float64(l.timeX - 8*l.u)))
			x1 := int(math.Ceil(float64(l.timeX + 462*l.u)))
			y0 := int(math.Floor(float64(l.timeCy - 92*l.u)))
			y1 := int(math.Ceil(float64(l.timeCy + 56*l.u)))
			y0 = max(y0, toolbarHeight)
			ink := risoCountInk(img, x0, y0, x1, y1, pal.ink, 40)
			minInk := 120
			if size == minSide {
				minInk = 80
			}
			if ink < minInk {
				t.Errorf("riso size %d dark=%v time region has %d ink pixels, want >= %d", size, dark, ink, minInk)
			}
			for _, ink := range []struct {
				name string
				c    ui.Color
			}{{"red", pal.red}, {"lime", pal.lime}, {"cobalt", pal.cobalt}} {
				if n := countColorNear(img, 0, toolbarHeight, size, size, rgbaOf(ink.c), 36); n < 40 {
					t.Errorf("riso size %d dark=%v has %d %s pixels, want visible poster ink", size, dark, n, ink.name)
				}
			}
		}
	}
}

func TestRisoLayoutCompactSimplification(t *testing.T) {
	small := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: minSide, H: minSide - toolbarHeight})
	if !small.compact || small.confetti != 2 {
		t.Errorf("130px layout compact=%v confetti=%d, want compact with sparse confetti", small.compact, small.confetti)
	}
	if small.stickerR < 11 || small.stickerSize < 6.4 {
		t.Errorf("130px sticker radius %.1f size %.1f, want legible minimums", small.stickerR, small.stickerSize)
	}
	if small.pillBlack.size < 5.8 || small.pillLime.size < 5.6 || small.bandFont < 6 {
		t.Errorf("130px text sizes pill=%.1f/%.1f band=%.1f, want legible minimums", small.pillBlack.size, small.pillLime.size, small.bandFont)
	}
	blackLeft := small.pillBlack.cx - small.pillBlack.w/2
	limeLeft := small.pillLime.cx - small.pillLime.w/2
	if math.Abs(float64(blackLeft-limeLeft)) > 0.01 {
		t.Errorf("compact pills are not left stacked: black left %.1f lime left %.1f", blackLeft, limeLeft)
	}
	if small.pillLime.cy <= small.pillBlack.cy || small.bandTop <= small.pillLime.cy+small.pillLime.h/2 {
		t.Errorf("compact pills and band overlap vertically: black %.1f lime %.1f bandTop %.1f", small.pillBlack.cy, small.pillLime.cy, small.bandTop)
	}
	large := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: 640, H: 600})
	if large.compact || large.confetti != 7 {
		t.Errorf("640px layout compact=%v confetti=%d, want full layout", large.compact, large.confetti)
	}
	wide := risoLayoutFor(ui.Rect{X: 0, Y: 0, W: 416, H: 208})
	if !wide.compact {
		t.Error("2:1 preview layout should be compact")
	}
	if wide.clusterX < 100 {
		t.Errorf("2:1 preview time cluster x = %.1f, want centered in wide rect", wide.clusterX)
	}
}
