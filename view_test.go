package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const testSize = 320

const (
	hourR   = 57
	minuteR = 81
	secondR = 95
	bareR   = 50
)

func faceCenter() (int, int) {
	return testSize / 2, toolbarHeight + (testSize-toolbarHeight)/2
}

func liveFaceRect() ui.Rect {
	inset := toolbarHeightFor(float32(testSize))
	band := (&widget{}).devFaceBand()
	return ui.Rect{X: 0, Y: inset, W: float32(testSize), H: float32(testSize) - inset - band}
}

func liveFaceCenter() (int, int) {
	cx, cy, _, _ := faceMetrics(liveFaceRect())
	return int(math.Round(float64(cx))), int(math.Round(float64(cy)))
}

func liveSampleRay(img image.Image, scale, angle, radius float64, half int, pred func(color.RGBA) bool) int {
	cx, cy := liveFaceCenter()
	_, _, _, u := faceMetrics(liveFaceRect())
	return sampleRayFrom(cx, cy, img, scale, angle, radius*float64(u), half, pred)
}

func liveAssertRay(t *testing.T, img image.Image, name string, scale, angle, radius float64, half, want int, pred func(color.RGBA) bool) {
	t.Helper()
	if got := liveSampleRay(img, scale, angle, radius, half, pred); got < want {
		t.Errorf("%s: %d matching pixels at %.2f°, radius %.0f, want at least %d", name, got, angle*180/math.Pi, radius, want)
	}
}

func countDarkInStrip(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := 0; y < toolbarHeight && y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := pixelAt(img, x, y)
			if c.A > 200 && c.R < 80 && c.G < 80 && c.B < 80 {
				n++
			}
		}
	}
	return n
}

func deg(d float64) float64 { return d * math.Pi / 180 }

func isDark(c color.RGBA) bool {
	return c.A > 0 && c.R < 100 && c.G < 100 && c.B < 100
}

func isRed(c color.RGBA) bool {
	return c.A > 0 && c.R > 150 && int(c.G) < 120 && int(c.B) < 120
}

func isCream(c color.RGBA) bool {
	return c.A > 0 && c.R > 200 && c.G > 195 && c.B > 185
}

func pixelAt(img image.Image, x, y int) color.RGBA {
	c, ok := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
	if !ok {
		return color.RGBA{}
	}
	return c
}

func sampleRay(img image.Image, scale, angle, radius float64, half int, pred func(color.RGBA) bool) int {
	cx, cy := faceCenter()
	return sampleRayFrom(cx, cy, img, scale, angle, radius, half, pred)
}

func sampleRayFrom(cx, cy int, img image.Image, scale, angle, radius float64, half int, pred func(color.RGBA) bool) int {
	x := int(math.Round(float64(cx)*scale + math.Sin(angle)*radius*scale))
	y := int(math.Round(float64(cy)*scale - math.Cos(angle)*radius*scale))
	b := img.Bounds()
	n := 0
	for dy := -half; dy <= half; dy++ {
		for dx := -half; dx <= half; dx++ {
			px, py := x+dx, y+dy
			if px < b.Min.X || py < b.Min.Y || px >= b.Max.X || py >= b.Max.Y {
				continue
			}
			if pred(pixelAt(img, px, py)) {
				n++
			}
		}
	}
	return n
}

func assertRay(t *testing.T, img image.Image, name string, scale, angle, radius float64, half, want int, pred func(color.RGBA) bool) {
	t.Helper()
	if got := sampleRay(img, scale, angle, radius, half, pred); got < want {
		t.Errorf("%s: %d matching pixels at %.2f°, radius %.0f, want at least %d", name, got, angle*180/math.Pi, radius, want)
	}
}

func TestViewDrawsDeterministicPixels(t *testing.T) {
	w := &widget{hour12: true}
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	img := tt.Image()

	cx, cy := liveFaceCenter()
	if c := pixelAt(img, cx, cy); !isDark(c) {
		t.Errorf("center pixel = %v, want the dark hub", c)
	}

	hour := deg((10 + 8.0/60 + 42.0/3600) * 30)
	minute := deg((8 + 42.0/60) * 6)
	second := deg(42 * 6)
	liveAssertRay(t, img, "hour hand", 1, hour, hourR, 2, 8, isDark)
	liveAssertRay(t, img, "minute hand", 1, minute, minuteR, 2, 6, isDark)
	liveAssertRay(t, img, "second hand", 1, second, secondR, 3, 3, isRed)

	if n := liveSampleRay(img, 1, deg(180), bareR, 2, isCream); n < 20 {
		t.Errorf("bare face sample has %d cream pixels of 25", n)
	}
}

func TestViewTicksEverySecond(t *testing.T) {
	w := &widget{}
	start := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	liveAssertRay(t, tt.Image(), "second at :42", 1, deg(252), secondR, 3, 3, isRed)

	tt.Advance(time.Second)
	img := tt.Image()
	liveAssertRay(t, img, "second at :43", 1, deg(258), secondR, 3, 3, isRed)
	if n := liveSampleRay(img, 1, deg(252), secondR, 3, isRed); n != 0 {
		t.Errorf("second hand still red at :42's position (%d pixels) after a second", n)
	}
}

func TestViewMinuteRollover(t *testing.T) {
	w := &widget{hour12: true}
	start := time.Date(2026, 6, 15, 10, 59, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	liveAssertRay(t, tt.Image(), "minute before rollover", 1, deg(354), minuteR, 2, 6, isDark)

	tt.Advance(time.Minute)
	img := tt.Image()
	liveAssertRay(t, img, "minute at 11:00", 1, 0, minuteR, 2, 6, isDark)
	if n := liveSampleRay(img, 1, deg(354), minuteR, 2, isDark); n != 0 {
		t.Errorf("minute hand still at :59's position (%d pixels) at 11:00", n)
	}
	liveAssertRay(t, img, "hour at 11:00", 1, deg(330), hourR, 2, 8, isDark)
}

func TestViewHourHandFollowsMinutes(t *testing.T) {
	render := func(now time.Time) *image.RGBA {
		w := &widget{hour12: true}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		return tt.Image()
	}
	ten := render(time.Date(2026, 6, 15, 10, 0, 0, 0, clock.Belgrade))
	twelve := render(time.Date(2026, 6, 15, 10, 12, 0, 0, clock.Belgrade))
	liveAssertRay(t, ten, "hour at 10:00", 1, deg(300), hourR, 2, 8, isDark)
	liveAssertRay(t, twelve, "hour at 10:12", 1, deg(306), hourR, 2, 8, isDark)
	if n := liveSampleRay(twelve, 1, deg(300), hourR, 1, isDark); n != 0 {
		t.Errorf("hour hand still at 10:00's position at 10:12 (%d pixels)", n)
	}
}

func TestArmsNextSecondOnRebuild(t *testing.T) {
	w := &widget{}
	start := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()

	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the view asks for a frame after settling at :42.5")
	}
	tt.Advance(500 * time.Millisecond)
	if got, want := tt.Now(), start.Add(time.Second); !got.Equal(want) {
		t.Fatalf("tester is at %v, want %v", got, want)
	}
	liveAssertRay(t, tt.Image(), "second reached :43", 1, deg(258), secondR, 3, 3, isRed)
	if n := liveSampleRay(tt.Image(), 1, deg(252), secondR, 3, isRed); n != 0 {
		t.Errorf("second hand did not reach :43 (%d red pixels left at :42)", n)
	}

	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the view asks for a frame it was not advanced to")
	}
	tt.Advance(400 * time.Millisecond)
	if got, want := tt.Now(), start.Add(1400*time.Millisecond); !got.Equal(want) {
		t.Fatalf("tester is at %v, want %v", got, want)
	}
	liveAssertRay(t, tt.Image(), "second stays at :43", 1, deg(258), secondR, 3, 3, isRed)
}

func TestShotModeRendersFixedTime(t *testing.T) {
	fixed := time.Date(2026, 6, 15, 15, 4, 45, 0, clock.Belgrade)
	w := &widget{now: func(time.Time) time.Time { return fixed }}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{
		Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	tt.Frame()
	img := tt.Image()
	assertRay(t, img, "fixed second at 9 o'clock", 1, deg(270), secondR, 3, 3, isRed)
	if n := sampleRay(img, 1, 0, secondR, 3, isRed); n != 0 {
		t.Errorf("second hand follows the tester clock (%d red pixels at 12)", n)
	}

	before := append([]byte(nil), img.Pix...)
	tt.Advance(5 * time.Second)
	if tt.FramePending() {
		t.Fatal("shot mode asks for a frame")
	}
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Error("shot mode repainted after the clock advanced")
	}
}

