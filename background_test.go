package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func writeTestPNG(t *testing.T, dir, name string, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func isBackgroundGreen(c color.RGBA) bool {
	return c.A > 200 && c.G > 150 && int(c.G)-int(c.R) > 40 && int(c.G)-int(c.B) > 40
}

func renderWidgetImage(w *widget, size int, now time.Time) image.Image {
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt.Image()
}

func renderBackgroundWidget(t *testing.T, w *widget, path string) {
	t.Helper()
	if !w.setBackgroundImage(path) {
		t.Fatalf("setBackgroundImage(%q) returned false", path)
	}
}

func TestBackgroundSetPersists(t *testing.T) {
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	var saved []prefs
	w := &widget{pinned: true, saveLook: func(p prefs) { saved = append(saved, p) }}
	if !w.setBackgroundImage("  " + path + "  ") {
		t.Fatal("setBackgroundImage returned false for a valid PNG")
	}
	if w.backgroundPath != path {
		t.Errorf("backgroundPath = %q, want %q", w.backgroundPath, path)
	}
	if w.background == nil {
		t.Error("background bitmap is nil after setting a valid PNG")
	}
	if w.backgroundErr {
		t.Error("backgroundErr is true after setting a valid PNG")
	}
	if len(saved) != 1 || saved[0].Background != path {
		t.Errorf("saved = %+v, want one record with background %q", saved, path)
	}
	if w.setBackgroundImage("   ") {
		t.Error("setBackgroundImage accepted a blank path")
	}
	if len(saved) != 1 {
		t.Errorf("blank path saved prefs: %+v", saved)
	}
}

func backgroundProbe(size int) (int, int) {
	faceR := faceRadiusAt(size)
	x, y := facePoint(size, float64(faceR)*0.35, 5*math.Pi/4)
	return int(math.Round(x)), int(math.Round(y))
}

func dialGreenCount(img image.Image, size int) int {
	faceR := faceRadiusAt(size)
	inset := faceInsetFor(float32(size))
	cx := float64(size) / 2
	cy := (float64(size) + float64(inset)) / 2
	limit := float64(faceR-4) * float64(faceR-4)
	n := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy > limit {
				continue
			}
			if isBackgroundGreen(pixelAt(img, x, y)) {
				n++
			}
		}
	}
	return n
}

func dialDiffCount(a, b image.Image, size int) int {
	faceR := faceRadiusAt(size)
	inset := faceInsetFor(float32(size))
	cx := float64(size) / 2
	cy := (float64(size) + float64(inset)) / 2
	limit := float64(faceR-4) * float64(faceR-4)
	n := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy > limit {
				continue
			}
			if pixelAt(a, x, y) != pixelAt(b, x, y) {
				n++
			}
		}
	}
	return n
}

func countDarkNearSize(img image.Image, size int, angle, radius float64, half int, pred func(color.RGBA) bool) int {
	x, y := facePoint(size, radius, angle)
	cx, cy := int(math.Round(x)), int(math.Round(y))
	n := 0
	for dy := -half; dy <= half; dy++ {
		for dx := -half; dx <= half; dx++ {
			px, py := cx+dx, cy+dy
			if px < 0 || py < 0 || px >= size || py >= size {
				continue
			}
			if pred(pixelAt(img, px, py)) {
				n++
			}
		}
	}
	return n
}

func handVisibleOverBackground(img image.Image, size int, now time.Time) bool {
	faceR := float64(faceRadiusAt(size))
	hands := handsFor(now.In(clock.Belgrade), true)
	hourInk, minuteInk, secondInk := 0, 0, 0
	for _, frac := range []float64{0.26, 0.32, 0.38} {
		hourInk += countDarkNearSize(img, size, hands.Hour, faceR*frac, 2, isDark)
	}
	for _, frac := range []float64{0.40, 0.48, 0.56} {
		minuteInk += countDarkNearSize(img, size, hands.Minute, faceR*frac, 2, isDark)
	}
	for _, frac := range []float64{0.48, 0.58, 0.68} {
		secondInk += countDarkNearSize(img, size, hands.Second, faceR*frac, 2, isRed)
	}
	return hourInk >= 6 && minuteInk >= 6 && secondInk >= 4
}

