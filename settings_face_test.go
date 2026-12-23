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
	faceScrollY = float32(500)
)

func faceContentTop() float32 {
	return float32(settingsPad + settingsHeaderH + settingsRootGap)
}

func faceContentBottom(st *settingsTester) float32 {
	return float32(st.height - settingsPad - settingsFooterH)
}

func faceSubcontentTop(st *settingsTester) float32 {
	lang := Lang(langEN)
	if st.w != nil {
		lang = st.w.lang
	}
	if st.s != nil && st.s.w != nil {
		lang = st.s.w.lang
	}
	if r, ok := st.tt.Find(lang.tr("settings_face_preview")); ok && r.H > 0 {
		top := r.Y + r.H + settingsFaceBodyGap
		if st.s != nil && st.s.w != nil && faceSupportsBackground(st.s.w.face) {
			top += settingsFaceSubtabsH + settingsFaceBodyGap
		}
		return top
	}
	return faceContentTop() + settingsFacePreviewH + settingsFaceBodyGap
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
	top := faceSubcontentTop(st) + 4
	bottom := faceContentBottom(st) - 4
	for i := 0; i < 24; i++ {
		r, ok := st.tt.Find(label)
		if ok && r.H > 0 && r.W > 0 && r.Y >= top-1 && r.Y+r.H <= bottom+1 {
			return r
		}
		var dy float32
		switch {
		case ok && r.H > 0:
			if r.Y < top {
				dy = -min(float32(260), max(float32(60), top-r.Y+40))
			} else {
				dy = min(float32(260), max(float32(60), r.Y+r.H-bottom+40))
			}
		case ok && r.Y > bottom:
			dy = min(float32(220), max(float32(60), r.Y-bottom+40))
		default:
			dy = -160
		}
		scrollFaceContent(st, dy)
	}
	r, ok := st.tt.Find(label)
	if !ok {
		st.t.Fatalf("label %q not found on Face page", label)
	}
	if r.H <= 0 || r.W <= 0 || r.Y < top-1 || r.Y+r.H > bottom+1 {
		st.t.Fatalf("label %q at %.1f..%.1f (%.1fx%.1f) could not be scrolled into %.1f..%.1f", label, r.Y, r.Y+r.H, r.W, r.H, top, bottom)
	}
	return r
}

func selectFaceSubtab(t *testing.T, st *settingsTester, label string) {
	t.Helper()
	r, ok := st.tt.Find(label)
	if !ok {
		t.Fatalf("face subtab %q not found", label)
	}
	if r.Y < faceContentTop() || r.Y+r.H > faceContentBottom(st) {
		t.Fatalf("face subtab %q at y=%.1f..%.1f outside face header area", label, r.Y, r.Y+r.H)
	}
	st.tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	st.frame()
}

