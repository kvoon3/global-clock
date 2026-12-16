package main

import (
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func prevTestRegionDiff(a, b image.Image, ra, rb ui.Rect) int {
	w := int(math.Min(float64(ra.W), float64(rb.W)))
	h := int(math.Min(float64(ra.H), float64(rb.H)))
	n := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if pixelAt(a, int(ra.X)+x, int(ra.Y)+y) != pixelAt(b, int(rb.X)+x, int(rb.Y)+y) {
				n++
			}
		}
	}
	return n
}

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
	lang := st.w.lang
	if st.s != nil && st.s.w != nil {
		lang = st.s.w.lang
	}
	tt := st.tt
	width, height := st.width, st.height
	r, ok := tt.Find(lang.tr("settings_face_preview"))
	if !ok {
		t.Fatal("previous preview card not found")
	}
	if r.X < 0 || r.X+r.W > float32(width) || r.Y < 0 || r.Y+r.H > float32(height) {
		t.Fatalf("previous preview card at %.1f..%.1f x %.1f..%.1f outside %dx%d panel", r.X, r.X+r.W, r.Y, r.Y+r.H, width, height)
	}
	if math.Abs(float64(r.W-float32(settingsContentW))) > 0.5 || math.Abs(float64(r.H-settingsFacePreviewH)) > 0.5 {
		t.Errorf("previous preview rect = %+v, want %dx%d", r, settingsContentW, settingsFacePreviewH)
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

func assertFooterOrder(t *testing.T, st *settingsTester, hintLabel, chipLabel, saveLabel string) {
	t.Helper()
	hint, ok := st.tt.Find(hintLabel)
	if !ok {
		t.Fatalf("footer hint %q not found", hintLabel)
	}
	chip, ok := st.tt.Find(chipLabel)
	if !ok {
		t.Fatalf("footer previous chip %q not found", chipLabel)
	}
	save, ok := st.tt.Find(saveLabel)
	if !ok {
		t.Fatalf("footer save %q not found", saveLabel)
	}
	for _, item := range []struct {
		label string
		r     ui.Rect
	}{{hintLabel, hint}, {chipLabel, chip}, {saveLabel, save}} {
		if item.r.X < 0 || item.r.Y < 0 || item.r.X+item.r.W > float32(st.width) || item.r.Y+item.r.H > float32(st.height) {
			t.Errorf("%q at %.1f..%.1f x %.1f..%.1f outside panel", item.label, item.r.X, item.r.X+item.r.W, item.r.Y, item.r.Y+item.r.H)
		}
	}
	if hint.X+hint.W > chip.X+0.5 {
		t.Errorf("footer hint right %.1f overlaps chip left %.1f", hint.X+hint.W, chip.X)
	}
	if chip.X+chip.W > save.X+0.5 {
		t.Errorf("footer chip right %.1f overlaps save left %.1f", chip.X+chip.W, save.X)
	}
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
	st.click("Previous settings")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("Previous settings chip did not open the preview page")
	}
	r, img := assertPreviousPreviewCard(t, st)
	return st, r, img
}

func renderPreviousChip(t *testing.T, now time.Time, target *prefs) (ui.Rect, *image.RGBA) {
	t.Helper()
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
		previousLook: cloneLookPtr(target),
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.settle()
	r, ok := st.tt.Find("Previous settings")
	if !ok {
		t.Fatal("Previous settings chip not found")
	}
	return r, snapshotRGBA(st.tt.Image())
}

