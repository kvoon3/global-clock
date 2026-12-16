package main

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func prevTestPreviewOpaqueAndDistinct(t *testing.T, img image.Image, r ui.Rect) (opaque, distinct int) {
	t.Helper()
	seen := map[[3]uint8]struct{}{}
	x0, y0 := int(r.X)+12, int(r.Y)+12
	x1, y1 := int(r.X+r.W)-12, int(r.Y+r.H)-12
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			if c.A == 255 {
				opaque++
			}
			seen[[3]uint8{c.R / 8, c.G / 8, c.B / 8}] = struct{}{}
		}
	}
	return opaque, len(seen)
}

func assertPreviousPreviewCard(t *testing.T, st *settingsTester) (ui.Rect, *image.RGBA) {
	t.Helper()
	lang := st.s.w.lang
	tt := st.tt
	width, height := st.width, st.height
	r, ok := tt.Find(lang.tr("settings_face_preview"))
	if !ok {
		t.Fatal("previous preview card not found")
	}
	if r.X < 0 || r.X+r.W > float32(width) || r.Y < 0 || r.Y+r.H > float32(height) {
		t.Fatalf("previous preview card at %.1f..%.1f x %.1f..%.1f outside %dx%d panel", r.X, r.X+r.W, r.Y, r.Y+r.H, width, height)
	}
	contentW := float32(st.width - 2*settingsPad - settingsSidebarW - settingsBodyGap)
	wantW, wantH := facePreviewSizeForWindow(float32(st.height), contentW)
	if math.Abs(float64(r.W-wantW)) > 0.5 || math.Abs(float64(r.H-wantH)) > 0.5 {
		t.Errorf("previous preview rect = %+v, want %.1fx%.1f", r, wantW, wantH)
	}
	img := snapshotRGBA(tt.Image())
	total := (int(r.W) - 24) * (int(r.H) - 24)
	opaque, distinct := prevTestPreviewOpaqueAndDistinct(t, img, r)
	if opaque*100 < total*95 {
		t.Errorf("previous preview opaque pixels = %d of %d, want filled card", opaque, total)
	}
	if distinct < 60 {
		t.Errorf("previous preview distinct colors = %d, want a rendered face", distinct)
	}
	return r, img
}

func assertFooterOrder(t *testing.T, st *settingsTester, hintLabel, prevLabel, saveLabel string) {
	t.Helper()
	hint, ok := st.tt.Find(hintLabel)
	if !ok {
		t.Fatalf("footer hint %q not found", hintLabel)
	}
	prev, ok := st.tt.Find(prevLabel)
	if !ok {
		t.Fatalf("footer previous button %q not found", prevLabel)
	}
	save, ok := st.tt.Find(saveLabel)
	if !ok {
		t.Fatalf("footer save %q not found", saveLabel)
	}
	for _, item := range []struct {
		label string
		r     ui.Rect
	}{{hintLabel, hint}, {prevLabel, prev}, {saveLabel, save}} {
		if item.r.X < 0 || item.r.Y < 0 || item.r.X+item.r.W > float32(st.width) || item.r.Y+item.r.H > float32(st.height) {
			t.Errorf("%q at %.1f..%.1f x %.1f..%.1f outside panel", item.label, item.r.X, item.r.X+item.r.W, item.r.Y, item.r.Y+item.r.H)
		}
	}
	if hint.X+hint.W > prev.X+0.5 {
		t.Errorf("footer hint right %.1f overlaps previous button left %.1f", hint.X+hint.W, prev.X)
	}
	if prev.X+prev.W > save.X+0.5 {
		t.Errorf("footer previous button right %.1f overlaps save left %.1f", prev.X+prev.W, save.X)
	}
}

func previousTargetPrefs(face int, extra func(*prefs)) prefs {
	p := normalizePrefs(prefs{
		Face:        face,
		Pinned:      defaultPinnedPlaces(),
		Wallpapers:  defaultFaceWallpapers(),
		Language:    "en",
		ScriptColor: "auto",
	})
	if extra != nil {
		extra(&p)
	}
	return normalizePrefs(p)
}

