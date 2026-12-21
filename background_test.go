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

	"github.com/egoist/mygo"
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
	w := &widget{pinned: true, face: faceFlip, saveLook: func(p prefs) { saved = append(saved, p) }}
	if !w.setBackgroundImage("  " + path + "  ") {
		t.Fatal("setBackgroundImage returned false for a valid PNG")
	}
	if w.wallpaper.Spec != path {
		t.Errorf("backgroundPath = %q, want %q", w.wallpaper.Spec, path)
	}
	if w.background == nil {
		t.Error("background bitmap is nil after setting a valid PNG")
	}
	if w.backgroundErr {
		t.Error("backgroundErr is true after setting a valid PNG")
	}
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != path {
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

	for _, face := range []int{faceClassic, faceHandwritten} {
		w := &widget{face: face, hour12: true}
		if w.setBackgroundImage(path) {
			t.Errorf("face %d accepted a background, want unsupported", face)
		}
		img := renderWidgetImage(w, testSize, now)
		if c := pixelAt(img, 160, 10); c.A != 0 {
			t.Errorf("face %d top pixel = %v, want transparent without background", face, c)
		}
		if c := pixelAt(img, 1, 1); c.A != 0 {
			t.Errorf("face %d corner pixel = %v, want transparent", face, c)
		}
	}

	w := &widget{face: faceFlip, hour12: true}
	renderBackgroundWidget(t, w, path)
	img := renderWidgetImage(w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("flip top center pixel = %v, want green background", c)
	}
	if c := pixelAt(img, 1, 1); c.A != 0 {
		t.Errorf("flip corner pixel = %v, want rounded clip transparency", c)
	}
	fcx, fcy := liveFaceCenter()
	if c := pixelAt(img, fcx, fcy); isBackgroundGreen(c) {
		t.Errorf("flip center pixel = %v, want face drawn over background", c)
	}
	compact := renderWidgetImage(w, minSide, now)
	if c := pixelAt(compact, 65, 5); !isBackgroundGreen(c) {
		t.Errorf("compact flip top pixel = %v, want green background", c)
	}
	if c := pixelAt(compact, 1, 1); c.A != 0 {
		t.Errorf("compact flip corner pixel = %v, want rounded clip transparency", c)
	}
	if c := pixelAt(compact, 20, 45); isBackgroundGreen(c) {
		t.Errorf("compact flip tile pixel = %v, want face drawn over background", c)
	}

	sw := &widget{face: faceScript, hour12: true}
	renderBackgroundWidget(t, sw, path)
	script := renderWidgetImage(sw, testSize, now)
	if c := pixelAt(script, 20, 20); !isBackgroundGreen(c) {
		t.Errorf("script corner pixel = %v, want green background", c)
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

	plain := &widget{face: faceFlip, hour12: true}
	plainImg := renderWidgetImage(plain, testSize, now)
	if c := pixelAt(plainImg, 160, 10); c.A != 0 {
		t.Errorf("no-background flip top pixel alpha = %d, want transparent", c.A)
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

func TestBackgroundPlacementPreservedAcrossChanges(t *testing.T) {
	dir := t.TempDir()
	green := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	blue := writeTestPNG(t, dir, "blue.png", color.RGBA{R: 0, G: 0, B: 220, A: 255})
	var saved []prefs
	w := &widget{face: faceScript, hour12: true, saveLook: func(p prefs) { saved = append(saved, p) }}
	if !w.setWallpaperSpec(green) {
		t.Fatal("setWallpaperSpec failed")
	}
	w.setWallpaperPlacement(wallpaperPlacementText)
	if w.wallpaper.Placement != wallpaperPlacementText {
		t.Fatalf("placement after set = %q, want text", w.wallpaper.Placement)
	}
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundScript].Placement != wallpaperPlacementText {
		t.Fatalf("placement not persisted: %+v", saved)
	}
	if !w.setWallpaperSpec(blue) {
		t.Fatal("second setWallpaperSpec failed")
	}
	if w.wallpaper.Spec != blue || w.wallpaper.Placement != wallpaperPlacementText {
		t.Errorf("spec change reset placement: %+v", w.wallpaper)
	}
	w.setRotationMode(true)
	if w.wallpaper.Mode != wallpaperModeRotation || w.wallpaper.Placement != wallpaperPlacementText {
		t.Errorf("rotation on lost placement: %+v", w.wallpaper)
	}
	w.setRotationMode(false)
	if w.wallpaper.Mode != wallpaperModeSingle || w.wallpaper.Spec != blue || w.wallpaper.Placement != wallpaperPlacementText {
		t.Errorf("rotation off lost placement: %+v", w.wallpaper)
	}
	w.setWallpaperPlacement("")
	if w.wallpaper.Placement != "" {
		t.Errorf("cover placement = %q, want empty", w.wallpaper.Placement)
	}
	w.setWallpaperPlacement(" TEXT ")
	if w.wallpaper.Placement != wallpaperPlacementText {
		t.Errorf("setWallpaperPlacement(\" TEXT \") = %q, want text", w.wallpaper.Placement)
	}
	w.setWallpaperPlacement("diagonal")
	if w.wallpaper.Placement != "" {
		t.Errorf("unknown placement = %q, want empty cover", w.wallpaper.Placement)
	}
	w.setWallpaperPlacement(wallpaperPlacementText)
	w.clearBackground()
	if w.wallpaper.Placement != "" || w.wallpaper.Spec != "" {
		t.Errorf("clear left %+v, want default without placement", w.wallpaper)
	}
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundScript].Placement != "" {
		t.Errorf("cleared look kept placement: %+v", saved)
	}
}

func TestFaceTransitionKeepsBackgroundUnfaded(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	w := &widget{face: faceFlip, hour12: true}
	if !w.setBackgroundImage(path) {
		t.Fatal("setBackgroundImage returned false for flip")
	}
	w.wallpapers[faceBackgroundScript] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: path}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	img := tt.Image()
	if c := pixelAt(img, 20, 20); !isBackgroundGreen(c) {
		t.Errorf("flip over background corner pixel = %v, want green background", c)
	}
	fcx, fcy := liveFaceCenter()
	if c := pixelAt(img, fcx, fcy); isBackgroundGreen(c) {
		t.Errorf("flip over background center pixel = %v, want face drawn over background", c)
	}
	w.switchFace(faceScript)
	tt.Frame()
	if !w.switchAnimating || w.switchFrom != faceFlip {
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
	if c := pixelAt(mid, 160, 180); c.A != 255 {
		t.Errorf("mid-transition center alpha = %d, want opaque background", c.A)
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
	w := &widget{face: faceFlip, hour12: true, saveLook: func(p prefs) { saved = append(saved, p) }}
	renderBackgroundWidget(t, w, good)
	green := w.background
	savedCount := len(saved)
	if w.setBackgroundImage(missing) {
		t.Error("setBackgroundImage accepted a missing file")
	}
	if !w.backgroundErr || w.wallpaper.Spec != good || w.background != green {
		t.Errorf("after missing file: err=%v path=%q background preserved=%v", w.backgroundErr, w.wallpaper.Spec, w.background == green)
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
	if !w.backgroundErr || w.wallpaper.Spec != good || w.background != green {
		t.Errorf("after corrupt file: err=%v path=%q background preserved=%v", w.backgroundErr, w.wallpaper.Spec, w.background == green)
	}
	if err := os.Remove(good); err != nil {
		t.Fatal(err)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); !isBackgroundGreen(c) {
		t.Errorf("background pixel after deleting source file = %v, want green from memory", c)
	}
	w.clearBackground()
	if w.wallpaper.Spec != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after clear: path=%q background=%v err=%v, want cleared", w.wallpaper.Spec, w.background, w.backgroundErr)
	}
	if len(saved) != savedCount+1 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].Spec != "" {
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
	w := &widget{face: faceFlip, wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: path}}
	if !w.loadBackground(w.wallpaper.Spec) {
		t.Fatal("loadBackground failed for a valid PNG")
	}
	if w.background == nil || w.backgroundErr || w.wallpaper.Spec != path {
		t.Errorf("after load: path=%q background=%v err=%v", w.wallpaper.Spec, w.background, w.backgroundErr)
	}
	bad := &widget{face: faceFlip, wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: filepath.Join(dir, "missing.png")}}
	if bad.loadBackground(bad.wallpaper.Spec) {
		t.Error("loadBackground succeeded for a missing file")
	}
	if !bad.backgroundErr || bad.background != nil {
		t.Errorf("after failed startup load: err=%v background=%v, want error and nil", bad.backgroundErr, bad.background)
	}
}

