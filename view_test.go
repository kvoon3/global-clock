package main

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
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
	return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
}

func sampleRay(img image.Image, scale, angle, radius float64, half int, pred func(color.RGBA) bool) int {
	cx, cy := faceCenter()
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
	w := &widget{}
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	img := tt.Image()

	cx, cy := faceCenter()
	if c := pixelAt(img, cx, cy); !isDark(c) {
		t.Errorf("center pixel = %v, want the dark hub", c)
	}

	hour := deg((10 + 8.0/60 + 42.0/3600) * 30)
	minute := deg((8 + 42.0/60) * 6)
	second := deg(42 * 6)
	assertRay(t, img, "hour hand", 1, hour, hourR, 2, 8, isDark)
	assertRay(t, img, "minute hand", 1, minute, minuteR, 2, 6, isDark)
	assertRay(t, img, "second hand", 1, second, secondR, 3, 3, isRed)

	if n := sampleRay(img, 1, deg(180), bareR, 2, isCream); n < 20 {
		t.Errorf("bare face sample has %d cream pixels of 25", n)
	}
}

func TestViewTicksEverySecond(t *testing.T) {
	w := &widget{}
	start := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	assertRay(t, tt.Image(), "second at :42", 1, deg(252), secondR, 3, 3, isRed)

	tt.Advance(time.Second)
	img := tt.Image()
	assertRay(t, img, "second at :43", 1, deg(258), secondR, 3, 3, isRed)
	if n := sampleRay(img, 1, deg(252), secondR, 3, isRed); n != 0 {
		t.Errorf("second hand still red at :42's position (%d pixels) after a second", n)
	}
}

