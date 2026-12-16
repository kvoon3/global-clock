package main

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	faceScrollX = float32(settingsPad + settingsSidebarW + settingsBodyGap + settingsContentW/2)
	faceScrollY = float32(260)
)

func faceContentTop() float32 {
	return float32(settingsPad + settingsHeaderH + settingsRootGap)
}

func faceContentBottom(st *settingsTester) float32 {
	return float32(st.height - settingsPad - settingsFooterH)
}

func scrollFaceContent(st *settingsTester, dy float32) {
	st.tt.Scroll(faceScrollX, faceScrollY, 0, dy)
	st.syncSize()
	st.tt.Frame()
}

func scrollFaceTop(st *settingsTester) {
	scrollFaceContent(st, -4000)
}

func bringFaceLabelIntoView(st *settingsTester, label string) ui.Rect {
	st.t.Helper()
	top := faceContentTop() + 8
	center := (faceContentTop() + faceContentBottom(st)) / 2
	for i := 0; i < 10; i++ {
		bottom := faceContentBottom(st) - 8
		r, ok := st.tt.Find(label)
		if !ok {
			st.t.Fatalf("label %q not found on Face page", label)
		}
		if r.H > 0 && r.Y >= top && r.Y+r.H <= bottom {
			return r
		}
		cy := r.Y + r.H/2
		scrollFaceContent(st, cy-center)
	}
	r, ok := st.tt.Find(label)
	if !ok {
		st.t.Fatalf("label %q not found on Face page", label)
	}
	if r.H <= 0 || r.Y < top || r.Y+r.H > faceContentBottom(st)-8 {
		st.t.Fatalf("label %q at %.1f..%.1f could not be scrolled into content %.1f..%.1f", label, r.Y, r.Y+r.H, top, faceContentBottom(st))
	}
	return r
}

func facePreviewAtTop(t *testing.T, st *settingsTester) (ui.Rect, *image.RGBA) {
	t.Helper()
	scrollFaceTop(st)
	r, ok := st.tt.Find(st.w.lang.tr("settings_face_preview"))
	if !ok {
		t.Fatal("Preview label not found on Face page")
	}
	return r, snapshotRGBA(st.tt.Image())
}

func faceRectPixelCount(img image.Image, r ui.Rect, pred func(color.RGBA) bool) int {
	x0, y0 := int(r.X)+2, int(r.Y)+2
	x1, y1 := int(r.X+r.W)-2, int(r.Y+r.H)-2
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pred(pixelAt(img, x, y)) {
				n++
			}
		}
	}
	return n
}

