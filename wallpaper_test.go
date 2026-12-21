package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func singleWallpaper(spec string) wallpaperConfig {
	return wallpaperConfig{Mode: wallpaperModeSingle, Spec: spec}
}

func TestNormalizeWallpaperPlacement(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"text", "text"},
		{" TEXT ", "text"},
		{"Texture", ""},
		{"diagonal", ""},
	}
	for _, tc := range cases {
		if got := normalizeWallpaperPlacement(tc.in); got != tc.want {
			t.Errorf("normalizeWallpaperPlacement(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := normalizeWallpaperConfig(wallpaperConfig{Mode: wallpaperModeSingle, Placement: "TeXt"}); got.Placement != wallpaperPlacementText {
		t.Errorf("normalizeWallpaperConfig placement = %q, want text", got.Placement)
	}
	if got := defaultWallpaperConfig(); got.Placement != "" {
		t.Errorf("default placement = %q, want empty cover", got.Placement)
	}
}

func brightnessSum(img image.Image) int {
	sum := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, ok := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if !ok {
				continue
			}
			sum += int(c.R) + int(c.G) + int(c.B)
		}
	}
	return sum
}

func TestDynamicWallpaperShadersRenderDistinctFrames(t *testing.T) {
	render := func(spec string, hour, elapsed float32) *image.RGBA {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				if !drawDynamicWallpaper(p, r, spec, hour, elapsed, 0) {
					t.Fatalf("drawDynamicWallpaper(%q) returned false", spec)
				}
			})
		}, 90, 50, ui.TesterOptions{})
		tt.Frame()
		return tt.Image()
	}
	aurora0 := render("live:aurora", 12, 0)
	aurora2 := render("live:aurora", 12, 2)
	stars := render("live:stars", 12, 0)
	water := render("live:water", 12, 0)
	if bytes.Equal(aurora0.Pix, aurora2.Pix) {
		t.Error("aurora frames at different Times are identical")
	}
	if bytes.Equal(aurora0.Pix, stars.Pix) || bytes.Equal(aurora0.Pix, water.Pix) || bytes.Equal(stars.Pix, water.Pix) {
		t.Error("live wallpaper presets render identical frames")
	}
	if c := pixelAt(aurora0, 45, 25); c.A != 255 {
		t.Errorf("aurora center alpha = %d, want opaque", c.A)
	}
	night := render(dayCycleSpec, 0, 0)
	dawn := render(dayCycleSpec, 6, 0)
	day := render(dayCycleSpec, 12, 0)
	dusk := render(dayCycleSpec, 18, 0)
	if bytes.Equal(night.Pix, day.Pix) || bytes.Equal(dawn.Pix, dusk.Pix) {
		t.Error("day cycle phases render identical frames")
	}
	if brightnessSum(day) <= brightnessSum(night) {
		t.Errorf("day frame brightness %d <= night %d, want brighter day sky", brightnessSum(day), brightnessSum(night))
	}
	if brightnessSum(dawn) == brightnessSum(dusk) {
		t.Error("dawn and dusk frames have identical brightness")
	}
}

func TestLiveWallpaperViewRendering(t *testing.T) {
	at := time.Date(2026, 6, 15, 12, 30, 0, 0, clock.Belgrade)
	fixed := func(time.Time) time.Time { return at }
	w := &widget{face: faceFlip, lang: langEN, pinned: defaultPinned, wallpaper: singleWallpaper("live:aurora"), now: fixed}
	img := renderWidgetImage(w, minSide, at)
	if c := pixelAt(img, 15, 15); c.A < 200 {
		t.Errorf("live wallpaper corner alpha = %d, want opaque background", c.A)
	}
	nightAt := time.Date(2026, 6, 15, 0, 30, 0, 0, clock.Belgrade)
	dayAt := time.Date(2026, 6, 15, 12, 30, 0, 0, clock.Belgrade)
	renderCycle := func(at time.Time) *image.RGBA {
		cw := &widget{face: faceFlip, lang: langEN, pinned: defaultPinned, wallpaper: singleWallpaper(dayCycleSpec), now: func(time.Time) time.Time { return at }}
		img, ok := renderWidgetImage(cw, 72, at).(*image.RGBA)
		if !ok {
			t.Fatal("day cycle render is not *image.RGBA")
		}
		return img
	}
	night := renderCycle(nightAt)
	day := renderCycle(dayAt)
	if c := pixelAt(night, 15, 15); c.A < 200 {
		t.Errorf("day cycle corner alpha = %d, want opaque", c.A)
	}
	if bytes.Equal(night.Pix, day.Pix) {
		t.Error("day cycle background did not change with local time")
	}
	if brightnessSum(day) <= brightnessSum(night) {
		t.Errorf("day-cycle day render brightness %d <= night %d", brightnessSum(day), brightnessSum(night))
	}
}