func TestPreviousSettingsPreviewShowsTargetAndRestoresDraft(t *testing.T) {
	now := defaultSettingsNow()
	t.Run("flip target previews and restores draft only", func(t *testing.T) {
		var saved []prefs
		refreshCalls := 0
		target := normalizePrefs(prefs{
			Face: faceFlip, Theme: "dark", Hour12: true, Zone: "tokyo", Language: "en",
			Wallpapers: faceWallpapers{
				faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"},
				faceBackgroundScript: {Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "forest"},
			},
		})
		w := &widget{
			pinned:       defaultPinned,
			face:         faceClassic,
			lang:         langEN,
			systemLang:   langEN,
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
		if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
			t.Error("clean draft shows unsaved hint before preview")
		}
		chip, ok := st.tt.Find("Previous settings")
		if !ok || chip.W < 100 || chip.H < 30 {
			t.Fatalf("footer previous chip = %+v ok=%v, want compact visual chip", chip, ok)
		}
		st.click("Previous settings")
		st.settle()
		if !st.s.previousPreviewOpen || !draft.previousPreviewOpen {
			t.Fatal("Previous settings did not open the preview page in draft")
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
			"Back", "Previous settings",
			"Preview the settings you can return to. Restoring updates only this draft until you save.",
			"Face: Flip clock", "Theme: Dark", "Time zone: Japan · Tokyo", "Time format: 12-hour",
			"Background: Beach sunset", "Restore previous settings",
		} {
			if !hasLabel(st.tt, label) {
				t.Errorf("previous preview missing %q", label)
			}
		}
		for _, text := range st.tt.Texts() {
			if strings.HasPrefix(text, "Font:") || strings.HasPrefix(text, "Text style:") {
				t.Errorf("flip previous summary shows hand/ink line %q", text)
			}
		}
		if _, ok := st.tt.Find("Previous settings"); !ok {
			t.Error("previous preview title not found")
		}
		assertPreviousPreviewCard(t, st)
		if hasLabel(st.tt, "Restore previous settings") == false {
			t.Error("restore button missing from preview page")
		}
		if draft.face != faceClassic || w.face != faceClassic || !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Error("opening previous preview changed the draft or base look")
		}
		if saved != nil || refreshCalls != 0 {
			t.Errorf("opening preview saved=%+v refreshed=%d, want nothing", saved, refreshCalls)
		}
		assertFaceClockFrozen(t, mainTT, clockBefore, now)
		st.click("Back")
		st.settle()
		if st.s.previousPreviewOpen || draft.previousPreviewOpen {
			t.Error("Back did not close the previous preview page")
		}
		if draft.face != faceClassic || w.face != faceClassic || !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Error("Back from previous preview changed the look")
		}
		if !hasLabel(st.tt, "Face style") {
			t.Error("Face page missing after Back from previous preview")
		}
		if len(saved) != 0 {
			t.Errorf("saved = %+v after Back, want nothing", saved)
		}
		st.click("Previous settings")
		st.settle()
		st.click("Restore previous settings")
		st.settle()
		if st.s.previousPreviewOpen || draft.previousPreviewOpen {
			t.Error("Restore previous settings did not close the preview page")
		}
		if draft.settingsTab != settingsTabFace {
			t.Errorf("draft settingsTab = %d after restore, want Face", draft.settingsTab)
		}
		if draft.face != faceFlip || draft.theme != "dark" || !draft.hour12 || draft.place().ID != "tokyo" {
			t.Errorf("draft look after restore = face %d theme %q hour12 %v zone %q", draft.face, draft.theme, draft.hour12, draft.place().ID)
		}
		if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
			draft.wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
			t.Errorf("draft wallpapers after restore = %+v", draft.wallpapers)
		}
		if !st.s.hasUnsavedChanges() {
			t.Error("restored previous look should be an unsaved draft until Save")
		}
		if w.face != faceClassic || w.theme != "" || w.hour12 || !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Error("restoring previous settings mutated the base widget before Save")
		}
		if len(saved) != 0 || refreshCalls != 0 {
			t.Errorf("restore saved=%+v refreshed=%d before Save, want nothing", saved, refreshCalls)
		}
		assertFaceClockFrozen(t, mainTT, clockBefore, now)
		if !hasLabel(st.tt, "Previewing unsaved changes") {
			t.Error("restored draft not marked as unsaved preview")
		}
		if !hasLabel(st.tt, "Face style") {
			t.Error("restore did not return to the Face page")
		}
		assertFooterOrder(t, st, "Previewing unsaved changes", "Previous settings", "Save")
		if _, ok := st.tt.Find("Previous settings"); !ok {
			t.Error("footer previous chip missing on restored Face page")
		}
		st.click("Save")
		st.settle()
		if len(saved) != 1 {
			t.Fatalf("saved records = %d after Save, want 1", len(saved))
		}
		if w.face != faceFlip || w.theme != "dark" || !w.hour12 || w.place().ID != "tokyo" {
			t.Errorf("base look after Save = face %d theme %q hour12 %v zone %q", w.face, w.theme, w.hour12, w.place().ID)
		}
		if w.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
			w.wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
			t.Errorf("base wallpapers after Save = %+v", w.wallpapers)
		}
		if saved[0].Previous == nil || saved[0].Previous.Face != faceClassic {
			t.Errorf("saved previous = %+v, want classic baseline", saved[0].Previous)
		}
		if refreshCalls == 0 {
			t.Error("Save did not refresh the main clock")
		}
		if hasLabel(st.tt, "Previewing unsaved changes") {
			t.Error("unsaved hint still shown after Save")
		}
		mainTT.Frame()
		settleSettings(t, mainTT)
		if rectPixelsEqual(clockBefore, snapshotRGBA(mainTT.Image()), ui.Rect{X: 0, Y: 0, W: 160, H: 160}) {
			t.Error("main clock did not update after Save")
		}
	})
	t.Run("script target shows font and ink summary", func(t *testing.T) {
		target := normalizePrefs(prefs{
			Face: faceScript, Theme: "dark", Hour12: false, Zone: "shanghai", Language: "en",
			Font: "caveat", ScriptColor: "#ef4444",
			Wallpapers: faceWallpapers{
				faceBackgroundFlip:   defaultWallpaperConfig(),
				faceBackgroundScript: {Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "forest"},
			},
		})
		w := &widget{
			pinned:       defaultPinned,
			face:         faceClassic,
			lang:         langEN,
			systemLang:   langEN,
			now:          func(time.Time) time.Time { return now },
			previousLook: cloneLookPtr(&target),
			saveLook:     func(prefs) {},
		}
		st := newSettingsTester(t, w, now)
		st.switchTab("Face")
		st.click("Previous settings")
		st.settle()
		for _, label := range []string{
			"Face: Handwritten text", "Theme: Dark", "Time zone: China · Shanghai", "Time format: 24-hour",
			"Background: Forest light", "Font: Caveat", "Text style: Solid · Red",
			"Restore previous settings",
		} {
			if !hasLabel(st.tt, label) {
				t.Errorf("script previous preview missing %q", label)
			}
		}
		if got := scriptInkSummary(langEN, "gradient:ocean"); got != "Gradient · Ocean" {
			t.Errorf("gradient ink summary = %q, want Gradient · Ocean", got)
		}
		if got := scriptInkSummary(langZH, "glass:prism"); got != "液态玻璃 · 虹彩" {
			t.Errorf("glass ink summary = %q, want 液态玻璃 · 虹彩", got)
		}
		if got := scriptInkSummary(langEN, ""); got != "Solid · Black / White" {
			t.Errorf("auto ink summary = %q, want Solid · Black / White", got)
		}
		assertPreviousPreviewCard(t, st)
		st.click("Back")
		st.settle()
		if faceDraftForTest(st).face != faceClassic || w.face != faceClassic {
			t.Error("script previous Back changed the look")
		}
	})
}