func facePreviewAtTop(t *testing.T, st *settingsTester) (ui.Rect, *image.RGBA) {
	t.Helper()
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

func TestSettingsFaceTabFixedPreviewAndHorizontalSubtabs(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		gallery:      &onlineGallery{cacheDir: t.TempDir()},
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.settle()
	preview, _ := facePreviewAtTop(t, st)
	wantPW, wantPH := facePreviewSizeForWindow(float32(st.height), settingsContentW)
	if math.Abs(float64(preview.W-wantPW)) > 0.5 || math.Abs(float64(preview.H-wantPH)) > 0.5 {
		t.Errorf("preview rect = %+v, want %.1fx%.1f", preview, wantPW, wantPH)
	}
	if math.Abs(float64(preview.W/preview.H-settingsFacePreviewAspect)) > 0.01 {
		t.Errorf("preview aspect = %.3f, want %.2f", preview.W/preview.H, settingsFacePreviewAspect)
	}
	contentX, contentRight := float32(settingsPad+settingsSidebarW+settingsBodyGap), float32(settingsPad+settingsSidebarW+settingsBodyGap+settingsContentW)
	if math.Abs(float64(preview.X-contentX-(settingsContentW-preview.W)/2)) > 0.5 {
		t.Errorf("preview X = %.1f, want centered in content %.1f..%.1f", preview.X, contentX, contentRight)
	}
	tabRects := make([]ui.Rect, 0, 2)
	var prevX float32 = -1
	for _, label := range []string{"Style", "Background"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("horizontal subtab %q not found", label)
		}
		if r.Y < preview.Y+preview.H {
			t.Errorf("tab %q at y=%.1f overlaps or sits above preview bottom %.1f", label, r.Y, preview.Y+preview.H)
		}
		if r.X <= prevX {
			t.Errorf("tab %q at x=%.1f not left-to-right after %.1f", label, r.X, prevX)
		}
		prevX = r.X
		tabRects = append(tabRects, r)
	}
	for _, label := range []string{"Dynamic", "Online", "Cache"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("Face page still shows extra subtab label %q", label)
		}
	}
	if math.Abs(float64(tabRects[0].Y-tabRects[1].Y)) > 0.5 {
		t.Errorf("subtabs not on one horizontal row: %+v", tabRects)
	}
	if tabRects[1].X+tabRects[1].W > contentRight+0.5 {
		t.Errorf("last subtab right %.1f beyond content right %.1f", tabRects[1].X+tabRects[1].W, contentRight)
	}

	selectFaceSubtab(t, st, "Background")
	for _, label := range []string{"Mode", "Single", "Rotate", "Beach sunset", "No background", "Choose Image…"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("Background tab missing %q", label)
		}
	}
	for _, label := range []string{"Face style", "Classic face"} {
		if hasLabel(st.tt, label) {
			t.Errorf("Background tab still shows style label %q", label)
		}
	}
	bgState := st.s.scrollState("face-background")
	if bgState.MaxY <= 0 {
		t.Fatalf("Background scroll MaxY = %.1f, want scrollable tab", bgState.MaxY)
	}
	scrollFaceContent(st, 240)
	if bgState.Y <= 0 {
		t.Fatalf("Background scroll Y = %.1f after wheel/precise scroll, want > 0", bgState.Y)
	}
	previewAfterScroll, _ := facePreviewAtTop(t, st)
	if math.Abs(float64(previewAfterScroll.Y-preview.Y)) > 0.5 || math.Abs(float64(previewAfterScroll.W-preview.W)) > 0.5 {
		t.Errorf("preview changed from %+v to %+v while tab content scrolled", preview, previewAfterScroll)
	}
	for i, label := range []string{"Style", "Background"} {
		r, ok := st.tt.Find(label)
		if !ok || math.Abs(float64(r.Y-tabRects[i].Y)) > 0.5 {
			t.Errorf("subtab %q moved or vanished while content scrolled: %+v ok=%v", label, r, ok)
		}
	}

	for _, label := range []string{"Aurora Flow", "Night Drift", "Water Light", "Day Cycle"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("Background tab missing dynamic %q", label)
		}
	}
	if hasLabel(st.tt, "Classic face") {
		t.Error("Background tab shows style content instead of dynamic content")
	}

	w.gallery = &onlineGallery{list: func(int) ([]onlinePhoto, error) { return nil, nil }, cacheDir: t.TempDir()}
	scrollSubLabelFully(st, "Online gallery")
	for _, label := range []string{"Online gallery", "Fresh photos from the web, cached on this device.", "Photos from Picsum"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("Background tab missing online %q", label)
		}
	}
	for _, label := range []string{"Previous", "Next", "Page 11"} {
		if hasLabel(st.tt, label) {
			t.Errorf("Background tab still shows manual pager label %q", label)
		}
	}
	if hasLabel(st.tt, "Online image cache") || hasLabel(st.tt, "Clear Image Cache") {
		t.Error("Face Background tab still shows image cache controls")
	}

	selectFaceSubtab(t, st, "Style")
	scrollFaceTop(st)
	for _, label := range []string{"Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text"} {
		if !hasLabel(st.tt, label) {
			t.Errorf("Style tab missing %q", label)
		}
	}
	if len(saved) != 0 {
		t.Errorf("tab navigation persisted %+v", saved)
	}
}

func TestSettingsFaceSubtabsHiddenForUnsupportedFaces(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	bgLabels := []string{
		"Background", "Dynamic", "Online", "Cache",
		"Beach sunset", "Choose Image…", "Aurora Flow", "Online gallery", "Online image cache",
	}
	for _, face := range []int{faceClassic, faceHandwritten, faceFlip, faceScript} {
		t.Run(faceNames[face], func(t *testing.T) {
			w := &widget{
				pinned:       defaultPinned,
				pinnedPlaces: defaultPinnedPlaces(),
				face:         face,
				lang:         langEN,
				systemLang:   langEN,
				wallpapers:   defaultFaceWallpapers(),
				now:          fixed,
				gallery:      &onlineGallery{cacheDir: t.TempDir()},
				saveLook:     func(prefs) {},
			}
			st := newSettingsTester(t, w, now)
			st.switchTab("Face")
			st.settle()
			supported := faceSupportsBackground(face)
			if supported {
				for _, label := range []string{"Style", "Background"} {
					if !hasLabel(st.tt, label) {
						t.Errorf("supported face %d missing subtab %q", face, label)
					}
				}
				for _, label := range []string{"Dynamic", "Online", "Cache"} {
					if hasLabel(st.tt, label) {
						t.Errorf("supported face %d shows extra subtab %q", face, label)
					}
				}
				if !hasLabel(st.tt, "Face style") {
					t.Error("supported face initial Style tab missing style section")
				}
			} else {
				for _, label := range bgLabels {
					if hasLabel(st.tt, label) {
						t.Errorf("unsupported face %d shows background tab content %q", face, label)
					}
				}
				if !hasLabel(st.tt, "Face style") {
					t.Errorf("unsupported face %d missing style section", face)
				}
			}
		})
	}
}