func TestToolbarHiddenWhenIdle(t *testing.T) {
	w := &widget{}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n > 20 {
		t.Errorf("idle toolbar strip has %d dark pill pixels, want near zero", n)
	}
}

func TestToolbarAppearsOnHover(t *testing.T) {
	w := &widget{}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 160)
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n < 1000 {
		t.Errorf("hovered toolbar strip has %d dark pill pixels, want a filled pill", n)
	}
}

func TestZoneSwitchChangesHands(t *testing.T) {
	var saved []prefs
	w := &widget{hour12: true, saveLook: func(p prefs) { saved = append(saved, p) }, pinnedPlaces: defaultPinnedPlaces()}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	liveAssertRay(t, tt.Image(), "Belgrade hour at 14:00", 1, deg(60), hourR, 2, 6, isDark)
	before := append([]byte(nil), tt.Image().Pix...)

	tt.Move(160, 200)
	tt.Frame()
	panel := openDropdownPanel(t, tt, w, "Choose time zone", dropdownPlace)
	if w.zone != 0 {
		t.Fatalf("opening menu changed zone to %d", w.zone)
	}
	if err := panel.Click("China · Shanghai"); err != nil {
		t.Fatalf("clicking China · Shanghai: %v", err)
	}
	panel.Frame()
	tt.Frame()
	if w.zone != 1 {
		t.Fatalf("zone = %d, want 1 (Shanghai)", w.zone)
	}
	if len(saved) != 1 || saved[0].Zone != "shanghai" {
		t.Fatalf("saved = %+v, want zone shanghai", saved)
	}
	if !w.placeAnimating {
		t.Fatal("place transition did not start")
	}
	tt.Advance(120 * time.Millisecond)
	mid := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(before, mid) {
		t.Error("hand transition did not move mid-flight")
	}
	tt.Advance(600 * time.Millisecond)
	after := tt.Image()
	if bytes.Equal(mid, append([]byte(nil), after.Pix...)) {
		t.Error("hand transition did not move between mid-flight and settled frames")
	}
	liveAssertRay(t, after, "Shanghai hour at 20:00", 1, deg(240), hourR, 2, 6, isDark)
	if n := liveSampleRay(after, 1, deg(60), hourR, 2, isDark); n > 4 {
		t.Errorf("hour hand still at Belgrade's 14:00 position (%d dark pixels)", n)
	}
}

func TestResizeHandleDragRequestsSizes(t *testing.T) {
	var sizes []int
	w := &widget{resize: func(s int) { sizes = append(sizes, s) }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, 400, 400, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(200, 300)
	tt.Frame()
	tt.Press(390, 390)
	tt.Frame()
	tt.Move(425, 405)
	tt.Frame()
	tt.Move(440, 470)
	tt.Frame()
	tt.Release(440, 470)
	tt.Frame()
	if len(sizes) != 2 || sizes[0] != 435 || sizes[1] != 480 {
		t.Fatalf("drag recorded sizes %v, want [435 480]", sizes)
	}
	if w.dragging {
		t.Fatal("widget still dragging after release")
	}

	sizes = nil
	tt.Move(200, 300)
	tt.Frame()
	tt.Press(390, 390)
	tt.Frame()
	tt.Move(20, 390)
	tt.Frame()
	tt.Release(20, 390)
	tt.Frame()
	if len(sizes) != 1 || sizes[0] != minSide {
		t.Fatalf("inward drag recorded %v, want [%d]", sizes, minSide)
	}
}

func TestWheelZoomResizes(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	run := func(size int, dy float32, openMenu bool) []int {
		t.Helper()
		var sizes []int
		w := &widget{pinned: defaultPinned, resize: func(s int) { sizes = append(sizes, s) }}
		tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(float32(size)/2, float32(size)/2)
		tt.Frame()
		if openMenu {
			if err := tt.Click("Choose time zone"); err != nil {
				t.Fatalf("open menu: %v", err)
			}
			tt.Frame()
		}
		tt.Wheel(float32(size)/2, float32(size)/2, 0, dy)
		tt.Frame()
		return sizes
	}
	up := run(320, -99, false)
	if len(up) != 1 || up[0] <= 320 || up[0] > maxSide {
		t.Fatalf("wheel up sizes = %v, want one enlarged size", up)
	}
	down := run(320, 99, false)
	if len(down) != 1 || down[0] >= 320 || down[0] < minSide {
		t.Fatalf("wheel down sizes = %v, want one shrunk size", down)
	}
	if got := run(minSide, 99, false); len(got) != 0 {
		t.Errorf("wheel down at minimum requested %v, want no change", got)
	}
	if got := run(maxSide, -99, false); len(got) != 0 {
		t.Errorf("wheel up at maximum requested %v, want no change", got)
	}
	if got := run(320, 99, true); len(got) != 0 {
		t.Errorf("wheel over open place menu requested resize %v, want none", got)
	}
	if up[0] != 357 {
		t.Errorf("wheel up from 320 got %d, want 357", up[0])
	}
	if down[0] != 287 {
		t.Errorf("wheel down from 320 got %d, want 287", down[0])
	}
	if int(math.Round(float64(up[0])*math.Exp(-99*wheelZoomRate))) != 320 {
		t.Errorf("wheel up then down is not symmetric: %d -> 320 expected", up[0])
	}
}

func TestWheelZoomUsesCenteredResize(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var centered, dragged []int
	w := &widget{
		pinned:         defaultPinned,
		resize:         func(s int) { dragged = append(dragged, s) },
		resizeCentered: func(s int) { centered = append(centered, s) },
	}
	tt := ui.NewTesterWith(w.view, 320, 320, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 160)
	tt.Frame()
	tt.Wheel(160, 160, 0, -99)
	tt.Frame()
	if len(centered) != 1 || centered[0] <= 320 || centered[0] > maxSide {
		t.Fatalf("wheel up centered sizes = %v, want one enlarged size", centered)
	}
	if len(dragged) != 0 {
		t.Fatalf("wheel zoom called top-left resize %v, want centered resize", dragged)
	}
	centered = nil
	tt.Press(310, 310)
	tt.Frame()
	tt.Move(330, 330)
	tt.Frame()
	tt.Release(330, 330)
	tt.Frame()
	if len(dragged) != 1 || dragged[0] != 340 {
		t.Fatalf("drag recorded %v, want [340] through top-left resize", dragged)
	}
	if len(centered) != 0 {
		t.Fatalf("drag called centered resize %v, want top-left resize", centered)
	}

	var clamped []int
	w2 := &widget{
		pinned:         defaultPinned,
		workLimit:      func() int { return 400 },
		resizeCentered: func(s int) { clamped = append(clamped, s) },
	}
	tt2 := ui.NewTesterWith(w2.view, 390, 390, ui.TesterOptions{Now: now})
	tt2.Frame()
	tt2.Move(195, 195)
	tt2.Frame()
	tt2.Wheel(195, 195, 0, -99)
	tt2.Frame()
	if len(clamped) != 1 || clamped[0] != 400 {
		t.Fatalf("wheel zoom with 400 px work limit recorded %v, want [400]", clamped)
	}
}

func TestCenteredResizeLeft(t *testing.T) {
	cases := []struct {
		x, oldW, newW, want int
	}{
		{100, 320, 320, 100},
		{100, 320, 400, 60},
		{100, 320, 240, 140},
		{100, 320, 321, 100},
		{100, 321, 323, 99},
		{-50, 200, 130, -15},
	}
	for _, tc := range cases {
		if got := centeredResizeLeft(tc.x, tc.oldW, tc.newW); got != tc.want {
			t.Errorf("centeredResizeLeft(%d, %d, %d) = %d, want %d", tc.x, tc.oldW, tc.newW, got, tc.want)
		}
	}
}

func TestResizeClampsToBounds(t *testing.T) {
	if got := resizedSide(320, -500, -10); got != minSide {
		t.Errorf("resizedSide(320, -500, -10) = %d, want min %d", got, minSide)
	}
	if got := resizedSide(320, 5000, 10); got != maxSide {
		t.Errorf("resizedSide(320, 5000, 10) = %d, want max %d", got, maxSide)
	}
	if got := resizedSide(320, 10, 40); got != 360 {
		t.Errorf("resizedSide(320, 10, 40) = %d, want 360 (dominant vertical)", got)
	}
	if got := resizedSide(320, 40, 10); got != 360 {
		t.Errorf("resizedSide(320, 40, 10) = %d, want 360 (dominant horizontal)", got)
	}
}

func TestResizeStaysInsideWorkArea(t *testing.T) {
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1032}
	if got := resizeLimit(800, 356, work); got != 676 {
		t.Errorf("resizeLimit at 800,356 = %d, want 676 (work area bottom 1032)", got)
	}
	if got := resizeLimit(1500, 100, work); got != 420 {
		t.Errorf("resizeLimit at 1500,100 = %d, want 420 (work area right 1920)", got)
	}
	if got := resizeLimit(0, 0, work); got != maxSide {
		t.Errorf("resizeLimit at 0,0 = %d, want max %d", got, maxSide)
	}
	if got := resizeLimit(1900, 1000, work); got != minSide {
		t.Errorf("resizeLimit off the edge = %d, want at least min %d", got, minSide)
	}
}