func ringVisibleOverBackground(img image.Image, size int) int {
	radius := float64(faceRadiusAt(size)) - 1
	hit := 0
	for i := 0; i < 36; i++ {
		a := deg(float64(i)*10 + 5)
		if countDarkNearSize(img, size, a, radius, 1, isDark) > 0 {
			hit++
		}
	}
	return hit
}

func TestBackgroundRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})

	for _, face := range []int{faceClassic, faceHandwritten} {
		for _, size := range []int{testSize, minSide} {
			w := &widget{face: face, hour12: true}
			renderBackgroundWidget(t, w, path)
			img := renderWidgetImage(w, size, now)
			plain := renderWidgetImage(&widget{face: face, hour12: true}, size, now)
			for _, pt := range [][2]int{{1, 1}, {20, 20}, {size / 2, 2}, {160, 10}, {3, size - 3}} {
				if pt[0] >= size || pt[1] >= size {
					continue
				}
				if c := pixelAt(img, pt[0], pt[1]); c.A != 0 {
					t.Errorf("%s size %d outside-dial pixel %v = %v, want transparent", faceNames[face], size, pt, c)
				}
			}
			px, py := backgroundProbe(size)
			if c := pixelAt(img, px, py); !isBackgroundGreen(c) {
				t.Errorf("%s size %d dial interior pixel %v = %v, want green background image", faceNames[face], size, [2]int{px, py}, c)
			}
			if c := pixelAt(plain, px, py); c == pixelAt(img, px, py) {
				t.Errorf("%s size %d dial interior matches plain face (%v), want image drawn", faceNames[face], size, c)
			}
			minGreens := 1000
			minDiff := 1000
			if size == minSide {
				minGreens, minDiff = 300, 300
			}
			if n := dialGreenCount(img, size); n < minGreens {
				t.Errorf("%s size %d dial interior has %d green pixels, want >= %d", faceNames[face], size, n, minGreens)
			}
			if n := dialDiffCount(img, plain, size); n < minDiff {
				t.Errorf("%s size %d dial interior differs from plain in %d pixels, want >= %d", faceNames[face], size, n, minDiff)
			}
			if !handVisibleOverBackground(img, size, now) {
				t.Errorf("%s size %d hands are not visible over the dial background", faceNames[face], size)
			}
			minRing := 18
			if size == minSide {
				minRing = 12
			}
			if n := ringVisibleOverBackground(img, size); n < minRing {
				t.Errorf("%s size %d ring visible at %d/36 angles, want >= %d", faceNames[face], size, n, minRing)
			}
		}
	}

	sw := &widget{face: faceScript, hour12: true}
	renderBackgroundWidget(t, sw, path)
	script := renderWidgetImage(sw, testSize, now)
	if c := pixelAt(script, 20, 20); !isBackgroundGreen(c) {
		t.Errorf("script transparent corner pixel = %v, want green background", c)
	}
	if c := pixelAt(script, 1, 1); c.A != 0 {
		t.Errorf("script corner pixel = %v, want rounded clip transparency", c)
	}
	ink := 0
	for y := 80; y < 200; y++ {
		for x := 20; x < 300; x++ {
			c := pixelAt(script, x, y)
			if c.A > 200 && !isBackgroundGreen(c) {
				ink++
			}
		}
	}
	if ink < 100 {
		t.Errorf("script text non-green opaque pixels = %d, want visible ink above the background", ink)
	}

	for _, dark := range []bool{false, true} {
		fw := &widget{face: faceFlip, hour12: true, theme: "light"}
		if dark {
			fw.theme = "dark"
		}
		renderBackgroundWidget(t, fw, path)
		flip := renderWidgetImage(fw, testSize, now)
		if c := pixelAt(flip, 20, 20); !isBackgroundGreen(c) {
			t.Errorf("flip dark=%v top pixel = %v, want green background", dark, c)
		}
	}

	plain := &widget{hour12: true}
	plainImg := renderWidgetImage(plain, testSize, now)
	if c := pixelAt(plainImg, 160, 10); c.A != 0 {
		t.Errorf("no-background classic top pixel alpha = %d, want transparent", c.A)
	}
	plainCompact := renderWidgetImage(plain, minSide, now)
	if c := pixelAt(plainCompact, 65, 2); c.A != 0 {
		t.Errorf("no-background compact top pixel = %v, want transparent", c)
	}
	if c := pixelAt(plainCompact, 1, 1); c.A != 0 {
		t.Errorf("no-background compact corner pixel = %v, want transparent", c)
	}
	plainScript := renderWidgetImage(&widget{face: faceScript, hour12: true}, testSize, now)
	if c := pixelAt(plainScript, 20, 20); c.A != 0 {
		t.Errorf("no-background script corner pixel alpha = %d, want transparent", c.A)
	}
}