func TestPreviousSettingsPreviewRendersTargetDifferences(t *testing.T) {
	now := defaultSettingsNow()
	flipBeach := normalizePrefs(prefs{
		Face: faceFlip, Theme: "dark", Zone: "belgrade",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Spec: builtinBackgroundPrefix + "beach"},
			faceBackgroundScript: defaultWallpaperConfig(),
		},
	})
	flipNoBg := normalizePrefs(prefs{
		Face: faceFlip, Theme: "dark", Zone: "belgrade",
		Wallpapers: defaultFaceWallpapers(),
	})
	flipLight := normalizePrefs(prefs{
		Face: faceFlip, Theme: "light", Zone: "belgrade",
		Wallpapers: defaultFaceWallpapers(),
	})
	classicLight := normalizePrefs(prefs{
		Face: faceClassic, Theme: "light", Zone: "belgrade",
		Wallpapers: defaultFaceWallpapers(),
	})
	scriptForest := normalizePrefs(prefs{
		Face: faceScript, Theme: "dark", Zone: "belgrade", Font: "caveat", ScriptColor: "#ef4444",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   defaultWallpaperConfig(),
			faceBackgroundScript: {Spec: builtinBackgroundPrefix + "forest"},
		},
	})
	scriptNoBg := normalizePrefs(prefs{
		Face: faceScript, Theme: "dark", Zone: "belgrade", Font: "caveat", ScriptColor: "#ef4444",
		Wallpapers: defaultFaceWallpapers(),
	})
	_, rA, imgA := openPreviousPreviewForTarget(t, now, flipBeach)
	_, rB, imgB := openPreviousPreviewForTarget(t, now, flipNoBg)
	_, rC, imgC := openPreviousPreviewForTarget(t, now, flipLight)
	_, rD, imgD := openPreviousPreviewForTarget(t, now, classicLight)
	_, rE, imgE := openPreviousPreviewForTarget(t, now, scriptForest)
	_, rF, imgF := openPreviousPreviewForTarget(t, now, scriptNoBg)
	for name, r := range map[string]ui.Rect{"flip beach": rA, "flip no bg": rB, "flip light": rC, "classic light": rD, "script forest": rE, "script no bg": rF} {
		if math.Abs(float64(r.X-rA.X)) > 0.5 || math.Abs(float64(r.Y-rA.Y)) > 0.5 || math.Abs(float64(r.W-rA.W)) > 0.5 || math.Abs(float64(r.H-rA.H)) > 0.5 {
			t.Errorf("previous preview rect for %s = %+v, want stable layout %+v", name, r, rA)
		}
	}
	if n := prevTestRegionDiff(imgA, imgB, rA, rB); n < 2000 {
		t.Errorf("flip preview background diff = %d pixels, want beach background visible", n)
	}
	if n := prevTestRegionDiff(imgB, imgC, rB, rC); n < 2000 {
		t.Errorf("flip preview theme diff = %d pixels, want dark theme rendering distinct", n)
	}
	if n := prevTestRegionDiff(imgC, imgD, rC, rD); n < 2000 {
		t.Errorf("preview face diff = %d pixels, want flip and classic previews distinct", n)
	}
	if n := prevTestRegionDiff(imgE, imgF, rE, rF); n < 2000 {
		t.Errorf("script preview background diff = %d pixels, want forest background visible", n)
	}
}