func TestSettingsFaceTabSwitchesDraftFace(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() { refreshCalls++ },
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
	preview, classicImg := facePreviewAtTop(t, st)
	if preview.Y != faceContentTop() {
		t.Errorf("preview y = %.1f, want fixed top %.1f", preview.Y, faceContentTop())
	}
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	cols := responsiveGridCols(innerW, settingsFaceCardGap, settingsFaceCardMinW)
	cellW, cellH := responsiveGridTile(innerW, settingsFaceCardGap, cols, settingsFaceCardAspect)
	var cards [faceCount]ui.Rect
	for i := 0; i < faceCount; i++ {
		label := w.lang.faceLabel(i)
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("face card %q not found", label)
		}
		if r.H < cellH-0.5 {
			scrollFaceContent(st, cellH-r.H+4)
			r, ok = st.tt.Find(label)
			if !ok {
				t.Fatalf("face card %q not found after scrolling", label)
			}
			scrollFaceTop(st)
		}
		cards[i] = r
		if math.Abs(float64(r.W-cellW)) > 0.5 || math.Abs(float64(r.H-cellH)) > 0.5 {
			t.Errorf("face card %q size = %.1fx%.1f, want %.1fx%.1f", label, r.W, r.H, cellW, cellH)
		}
	}
	for i := 0; i < cols && i < faceCount; i++ {
		if math.Abs(float64(cards[i].Y-cards[0].Y)) > 0.5 {
			t.Errorf("face cards in row 0 not aligned: %+v", cards)
		}
	}
	if cols < faceCount {
		if cards[cols].Y <= cards[0].Y+cards[0].H {
			t.Errorf("second face card row overlaps first: %+v", cards)
		}
		if gap := cards[cols].Y - (cards[0].Y + cards[0].H); math.Abs(float64(gap-settingsFaceCardGap)) > 0.5 {
			t.Errorf("face card row gap = %.1f, want %d", gap, settingsFaceCardGap)
		}
		if cols+1 < faceCount && math.Abs(float64(cards[cols+1].Y-cards[cols].Y)) > 0.5 {
			t.Errorf("second face card row not aligned: %+v", cards)
		}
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
	if w.face != faceClassic || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Error("draft face change mutated the base widget")
	}
	if len(saved) != 0 || refreshCalls != 0 {
		t.Errorf("draft face change saved=%+v refreshed=%d before Save", saved, refreshCalls)
	}
	assertFaceClockFrozen(t, mainTT, classicClock, now)
	if !hasLabel(st.tt, "Unsaved face changes") {
		t.Error("unsaved face hint missing after face change")
	}
	flipImg := snapshotRGBA(st.tt.Image())
	if n := faceRectDiffCount(classicImg, flipImg, preview); n < 1000 {
		t.Errorf("preview changed pixels = %d, want substantial live preview change", n)
	}
	if _, ok := st.tt.Find("Style"); !ok {
		t.Error("Flip face did not reveal horizontal subtabs")
	}
	selectFaceSubtab(t, st, "Background")
	bringFaceLabelIntoView(st, "Beach sunset")
	st.click("Beach sunset")
	st.settle()
	if draft.wallpaper.Spec != builtinBackgroundPrefix+"beach" || draft.background == nil {
		t.Fatalf("draft flip wallpaper = %+v, want beach", draft.wallpaper)
	}
	if w.background != nil || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Error("draft background mutated base before Save")
	}
	selectFaceSubtab(t, st, "Style")
	scrollFaceTop(st)
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d after Handwritten face, want %d", draft.face, faceHandwritten)
	}
	if hasLabel(st.tt, "Background") || hasLabel(st.tt, "Online") {
		t.Error("Handwritten face retained background subtabs")
	}
	if hasLabel(st.tt, "Caveat") && !hasLabel(st.tt, "Face style") {
		t.Error("Handwritten style layout missing style section")
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" {
		t.Fatalf("draft handFont = %q after Caveat, want caveat", draft.handFont)
	}
	scrollFaceTop(st)
	st.click("Classic face")
	st.settle()
	if draft.face != faceClassic {
		t.Fatalf("draft face = %d after Classic face, want classic", draft.face)
	}
	if hasLabel(st.tt, "Caveat") {
		t.Error("Classic face page still renders handwriting font cells")
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v before Save, want none", saved)
	}
	scrollFaceTop(st)
	st.click("Flip clock")
	st.settle()
	if draft.face != faceFlip || w.face != faceClassic {
		t.Fatalf("draft face=%d base face=%d after second Flip click", draft.face, w.face)
	}
	selectFaceSubtab(t, st, "Background")
	if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
		t.Errorf("flip background draft lost: %+v", draft.wallpapers[faceBackgroundFlip])
	}
	st.click("Save")
	st.settle()
	if w.face != faceFlip || w.background == nil {
		t.Fatalf("base after Save face=%d background=%v, want flip beach", w.face, w.background)
	}
	if len(saved) != 1 || saved[0].Face != faceFlip || saved[0].Font != "caveat" ||
		saved[0].Wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
		t.Fatalf("saved = %+v, want one flip record with font and background", saved)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh main clock")
	}
	mainTT.Frame()
	settleSettings(t, mainTT)
	if rectPixelsEqual(classicClock, snapshotRGBA(mainTT.Image()), ui.Rect{X: 0, Y: 0, W: 160, H: 160}) {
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
				pinned:       defaultPinned,
				pinnedPlaces: defaultPinnedPlaces(),
				face:         tc.face,
				lang:         langEN,
				systemLang:   langEN,
				wallpapers:   defaultFaceWallpapers(),
				now:          func(time.Time) time.Time { return now },
				saveLook:     func(prefs) {},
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
				pinned:       defaultPinned,
				pinnedPlaces: defaultPinnedPlaces(),
				face:         tc.face,
				lang:         langEN,
				systemLang:   langEN,
				theme:        "dark",
				wallpapers:   defaultFaceWallpapers(),
				now:          func(time.Time) time.Time { return now },
				saveLook:     func(prefs) {},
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

func TestSettingsFacePreviewReflectsImmediateFormatThemeAndTime(t *testing.T) {
	now := defaultSettingsNow()
	current := now
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return current },
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	r, img24 := facePreviewAtTop(t, st)
	draft.setHour12(true)
	st.frame()
	_, img12 := facePreviewAtTop(t, st)
	if rectPixelsEqual(img24, img12, r) {
		t.Error("12-hour preview matches 24-hour preview")
	}
	if !w.hour12 || !draft.hour12 {
		t.Error("hour12 change was not applied immediately")
	}
	draft.setThemePreference("dark")
	st.frame()
	_, darkImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(img12, darkImg, r) {
		t.Error("dark theme preview matches light theme preview")
	}
	if w.theme != "dark" {
		t.Errorf("base theme = %q after Dark, want immediate dark", w.theme)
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
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceHandwritten,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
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
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	cols := responsiveGridCols(innerW, settingsFontGap, settingsFontMinW)
	fontW, fontH := responsiveGridTile(innerW, settingsFontGap, cols, settingsFontAspect)
	if math.Abs(float64(caveatRect.W-fontW)) > 0.5 || math.Abs(float64(caveatRect.H-fontH)) > 0.5 {
		t.Errorf("Caveat cell = %+v, want %.1fx%.1f cell", caveatRect, fontW, fontH)
	}
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" || w.handFont != "" || len(saved) != 0 {
		t.Fatalf("after Caveat: draft=%q base=%q saved=%+v, want draft caveat only", draft.handFont, w.handFont, saved)
	}
	_, after := facePreviewAtTop(t, st)
	if rectPixelsEqual(before, after, preview) {
		t.Error("preview pixels did not change after switching font")
	}
	bringFaceLabelIntoView(st, "System script")
	st.click("System script")
	st.settle()
	if draft.handFont != "" || len(saved) != 0 {
		t.Fatalf("after System script: draft=%q saved=%+v", draft.handFont, saved)
	}
	_, restored := facePreviewAtTop(t, st)
	if !rectPixelsEqual(before, restored, preview) {
		t.Error("preview did not return to system script rendering")
	}
}