func faceRectDiffCount(a, b image.Image, r ui.Rect) int {
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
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

func faceRectMeanLuminance(img image.Image, r ui.Rect) float64 {
	x0, y0 := int(r.X)+2, int(r.Y)+2
	x1, y1 := int(r.X+r.W)-2, int(r.Y+r.H)-2
	var sum float64
	var n int
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			sum += 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

func isFacePaperPixel(c color.RGBA) bool {
	return c.A >= 240 && c.R >= 215 && c.G >= 205 && c.B >= 190
}

func isFaceDarkInkPixel(c color.RGBA) bool {
	return c.A >= 200 && c.R < 110 && c.G < 110 && c.B < 110
}

func cardBorderBrightPixels(img image.Image, r ui.Rect) int {
	x0, y0 := int(math.Round(float64(r.X))), int(math.Round(float64(r.Y)))
	x1, y1 := int(math.Round(float64(r.X+r.W))), int(math.Round(float64(r.Y+r.H)))
	bright := func(x, y int) bool {
		c := pixelAt(img, x, y)
		return c.A >= 220 && c.R >= 230 && c.G >= 230 && c.B >= 230
	}
	n := 0
	for y := y0 - 2; y <= y1+2; y++ {
		for x := x0 - 2; x <= x1+2; x++ {
			nearV := (y <= y0+2 || y >= y1-2) && x >= x0+16 && x <= x1-16
			nearH := (x <= x0+2 || x >= x1-2) && y >= y0+16 && y <= y1-16
			if !nearV && !nearH {
				continue
			}
			if bright(x, y) {
				n++
			}
		}
	}
	return n
}

func hasLabel(tt *ui.Tester, label string) bool {
	_, ok := tt.Find(label)
	return ok
}

func faceDraftForTest(st *settingsTester) *widget {
	st.t.Helper()
	if st.s == nil || st.s.w == nil {
		st.t.Fatal("settings draft widget not started")
	}
	return st.s.w
}

func faceLookSnapshot(w *widget) prefs {
	return prefs{
		Face:        w.face,
		Theme:       w.theme,
		Hour12:      w.hour12,
		Zone:        w.place().ID,
		Pinned:      append([]string{}, w.pinnedPlaces...),
		Language:    w.langPref,
		Font:        w.handFont,
		ScriptColor: w.scriptColor,
		Wallpapers:  cloneFaceWallpapers(w.wallpapers),
	}
}

func faceReferencePreview(t *testing.T, now time.Time, w *widget) (ui.Rect, *image.RGBA) {
	t.Helper()
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	return facePreviewAtTop(t, st)
}

func assertFaceClockFrozen(t *testing.T, mainTT *ui.Tester, want *image.RGBA, now time.Time) {
	t.Helper()
	mainTT.Frame()
	settleSettings(t, mainTT)
	if got := snapshotRGBA(mainTT.Image()); !rectPixelsEqual(want, got, ui.Rect{X: 0, Y: 0, W: 160, H: 160}) {
		t.Error("main clock changed before Save")
	}
}

func TestSettingsFaceTabSwitchesDraftFace(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(p prefs) { saved = append(saved, p) },
		refresh:    func() { refreshCalls++ },
	}
	baseLook := faceLookSnapshot(w)
	mainTT := ui.NewTesterWith(w.view, 160, 160, ui.TesterOptions{Now: now})
	mainTT.Frame()
	settleSettings(t, mainTT)
	classicClock := snapshotRGBA(mainTT.Image())
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	if draft == w {
		t.Fatal("settings did not start a draft clone")
	}
	st.switchTab("Face")
	if draft.settingsTab != settingsTabFace {
		t.Fatalf("settingsTab = %d, want Face", draft.settingsTab)
	}
	preview, classicImg := facePreviewAtTop(t, st)
	if math.Abs(float64(preview.W-float32(settingsContentW))) > 0.5 || math.Abs(float64(preview.H-settingsFacePreviewH)) > 0.5 {
		t.Errorf("preview rect = %+v, want %dx%d", preview, settingsContentW, settingsFacePreviewH)
	}
	if preview.Y+preview.H > faceContentBottom(st) {
		t.Errorf("preview bottom %.1f below visible content %.1f", preview.Y+preview.H, faceContentBottom(st))
	}
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	cellW := (innerW - settingsFaceCardGap) / 2
	var cards [faceCount]ui.Rect
	for i := 0; i < faceCount; i++ {
		label := w.lang.faceLabel(i)
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("face card %q not found", label)
		}
		cards[i] = r
		if math.Abs(float64(r.W-cellW)) > 0.5 || math.Abs(float64(r.H-settingsFaceCardH)) > 0.5 {
			t.Errorf("face card %q size = %.1fx%.1f, want %.1fx%d", label, r.W, r.H, cellW, settingsFaceCardH)
		}
		if r.X < faceScrollX-settingsContentW/2+settingsSectionPadH-1 || r.X+r.W > faceScrollX+settingsContentW/2-settingsSectionPadH+1 {
			t.Errorf("face card %q x = %.1f..%.1f outside card content", label, r.X, r.X+r.W)
		}
		if r.Y+r.H > faceContentBottom(st) {
			t.Errorf("face card %q bottom %.1f clipped below content %.1f", label, r.Y+r.H, faceContentBottom(st))
		}
	}
	if math.Abs(float64(cards[0].Y-cards[1].Y)) > 0.5 || math.Abs(float64(cards[2].Y-cards[3].Y)) > 0.5 {
		t.Errorf("face cards not in two rows: %+v", cards)
	}
	if cards[2].Y <= cards[0].Y+cards[0].H {
		t.Errorf("second face card row overlaps first: %+v", cards)
	}
	if gap := cards[2].Y - (cards[0].Y + cards[0].H); math.Abs(float64(gap-settingsFaceCardGap)) > 0.5 {
		t.Errorf("face card row gap = %.1f, want %d", gap, settingsFaceCardGap)
	}
	if cardBorderBrightPixels(classicImg, cards[0]) < 200 {
		t.Error("selected Classic face card has no visible highlight border")
	}
	if n := cardBorderBrightPixels(classicImg, cards[2]); n != 0 {
		t.Errorf("unselected Flip clock card has %d bright border pixels, want none", n)
	}
	st.click("Flip clock")
	st.settle()
	if draft.face != faceFlip {
		t.Fatalf("draft face = %d after Flip clock, want %d", draft.face, faceFlip)
	}
	if w.face != faceClassic {
		t.Errorf("base face = %d after draft Flip clock, want classic baseline", w.face)
	}
	if !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Error("draft face change mutated the base widget")
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after clicking face card, want no save before Save", saved)
	}
	if refreshCalls != 0 {
		t.Errorf("draft face change refreshed the desktop clock %d times, want 0 before Save", refreshCalls)
	}
	assertFaceClockFrozen(t, mainTT, classicClock, now)
	if !hasLabel(st.tt, "Previewing unsaved changes") {
		t.Error("unsaved preview hint missing after face change")
	}
	flipImg := snapshotRGBA(st.tt.Image())
	if rectPixelsEqual(classicImg, flipImg, preview) {
		t.Error("preview pixels did not change after switching to Flip clock")
	}
	if n := faceRectDiffCount(classicImg, flipImg, preview); n < 1000 {
		t.Errorf("preview changed pixels = %d, want a substantial live preview change", n)
	}
	flipCard, _ := st.tt.Find("Flip clock")
	classicCard, _ := st.tt.Find("Classic face")
	if cardBorderBrightPixels(flipImg, flipCard) < 200 {
		t.Error("selected Flip clock card has no visible highlight border")
	}
	if n := cardBorderBrightPixels(flipImg, classicCard); n != 0 {
		t.Errorf("unselected Classic face card has %d bright border pixels after selection moved", n)
	}
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d after Handwritten face, want %d", draft.face, faceHandwritten)
	}
	if w.face != faceClassic || len(saved) != 0 {
		t.Errorf("Handwritten click touched base or saved: base face=%d saved=%+v", w.face, saved)
	}
	bringFaceLabelIntoView(st, "Caveat")
	bringFaceLabelIntoView(st, "Classic face")
	st.click("Classic face")
	st.settle()
	if draft.face != faceClassic {
		t.Fatalf("draft face = %d after Classic face, want %d", draft.face, faceClassic)
	}
	if hasLabel(st.tt, "Caveat") {
		t.Error("Classic face page still renders handwriting font cells")
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after returning to Classic, want no save before Save", saved)
	}
	bringFaceLabelIntoView(st, "Flip clock")
	st.click("Flip clock")
	st.settle()
	if draft.face != faceFlip || w.face != faceClassic {
		t.Fatalf("draft face=%d base face=%d after second Flip clock click", draft.face, w.face)
	}
	assertFaceClockFrozen(t, mainTT, classicClock, now)
	st.click("Save")
	st.settle()
	if w.face != faceFlip {
		t.Fatalf("base face = %d after Save, want %d", w.face, faceFlip)
	}
	if len(saved) != 1 || saved[0].Face != faceFlip {
		t.Fatalf("saved = %+v after Save, want one Flip record", saved)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh the main clock")
	}
	mainTT.Frame()
	settleSettings(t, mainTT)
	flipClock := snapshotRGBA(mainTT.Image())
	if rectPixelsEqual(classicClock, flipClock, ui.Rect{X: 0, Y: 0, W: 160, H: 160}) {
		t.Error("main clock did not update after Save")
	}
}