func TestFaceSwitchLayersBackground(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	px, py := backgroundProbe(testSize)
	isGreenOpaque := func(c color.RGBA) bool {
		return c.A > 200 && c.G > c.R && c.G > c.B
	}
	isGreenPartial := func(c color.RGBA) bool {
		return c.A > 20 && c.A < 235 && c.G > c.R && c.G > c.B
	}

	t.Run("classic to handwritten", func(t *testing.T) {
		w := &widget{face: faceClassic, hour12: true}
		renderBackgroundWidget(t, w, path)
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		img := tt.Image()
		if c := pixelAt(img, 20, 20); c.A != 0 {
			t.Errorf("classic over background corner pixel = %v, want transparent", c)
		}
		if c := pixelAt(img, px, py); !isGreenOpaque(c) {
			t.Errorf("classic dial interior pixel = %v, want opaque green image", c)
		}
		w.face = faceHandwritten
		tt.Frame()
		if !w.switchAnimating || w.switchFrom != faceClassic {
			t.Fatal("face switch did not start")
		}
		tt.Advance(210 * time.Millisecond)
		tt.Frame()
		mid := tt.Image()
		if c := pixelAt(mid, 20, 20); c.A != 0 {
			t.Errorf("mid-switch corner pixel = %v, want transparent for dial-only faces", c)
		}
		if c := pixelAt(mid, px, py); c.A <= 150 || !(c.G > c.R && c.G > c.B) {
			t.Errorf("mid-switch dial interior pixel = %v, want green image from both dial layers", c)
		}
		tt.Advance(520 * time.Millisecond)
		tt.Frame()
		settled := tt.Image()
		if c := pixelAt(settled, 20, 20); c.A != 0 {
			t.Errorf("settled corner pixel = %v, want transparent", c)
		}
		if c := pixelAt(settled, px, py); !isGreenOpaque(c) {
			t.Errorf("settled handwritten interior pixel = %v, want opaque green image", c)
		}
	})

	t.Run("script to classic", func(t *testing.T) {
		w := &widget{face: faceScript, hour12: true}
		renderBackgroundWidget(t, w, path)
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		img := tt.Image()
		if c := pixelAt(img, 20, 20); !isGreenOpaque(c) {
			t.Errorf("script over background corner pixel = %v, want opaque green background", c)
		}
		w.face = faceClassic
		tt.Frame()
		if !w.switchAnimating || w.switchFrom != faceScript {
			t.Fatal("face switch did not start")
		}
		tt.Advance(210 * time.Millisecond)
		tt.Frame()
		mid := tt.Image()
		if c := pixelAt(mid, 20, 20); !isGreenPartial(c) {
			t.Errorf("mid-switch corner pixel = %v, want fading full-window script background", c)
		}
		if c := pixelAt(mid, 160, 10); !isGreenPartial(c) {
			t.Errorf("mid-switch top background pixel = %v, want fading full-window script background", c)
		}
		if c := pixelAt(mid, px, py); c.A <= 150 {
			t.Errorf("mid-switch dial interior pixel = %v, want visible incoming dial background", c)
		}
		tt.Advance(520 * time.Millisecond)
		tt.Frame()
		settled := tt.Image()
		if c := pixelAt(settled, 20, 20); c.A != 0 {
			t.Errorf("settled classic corner pixel = %v, want transparent after script fades out", c)
		}
		if c := pixelAt(settled, px, py); !isGreenOpaque(c) {
			t.Errorf("settled classic interior pixel = %v, want opaque dial background", c)
		}
	})

	t.Run("classic to script", func(t *testing.T) {
		w := &widget{face: faceClassic, hour12: true}
		renderBackgroundWidget(t, w, path)
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		img := tt.Image()
		if c := pixelAt(img, 20, 20); c.A != 0 {
			t.Errorf("classic over background corner pixel = %v, want transparent", c)
		}
		w.face = faceScript
		tt.Frame()
		if !w.switchAnimating || w.switchFrom != faceClassic {
			t.Fatal("face switch did not start")
		}
		tt.Advance(210 * time.Millisecond)
		tt.Frame()
		mid := tt.Image()
		if c := pixelAt(mid, 160, 10); !isGreenPartial(c) {
			t.Errorf("mid-switch top background pixel = %v, want incoming script background fading in", c)
		}
		if c := pixelAt(mid, px, py); c.A <= 150 {
			t.Errorf("mid-switch dial interior pixel = %v, want visible dial background", c)
		}
		tt.Advance(520 * time.Millisecond)
		tt.Frame()
		settled := tt.Image()
		if c := pixelAt(settled, 160, 10); !isGreenOpaque(c) {
			t.Errorf("settled script top background pixel = %v, want opaque green background", c)
		}
		if c := pixelAt(settled, 20, 20); !isGreenOpaque(c) {
			t.Errorf("settled script corner pixel = %v, want opaque green background", c)
		}
	})
}