func TestSettingsFaceInkPreviewUpdates(t *testing.T) {
	if testing.Short() {
		t.Skip("hundreds of animated preview frames; run without -short")
	}
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	preview, solidImg := facePreviewAtTop(t, st)
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	if draft.scriptColor != "gradient:sunset" || w.scriptColor != "" || len(saved) != 0 {
		t.Fatalf("after Gradient: draft=%q base=%q saved=%+v", draft.scriptColor, w.scriptColor, saved)
	}
	_, gradImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(solidImg, gradImg, preview) {
		t.Error("preview pixels did not change after choosing Gradient ink")
	}
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	gradientTiles := scriptInkPresetsFor(scriptInkKindGradient)
	gradientCols := responsiveGridCols(innerW, settingsInkGap, settingsGradientMinW)
	gradientW, gradientH := responsiveGridTile(innerW, settingsInkGap, gradientCols, settingsGradientAspect)
	rows := map[int]int{}
	for _, p := range gradientTiles {
		label := w.lang.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if math.Abs(float64(r.H-gradientH)) > 0.5 || math.Abs(float64(r.W-gradientW)) > 0.5 {
			t.Errorf("gradient tile %q size = %.1fx%.1f, want %.1fx%.1f", label, r.W, r.H, gradientW, gradientH)
		}
		rows[int(math.Round(float64(r.Y)))]++
	}
	wantRows := (len(gradientTiles) + gradientCols - 1) / gradientCols
	if len(rows) != wantRows {
		t.Errorf("gradient tile rows = %v, want %d rows", rows, wantRows)
	}
	wantCounts := map[int]int{}
	for i := 0; i < wantRows; i++ {
		n := gradientCols
		if i == wantRows-1 {
			n = len(gradientTiles) - i*gradientCols
		}
		wantCounts[n]++
	}
	gotCounts := map[int]int{}
	for _, n := range rows {
		gotCounts[n]++
	}
	for n, want := range wantCounts {
		if gotCounts[n] != want {
			t.Errorf("gradient tile rows = %v, want row sizes %v", rows, wantCounts)
			break
		}
	}
	if r := bringFaceLabelIntoView(st, "Ocean"); r.W < gradientW-1 {
		t.Errorf("Ocean tile width = %.1f, want responsive %.1f tile", r.W, gradientW)
	}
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
	if rectPixelsEqual(oceanImg, glassImg, preview) || rectPixelsEqual(solidImg, glassImg, preview) {
		t.Error("glass preview did not update distinctly")
	}
	saturated := faceRectPixelCount(glassImg, preview, func(c color.RGBA) bool {
		hi := max(c.R, max(c.G, c.B))
		lo := min(c.R, min(c.G, c.B))
		return c.A >= 200 && hi >= 150 && hi-lo >= 60
	})
	if saturated < 10000 {
		t.Errorf("glass preview colorful backdrop pixels = %d, want visible colorful backdrop", saturated)
	}
	glassCols := responsiveGridCols(innerW, settingsInkGap, settingsGlassMinW)
	glassW, glassH := responsiveGridTile(innerW, settingsInkGap, glassCols, settingsGlassAspect)
	glassRows := map[int]int{}
	for _, p := range scriptInkPresetsFor(scriptInkKindGlass) {
		label := w.lang.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if math.Abs(float64(r.H-glassH)) > 0.5 || math.Abs(float64(r.W-glassW)) > 0.5 || r.H < 70 {
			t.Errorf("glass tile %q size = %.1fx%.1f, want %.1fx%.1f", label, r.W, r.H, glassW, glassH)
		}
		glassRows[int(math.Round(float64(r.Y)))]++
	}
	wantGlassRows := (len(scriptInkPresetsFor(scriptInkKindGlass)) + glassCols - 1) / glassCols
	if len(glassRows) != wantGlassRows {
		t.Errorf("glass tile rows = %v, want %d rows", glassRows, wantGlassRows)
	}
	wantGlassCounts := map[int]int{}
	for i := 0; i < wantGlassRows; i++ {
		n := glassCols
		if i == wantGlassRows-1 {
			n = len(scriptInkPresetsFor(scriptInkKindGlass)) - i*glassCols
		}
		wantGlassCounts[n]++
	}
	gotGlassCounts := map[int]int{}
	for _, n := range glassRows {
		gotGlassCounts[n]++
	}
	for n, want := range wantGlassCounts {
		if gotGlassCounts[n] != want {
			t.Errorf("glass tile rows = %v, want row sizes %v", glassRows, wantGlassCounts)
			break
		}
	}
	bringFaceLabelIntoView(st, "Prism")
	st.click("Prism")
	st.settle()
	if draft.scriptColor != "glass:prism" || w.scriptColor != "" || len(saved) != 0 {
		t.Errorf("Prism: draft=%q base=%q saved=%+v", draft.scriptColor, w.scriptColor, saved)
	}
	_, prismImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(glassImg, prismImg, preview) {
		t.Error("preview pixels did not change between Clear and Prism glass")
	}
}