func TestBackgroundChooseAndNoBackgroundTileFlow(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	imgPath := writeTestPNG(t, dir, "sky.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	picked := make(chan struct{})
	pump := &testMainPump{}
	var pickedTitle string
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:   true,
		face:     faceFlip,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
		backgroundPicker: func(title string, parent *mygo.Window) (string, error) {
			pickedTitle = title
			close(picked)
			return imgPath, nil
		},
	}
	w.onMain = pump.post
	st := newSettingsTester(t, w, now)
	openBackgroundSection(st)
	scrollSettingsToTop(st, "Choose Image…")
	if err := st.tt.Click("Choose Image…"); err != nil {
		t.Fatalf("clicking Choose Image…: %v", err)
	}
	st.tt.Frame()
	select {
	case <-picked:
	case <-time.After(2 * time.Second):
		t.Fatal("backgroundPicker was not called")
	}
	pump.wait(t, "the chosen background applied to the draft", func() bool { return st.s.w.wallpaper.Spec == imgPath })
	if pickedTitle != w.lang.tr("settings_background_pick_title") {
		t.Errorf("picker title = %q, want %q", pickedTitle, w.lang.tr("settings_background_pick_title"))
	}
	d := st.s.w
	if d.wallpaper.Spec != imgPath || d.background == nil || d.backgroundErr {
		t.Errorf("after choose draft: path=%q background=%v err=%v, want %q loaded", d.wallpaper.Spec, d.background != nil, d.backgroundErr, imgPath)
	}
	if w.wallpaper.Spec != "" || w.background != nil {
		t.Errorf("desktop widget changed before Save: path=%q background=%v", w.wallpaper.Spec, w.background != nil)
	}
	if len(saved) != 0 {
		t.Errorf("saved on choose preview = %+v, want draft only", saved)
	}
	if refreshCalls != 0 {
		t.Errorf("after choose preview: main refresh calls = %d, want 0 until Save", refreshCalls)
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != imgPath {
		t.Errorf("saved = %+v, want one record with background %q", saved, imgPath)
	}
	if refreshCalls == 0 {
		t.Errorf("after Save: refresh=%d, want main window refreshed", refreshCalls)
	}
	if w.wallpaper.Spec != imgPath || w.background == nil || w.backgroundErr {
		t.Errorf("after Save desktop: path=%q background=%v err=%v, want %q", w.wallpaper.Spec, w.background != nil, w.backgroundErr, imgPath)
	}
	img := renderWidgetImage(w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("background pixel after choose = %v, want green", c)
	}
	st.frame()
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "sky.png", "No background"}, st.width, st.height)
	if _, ok := st.tt.Find("No image"); ok {
		t.Error("panel still shows No image after choosing an image")
	}
	if _, ok := st.tt.Find("Remove"); ok {
		t.Error("panel shows Remove button after choosing an image")
	}
	scrollSettingsToTop(st, "Choose Image…")
	assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	if err := st.tt.Click("No background"); err != nil {
		t.Fatalf("clicking No background: %v", err)
	}
	st.tt.Frame()
	if d.wallpaper.Spec != "" || d.background != nil || d.backgroundErr {
		t.Errorf("after No background draft: path=%q background=%v err=%v, want cleared", d.wallpaper.Spec, d.background != nil, d.backgroundErr)
	}
	if len(saved) != 1 {
		t.Errorf("saved on No background preview = %+v, want draft only", saved)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != "" {
		t.Errorf("saved after No background = %+v, want record with empty background", saved)
	}
	if c := pixelAt(renderWidgetImage(w, testSize, now), 160, 10); c.A != 0 {
		t.Errorf("background pixel after No background = %v, want transparent", c)
	}
	st.frame()
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "No image", "No background"}, st.width, st.height)
	for _, label := range []string{"Remove", "sky.png"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("panel shows %q after clearing the background", label)
		}
	}
	scrollSettingsToTop(st, "Choose Image…")
	assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
}