func TestRotationWallpaperConfigAndPersistence(t *testing.T) {
	dir := t.TempDir()
	customPath := writeTestPNG(t, dir, "custom.png", color.RGBA{R: 10, G: 20, B: 30, A: 255})
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() {},
	}
	if !w.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) failed")
	}
	w.setRotationMode(true)
	if w.wallpaper.Mode != wallpaperModeRotation || w.wallpaper.IntervalMinutes != defaultRotationMinutes || !reflect.DeepEqual(w.wallpaper.Pool, []string{"builtin:beach"}) {
		t.Fatalf("rotation enabled config = %+v", w.wallpaper)
	}
	if len(saved) == 0 || !reflect.DeepEqual(saved[len(saved)-1].Wallpapers[faceBackgroundFlip], w.wallpaper) {
		t.Errorf("rotation enable did not persist config: saved=%+v config=%+v", saved, w.wallpaper)
	}
	if !w.toggleRotationItem("live:aurora") {
		t.Fatal("toggleRotationItem(live:aurora) failed")
	}
	if !w.addRotationWallpaper(customPath) {
		t.Fatal("addRotationWallpaper(custom) failed")
	}
	if got := w.wallpaper.Pool; !reflect.DeepEqual(got, []string{"builtin:beach", "live:aurora", customPath}) {
		t.Errorf("rotation pool = %v", got)
	}
	if !w.toggleRotationItem("live:aurora") {
		t.Fatal("toggleRotationItem remove failed")
	}
	if got := w.wallpaper.Pool; !reflect.DeepEqual(got, []string{"builtin:beach", customPath}) {
		t.Errorf("pool after removing aurora = %v", got)
	}
	w.setRotationInterval(30)
	if w.wallpaper.IntervalMinutes != 30 {
		t.Errorf("interval = %d, want 30", w.wallpaper.IntervalMinutes)
	}
	w.setRotationInterval(7)
	if w.wallpaper.IntervalMinutes != defaultRotationMinutes {
		t.Errorf("invalid interval = %d, want default %d", w.wallpaper.IntervalMinutes, defaultRotationMinutes)
	}
	w.setRotationInterval(30)
	base := time.Unix(0, 0)
	cfg := w.wallpaper
	if got := resolveWallpaperSpec(cfg, base); got != "builtin:beach" {
		t.Errorf("bucket 0 = %q, want builtin:beach", got)
	}
	if got := resolveWallpaperSpec(cfg, base.Add(30*time.Minute)); got != customPath {
		t.Errorf("bucket 1 = %q, want %q", got, customPath)
	}
	if got := resolveWallpaperSpec(cfg, base.Add(60*time.Minute)); got != "builtin:beach" {
		t.Errorf("bucket 2 = %q, want builtin:beach", got)
	}
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].IntervalMinutes != 30 {
		t.Errorf("interval not persisted: %+v", saved)
	}
	prefsPath := filepath.Join(dir, "settings.json")
	if err := savePrefs(prefsPath, saved[len(saved)-1]); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(prefsPath).Wallpapers[faceBackgroundFlip]; !reflect.DeepEqual(got, w.wallpaper) {
		t.Errorf("persisted wallpaper roundtrip = %+v, want %+v", got, w.wallpaper)
	}
	if w.toggleRotationItem(customPath); w.wallpaper.Mode != wallpaperModeRotation || len(w.wallpaper.Pool) != 1 {
		t.Errorf("removing one item broke rotation: %+v", w.wallpaper)
	}
	if w.toggleRotationItem("builtin:beach"); w.wallpaper.Mode != wallpaperModeSingle {
		t.Errorf("removing last rotation item should fall back to single, got %+v", w.wallpaper)
	}
	w.setWallpaperSpec("live:aurora")
	w.setRotationMode(true)
	if w.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(w.wallpaper.Pool, []string{"live:aurora"}) {
		t.Errorf("rotation from live single = %+v", w.wallpaper)
	}
	w.setRotationMode(false)
	if w.wallpaper.Mode != wallpaperModeSingle || w.wallpaper.Spec != "live:aurora" || len(w.wallpaper.Pool) != 0 {
		t.Errorf("rotation off = %+v, want single live:aurora", w.wallpaper)
	}
	empty := &widget{pinned: defaultPinned, face: faceFlip, lang: langEN, saveLook: func(prefs) {}}
	empty.setRotationMode(true)
	if empty.wallpaper.Mode != wallpaperModeRotation || len(empty.wallpaper.Pool) != len(builtinBackgrounds) {
		t.Errorf("rotate with no selection pool = %+v, want all builtin photos", empty.wallpaper)
	}
	if empty.setWallpaperSpec("live:nope") {
		t.Error("setWallpaperSpec accepted invalid live spec")
	}
	if _, err := os.Stat(prefsPath); err != nil {
		t.Fatal(err)
	}
}

