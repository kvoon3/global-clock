package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func isLight(c color.RGBA) bool {
	return c.A > 0 && c.R > 200 && c.G > 195 && c.B > 185
}

func rgbaOf(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func renderFaceMode(t *testing.T, face int, dark, hour12 bool, size int, now time.Time) *ui.Tester {
	t.Helper()
	w := &widget{face: face, systemDark: dark, hour12: hour12, pinned: defaultPinned}
	w.now = func(time.Time) time.Time { return now }
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt
}

func renderFace(t *testing.T, face int, dark bool, size int, now time.Time) *ui.Tester {
	t.Helper()
	return renderFaceMode(t, face, dark, false, size, now)
}

func renderLiveFace(t *testing.T, face int, now time.Time) *ui.Tester {
	t.Helper()
	w := &widget{face: face, pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt
}

func TestDarkAnalogueFacesDrawLightHands(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	hour := deg((10 + 8.0/60 + 42.0/3600) * 30)
	minute := deg((8 + 42.0/60) * 6)
	second := deg(42 * 6)
	for _, face := range []int{faceClassic, faceHandwritten} {
		tt := renderFaceMode(t, face, true, true, testSize, now)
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
	tt := renderFaceMode(t, faceHandwritten, false, true, testSize, now)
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
			c, ok := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if !ok {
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
			c, ok := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if !ok {
				c = color.RGBA{}
			}
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}

func TestFlipFaceLightAndDarkThemes(t *testing.T) {
	now := time.Date(2026, 6, 15, 14, 8, 42, 0, clock.Belgrade)
	light := renderFace(t, faceFlip, false, testSize, now).Image()
	dark := renderFace(t, faceFlip, true, testSize, now).Image()
	if bytes.Equal(light.Pix, dark.Pix) {
		t.Fatal("flip clock light and dark themes render identically")
	}
	if a := pixelAt(light, 2, 2).A; a != 0 {
		t.Errorf("light flip face corner alpha = %d, want transparent", a)
	}
	if a := pixelAt(dark, 2, 2).A; a != 0 {
		t.Errorf("dark flip face corner alpha = %d, want transparent", a)
	}
	lightPal := flipPalette(false)
	darkPal := flipPalette(true)
	if n := countColorNear(light, 0, toolbarHeight, testSize, testSize-toolbarHeight, rgbaOf(lightPal.digit), 24); n < 2000 {
		t.Errorf("light flip clock has %d dark ink digit pixels, want visible rendered digits", n)
	}
	if n := countColorNear(dark, 0, toolbarHeight, testSize, testSize-toolbarHeight, rgbaOf(darkPal.digit), 24); n < 2000 {
		t.Errorf("dark flip clock has %d light digit pixels, want visible rendered digits", n)
	}
	r := ui.Rect{X: 0, Y: toolbarHeight, W: testSize, H: testSize - toolbarHeight}
	_, lightSpan := flipBadgeLayout(r, now, false, langEN, lightPal)
	_, darkSpan := flipBadgeLayout(r, now, false, langEN, darkPal)
	if lightSpan.Color != lightPal.badgeText || darkSpan.Color != darkPal.badgeText {
		t.Errorf("flip badge colors = %v/%v, want palette colors %v/%v", lightSpan.Color, darkSpan.Color, lightPal.badgeText, darkPal.badgeText)
	}
	if lightSpan.Color == darkSpan.Color {
		t.Error("flip badge text color is identical in light and dark themes")
	}
	later := renderFace(t, faceFlip, false, testSize, time.Date(2026, 6, 15, 14, 9, 42, 0, clock.Belgrade)).Image()
	if bytes.Equal(litRegion(light, 10, toolbarHeight+30, 300, 170), litRegion(later, 10, toolbarHeight+30, 300, 170)) {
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
	fresh := renderLiveFace(t, faceFlip, time.Date(2026, 6, 15, 14, 9, 0, 0, clock.Belgrade)).Image()
	if !bytes.Equal(settled, fresh.Pix) {
		t.Error("settled flip animation differs from a fresh 14:09 render")
	}
}

func TestFlipSingleFlipSmoothFrames(t *testing.T) {
	w := &widget{face: faceFlip}
	now := time.Date(2026, 6, 15, 14, 8, 59, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(time.Second)
	if !w.flipAnimating {
		t.Fatal("flip animation did not start on minute rollover")
	}
	prev := append([]byte(nil), tt.Image().Pix...)
	const ticks = 32
	distinct, identical, active := 0, 0, 0
	for i := 0; i < ticks; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		img := tt.Image()
		if w.flipAnimating {
			active++
		}
		if !bytes.Equal(prev, img.Pix) {
			distinct++
		} else if w.flipAnimating {
			identical++
		}
		prev = append(prev[:0], img.Pix...)
	}
	if w.flipAnimating {
		t.Error("flip animation still running after 512ms")
	}
	if active < 28 || active > 32 {
		t.Errorf("single flip active frames = %d, want about 30 (480ms at 60fps)", active)
	}
	if distinct < active {
		t.Errorf("single flip rendered %d distinct frames across %d active frames; animation is stalling", distinct, active)
	}
	if identical > 0 {
		t.Errorf("single flip had %d identical frames while active", identical)
	}
	if bytes.Equal(before, prev) {
		t.Error("flip did not change digits")
	}
	fresh := renderLiveFace(t, faceFlip, time.Date(2026, 6, 15, 14, 9, 0, 0, clock.Belgrade)).Image()
	if !bytes.Equal(litRegion(tt.Image(), 0, toolbarHeight, testSize, testSize-toolbarHeight), litRegion(fresh, 0, toolbarHeight, testSize, testSize-toolbarHeight)) {
		t.Error("settled flip frame differs from a fresh 14:09 render")
	}
}

func TestFlipRapidStressNoDroppedFrames(t *testing.T) {
	w := &widget{face: faceFlip}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	idx := func(id string) int {
		i, ok := clock.FindPlace(id)
		if !ok {
			t.Fatalf("missing place %s", id)
		}
		return i
	}
	zones := []int{idx("shanghai"), idx("kathmandu"), idx("mumbai"), idx("belgrade")}
	const tick = 16 * time.Millisecond
	const totalTicks = 240

	prev := append([]byte(nil), tt.Image().Pix...)
	durations := make([]time.Duration, 0, totalTicks)
	switches, activeFrames, movedActive, stalled := 0, 0, 0, 0
	for i := 0; i < totalTicks; i++ {
		if i%4 == 0 {
			w.zone = zones[(i/4)%len(zones)]
			switches++
		}
		tt.Advance(tick)
		start := time.Now()
		tt.Frame()
		durations = append(durations, time.Since(start))
		img := tt.Image()
		if w.flipAnimating {
			activeFrames++
			if !bytes.Equal(prev, img.Pix) {
				movedActive++
			} else {
				stalled++
			}
		}
		prev = append(prev[:0], img.Pix...)
	}
	if switches != 60 {
		t.Fatalf("switches = %d, want 60", switches)
	}
	if activeFrames < totalTicks-2 {
		t.Errorf("active flip frames = %d/%d; flips ended early during rapid switching", activeFrames, totalTicks)
	}
	if stalled > 2 {
		t.Errorf("stalled frames during rapid flips = %d/%d active frames (moved=%d)", stalled, activeFrames, movedActive)
	}
	var totalDur time.Duration
	for _, d := range durations {
		totalDur += d
	}
	avg := totalDur / time.Duration(len(durations))
	sorted := append([]time.Duration(nil), durations...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	p95 := sorted[len(sorted)*95/100]
	t.Logf("rapid flip stress: %d frames, %d switches, active=%d, stalled=%d, avg=%v, p95=%v, max=%v", totalTicks, switches, activeFrames, stalled, avg, p95, sorted[len(sorted)-1])
	if avg > 16*time.Millisecond {
		t.Errorf("average frame render %v exceeds 16ms 60fps budget", avg)
	}
	if p95 > 25*time.Millisecond {
		t.Errorf("p95 frame render %v exceeds 25ms; frames would drop", p95)
	}
	for i := 0; i < 40; i++ {
		tt.Advance(tick)
		tt.Frame()
	}
	if w.flipAnimating {
		t.Fatal("flip animation still active after settling")
	}
	fresh := &widget{face: faceFlip, zone: w.zone}
	ftt := ui.NewTesterWith(fresh.view, testSize, testSize, ui.TesterOptions{Now: tt.Now()})
	ftt.Frame()
	if !bytes.Equal(
		litRegion(tt.Image(), 0, toolbarHeight, testSize, testSize-toolbarHeight),
		litRegion(ftt.Image(), 0, toolbarHeight, testSize, testSize-toolbarHeight),
	) {
		t.Error("settled rapid-flip frame differs from a fresh render")
	}
}

func TestFaceTransitionAnimatesAndSettles(t *testing.T) {
	pairs := []struct {
		from, to int
		fromName string
		toLabel  string
	}{
		{faceClassic, faceHandwritten, "Classic face", "Handwritten face"},
		{faceHandwritten, faceFlip, "Handwritten face", "Flip clock"},
		{faceFlip, faceScript, "Flip clock", "Handwritten text"},
		{faceScript, faceClassic, "Handwritten text", "Classic face"},
	}
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	top := toolbarHeight + 30
	faceRegion := func(img interface {
		At(int, int) color.Color
	},
	) []byte {
		return litRegion(img, 0, top, testSize, testSize-top-resizeZone)
	}
	for _, tc := range pairs {
		t.Run(tc.fromName+" to "+tc.toLabel, func(t *testing.T) {
			w := &widget{face: tc.from}
			tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
			tt.Frame()
			tt.Move(160, 200)
			tt.Frame()
			before := append([]byte(nil), faceRegion(tt.Image())...)
			panel := openDropdownPanel(t, tt, w, "Choose face", dropdownFace)
			if err := panel.Click(tc.toLabel); err != nil {
				t.Fatalf("choose %s: %v", tc.toLabel, err)
			}
			panel.Frame()
			tt.Frame()
			if w.face != tc.to {
				t.Fatalf("face = %d, want %d", w.face, tc.to)
			}
			if !w.switchAnimating {
				t.Fatal("face transition did not start")
			}
			tt.Advance(130 * time.Millisecond)
			tt.Frame()
			mid := append([]byte(nil), faceRegion(tt.Image())...)
			if bytes.Equal(before, mid) {
				t.Error("face transition did not move mid-flight")
			}
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			cx, cy := liveFaceCenter()
			if c := pixelAt(tt.Image(), cx, cy); c.A <= 100 {
				t.Errorf("mid-transition face center pixel = %v (alpha %d), want visible centered face fill", c, c.A)
			}
			tt.Advance(520 * time.Millisecond)
			tt.Frame()
			if w.switchAnimating {
				t.Fatal("face transition still active after 730ms")
			}
			settled := append([]byte(nil), faceRegion(tt.Image())...)
			if bytes.Equal(mid, settled) {
				t.Error("face transition did not reach the new face")
			}
			fresh := &widget{face: tc.to}
			ftt := ui.NewTesterWith(fresh.view, testSize, testSize, ui.TesterOptions{Now: tt.Now()})
			ftt.Frame()
			if !bytes.Equal(settled, faceRegion(ftt.Image())) {
				t.Error("settled face transition differs from a fresh render of the new face")
			}
		})
	}
}

func TestPlaceTransitionRapidRetargetStress(t *testing.T) {
	w := &widget{zone: 0, hour12: true}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	idx := func(id string) int {
		i, ok := clock.FindPlace(id)
		if !ok {
			t.Fatalf("missing place %s", id)
		}
		return i
	}
	zones := []int{idx("shanghai"), idx("tokyo"), idx("kathmandu"), idx("belgrade")}
	const tick = 16 * time.Millisecond
	const totalTicks = 180
	prev := append([]byte(nil), tt.Image().Pix...)
	var moved, active, sameRun, maxSameRun int
	var totalDur, maxDur time.Duration
	for i := 0; i < totalTicks; i++ {
		if i%10 == 0 {
			w.zone = zones[(i/10)%len(zones)]
		}
		tt.Advance(tick)
		start := time.Now()
		tt.Frame()
		d := time.Since(start)
		totalDur += d
		if d > maxDur {
			maxDur = d
		}
		img := tt.Image()
		if w.placeAnimating {
			active++
			if !bytes.Equal(prev, img.Pix) {
				moved++
				sameRun = 0
			} else {
				sameRun++
				if sameRun > maxSameRun {
					maxSameRun = sameRun
				}
			}
		} else {
			sameRun = 0
		}
		prev = append(prev[:0], img.Pix...)
	}
	avg := totalDur / time.Duration(totalTicks)
	t.Logf("place transition stress: %d frames, active=%d, moved=%d, maxSameRun=%d, avg=%v, max=%v", totalTicks, active, moved, maxSameRun, avg, maxDur)
	if active < totalTicks-2 {
		t.Errorf("active place-transition frames = %d/%d; transitions ended early", active, totalTicks)
	}
	switchCount := totalTicks / 10
	sameAllowed := 2 * switchCount
	if moved < active-sameAllowed {
		t.Errorf("moving frames = %d/%d active; hand transition stalled", moved, active)
	}
	if maxSameRun > 2 {
		t.Errorf("hand transition froze for %d consecutive frames while active", maxSameRun)
	}
	if avg > 16*time.Millisecond {
		t.Errorf("average frame render %v exceeds 16ms 60fps budget", avg)
	}
	for i := 0; i < 40; i++ {
		tt.Advance(tick)
		tt.Frame()
	}
	if w.placeAnimating {
		t.Fatal("place transition still active after settling")
	}
	fresh := &widget{zone: w.zone, hour12: true}
	ftt := ui.NewTesterWith(fresh.view, testSize, testSize, ui.TesterOptions{Now: tt.Now()})
	ftt.Frame()
	if !bytes.Equal(
		litRegion(tt.Image(), 0, toolbarHeight, testSize, testSize-toolbarHeight),
		litRegion(ftt.Image(), 0, toolbarHeight, testSize, testSize-toolbarHeight),
	) {
		t.Error("settled rapid place transition differs from a fresh render")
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
				wantOpaque := 100
				if face == faceScript {
					wantOpaque = 20
				}
				if opaque < wantOpaque {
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

func TestScriptFaceTextOnlyAndTheme(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	lightTT := renderFace(t, faceScript, false, testSize, now)
	light := lightTT.Image()
	darkImg := renderFace(t, faceScript, true, testSize, now).Image()
	if bytes.Equal(light.Pix, darkImg.Pix) {
		t.Error("script face dark and light themes render identically")
	}
	for _, pt := range [][2]int{{4, toolbarHeight + 4}, {testSize - 5, testSize - 5}, {testSize / 2, toolbarHeight + 8}} {
		if a := pixelAt(light, pt[0], pt[1]).A; a != 0 {
			t.Errorf("script face pixel %v alpha = %d, want transparent background", pt, a)
		}
	}
	darkPixels, lightPixels, redPixels := 0, 0, 0
	for y := toolbarHeight; y < testSize; y++ {
		for x := 0; x < testSize; x++ {
			c := pixelAt(light, x, y)
			if isDark(c) {
				darkPixels++
			}
			if isRed(c) {
				redPixels++
			}
			if isLight(pixelAt(darkImg, x, y)) {
				lightPixels++
			}
		}
	}
	if darkPixels < 400 {
		t.Errorf("script light face has %d dark text pixels, want visible HH:mm", darkPixels)
	}
	if lightPixels < 400 {
		t.Errorf("script dark face has %d light text pixels, want visible HH:mm", lightPixels)
	}
	if redPixels != 0 {
		t.Errorf("script face has %d red pixels, want only HH:mm text", redPixels)
	}
	minX, maxX, minY, maxY := testSize, -1, testSize, -1
	for y := toolbarHeight; y < testSize; y++ {
		for x := 0; x < testSize; x++ {
			if pixelAt(light, x, y).A > 0 {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	cx := float64(minX+maxX) / 2
	cy := float64(minY+maxY) / 2
	wantCY := float64(testSize) / 2
	if diff := cx - testSize/2; diff < -6 || diff > 6 {
		t.Errorf("script text center x = %.1f, want near %d", cx, testSize/2)
	}
	if diff := cy - wantCY; diff < -8 || diff > 8 {
		t.Errorf("script text center y = %.1f, want near %.1f (whole-window center)", cy, wantCY)
	}
	minWidth := testSize * 78 / 100
	if maxX-minX < minWidth {
		t.Errorf("script text width = %d px, want a large text filling the window (>= %d)", maxX-minX, minWidth)
	}
	if topGap := minY - toolbarHeight; topGap > 90 {
		t.Errorf("gap between toolbar and script text = %d px, want <= 90 (less empty space)", topGap)
	}
	later := renderFace(t, faceScript, false, testSize, time.Date(2026, 6, 15, 16, 43, 0, 0, clock.Belgrade)).Image()
	if bytes.Equal(light.Pix, later.Pix) {
		t.Error("script face did not change when the minute changed")
	}
}

func TestScriptFaceCustomColor(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	render := func(face int, dark bool, scriptColor string, hour12 bool, lang Lang) *image.RGBA {
		w := &widget{face: face, scriptColor: scriptColor, systemDark: dark, hour12: hour12, lang: lang, pinned: defaultPinned}
		w.now = func(time.Time) time.Time { return now }
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		return tt.Image()
	}
	count := func(img image.Image, pred func(color.RGBA) bool) int {
		n := 0
		for y := toolbarHeight; y < testSize; y++ {
			for x := 0; x < testSize; x++ {
				if c := pixelAt(img, x, y); c.A > 200 && pred(c) {
					n++
				}
			}
		}
		return n
	}
	red := render(faceScript, false, "#ef4444", false, langEN)
	if n := count(red, func(c color.RGBA) bool { return c.R > 190 && c.G < 110 && c.B < 110 }); n < 400 {
		t.Errorf("script face with #ef4444 has %d red text pixels, want visible red ink", n)
	}
	if n := count(red, isDark); n > 20 {
		t.Errorf("script face with #ef4444 has %d dark ink pixels, want red ink instead", n)
	}
	defaultLight := render(faceScript, false, "", false, langEN)
	if n := count(defaultLight, isDark); n < 400 {
		t.Errorf("default script light face has %d dark ink pixels, want visible dark ink", n)
	}
	defaultDark := render(faceScript, true, "", false, langEN)
	if n := count(defaultDark, isLight); n < 400 {
		t.Errorf("default script dark face has %d light ink pixels, want visible light ink", n)
	}
	blue := render(faceScript, true, "#3b82f6", false, langEN)
	if n := count(blue, func(c color.RGBA) bool { return c.B > 180 && c.R < 120 && c.G > 80 && c.G < 180 }); n < 400 {
		t.Errorf("dark script face with #3b82f6 has %d blue text pixels, want visible blue ink", n)
	}
	if n := count(blue, isLight); n > 20 {
		t.Errorf("dark script face with #3b82f6 has %d light ink pixels, want blue ink instead", n)
	}
	zh12 := render(faceScript, false, "#22c55e", true, langZH)
	if n := count(zh12, func(c color.RGBA) bool { return c.G > 150 && c.R < 130 && c.B < 160 }); n < 250 {
		t.Errorf("Chinese 12-hour script face with #22c55e has %d green text pixels, want visible green ink", n)
	}
	zh24 := render(faceScript, false, "#22c55e", false, langZH)
	if bytes.Equal(zh12.Pix, zh24.Pix) {
		t.Error("Chinese 12-hour script face with custom color renders identically to 24-hour")
	}
	for _, face := range []int{faceClassic, faceFlip} {
		def := render(face, false, "", false, langEN)
		custom := render(face, false, "#ef4444", false, langEN)
		if !bytes.Equal(def.Pix, custom.Pix) {
			t.Errorf("face %d rendering changed by scriptColor", face)
		}
	}
}

func TestScriptFacePlaceTransition(t *testing.T) {
	w := &widget{face: faceScript}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Move(160, 190)
	tt.Frame()
	panel := openDropdownPanel(t, tt, w, "Choose time zone", dropdownPlace)
	if err := panel.Click("China · Shanghai"); err != nil {
		t.Fatalf("choosing Shanghai: %v", err)
	}
	panel.Frame()
	tt.Frame()
	if !w.placeAnimating {
		t.Fatal("script place transition did not start")
	}
	tt.Advance(140 * time.Millisecond)
	mid := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(before, mid) {
		t.Error("script text transition did not move mid-flight")
	}
	tt.Advance(600 * time.Millisecond)
	settled := tt.Image()
	if bytes.Equal(mid, append([]byte(nil), settled.Pix...)) {
		t.Error("script text transition did not settle to the new time")
	}
	fresh := &widget{face: faceScript, zone: 1}
	ftt := ui.NewTesterWith(fresh.view, testSize, testSize, ui.TesterOptions{Now: tt.Now()})
	ftt.Frame()
	top := toolbarHeight + 30
	h := testSize - top - resizeZone
	if !bytes.Equal(
		litRegion(settled, 0, top, testSize, h),
		litRegion(ftt.Image(), 0, top, testSize, h),
	) {
		t.Error("settled script transition differs from a fresh Shanghai render")
	}
}

func TestClassic24HourDial(t *testing.T) {
	now := time.Date(2026, 6, 15, 9, 0, 0, 0, clock.Belgrade)
	h24 := renderFaceMode(t, faceClassic, false, false, testSize, now).Image()
	h12 := renderFaceMode(t, faceClassic, false, true, testSize, now).Image()
	assertRay(t, h24, "classic 24h hour hand", 1, deg(135), hourR, 2, 8, isDark)
	if n := sampleRay(h24, 1, deg(270), hourR, 2, isDark); n != 0 {
		t.Errorf("classic 24h dial has %d dark pixels at the 12h hour position", n)
	}
	assertRay(t, h12, "classic 12h hour hand", 1, deg(270), hourR, 2, 8, isDark)
	if n := sampleRay(h12, 1, deg(135), hourR, 2, isDark); n != 0 {
		t.Errorf("classic 12h dial has %d dark pixels at the 24h hour position", n)
	}
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("classic 24-hour dial renders identically to the 12-hour dial")
	}
}

func TestHandwritten24HourDial(t *testing.T) {
	now := time.Date(2026, 6, 15, 9, 0, 0, 0, clock.Belgrade)
	h24 := renderFaceMode(t, faceHandwritten, false, false, testSize, now).Image()
	h12 := renderFaceMode(t, faceHandwritten, false, true, testSize, now).Image()
	assertRay(t, h24, "handwritten 24h hour hand", 1, deg(135), hourR, 2, 8, isDark)
	if n := sampleRay(h24, 1, deg(270), hourR, 2, isDark); n != 0 {
		t.Errorf("handwritten 24h dial has %d dark pixels at the 12h hour position", n)
	}
	assertRay(t, h12, "handwritten 12h hour hand", 1, deg(270), hourR, 2, 8, isDark)
	if n := sampleRay(h12, 1, deg(135), hourR, 2, isDark); n != 0 {
		t.Errorf("handwritten 12h dial has %d dark pixels at the 24h hour position", n)
	}
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("handwritten 24-hour dial renders identically to the 12-hour dial")
	}
}

func TestScriptTimeText(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 6, 15, h, m, 0, 0, clock.Belgrade) }
	cases := []struct {
		name   string
		now    time.Time
		hour12 bool
		lang   Lang
		want   string
	}{
		{"en 24h afternoon", at(16, 42), false, langEN, "16:42"},
		{"en 24h midnight", at(0, 5), false, langEN, "00:05"},
		{"zh 24h afternoon", at(16, 42), false, langZH, "16:42"},
		{"en 12h afternoon", at(16, 42), true, langEN, "4:42 PM"},
		{"en 12h midnight", at(0, 5), true, langEN, "12:05 AM"},
		{"en 12h morning", at(9, 5), true, langEN, "9:05 AM"},
		{"en 12h noon", at(12, 0), true, langEN, "12:00 PM"},
		{"zh 12h afternoon", at(16, 42), true, langZH, "4:42"},
		{"zh 12h midnight", at(0, 5), true, langZH, "12:05"},
		{"zh 12h morning", at(9, 5), true, langZH, "9:05"},
		{"zh 12h noon", at(12, 0), true, langZH, "12:00"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := scriptTimeText(tc.now, tc.hour12, tc.lang); got != tc.want {
				t.Errorf("scriptTimeText(%s, %v, %s) = %q, want %q", tc.now.Format("15:04"), tc.hour12, tc.lang, got, tc.want)
			}
		})
	}
}

func TestScriptFaceInkCenteredHorizontally(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, time.UTC)
	for _, opt := range handFontOptions {
		for _, tc := range []struct {
			name   string
			now    time.Time
			hour12 bool
		}{
			{"24h", now, false},
			{"12h", now, true},
			{"morning", time.Date(2026, 6, 15, 10, 8, 0, 0, time.UTC), false},
		} {
			for _, size := range []int{minSide, 180, testSize} {
				t.Run(opt.Name+"/"+tc.name+"/"+strconv.Itoa(size), func(t *testing.T) {
					w := &widget{face: faceScript, handFont: opt.ID, hour12: tc.hour12, lang: langEN, pinned: defaultPinned}
					w.now = func(time.Time) time.Time { return tc.now }
					tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: tc.now})
					tt.Frame()
					img := tt.Image()
					minX, maxX := size, -1
					for y := 0; y < size; y++ {
						for x := 0; x < size; x++ {
							if pixelAt(img, x, y).A > 0 {
								minX = min(minX, x)
								maxX = max(maxX, x)
							}
						}
					}
					if maxX < minX {
						t.Fatal("script face drew no visible ink")
					}
					center := (float64(minX+maxX) + 1) / 2
					diff := center - float64(size)/2
					if math.Abs(diff) > 1.5 {
						t.Errorf("%s %s at %d: ink bounds %d..%d center %.1f, want within 1.5px of %.1f (diff %+.1f)",
							opt.Name, tc.name, size, minX, maxX, center, float64(size)/2, diff)
					}
				})
			}
		}
	}
}

func TestScriptFace12HourRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	h24 := renderFaceMode(t, faceScript, false, false, testSize, now).Image()
	h12 := renderFaceMode(t, faceScript, false, true, testSize, now).Image()
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("script face 12-hour mode renders identically to 24-hour mode")
	}
	darkPixels := 0
	minX, maxX, minY, maxY := testSize, -1, testSize, -1
	for y := toolbarHeight; y < testSize; y++ {
		for x := 0; x < testSize; x++ {
			c := pixelAt(h12, x, y)
			if isDark(c) {
				darkPixels++
			}
			if c.A > 0 {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	if darkPixels < 400 {
		t.Errorf("script 12-hour face has %d dark text pixels, want visible 12-hour text", darkPixels)
	}
	if maxX < minX || maxY < minY {
		t.Fatal("script 12-hour face drew no visible pixels")
	}
	cx := float64(minX+maxX) / 2
	cy := float64(minY+maxY) / 2
	if diff := cx - testSize/2; diff < -6 || diff > 6 {
		t.Errorf("script 12-hour text center x = %.1f, want near %d", cx, testSize/2)
	}
	if diff := cy - float64(testSize)/2; diff < -8 || diff > 8 {
		t.Errorf("script 12-hour text center y = %.1f, want near %d", cy, testSize/2)
	}
	if maxX-minX < testSize*78/100 {
		t.Errorf("script 12-hour text width = %d px, want a large text filling the window", maxX-minX)
	}
}

func TestScriptFacePlaceTransition12Hour(t *testing.T) {
	w := &widget{face: faceScript, hour12: true}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Move(160, 190)
	tt.Frame()
	panel := openDropdownPanel(t, tt, w, "Choose time zone", dropdownPlace)
	if err := panel.Click("China · Shanghai"); err != nil {
		t.Fatalf("choosing Shanghai: %v", err)
	}
	panel.Frame()
	tt.Frame()
	if !w.placeAnimating {
		t.Fatal("12-hour script place transition did not start")
	}
	if got, want := w.placeFromText, "2:00 PM"; got != want {
		t.Errorf("place transition old text = %q, want %q", got, want)
	}
	tt.Advance(140 * time.Millisecond)
	mid := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(before, mid) {
		t.Error("12-hour script text transition did not move mid-flight")
	}
	tt.Advance(600 * time.Millisecond)
	settled := tt.Image()
	if bytes.Equal(mid, append([]byte(nil), settled.Pix...)) {
		t.Error("12-hour script text transition did not settle to the new time")
	}
	fresh := &widget{face: faceScript, zone: 1, hour12: true}
	ftt := ui.NewTesterWith(fresh.view, testSize, testSize, ui.TesterOptions{Now: tt.Now()})
	ftt.Frame()
	top := toolbarHeight + 30
	h := testSize - top - resizeZone
	if !bytes.Equal(
		litRegion(settled, 0, top, testSize, h),
		litRegion(ftt.Image(), 0, top, testSize, h),
	) {
		t.Error("settled 12-hour script transition differs from a fresh Shanghai render")
	}
}

func TestHandFontSelectionChangesRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	render := func(face int, fontID string) *image.RGBA {
		w := &widget{face: face, handFont: fontID, pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		return tt.Image()
	}
	for _, face := range []int{faceHandwritten, faceScript} {
		base := render(face, "")
		for _, opt := range handFontOptions {
			img := render(face, opt.ID)
			ink := 0
			for y := toolbarHeight; y < testSize; y++ {
				for x := 0; x < testSize; x++ {
					if isDark(pixelAt(img, x, y)) {
						ink++
					}
				}
			}
			minInk := 120
			if face == faceHandwritten {
				minInk = 1000
			}
			if ink < minInk {
				t.Errorf("%s with font %q has %d visible ink pixels, want >= %d", faceNames[face], opt.ID, ink, minInk)
			}
			if opt.ID != "" && bytes.Equal(base.Pix, img.Pix) {
				t.Errorf("%s renders identically with %s as with the system script font", faceNames[face], opt.Name)
			}
		}
	}
	for _, face := range []int{faceClassic, faceFlip} {
		base := render(face, "")
		for _, opt := range handFontOptions[1:] {
			img := render(face, opt.ID)
			if !bytes.Equal(base.Pix, img.Pix) {
				t.Errorf("%s face changed pixels with font %s", faceNames[face], opt.Name)
			}
		}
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

func faceRadiusAt(size int) float32 {
	inset := faceInsetFor(float32(size))
	return (float32(size)-inset)/2 - faceMargin
}

func facePoint(size int, radius, angle float64) (float64, float64) {
	inset := float64(faceInsetFor(float32(size)))
	cx := float64(size) / 2
	cy := (float64(size) + inset) / 2
	return cx + math.Sin(angle)*radius, cy - math.Cos(angle)*radius
}

func opaqueFaceBounds(img image.Image) (minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if pixelAt(img, x, y).A > 200 {
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	return
}

func countDarkInkNear(img image.Image, x, y float64, half int) int {
	cx, cy := int(math.Round(x)), int(math.Round(y))
	b := img.Bounds()
	n := 0
	for yy := cy - half; yy <= cy+half; yy++ {
		for xx := cx - half; xx <= cx+half; xx++ {
			if xx < b.Min.X || yy < b.Min.Y || xx >= b.Max.X || yy >= b.Max.Y {
				continue
			}
			c := pixelAt(img, xx, yy)
			if c.A > 200 && c.R < 190 && c.G < 190 && c.B < 190 {
				n++
			}
		}
	}
	return n
}

func countDarkInk(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if isDark(pixelAt(img, x, y)) {
				n++
			}
		}
	}
	return n
}

func TestFaceInsetAndLayoutContinuity(t *testing.T) {
	if got := faceInsetFor(minSide); got != 0 {
		t.Errorf("faceInsetFor(%d) = %v, want 0", minSide, got)
	}
	if got := faceInsetFor(minSide - 10); got != 0 {
		t.Errorf("faceInsetFor(%d) = %v, want 0", minSide-10, got)
	}
	if got := faceInsetFor(fullToolbarMin); got != toolbarHeight {
		t.Errorf("faceInsetFor(%d) = %v, want %d", fullToolbarMin, got, toolbarHeight)
	}
	if got := faceInsetFor(fullToolbarMin + 60); got != toolbarHeight {
		t.Errorf("faceInsetFor(%d) = %v, want %d", fullToolbarMin+60, got, toolbarHeight)
	}
	wantMid := toolbarHeight * (float32(195) - minSide) / (fullToolbarMin - minSide)
	if got := faceInsetFor(195); math.Abs(float64(got-wantMid)) > 0.001 {
		t.Errorf("faceInsetFor(195) = %v, want linear %v", got, wantMid)
	}
	prev := faceInsetFor(minSide - 0.5)
	for s := float32(minSide); s <= fullToolbarMin+0.5; s += 0.5 {
		v := faceInsetFor(s)
		if math.Abs(float64(v-prev)) > 0.25 {
			t.Errorf("faceInsetFor stepped from %.3f to %.3f at size %.1f", prev, v, s)
		}
		prev = v
	}

	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	type faceBox struct {
		w, h   float32
		cx, cy float64
	}
	var prevBox faceBox
	for i, size := range []int{250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270} {
		tt := renderFaceMode(t, faceClassic, false, true, size, now)
		minX, minY, maxX, maxY := opaqueFaceBounds(tt.Image())
		if maxX < minX || maxY < minY {
			t.Fatalf("size %d classic face rendered no opaque pixels", size)
		}
		box := faceBox{
			w:  float32(maxX - minX + 1),
			h:  float32(maxY - minY + 1),
			cx: float64(minX+maxX) / 2,
			cy: float64(minY+maxY) / 2,
		}
		if i > 0 {
			dw := math.Abs(float64(box.w - prevBox.w))
			dh := math.Abs(float64(box.h - prevBox.h))
			dcx := math.Abs(box.cx - prevBox.cx)
			dcy := math.Abs(box.cy - prevBox.cy)
			if dw > 3 || dh > 3 || dcx > 3 || dcy > 3 {
				t.Errorf("classic face box jumped at size %d -> %d: dw=%.1f dh=%.1f dcx=%.1f dcy=%.1f, want <= 3 px per step", size-1, size, dw, dh, dcx, dcy)
			}
		}
		prevBox = box
	}
}

func TestClassicSmallSizeDetail(t *testing.T) {
	now := time.Date(2026, 6, 15, 7, 23, 37, 0, clock.Belgrade)
	const small = minSide
	img12 := renderFaceMode(t, faceClassic, false, true, small, now).Image()
	img24 := renderFaceMode(t, faceClassic, false, false, small, now).Image()
	faceR := faceRadiusAt(small)
	u := faceR / 130
	if faceMinorTickFade(faceR) > 0.01 {
		t.Fatalf("minor tick fade at %d px = %.3f, want faded out", small, faceMinorTickFade(faceR))
	}

	majorOuter := float64(faceR - tickOuterInset*u)
	majorLength := math.Max(float64(majorTickLength*u), 3)
	px, py := facePoint(small, majorOuter-majorLength/2, math.Pi/2)
	if n := countDarkInkNear(img12, px, py, 2); n == 0 {
		t.Errorf("%d px classic major tick at 3 o'clock has no ink", small)
	}
	minorRadius := majorOuter - 1.5
	px, py = facePoint(small, minorRadius, math.Pi/30)
	if n := countDarkInkNear(img12, px, py, 2); n != 0 {
		t.Errorf("%d px classic minor tick still visible (%d ink pixels)", small, n)
	}
	for _, label := range []int{3, 6, 9, 12} {
		px, py = facePoint(small, float64(faceR*numeralRadiusFraction), float64(label)*math.Pi/6)
		if n := countDarkInkNear(img12, px, py, 4); n == 0 {
			t.Errorf("%d px classic 12h numeral %d has no ink", small, label)
		}
	}
	for _, label := range []int{6, 12, 18, 24} {
		px, py = facePoint(small, float64(faceR*0.74), float64(label)*math.Pi/12)
		if n := countDarkInkNear(img24, px, py, 4); n == 0 {
			t.Errorf("%d px classic 24h numeral %d has no ink", small, label)
		}
	}
	px, py = facePoint(small, float64(faceR*0.74), math.Pi/12)
	if n := countDarkInkNear(img24, px, py, 4); n != 0 {
		t.Errorf("%d px classic 24h numeral 1 still visible (%d ink pixels)", small, n)
	}

	big24 := renderFaceMode(t, faceClassic, false, false, testSize, now).Image()
	bigR := faceRadiusAt(testSize)
	px, py = facePoint(testSize, float64(bigR*0.74), math.Pi/12)
	if n := countDarkInkNear(big24, px, py, 7); n == 0 {
		t.Errorf("%d px classic 24h numeral 1 has no ink", testSize)
	}
	bigMinorRadius := float64(bigR-tickOuterInset) - 3
	px, py = facePoint(testSize, bigMinorRadius, math.Pi/30)
	if n := countDarkInkNear(big24, px, py, 2); n == 0 {
		t.Errorf("%d px classic minor tick at 6 degrees has no ink", testSize)
	}

	for _, size := range []int{small, 200, 220, 240} {
		for _, hour12 := range []bool{true, false} {
			img := renderFaceMode(t, faceClassic, false, hour12, size, now).Image()
			if n := countDarkInk(img); n < 150 {
				t.Errorf("classic size %d hour12=%v has %d dark ink pixels, want visible face", size, hour12, n)
			}
		}
	}
}

func TestHandwrittenSmallSizeDetail(t *testing.T) {
	now := time.Date(2026, 6, 15, 7, 23, 37, 0, clock.Belgrade)
	const small = minSide
	img12 := renderFaceMode(t, faceHandwritten, false, true, small, now).Image()
	img24 := renderFaceMode(t, faceHandwritten, false, false, small, now).Image()
	faceR := faceRadiusAt(small)
	u := faceR / 130
	if faceMinorTickFade(faceR) > 0.01 {
		t.Fatalf("minor tick fade at %d px = %.3f, want faded out", small, faceMinorTickFade(faceR))
	}

	tickOuter := faceR - (tickOuterInset+1)*u
	majorAngle := math.Pi/2 + 0.008*math.Sin(15*1.7)
	majorLength := math.Max(float64((majorTickLength+0.5)*u), 3)
	px, py := facePoint(small, float64(tickOuter)-majorLength/2, majorAngle)
	if n := countDarkInkNear(img12, px, py, 2); n == 0 {
		t.Errorf("%d px handwritten major tick at 3 o'clock has no ink", small)
	}
	minorAngle := math.Pi/30 + 0.008*math.Sin(1*1.7)
	px, py = facePoint(small, float64(tickOuter)-1.5, minorAngle)
	if n := countDarkInkNear(img12, px, py, 2); n != 0 {
		t.Errorf("%d px handwritten minor tick still visible (%d ink pixels)", small, n)
	}
	for _, label := range []int{3, 6, 9, 12} {
		px, py = facePoint(small, float64(faceR*0.72), float64(label)*math.Pi/6)
		if n := countDarkInkNear(img12, px, py, 4); n == 0 {
			t.Errorf("%d px handwritten 12h numeral %d has no ink", small, label)
		}
	}
	for _, label := range []int{6, 12, 18, 24} {
		px, py = facePoint(small, float64(faceR*0.74), float64(label)*math.Pi/12)
		if n := countDarkInkNear(img24, px, py, 4); n == 0 {
			t.Errorf("%d px handwritten 24h numeral %d has no ink", small, label)
		}
	}
	px, py = facePoint(small, float64(faceR*0.74), math.Pi/12)
	if n := countDarkInkNear(img24, px, py, 4); n != 0 {
		t.Errorf("%d px handwritten 24h numeral 1 still visible (%d ink pixels)", small, n)
	}

	big24 := renderFaceMode(t, faceHandwritten, false, false, testSize, now).Image()
	bigR := faceRadiusAt(testSize)
	px, py = facePoint(testSize, float64(bigR*0.74), math.Pi/12)
	if n := countDarkInkNear(big24, px, py, 7); n == 0 {
		t.Errorf("%d px handwritten 24h numeral 1 has no ink", testSize)
	}
	bigMinorAngle := math.Pi/30 + 0.008*math.Sin(1*1.7)
	px, py = facePoint(testSize, float64(bigR-(tickOuterInset+1))-3, bigMinorAngle)
	if n := countDarkInkNear(big24, px, py, 2); n == 0 {
		t.Errorf("%d px handwritten minor tick at 6 degrees has no ink", testSize)
	}

	for _, size := range []int{small, 200, 220, 240} {
		for _, hour12 := range []bool{true, false} {
			img := renderFaceMode(t, faceHandwritten, false, hour12, size, now).Image()
			if n := countDarkInk(img); n < 150 {
				t.Errorf("handwritten size %d hour12=%v has %d dark ink pixels, want visible face", size, hour12, n)
			}
		}
	}
}

func TestFlipDateFontDoesNotScale(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	var refSize, refSpacing, refHeight float32
	var refWeight int
	for i, size := range []int{320, 480, 640} {
		inset := faceInsetFor(float32(size))
		r := ui.Rect{X: 0, Y: inset, W: float32(size), H: float32(size) - inset}
		for _, lang := range []Lang{langEN, langZH} {
			for _, hour12 := range []bool{false, true} {
				badge, span := flipBadgeLayout(r, now, hour12, lang, flipPalette(false))
				if span.Size <= 10.5 {
					t.Errorf("size %d lang %s hour12=%v date badge size %.2f, want larger than 10.5", size, lang, hour12, span.Size)
				}
				if span.Size != flipDateFontSize || span.LetterSpacing != flipDateSpacing || span.Weight != 600 {
					t.Errorf("size %d lang %s hour12=%v span size=%.2f spacing=%.2f weight=%d, want %.1f/%.1f/600", size, lang, hour12, span.Size, span.LetterSpacing, span.Weight, float32(flipDateFontSize), float32(flipDateSpacing))
				}
				dw, _ := centeredSpanSize(span)
				if math.Abs(float64(badge.W-(dw+18))) > 0.01 {
					t.Errorf("size %d lang %s hour12=%v badge width %.2f, want text width %.2f + 18", size, lang, hour12, badge.W, dw)
				}
				if i == 0 && lang == langEN && !hour12 {
					refSize, refSpacing, refHeight, refWeight = span.Size, span.LetterSpacing, badge.H, span.Weight
				}
				if span.Size != refSize || span.LetterSpacing != refSpacing || badge.H != refHeight || span.Weight != refWeight {
					t.Errorf("size %d lang %s hour12=%v typography size=%.2f spacing=%.2f height=%.2f weight=%d, want constant %.2f/%.2f/%.2f/%d", size, lang, hour12, span.Size, span.LetterSpacing, badge.H, span.Weight, refSize, refSpacing, refHeight, refWeight)
				}
				if badge.Y < r.Y || badge.Y+badge.H > r.Y+r.H {
					t.Errorf("size %d lang %s hour12=%v badge y %.1f..%.1f, want inside face %.1f..%.1f", size, lang, hour12, badge.Y, badge.Y+badge.H, r.Y, r.Y+r.H)
				}
			}
		}
	}
	const small = minSide
	for _, lang := range []Lang{langEN, langZH} {
		for _, hour12 := range []bool{false, true} {
			badge, _ := flipBadgeLayout(ui.Rect{W: small, H: small}, now, hour12, lang, flipPalette(false))
			if badge.X < 0 || badge.X+badge.W > small {
				t.Errorf("%d px lang %s hour12=%v date badge spans x %.1f..%.1f width %.1f, want inside 0..%d", small, lang, hour12, badge.X, badge.X+badge.W, badge.W, small)
			}
		}
	}
	zhBadge, _ := flipBadgeLayout(ui.Rect{W: small, H: small}, now, true, langZH, flipPalette(false))
	if zhBadge.W > small*0.90 {
		t.Errorf("%d px Chinese 12h date badge width %.1f, want within content width %.1f", small, zhBadge.W, small*0.90)
	}
}

func isOrange(c color.RGBA) bool {
	return c.A > 0 && c.R > 200 && c.G > 120 && c.G < 190 && c.B < 110
}

func isIOSWhite(c color.RGBA) bool {
	return c.A > 0 && c.R > 225 && c.G > 225 && c.B > 225
}

func TestIOSFaceMatchesClockIconStyle(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceIOS, false, testSize, now)
	img := tt.Image()

	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	assertRay(t, img, "iOS hour hand", 1, hour, hourR, 2, 8, isDark)
	assertRay(t, img, "iOS minute hand", 1, minute, minuteR, 2, 8, isDark)
	assertRay(t, img, "iOS second hand", 1, deg(180), secondR, 3, 3, isOrange)
	side := float32(testSize - faceInsetFor(testSize) - 8)
	dialR := iosDialRadius(side)
	assertRay(t, img, "iOS second tail", 1, 0, float64(dialR)*0.10, 2, 2, isOrange)
	assertRay(t, img, "iOS dial", 1, deg(15), bareR, 2, 20, isIOSWhite)
	if n := sampleRay(img, 1, deg(15), bareR, 2, isDark); n > 0 {
		t.Errorf("iOS face has %d dark pixels between numerals at radius %d, want a clean dial", n, bareR)
	}
	cx, cy := faceCenter()
	for _, x := range []int{int(float32(cx) - side/2 + 3), int(float32(cx) + side/2 - 3)} {
		if c := pixelAt(img, x, cy); !isDark(c) {
			t.Errorf("iOS face frame pixel at (%d,%d) = %v, want the black rounded square", x, cy, c)
		}
	}
	for n := 1; n <= 12; n++ {
		found := false
		for radius := 85.0; radius <= 120.0 && !found; radius += 2 {
			found = sampleRay(img, 1, float64(n)*(math.Pi/6), radius, 4, isDark) > 0
		}
		if !found {
			t.Errorf("iOS numeral %d: no dark pixels on its ray between radius 85 and 120", n)
		}
	}
}

func isGold(c color.RGBA) bool {
	return c.A > 0 && c.R > 220 && c.G > 180 && c.B < 140
}

func TestIOSFaceDarkVariant(t *testing.T) {
	now := time.Date(2026, 6, 15, 9, 41, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceIOS, true, testSize, now)
	img := tt.Image()
	hour := deg((9 + 41.0/60 + 30.0/3600) * 30)
	minute := deg((41 + 30.0/60) * 6)
	assertRay(t, img, "iOS dark hour hand", 1, hour, hourR, 2, 8, isLight)
	assertRay(t, img, "iOS dark minute hand", 1, minute, minuteR, 2, 8, isLight)
	assertRay(t, img, "iOS dark second hand", 1, deg(180), secondR, 3, 3, isGold)
	assertRay(t, img, "iOS dark dial", 1, deg(15), bareR, 2, 20, isDark)
	side := float32(testSize - faceInsetFor(testSize) - 8)
	dialR := iosDialRadius(side)
	assertRay(t, img, "iOS dark second tail", 1, 0, float64(dialR)*0.10, 2, 2, isGold)
}

func TestIOS26FaceMatchesClockIconStyle(t *testing.T) {
	now := time.Date(2026, 6, 15, 9, 41, 30, 0, clock.Belgrade)
	for _, dark := range []bool{false, true} {
		tt := renderFace(t, faceIOS26, dark, testSize, now)
		img := tt.Image()
		hour := deg((9 + 41.0/60 + 30.0/3600) * 30)
		minute := deg((41 + 30.0/60) * 6)
		hand := isDark
		if dark {
			hand = isLight
		}
		tick := func(c color.RGBA) bool {
			if dark {
				return c.A > 0 && c.R > 110 && c.G > 110 && c.B > 110
			}
			return c.A > 0 && c.R < 180 && c.G < 180 && c.B < 180
		}
		assertRay(t, img, "iOS 26 hour hand", 1, hour, hourR, 2, 8, hand)
		assertRay(t, img, "iOS 26 minute hand", 1, minute, minuteR, 2, 8, hand)
		assertRay(t, img, "iOS 26 second hand", 1, deg(180), secondR, 3, 3, isOrange)
		side := float64(testSize - faceInsetFor(testSize) - 8)
		for _, n := range []int{12, 3, 6, 9} {
			assertRay(t, img, "iOS 26 numeral", 1, float64(n)*(math.Pi/6), side*0.2825, 8, 1, hand)
		}
		tickInk := 0
		for a := 0.0; a < 360; a += 1 {
			for _, rf := range []float64{0.44, 0.46, 0.48, 0.52, 0.56} {
				tickInk += sampleRay(img, 1, deg(a), side*rf, 2, tick)
			}
		}
		if tickInk < 250 {
			t.Errorf("iOS 26 border tick ring has %d ink pixels in the band, want a dense border-hugging tick ring", tickInk)
		}
		if !dark {
			if n := sampleRay(img, 1, deg(15), bareR, 2, isDark); n > 0 {
				t.Errorf("iOS 26 face has %d dark pixels between numerals at radius %d, want a clean dial", n, bareR)
			}
		} else if n := sampleRay(img, 1, deg(15), bareR, 2, isLight); n > 0 {
			t.Errorf("iOS 26 dark face has %d light pixels between numerals at radius %d, want a clean dial", n, bareR)
		}
	}
}