func TestSettingsFacePreviewRendersEveryFace(t *testing.T) {
	now := defaultSettingsNow()
	for _, tc := range []struct {
		name string
		face int
	}{
		{"classic", faceClassic},
		{"handwritten", faceHandwritten},
		{"flip", faceFlip},
		{"script", faceScript},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{
				pinned:     defaultPinned,
				face:       tc.face,
				lang:       langEN,
				systemLang: langEN,
				now:        func(time.Time) time.Time { return now },
				saveLook:   func(prefs) {},
			}
			st := newSettingsTester(t, w, now)
			st.switchTab("Face")
			r, img := facePreviewAtTop(t, st)
			if r.W < 400 || r.H < 180 {
				t.Fatalf("preview rect = %+v, want large preview card", r)
			}
			distinct := map[[3]uint8]struct{}{}
			opaque := 0
			x0, y0 := int(r.X)+16, int(r.Y)+16
			x1, y1 := int(r.X+r.W)-16, int(r.Y+r.H)-16
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					c := pixelAt(img, x, y)
					if c.A == 255 {
						opaque++
					}
					distinct[[3]uint8{c.R / 8, c.G / 8, c.B / 8}] = struct{}{}
				}
			}
			total := (x1 - x0) * (y1 - y0)
			if opaque*100 < total*95 {
				t.Errorf("preview opaque pixels = %d of %d, want filled surface", opaque, total)
			}
			if len(distinct) < 60 {
				t.Errorf("preview distinct colors = %d, want a rendered face", len(distinct))
			}
			if tc.face == faceScript {
				if n := faceRectPixelCount(img, r, isFaceDarkInkPixel); n < 800 {
					t.Errorf("script preview dark ink pixels = %d, want visible script text", n)
				}
			} else {
				if n := faceRectPixelCount(img, r, isFacePaperPixel); n < 5000 {
					t.Errorf("face %d preview paper pixels = %d, want visible clock face", tc.face, n)
				}
			}
			darkW := &widget{
				pinned:     defaultPinned,
				face:       tc.face,
				lang:       langEN,
				systemLang: langEN,
				theme:      "dark",
				now:        func(time.Time) time.Time { return now },
				saveLook:   func(prefs) {},
			}
			dst := newSettingsTester(t, darkW, now)
			dst.switchTab("Face")
			_, darkImg := facePreviewAtTop(t, dst)
			if rectPixelsEqual(img, darkImg, r) {
				t.Error("dark theme preview matches light theme preview")
			}
		})
	}
}

func TestSettingsFacePreviewReflectsFormatThemeAndTime(t *testing.T) {
	now := defaultSettingsNow()
	current := now
	w := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return current },
		saveLook:   func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	r, img24 := facePreviewAtTop(t, st)
	draft.setHour12(true)
	draft.refreshSettings()
	st.frame()
	_, img12 := facePreviewAtTop(t, st)
	if rectPixelsEqual(img24, img12, r) {
		t.Error("12-hour preview matches 24-hour preview")
	}
	if faceRectPixelCount(img24, r, func(c color.RGBA) bool { return c.A == 255 }) == 0 {
		t.Error("preview blank after 12-hour switch")
	}
	if w.hour12 {
		t.Error("draft 12-hour switch mutated the base widget")
	}
	draft.setThemePreference("dark")
	draft.refreshSettings()
	st.frame()
	_, darkImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(img12, darkImg, r) {
		t.Error("dark theme preview matches light theme preview")
	}
	if w.theme != "" {
		t.Errorf("base theme = %q after draft dark theme, want empty", w.theme)
	}
	lightLum := faceRectMeanLuminance(img12, r)
	darkLum := faceRectMeanLuminance(darkImg, r)
	if darkLum >= lightLum-15 {
		t.Errorf("dark preview mean luminance %.1f vs light %.1f, want noticeably darker", darkLum, lightLum)
	}
	current = now.Add(3*time.Hour + 25*time.Minute)
	st.frame()
	_, laterImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(darkImg, laterImg, r) {
		t.Error("preview did not update when the clock time advanced")
	}
}

func TestSettingsFaceFontSwitchUpdatesPreview(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:     defaultPinned,
		face:       faceHandwritten,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	preview, before := facePreviewAtTop(t, st)
	for _, opt := range handFontOptions {
		label := opt.Name
		if opt.ID == "" {
			label = w.lang.tr("font_system")
		}
		r := bringFaceLabelIntoView(st, label)
		if r.W < 180 || r.H < 60 {
			t.Errorf("font cell %q size = %.1fx%.1f, want loose preview cell", label, r.W, r.H)
		}
	}
	caveatRect := bringFaceLabelIntoView(st, "Caveat")
	if math.Abs(float64(caveatRect.W-((float32(settingsContentW-2*settingsSectionPadH)-settingsFontGap)/2))) > 0.5 || math.Abs(float64(caveatRect.H-settingsFontCellH)) > 0.5 {
		t.Errorf("Caveat cell = %+v, want half-width %.1f x %d cell", caveatRect, (float32(settingsContentW-2*settingsSectionPadH)-settingsFontGap)/2, settingsFontCellH)
	}
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" {
		t.Fatalf("draft handFont = %q after Caveat, want caveat", draft.handFont)
	}
	if w.handFont != "" {
		t.Errorf("base handFont = %q after draft Caveat, want empty", w.handFont)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after font click, want no save before Save", saved)
	}
	_, after := facePreviewAtTop(t, st)
	if rectPixelsEqual(before, after, preview) {
		t.Error("preview pixels did not change after switching font")
	}
	bringFaceLabelIntoView(st, "System script")
	st.click("System script")
	st.settle()
	if draft.handFont != "" {
		t.Fatalf("draft handFont = %q after System script, want empty", draft.handFont)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after font clicks, want no save before Save", saved)
	}
	_, restored := facePreviewAtTop(t, st)
	if !rectPixelsEqual(before, restored, preview) {
		t.Error("preview did not return to system script rendering after reselecting it")
	}
}