func TestResizeHandleShowsOnHover(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	idle := opaqueInCorner(tt.Image(), testSize)
	if idle != 0 {
		t.Errorf("idle corner has %d opaque pixels, want the handle hidden", idle)
	}
	tt.Move(160, 200)
	tt.Frame()
	hovered := opaqueInCorner(tt.Image(), testSize)
	if hovered < 80 {
		t.Errorf("hovered corner has %d opaque pixels, want a visible resize handle", hovered)
	}
	if a := pixelAt(tt.Image(), testSize-21, testSize-21).A; a != 0 {
		t.Errorf("resize handle center alpha = %d, want no button background", a)
	}
}

func TestResizeHandlePressedStyle(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	x, y := testSize-21, testSize-21
	tt.Move(float32(x), float32(y))
	tt.Frame()
	hx, hy := testSize-22, testSize-16
	hover := pixelAt(tt.Image(), hx, hy)
	tt.Press(float32(x), float32(y))
	tt.Frame()
	pressed := pixelAt(tt.Image(), hx, hy)
	if pressed == hover {
		t.Errorf("pressed handle color %v equals hover color %v, want a distinct pressed style", pressed, hover)
	}
	tt.Release(float32(x), float32(y))
	tt.Frame()
	released := pixelAt(tt.Image(), hx, hy)
	if released != hover {
		t.Errorf("released handle color %v != hover color %v, want style restored", released, hover)
	}
}

func countRedInRect(img image.Image, r ui.Rect) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if isRed(pixelAt(img, x, y)) {
				n++
			}
		}
	}
	return n
}

func TestUpdateNoticeButton(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	calls := 0
	w := &widget{pinned: defaultPinned, checkUpdate: func() { calls++ }}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	if _, ok := tt.Find("Update available: 0.3.0"); ok {
		t.Error("update notice shown without a known update")
	}
	w.updateAvailable = "0.3.0"
	tt.Frame()
	btn, ok := tt.Find("Update available: 0.3.0")
	if !ok {
		t.Fatal("update notice button not found")
	}
	if btn.W < 80 || btn.H > 32 || btn.H < 24 {
		t.Errorf("notice button size %.1fx%.1f, want a compact pill", btn.W, btn.H)
	}
	if btn.X+btn.W > testSize || btn.Y < toolbarHeight || btn.Y > toolbarHeight+40 {
		t.Errorf("notice button at x=%.1f..%.1f y=%.1f, want top-right below toolbar", btn.X, btn.X+btn.W, btn.Y)
	}
	if btn.W < 100 {
		t.Errorf("notice button width %.1f, want room for the visible label text", btn.W)
	}
	if red := countRedInRect(tt.Image(), btn); red < 8 {
		t.Errorf("notice button has %d red pixels, want a visible red indicator dot", red)
	}
	img := tt.Image()
	top, bottom, inkPixels := 9999, -1, 0
	for y := int(btn.Y) + 1; y < int(btn.Y+btn.H)-1; y++ {
		for x := int(btn.X) + 24; x < int(btn.X+btn.W)-3; x++ {
			c := pixelAt(img, x, y)
			if c.A > 200 && c.R > 140 && c.G > 130 && c.B > 115 && c.R-c.B < 35 {
				inkPixels++
				if y < top {
					top = y
				}
				if y > bottom {
					bottom = y
				}
			}
		}
	}
	if inkPixels < 40 {
		t.Fatalf("notice label glyph pixels = %d, want visible label text", inkPixels)
	}
	buttonCenter := float64(btn.Y) + float64(btn.H)/2
	textCenter := float64(top+bottom) / 2
	if diff := textCenter - buttonCenter; diff < -1.2 || diff > 1.2 {
		t.Errorf("notice text vertical center = %.1f, button center = %.1f (diff %.1fpx); want centered within 1.2px", textCenter, buttonCenter, diff)
	}
	if err := tt.Click("Update available: 0.3.0"); err != nil {
		t.Fatalf("clicking notice button: %v", err)
	}
	tt.Frame()
	if calls != 1 {
		t.Fatalf("notice button click calls = %d, want 1", calls)
	}
	tt.Move(160, 200)
	tt.Frame()
	if _, ok := tt.Find("Update available: 0.3.0"); !ok {
		t.Error("update notice disappeared while toolbar was shown")
	}
	w.face = faceScript
	tt.Frame()
	if _, ok := tt.Find("Update available: 0.3.0"); !ok {
		t.Error("update notice missing on script face")
	}
}

func TestToolbarSettingsButton(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	opened := 0
	w := &widget{pinned: defaultPinned, openSettings: func() { opened++ }}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	if _, ok := tt.Find("Check for updates"); ok {
		t.Error("update button should have moved out of the toolbar")
	}
	if _, ok := tt.Find("Settings"); !ok {
		t.Fatal("Settings button not found in toolbar")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("clicking settings button: %v", err)
	}
	tt.Frame()
	if opened != 1 {
		t.Fatalf("openSettings calls = %d after clicking Settings, want 1", opened)
	}
	if w.menu != dropdownNone {
		t.Errorf("menu = %d after clicking Settings, want no dropdown", w.menu)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("clicking settings button again: %v", err)
	}
	tt.Frame()
	if opened != 2 {
		t.Errorf("openSettings calls = %d after second click, want 2", opened)
	}
	wNil := &widget{pinned: defaultPinned}
	ttNil := ui.NewTesterWith(wNil.view, testSize, testSize, ui.TesterOptions{Now: now})
	ttNil.Frame()
	ttNil.Move(160, 200)
	ttNil.Frame()
	if err := ttNil.Click("Settings"); err != nil {
		t.Fatalf("clicking Settings without openSettings callback: %v", err)
	}
	ttNil.Frame()
}

func opaqueInCorner(img image.Image, size int) int {
	n := 0
	for y := size - resizeZone; y < size; y++ {
		for x := size - resizeZone; x < size; x++ {
			if pixelAt(img, x, y).A > 0 {
				n++
			}
		}
	}
	return n
}

func TestToolbarFitsAtEverySize(t *testing.T) {
	labels := []string{"Choose time zone", "Choose face", "Settings", "Unpin", "Close"}
	absent := []string{"Switch to 12-hour time", "Switch to 24-hour time", "Switch to dark face", "Switch to light face", "Switch to light face (system default)", "Switch to dark face (system default)"}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	for _, size := range []int{130, 140, 155, 159, 160, 180, 259, 260, 300, 320, 640, 800} {
		w := &widget{pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(float32(size)/2, float32(size)*0.7)
		tt.Frame()
		top := toolbarHeightFor(float32(size))
		for _, label := range labels {
			r, ok := tt.Find(label)
			if !ok {
				t.Errorf("size %d: %q not found in toolbar", size, label)
				continue
			}
			if r.X < 0 || r.X+r.W > float32(size) || r.Y < 0 || r.Y+r.H > top {
				t.Errorf("size %d: %q spans x %.1f..%.1f y %.1f..%.1f, want inside 0..%d x 0..%.0f", size, label, r.X, r.X+r.W, r.Y, r.Y+r.H, size, top)
			}
		}
		for _, label := range absent {
			if _, ok := tt.Find(label); ok {
				t.Errorf("size %d: %q shown in toolbar, want moved into Settings", size, label)
			}
		}
		if _, ok := tt.Find("Huizhou"); ok {
			t.Errorf("size %d: unified Huizhou/Shenzhen zone still shows Huizhou", size)
		}
	}
}

func TestToolbarExposesOnlyFiveControls(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	top := toolbarHeightFor(testSize)
	want := map[string]bool{"Choose time zone": true, "Choose face": true, "Settings": true, "Unpin": true, "Close": true}
	got := map[string]bool{}
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleButton || info.Bounds.H <= 0 {
			continue
		}
		if info.Bounds.Y >= top || info.Bounds.Y+info.Bounds.H <= 0 {
			continue
		}
		got[info.Name] = true
	}
	if len(got) != len(want) {
		t.Errorf("toolbar accessible controls = %v, want exactly %d", got, len(want))
	}
	for label := range want {
		if !got[label] {
			t.Errorf("toolbar accessible control %q missing", label)
		}
	}
	for _, label := range []string{"Switch to 12-hour time", "Switch to 24-hour time", "Switch to dark face", "Switch to light face"} {
		if got[label] || tt.HasText(label) {
			t.Errorf("removed toolbar control %q still exposed", label)
		}
	}
}