func TestViewMinuteRollover(t *testing.T) {
	w := &widget{}
	start := time.Date(2026, 6, 15, 10, 59, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	assertRay(t, tt.Image(), "minute before rollover", 1, deg(354), minuteR, 2, 6, isDark)

	tt.Advance(time.Minute)
	img := tt.Image()
	assertRay(t, img, "minute at 11:00", 1, 0, minuteR, 2, 6, isDark)
	if n := sampleRay(img, 1, deg(354), minuteR, 2, isDark); n != 0 {
		t.Errorf("minute hand still at :59's position (%d pixels) at 11:00", n)
	}
	assertRay(t, img, "hour at 11:00", 1, deg(330), hourR, 2, 8, isDark)
}

func TestViewHourHandFollowsMinutes(t *testing.T) {
	render := func(now time.Time) *image.RGBA {
		w := &widget{}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		return tt.Image()
	}
	ten := render(time.Date(2026, 6, 15, 10, 0, 0, 0, clock.Belgrade))
	twelve := render(time.Date(2026, 6, 15, 10, 12, 0, 0, clock.Belgrade))
	assertRay(t, ten, "hour at 10:00", 1, deg(300), hourR, 2, 8, isDark)
	assertRay(t, twelve, "hour at 10:12", 1, deg(306), hourR, 2, 8, isDark)
	if n := sampleRay(twelve, 1, deg(300), hourR, 1, isDark); n != 0 {
		t.Errorf("hour hand still at 10:00's position at 10:12 (%d pixels)", n)
	}
}

func TestArmsNextSecondOnRebuild(t *testing.T) {
	w := &widget{}
	start := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()

	// A rebuild between boundaries must keep the timer armed. MyGo's
	// armTimer clears the host timer on any build that schedules none,
	// so skipping the re-arm would freeze the clock at :42.
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the view asks for a frame after settling at :42.5")
	}
	tt.Advance(500 * time.Millisecond)
	if got, want := tt.Now(), start.Add(time.Second); !got.Equal(want) {
		t.Fatalf("tester is at %v, want %v", got, want)
	}
	assertRay(t, tt.Image(), "second reached :43", 1, deg(258), secondR, 3, 3, isRed)
	if n := sampleRay(tt.Image(), 1, deg(252), secondR, 3, isRed); n != 0 {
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
	assertRay(t, tt.Image(), "second stays at :43", 1, deg(258), secondR, 3, 3, isRed)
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
	w := &widget{}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	assertRay(t, tt.Image(), "Belgrade hour at 14:00", 1, deg(60), hourR, 2, 6, isDark)

	tt.Move(160, 200)
	tt.Frame()
	if err := tt.Click("Shenzhen"); err != nil {
		t.Fatalf("clicking Shenzhen: %v", err)
	}
	tt.Frame()
	if w.zone != 2 {
		t.Fatalf("zone = %d, want 2 (Shenzhen)", w.zone)
	}
	assertRay(t, tt.Image(), "Shenzhen hour at 20:00", 1, deg(240), hourR, 2, 6, isDark)
	if n := sampleRay(tt.Image(), 1, deg(60), hourR, 2, isDark); n > 4 {
		t.Errorf("hour hand still at Belgrade's 14:00 position (%d dark pixels)", n)
	}
}

func TestZoomStepsAndClamps(t *testing.T) {
	var sizes []int
	w := &widget{resize: func(s int) { sizes = append(sizes, s) }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()

	// A disabled button either errors or no-ops, so its click is asserted
	// through the recorder, not through the click error.
	click := func(label string) {
		t.Helper()
		_ = tt.Click(label)
		tt.Frame()
	}

	click("−")
	if len(sizes) != 0 {
		t.Fatalf("at zoom 0, − recorded %v, want nothing", sizes)
	}

	click("+")
	if len(sizes) != 1 || sizes[0] != 400 {
		t.Fatalf("after one +, sizes = %v, want [400]", sizes)
	}
	for i := 0; i < 4; i++ {
		click("+")
	}
	if last := sizes[len(sizes)-1]; last != 640 {
		t.Fatalf("after five +, last size = %d, want clamped 640 (sizes %v)", last, sizes)
	}
	for i := 0; i < 6; i++ {
		click("−")
	}
	if last := sizes[len(sizes)-1]; last != 320 {
		t.Fatalf("after zooming out past the start, last size = %d, want clamped 320 (sizes %v)", last, sizes)
	}
}

func TestCompactToolbarFitsInsideWindow(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()

	for _, label := range []string{"−", "+", "📍", "✕", "Belgrade", "Huizhou", "Shenzhen"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("%q not found in the compact toolbar", label)
			continue
		}
		if r.X < 0 || r.X+r.W > testSize {
			t.Errorf("%q spans %.1f..%.1f, want inside 0..%d", label, r.X, r.X+r.W, testSize)
		}
	}
}

func TestAnchoredLeftKeepsTopCenter(t *testing.T) {
	cases := []struct {
		oldX, oldW, newW, want int
	}{
		{100, 320, 460, 30},
		{100, 460, 320, 170},
		{100, 320, 320, 100},
	}
	for _, tc := range cases {
		if got := anchoredLeft(tc.oldX, tc.oldW, tc.newW); got != tc.want {
			t.Errorf("anchoredLeft(%d, %d, %d) = %d, want %d", tc.oldX, tc.oldW, tc.newW, got, tc.want)
		}
	}
}

func TestPinToggle(t *testing.T) {
	var calls []bool
	w := &widget{pinned: defaultPinned, pin: func(v bool) { calls = append(calls, v) }}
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

	click("📍")
	if len(calls) != 1 || calls[0] != false {
		t.Fatalf("after unpinning, pin calls = %v, want [false]", calls)
	}
	if _, ok := tt.Find("📌"); !ok {
		t.Error("toolbar still shows 📍 after unpinning")
	}

	click("📌")
	if len(calls) != 2 || calls[1] != true {
		t.Fatalf("after re-pinning, pin calls = %v, want [false true]", calls)
	}
	if _, ok := tt.Find("📍"); !ok {
		t.Error("toolbar still shows 📌 after re-pinning")
	}
}

func TestCloseButtonCloses(t *testing.T) {
	closed := false
	w := &widget{closeWin: func() { closed = true }}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	if err := tt.Click("✕"); err != nil {
		t.Fatalf("clicking close: %v", err)
	}
	if !closed {
		t.Error("close button did not call closeWin")
	}
}