func TestPreviousSettingsBaselineVsRememberedTarget(t *testing.T) {
	now := defaultSettingsNow()
	remembered := normalizePrefs(prefs{Face: faceClassic, Theme: "light", Zone: "tokyo", Language: "en"})
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&remembered),
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.settle()
	st.click("Previous settings")
	st.settle()
	if !hasLabel(st.tt, "Face: Classic face") || !hasLabel(st.tt, "Theme: Light") || !hasLabel(st.tt, "Time zone: Japan · Tokyo") {
		t.Error("clean draft previous preview should show the remembered classic look")
	}
	rememberedRect, rememberedImg := assertPreviousPreviewCard(t, st)
	st.click("Back")
	st.settle()
	if draft.face != faceFlip {
		t.Fatalf("draft face = %d after Back, want flip", draft.face)
	}
	bringFaceLabelIntoView(st, "Handwritten face")
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten || w.face != faceFlip || len(saved) != 0 {
		t.Fatalf("draft face=%d base face=%d saved=%+v after Handwritten face", draft.face, w.face, saved)
	}
	st.click("Previous settings")
	st.settle()
	if !hasLabel(st.tt, "Face: Flip clock") || !hasLabel(st.tt, "Theme: System") || !hasLabel(st.tt, "Background: No image") {
		t.Error("dirty draft previous preview should show the saved baseline flip look")
	}
	baselineRect, baselineImg := assertPreviousPreviewCard(t, st)
	if n := prevTestRegionDiff(rememberedImg, baselineImg, rememberedRect, baselineRect); n < 1000 {
		t.Errorf("baseline vs remembered previous previews differ by %d pixels, want distinct looks", n)
	}
	st.click("Back")
	st.settle()
	if draft.face != faceHandwritten || w.face != faceFlip {
		t.Errorf("Back from baseline preview changed look: draft=%d base=%d", draft.face, w.face)
	}
	st.click("Previous settings")
	st.settle()
	st.click("Restore previous settings")
	st.settle()
	if draft.face != faceFlip || st.s.hasUnsavedChanges() || w.face != faceFlip || len(saved) != 0 {
		t.Fatalf("restoring baseline flip failed: draft face=%d dirty=%v base face=%d saved=%+v", draft.face, st.s.hasUnsavedChanges(), w.face, saved)
	}
	st.click("Previous settings")
	st.settle()
	if !hasLabel(st.tt, "Face: Classic face") {
		t.Error("clean draft should preview remembered classic look again after restoring baseline")
	}
	st.click("Restore previous settings")
	st.settle()
	if draft.face != faceClassic || !st.s.hasUnsavedChanges() || w.face != faceFlip || len(saved) != 0 {
		t.Fatalf("restoring remembered classic failed: draft face=%d dirty=%v base face=%d saved=%+v", draft.face, st.s.hasUnsavedChanges(), w.face, saved)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].Face != faceClassic || saved[0].Previous == nil || saved[0].Previous.Face != faceFlip {
		t.Fatalf("saved after recommitting = %+v, want classic with previous flip", saved)
	}
	if w.face != faceClassic {
		t.Errorf("base face = %d after Save, want classic", w.face)
	}
}

