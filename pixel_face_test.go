package main

import (
	"bytes"
	"global-clock/clock"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func pixelTestHours() []pixelHour {
	hours := make([]pixelHour, 24)
	for i := range hours {
		hours[i] = pixelHour{Temp: float64(i), Condition: pixelClear, Intensity: 1, IntensitySet: true}
	}
	hours[14] = pixelHour{Temp: 20, Condition: pixelRain, Intensity: 0.5, IntensitySet: true}
	hours[15] = pixelHour{Temp: 21, Condition: pixelRain, Intensity: 0.9, IntensitySet: true}
	hours[3] = pixelHour{Temp: 2, Condition: pixelSnow, Intensity: 0.8, IntensitySet: true}
	hours[4] = pixelHour{Temp: 3, Condition: pixelSnow, Intensity: 0.8, IntensitySet: true}
	return hours
}

func TestPixelFaceRegistration(t *testing.T) {
	idx, ok := faceByName("pixel")
	if !ok || idx != facePixel {
		t.Fatalf("faceByName(pixel) = %d, %v; want %d, true", idx, ok, facePixel)
	}
	if facePixel != faceCount-1 {
		t.Errorf("facePixel = %d, want last face index %d", facePixel, faceCount-1)
	}
	if faceSupportsBackground(facePixel) {
		t.Error("pixel face should not support wallpaper backgrounds")
	}
	if faceUsesHandFont(facePixel) {
		t.Error("pixel face should not use the handwriting font")
	}
	if got := langEN.faceLabel(facePixel); got != "Pixel Weather" {
		t.Errorf("EN pixel label = %q", got)
	}
	if got := langZH.faceLabel(facePixel); got != "像素天气" {
		t.Errorf("ZH pixel label = %q", got)
	}
}

func TestPixelFromWeatherCode(t *testing.T) {
	cases := []struct {
		code int
		cond pixelCondition
	}{
		{0, pixelClear},
		{1, pixelClear},
		{2, pixelPartlyCloud},
		{3, pixelCloudy},
		{45, pixelFog},
		{48, pixelFog},
		{51, pixelRain},
		{63, pixelRain},
		{65, pixelRain},
		{80, pixelRain},
		{82, pixelRain},
		{71, pixelSnow},
		{73, pixelSnow},
		{85, pixelSnow},
		{86, pixelSnow},
		{95, pixelStorm},
		{96, pixelStorm},
		{99, pixelStorm},
	}
	for _, c := range cases {
		cond, _ := pixelFromWeatherCode(c.code)
		if cond != c.cond {
			t.Errorf("code %d = %q, want %q", c.code, cond, c.cond)
		}
	}
	if _, inten := pixelFromWeatherCode(51); inten != 0.2 {
		t.Errorf("drizzle intensity = %v, want 0.2", inten)
	}
	if _, inten := pixelFromWeatherCode(95); inten != 0.8 {
		t.Errorf("thunderstorm intensity = %v, want 0.8", inten)
	}
}

func TestPixelDayWarpAndLevels(t *testing.T) {
	day := createPixelDay(pixelTestHours(), "6:12", "19:48", false)
	if day.last != 23 || day.bars != 24 {
		t.Fatalf("last/bars = %d/%d, want 23/24", day.last, day.bars)
	}
	if got := day.solar(day.sunrise); math.Abs(got-6) > 0.01 {
		t.Errorf("solar(sunrise) = %v, want 6", got)
	}
	if got := day.solar(day.sunset); math.Abs(got-pixelSunsetCanon) > 0.01 {
		t.Errorf("solar(sunset) = %v, want %v", got, pixelSunsetCanon)
	}
	if got := day.tempAt(14.5); math.Abs(got-20.5) > 0.01 {
		t.Errorf("tempAt(14.5) = %v, want 20.5", got)
	}
	lv := day.levelsAt(14)
	if lv.Rain != 0.5 || lv.Bolt != 0 {
		t.Errorf("levelsAt(14) = %+v, want rain 0.5 bolt 0", lv)
	}
	if got := day.settledAt(4); got <= 0 {
		t.Errorf("settledAt(4) after snow = %v, want > 0", got)
	}
	if got := day.settledAt(1); got != 0 {
		t.Errorf("settledAt(1) = %v, want 0", got)
	}
	if pixelParseTime("2026-12-24T06:58", 0) != 6+58.0/60 {
		t.Errorf("ISO parse = %v", pixelParseTime("2026-12-24T06:58", 0))
	}
	if pixelParseTime("bad", 7) != 7 {
		t.Errorf("fallback parse = %v, want 7", pixelParseTime("bad", 7))
	}
	P := pixelPaletteAt(day, 0)
	if P.wave != 0 {
		t.Errorf("palette wave at 0 = %v, want 0", P.wave)
	}
	if len(P.mix) != 5 || len(P.a) != 6 {
		t.Errorf("palette sizes mix=%d a=%d, want 5/6", len(P.mix), len(P.a))
	}
}

func TestPixelSceneDeterministic(t *testing.T) {
	day := createPixelDay(pixelTestHours(), "6:12", "19:48", false)
	render := func() []uint8 {
		sc := newPixelScene()
		P := pixelPaletteAt(day, 14.25)
		sc.render(day, P, pixelSceneState{Hour: 14.25, T: 3.5, RainT: 3.5})
		out := make([]uint8, len(sc.idx))
		copy(out, sc.idx)
		return out
	}
	a := render()
	b := render()
	if !bytes.Equal(a, b) {
		t.Error("scene render is not deterministic")
	}
	seen := map[uint8]bool{}
	for _, v := range a {
		seen[v] = true
		if v > 3 {
			t.Fatalf("ink value %d out of range", v)
		}
	}
	if len(seen) < 4 {
		t.Errorf("scene uses %d inks, want all 4: %v", len(seen), seen)
	}
}

func TestPixelTemperatureDrawing(t *testing.T) {
	for _, v := range []float64{-12.5, 0, 7.4, 105} {
		idx := make([]uint8, pxCW*pxCH)
		drawPixelTemperature(idx, v)
		n := 0
		for _, p := range idx {
			if p != 0 {
				n++
			}
		}
		if n == 0 {
			t.Errorf("temperature %v drew nothing", v)
		}
	}
}

func TestPixelParseWeather(t *testing.T) {
	data := []byte(`{"hourly":{"temperature_2m":[1,2,3],"weather_code":[0,61,95]},"daily":{"sunrise":["2026-12-24T07:58"],"sunset":["2026-12-24T15:41"]}}`)
	day, err := parsePixelWeather(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if day.last != 2 {
		t.Fatalf("last = %d, want 2", day.last)
	}
	if day.hours[1].Condition != pixelRain || day.hours[2].Condition != pixelStorm {
		t.Errorf("conditions = %q/%q", day.hours[1].Condition, day.hours[2].Condition)
	}
	if math.Abs(day.sunrise-(7+58.0/60)) > 0.001 {
		t.Errorf("sunrise = %v", day.sunrise)
	}
}

func TestPixelStateOpensAtCurrentHour(t *testing.T) {
	st := newPixelFaceState()
	st.fixed = true
	now := time.Date(2026, 12, 24, 14, 30, 0, 0, clock.Shanghai)
	st.ensureDay(1, now)
	if st.mode != pxModeReady {
		t.Fatalf("mode = %d, want ready sample", st.mode)
	}
	if math.Abs(st.h-14.5) > 0.001 || math.Abs(st.target-14.5) > 0.001 {
		t.Errorf("h/target = %v/%v, want 14.5 (current hour)", st.h, st.target)
	}
	st.travel(99, pxAnimFling)
	if st.target != 23 {
		t.Errorf("fling target clamped = %v, want 23", st.target)
	}
	for i := 0; i < 240*3; i++ {
		st.stepSpring(1.0 / 240)
	}
	if st.anim != pxAnimRest || math.Abs(st.h-23) > 0.01 {
		t.Errorf("after spring anim=%d h=%v, want rest at 23", st.anim, st.h)
	}
}

func TestPixelPlacesHaveCoordinates(t *testing.T) {
	for _, p := range clock.Places {
		if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
			t.Errorf("place %s lat/lon out of range: %v/%v", p.ID, p.Lat, p.Lon)
		}
		if p.Lat == 0 && p.Lon == 0 {
			t.Errorf("place %s missing coordinates", p.ID)
		}
	}
}

func TestPixelStripScrubInput(t *testing.T) {
	w := &widget{face: facePixel, pinned: defaultPinned, zone: 1}
	now := time.Date(2026, 6, 15, 4, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, 320, 320, ui.TesterOptions{Now: now})
	tt.Frame()
	st := w.pixelState()
	if st.mode != pxModeReady {
		t.Fatalf("mode = %d, want ready sample in tester", st.mode)
	}
	if math.Abs(st.h-12) > 0.01 {
		t.Fatalf("open hour = %v, want current Shanghai hour 12", st.h)
	}
	card := st.cardRect
	if card.W <= 0 {
		t.Fatal("card rect not set by layer")
	}
	cell := card.W / float32(pxCW)
	atHour := func(h float64) (float32, float32) {
		return card.X + float32(pixelHourToCell(h))*cell, card.Y + card.H*0.88
	}
	x18, yStrip := atHour(18)
	tt.Press(x18, yStrip)
	tt.Frame()
	if st.anim != pxAnimDrag {
		t.Fatalf("anim after press = %d, want drag", st.anim)
	}
	if math.Abs(st.target-18) > 0.6 {
		t.Fatalf("drag target = %v, want near 18", st.target)
	}
	x6, _ := atHour(6)
	tt.Move(x6, yStrip)
	tt.Frame()
	if math.Abs(st.target-6) > 0.6 {
		t.Fatalf("drag target after move = %v, want near 6", st.target)
	}
	tt.Release(x6, yStrip)
	tt.Frame()
	if st.anim != pxAnimFling {
		t.Fatalf("anim after release = %d, want fling", st.anim)
	}
	if st.target != 6 {
		t.Fatalf("fling target = %v, want 6", st.target)
	}
	tt.Press(290, 300)
	tt.Frame()
	if !w.dragging {
		t.Error("press inside strip and resize zone should delegate to resize")
	}
	if st.anim == pxAnimDrag {
		t.Error("resize-zone press must not start a scrub drag")
	}
	tt.Release(290, 300)
	tt.Frame()
	st.anim = pxAnimRest
	tt.Press(card.X+card.W/2, card.Y+card.H*0.3)
	tt.Frame()
	if st.anim == pxAnimDrag || st.holding {
		t.Error("press on card body must not scrub (window drag region)")
	}
	tt.Release(card.X+card.W/2, card.Y+card.H*0.3)
	tt.Frame()
}

func TestPixelGroundFollowsPalette(t *testing.T) {
	noon := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	night := time.Date(2026, 6, 15, 0, 0, 0, 0, clock.Belgrade)
	dayImg := renderFace(t, facePixel, false, 320, noon).Image()
	nightImg := renderFace(t, facePixel, false, 320, night).Image()
	points := [][2]int{{4, 60}, {2, 42}, {4, 300}, {316, 60}, {160, 44}}
	diff := 0
	for _, pt := range points {
		dr, dg, db, da := dayImg.At(pt[0], pt[1]).RGBA()
		nr, ng, nb, na := nightImg.At(pt[0], pt[1]).RGBA()
		if da == 0 && na == 0 {
			continue
		}
		if dr != nr || dg != ng || db != nb {
			diff++
		}
	}
	if diff == 0 {
		t.Error("ground margin pixels identical between day and night renders, want palette shift")
	}
}

func TestPixelGroundHasNoSolidSpill(t *testing.T) {
	noon := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	night := time.Date(2026, 6, 15, 0, 0, 0, 0, clock.Belgrade)
	dayImg := renderFace(t, facePixel, false, 320, noon).Image()
	nightImg := renderFace(t, facePixel, false, 320, night).Image()
	for _, pt := range [][2]int{{2, 42}, {4, 60}, {316, 60}} {
		dr, dg, db, _ := dayImg.At(pt[0], pt[1]).RGBA()
		nr, ng, nb, _ := nightImg.At(pt[0], pt[1]).RGBA()
		if dr != nr || dg != ng || db != nb {
			t.Errorf("margin pixel %v changes with palette (%d,%d,%d vs %d,%d,%d), want transparent spill-free ground", pt, dr>>8, dg>>8, db>>8, nr>>8, ng>>8, nb>>8)
		}
	}
	dr, dg, db, _ := dayImg.At(160, 44).RGBA()
	nr, ng, nb, _ := nightImg.At(160, 44).RGBA()
	if dr == nr && dg == ng && db == nb {
		t.Error("card interior identical between day and night, want painted card")
	}
}

func TestPixelFaceRendersDayAndNight(t *testing.T) {
	noon := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	night := time.Date(2026, 6, 15, 0, 0, 0, 0, clock.Belgrade)
	dayImg := renderFace(t, facePixel, false, 320, noon).Image()
	nightImg := renderFace(t, facePixel, false, 320, night).Image()
	dayCenter := dayImg.At(160, 140)
	nightCenter := nightImg.At(160, 140)
	dr, dg, db, _ := dayCenter.RGBA()
	nr, ng, nb, _ := nightCenter.RGBA()
	if dr == nr && dg == ng && db == nb {
		t.Errorf("day and night centers identical (%v,%v,%v)", dr>>8, dg>>8, db>>8)
	}
	nonTransparent := 0
	for y := 0; y < 320; y += 8 {
		for x := 0; x < 320; x += 8 {
			_, _, _, a := dayImg.At(x, y).RGBA()
			if a > 0 {
				nonTransparent++
			}
		}
	}
	if nonTransparent < 100 {
		t.Errorf("pixel face drew too little: %d sample points opaque", nonTransparent)
	}
}

func TestPixelKeyboardScrub(t *testing.T) {
	w := &widget{face: facePixel, pinned: defaultPinned, zone: 1}
	now := time.Date(2026, 6, 15, 4, 0, 0, 0, time.UTC)
	tt := ui.NewTesterWith(w.view, 320, 320, ui.TesterOptions{Now: now})
	tt.Frame()
	st := w.pixelState()
	card := st.cardRect
	tt.Press(card.X+card.W/2, card.Y+card.H*0.88)
	tt.Frame()
	tt.Release(card.X+card.W/2, card.Y+card.H*0.88)
	tt.Frame()
	base := st.target
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if st.target != base+1 {
		t.Fatalf("target after Right = %v, want %v", st.target, base+1)
	}
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	if st.target != base-2 {
		t.Fatalf("target after PageDown = %v, want %v", st.target, base-2)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if st.target != 23 {
		t.Fatalf("target after End = %v, want 23", st.target)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if st.target != 0 {
		t.Fatalf("target after Home = %v, want 0", st.target)
	}
}

func TestPixelReducedMotionStill(t *testing.T) {
	st := newPixelFaceState()
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, clock.Shanghai)
	st.ensureDay(1, now)
	st.reduced = true
	st.travel(18, pxAnimFling)
	st.advance(now.Add(2 * time.Second))
	if st.h != 18 || st.anim != pxAnimRest {
		t.Fatalf("reduced advance h=%v anim=%d, want 18/rest", st.h, st.anim)
	}
	if st.press != 0 {
		t.Fatalf("reduced press = %v, want 0", st.press)
	}
	wantTemp := math.Round(st.day.tempAt(18))
	if st.temp != wantTemp {
		t.Fatalf("reduced temp = %v, want %v", st.temp, wantTemp)
	}
}

func TestPixelUnitChangeRefetches(t *testing.T) {
	st := newPixelFaceState()
	type call struct {
		zone int
		key  string
		f    bool
	}
	var calls []call
	st.fetch = func(zoneIdx int, key string, fahrenheit bool) {
		calls = append(calls, call{zoneIdx, key, fahrenheit})
	}
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, clock.Shanghai)
	st.ensureDay(1, now)
	if len(calls) != 1 || calls[0].f {
		t.Fatalf("first fetch calls = %+v, want one C fetch", calls)
	}
	st.unitF = true
	st.ensureDay(1, now)
	if len(calls) != 2 || !calls[1].f {
		t.Fatalf("unit switch calls = %+v, want second F fetch", calls)
	}
}

func TestPixelFrameThrottle(t *testing.T) {
	st := newPixelFaceState()
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, clock.Shanghai)
	st.ensureDay(1, now)
	st.tick(now)
	if !st.paintedHere {
		t.Fatal("first tick should paint")
	}
	st.tick(now)
	if st.paintedHere {
		t.Fatal("same-instant tick should not repaint")
	}
	if st.moving {
		t.Fatal("settled state should not report moving")
	}
	st.tick(now.Add(50 * time.Millisecond))
	if st.paintedHere {
		t.Fatal("tick before the 1/12s step boundary should not repaint")
	}
	st.tick(now.Add(100 * time.Millisecond))
	if !st.paintedHere {
		t.Fatal("tick after the step boundary should repaint")
	}
	d := st.nextWakeDelay(now.Add(100 * time.Millisecond))
	if d <= 0 || d > 84*time.Millisecond {
		t.Fatalf("dry wake delay = %v, want within (0,84ms]", d)
	}
	st.travel(20, pxAnimFling)
	st.tick(now.Add(110 * time.Millisecond))
	if !st.moving {
		t.Fatal("fling should report moving")
	}
	rain := newPixelFaceState()
	rainNow := time.Date(2026, 12, 24, 15, 0, 0, 0, clock.Shanghai)
	rain.ensureDay(1, rainNow)
	rain.tick(rainNow)
	rd := rain.nextWakeDelay(rainNow)
	if rd <= 0 || rd > 42*time.Millisecond {
		t.Fatalf("rain wake delay = %v, want within (0,42ms]", rd)
	}
}

func TestPixelReducedWakeFallsBack(t *testing.T) {
	st := newPixelFaceState()
	st.reduced = true
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, clock.Shanghai)
	st.ensureDay(1, now)
	st.travel(18, pxAnimFling)
	st.tick(now.Add(time.Second))
	if st.h != 18 {
		t.Fatalf("reduced h = %v, want snap to 18", st.h)
	}
	if st.moving {
		t.Fatal("reduced state should not report moving after snap")
	}
}