func TestToolbarKeepsContentWidthCenteredAtEverySize(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var leftRef, rightRef float64
	for i, size := range []int{260, 300, 320, 360, 480, 640, 800} {
		w := &widget{pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(float32(size)/2, float32(size)*0.7)
		tt.Frame()
		first, ok := tt.Find("Choose time zone")
		if !ok {
			t.Fatalf("size %d: Choose time zone not found", size)
		}
		last, ok := tt.Find("Close")
		if !ok {
			t.Fatalf("size %d: Close not found", size)
		}
		leftOff := float64(first.X) - float64(size)/2
		rightOff := float64(last.X+last.W) - float64(size)/2
		if i == 0 {
			leftRef, rightRef = leftOff, rightOff
			continue
		}
		if math.Abs(leftOff-leftRef) > 0.6 || math.Abs(rightOff-rightRef) > 0.6 {
			t.Errorf("size %d: toolbar offsets (%.1f, %.1f) differ from size 260 (%.1f, %.1f); layout shifts during zoom", size, leftOff, rightOff, leftRef, rightRef)
		}
	}
}

func TestSetHandFontNormalizesSavesAndRefreshes(t *testing.T) {
	var saved []prefs
	refreshed := 0
	w := &widget{handFont: "system", saveLook: func(p prefs) { saved = append(saved, p) }, refresh: func() { refreshed++ }}
	w.setHandFont(" Caveat ")
	if w.handFont != "caveat" {
		t.Fatalf("handFont = %q, want caveat", w.handFont)
	}
	if len(saved) != 1 || saved[0].Font != "caveat" || refreshed != 1 {
		t.Fatalf("after Caveat: saved = %+v refreshed = %d, want one save with Font caveat", saved, refreshed)
	}
	w.setHandFont("CAVEAT")
	if len(saved) != 1 || refreshed != 1 {
		t.Fatalf("unchanged normalized font saved again: saved = %+v refreshed = %d", saved, refreshed)
	}
	if got := w.handFontFamily(); got != "Caveat" {
		t.Errorf("handFontFamily() = %q, want Caveat", got)
	}
	w.setHandFont("not-a-font")
	if w.handFont != "" || len(saved) != 2 || saved[1].Font != "" || refreshed != 2 {
		t.Fatalf("after unknown font: handFont=%q saved=%+v refreshed=%d, want system font saved", w.handFont, saved, refreshed)
	}
	if got := w.handFontFamily(); got != handFont {
		t.Errorf("handFontFamily() = %q, want system script stack", got)
	}
	w.setHandFont("dancing")
	if got := w.handFontFamily(); got != "Dancing Script" {
		t.Errorf("handFontFamily() = %q, want Dancing Script", got)
	}
}

func TestFaceSwitchingChangesLook(t *testing.T) {
	var saved []prefs
	w := &widget{pinned: defaultPinned, saveLook: func(p prefs) { saved = append(saved, p) }}
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	classic := append([]byte(nil), tt.Image().Pix...)

	choose := func(label string) {
		t.Helper()
		panel := openDropdownPanel(t, tt, w, "Choose face", dropdownFace)
		if err := panel.Click(label); err != nil {
			t.Fatalf("clicking %s: %v", label, err)
		}
		panel.Frame()
		tt.Frame()
	}

	choose("Handwritten face")
	if w.face != faceHandwritten {
		t.Fatalf("face = %d, want handwritten %d", w.face, faceHandwritten)
	}
	if len(saved) != 1 || saved[0].Face != faceHandwritten {
		t.Fatalf("saved = %+v, want one record with face handwritten", saved)
	}
	tt.Advance(faceAnimDuration)
	tt.Frame()
	if bytes.Equal(classic, tt.Image().Pix) {
		t.Error("handwritten face did not change the rendered pixels")
	}
	choose("Flip clock")
	if w.face != faceFlip || len(saved) != 2 || saved[1].Face != faceFlip {
		t.Fatalf("face = %d, saved = %+v, want flip saved", w.face, saved)
	}
	choose("Classic face")
	if w.face != faceClassic {
		t.Fatalf("face = %d, want classic %d", w.face, faceClassic)
	}
}

func TestThemeToggleWorksOnFlipClock(t *testing.T) {
	var saved []prefs
	refreshed := 0
	w := &widget{face: faceFlip, saveLook: func(p prefs) { saved = append(saved, p) }, refresh: func() { refreshed++ }}
	now := time.Date(2026, 6, 15, 14, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	light := append([]byte(nil), tt.Image().Pix...)
	panel := newSettingsTester(t, w, now)
	panel.switchTab("General")
	d := panel.s.w
	if err := panel.tt.Click("Dark"); err != nil {
		t.Fatalf("clicking Dark on flip clock: %v", err)
	}
	panel.tt.Frame()
	tt.Frame()
	if d.theme != "dark" || w.theme != "dark" || !w.isDark() {
		t.Fatalf("flip clock: draft=%q desktop=%q, want immediate dark", d.theme, w.theme)
	}
	if len(saved) != 1 || saved[0].Theme != "dark" || refreshed == 0 {
		t.Fatalf("flip clock after Dark: saved=%+v refreshed=%d, want immediate save and refresh", saved, refreshed)
	}
	if bytes.Equal(light, tt.Image().Pix) {
		t.Error("flip clock: dark theme renders identical pixels to light theme")
	}
	if err := panel.tt.Click("System"); err != nil {
		t.Fatalf("clicking System on flip clock: %v", err)
	}
	panel.tt.Frame()
	tt.Frame()
	if d.theme != "" || w.theme != "" || w.isDark() {
		t.Fatalf("flip clock after System: draft=%q desktop=%q isDark=%v, want immediate system light", d.theme, w.theme, w.isDark())
	}
	if len(saved) != 2 || saved[1].Theme != "" {
		t.Fatalf("flip clock: saved = %+v, want second record with no theme override", saved)
	}
	if !bytes.Equal(light, tt.Image().Pix) {
		t.Error("flip clock: returning to system light did not restore light pixels")
	}
}

func TestTimeFormatToggleOnFlipClock(t *testing.T) {
	var saved []prefs
	refreshed := 0
	w := &widget{face: faceFlip, saveLook: func(p prefs) { saved = append(saved, p) }, refresh: func() { refreshed++ }}
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	panel := newSettingsTester(t, w, now)
	d := panel.s.w
	panel.switchTab("Clock")
	if err := panel.tt.Click("12-hour"); err != nil {
		t.Fatalf("clicking 12-hour: %v", err)
	}
	panel.tt.Frame()
	tt.Frame()
	if !d.hour12 || !w.hour12 || len(saved) != 1 || !saved[0].Hour12 || refreshed == 0 {
		t.Fatalf("12-hour: draft=%v desktop=%v saved=%+v refreshed=%d, want immediate", d.hour12, w.hour12, saved, refreshed)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("turning on 12-hour time did not change the flip clock rendering immediately")
	}
	if err := panel.tt.Click("24-hour"); err != nil {
		t.Fatalf("clicking 24-hour: %v", err)
	}
	panel.tt.Frame()
	tt.Frame()
	if d.hour12 || w.hour12 || len(saved) != 2 || saved[1].Hour12 {
		t.Fatalf("24-hour: draft=%v desktop=%v saved=%+v, want immediate false", d.hour12, w.hour12, saved)
	}
}

func TestTimeFormatToggleWorksOnEveryFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	for _, face := range []int{faceClassic, faceHandwritten, faceFlip, faceScript} {
		var saved []prefs
		refreshed := 0
		w := &widget{face: face, saveLook: func(p prefs) { saved = append(saved, p) }, refresh: func() { refreshed++ }}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(160, 200)
		tt.Frame()
		before := append([]byte(nil), tt.Image().Pix...)
		panel := newSettingsTester(t, w, now)
		d := panel.s.w
		panel.switchTab("Clock")
		if err := panel.tt.Click("12-hour"); err != nil {
			t.Errorf("face %d: clicking 12-hour: %v", face, err)
			continue
		}
		panel.tt.Frame()
		tt.Frame()
		if !d.hour12 || !w.hour12 {
			t.Errorf("face %d: 12-hour draft=%v desktop=%v, want both true immediately", face, d.hour12, w.hour12)
		}
		if len(saved) != 1 || !saved[0].Hour12 || refreshed == 0 {
			t.Errorf("face %d: after 12-hour saved=%+v refreshed=%d, want immediate", face, saved, refreshed)
		}
		if bytes.Equal(before, tt.Image().Pix) {
			t.Errorf("face %d: turning on 12-hour time did not change rendering immediately", face)
		}
		if err := panel.tt.Click("24-hour"); err != nil {
			t.Errorf("face %d: clicking 24-hour: %v", face, err)
			continue
		}
		panel.tt.Frame()
		tt.Frame()
		if d.hour12 || w.hour12 || len(saved) != 2 || saved[1].Hour12 {
			t.Errorf("face %d: 24-hour draft=%v desktop=%v saved=%+v, want immediate false", face, d.hour12, w.hour12, saved)
		}
	}
}

func TestToolbarStaysVisibleWhilePressingFace(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	tt.Press(160, 200)
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n < 1000 {
		t.Errorf("toolbar vanished while pressing the face (%d dark pixels)", n)
	}
	tt.Release(160, 200)
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n < 1000 {
		t.Errorf("toolbar vanished after clicking the face (%d dark pixels)", n)
	}
}

func TestToolbarPillHugsContentAndCenters(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var width320 int
	for _, size := range []int{320, 640} {
		w := &widget{pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(float32(size)/2, float32(size)*0.7)
		tt.Frame()
		img := tt.Image()
		minX, maxX := size, -1
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A > 220 && c.R < 90 && c.G < 90 && c.B < 90 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		if maxX < minX {
			t.Fatalf("size %d: no toolbar pill pixels found", size)
		}
		pillW := maxX - minX + 1
		if pillW >= size {
			t.Errorf("size %d: pill spans %d px, want narrower than the window", size, pillW)
		}
		leftGap, rightGap := minX, size-1-maxX
		if diff := leftGap - rightGap; diff < -2 || diff > 2 {
			t.Errorf("size %d: pill gaps left=%d right=%d, want centered", size, leftGap, rightGap)
		}
		if size == 320 {
			width320 = pillW
		} else if pillW != width320 {
			t.Errorf("pill width changed with window size: 320=%d, 640=%d", width320, pillW)
		}
	}
}

func TestWindowRemovesSystemBorder(t *testing.T) {
	opts := windowOptions(&widget{})
	if !opts.Frameless || !opts.Transparent || !opts.DisableResize || !opts.DisableShadow {
		t.Errorf("window options = Frameless %v Transparent %v DisableResize %v DisableShadow %v, want frameless transparent resizeless shadowless", opts.Frameless, opts.Transparent, opts.DisableResize, opts.DisableShadow)
	}
}

func snapshotRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func rectPixelsEqual(a, b image.Image, r ui.Rect) bool {
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pixelAt(a, x, y) != pixelAt(b, x, y) {
				return false
			}
		}
	}
	return true
}

