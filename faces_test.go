package main

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func isLight(c color.RGBA) bool {
	return c.A > 0 && c.R > 200 && c.G > 195 && c.B > 185
}

func rgbaOf(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func renderFace(t *testing.T, face int, dark bool, size int, now time.Time) *ui.Tester {
	t.Helper()
	w := &widget{face: face, dark: dark, pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt
}

func TestDarkAnalogueFacesDrawLightHands(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	hour := deg((10 + 8.0/60 + 42.0/3600) * 30)
	minute := deg((8 + 42.0/60) * 6)
	second := deg(42 * 6)
	for _, face := range []int{faceClassic, faceHandwritten} {
		tt := renderFace(t, face, true, testSize, now)
		img := tt.Image()
		if n := sampleRay(img, 1, hour, hourR, 2, isLight); n < 8 {
			t.Errorf("face %d dark hour hand: %d light px, want >= 8", face, n)
		}
		if n := sampleRay(img, 1, minute, minuteR, 2, isLight); n < 6 {
			t.Errorf("face %d dark minute hand: %d light px, want >= 6", face, n)
		}
		if n := sampleRay(img, 1, second, secondR, 3, isRed); n < 3 {
			t.Errorf("face %d dark second hand: %d red px, want >= 3", face, n)
		}
		if n := sampleRay(img, 1, deg(180), bareR, 2, isCream); n > 4 {
			t.Errorf("face %d dark face has %d cream pixels, want dark face", face, n)
		}
	}
}

func TestHandwrittenLightFaceDrawsHands(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := renderFace(t, faceHandwritten, false, testSize, now)
	img := tt.Image()
	hour := deg((10 + 8.0/60 + 42.0/3600) * 30)
	minute := deg((8 + 42.0/60) * 6)
	second := deg(42 * 6)
	assertRay(t, img, "handwritten hour hand", 1, hour, hourR, 2, 8, isDark)
	assertRay(t, img, "handwritten minute hand", 1, minute, minuteR, 2, 6, isDark)
	assertRay(t, img, "handwritten second hand", 1, second, secondR, 3, 3, isRed)
	if n := sampleRay(img, 1, deg(180), bareR, 2, isCream); n < 20 {
		t.Errorf("handwritten bare face has %d cream pixels of 25", n)
	}
}

func countColorNear(img interface{ At(x, y int) color.Color }, x0, y0, x1, y1 int, want color.RGBA, tol int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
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
			if dr <= tol && dg <= tol && db <= tol && c.A > 200 {
				n++
			}
		}
	}
	return n
}

func litRegion(img interface{ At(x, y int) color.Color }, x0, y0, w, h int) []byte {
	out := make([]byte, 0, w*h*4)
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}

func TestFlipFaceCardsAndThemeIndependent(t *testing.T) {
	now := time.Date(2026, 6, 15, 14, 8, 42, 0, clock.Belgrade)
	img := renderFace(t, faceFlip, false, testSize, now).Image()
	dark := renderFace(t, faceFlip, true, testSize, now).Image()
	if !bytes.Equal(img.Pix, dark.Pix) {
		t.Error("flip clock should not have a light or dark variant")
	}
	if a := pixelAt(img, 2, 2).A; a != 0 {
		t.Errorf("flip face corner alpha = %d, want transparent", a)
	}
	lit := countColorNear(img, 0, toolbarHeight, testSize, testSize-toolbarHeight, rgbaOf(flipTextColor), 24)
	if lit < 2000 {
		t.Errorf("flip clock has %d light numeral pixels, want rendered flip cards", lit)
	}
	later := renderFace(t, faceFlip, false, testSize, time.Date(2026, 6, 15, 14, 9, 42, 0, clock.Belgrade)).Image()
	if bytes.Equal(litRegion(img, 10, toolbarHeight+30, 300, 170), litRegion(later, 10, toolbarHeight+30, 300, 170)) {
		t.Error("flip clock did not change cards when the minute changed")
	}
}

func TestFlipAnimatesOnMinuteChange(t *testing.T) {
	w := &widget{face: faceFlip}
	now := time.Date(2026, 6, 15, 14, 8, 59, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(time.Second)
	start := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(120 * time.Millisecond)
	midA := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(start, midA) {
		t.Error("flip animation did not move after the minute changed")
	}
	tt.Advance(120 * time.Millisecond)
	midB := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(midA, midB) {
		t.Error("flip animation did not move between mid-flip frames")
	}
	tt.Advance(500 * time.Millisecond)
	settled := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(before, settled) {
		t.Error("flip clock looks the same before and after the minute changed")
	}
	fresh := renderFace(t, faceFlip, false, testSize, time.Date(2026, 6, 15, 14, 9, 0, 0, clock.Belgrade)).Image()
	if !bytes.Equal(settled, fresh.Pix) {
		t.Error("settled flip animation differs from a fresh 14:09 render")
	}
}

func TestAllFacesRenderAtExtremeSizes(t *testing.T) {
	now := time.Date(2026, 6, 15, 14, 8, 42, 0, clock.Belgrade)
	for _, size := range []int{minSide, 320, 640, maxSide} {
		for face := 0; face < faceCount; face++ {
			for _, dark := range []bool{false, true} {
				tt := renderFace(t, face, dark, size, now)
				img := tt.Image()
				b := img.Bounds()
				opaque := 0
				for y := b.Min.Y; y < b.Max.Y; y += 4 {
					for x := b.Min.X; x < b.Max.X; x += 4 {
						if pixelAt(img, x, y).A > 200 {
							opaque++
						}
					}
				}
				if opaque < 100 {
					t.Errorf("size %d face %d dark=%v has only %d opaque sampled pixels", size, face, dark, opaque)
				}
			}
		}
	}
}

func TestFlipFormatHelpers(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 6, 15, h, m, 0, 0, clock.Belgrade) }
	cases := []struct {
		now    time.Time
		hour12 bool
		digits string
		badge  string
	}{
		{at(16, 42), false, "1642", "MON 15"},
		{at(16, 42), true, "0442", "MON 15 · PM"},
		{at(0, 5), true, "1205", "MON 15 · AM"},
		{at(12, 0), true, "1200", "MON 15 · PM"},
		{at(9, 5), true, "0905", "MON 15 · AM"},
	}
	for _, tc := range cases {
		if got := formatClockDigits(tc.now, tc.hour12); got != tc.digits {
			t.Errorf("formatClockDigits(%s, %v) = %q, want %q", tc.now.Format("15:04"), tc.hour12, got, tc.digits)
		}
		if got := flipBadgeText(tc.now, tc.hour12); got != tc.badge {
			t.Errorf("flipBadgeText(%s, %v) = %q, want %q", tc.now.Format("15:04"), tc.hour12, got, tc.badge)
		}
	}
}

func TestFlip12HourTimeChangesDisplay(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	h24 := renderFace(t, faceFlip, false, testSize, now).Image()
	w := &widget{face: faceFlip, hour12: true, pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	if bytes.Equal(h24.Pix, tt.Image().Pix) {
		t.Error("12-hour flip clock renders identically to 24-hour flip clock")
	}
}

func TestFaceByName(t *testing.T) {
	for i, name := range faceNames {
		if got, ok := faceByName(name); !ok || got != i {
			t.Errorf("faceByName(%q) = %d, %v; want %d, true", name, got, ok, i)
		}
	}
	if _, ok := faceByName("binary"); ok {
		t.Error("faceByName(binary) succeeded, want false")
	}
}