func TestLiveWallpaperPosterAssets(t *testing.T) {
	seen := map[*ui.Bitmap]bool{}
	for _, preset := range liveWallpaperPresets {
		bm := liveWallpaperPoster(preset.ID)
		if bm == nil {
			t.Errorf("live poster %q is nil", preset.ID)
			continue
		}
		if seen[bm] {
			t.Errorf("live poster %q shares bitmap with another preset", preset.ID)
		}
		seen[bm] = true
		w, h := bm.Size()
		if w < 100 || h < 100 {
			t.Errorf("live poster %q size = %dx%d", preset.ID, w, h)
		}
	}
	frames := []float32{0, 6, 12, 18}
	seen = map[*ui.Bitmap]bool{}
	for _, hour := range frames {
		bm := dayCyclePoster(hour)
		if bm == nil {
			t.Fatalf("day cycle poster hour %.0f is nil", hour)
		}
		if seen[bm] {
			t.Errorf("day cycle hour %.0f reuses another phase poster", hour)
		}
		seen[bm] = true
	}
	if liveWallpaperPoster("nope") != nil {
		t.Error("liveWallpaperPoster(nope) returned a bitmap")
	}
}

func TestRotationChooseImageAddsToPool(t *testing.T) {
	dir := t.TempDir()
	imgPath := writeTestPNG(t, dir, "extra.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	done := make(chan struct{})
	var saved []prefs
	w := &widget{
		pinned:    defaultPinned,
		face:      faceFlip,
		lang:      langEN,
		wallpaper: wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"builtin:beach"}, IntervalMinutes: 15},
		saveLook:  func(p prefs) { saved = append(saved, p) },
		refresh:   func() {},
		backgroundPicker: func(string, *mygo.Window) (string, error) {
			return imgPath, nil
		},
	}
	w.onMain = func(fn func()) {
		fn()
		close(done)
	}
	w.chooseBackground()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("rotation background choice did not post back")
	}
	if w.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(w.wallpaper.Pool, []string{"builtin:beach", imgPath}) {
		t.Errorf("rotation pool after choose = %+v, want beach and custom image", w.wallpaper)
	}
	if len(saved) != 1 || !reflect.DeepEqual(saved[0].Wallpapers[faceBackgroundFlip].Pool, w.wallpaper.Pool) {
		t.Errorf("chosen rotation image not saved: %+v", saved)
	}
	w.backgroundPicker = func(string, *mygo.Window) (string, error) {
		return filepath.Join(dir, "missing.png"), nil
	}
	done = make(chan struct{})
	w.onMain = func(fn func()) {
		fn()
		close(done)
	}
	w.chooseBackground()
	<-done
	if !w.backgroundErr || len(w.wallpaper.Pool) != 2 {
		t.Errorf("failed rotation choose: err=%v pool=%v", w.backgroundErr, w.wallpaper.Pool)
	}
}