func openPreviousPreviewForTarget(t *testing.T, now time.Time, target prefs) (*settingsTester, ui.Rect, *image.RGBA) {
	t.Helper()
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
		previousLook: cloneLookPtr(&target),
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.click("Previous face")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("Previous face button did not open the preview page")
	}
	r, img := assertPreviousPreviewCard(t, st)
	return st, r, img
}

func prevRegionDiffCount(a, b image.Image, r ui.Rect) int {
	x0, y0 := max(0, int(math.Floor(float64(r.X)))), max(0, int(math.Floor(float64(r.Y))))
	x1, y1 := int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pixelAt(a, x, y) != pixelAt(b, x, y) {
				n++
			}
		}
	}
	return n
}

func TestPreviousFacePreviewShowsTargetAndRestoresFaceDraftOnly(t *testing.T) {
	now := defaultSettingsNow()
	t.Run("flip target previews and restores face draft only", func(t *testing.T) {
		var saved []prefs
		refreshCalls := 0
		target := previousTargetPrefs(faceFlip, func(p *prefs) {
			p.Theme = "light"
			p.Hour12 = true
			p.Zone = "tokyo"
			p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
			p.Wallpapers[faceBackgroundScript] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "forest"}
		})
		w := &widget{
			pinned:       defaultPinned,
			face:         faceClassic,
			lang:         langEN,
			systemLang:   langEN,
			theme:        "dark",
			pinnedPlaces: defaultPinnedPlaces(),
			wallpapers:   defaultFaceWallpapers(),
			now:          func(time.Time) time.Time { return now },
			previousLook: cloneLookPtr(&target),
			saveLook:     func(p prefs) { saved = append(saved, p) },
			refresh:      func() { refreshCalls++ },
		}
		baseLook := faceLookSnapshot(w)
		mainTT := ui.NewTesterWith(w.view, 160, 160, ui.TesterOptions{Now: now})
		mainTT.Frame()
		settleSettings(t, mainTT)
		clockBefore := snapshotRGBA(mainTT.Image())
		st := newSettingsTester(t, w, now)
		draft := faceDraftForTest(st)
		st.switchTab("Face")
		st.settle()
		if _, ok := st.tt.Find("Unsaved face changes"); ok {
			t.Error("clean draft shows unsaved hint before preview")
		}
		btn, ok := st.tt.Find("Previous face")
		if !ok || btn.W < 80 || btn.H < 30 {
			t.Fatalf("footer previous button = %+v ok=%v, want compact labeled button", btn, ok)
		}
		st.click("Previous face")
		st.settle()
		if !st.s.previousPreviewOpen || !draft.previousPreviewOpen {
			t.Fatal("Previous face did not open the preview page in draft")
		}
		if st.s.scrollStates["previous-preview"] == nil {
			t.Error("previous preview page has no tracked scroll state")
		}
		for _, label := range []string{"Face style", "Choose Image…", "Classic face"} {
			if hasLabel(st.tt, label) {
				t.Errorf("Face page content %q still shown under previous preview", label)
			}
		}
		for _, label := range []string{
			"Back", "Previous face",
			"Preview the previous face style. Restoring updates only the face draft until you save.",
			"Face: Flip clock", "Background: Beach sunset", "Restore previous face",
		} {
			if !hasLabel(st.tt, label) {
				t.Errorf("previous preview missing %q", label)
			}
		}
		for _, text := range st.tt.Texts() {
			for _, prefix := range []string{"Theme:", "Time zone:", "Time format:", "Font:", "Text style:"} {
				if strings.HasPrefix(text, prefix) {
					t.Errorf("flip previous summary shows non-face line %q", text)
				}
			}
		}
		assertPreviousPreviewCard(t, st)
		if _, ok := st.tt.Find("Previous face"); !ok {
			t.Error("previous preview title not found")
		}
		st.click("Restore previous face")
		st.frame()
		if st.s.previousPreviewOpen || draft.previousPreviewOpen {
			t.Error("restore left previous preview open")
		}
		if draft.face != faceFlip || draft.wallpaper.Spec != builtinBackgroundPrefix+"beach" {
			t.Errorf("restored draft face=%d wallpaper=%+v, want flip beach", draft.face, draft.wallpaper)
		}
		if draft.theme != "dark" || draft.hour12 || draft.place().ID != w.place().ID {
			t.Errorf("restoring previous face changed globals: theme=%q hour12=%v zone=%q", draft.theme, draft.hour12, draft.place().ID)
		}
		if w.face != faceClassic || w.theme != "dark" || !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Errorf("desktop changed before Save: face=%d look=%+v", w.face, faceLookSnapshot(w))
		}
		if len(saved) != 0 {
			t.Errorf("restore persisted before Save: %+v", saved)
		}
		if _, ok := st.tt.Find("Unsaved face changes"); !ok {
			t.Error("footer did not mark restored face as unsaved")
		}
		mainTT.Frame()
		settleSettings(t, mainTT)
		if !rectPixelsEqual(clockBefore, snapshotRGBA(mainTT.Image()), ui.Rect{W: 160, H: 160}) {
			t.Error("main clock changed before Save")
		}
		st.click("Save")
		if len(saved) != 1 || saved[0].Face != faceFlip || saved[0].Wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
			t.Fatalf("Save persisted %+v, want flip with beach background", saved)
		}
		if saved[0].Theme != "dark" || saved[0].Hour12 || saved[0].Zone != "belgrade" {
			t.Errorf("Save persisted non-face globals from previous target: %+v", saved[0])
		}
		if saved[0].Previous == nil || saved[0].Previous.Face != faceClassic {
			t.Errorf("saved previous = %+v, want previous classic face", saved[0].Previous)
		}
		if w.face != faceFlip || w.wallpaper.Spec != builtinBackgroundPrefix+"beach" {
			t.Errorf("desktop after Save face=%d wallpaper=%+v, want flip beach", w.face, w.wallpaper)
		}
		if refreshCalls == 0 {
			t.Error("Save did not refresh main window")
		}
	})
	t.Run("script target shows font and ink summary", func(t *testing.T) {
		target := previousTargetPrefs(faceScript, func(p *prefs) {
			p.Font = "caveat"
			p.ScriptColor = "glass:prism"
			p.Wallpapers[faceBackgroundScript] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
		})
		w := &widget{
			pinned:       defaultPinned,
			face:         faceClassic,
			lang:         langEN,
			systemLang:   langEN,
			pinnedPlaces: defaultPinnedPlaces(),
			wallpapers:   defaultFaceWallpapers(),
			now:          func(time.Time) time.Time { return now },
			previousLook: cloneLookPtr(&target),
			saveLook:     func(prefs) {},
		}
		st := newSettingsTester(t, w, now)
		st.switchTab("Face")
		st.click("Previous face")
		st.settle()
		for _, label := range []string{
			"Face: Handwritten text", "Background: Beach sunset", "Font: Caveat", "Text style: Liquid Glass · Prism",
		} {
			if !hasLabel(st.tt, label) {
				t.Errorf("script previous summary missing %q", label)
			}
		}
		if hasLabel(st.tt, "Theme: Dark") || hasLabel(st.tt, "Time zone: Serbia · Belgrade") {
			t.Error("script previous summary shows global settings lines")
		}
		assertPreviousPreviewCard(t, st)
	})
}