func TestSettingsFaceInkPreviewUpdates(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:     defaultPinned,
		face:       faceScript,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	preview, solidImg := facePreviewAtTop(t, st)
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	if draft.scriptColor != "gradient:sunset" {
		t.Fatalf("draft scriptColor = %q after Gradient, want gradient:sunset", draft.scriptColor)
	}
	if w.scriptColor != "" {
		t.Errorf("base scriptColor = %q after draft Gradient, want empty", w.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Gradient, want no save before Save", saved)
	}
	_, gradImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(solidImg, gradImg, preview) {
		t.Error("preview pixels did not change after choosing Gradient ink")
	}
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	gradientTiles := scriptInkPresetsFor(scriptInkKindGradient)
	rows := map[int]int{}
	for _, p := range gradientTiles {
		label := w.lang.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if math.Abs(float64(r.H-settingsGradientTileH)) > 0.5 {
			t.Errorf("gradient tile %q height = %.1f, want %d", label, r.H, settingsGradientTileH)
		}
		if r.X < faceScrollX-settingsContentW/2+settingsSectionPadH-1 || r.X+r.W > faceScrollX+settingsContentW/2-settingsSectionPadH+1 {
			t.Errorf("gradient tile %q x = %.1f..%.1f outside card content", label, r.X, r.X+r.W)
		}
		rows[int(math.Round(float64(r.Y)))]++
	}
	if len(rows) != 2 {
		t.Errorf("gradient tile rows = %v, want 2 rows", rows)
	}
	for y, n := range rows {
		if n != 4 {
			t.Errorf("gradient row at y=%d has %d tiles, want 4", y, n)
		}
	}
	if r := bringFaceLabelIntoView(st, "Ocean"); r.W < (innerW-3*settingsInkGap)/4-1 {
		t.Errorf("Ocean tile width = %.1f, want loose 4-column tile", r.W)
	}
	bringFaceLabelIntoView(st, "Ocean")
	st.click("Ocean")
	st.settle()
	if draft.scriptColor != "gradient:ocean" {
		t.Fatalf("draft scriptColor = %q after Ocean, want gradient:ocean", draft.scriptColor)
	}
	_, oceanImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(gradImg, oceanImg, preview) {
		t.Error("preview pixels did not change after switching gradient preset")
	}
	bringFaceLabelIntoView(st, "Liquid Glass")
	st.click("Liquid Glass")
	st.settle()
	if draft.scriptColor != "glass:clear" {
		t.Fatalf("draft scriptColor = %q after Liquid Glass, want glass:clear", draft.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after ink changes, want no save before Save", saved)
	}
	_, glassImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(oceanImg, glassImg, preview) {
		t.Error("preview pixels did not change after choosing Liquid Glass ink")
	}
	if rectPixelsEqual(solidImg, glassImg, preview) {
		t.Error("glass preview matches solid preview")
	}
	saturated := faceRectPixelCount(glassImg, preview, func(c color.RGBA) bool {
		hi := max(c.R, max(c.G, c.B))
		lo := min(c.R, min(c.G, c.B))
		return c.A >= 200 && hi >= 150 && hi-lo >= 60
	})
	if saturated < 10000 {
		t.Errorf("glass preview colorful backdrop pixels = %d, want visible colorful backdrop and glass tint", saturated)
	}
	for _, p := range scriptInkPresetsFor(scriptInkKindGlass) {
		label := w.lang.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if math.Abs(float64(r.H-settingsGlassTileH)) > 0.5 || r.H < 70 {
			t.Errorf("glass tile %q height = %.1f, want loose %d", label, r.H, settingsGlassTileH)
		}
	}
	bringFaceLabelIntoView(st, "Prism")
	st.click("Prism")
	st.settle()
	if draft.scriptColor != "glass:prism" {
		t.Fatalf("draft scriptColor = %q after Prism, want glass:prism", draft.scriptColor)
	}
	if w.scriptColor != "" || len(saved) != 0 {
		t.Errorf("Prism touched base or saved: base=%q saved=%+v", w.scriptColor, saved)
	}
	_, prismImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(glassImg, prismImg, preview) {
		t.Error("preview pixels did not change between Clear and Prism glass")
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after glass changes, want no save before Save", saved)
	}
}

func TestSettingsFaceSaveCommitsFaceFontAndInk(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten || w.face != faceClassic || len(saved) != 0 {
		t.Fatalf("after Handwritten face: draft face=%d base face=%d saved=%+v", draft.face, w.face, saved)
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" || w.handFont != "" || len(saved) != 0 {
		t.Fatalf("after Caveat: draft font=%q base font=%q saved=%+v", draft.handFont, w.handFont, saved)
	}
	bringFaceLabelIntoView(st, "Handwritten text")
	st.click("Handwritten text")
	st.settle()
	if draft.face != faceScript || w.face != faceClassic || len(saved) != 0 {
		t.Fatalf("after Handwritten text: draft face=%d base face=%d saved=%+v", draft.face, w.face, saved)
	}
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	bringFaceLabelIntoView(st, "Ocean")
	st.click("Ocean")
	st.settle()
	if draft.scriptColor != "gradient:ocean" || w.scriptColor != "" || len(saved) != 0 {
		t.Fatalf("after Ocean: draft ink=%q base ink=%q saved=%+v", draft.scriptColor, w.scriptColor, saved)
	}
	if !hasLabel(st.tt, "Previewing unsaved changes") {
		t.Error("unsaved preview hint missing before Save")
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 {
		t.Fatalf("saved records = %d, want 1 after Save", len(saved))
	}
	if w.face != faceScript || w.handFont != "caveat" || w.scriptColor != "gradient:ocean" {
		t.Errorf("base look after Save = face %d font %q ink %q, want script caveat gradient:ocean", w.face, w.handFont, w.scriptColor)
	}
	got := saved[0]
	if got.Face != faceScript || got.Font != "caveat" || got.ScriptColor != "gradient:ocean" {
		t.Errorf("saved = face %d font %q ink %q, want script caveat gradient:ocean", got.Face, got.Font, got.ScriptColor)
	}
	if got.Previous == nil || got.Previous.Face != faceClassic || got.Previous.Font != "" || got.Previous.ScriptColor != "" {
		t.Errorf("saved previous = %+v, want classic blank look", got.Previous)
	}
	if hasLabel(st.tt, "Previewing unsaved changes") {
		t.Error("unsaved preview hint still shown after Save")
	}
	if _, ok := st.tt.Find("Previous settings"); !ok {
		t.Error("Previous settings control missing after Save")
	}
}

func TestSettingsFaceDraftDiscardAndPrevious(t *testing.T) {
	now := defaultSettingsNow()
	t.Run("close reverts unsaved face font and ink", func(t *testing.T) {
		var saved []prefs
		w := &widget{
			pinned:     defaultPinned,
			face:       faceScript,
			lang:       langEN,
			systemLang: langEN,
			now:        func(time.Time) time.Time { return now },
			saveLook:   func(p prefs) { saved = append(saved, p) },
		}
		baseLook := faceLookSnapshot(w)
		st := newSettingsTester(t, w, now)
		draft := faceDraftForTest(st)
		st.switchTab("Face")
		st.click("Handwritten face")
		st.settle()
		bringFaceLabelIntoView(st, "Sacramento")
		st.click("Sacramento")
		st.settle()
		bringFaceLabelIntoView(st, "Handwritten text")
		st.click("Handwritten text")
		st.settle()
		bringFaceLabelIntoView(st, "Gradient")
		st.click("Gradient")
		st.settle()
		bringFaceLabelIntoView(st, "Aurora")
		st.click("Aurora")
		st.settle()
		if draft.face != faceScript || draft.handFont != "sacramento" || draft.scriptColor != "gradient:aurora" {
			t.Fatalf("draft look = face %d font %q ink %q, want script sacramento gradient:aurora", draft.face, draft.handFont, draft.scriptColor)
		}
		if !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Fatal("draft edits mutated the base widget before close")
		}
		if len(saved) != 0 {
			t.Fatalf("saved = %+v before closing, want no save", saved)
		}
		st.s.close()
		if !st.s.closed {
			t.Fatal("close did not mark settings closed")
		}
		if w.face != faceScript || w.handFont != "" || w.scriptColor != "" {
			t.Errorf("base look after close = face %d font %q ink %q, want original script blank look", w.face, w.handFont, w.scriptColor)
		}
		if !lookEqual(faceLookSnapshot(w), baseLook) {
			t.Error("closing without Save changed the base widget")
		}
		if w.deferPersistence {
			t.Error("close left draft mode active")
		}
		if len(saved) != 0 {
			t.Errorf("saved = %+v after close, want nothing persisted", saved)
		}
	})
	t.Run("previous settings walks back saved and remembered looks", func(t *testing.T) {
		var saved []prefs
		w := &widget{
			pinned:     defaultPinned,
			face:       faceClassic,
			lang:       langEN,
			systemLang: langEN,
			now:        func(time.Time) time.Time { return now },
			saveLook:   func(p prefs) { saved = append(saved, p) },
		}
		st := newSettingsTester(t, w, now)
		draft := faceDraftForTest(st)
		st.switchTab("Face")
		st.click("Flip clock")
		st.settle()
		st.click("Save")
		st.settle()
		if len(saved) != 1 || saved[0].Face != faceFlip {
			t.Fatalf("saved after Save = %+v, want flip", saved)
		}
		if w.face != faceFlip {
			t.Fatalf("base face after Save = %d, want flip", w.face)
		}
		st.click("Handwritten face")
		st.settle()
		if draft.face != faceHandwritten || w.face != faceFlip || len(saved) != 1 {
			t.Fatalf("draft face = %d base face = %d saved=%d, want handwritten unsaved on flip base", draft.face, w.face, len(saved))
		}
		st.click("Previous settings")
		st.settle()
		if !st.s.previousPreviewOpen {
			t.Fatal("Previous settings did not open the preview page")
		}
		if draft.face != faceHandwritten || w.face != faceFlip {
			t.Errorf("opening preview changed faces: draft=%d base=%d", draft.face, w.face)
		}
		if !hasLabel(st.tt, "Face: Flip clock") || !hasLabel(st.tt, "Restore previous settings") {
			t.Error("previous preview does not show the saved baseline look and restore action")
		}
		st.click("Restore previous settings")
		st.settle()
		if st.s.previousPreviewOpen {
			t.Error("Restore previous settings did not close the preview page")
		}
		if draft.face != faceFlip {
			t.Errorf("draft face = %d after restoring previous with unsaved edits, want saved flip", draft.face)
		}
		if w.face != faceFlip {
			t.Errorf("base face = %d after restore before Save, want flip untouched", w.face)
		}
		if len(saved) != 1 {
			t.Errorf("saved records = %d after restoring draft, want 1", len(saved))
		}
		if st.s.hasUnsavedChanges() {
			t.Error("draft still dirty after restoring the saved baseline look")
		}
		if hasLabel(st.tt, "Previewing unsaved changes") {
			t.Error("unsaved preview hint still shown after reverting to saved look")
		}
		st.click("Previous settings")
		st.settle()
		if !hasLabel(st.tt, "Face: Classic face") || !hasLabel(st.tt, "Restore previous settings") {
			t.Error("second previous preview does not show the remembered classic look")
		}
		if draft.face != faceFlip {
			t.Error("opening remembered previous preview changed the draft")
		}
		st.click("Restore previous settings")
		st.settle()
		if draft.face != faceClassic {
			t.Errorf("draft face = %d after restoring remembered previous, want classic", draft.face)
		}
		if w.face != faceFlip {
			t.Errorf("base face = %d after restoring remembered previous, want flip before Save", w.face)
		}
		if len(saved) != 1 {
			t.Errorf("saved records = %d after previewing previous look, want 1", len(saved))
		}
		if !st.s.hasUnsavedChanges() {
			t.Error("restored previous look should be an unsaved draft until Save")
		}
		if !hasLabel(st.tt, "Previewing unsaved changes") {
			t.Error("previous look preview is not marked as unsaved")
		}
		st.click("Save")
		st.settle()
		if len(saved) != 2 || saved[1].Face != faceClassic {
			t.Fatalf("saved after recommitting = %+v, want classic second", saved)
		}
		if saved[1].Previous == nil || saved[1].Previous.Face != faceFlip {
			t.Errorf("previous after recommit = %+v, want flip", saved[1].Previous)
		}
		if w.face != faceClassic {
			t.Errorf("base face = %d after Save, want classic", w.face)
		}
	})
}

func TestSettingsFaceTabChinese(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:     defaultPinned,
		face:       faceHandwritten,
		lang:       langZH,
		systemLang: langZH,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	assertSettingsLabelsInside(t, st.tt, []string{"设置", "通用", "时钟", "表盘", "关于"}, st.width, st.height)
	st.switchTab("表盘")
	assertSettingsLabelsInside(t, st.tt, []string{
		"预览", "表盘样式", "经典表盘", "手写表盘", "翻页时钟", "手写文字", "保存", "返回上一次设置",
	}, st.width, st.height)
	st.click("翻页时钟")
	st.settle()
	if draft.face != faceFlip {
		t.Fatalf("draft face = %d after 翻页时钟, want %d", draft.face, faceFlip)
	}
	if w.face != faceHandwritten {
		t.Errorf("base face = %d after draft 翻页时钟, want handwritten untouched", w.face)
	}
	if hasLabel(st.tt, "手写字体") {
		t.Error("翻页时钟 page still renders 手写字体 section")
	}
	bringFaceLabelIntoView(st, "背景图片仅保存在当前表盘下。")
	bringFaceLabelIntoView(st, "背景图片")
	scrollFaceTop(st)
	bringFaceLabelIntoView(st, "手写表盘")
	st.click("手写表盘")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d after 手写表盘, want %d", draft.face, faceHandwritten)
	}
	for _, label := range []string{"背景图片", "背景图片仅保存在当前表盘下。", "未设置", "选择图片…"} {
		if hasLabel(st.tt, label) {
			t.Errorf("手写表盘 page shows background label %q, want none", label)
		}
	}
	for _, label := range []string{"手写字体", "用于手写表盘和手写文字。", "系统手写", "Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" {
		t.Fatalf("draft handFont = %q after Chinese Caveat, want caveat", draft.handFont)
	}
	if w.handFont != "" {
		t.Errorf("base handFont = %q after draft Caveat, want empty", w.handFont)
	}
	bringFaceLabelIntoView(st, "手写文字")
	st.click("手写文字")
	st.settle()
	if draft.face != faceScript {
		t.Fatalf("draft face = %d after 手写文字, want %d", draft.face, faceScript)
	}
	for _, label := range []string{
		"文字颜色", "样式", "纯色", "渐变", "液态玻璃",
		"黑白", "白色", "黑色", "灰色", "红色", "橙色", "黄色", "绿色", "青色", "蓝色", "紫色", "粉色", "自定义…",
	} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "渐变")
	st.click("渐变")
	st.settle()
	if draft.scriptColor != "gradient:sunset" {
		t.Fatalf("draft scriptColor = %q after 渐变, want gradient:sunset", draft.scriptColor)
	}
	for _, label := range []string{"日落", "海洋", "极光", "糖果", "流金", "霓虹", "星河", "薄荷", "为时钟文字铺上流动的色彩。"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "液态玻璃")
	st.click("液态玻璃")
	st.settle()
	if draft.scriptColor != "glass:clear" {
		t.Fatalf("draft scriptColor = %q after 液态玻璃, want glass:clear", draft.scriptColor)
	}
	for _, label := range []string{"清透", "磨砂", "虹彩", "让背景透过文字折射出玻璃质感。"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "纯色")
	st.click("纯色")
	st.settle()
	if draft.scriptColor != "" {
		t.Fatalf("draft scriptColor = %q after 纯色, want empty", draft.scriptColor)
	}
	bringFaceLabelIntoView(st, "自定义…")
	st.click("自定义…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("自定义… did not open the color picker")
	}
	if w.pickerOpen {
		t.Error("draft picker open mutated the base widget")
	}
	assertSettingsLabelsInside(t, st.tt, []string{"返回", "完成", "从屏幕吸色", "文字颜色"}, st.width, st.height)
	for _, label := range []string{"未设置", "选择图片…", "黑白"} {
		if hasLabel(st.tt, label) {
			t.Errorf("Chinese picker view shows palette label %q", label)
		}
	}
}

func TestSettingsFacePickerOpensAndCloses(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:     defaultPinned,
		face:       faceScript,
		lang:       langEN,
		systemLang: langEN,
		now:        func(time.Time) time.Time { return now },
		saveLook:   func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("Custom… did not open the color picker")
	}
	if w.pickerOpen {
		t.Error("draft picker open mutated the base widget")
	}
	if draft.settingsTab != settingsTabFace {
		t.Errorf("draft settingsTab = %d while picker open, want Face", draft.settingsTab)
	}
	assertSettingsLabelsInside(t, st.tt, []string{"Back", "Done", "Pick from Screen", "Text color", "Saturation and brightness", "Hue", "Opacity"}, st.width, st.height)
	for _, label := range []string{"Face style", "Preview", "Black / White"} {
		if hasLabel(st.tt, label) {
			t.Errorf("picker view still shows Face page label %q", label)
		}
	}
	st.click("Done")
	st.settle()
	if draft.pickerOpen {
		t.Error("Done did not close the color picker")
	}
	scrollFaceTop(st)
	assertSettingsLabelsInside(t, st.tt, []string{"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text"}, st.width, st.height)
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("second Custom… did not open the color picker")
	}
	st.click("Back")
	st.settle()
	if draft.pickerOpen {
		t.Error("Back did not close the color picker")
	}
	scrollFaceTop(st)
	if !hasLabel(st.tt, "Face style") {
		t.Error("Face page missing after closing the picker with Back")
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("third Custom… did not open the color picker")
	}
	st.switchTab("General")
	if hasLabel(st.tt, "Pick from Screen") {
		t.Error("picker still shown on General tab")
	}
	if !hasLabel(st.tt, "Appearance") {
		t.Error("General page missing while picker open on another tab")
	}
	if !draft.pickerOpen {
		t.Error("switching tabs cleared pickerOpen")
	}
	st.switchTab("Face")
	if !hasLabel(st.tt, "Pick from Screen") {
		t.Error("picker did not return when switching back to Face tab")
	}
}