func relativeCropEqual(a image.Image, ra ui.Rect, b image.Image, rb ui.Rect, w int) bool {
	ax, ay := int(math.Round(float64(ra.X))), int(math.Round(float64(ra.Y)))
	bx, by := int(math.Round(float64(rb.X))), int(math.Round(float64(rb.Y)))
	h := int(math.Round(float64(ra.H)))
	if hb := int(math.Round(float64(rb.H))); hb < h {
		h = hb
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if pixelAt(a, ax+x, ay+y) != pixelAt(b, bx+x, by+y) {
				return false
			}
		}
	}
	return true
}

func TestFaceTriggerIconStaysFixed(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	w := &widget{pinned: defaultPinned, face: faceClassic, now: func(time.Time) time.Time { return now }}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	faceRect, ok := tt.Find("Choose face")
	if !ok {
		t.Fatal("Choose face button not found")
	}
	classic := snapshotRGBA(tt.Image())
	for _, face := range []int{faceFlip, faceScript, faceHandwritten} {
		w.face = face
		tt.Frame()
		img := tt.Image()
		if !rectPixelsEqual(classic, img, faceRect) {
			t.Errorf("face %d: Choose face trigger pixels changed, want the fixed classic dial icon", face)
		}
		if rectPixelsEqual(classic, img, ui.Rect{X: 0, Y: toolbarHeight, W: testSize, H: testSize - toolbarHeight}) {
			t.Errorf("face %d: face rendering below the toolbar did not change", face)
		}
	}
	w.face = faceClassic
	menu := dropdownPanelTester(t, w, dropdownFace, now)
	flipRow, okFlip := menu.Find("Flip clock")
	handRow, okHand := menu.Find("Handwritten face")
	scriptRow, okScript := menu.Find("Handwritten text")
	if !okFlip || !okHand || !okScript {
		t.Fatalf("face menu rows missing: flip=%v handwritten=%v script=%v", okFlip, okHand, okScript)
	}
	if relativeCropEqual(menu.Image(), flipRow, menu.Image(), handRow, 26) {
		t.Error("face menu flip and handwritten rows show identical icons")
	}
	if relativeCropEqual(menu.Image(), handRow, menu.Image(), scriptRow, 26) {
		t.Error("face menu handwritten and script rows show identical icons")
	}
}

func TestThemeToggleChangesFaceAndSaves(t *testing.T) {
	var saved []prefs
	refreshed := 0
	w := &widget{
		pinned:   defaultPinned,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshed++ },
	}
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	light := append([]byte(nil), tt.Image().Pix...)
	panel := newSettingsTester(t, w, now)
	panel.switchTab("General")
	d := panel.s.w
	click := func(label string) {
		t.Helper()
		if err := panel.tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		panel.tt.Frame()
		tt.Frame()
	}
	click("Dark")
	if d.theme != "dark" || w.theme != "dark" || !w.isDark() {
		t.Fatalf("after Dark: draft=%q desktop=%q, want immediate dark", d.theme, w.theme)
	}
	if len(saved) != 1 || saved[0].Theme != "dark" || refreshed == 0 {
		t.Fatalf("after Dark: saved=%+v refreshed=%d, want immediate save and refresh", saved, refreshed)
	}
	if bytes.Equal(light, tt.Image().Pix) {
		t.Error("dark face renders identical pixels to light face")
	}
	click("System")
	if d.theme != "" || w.theme != "" || w.isDark() {
		t.Fatalf("after System: draft=%q desktop=%q isDark=%v, want immediate system light", d.theme, w.theme, w.isDark())
	}
	if len(saved) != 2 || saved[1].Theme != "" {
		t.Fatalf("after System: saved=%+v, want second record with no theme override", saved)
	}
	if !bytes.Equal(light, tt.Image().Pix) {
		t.Error("returning to system light did not restore the light face pixels")
	}
	click("Light")
	if d.theme != "light" || w.theme != "light" || w.isDark() {
		t.Fatalf("after Light: draft=%q desktop=%q isDark=%v, want immediate light", d.theme, w.theme, w.isDark())
	}
	if len(saved) != 3 || saved[2].Theme != "light" {
		t.Fatalf("after Light: saved=%+v, want third record with light", saved)
	}
}