func TestPreviousSettingsChipDisabledAndEmptyState(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.settle()
	chip, ok := st.tt.Find("Previous settings")
	if !ok {
		t.Fatal("Previous settings chip not found without a previous target")
	}
	st.tt.ClickAt(chip.X+chip.W/2, chip.Y+chip.H/2)
	st.frame()
	st.settle()
	if st.s.previousPreviewOpen || draft.previousPreviewOpen {
		t.Error("disabled previous chip opened the preview page")
	}
	if hasLabel(st.tt, "Restore previous settings") || hasLabel(st.tt, "No previous settings yet.") {
		t.Error("disabled previous chip showed preview page content")
	}
	st.switchTab("General")
	st.click("Dark")
	st.settle()
	st.switchTab("Face")
	st.settle()
	draft = faceDraftForTest(st)
	if draft.theme != "dark" || w.theme != "" {
		t.Fatalf("draft theme=%q base theme=%q after Dark, want draft only", draft.theme, w.theme)
	}
	st.click("Previous settings")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("enabled previous chip did not open the preview page")
	}
	if !hasLabel(st.tt, "Face: Classic face") || !hasLabel(st.tt, "Theme: System") {
		t.Error("dirty draft previous preview missing baseline look summary")
	}
	st.click("Back")
	st.settle()
	if draft.theme != "dark" || w.theme != "" {
		t.Errorf("Back changed draft/base theme: draft=%q base=%q", draft.theme, w.theme)
	}

	w2 := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(prefs) {},
	}
	st2 := newSettingsTester(t, w2, now)
	st2.switchTab("Face")
	st2.settle()
	if _, ok := st2.tt.Find("Previous settings"); !ok {
		t.Fatal("empty-state chip not found")
	}
	st2.s.previousPreviewOpen = true
	faceDraftForTest(st2).previousPreviewOpen = true
	st2.frame()
	st2.settle()
	for _, label := range []string{"Back", "Previous settings", "No previous settings yet."} {
		if !hasLabel(st2.tt, label) {
			t.Errorf("empty previous preview missing %q", label)
		}
	}
	if hasLabel(st2.tt, "Restore previous settings") {
		t.Error("empty previous preview shows restore button")
	}
	for _, text := range st2.tt.Texts() {
		if strings.HasPrefix(text, "Face:") || strings.HasPrefix(text, "Theme:") {
			t.Errorf("empty previous preview shows summary line %q", text)
		}
	}
	st2.click("Back")
	st2.settle()
	if st2.s.previousPreviewOpen || faceDraftForTest(st2).previousPreviewOpen {
		t.Error("Back from empty previous preview did not close it")
	}
	if !hasLabel(st2.tt, "Face style") {
		t.Error("Face page missing after Back from empty previous preview")
	}
}