func TestBackgroundInvalidKeepsPreviousAndClear(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	good := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	corrupt := filepath.Join(dir, "corrupt.png")
	if err := os.WriteFile(corrupt, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing.png")
	var saved []prefs
	w := &widget{hour12: true, saveLook: func(p prefs) { saved = append(saved, p) }}
	renderBackgroundWidget(t, w, good)
	green := w.background
	savedCount := len(saved)
	if w.setBackgroundImage(missing) {
		t.Error("setBackgroundImage accepted a missing file")
	}
	if !w.backgroundErr || w.backgroundPath != good || w.background != green {
		t.Errorf("after missing file: err=%v path=%q background preserved=%v", w.backgroundErr, w.backgroundPath, w.background == green)
	}
	if len(saved) != savedCount {
		t.Errorf("failed background change saved prefs: %+v", saved)
	}
	bx, by := backgroundProbe(testSize)
	if c := pixelAt(renderWidgetImage(w, testSize, now), bx, by); !isBackgroundGreen(c) {
		t.Errorf("dial interior pixel after invalid path = %v, want previous green", c)
	}
	if w.setBackgroundImage(corrupt) {
		t.Error("setBackgroundImage accepted a corrupt file")
	}
	if !w.backgroundErr || w.backgroundPath != good || w.background != green {
		t.Errorf("after corrupt file: err=%v path=%q background preserved=%v", w.backgroundErr, w.backgroundPath, w.background == green)
	}
	if err := os.Remove(good); err != nil {
		t.Fatal(err)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), bx, by); !isBackgroundGreen(c) {
		t.Errorf("dial interior pixel after deleting source file = %v, want green from memory", c)
	}
	w.clearBackground()
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after clear: path=%q background=%v err=%v, want cleared", w.backgroundPath, w.background, w.backgroundErr)
	}
	if len(saved) != savedCount+1 || saved[len(saved)-1].Background != "" {
		t.Errorf("saved after clear = %+v, want record with empty background", saved)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), bx, by); isBackgroundGreen(c) || c.A <= 200 {
		t.Errorf("dial interior pixel after clear = %v, want plain face restored", c)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); c.A != 0 {
		t.Errorf("top pixel after clear = %v, want transparent", c)
	}
	if w.loadBackground(missing) {
		t.Error("loadBackground succeeded for a missing file")
	}
	if !w.backgroundErr || w.background != nil {
		t.Errorf("after failed load: err=%v background=%v, want error and nil", w.backgroundErr, w.background)
	}
}