func TestPreviousFacePreviewRendersTargetDifferences(t *testing.T) {
	now := defaultSettingsNow()
	flipBeach := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	flipNoBg := previousTargetPrefs(faceFlip, nil)
	flipLight := previousTargetPrefs(faceFlip, nil)
	scriptForest := previousTargetPrefs(faceScript, func(p *prefs) {
		p.Font = "caveat"
		p.ScriptColor = "gradient:sunset"
		p.Wallpapers[faceBackgroundScript] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "forest"}
	})
	scriptNoBg := previousTargetPrefs(faceScript, nil)
	_, rA, imgA := openPreviousPreviewForTarget(t, now, flipBeach)
	_, _, imgB := openPreviousPreviewForTarget(t, now, flipNoBg)
	_, _, imgC := openPreviousPreviewForTarget(t, now, flipLight)
	_, _, imgE := openPreviousPreviewForTarget(t, now, scriptForest)
	_, _, imgF := openPreviousPreviewForTarget(t, now, scriptNoBg)
	diffA := prevRegionDiffCount(imgA, imgB, rA)
	if diffA < 2000 {
		t.Errorf("flip beach vs no background preview diff = %d, want clearly different", diffA)
	}
	diffE := prevRegionDiffCount(imgE, imgF, rA)
	if diffE < 2000 {
		t.Errorf("script backgrounds preview diff = %d, want clearly different", diffE)
	}
	if prevRegionDiffCount(imgB, imgC, rA) != 0 {
		t.Error("flip previews with no background differ when only old global fields changed")
	}
}