func TestBackgroundPickerCancelKeepsState(t *testing.T) {
	picked := make(chan struct{})
	mainPosted := make(chan struct{}, 1)
	parentWin := &mygo.Window{}
	parentCalls := 0
	var pickerParent *mygo.Window
	w := &widget{
		face: faceFlip,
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
	if w.wallpaper.Spec != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after cancel: path=%q background=%v err=%v, want untouched", w.wallpaper.Spec, w.background, w.backgroundErr)
	}
	w2 := &widget{face: faceFlip, lang: langEN}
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
		if got := normalizeWallpaperSpec("  builtin:" + tc.id + "  "); got != "builtin:"+tc.id {
			t.Errorf("normalizeWallpaperSpec(builtin:%s) = %q", tc.id, got)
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
	if got := normalizeWallpaperSpec("builtin:nope"); got != "" {
		t.Errorf("normalizeWallpaperSpec(builtin:nope) = %q, want empty", got)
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
		face:     faceFlip,
		hour12:   true,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
	}
	if !w.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) returned false")
	}
	beach, _ := lookupBuiltinBackground("beach")
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("backgroundPath = %q, want builtin:beach", w.wallpaper.Spec)
	}
	if w.background != beach.Bitmap || w.backgroundErr {
		t.Errorf("after setBuiltinBackground: bitmap=%v err=%v, want preset bitmap and no error", w.background == beach.Bitmap, w.backgroundErr)
	}
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "builtin:beach" {
		t.Errorf("saved = %+v, want one record with builtin:beach", saved)
	}
	if refreshCalls == 0 {
		t.Error("setBuiltinBackground did not notify changed")
	}
	if w.setBuiltinBackground("nope") {
		t.Error("setBuiltinBackground(nope) returned true")
	}
	if w.wallpaper.Spec != "builtin:beach" || w.background != beach.Bitmap || w.backgroundErr {
		t.Errorf("invalid builtin mutated state: path=%q bitmap=%v err=%v", w.wallpaper.Spec, w.background == beach.Bitmap, w.backgroundErr)
	}
	if len(saved) != 1 {
		t.Errorf("invalid builtin saved prefs: %+v", saved)
	}
	w.clearBackground()
	if w.wallpaper.Spec != "" || w.background != nil || w.backgroundErr {
		t.Errorf("after clear: path=%q background=%v err=%v, want cleared", w.wallpaper.Spec, w.background, w.backgroundErr)
	}
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != "" {
		t.Errorf("saved after clear = %+v, want empty background record", saved)
	}
	for _, p := range builtinBackgrounds {
		lw := &widget{face: faceFlip, wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:" + p.ID}}
		if !lw.loadBackground(lw.wallpaper.Spec) {
			t.Fatalf("loadBackground(builtin:%s) returned false", p.ID)
		}
		if lw.background != p.Bitmap || lw.backgroundErr || lw.wallpaper.Spec != "builtin:"+p.ID {
			t.Errorf("loadBackground(builtin:%s): path=%q bitmap=%v err=%v", p.ID, lw.wallpaper.Spec, lw.background == p.Bitmap, lw.backgroundErr)
		}
	}
	bad := &widget{face: faceFlip, wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:nope"}}
	if bad.loadBackground(bad.wallpaper.Spec) {
		t.Error("loadBackground(builtin:nope) succeeded")
	}
	if !bad.backgroundErr || bad.background != nil {
		t.Errorf("after failed builtin load: err=%v background=%v, want error and nil", bad.backgroundErr, bad.background)
	}
}

func TestBuiltinBackgroundRendering(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	beach := &widget{face: faceFlip, hour12: true}
	if !beach.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) returned false")
	}
	beachImg := renderWidgetImage(beach, testSize, now)
	if c := pixelAt(beachImg, 20, 20); c.A != 255 {
		t.Errorf("classic near-corner pixel = %v, want opaque image", c)
	}
	if c := pixelAt(beachImg, 160, 10); c.A != 255 {
		t.Errorf("classic top pixel = %v, want opaque image", c)
	}
	if c := pixelAt(beachImg, 1, 1); c.A != 0 {
		t.Errorf("classic corner pixel = %v, want rounded clip transparency", c)
	}
	forest := &widget{face: faceFlip, hour12: true}
	if !forest.setBuiltinBackground("forest") {
		t.Fatal("setBuiltinBackground(forest) returned false")
	}
	forestImg := renderWidgetImage(forest, testSize, now)
	if pixelAt(beachImg, 160, 10) == pixelAt(forestImg, 160, 10) {
		t.Errorf("beach and forest renders have identical top pixel %v", pixelAt(beachImg, 160, 10))
	}
	if pixelAt(beachImg, 20, 20) == pixelAt(forestImg, 20, 20) {
		t.Errorf("beach and forest renders have identical near-corner pixel %v", pixelAt(beachImg, 20, 20))
	}
	fcx, fcy := liveFaceCenter()
	if pixelAt(beachImg, fcx, fcy) != pixelAt(forestImg, fcx, fcy) {
		t.Errorf("face center pixels beach=%v forest=%v differ, want face drawn above background", pixelAt(beachImg, fcx, fcy), pixelAt(forestImg, fcx, fcy))
	}
	plain := &widget{hour12: true}
	plainImg := renderWidgetImage(plain, testSize, now)
	if c := pixelAt(plainImg, 160, 10); c.A != 0 {
		t.Errorf("no-background top pixel alpha = %d, want transparent", c.A)
	}
	if pixelAt(beachImg, 160, 10) == pixelAt(plainImg, 160, 10) {
		t.Errorf("builtin background render matches no-background top pixel %v", pixelAt(plainImg, 160, 10))
	}
	if c := pixelAt(plainImg, fcx, fcy); c != pixelAt(beachImg, fcx, fcy) {
		t.Errorf("classic face center differs with builtin background: plain=%v beach=%v", c, pixelAt(beachImg, fcx, fcy))
	}
}

func TestBackgroundErrorFitsSettingsPanel(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	good := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	var saved []prefs
	w := &widget{pinned: true, face: faceFlip, lang: langEN, saveLook: func(p prefs) { saved = append(saved, p) }}
	renderBackgroundWidget(t, w, good)
	if w.setBackgroundImage(filepath.Join(dir, "missing.png")) {
		t.Fatal("setBackgroundImage accepted a missing file")
	}
	if !w.backgroundErr {
		t.Fatal("backgroundErr is false after a failed background change")
	}
	st := newSettingsTester(t, w, now)
	openBackgroundSection(st)
	scrollSettingsToTop(st, "Background")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Background", "green.png", "Couldn't load that image.", "No background",
	}, st.width, st.height)
	scrollSettingsToTop(st, "Choose Image…")
	assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
	if _, ok := st.tt.Find("Remove"); ok {
		t.Error("panel shows Remove button")
	}
}