func TestFacePerFaceBackgroundPreview(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	refWidget := func(face int) *widget {
		return &widget{
			pinned:     defaultPinned,
			face:       face,
			lang:       langEN,
			systemLang: langEN,
			now:        fixed,
			saveLook:   func(prefs) {},
		}
	}
	refClassicRect, refClassicImg := faceReferencePreview(t, now, refWidget(faceClassic))
	refHandRect, refHandImg := faceReferencePreview(t, now, refWidget(faceHandwritten))
	refScriptRect, refScriptImg := faceReferencePreview(t, now, refWidget(faceScript))

	var saved []prefs
	w := &widget{
		pinned:     defaultPinned,
		face:       faceFlip,
		lang:       langEN,
		systemLang: langEN,
		now:        fixed,
		saveLook:   func(p prefs) { saved = append(saved, p) },
	}
	baseLook := faceLookSnapshot(w)
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.settle()
	preview, flipNoBg := facePreviewAtTop(t, st)
	if draft.face != faceFlip || draft.wallpaper.Spec != "" {
		t.Fatalf("initial draft face=%d wallpaper=%+v, want flip without background", draft.face, draft.wallpaper)
	}

	bringFaceLabelIntoView(st, "Beach sunset")
	st.click("Beach sunset")
	st.settle()
	if draft.wallpaper.Spec != builtinBackgroundPrefix+"beach" || draft.background == nil {
		t.Fatalf("draft flip wallpaper after Beach sunset = %+v background=%v", draft.wallpaper, draft.background)
	}
	if w.wallpaper.Spec != "" || w.background != nil || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Error("selecting a draft background mutated the base widget")
	}
	_, flipBeach := facePreviewAtTop(t, st)
	if n := faceRectDiffCount(flipNoBg, flipBeach, preview); n < 5000 {
		t.Errorf("flip preview diff after selecting background = %d pixels, want visible background", n)
	}

	bringFaceLabelIntoView(st, "Handwritten text")
	st.click("Handwritten text")
	st.settle()
	if draft.face != faceScript {
		t.Fatalf("draft face = %d after Handwritten text, want script", draft.face)
	}
	if draft.wallpaper.Spec != "" || draft.background != nil {
		t.Errorf("script draft inherited flip background: %+v", draft.wallpaper)
	}
	scriptRect, scriptNoBg := facePreviewAtTop(t, st)
	if math.Abs(float64(scriptRect.X-refScriptRect.X)) > 0.5 || math.Abs(float64(scriptRect.Y-refScriptRect.Y)) > 0.5 {
		t.Errorf("script preview rect = %+v, want reference %+v", scriptRect, refScriptRect)
	}
	if !rectPixelsEqual(refScriptImg, scriptNoBg, scriptRect) {
		t.Error("script preview without its own background does not match the no-background reference")
	}

	bringFaceLabelIntoView(st, "Forest light")
	st.click("Forest light")
	st.settle()
	if draft.wallpaper.Spec != builtinBackgroundPrefix+"forest" || draft.background == nil {
		t.Fatalf("draft script wallpaper after Forest light = %+v background=%v", draft.wallpaper, draft.background)
	}
	_, scriptForest := facePreviewAtTop(t, st)
	if n := faceRectDiffCount(scriptNoBg, scriptForest, preview); n < 5000 {
		t.Errorf("script preview diff after selecting background = %d pixels, want visible background", n)
	}

	bringFaceLabelIntoView(st, "Flip clock")
	st.click("Flip clock")
	st.settle()
	if draft.face != faceFlip || draft.wallpaper.Spec != builtinBackgroundPrefix+"beach" || draft.background == nil {
		t.Fatalf("flip draft after switching back = face %d wallpaper %+v", draft.face, draft.wallpaper)
	}
	_, flipAgain := facePreviewAtTop(t, st)
	if !rectPixelsEqual(flipBeach, flipAgain, preview) {
		t.Error("flip draft background preview changed after switching Flip to Script and back")
	}

	bringFaceLabelIntoView(st, "Classic face")
	st.click("Classic face")
	st.settle()
	if draft.face != faceClassic {
		t.Fatalf("draft face = %d after Classic face, want classic", draft.face)
	}
	for _, label := range []string{"Background", "This background belongs to the selected face only.", "No image", "No background", "Choose Image…", "Dynamic", "Online gallery", "Online image cache"} {
		if hasLabel(st.tt, label) {
			t.Errorf("classic Face page shows background label %q", label)
		}
	}
	if draft.setWallpaperSpec(builtinBackgroundPrefix + "beach") {
		t.Error("classic draft accepted a background image")
	}
	classicRect, classicImg := facePreviewAtTop(t, st)
	if math.Abs(float64(classicRect.X-refClassicRect.X)) > 0.5 || math.Abs(float64(classicRect.Y-refClassicRect.Y)) > 0.5 {
		t.Errorf("classic preview rect = %+v, want reference %+v", classicRect, refClassicRect)
	}
	if !rectPixelsEqual(refClassicImg, classicImg, classicRect) {
		t.Error("classic preview does not match the no-background reference")
	}

	bringFaceLabelIntoView(st, "Handwritten face")
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d after Handwritten face, want handwritten", draft.face)
	}
	for _, label := range []string{"Background", "This background belongs to the selected face only.", "No image", "No background", "Choose Image…", "Dynamic", "Online gallery", "Online image cache"} {
		if hasLabel(st.tt, label) {
			t.Errorf("handwritten Face page shows background label %q", label)
		}
	}
	if draft.setWallpaperSpec(builtinBackgroundPrefix + "beach") {
		t.Error("handwritten draft accepted a background image")
	}
	handRect, handImg := facePreviewAtTop(t, st)
	if math.Abs(float64(handRect.X-refHandRect.X)) > 0.5 || math.Abs(float64(handRect.Y-refHandRect.Y)) > 0.5 {
		t.Errorf("handwritten preview rect = %+v, want reference %+v", handRect, refHandRect)
	}
	if !rectPixelsEqual(refHandImg, handImg, handRect) {
		t.Error("handwritten preview does not match the no-background reference")
	}

	if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
		draft.wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
		t.Errorf("draft per-face wallpapers = %+v, want flip beach and script forest preserved", draft.wallpapers)
	}
	if len(saved) != 0 || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Errorf("draft background edits touched base or saved before Save: saved=%+v", saved)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 {
		t.Fatalf("saved records = %d after Save, want 1", len(saved))
	}
	got := saved[0]
	if got.Face != faceHandwritten ||
		got.Wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
		got.Wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
		t.Errorf("saved after per-face background edits = %+v", got)
	}
	if w.face != faceHandwritten ||
		w.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
		w.wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
		t.Errorf("base after Save = face %d wallpapers %+v", w.face, w.wallpapers)
	}
}