func TestPreviousBaselineVsRememberedTarget(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	remembered := previousTargetPrefs(faceClassic, nil)
	w := &widget{
		pinned:       defaultPinned,
		face:         faceFlip,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&remembered),
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.click("Handwritten text")
	if !st.s.hasUnsavedChanges() {
		t.Fatal("face change did not mark dirty")
	}
	target, ok := st.s.previousTarget()
	if !ok || target.Face != faceFlip {
		t.Fatalf("dirty target = %+v ok=%v, want baseline flip", target, ok)
	}
	st.click("Previous face")
	st.settle()
	if !hasLabel(st.tt, "Face: Flip clock") {
		t.Error("dirty previous preview did not show baseline flip")
	}
	st.click("Restore previous face")
	st.frame()
	if st.s.w.face != faceFlip || st.s.hasUnsavedChanges() {
		t.Errorf("restore baseline: draft face=%d dirty=%v, want flip clean", st.s.w.face, st.s.hasUnsavedChanges())
	}
	target, ok = st.s.previousTarget()
	if !ok || target.Face != faceClassic {
		t.Fatalf("clean target = %+v ok=%v, want remembered classic", target, ok)
	}
	st.click("Previous face")
	st.settle()
	if !hasLabel(st.tt, "Face: Classic face") {
		t.Error("clean previous preview did not show remembered classic")
	}
	st.click("Restore previous face")
	st.frame()
	if st.s.w.face != faceClassic || !st.s.hasUnsavedChanges() {
		t.Errorf("restore remembered: draft face=%d dirty=%v, want classic dirty", st.s.w.face, st.s.hasUnsavedChanges())
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Face != faceClassic || saved[0].Previous == nil || saved[0].Previous.Face != faceFlip {
		t.Fatalf("saved = %+v, want classic with previous flip", saved)
	}
}

func TestPreviousFaceButtonDisabledAndEmptyState(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found without a previous target")
	}
	idle := snapshotRGBA(st.tt.Image())
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	hovered := snapshotRGBA(st.tt.Image())
	above := ui.Rect{X: 0, Y: btn.Y - settingsPreviousHoverCardH - settingsPreviousHoverGap - 8, W: float32(st.width), H: settingsPreviousHoverCardH + settingsPreviousHoverGap}
	if d := prevRegionDiffCount(idle, hovered, above); d != 0 {
		t.Errorf("disabled previous button drew hover preview (%d changed pixels)", d)
	}
	st.tt.ClickAt(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	if st.s.previousPreviewOpen {
		t.Error("disabled previous button opened preview")
	}
}

func TestPreviousFaceFooterHoverPreview(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.Move(4, 4)
	st.frame()
	idle := snapshotRGBA(st.tt.Image())
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found")
	}
	above := ui.Rect{X: 0, Y: max(0, btn.Y-settingsPreviousHoverCardH-settingsPreviousHoverGap-10), W: float32(st.width), H: settingsPreviousHoverCardH + settingsPreviousHoverGap + 4}
	if d := prevRegionDiffCount(idle, idle, above); d != 0 {
		t.Fatal("sanity diff failed")
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.tt.Advance(80 * time.Millisecond)
	hovered := snapshotRGBA(st.tt.Image())
	if d := prevRegionDiffCount(idle, hovered, above); d < 4000 {
		t.Errorf("hover preview changed only %d pixels above button, want floating preview card", d)
	}
	cardMid := ui.Rect{X: btn.X + btn.W/2 - settingsPreviousHoverW/2 + 24, Y: btn.Y - settingsPreviousHoverGap - settingsPreviousHoverCardH/2 - 12, W: settingsPreviousHoverW - 48, H: settingsPreviousHoverPreviewH - 36}
	if d := prevRegionDiffCount(idle, hovered, cardMid); d < 2000 {
		t.Errorf("hover preview card body changed %d pixels, want rendered face preview", d)
	}
	st.tt.Move(4, 4)
	st.tt.Advance(160 * time.Millisecond)
	st.frame()
	after := snapshotRGBA(st.tt.Image())
	if d := prevRegionDiffCount(idle, after, above); d != 0 {
		t.Errorf("hover preview did not disappear after leaving button (%d changed pixels)", d)
	}
	below := ui.Rect{X: 0, Y: btn.Y - 2, W: float32(st.width), H: 4}
	if d := prevRegionDiffCount(idle, after, below); d != 0 {
		t.Errorf("hover preview left pixels near the button after the exit (%d changed pixels)", d)
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.click("Previous face")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("clicking previous button did not open preview page")
	}
}

func TestPreviousFaceFooterHoverCardEnterRamp(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.Move(4, 4)
	st.frame()
	idle := snapshotRGBA(st.tt.Image())
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found")
	}
	card := ui.Rect{
		X: btn.X + btn.W/2 - settingsPreviousHoverW/2,
		Y: btn.Y - settingsPreviousHoverGap - settingsPreviousHoverCardH,
		W: settingsPreviousHoverW,
		H: settingsPreviousHoverCardH,
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.tt.Advance(30 * time.Millisecond)
	early := snapshotRGBA(st.tt.Image())
	earlyDiff := prevRegionDiffCount(idle, early, card)
	if earlyDiff == 0 {
		t.Error("card region unchanged 30ms into the enter transition")
	}
	st.tt.Advance(200 * time.Millisecond)
	settled := snapshotRGBA(st.tt.Image())
	settledDiff := prevRegionDiffCount(idle, settled, card)
	if settledDiff <= earlyDiff {
		t.Errorf("enter ramp: settled diff %d not above the 30ms diff %d", settledDiff, earlyDiff)
	}
	st.frame()
	again := snapshotRGBA(st.tt.Image())
	if d := prevRegionDiffCount(settled, again, card); d != 0 {
		t.Errorf("card region changed %d pixels after the enter settled, want two identical frames", d)
	}
}

func TestPreviousFaceFooterHoverCardExitSettlesToIdle(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.Move(4, 4)
	st.frame()
	idle := snapshotRGBA(st.tt.Image())
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found")
	}
	card := ui.Rect{
		X: btn.X + btn.W/2 - settingsPreviousHoverW/2,
		Y: btn.Y - settingsPreviousHoverGap - settingsPreviousHoverCardH,
		W: settingsPreviousHoverW,
		H: settingsPreviousHoverCardH,
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.tt.Advance(200 * time.Millisecond)
	settled := snapshotRGBA(st.tt.Image())
	if prevRegionDiffCount(idle, settled, card) == 0 {
		t.Fatal("card region unchanged while hovered")
	}
	st.tt.Move(4, 4)
	st.frame()
	st.tt.Advance(60 * time.Millisecond)
	mid := snapshotRGBA(st.tt.Image())
	if d := prevRegionDiffCount(settled, mid, card); d == 0 {
		t.Error("mid-exit frame identical to the settled hover frame")
	}
	if d := prevRegionDiffCount(idle, mid, card); d == 0 {
		t.Error("mid-exit frame identical to the idle frame")
	}
	st.tt.Advance(200 * time.Millisecond)
	st.frame()
	after := snapshotRGBA(st.tt.Image())
	if d := prevRegionDiffCount(idle, after, card); d != 0 {
		t.Errorf("card region still %d pixels from idle after the exit", d)
	}
	above := ui.Rect{X: 0, Y: max(0, btn.Y-settingsPreviousHoverCardH-settingsPreviousHoverGap-10), W: float32(st.width), H: settingsPreviousHoverCardH + settingsPreviousHoverGap + 4}
	if d := prevRegionDiffCount(idle, after, above); d != 0 {
		t.Errorf("above band still %d pixels from idle after the exit", d)
	}
}

func TestPreviousFaceFooterHoverCardGapBand(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.Move(4, 4)
	st.frame()
	idle := snapshotRGBA(st.tt.Image())
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found")
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.tt.Advance(200 * time.Millisecond)
	hovered := snapshotRGBA(st.tt.Image())
	lower := ui.Rect{X: 0, Y: btn.Y - 5, W: float32(st.width), H: 4}
	if d := prevRegionDiffCount(idle, hovered, lower); d != 0 {
		t.Errorf("hover card drew %d pixels in the lower half of the gap", d)
	}
}

func TestPreviousHoverCardAnimatesDynamicBackground(t *testing.T) {
	base := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "live:aurora"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, base)
	btn, ok := st.tt.Find("Previous face")
	if !ok {
		t.Fatal("Previous face button not found")
	}
	st.tt.Move(btn.X+btn.W/2, btn.Y+btn.H/2)
	st.frame()
	st.tt.Advance(200 * time.Millisecond)
	first := snapshotRGBA(st.tt.Image())
	st.tt.Advance(280 * time.Millisecond)
	second := snapshotRGBA(st.tt.Image())
	preview := ui.Rect{
		X: btn.X + btn.W/2 - settingsPreviousHoverW/2 + settingsPreviousHoverPad,
		Y: btn.Y - settingsPreviousHoverGap - settingsPreviousHoverCardH + settingsPreviousHoverPad + settingsPreviousHoverLabelH + settingsPreviousHoverLabelGap,
		W: settingsPreviousHoverW - 2*settingsPreviousHoverPad,
		H: settingsPreviousHoverPreviewH,
	}
	if d := prevRegionDiffCount(first, second, preview); d < 200 {
		t.Errorf("hover card preview changed %d pixels over 280ms, want animated background", d)
	}
}

