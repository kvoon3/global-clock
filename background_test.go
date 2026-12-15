package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
	return c.A > 200 && c.G > 150 && c.R < 80 && c.B < 80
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

func TestBackgroundRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})

	w := &widget{hour12: true}
	renderBackgroundWidget(t, w, path)
	img := renderWidgetImage(w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("classic top center pixel = %v, want green background", c)
	}
	if c := pixelAt(img, 1, 1); c.A != 0 {
		t.Errorf("classic corner pixel = %v, want rounded clip transparency", c)
	}
	if c := pixelAt(img, 160, 180); isBackgroundGreen(c) {
		t.Errorf("classic dial center pixel = %v, want dial drawn over background", c)
	}

	compact := renderWidgetImage(w, minSide, now)
	if c := pixelAt(compact, 65, 5); !isBackgroundGreen(c) {
		t.Errorf("compact classic top pixel = %v, want green background", c)
	}
	if c := pixelAt(compact, 1, 1); c.A != 0 {
		t.Errorf("compact classic corner pixel = %v, want rounded clip transparency", c)
	}
	if c := pixelAt(compact, 65, 65); isBackgroundGreen(c) {
		t.Errorf("compact classic dial center pixel = %v, want dial drawn over background", c)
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

func TestFaceTransitionKeepsBackgroundUnfaded(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	w := &widget{face: faceClassic, hour12: true}
	renderBackgroundWidget(t, w, path)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	img := tt.Image()
	if c := pixelAt(img, 20, 20); !isBackgroundGreen(c) {
		t.Errorf("classic over background corner pixel = %v, want green background", c)
	}
	if c := pixelAt(img, 160, 180); isBackgroundGreen(c) {
		t.Errorf("classic over background center pixel = %v, want face drawn over background", c)
	}
	w.face = faceHandwritten
	tt.Frame()
	if !w.switchAnimating || w.switchFrom != faceClassic {
		t.Fatal("face transition did not start over background")
	}
	tt.Advance(210 * time.Millisecond)
	tt.Frame()
	mid := tt.Image()
	wantGreen := color.RGBA{R: 0, G: 200, B: 0, A: 255}
	if c := pixelAt(mid, 20, 20); c != wantGreen {
		t.Errorf("mid-transition background corner pixel = %v, want unfaded background %v", c, wantGreen)
	}
	if c := pixelAt(mid, 160, 10); c != wantGreen {
		t.Errorf("mid-transition top background pixel = %v, want unfaded background %v", c, wantGreen)
	}
	if c := pixelAt(mid, 160, 180); isBackgroundGreen(c) {
		t.Errorf("mid-transition center pixel = %v, want face above background", c)
	}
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
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); !isBackgroundGreen(c) {
		t.Errorf("background pixel after invalid path = %v, want previous green", c)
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
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); !isBackgroundGreen(c) {
		t.Errorf("background pixel after deleting source file = %v, want green from memory", c)
	}
	w.clearBackground()
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after clear: path=%q background=%v err=%v, want cleared", w.backgroundPath, w.background, w.backgroundErr)
	}
	if len(saved) != savedCount+1 || saved[len(saved)-1].Background != "" {
		t.Errorf("saved after clear = %+v, want record with empty background", saved)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); c.A != 0 {
		t.Errorf("background pixel after clear = %v, want transparent", c)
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
	host := &fakeDropdownHost{}
	w := &widget{
		pinned:   true,
		face:     faceClassic,
		lang:     langEN,
		menuHost: host,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
		backgroundPicker: func(title string) (string, error) {
			pickedTitle = title
			close(picked)
			return imgPath, nil
		},
	}
	w.onMain = func(fn func()) {
		fn()
		close(done)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	if err := tt.Click("Choose Image…"); err != nil {
		t.Fatalf("clicking Choose Image…: %v", err)
	}
	tt.Frame()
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
	if refreshCalls == 0 || host.refreshes == 0 {
		t.Errorf("after choose: refresh=%d host refreshes=%d, want both", refreshCalls, host.refreshes)
	}
	img := renderWidgetImage(w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("background pixel after choose = %v, want green", c)
	}
	fresh := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, fresh, []string{"Background", "sky.png", "Choose Image…", "Remove"}, 344, 460)
	if _, ok := fresh.Find("No image"); ok {
		t.Error("panel still shows No image after choosing an image")
	}
	if err := fresh.Click("Remove"); err != nil {
		t.Fatalf("clicking Remove: %v", err)
	}
	fresh.Frame()
	if w.backgroundPath != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after Remove: path=%q background=%v err=%v, want cleared", w.backgroundPath, w.background, w.backgroundErr)
	}
	if len(saved) != 2 || saved[1].Background != "" {
		t.Errorf("saved after Remove = %+v, want record with empty background", saved)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); c.A != 0 {
		t.Errorf("background pixel after Remove = %v, want transparent", c)
	}
	cleared := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, cleared, []string{"Background", "No image", "Choose Image…"}, 344, 460)
	for _, label := range []string{"Remove", "sky.png"} {
		if _, ok := cleared.Find(label); ok {
			t.Errorf("panel shows %q after Remove", label)
		}
	}
}

func TestBackgroundPickerCancelKeepsState(t *testing.T) {
	picked := make(chan struct{})
	mainPosted := make(chan struct{}, 1)
	w := &widget{
		face: faceClassic,
		lang: langEN,
		backgroundPicker: func(title string) (string, error) {
			close(picked)
			return "", nil
		},
		onMain: func(fn func()) {
			fn()
			mainPosted <- struct{}{}
		},
	}
	w.chooseBackground()
	select {
	case <-picked:
	case <-time.After(2 * time.Second):
		t.Fatal("backgroundPicker was not called")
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
	width, height := w.dropdownPanelSize(dropdownSettings)
	if width != 344 || height != 460 {
		t.Fatalf("classic settings panel size = %dx%d, want 344x460", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"Background", "green.png", "Couldn't load that image.", "Choose Image…", "Remove",
	}, float32(width), float32(height))
}