func TestPinToggle(t *testing.T) {
	pinCalls := make(chan bool, 2)
	w := &widget{pinned: defaultPinned, pin: func(v bool) { pinCalls <- v }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()

	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
	expectPin := func(step string, want bool) {
		t.Helper()
		select {
		case got := <-pinCalls:
			if got != want {
				t.Fatalf("%s: pin callback got %v, want %v", step, got, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: pin callback was not called", step)
		}
		if len(pinCalls) != 0 {
			t.Fatalf("%s: extra pin callbacks queued", step)
		}
	}

	click("Unpin")
	expectPin("after unpinning", false)
	if _, ok := tt.Find("Pin on top"); !ok {
		t.Error("toolbar still shows Unpin after unpinning")
	}

	click("Pin on top")
	expectPin("after re-pinning", true)
	if _, ok := tt.Find("Unpin"); !ok {
		t.Error("toolbar still shows Pin on top after re-pinning")
	}
}

func TestPinTogglesStayOrdered(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	var order []bool
	w.pin = func(v bool) { order = append(order, v) }
	for i := range 64 {
		w.setPinned(i%2 == 1)
	}
	if len(order) != 64 {
		t.Fatalf("pin called %d times, want 64", len(order))
	}
	for i, v := range order {
		if want := i%2 == 1; v != want {
			t.Fatalf("pin call %d got %v, want %v; full order %v", i, v, want, order)
		}
	}
}

func TestWindowOpensWithRememberedPinState(t *testing.T) {
	if !windowOptions(&widget{pinned: defaultPinned}).AlwaysOnTop {
		t.Error("a pinned widget must open always-on-top")
	}
	if windowOptions(&widget{pinned: false}).AlwaysOnTop {
		t.Error("an unpinned widget must open without always-on-top")
	}
}

func TestCloseButtonCloses(t *testing.T) {
	closed := make(chan struct{}, 1)
	w := &widget{closeWin: func() { closed <- struct{}{} }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("clicking close: %v", err)
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Error("close button did not call closeWin")
	}
}

func TestShotWindowIgnoresPersistedState(t *testing.T) {
	live := windowOptions(&widget{})
	if live.StateKey != "main-v5" {
		t.Errorf("live window StateKey = %q, want main-v5", live.StateKey)
	}
	fixed := time.Date(2026, 6, 15, 15, 4, 45, 0, clock.Belgrade)
	shot := windowOptions(&widget{now: func(time.Time) time.Time { return fixed }})
	if shot.StateKey != "" {
		t.Errorf("shot window StateKey = %q, want empty so --shot neither reads nor writes window-state.json", shot.StateKey)
	}
	if shot.Width != testSize || shot.Height != testSize {
		t.Errorf("shot window size = %dx%d, want %dx%d", shot.Width, shot.Height, testSize, testSize)
	}
}

func TestWindowDefaultsToMinimumSize(t *testing.T) {
	if minSide != 130 {
		t.Errorf("minSide = %d, want 130", minSide)
	}
	if defaultSize != minSide {
		t.Errorf("defaultSize = %d, want minSide %d", defaultSize, minSide)
	}
	live := windowOptions(&widget{})
	if live.Width != 130 || live.Height != 130 || live.StateKey != "main-v5" {
		t.Errorf("live window = %dx%d StateKey %q, want 130x130 main-v5", live.Width, live.Height, live.StateKey)
	}
	fixed := time.Date(2026, 6, 15, 15, 4, 45, 0, clock.Belgrade)
	shot := windowOptions(&widget{now: func(time.Time) time.Time { return fixed }})
	if shot.Width != 320 || shot.Height != 320 || shot.StateKey != "" {
		t.Errorf("shot window = %dx%d StateKey %q, want 320x320 with empty StateKey", shot.Width, shot.Height, shot.StateKey)
	}
}

func TestCompactToolbarLayout(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	labels := []string{"Choose time zone", "Choose face", "Settings", "Unpin", "Close"}
	for _, size := range []int{130, 140, 159, 160, 200, 259, 260} {
		w := &widget{pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(float32(size)/2, float32(size)*0.7)
		tt.Frame()
		img := tt.Image()
		minX, maxX := size, -1
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A > 220 && c.R < 90 && c.G < 90 && c.B < 90 {
					minX = min(minX, x)
					maxX = max(maxX, x)
				}
			}
		}
		if maxX < minX {
			t.Fatalf("size %d: no toolbar pill pixels found", size)
		}
		pillW := maxX - minX + 1
		if pillW >= size {
			t.Errorf("size %d: pill spans %d px, want narrower than the window", size, pillW)
		}
		leftGap, rightGap := minX, size-1-maxX
		if diff := leftGap - rightGap; diff < -2 || diff > 2 {
			t.Errorf("size %d: pill gaps left=%d right=%d, want centered", size, leftGap, rightGap)
		}
		top := toolbarHeightFor(float32(size))
		for _, label := range labels {
			r, ok := tt.Find(label)
			if !ok {
				t.Errorf("size %d: %q not found in toolbar", size, label)
				continue
			}
			if r.X < 0 || r.X+r.W > float32(size) || r.Y < 0 || r.Y+r.H > top {
				t.Errorf("size %d: %q spans x %.1f..%.1f y %.1f..%.1f, want inside 0..%d x 0..%.0f", size, label, r.X, r.X+r.W, r.Y, r.Y+r.H, size, top)
			}
		}
	}
}

func TestToolbarPillMorphsAcrossSizes(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	pillWidth := func(tt *ui.Tester, size int) int {
		img := tt.Image()
		minX, maxX := size, -1
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A > 220 && c.R < 90 && c.G < 90 && c.B < 90 {
					minX = min(minX, x)
					maxX = max(maxX, x)
				}
			}
		}
		if maxX < minX {
			return -1
		}
		return maxX - minX + 1
	}
	pillHeight := func(tt *ui.Tester, size int) int {
		img := tt.Image()
		minY, maxY := toolbarHeight, -1
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A > 220 && c.R < 90 && c.G < 90 && c.B < 90 {
					minY = min(minY, y)
					maxY = max(maxY, y)
				}
			}
		}
		if maxY < minY {
			return -1
		}
		return maxY - minY + 1
	}
	near := func(a, b, tol int) bool {
		d := a - b
		if d < 0 {
			d = -d
		}
		return d <= tol
	}
	var compactW, fullW, compactH, fullH int
	for _, probe := range []struct {
		size  int
		wantW *int
		wantH *int
	}{{130, &compactW, &compactH}, {320, &fullW, &fullH}} {
		w := &widget{pinned: defaultPinned}
		tt := ui.NewTesterWith(w.view, probe.size, probe.size, ui.TesterOptions{Now: now})
		tt.Move(float32(probe.size)/2, float32(probe.size)*0.7)
		tt.Frame()
		gotW := pillWidth(tt, probe.size)
		gotH := pillHeight(tt, probe.size)
		if gotW < 0 || gotH < 0 {
			t.Fatalf("size %d: no toolbar pill pixels found", probe.size)
		}
		*probe.wantW = gotW
		*probe.wantH = gotH
	}
	w := &widget{pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, 130, 130, ui.TesterOptions{Now: now})
	tt.Move(65, 91)
	tt.Frame()
	if got := pillWidth(tt, 130); got < 0 || !near(got, compactW, 3) {
		t.Fatalf("compact pill width %d, want within 3 of the compact control %d", got, compactW)
	}
	if got := pillHeight(tt, 130); got < 0 || !near(got, compactH, 2) {
		t.Fatalf("compact pill height %d, want within 2 of the compact control %d", got, compactH)
	}
	tt.SetSize(320, 320)
	tt.Frame()
	if got := pillWidth(tt, 320); got < 0 || !near(got, compactW, 4) {
		t.Fatalf("pill width %d on the first frame after growing, want still near the compact %d", got, compactW)
	}
	if got := pillHeight(tt, 320); got < 0 || !near(got, compactH, 2) {
		t.Fatalf("pill height %d on the first frame after growing, want still near the compact %d", got, compactH)
	}
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	mid := pillWidth(tt, 320)
	t.Logf("pill width after 120 ms: %d (compact %d, full %d)", mid, compactW, fullW)
	if mid < 0 || near(mid, compactW, 4) || near(mid, fullW, 4) {
		t.Fatalf("pill width %d after 120 ms, want it between the compact %d and the full %d", mid, compactW, fullW)
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if got := pillWidth(tt, 320); got < 0 || !near(got, fullW, 2) {
		t.Fatalf("settled pill width %d, want within 2 of the full control %d", got, fullW)
	}
	if got := pillHeight(tt, 320); got < 0 || !near(got, fullH, 2) {
		t.Fatalf("settled pill height %d, want within 2 of the full control %d", got, fullH)
	}
	tt.SetSize(130, 130)
	tt.Frame()
	if got := pillWidth(tt, 130); got < 0 || near(got, compactW, 6) {
		t.Fatalf("pill width %d on the first frame after shrinking, want it wider than the compact %d", got, compactW)
	}
	if got := pillHeight(tt, 130); got < 0 || !near(got, fullH, 2) {
		t.Fatalf("pill height %d on the first frame after shrinking, want still near the full %d", got, fullH)
	}
	tt.Advance(820 * time.Millisecond)
	tt.Frame()
	if got := pillWidth(tt, 130); got < 0 || !near(got, compactW, 2) {
		t.Fatalf("settled pill width %d, want within 2 of the compact control %d", got, compactW)
	}
	if got := pillHeight(tt, 130); got < 0 || !near(got, compactH, 2) {
		t.Fatalf("settled pill height %d, want within 2 of the compact control %d", got, compactH)
	}
}