func TestPreviousFaceDynamicPreviewAnimates(t *testing.T) {
	base := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "live:aurora"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	s := newSettingsWindow(w, nil)
	view := func(c *ui.Context) {
		pv := s.previewWidgetFor(target)
		st := s.previousPreviewState(pv, c)
		if !st.animate || !st.bg.dynamic {
			t.Errorf("previous preview state animate=%v dynamic=%v, want animated dynamic background", st.animate, st.bg.dynamic)
		}
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			drawFacePreviewSurface(p, r, 0, st)
		})
	}
	tt := ui.NewTesterWith(view, 96, 60, ui.TesterOptions{Now: base})
	if !tt.FramePending() {
		t.Fatal("dynamic previous preview did not request animation frames")
	}
	r := ui.Rect{W: 96, H: 60}
	first := snapshotRGBA(tt.Image())
	tt.Advance(280 * time.Millisecond)
	second := snapshotRGBA(tt.Image())
	if d := prevRegionDiffCount(first, second, r); d < 200 {
		t.Errorf("dynamic previous preview changed %d pixels over 280ms, want animated background", d)
	}
}

func TestPreviousFaceChineseAndFooterLayout(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, func(p *prefs) {
		p.Wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"}
	})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langZH,
		systemLang:   langZH,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowH, now)
	st.switchTab("表盘")
	btn, ok := st.tt.Find("返回上一次表盘")
	if !ok || btn.W < 100 || btn.H < 30 {
		t.Fatalf("Chinese previous button = %+v ok=%v", btn, ok)
	}
	if hasLabel(st.tt, "返回上一次设置") {
		t.Error("old Chinese previous label still shown")
	}
	st.click("返回上一次表盘")
	st.settle()
	for _, label := range []string{
		"上一次表盘", "预览上一次表盘样式。恢复后仅更新表盘草稿，保存后才会应用。",
		"表盘：翻页时钟", "背景：海滩日落", "恢复上一次表盘",
	} {
		if !hasLabel(st.tt, label) {
			t.Errorf("Chinese previous preview missing %q", label)
		}
	}
	assertPreviousPreviewCard(t, st)
}