func TestFaceBackgroundSectionsOnlyForSupportedFaces(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	bgLabels := []string{
		"Background", "This background belongs to the selected face only.",
		"No image", "No background", "Choose Image…", "Dynamic",
		"Online gallery", "Online image cache", "Fresh photos from the web, cached on this device.",
	}
	for _, face := range []int{faceClassic, faceHandwritten, faceFlip, faceScript} {
		t.Run(faceNames[face], func(t *testing.T) {
			w := &widget{
				pinned:     defaultPinned,
				face:       face,
				lang:       langEN,
				systemLang: langEN,
				now:        fixed,
				gallery:    &onlineGallery{cacheDir: t.TempDir()},
				saveLook:   func(prefs) {},
			}
			st := newSettingsTester(t, w, now)
			st.switchTab("Face")
			st.settle()
			supported := faceSupportsBackground(face)
			for _, label := range bgLabels {
				found := hasLabel(st.tt, label)
				if supported && !found {
					t.Errorf("face %d Face page missing background label %q", face, label)
				}
				if !supported && found {
					t.Errorf("face %d Face page shows background label %q, want none", face, label)
				}
			}
		})
	}
}

func TestFaceTabSectionOrder(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	for _, tc := range []struct {
		name   string
		face   int
		labels []string
	}{
		{"flip", faceFlip, []string{"Preview", "Face style", "This background belongs to the selected face only.", "Background"}},
		{"script", faceScript, []string{"Preview", "Face style", "Handwriting", "Text color", "This background belongs to the selected face only.", "Background"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{pinned: defaultPinned, face: tc.face, lang: langEN, systemLang: langEN, now: fixed, saveLook: func(prefs) {}}
			st := newSettingsTester(t, w, now)
			st.switchTab("Face")
			scrollFaceTop(st)
			st.settle()
			prevY := float32(-1)
			for _, label := range tc.labels {
				r, ok := st.tt.Find(label)
				if !ok {
					t.Fatalf("Face page missing %q", label)
				}
				if r.Y <= prevY {
					t.Errorf("section %q at y %.1f is not below previous section at %.1f", label, r.Y, prevY)
				}
				prevY = r.Y
			}
		})
	}
}