func TestToolbarPillKeepsContentInsideWhileMorphing(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	pillSpan := func(tt *ui.Tester, size int) (int, int, bool) {
		img := tt.Image()
		minX, maxX := size, -1
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if c.A > 220 && c.R < 90 && c.G < 90 && c.B < 90 {
					minX = min(minX, x)
					maxX = max(maxX, x)
				}
			}
		}
		return minX, maxX, maxX >= minX
	}
	lightOutside := func(tt *ui.Tester, size, minX, maxX, slack int) (int, int) {
		img := tt.Image()
		total, outside := 0, 0
		for y := 0; y < toolbarHeight; y++ {
			for x := 0; x < size; x++ {
				c := pixelAt(img, x, y)
				if int(c.R)+int(c.G)+int(c.B) > 330 {
					total++
					if x < minX-slack || x > maxX+slack {
						outside++
					}
				}
			}
		}
		return total, outside
	}
	near := func(a, b, tol int) bool {
		d := a - b
		if d < 0 {
			d = -d
		}
		return d <= tol
	}
	w := &widget{pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, 130, 130, ui.TesterOptions{Now: now})
	tt.Move(65, 91)
	tt.Frame()
	cMin, cMax, ok := pillSpan(tt, 130)
	if !ok {
		t.Fatalf("no toolbar pill pixels at the compact size")
	}
	compactW := cMax - cMin + 1
	w = &widget{pinned: defaultPinned}
	ttFull := ui.NewTesterWith(w.view, 320, 320, ui.TesterOptions{Now: now})
	ttFull.Move(160, 224)
	ttFull.Frame()
	fMin, fMax, ok := pillSpan(ttFull, 320)
	if !ok {
		t.Fatalf("no toolbar pill pixels at the full size")
	}
	fullW := fMax - fMin + 1
	w = &widget{pinned: defaultPinned}
	tt = ui.NewTesterWith(w.view, 130, 130, ui.TesterOptions{Now: now})
	tt.Move(65, 91)
	tt.Frame()
	tt.SetSize(320, 320)
	tt.Frame()
	minX, maxX, ok := pillSpan(tt, 320)
	if !ok {
		t.Fatalf("no toolbar pill pixels on the first frame after growing")
	}
	if got := maxX - minX + 1; !near(got, compactW, 4) {
		t.Fatalf("pill width %d on the first frame after growing, want near the compact %d so the morph is mid-flight (full is %d)", got, compactW, fullW)
	}
	if _, n := lightOutside(tt, 320, minX, maxX, 2); n > 0 {
		t.Fatalf("%d light content pixels outside the capsule span [%d, %d]+2 on the first frame after growing", n, minX, maxX)
	}
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	minX, maxX, ok = pillSpan(tt, 320)
	if !ok {
		t.Fatalf("no toolbar pill pixels 120 ms into the morph")
	}
	total, n := lightOutside(tt, 320, minX, maxX, 0)
	if n > 0 {
		t.Fatalf("%d light content pixels outside the capsule span [%d, %d] 120 ms into the morph", n, minX, maxX)
	}
	if total == 0 {
		t.Logf("no light content pixels at all in the band 120 ms into the morph, so the fade check is vacuous")
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	minX, maxX, ok = pillSpan(tt, 320)
	if !ok {
		t.Fatalf("no toolbar pill pixels once the grow settled")
	}
	if got := maxX - minX + 1; !near(got, fullW, 2) {
		t.Fatalf("settled pill width %d after growing, want within 2 of the full %d", got, fullW)
	}
	tt.SetSize(130, 130)
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	minX, maxX, ok = pillSpan(tt, 130)
	if !ok {
		t.Fatalf("no toolbar pill pixels 120 ms into the shrink")
	}
	if total, n := lightOutside(tt, 130, minX, maxX, 0); n > 0 || total > 0 {
		t.Fatalf("shrink 120 ms in: %d sharp content pixels in the band (%d outside the capsule span [%d, %d]), want the content faded to a ghost like the grow", total, n, minX, maxX)
	}
}

func TestCompactFaceBelowToolbar(t *testing.T) {
	const size = 130
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, hour12: true}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	band := w.devFaceBand()
	faceRect := ui.Rect{X: 0, Y: toolbarHeightFor(float32(size)), W: float32(size), H: float32(size) - band - toolbarHeightFor(float32(size))}
	faceCX, faceCY, faceR, _ := faceMetrics(faceRect)
	expMinX, expMaxX := int(math.Round(float64(faceCX-faceR))), int(math.Round(float64(faceCX+faceR)))
	expMinY, expMaxY := int(math.Round(float64(faceCY-faceR))), int(math.Round(float64(faceCY+faceR)))
	avail := size - int(band)
	bounds := func(img image.Image, yMin, yMax int) (minX, maxX, minY, maxY, n int) {
		zone := int(resizeZoneFor(size))
		minX, maxX, minY, maxY = size, -1, size, -1
		for y := yMin; y < yMax; y++ {
			for x := 0; x < size; x++ {
				if x >= size-zone && y >= size-zone {
					continue
				}
				if pixelAt(img, x, y).A > 200 {
					minX = min(minX, x)
					maxX = max(maxX, x)
					minY = min(minY, y)
					maxY = max(maxY, y)
					n++
				}
			}
		}
		return
	}
	near := func(got, want int) bool {
		d := got - want
		if d < 0 {
			d = -d
		}
		return d <= 3
	}
	minX, maxX, minY, maxY, n := bounds(tt.Image(), 0, avail)
	if n == 0 {
		t.Fatal("idle compact face rendered no opaque pixels")
	}
	if minY < toolbarHeight {
		t.Errorf("idle face top at y %d, want zero opaque pixels in the toolbar band rows 0..%d", minY, toolbarHeight)
	}
	if !near(minX, expMinX) || !near(maxX, expMaxX) || !near(minY, expMinY) || !near(maxY, expMaxY) {
		t.Errorf("idle face bounds x %d..%d y %d..%d, want the dial disc x %d..%d y %d..%d", minX, maxX, minY, maxY, expMinX, expMaxX, expMinY, expMaxY)
	}
	cx := float64(minX+maxX) / 2
	cy := float64(minY+maxY) / 2
	if math.Abs(cx-float64(faceCX)) > 2 || math.Abs(cy-float64(faceCY)) > 2 {
		t.Errorf("idle face center = (%.1f, %.1f), want near (%.1f, %.1f)", cx, cy, float64(faceCX), float64(faceCY))
	}

	tt.Move(65, 65)
	tt.Frame()
	top := toolbarHeightFor(size)
	for _, label := range []string{"Choose time zone", "Choose face", "Settings", "Unpin", "Close"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("hovered compact toolbar: %q not found", label)
			continue
		}
		if r.X < 0 || r.X+r.W > size || r.Y < 0 || r.Y+r.H > top {
			t.Errorf("hovered compact toolbar: %q spans x %.1f..%.1f y %.1f..%.1f, want inside 0..%d x 0..%.0f", label, r.X, r.X+r.W, r.Y, r.Y+r.H, size, top)
		}
	}
	minX, maxX, _, maxY, n = bounds(tt.Image(), toolbarHeight, avail)
	if n == 0 {
		t.Fatal("hovered compact face rendered no opaque pixels below the toolbar")
	}
	if !near(minX, expMinX) || !near(maxX, expMaxX) || !near(maxY, expMaxY) {
		t.Errorf("hovered face bounds x %d..%d maxY %d, want the dial still centered x %d..%d maxY %d", minX, maxX, maxY, expMinX, expMaxX, expMaxY)
	}
	if fx := float64(minX+maxX) / 2; math.Abs(fx-float64(faceCX)) > 2 {
		t.Errorf("hovered face center x = %.1f, want near %.1f", fx, float64(faceCX))
	}
}