func TestPreviousFaceControlOpensFromOtherTab(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceFlip, nil)
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	if st.s.w.settingsTab != settingsTabGeneral {
		t.Fatalf("initial tab = %d, want general", st.s.w.settingsTab)
	}
	st.click("Previous face")
	st.settle()
	if st.s.w.settingsTab != settingsTabFace || !st.s.previousPreviewOpen {
		t.Fatalf("previous control from General: tab=%d open=%v, want face tab preview", st.s.w.settingsTab, st.s.previousPreviewOpen)
	}
	if !hasLabel(st.tt, "Face: Flip clock") {
		t.Error("previous preview page not shown from General shortcut")
	}
	st.click("Back")
	st.frame()
	if st.s.previousPreviewOpen || st.s.w.settingsTab != settingsTabFace {
		t.Errorf("Back from previous preview: open=%v tab=%d, want face page", st.s.previousPreviewOpen, st.s.w.settingsTab)
	}
	if !hasLabel(st.tt, "Face style") {
		t.Error("Back did not return to Face page")
	}
}

func TestFaceScrollPreservedAcrossPreviousPreviewAndPicker(t *testing.T) {
	now := defaultSettingsNow()
	target := previousTargetPrefs(faceClassic, nil)
	w := &widget{
		pinned:       defaultPinned,
		face:         faceScript,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.settle()
	styleState := st.s.scrollState("face-style")
	if styleState.MaxY < 120 {
		t.Fatalf("style scroll MaxY = %.1f, want scrollable style page", styleState.MaxY)
	}
	x := float32(settingsPad + settingsSidebarW + settingsBodyGap + settingsContentW/2)
	for i := 0; i < 10; i++ {
		r, ok := st.tt.Find("Custom…")
		if ok && r.Y >= 350 && r.Y+r.H <= float32(st.height-settingsPad-settingsFooterH-4) {
			break
		}
		st.tt.Scroll(x, 540, 0, 200)
		st.frame()
	}
	if r, ok := st.tt.Find("Custom…"); !ok || r.Y < 330 || r.Y+r.H > float32(st.height-settingsPad-settingsFooterH) {
		t.Fatalf("Custom… not revealed in style scroll: %+v ok=%v", r, ok)
	}
	scrollY := styleState.Y
	if scrollY < 150 {
		t.Fatalf("style scroll Y = %.1f after scrolling, want > 150", scrollY)
	}
	st.tt.Move(4, 4)
	st.click("Previous face")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("previous preview did not open")
	}
	st.click("Back")
	st.frame()
	if math.Abs(float64(st.s.scrollState("face-style").Y-scrollY)) > 0.5 {
		t.Errorf("style scroll Y = %.1f after previous preview, want %.1f", st.s.scrollState("face-style").Y, scrollY)
	}
	st.click("Custom…")
	st.frame()
	if !st.s.w.pickerOpen {
		t.Fatal("Custom color did not open picker")
	}
	pickerState := st.s.scrollState("face-picker")
	if pickerState.MaxY <= 0 {
		t.Errorf("picker scroll MaxY = %.1f, want scrollable picker in fixed preview layout", pickerState.MaxY)
	}
	st.click("Back")
	st.frame()
	if st.s.w.pickerOpen {
		t.Fatal("Back did not close picker")
	}
	if math.Abs(float64(st.s.scrollState("face-style").Y-scrollY)) > 0.5 {
		t.Errorf("style scroll Y = %.1f after picker, want preserved %.1f", st.s.scrollState("face-style").Y, scrollY)
	}
}
