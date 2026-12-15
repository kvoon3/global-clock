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
	w := &widget{face: face, systemDark: dark, pinned: defaultPinned}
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

func TestFlipSingleFlipSmoothFrames(t *testing.T) {
	w := &widget{face: faceFlip}
	now := time.Date(2026, 6, 15, 14, 8, 59, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(time.Second) // minute rolls to 14:09, flip starts
	if !w.flipAnimating {
		t.Fatal("flip animation did not start on minute rollover")
	}
	prev := append([]byte(nil), tt.Image().Pix...)
	const ticks = 32 // 32 * 16ms = 512ms, past the 480ms animation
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
	fresh := renderFace(t, faceFlip, false, testSize, time.Date(2026, 6, 15, 14, 9, 0, 0, clock.Belgrade)).Image()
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
	const totalTicks = 240 // 60 rapid target changes, one every 4 frames (~64ms)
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
	// Measure the frame work against a 60fps budget.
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
	// Stop switching and let the final flip settle; it must match a fresh
	// render with no leftover animation state.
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
	top := toolbarHeight + 30 // below the toolbar's drop shadow
	faceRegion := func(img interface {
		At(int, int) color.Color
	}) []byte {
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
			if err := tt.Click("Choose face"); err != nil {
				t.Fatalf("open face menu: %v", err)
			}
			tt.Frame()
			if err := tt.Click(tc.toLabel); err != nil {
				t.Fatalf("choose %s: %v", tc.toLabel, err)
			}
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
			tt.Advance(600 * time.Millisecond)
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
	w := &widget{zone: 0}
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
				// A retargeted transition starts from the currently
				// interpolated hands so retarget frames can match the
				// previous frame; it must not freeze for long.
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
	// Retarget frames start from the current interpolated hands, so a frame
	// at a switch can match the previous one; the rest must keep moving.
	if moved < active*4/5 {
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
	fresh := &widget{zone: w.zone}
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
					// Text-only face: glyph strokes are thin, most of the face is transparent.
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
	// Text-only: transparent corners and no second-hand/dial pixels.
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
	// The ink is horizontally and vertically centered in the face area.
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
	// The text should fill most of the width, leaving little blank area and
	// sitting close enough to the toolbar.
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

func TestScriptFacePlaceTransition(t *testing.T) {
	w := &widget{face: faceScript}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Move(160, 190)
	tt.Frame()
	if err := tt.Click("Choose time zone"); err != nil {
		t.Fatalf("opening place menu: %v", err)
	}
	tt.Frame()
	if err := tt.Click("China · Shanghai"); err != nil {
		t.Fatalf("choosing Shanghai: %v", err)
	}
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