func TestSettingsFaceSaveCommitsFaceFontAndInk(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceClassic,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten || w.face != faceClassic || len(saved) != 0 {
		t.Fatalf("after Handwritten face: draft=%d base=%d saved=%+v", draft.face, w.face, saved)
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" || w.handFont != "" || len(saved) != 0 {
		t.Fatalf("after Caveat: draft=%q base=%q saved=%+v", draft.handFont, w.handFont, saved)
	}
	scrollFaceTop(st)
	st.click("Handwritten text")
	st.settle()
	if draft.face != faceScript || w.face != faceClassic || len(saved) != 0 {
		t.Fatalf("after Handwritten text: draft=%d base=%d saved=%+v", draft.face, w.face, saved)
	}
	if draft.handFont != "caveat" {
		t.Errorf("switching to script lost hand-font draft: %q", draft.handFont)
	}
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	bringFaceLabelIntoView(st, "Ocean")
	st.click("Ocean")
	st.settle()
	if draft.scriptColor != "gradient:ocean" || w.scriptColor != "" || len(saved) != 0 {
		t.Fatalf("after Ocean: draft=%q base=%q saved=%+v", draft.scriptColor, w.scriptColor, saved)
	}
	if !hasLabel(st.tt, "Unsaved face changes") {
		t.Error("unsaved face hint missing before Save")
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 {
		t.Fatalf("saved records = %d, want 1 after Save", len(saved))
	}
	if w.face != faceScript || w.handFont != "caveat" || w.scriptColor != "gradient:ocean" {
		t.Errorf("base after Save = face %d font %q ink %q", w.face, w.handFont, w.scriptColor)
	}
	got := saved[0]
	if got.Face != faceScript || got.Font != "caveat" || got.ScriptColor != "gradient:ocean" {
		t.Errorf("saved = face %d font %q ink %q", got.Face, got.Font, got.ScriptColor)
	}
	if got.Previous == nil || got.Previous.Face != faceClassic || got.Previous.Font != "" || got.Previous.ScriptColor != "" {
		t.Errorf("saved previous = %+v, want classic blank look", got.Previous)
	}
	if hasLabel(st.tt, "Unsaved face changes") {
		t.Error("unsaved face hint still shown after Save")
	}
	if _, ok := st.tt.Find("Previous face"); !ok {
		t.Error("Previous face control missing after Save")
	}
}

func TestSettingsFaceDraftDiscardAndPrevious(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	baseLook := faceLookSnapshot(w)
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	scrollFaceTop(st)
	st.click("Handwritten face")
	st.settle()
	bringFaceLabelIntoView(st, "Sacramento")
	st.click("Sacramento")
	st.settle()
	scrollFaceTop(st)
	st.click("Handwritten text")
	st.settle()
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	bringFaceLabelIntoView(st, "Aurora")
	st.click("Aurora")
	st.settle()
	if draft.face != faceScript || draft.handFont != "sacramento" || draft.scriptColor != "gradient:aurora" {
		t.Fatalf("draft look = face %d font %q ink %q", draft.face, draft.handFont, draft.scriptColor)
	}
	if !lookEqual(faceLookSnapshot(w), baseLook) || len(saved) != 0 {
		t.Fatal("draft edits mutated base or persisted")
	}
	st.s.close()
	if w.face != faceScript || w.handFont != "" || w.scriptColor != "" || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Errorf("base look after close = face %d font %q ink %q", w.face, w.handFont, w.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after close", saved)
	}
}

func TestSettingsFaceTabChinese(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceHandwritten,
		lang:         langZH,
		systemLang:   langZH,
		wallpapers:   defaultFaceWallpapers(),
		gallery:      &onlineGallery{list: func(int) ([]onlinePhoto, error) { return nil, nil }, cacheDir: t.TempDir()},
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	assertSettingsLabelsInside(t, st.tt, []string{"设置", "通用", "时钟", "表盘", "关于"}, st.width, st.height)
	st.switchTab("表盘")
	assertSettingsLabelsInside(t, st.tt, []string{
		"预览", "表盘样式", "经典表盘", "手写表盘", "翻页时钟", "手写文字", "保存", "返回上一次表盘",
	}, st.width, st.height)
	if hasLabel(st.tt, "背景") || hasLabel(st.tt, "在线") || hasLabel(st.tt, "缓存") {
		t.Error("手写表盘 showed background subtabs")
	}
	for _, label := range []string{"手写字体", "用于手写表盘和手写文字。", "系统手写", "Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if draft.handFont != "caveat" || w.handFont != "" {
		t.Fatalf("after Chinese Caveat: draft=%q base=%q", draft.handFont, w.handFont)
	}
	scrollFaceTop(st)
	st.click("翻页时钟")
	st.settle()
	if draft.face != faceFlip {
		t.Fatalf("draft face = %d after 翻页时钟, want %d", draft.face, faceFlip)
	}
	for _, label := range []string{"样式", "背景"} {
		if !hasLabel(st.tt, label) {
			t.Errorf("flip face missing Chinese subtab %q", label)
		}
	}
	for _, label := range []string{"动态", "在线", "缓存"} {
		if hasLabel(st.tt, label) {
			t.Errorf("flip face shows extra Chinese subtab %q", label)
		}
	}
	selectFaceSubtab(t, st, "背景")
	for _, label := range []string{"背景图片", "背景图片仅保存在当前表盘下。", "模式", "单张", "轮换", "选择图片…"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("背景 tab missing %q", label)
		}
	}
	for _, label := range []string{"动态壁纸", "在线图库", "从网络加载并缓存在本机的图片。", "图片来自 Picsum"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("背景 tab missing merged %q", label)
		}
	}
	if hasLabel(st.tt, "在线图片缓存") || hasLabel(st.tt, "清除图片缓存") {
		t.Error("表盘页面 still shows image cache section")
	}
	st.switchTab("关于")
	st.frame()
	for _, label := range []string{"在线图片缓存", "清除图片缓存", "暂无在线图片缓存。"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("关于 tab missing cache %q", label)
		}
	}
	st.switchTab("表盘")
	selectFaceSubtab(t, st, "样式")
	scrollFaceTop(st)
	st.click("手写文字")
	st.settle()
	if draft.face != faceScript {
		t.Fatalf("draft face = %d after 手写文字, want script", draft.face)
	}
	for _, label := range []string{"文字颜色", "纯色", "渐变", "液态玻璃"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "渐变")
	st.click("渐变")
	st.settle()
	if draft.scriptColor != "gradient:sunset" {
		t.Fatalf("draft scriptColor = %q after 渐变", draft.scriptColor)
	}
	for _, label := range []string{"日落", "海洋", "极光", "糖果", "流金", "霓虹", "星河", "薄荷", "为时钟文字铺上流动的色彩。"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "液态玻璃")
	st.click("液态玻璃")
	st.settle()
	if draft.scriptColor != "glass:clear" {
		t.Fatalf("draft scriptColor = %q after 液态玻璃", draft.scriptColor)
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
	if !draft.pickerOpen || w.pickerOpen {
		t.Fatalf("picker open: draft=%v base=%v", draft.pickerOpen, w.pickerOpen)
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
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen || w.pickerOpen {
		t.Fatalf("picker open: draft=%v base=%v", draft.pickerOpen, w.pickerOpen)
	}
	if draft.settingsTab != settingsTabFace {
		t.Errorf("draft settingsTab = %d while picker open, want Face", draft.settingsTab)
	}
	assertSettingsLabelsInside(t, st.tt, []string{"Back", "Done", "Pick from Screen", "Text color", "Saturation and brightness", "Hue", "Opacity"}, st.width, st.height)
	for _, label := range []string{"Face style", "Black / White"} {
		if hasLabel(st.tt, label) {
			t.Errorf("picker view still shows Face style label %q", label)
		}
	}
	if r, ok := st.tt.Find("Preview"); !ok || r.Y != faceContentTop() {
		t.Errorf("picker hid or moved fixed preview: %+v ok=%v", r, ok)
	}
	st.click("Done")
	st.settle()
	if draft.pickerOpen {
		t.Error("Done did not close color picker")
	}
	if !hasLabel(st.tt, "Face style") {
		t.Error("Face page missing after closing picker with Done")
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	st.click("Back")
	st.settle()
	if draft.pickerOpen || !hasLabel(st.tt, "Face style") {
		t.Error("Back did not close picker to Face page")
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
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
			pinned:       defaultPinned,
			pinnedPlaces: defaultPinnedPlaces(),
			face:         face,
			lang:         langEN,
			systemLang:   langEN,
			wallpapers:   defaultFaceWallpapers(),
			now:          fixed,
			saveLook:     func(prefs) {},
		}
	}
	refClassicRect, refClassicImg := faceReferencePreview(t, now, refWidget(faceClassic))
	refHandRect, refHandImg := faceReferencePreview(t, now, refWidget(faceHandwritten))
	refScriptRect, refScriptImg := faceReferencePreview(t, now, refWidget(faceScript))

	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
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
	selectFaceSubtab(t, st, "Background")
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
	selectFaceSubtab(t, st, "Style")
	scrollFaceTop(st)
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
		t.Error("script preview without own background does not match reference")
	}
	selectFaceSubtab(t, st, "Background")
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
	selectFaceSubtab(t, st, "Style")
	scrollFaceTop(st)
	st.click("Flip clock")
	st.settle()
	if draft.face != faceFlip || draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" || draft.background == nil {
		t.Fatalf("flip draft after switching back = face %d wallpaper %+v", draft.face, draft.wallpaper)
	}
	_, flipAgain := facePreviewAtTop(t, st)
	if !rectPixelsEqual(flipBeach, flipAgain, preview) {
		t.Error("flip draft background preview changed after switching Flip to Script and back")
	}
	scrollFaceTop(st)
	st.click("Classic face")
	st.settle()
	if draft.face != faceClassic {
		t.Fatalf("draft face = %d after Classic face, want classic", draft.face)
	}
	for _, label := range []string{"Background", "Dynamic", "Online", "Cache", "This background belongs to the selected face only.", "No image", "No background", "Choose Image…", "Online gallery", "Online image cache"} {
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
		t.Error("classic preview does not match no-background reference")
	}
	scrollFaceTop(st)
	st.click("Handwritten face")
	st.settle()
	if draft.face != faceHandwritten {
		t.Fatalf("draft face = %d after Handwritten face, want handwritten", draft.face)
	}
	for _, label := range []string{"Background", "Dynamic", "Online", "Cache", "No image", "No background", "Choose Image…", "Online gallery", "Online image cache"} {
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
		t.Error("handwritten preview does not match no-background reference")
	}
	if draft.wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" ||
		draft.wallpapers[faceBackgroundScript].Spec != builtinBackgroundPrefix+"forest" {
		t.Errorf("draft per-face wallpapers = %+v, want flip beach and script forest preserved", draft.wallpapers)
	}
	if len(saved) != 0 || !lookEqual(faceLookSnapshot(w), baseLook) {
		t.Errorf("draft background edits touched base or saved: saved=%+v", saved)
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

func TestFacePreviewTextPlacement(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	dir := t.TempDir()
	greenPath := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	draft := faceDraftForTest(st)
	selectFaceSubtab(t, st, "Background")
	if !draft.setWallpaperSpec(greenPath) {
		t.Fatal("draft setWallpaperSpec failed")
	}
	st.frame()
	preview, coverImg := facePreviewAtTop(t, st)
	if n := faceRectPixelCount(coverImg, preview, isBackgroundGreen); n < int(preview.W)*int(preview.H)/2 {
		t.Errorf("cover preview green pixels = %d, want the wallpaper covering the card", n)
	}
	draft.setWallpaperPlacement(wallpaperPlacementText)
	st.frame()
	_, textImg := facePreviewAtTop(t, st)
	if rectPixelsEqual(coverImg, textImg, preview) {
		t.Fatal("text placement preview matches the cover preview")
	}
	for _, pt := range [][2]float32{{6, 6}, {preview.W - 7, 6}, {6, preview.H - 7}, {preview.W - 7, preview.H - 7}} {
		if c := pixelAt(textImg, int(preview.X+pt[0]), int(preview.Y+pt[1])); isBackgroundGreen(c) {
			t.Errorf("text placement preview corner at %.0f,%.0f = %v, want the backdrop ground", pt[0], pt[1], c)
		}
	}
	if n := faceRectPixelCount(textImg, preview, isBackgroundGreen); n < 500 {
		t.Errorf("text placement preview green pixels = %d, want glyphs carrying the wallpaper", n)
	}
}

func TestFacePreviewDynamicTextPlacement(t *testing.T) {
	base := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		saveLook:     func(prefs) {},
	}
	if !w.setWallpaperSpec("live:aurora") {
		t.Fatal("setWallpaperSpec live:aurora failed")
	}
	w.setWallpaperPlacement(wallpaperPlacementText)
	view := func(c *ui.Context) {
		st := w.facePreviewStateAt(previewFrameNow(w, c), facePreviewAnimate(w))
		if !st.bg.dynamic || st.placement != wallpaperPlacementText {
			t.Errorf("preview state dynamic=%v placement=%q, want animated aurora with text placement", st.bg.dynamic, st.placement)
		}
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			fill := drawFacePreviewSurface(p, r, 0, st)
			p.Clip(r, 0, func() {
				st.paintFace(p, r, st.face, 0, fill)
			})
		})
	}
	tt := ui.NewTesterWith(view, 120, 70, ui.TesterOptions{Now: base})
	if !tt.FramePending() {
		t.Fatal("dynamic text placement preview did not request animation frames")
	}
	first := snapshotRGBA(tt.Image())
	for _, pt := range [][2]int{{3, 3}, {116, 3}, {3, 66}, {116, 66}} {
		c := pixelAt(first, pt[0], pt[1])
		if int(c.G) >= int(c.R)+12 {
			t.Errorf("preview corner pixel at %v = %v, want the backdrop ground rather than the wallpaper", pt, c)
		}
	}
	green := 0
	for y := 2; y < 68; y++ {
		for x := 2; x < 118; x++ {
			c := pixelAt(first, x, y)
			if int(c.G) >= int(c.R)+12 {
				green++
			}
		}
	}
	if green < 100 {
		t.Errorf("preview green-dominant pixels = %d, want glyph pixels carrying the aurora wallpaper", green)
	}
	tt.Advance(300 * time.Millisecond)
	second := snapshotRGBA(tt.Image())
	if d := faceRectDiffCount(first, second, ui.Rect{W: 120, H: 70}); d < 50 {
		t.Errorf("preview changed %d pixels over 300ms, want the animated wallpaper inside the glyphs", d)
	}
}