func TestCompactToolbarMenus(t *testing.T) {
	const size = 130
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	host := &fakeDropdownHost{}
	pinCalls := make(chan bool, 2)
	closed := make(chan struct{}, 1)
	settingsOpens := 0
	w := &widget{
		pinned:       defaultPinned,
		menuHost:     host,
		pin:          func(v bool) { pinCalls <- v },
		closeWin:     func() { closed <- struct{}{} },
		openSettings: func() { settingsOpens++ },
	}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(65, 65)
	tt.Frame()
	cases := []struct {
		label string
		kind  dropdownKind
	}{
		{"Choose time zone", dropdownPlace},
		{"Choose face", dropdownFace},
	}
	for i, tc := range cases {
		if _, ok := tt.Find(tc.label); !ok {
			t.Fatalf("%q not found at compact size", tc.label)
		}
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("clicking %q: %v", tc.label, err)
		}
		tt.Frame()
		if w.menu != tc.kind {
			t.Fatalf("%q click: menu = %d, want %d", tc.label, w.menu, tc.kind)
		}
		if len(host.opens) != i+1 {
			t.Fatalf("%q click: host opens = %d, want %d", tc.label, len(host.opens), i+1)
		}
		opened := host.opens[len(host.opens)-1]
		if opened.kind != tc.kind {
			t.Errorf("%q click: host open kind = %d, want %d", tc.label, opened.kind, tc.kind)
		}
		if opened.anchor.W <= 0 || opened.anchor.H <= 0 {
			t.Errorf("%q click: host open anchor = %+v, want nonzero", tc.label, opened.anchor)
		}
		if _, ok := tt.Find("Close"); !ok {
			t.Errorf("%q menu open: toolbar disappeared", tc.label)
		}
		if n := countDarkInStrip(tt.Image()); n < 500 {
			t.Errorf("%q menu open: toolbar strip has %d dark pixels, want visible pill", tc.label, n)
		}
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("closing %q: %v", tc.label, err)
		}
		tt.Frame()
		if w.menu != dropdownNone {
			t.Fatalf("%q second click: menu = %d, want none", tc.label, w.menu)
		}
	}
	if _, ok := tt.Find("Settings"); !ok {
		t.Fatal("Settings button not found at compact size")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("clicking Settings: %v", err)
	}
	tt.Frame()
	if settingsOpens != 1 {
		t.Fatalf("Settings click calls = %d, want 1", settingsOpens)
	}
	if w.menu != dropdownNone {
		t.Fatalf("Settings click opened dropdown menu %d, want none", w.menu)
	}
	if _, ok := tt.Find("Unpin"); !ok {
		t.Fatal("Unpin button not found at compact size")
	}
	if err := tt.Click("Unpin"); err != nil {
		t.Fatalf("clicking Unpin: %v", err)
	}
	tt.Frame()
	select {
	case v := <-pinCalls:
		if v {
			t.Fatalf("pin callback got %v, want false", v)
		}
	case <-time.After(time.Second):
		t.Fatal("pin callback was not called")
	}
	if _, ok := tt.Find("Pin on top"); !ok {
		t.Error("toolbar did not relabel pin action to Pin on top")
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("clicking Close: %v", err)
	}
	tt.Frame()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Error("Close button did not call closeWin at compact size")
	}
}

func TestCompactResizeHandle(t *testing.T) {
	const size = 130
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var sizes []int
	w := &widget{resize: func(s int) { sizes = append(sizes, s) }}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	countCorner := func(img image.Image) int {
		n := 0
		for y := size - 32; y < size; y++ {
			for x := size - 32; x < size; x++ {
				if pixelAt(img, x, y).A > 0 {
					n++
				}
			}
		}
		return n
	}
	idleCorner := countCorner(tt.Image())
	tt.Move(65, 65)
	tt.Frame()
	hoverCorner := countCorner(tt.Image())
	if hoverCorner <= idleCorner || hoverCorner < 40 {
		t.Errorf("hover corner has %d pixels vs idle %d, want visible resize handle", hoverCorner, idleCorner)
	}
	tt.Press(128, 128)
	tt.Frame()
	tt.Move(170, 170)
	tt.Frame()
	tt.Release(170, 170)
	tt.Frame()
	if len(sizes) != 1 || sizes[0] != 172 {
		t.Fatalf("outward drag recorded sizes %v, want [172]", sizes)
	}

	var inner []int
	w2 := &widget{resize: func(s int) { inner = append(inner, s) }}
	tt2 := ui.NewTesterWith(w2.view, 140, 140, ui.TesterOptions{Now: now})
	tt2.Frame()
	tt2.Move(70, 70)
	tt2.Frame()
	tt2.Press(138, 138)
	tt2.Frame()
	tt2.Move(20, 20)
	tt2.Frame()
	tt2.Release(20, 20)
	tt2.Frame()
	if len(inner) != 1 || inner[0] != minSide {
		t.Fatalf("inward compact drag recorded %v, want [%d]", inner, minSide)
	}

	var wheelSizes []int
	w3 := &widget{resize: func(s int) { wheelSizes = append(wheelSizes, s) }}
	tt3 := ui.NewTesterWith(w3.view, size, size, ui.TesterOptions{Now: now})
	tt3.Frame()
	tt3.Move(65, 65)
	tt3.Frame()
	tt3.Wheel(65, 65, 0, 99)
	tt3.Frame()
	if len(wheelSizes) != 0 {
		t.Errorf("wheel down at minimum requested %v, want no resize", wheelSizes)
	}
	tt3.Wheel(65, 65, 0, -99)
	tt3.Frame()
	if len(wheelSizes) != 1 || wheelSizes[0] <= size || wheelSizes[0] > maxSide {
		t.Errorf("wheel up at minimum requested %v, want one enlarged size", wheelSizes)
	}
}

func TestCompactUpdateBadge(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		size  int
		lang  Lang
		label string
	}{
		{name: "compact-english", size: 130, lang: langEN, label: "Update available: 0.3.0"},
		{name: "compact-chinese", size: 130, lang: langZH, label: "有可用更新：0.3.0"},
		{name: "full-english", size: 320, lang: langEN, label: "Update available: 0.3.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			w := &widget{pinned: defaultPinned, lang: tc.lang, updateAvailable: "0.3.0", checkUpdate: func() { calls++ }}
			tt := ui.NewTesterWith(w.view, tc.size, tc.size, ui.TesterOptions{Now: now})
			tt.Frame()
			tt.Move(float32(tc.size)/2, float32(tc.size)*0.7)
			tt.Frame()
			btn, ok := tt.Find(tc.label)
			if !ok {
				t.Fatalf("update notice pill %q not found at size %d", tc.label, tc.size)
			}
			if btn.X < 0 || btn.Y < 0 || btn.X+btn.W > float32(tc.size) || btn.Y+btn.H > float32(tc.size) {
				t.Errorf("notice pill spans %.1f..%.1f x %.1f..%.1f, outside %dx%d window", btn.X, btn.X+btn.W, btn.Y, btn.Y+btn.H, tc.size, tc.size)
			}
			if btn.H > 30 || btn.W > float32(tc.size) {
				t.Errorf("notice pill size %.1fx%.1f, want inside the window and compact height", btn.W, btn.H)
			}
			if red := countRedInRect(tt.Image(), btn); red == 0 {
				t.Error("update notice pill has no visible red dot")
			}
			img := tt.Image()
			light := 0
			for y := int(btn.Y) + 4; y < int(btn.Y+btn.H)-4; y++ {
				for x := int(btn.X) + 20; x < int(btn.X+btn.W)-4; x++ {
					c := pixelAt(img, x, y)
					if c.A > 200 && c.R > 170 && c.G > 170 && c.B > 170 {
						light++
					}
				}
			}
			if light < 10 {
				t.Errorf("notice pill label ink pixels = %d, want visible label text", light)
			}
			settings, ok := tt.Find(tc.lang.tr("settings_title"))
			if !ok {
				t.Fatal("Settings control not found in toolbar")
			}
			if red := countRedInRect(tt.Image(), settings); red != 0 {
				t.Errorf("settings control has %d red pixels, want no red update badge", red)
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("clicking update notice pill: %v", err)
			}
			tt.Frame()
			if calls != 1 {
				t.Errorf("update notice click calls = %d, want 1", calls)
			}
		})
	}
}

func TestCompactPinButtonShowsState(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	render := func(pinned bool) (*image.RGBA, ui.Rect) {
		w := &widget{pinned: pinned}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(160, 200)
		tt.Frame()
		label := "Pin on top"
		if pinned {
			label = "Unpin"
		}
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("pin button %q not found at 320", label)
		}
		return tt.Image(), r
	}
	pinned, rect := render(true)
	unpinned, unpinnedRect := render(false)
	if rect != unpinnedRect {
		t.Fatalf("pin button moved between states: %+v vs %+v", rect, unpinnedRect)
	}
	changed := false
	for y := int(rect.Y); y < int(rect.Y+rect.H) && !changed; y++ {
		for x := int(rect.X); x < int(rect.X+rect.W); x++ {
			if pixelAt(pinned, x, y) != pixelAt(unpinned, x, y) {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Error("pin button renders identically pinned and unpinned at 320; the compact label is elided")
	}
}