func TestBackgroundStartupLoad(t *testing.T) {
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	w := &widget{backgroundPath: path}
	if !w.loadBackground(w.backgroundPath) {
		t.Fatal("loadBackground failed for a valid PNG")
	}
	if w.background == nil || w.backgroundErr || w.backgroundPath != path {
		t.Errorf("after load: path=%q background=%v err=%v", w.backgroundPath, w.background, w.backgroundErr)
	}
	bad := &widget{backgroundPath: filepath.Join(dir, "missing.png")}
	if bad.loadBackground(bad.backgroundPath) {
		t.Error("loadBackground succeeded for a missing file")
	}
	if !bad.backgroundErr || bad.background != nil {
		t.Errorf("after failed startup load: err=%v background=%v, want error and nil", bad.backgroundErr, bad.background)
	}
}

func TestBackgroundChooseAndRemoveFlow(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	imgPath := writeTestPNG(t, dir, "sky.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	picked := make(chan struct{})
	done := make(chan struct{})
	var pickedTitle string
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:   true,
		face:     faceClassic,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
		backgroundPicker: func(title string, parent *mygo.Window) (string, error) {
			pickedTitle = title
			close(picked)
			return imgPath, nil
		},
	}
	w.onMain = func(fn func()) {
		fn()
		close(done)
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	if err := st.tt.Click("Choose Image…"); err != nil {
		t.Fatalf("clicking Choose Image…: %v", err)
	}
	st.tt.Frame()
	select {
	case <-picked:
	case <-time.After(2 * time.Second):
		t.Fatal("backgroundPicker was not called")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("background choice did not post back to the main thread")
	}
	if pickedTitle != w.lang.tr("settings_background_pick_title") {
		t.Errorf("picker title = %q, want %q", pickedTitle, w.lang.tr("settings_background_pick_title"))
	}
	if w.backgroundPath != imgPath || w.background == nil || w.backgroundErr {
		t.Errorf("after choose: path=%q background=%v err=%v, want %q loaded", w.backgroundPath, w.background, w.backgroundErr, imgPath)
	}
	if len(saved) != 1 || saved[0].Background != imgPath {
		t.Errorf("saved = %+v, want one record with background %q", saved, imgPath)
	}
	if refreshCalls == 0 {
		t.Errorf("after choose: refresh=%d, want main window refreshed", refreshCalls)
	}
	img := renderWidgetImage(w, testSize, now)
	if cx, cy := backgroundProbe(testSize); !isBackgroundGreen(pixelAt(img, cx, cy)) {
		t.Errorf("dial interior pixel after choose = %v, want green", pixelAt(img, cx, cy))
	}
	if c := pixelAt(img, 160, 10); c.A != 0 {
		t.Errorf("top pixel after choose = %v, want transparent outside the classic dial", c)
	}
	st.frame()
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "sky.png", "Choose Image…", "Remove"}, st.width, st.height)
	if _, ok := st.tt.Find("No image"); ok {
		t.Error("panel still shows No image after choosing an image")
	}
	if err := st.tt.Click("Remove"); err != nil {
		t.Fatalf("clicking Remove: %v", err)
	}
	st.tt.Frame()
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after Remove: path=%q background=%v err=%v, want cleared", w.backgroundPath, w.background, w.backgroundErr)
	}
	if len(saved) != 2 || saved[1].Background != "" {
		t.Errorf("saved after Remove = %+v, want record with empty background", saved)
	}
	if cx, cy := backgroundProbe(testSize); isBackgroundGreen(pixelAt(renderWidgetImage(w, testSize, now), cx, cy)) {
		t.Errorf("dial interior pixel after Remove = %v, want plain face restored", pixelAt(renderWidgetImage(w, testSize, now), cx, cy))
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); c.A != 0 {
		t.Errorf("top pixel after Remove = %v, want transparent", c)
	}
	st.frame()
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "No image", "Choose Image…"}, st.width, st.height)
	for _, label := range []string{"Remove", "sky.png"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("panel shows %q after Remove", label)
		}
	}
}

