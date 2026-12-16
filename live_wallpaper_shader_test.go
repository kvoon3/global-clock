package main

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func renderLiveFrame(spec string, hour, elapsed float32, w, h int) *image.RGBA {
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			drawDynamicWallpaper(p, r, spec, hour, elapsed, 0)
		})
	}, w, h, ui.TesterOptions{})
	tt.Frame()
	return tt.Image()
}

func frameDiff(a, b *image.RGBA) (mean float64, changed float64) {
	if len(a.Pix) == 0 || len(a.Pix) != len(b.Pix) {
		return 255, 0
	}
	sum := 0
	changedPx := 0
	pixels := len(a.Pix) / 4
	for i := 0; i < len(a.Pix); i += 4 {
		worst := 0
		for j := 0; j < 3; j++ {
			d := int(a.Pix[i+j]) - int(b.Pix[i+j])
			if d < 0 {
				d = -d
			}
			sum += d
			if d > worst {
				worst = d
			}
		}
		if worst >= 5 {
			changedPx++
		}
	}
	return float64(sum) / float64(len(a.Pix)), float64(changedPx) / float64(pixels)
}

func frameSpread(img *image.RGBA) (minL, maxL, uniq int) {
	minL = 765
	seen := map[uint32]bool{}
	for i := 0; i < len(img.Pix); i += 4 {
		r, g, b := int(img.Pix[i]), int(img.Pix[i+1]), int(img.Pix[i+2])
		l := r + g + b
		if l < minL {
			minL = l
		}
		if l > maxL {
			maxL = l
		}
		seen[uint32(r)<<16|uint32(g)<<8|uint32(b)] = true
	}
	return minL, maxL, len(seen)
}

func TestLiveWallpaperShaderAnimationAndRichness(t *testing.T) {
	specs := []string{"live:aurora", "live:stars", "live:water", dayCycleSpec}
	for _, spec := range specs {
		f0 := renderLiveFrame(spec, 12, 0, 90, 50)
		f2 := renderLiveFrame(spec, 12, 2, 90, 50)
		if bytes.Equal(f0.Pix, f2.Pix) {
			t.Errorf("%s: frames at t=0 and t=2 are identical", spec)
			continue
		}
		mean, changed := frameDiff(f0, f2)
		minL, maxL, uniq := frameSpread(f0)
		t.Logf("%s: mean diff %.2f, changed %.2f, luminance %d..%d, colors %d", spec, mean, changed, minL, maxL, uniq)
		if mean < 1.0 {
			t.Errorf("%s: mean channel diff %.2f too small, wallpaper barely animates", spec, mean)
		}
		if changed < 0.10 {
			t.Errorf("%s: only %.1f%% of pixels changed notably over 2s", spec, changed*100)
		}
		if maxL-minL < 150 {
			t.Errorf("%s: luminance spread %d too flat for a layered scene", spec, maxL-minL)
		}
		if uniq < 250 {
			t.Errorf("%s: only %d unique colors, output looks flat", spec, uniq)
		}
		for _, pt := range []image.Point{{X: 45, Y: 25}, {X: 2, Y: 2}, {X: 87, Y: 47}} {
			if c := pixelAt(f0, pt.X, pt.Y); c.A != 255 {
				t.Errorf("%s: pixel (%d,%d) alpha = %d, want 255", spec, pt.X, pt.Y, c.A)
			}
		}
	}
}

func TestDayCyclePhaseProgression(t *testing.T) {
	night := renderLiveFrame(dayCycleSpec, 0, 0, 90, 50)
	dawn := renderLiveFrame(dayCycleSpec, 6, 0, 90, 50)
	day := renderLiveFrame(dayCycleSpec, 12, 0, 90, 50)
	dusk := renderLiveFrame(dayCycleSpec, 18, 0, 90, 50)
	bNight, bDawn, bDay, bDusk := brightnessSum(night), brightnessSum(dawn), brightnessSum(day), brightnessSum(dusk)
	t.Logf("brightness night=%d dawn=%d day=%d dusk=%d", bNight, bDawn, bDay, bDusk)
	if !(bDay > bDawn && bDay > bDusk && bDay > bNight) {
		t.Errorf("day frame not brightest: night=%d dawn=%d day=%d dusk=%d", bNight, bDawn, bDay, bDusk)
	}
	if !(bDawn > bNight && bDusk > bNight) {
		t.Errorf("twilight frames not brighter than night: dawn=%d dusk=%d night=%d", bDawn, bDusk, bNight)
	}
	if bytes.Equal(dawn.Pix, dusk.Pix) {
		t.Error("dawn and dusk render identically")
	}
	lateNight := renderLiveFrame(dayCycleSpec, 23.9, 0, 90, 50)
	earlyMorning := renderLiveFrame(dayCycleSpec, 0.1, 0, 90, 50)
	seamMean, _ := frameDiff(lateNight, earlyMorning)
	phaseMean, _ := frameDiff(night, day)
	t.Logf("midnight seam mean %.3f vs night/day mean %.3f", seamMean, phaseMean)
	if seamMean > 2.0 || seamMean > 0.25*phaseMean {
		t.Errorf("visible seam at midnight: seam mean %.3f (night/day %.3f)", seamMean, phaseMean)
	}
}

func TestLiveWallpaperShaderAspectRatios(t *testing.T) {
	specs := []string{"live:aurora", "live:stars", "live:water", dayCycleSpec}
	for _, spec := range specs {
		sq := renderLiveFrame(spec, 12, 0, 80, 80)
		if c := pixelAt(sq, 40, 40); c.A != 255 {
			t.Errorf("%s: square render center alpha = %d", spec, c.A)
		}
		if _, _, uniq := frameSpread(sq); uniq < 150 {
			t.Errorf("%s: square render has %d unique colors, looks blank", spec, uniq)
		}
	}
	for _, spec := range []string{"live:aurora", dayCycleSpec} {
		wide := renderLiveFrame(spec, 12, 0, 144, 56)
		if c := pixelAt(wide, 72, 28); c.A != 255 {
			t.Errorf("%s: wide render center alpha = %d", spec, c.A)
		}
		if _, _, uniq := frameSpread(wide); uniq < 150 {
			t.Errorf("%s: wide render has %d unique colors, looks blank", spec, uniq)
		}
	}
}

func TestLiveWallpaperPosterDimensions(t *testing.T) {
	for _, preset := range liveWallpaperPresets {
		bm := liveWallpaperPoster(preset.ID)
		if bm == nil {
			t.Fatalf("poster %q is nil", preset.ID)
		}
		w, h := bm.Size()
		if w != 360 || h != 200 {
			t.Errorf("poster %q size = %dx%d, want 360x200", preset.ID, w, h)
		}
	}
	for _, hour := range []float32{0, 6, 12, 18} {
		bm := dayCyclePoster(hour)
		if bm == nil {
			t.Fatalf("day cycle poster hour %.0f is nil", hour)
		}
		w, h := bm.Size()
		if w != 360 || h != 200 {
			t.Errorf("day cycle poster hour %.0f size = %dx%d, want 360x200", hour, w, h)
		}
	}
}