func TestFaceSubtabsLayoutOrder(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	preview, _ := facePreviewAtTop(t, st)
	if preview.Y != faceContentTop() {
		t.Errorf("preview y = %.1f, want top %.1f", preview.Y, faceContentTop())
	}
	prevBottom := preview.Y + preview.H
	tabs := make([]ui.Rect, 0, 2)
	for _, label := range []string{"Style", "Background"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("subtab %q not found", label)
		}
		if r.Y < prevBottom-0.5 {
			t.Errorf("subtab %q at y=%.1f above preview bottom %.1f", label, r.Y, prevBottom)
		}
		if len(tabs) > 0 {
			if math.Abs(float64(r.Y-tabs[0].Y)) > 0.5 {
				t.Errorf("subtab %q y=%.1f differs from first tab y=%.1f", label, r.Y, tabs[0].Y)
			}
			if r.X <= tabs[len(tabs)-1].X {
				t.Errorf("subtab %q x=%.1f not after previous tab x=%.1f", label, r.X, tabs[len(tabs)-1].X)
			}
		}
		tabs = append(tabs, r)
	}
	rowBottom := tabs[0].Y + tabs[0].H
	for _, label := range []string{"Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("style content %q missing below subtabs", label)
		}
		if r.Y < rowBottom-0.5 {
			t.Errorf("style content %q at y=%.1f overlaps subtabs bottom %.1f", label, r.Y, rowBottom)
		}
	}
}