func TestFaceDraftEditsFrozenUntilSave(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:     defaultPinned,
		face:       faceClassic,
		lang:       langEN,
		systemLang: langEN,
		now:        fixed,
		saveLook:   func(p prefs) { saved = append(saved, p) },
		refresh:    func() { refreshCalls++ },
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
	st.click("Flip clock")
	st.settle()
	bringFaceLabelIntoView(st, "Beach sunset")
	st.click("Beach sunset")
	st.settle()
	bringFaceLabelIntoView(st, "Handwritten text")
	st.click("Handwritten text")
	st.settle()
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	bringFaceLabelIntoView(st, "Ocean")
	st.click("Ocean")
	st.settle()
	st.switchTab("General")
	st.click("Dark")
	st.settle()
	if draft.face != faceScript || draft.handFont != "caveat" || draft.scriptColor != "gradient:ocean" || draft.theme != "dark" {
		t.Fatalf("draft look = face %d font %q ink %q theme %q", draft.face, draft.handFont, draft.scriptColor, draft.theme)
	}
	if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
		t.Errorf("draft flip wallpaper = %+v, want beach", draft.wallpapers[faceBackgroundFlip])
	}
	if w.face != faceClassic || w.theme != "" || w.handFont != "" || w.scriptColor != "" || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Error("draft edits mutated the base widget before Save")
	}
	if len(saved) != 0 || refreshCalls != 0 {
		t.Errorf("draft edits saved=%+v refreshed=%d before Save, want nothing", saved, refreshCalls)
	}
	assertFaceClockFrozen(t, mainTT, clockBefore, now)
	st.click("Save")
	st.settle()
	if w.face != faceScript || w.theme != "dark" || w.handFont != "caveat" || w.scriptColor != "gradient:ocean" {
		t.Errorf("base look after Save = face %d theme %q font %q ink %q", w.face, w.theme, w.handFont, w.scriptColor)
	}
	if len(saved) != 1 {
		t.Fatalf("saved records = %d after Save, want 1", len(saved))
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh the main clock")
	}
	mainTT.Frame()
	settleSettings(t, mainTT)
	if rectPixelsEqual(clockBefore, snapshotRGBA(mainTT.Image()), ui.Rect{X: 0, Y: 0, W: 160, H: 160}) {
		t.Error("main clock did not update after Save")
	}
	st.switchTab("Face")
	bringFaceLabelIntoView(st, "Handwritten face")
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d before close, want handwritten", draft.face)
	}
	st.s.close()
	if w.face != faceScript || w.theme != "dark" {
		t.Errorf("base after close without Save = face %d theme %q, want saved script dark", w.face, w.theme)
	}
	if len(saved) != 1 {
		t.Errorf("saved = %+v after close without Save, want only the earlier Save", saved)
	}
}