func TestBackgroundPickerCancelKeepsState(t *testing.T) {
	picked := make(chan struct{})
	mainPosted := make(chan struct{}, 1)
	parentWin := &mygo.Window{}
	parentCalls := 0
	var pickerParent *mygo.Window
	w := &widget{
		face: faceClassic,
		lang: langEN,
		backgroundParent: func() *mygo.Window {
			parentCalls++
			return parentWin
		},
		backgroundPicker: func(title string, parent *mygo.Window) (string, error) {
			pickerParent = parent
			close(picked)
			return "", nil
		},
		onMain: func(fn func()) {
			fn()
			mainPosted <- struct{}{}
		},
	}
	w.chooseBackground()
	if parentCalls != 1 {
		t.Errorf("backgroundParent calls = %d, want 1 before picker starts", parentCalls)
	}
	select {
	case <-picked:
	case <-time.After(2 * time.Second):
		t.Fatal("backgroundPicker was not called")
	}
	if pickerParent != parentWin {
		t.Errorf("picker parent = %p, want %p", pickerParent, parentWin)
	}
	select {
	case <-mainPosted:
		t.Error("canceling the picker posted work to the main thread")
	case <-time.After(50 * time.Millisecond):
	}
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after cancel: path=%q background=%v err=%v, want untouched", w.backgroundPath, w.background, w.backgroundErr)
	}
	w2 := &widget{face: faceClassic, lang: langEN}
	w2.chooseBackground()
}

func TestBackgroundDialogParent(t *testing.T) {
	mainWin := &mygo.Window{}
	settingsWin := &mygo.Window{}
	s := &settingsWindow{win: settingsWin}
	if got := backgroundDialogParent(s, mainWin); got != settingsWin {
		t.Errorf("visible settings parent = %p, want settings window %p", got, settingsWin)
	}
	s.hidden = true
	if got := backgroundDialogParent(s, mainWin); got != mainWin {
		t.Errorf("hidden settings parent = %p, want main window %p", got, mainWin)
	}
	s.hidden = false
	s.win = nil
	if got := backgroundDialogParent(s, mainWin); got != mainWin {
		t.Errorf("unopened settings parent = %p, want main window %p", got, mainWin)
	}
	if got := backgroundDialogParent(nil, mainWin); got != mainWin {
		t.Errorf("nil settings parent = %p, want main window %p", got, mainWin)
	}
}

func TestBuiltinBackgroundPresets(t *testing.T) {
	want := []struct {
		id   string
		w, h int
	}{
		{"mountain-lake", 800, 533},
		{"beach", 800, 532},
		{"forest", 800, 533},
		{"misty-mountain", 800, 477},
		{"night-peak", 800, 534},
		{"alpine-lake", 800, 533},
		{"brutalist-geometry", 800, 1067},
		{"concrete-stairs", 800, 1200},
		{"dune-ripples", 800, 1200},
		{"fog-forest", 800, 533},
		{"dusk-cliff", 800, 533},
		{"lone-streetlight", 800, 1000},
	}
	if len(builtinBackgrounds) != len(want) {
		t.Fatalf("builtinBackgrounds len = %d, want %d", len(builtinBackgrounds), len(want))
	}
	for i, tc := range want {
		p := builtinBackgrounds[i]
		if p.ID != tc.id {
			t.Errorf("preset %d ID = %q, want %q", i, p.ID, tc.id)
		}
		if p.NameKey == "" {
			t.Errorf("preset %q NameKey is empty", p.ID)
		}
		if len(p.Data) == 0 {
			t.Errorf("preset %q Data is empty", p.ID)
		}
		if p.Bitmap == nil {
			t.Fatalf("preset %q Bitmap is nil", p.ID)
		}
		if w, h := p.Bitmap.Size(); w != tc.w || h != tc.h {
			t.Errorf("preset %q bitmap size = %dx%d, want %dx%d", p.ID, w, h, tc.w, tc.h)
		}
		if got := normalizeBackground("  builtin:" + tc.id + "  "); got != "builtin:"+tc.id {
			t.Errorf("normalizeBackground(builtin:%s) = %q", tc.id, got)
		}
		for _, lang := range []Lang{langEN, langZH} {
			label := lang.tr(p.NameKey)
			if label == "" || label == p.NameKey {
				t.Errorf("preset %q missing %s translation for %q", p.ID, lang, p.NameKey)
			}
		}
		if b, err := readBackground("builtin:" + tc.id); err != nil || b != p.Bitmap {
			t.Errorf("readBackground(builtin:%s) = %v, %v; want predecoded preset bitmap", tc.id, b, err)
		}
	}
	for i := range builtinBackgrounds {
		for j := i + 1; j < len(builtinBackgrounds); j++ {
			if bytes.Equal(builtinBackgrounds[i].Data, builtinBackgrounds[j].Data) {
				t.Errorf("presets %q and %q share image data", builtinBackgrounds[i].ID, builtinBackgrounds[j].ID)
			}
		}
	}
	if got := normalizeBackground("builtin:nope"); got != "" {
		t.Errorf("normalizeBackground(builtin:nope) = %q, want empty", got)
	}
	if b, err := readBackground("builtin:nope"); err == nil || b != nil {
		t.Errorf("readBackground(builtin:nope) = %v, %v; want error", b, err)
	}
	if b, err := readBackground("builtin:"); err == nil || b != nil {
		t.Errorf("readBackground(builtin:) = %v, %v; want error", b, err)
	}
}