func TestFacePreviewDynamicBackgroundAnimates(t *testing.T) {
	base := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		wallpaper:    wallpaperConfig{Mode: wallpaperModeSingle, Spec: "live:aurora"},
		saveLook:     func(prefs) {},
	}
	if !facePreviewAnimate(w) {
		t.Fatal("live dynamic preview should animate when no fixed clock override is set")
	}
	fixed := func(time.Time) time.Time { return base }
	if facePreviewAnimate(&widget{now: fixed}) {
		t.Fatal("fixed test clock should disable preview animation")
	}
	view := func(c *ui.Context) {
		st := w.facePreviewStateAt(previewFrameNow(w, c), facePreviewAnimate(w))
		if !st.animate || !st.bg.dynamic {
			t.Errorf("preview state animate=%v dynamic=%v, want animated dynamic background", st.animate, st.bg.dynamic)
		}
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			drawFacePreviewSurface(p, r, 0, st)
		})
	}
	tt := ui.NewTesterWith(view, 96, 60, ui.TesterOptions{Now: base})
	if !tt.FramePending() {
		t.Fatal("dynamic preview did not request animation frames")
	}
	r := ui.Rect{W: 96, H: 60}
	first := snapshotRGBA(tt.Image())
	tt.Advance(280 * time.Millisecond)
	second := snapshotRGBA(tt.Image())
	if d := faceRectDiffCount(first, second, r); d < 200 {
		t.Errorf("dynamic preview changed %d pixels over 280ms, want animated shader background", d)
	}
	tt.Frame()
	tt.Advance(280 * time.Millisecond)
	third := snapshotRGBA(tt.Image())
	if d := faceRectDiffCount(second, third, r); d < 200 {
		t.Errorf("dynamic preview changed %d pixels after rebuild, want continuous animation", d)
	}
}

func TestFaceStaticPreviewDoesNotRequestAnimationFrames(t *testing.T) {
	base := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return base },
		saveLook:     func(prefs) {},
	}
	s := newSettingsWindow(w, nil)
	tt := ui.NewTesterWith(s.view, settingsWindowW, settingsWindowH, ui.TesterOptions{Now: base})
	w.settingsWin = s
	tt.Frame()
	for i := 0; i < 10 && tt.FramePending(); i++ {
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	if err := tt.Click("Face"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10 && tt.FramePending(); i++ {
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	if tt.FramePending() {
		t.Error("static face preview kept requesting animation frames")
	}
}