func TestPreviousSettingsFooterChipThumbnail(t *testing.T) {
	now := defaultSettingsNow()
	classicLight := normalizePrefs(prefs{Face: faceClassic, Theme: "light"})
	classicDark := normalizePrefs(prefs{Face: faceClassic, Theme: "dark"})
	flipNoBg := normalizePrefs(prefs{Face: faceFlip, Theme: "dark"})
	flipBeach := normalizePrefs(prefs{
		Face: faceFlip, Theme: "dark",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Spec: builtinBackgroundPrefix + "beach"},
			faceBackgroundScript: defaultWallpaperConfig(),
		},
	})
	rOff, imgOff := renderPreviousChip(t, now, nil)
	rLight, imgLight := renderPreviousChip(t, now, &classicLight)
	rDark, imgDark := renderPreviousChip(t, now, &classicDark)
	rFlip, imgFlip := renderPreviousChip(t, now, &flipNoBg)
	rBeach, imgBeach := renderPreviousChip(t, now, &flipBeach)
	for name, r := range map[string]ui.Rect{"light": rLight, "dark": rDark, "flip": rFlip, "beach": rBeach} {
		if math.Abs(float64(r.W-rOff.W)) > 0.5 || math.Abs(float64(r.H-rOff.H)) > 0.5 {
			t.Errorf("chip %s size = %.1fx%.1f, want stable %.1fx%.1f", name, r.W, r.H, rOff.W, rOff.H)
		}
	}
	if n := prevTestRegionDiff(imgOff, imgLight, rOff, rLight); n < 120 {
		t.Errorf("disabled chip vs target thumbnail diff = %d pixels, want mini preview", n)
	}
	if n := prevTestRegionDiff(imgLight, imgDark, rLight, rDark); n < 120 {
		t.Errorf("theme-aware chip thumbnail diff = %d pixels, want light/dark mini previews distinct", n)
	}
	if n := prevTestRegionDiff(imgFlip, imgBeach, rFlip, rBeach); n < 120 {
		t.Errorf("background chip thumbnail diff = %d pixels, want background rendered in mini preview", n)
	}
	if n := prevTestRegionDiff(imgLight, imgFlip, rLight, rFlip); n < 120 {
		t.Errorf("face chip thumbnail diff = %d pixels, want face rendered in mini preview", n)
	}
}

func TestPreviousSettingsChineseAndFooterLayout(t *testing.T) {
	now := defaultSettingsNow()
	target := normalizePrefs(prefs{
		Face: faceFlip, Theme: "light", Hour12: false, Zone: "shanghai", Language: "zh-Hans",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: builtinBackgroundPrefix + "beach"},
			faceBackgroundScript: defaultWallpaperConfig(),
		},
	})
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langZH,
		systemLang:   langZH,
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("表盘")
	st.settle()
	st.click("返回上一次设置")
	st.settle()
	for _, label := range []string{
		"返回", "上一次设置",
		"预览可返回的上一次设置。恢复后只会更新当前草稿，保存后才会应用到时钟。",
		"表盘：翻页时钟", "主题：浅色", "时区：中国 · 上海", "时间格式：24 小时制",
		"背景：海滩日落", "恢复上一次设置",
	} {
		if !hasLabel(st.tt, label) {
			t.Errorf("Chinese previous preview missing %q", label)
		}
	}
	assertSettingsLabelsInside(t, st.tt, []string{"返回", "上一次设置", "恢复上一次设置"}, st.width, st.height)
	assertPreviousPreviewCard(t, st)
	st.click("返回")
	st.settle()
	if draft.face != faceClassic || w.face != faceClassic || len(saved) != 0 {
		t.Error("Chinese Back from previous preview changed the look")
	}
	st.click("返回上一次设置")
	st.settle()
	st.click("恢复上一次设置")
	st.settle()
	if draft.face != faceFlip || draft.theme != "light" || draft.hour12 || draft.place().ID != "shanghai" {
		t.Errorf("draft after Chinese restore = face %d theme %q hour12 %v zone %q", draft.face, draft.theme, draft.hour12, draft.place().ID)
	}
	if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
		t.Errorf("draft flip wallpaper after restore = %+v", draft.wallpapers[faceBackgroundFlip])
	}
	if w.face != faceClassic || w.theme != "" || len(saved) != 0 {
		t.Errorf("Chinese restore touched base or saved: base face=%d theme=%q saved=%+v", w.face, w.theme, saved)
	}
	if !st.s.hasUnsavedChanges() || !hasLabel(st.tt, "正在预览未保存的更改") {
		t.Error("restored Chinese draft not marked as unsaved preview")
	}
	if draft.settingsTab != settingsTabFace {
		t.Errorf("draft settingsTab = %d after restore, want Face", draft.settingsTab)
	}
	assertFooterOrder(t, st, "正在预览未保存的更改", "返回上一次设置", "保存")
	st.click("保存")
	st.settle()
	if len(saved) != 1 || saved[0].Face != faceFlip || saved[0].Theme != "light" || saved[0].Zone != "shanghai" {
		t.Fatalf("saved after Chinese restore = %+v", saved)
	}
	if w.face != faceFlip || w.theme != "light" || w.place().ID != "shanghai" {
		t.Errorf("base after Chinese Save = face %d theme %q zone %q", w.face, w.theme, w.place().ID)
	}
}