func TestBuiltinBackgroundSetPersistsAndLoads(t *testing.T) {
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		hour12:   true,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
	}
	if !w.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) returned false")
	}
	beach, _ := lookupBuiltinBackground("beach")
	if w.backgroundPath != "builtin:beach" {
		t.Errorf("backgroundPath = %q, want builtin:beach", w.backgroundPath)
	}
	if w.background != beach.Bitmap || w.backgroundErr {
		t.Errorf("after setBuiltinBackground: bitmap=%v err=%v, want preset bitmap and no error", w.background == beach.Bitmap, w.backgroundErr)
	}
	if len(saved) != 1 || saved[0].Background != "builtin:beach" {
		t.Errorf("saved = %+v, want one record with builtin:beach", saved)
	}
	if refreshCalls == 0 {
		t.Error("setBuiltinBackground did not notify changed")
	}
	if w.setBuiltinBackground("nope") {
		t.Error("setBuiltinBackground(nope) returned true")
	}
	if w.backgroundPath != "builtin:beach" || w.background != beach.Bitmap || w.backgroundErr {
		t.Errorf("invalid builtin mutated state: path=%q bitmap=%v err=%v", w.backgroundPath, w.background == beach.Bitmap, w.backgroundErr)
	}
	if len(saved) != 1 {
		t.Errorf("invalid builtin saved prefs: %+v", saved)
	}
	w.clearBackground()
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after clear: path=%q background=%v err=%v, want cleared", w.backgroundPath, w.background, w.backgroundErr)
	}
	if len(saved) != 2 || saved[1].Background != "" {
		t.Errorf("saved after clear = %+v, want empty background record", saved)
	}
	for _, p := range builtinBackgrounds {
		lw := &widget{backgroundPath: "builtin:" + p.ID}
		if !lw.loadBackground(lw.backgroundPath) {
			t.Fatalf("loadBackground(builtin:%s) returned false", p.ID)
		}
		if lw.background != p.Bitmap || lw.backgroundErr || lw.backgroundPath != "builtin:"+p.ID {
			t.Errorf("loadBackground(builtin:%s): path=%q bitmap=%v err=%v", p.ID, lw.backgroundPath, lw.background == p.Bitmap, lw.backgroundErr)
		}
	}
	bad := &widget{backgroundPath: "builtin:nope"}
	if bad.loadBackground(bad.backgroundPath) {
		t.Error("loadBackground(builtin:nope) succeeded")
	}
	if !bad.backgroundErr || bad.background != nil {
		t.Errorf("after failed builtin load: err=%v background=%v, want error and nil", bad.backgroundErr, bad.background)
	}
}

func TestBuiltinBackgroundRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	beach := &widget{hour12: true}
	if !beach.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) returned false")
	}
	beachImg := renderWidgetImage(beach, testSize, now)
	if c := pixelAt(beachImg, 20, 20); c.A != 0 {
		t.Errorf("classic near-corner pixel = %v, want transparent outside dial", c)
	}
	if c := pixelAt(beachImg, 160, 10); c.A != 0 {
		t.Errorf("classic top pixel = %v, want transparent outside dial", c)
	}
	if c := pixelAt(beachImg, 1, 1); c.A != 0 {
		t.Errorf("classic corner pixel = %v, want transparent", c)
	}
	px, py := backgroundProbe(testSize)
	if c := pixelAt(beachImg, px, py); c.A != 255 {
		t.Errorf("classic dial interior pixel = %v, want opaque image", c)
	}
	forest := &widget{hour12: true}
	if !forest.setBuiltinBackground("forest") {
		t.Fatal("setBuiltinBackground(forest) returned false")
	}
	forestImg := renderWidgetImage(forest, testSize, now)
	if pixelAt(beachImg, px, py) == pixelAt(forestImg, px, py) {
		t.Errorf("beach and forest renders have identical dial interior pixel %v", pixelAt(beachImg, px, py))
	}
	if c := pixelAt(beachImg, 160, 180); c != pixelAt(forestImg, 160, 180) {
		t.Errorf("face center pixels beach=%v forest=%v differ, want hands and hub drawn above background", c, pixelAt(forestImg, 160, 180))
	}
	plain := &widget{hour12: true}
	plainImg := renderWidgetImage(plain, testSize, now)
	if c := pixelAt(plainImg, 160, 10); c.A != 0 {
		t.Errorf("no-background top pixel alpha = %d, want transparent", c.A)
	}
	if pixelAt(plainImg, px, py) == pixelAt(beachImg, px, py) {
		t.Errorf("classic dial interior matches no-background pixel %v", pixelAt(plainImg, px, py))
	}
	if c := pixelAt(beachImg, 160, 180); c.R > 120 || c.G > 120 || c.B > 120 {
		t.Errorf("classic hub center over builtin background = %v, want dark hub ink drawn above background", c)
	}
}

func TestBackgroundErrorFitsSettingsPanel(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	good := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	var saved []prefs
	w := &widget{pinned: true, face: faceClassic, lang: langEN, saveLook: func(p prefs) { saved = append(saved, p) }}
	renderBackgroundWidget(t, w, good)
	if w.setBackgroundImage(filepath.Join(dir, "missing.png")) {
		t.Fatal("setBackgroundImage accepted a missing file")
	}
	if !w.backgroundErr {
		t.Fatal("backgroundErr is false after a failed background change")
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Background", "green.png", "Couldn't load that image.", "Choose Image…", "Remove",
	}, st.width, st.height)
}

func TestDialPhotosKeepTicksReadable(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	bgs := []struct {
		name string
		c    color.RGBA
	}{
		{"bright", color.RGBA{R: 250, G: 250, B: 250, A: 255}},
		{"dark", color.RGBA{R: 8, G: 8, B: 8, A: 255}},
		{"green", color.RGBA{R: 0, G: 200, B: 0, A: 255}},
	}
	faceR := float64(faceRadiusAt(testSize))
	u := faceR / 130
	for _, face := range []int{faceClassic, faceHandwritten} {
		for _, bg := range bgs {
			path := writeTestPNG(t, dir, faceNames[face]+"-"+bg.name+".png", bg.c)
			w := &widget{face: face, hour12: true}
			renderBackgroundWidget(t, w, path)
			img := renderWidgetImage(w, testSize, now)
			radius := faceR - 14*u
			dark := 0
			for _, angle := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
				dark += countDarkNearSize(img, testSize, angle, radius, 2, isDark)
			}
			if dark < 12 {
				t.Errorf("%s over %s photo: %d dark tick pixels near cardinal ticks, want >= 12", faceNames[face], bg.name, dark)
			}
			if !handVisibleOverBackground(img, testSize, now) {
				t.Errorf("%s over %s photo: hands are not readable", faceNames[face], bg.name)
			}
		}
	}
}