func TestPreviousControlOpensFromOtherTab(t *testing.T) {
	now := defaultSettingsNow()
	target := normalizePrefs(prefs{Face: faceClassic, Theme: "light"})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&target),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("General")
	st.settle()
	if !hasLabel(st.tt, "Appearance") {
		t.Fatal("General page missing")
	}
	st.click("Previous settings")
	st.settle()
	if faceDraftForTest(st).settingsTab != settingsTabFace {
		t.Errorf("settingsTab = %d after opening previous preview, want Face", faceDraftForTest(st).settingsTab)
	}
	if !st.s.previousPreviewOpen {
		t.Fatal("previous preview did not open from General tab")
	}
	if !hasLabel(st.tt, "Restore previous settings") || !hasLabel(st.tt, "Face: Classic face") {
		t.Error("previous preview page missing content after opening from General")
	}
	if hasLabel(st.tt, "Appearance") {
		t.Error("General page still shown after opening previous preview")
	}
	st.click("Back")
	st.settle()
	if !hasLabel(st.tt, "Face style") {
		t.Error("Back from previous preview did not return to Face page")
	}
	if w.face != faceClassic || w.theme != "" {
		t.Error("opening previous preview from General mutated base")
	}
}

func TestFaceScrollPreservedAcrossPreviousPreviewAndPicker(t *testing.T) {
	now := defaultSettingsNow()
	remembered := normalizePrefs(prefs{Face: faceFlip})
	w := &widget{
		pinned:       defaultPinned,
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		now:          func(time.Time) time.Time { return now },
		previousLook: cloneLookPtr(&remembered),
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.settle()
	chooseRect := bringFaceLabelIntoView(st, "Choose Image…")
	st.settle()
	faceScroll := st.s.scrollState("page-2")
	if faceScroll.Y <= 0 {
		t.Fatalf("Face page scroll Y = %.2f after scrolling to background section, want > 0", faceScroll.Y)
	}
	yScrolled := faceScroll.Y
	st.click("Previous settings")
	st.settle()
	if !st.s.previousPreviewOpen {
		t.Fatal("previous preview did not open")
	}
	if st.s.scrollStates["previous-preview"] == nil {
		t.Error("previous preview scroll state missing")
	}
	if hasLabel(st.tt, "Face style") || hasLabel(st.tt, "Choose Image…") {
		t.Error("Face page remained visible under previous preview")
	}
	st.click("Back")
	st.settle()
	if st.s.previousPreviewOpen {
		t.Error("Back did not close previous preview")
	}
	if got := st.s.scrollState("page-2").Y; math.Abs(float64(got-yScrolled)) > 1 {
		t.Errorf("Face page scroll Y = %.2f after Back, want preserved %.2f", got, yScrolled)
	}
	restoredRect, ok := st.tt.Find("Choose Image…")
	if !ok {
		t.Fatal("scrolled Face page label missing after Back")
	}
	if math.Abs(float64(restoredRect.Y-chooseRect.Y)) > 1 {
		t.Errorf("Choose Image… moved from y %.2f to %.2f after previous preview Back", chooseRect.Y, restoredRect.Y)
	}
	scrollFaceTop(st)
	st.settle()
	bringFaceLabelIntoView(st, "Handwritten text")
	st.click("Handwritten text")
	st.settle()
	if draft.face != faceScript {
		t.Fatalf("draft face = %d after Handwritten text, want script", draft.face)
	}
	customRect := bringFaceLabelIntoView(st, "Custom…")
	st.settle()
	yCustom := st.s.scrollState("page-2").Y
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("Custom… did not open the picker")
	}
	st.click("Back")
	st.settle()
	if draft.pickerOpen {
		t.Error("Back did not close the picker")
	}
	if got := st.s.scrollState("page-2").Y; math.Abs(float64(got-yCustom)) > 1 {
		t.Errorf("Face page scroll Y = %.2f after picker Back, want preserved %.2f", got, yCustom)
	}
	backRect, ok := st.tt.Find("Custom…")
	if !ok {
		t.Fatal("Custom… label missing after picker Back")
	}
	if math.Abs(float64(backRect.Y-customRect.Y)) > 1 {
		t.Errorf("Custom… moved from y %.2f to %.2f after picker Back", customRect.Y, backRect.Y)
	}
}
