package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func risoPixelsClose(a, b *image.RGBA, tol int) bool {
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		if d < 0 {
			d = -d
		}
		if d > tol {
			return false
		}
	}
	return true
}

func risoTestNow() time.Time {
	return time.Date(2026, 12, 22, 16, 42, 10, 0, clock.Belgrade)
}

func risoCountInk(img image.Image, x0, y0, x1, y1 int, want ui.Color, tol int) int {
	b := img.Bounds()
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			if c.A < 200 {
				continue
			}
			dr := int(c.R) - int(want.R)
			dg := int(c.G) - int(want.G)
			db := int(c.B) - int(want.B)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr <= tol && dg <= tol && db <= tol {
				n++
			}
		}
	}
	return n
}

func TestRisoFaceRegistrationAndCopy(t *testing.T) {
	idx, ok := faceByName("riso")
	if !ok || idx != faceRiso {
		t.Fatalf("faceByName(riso) = %d, %v; want %d, true", idx, ok, faceRiso)
	}
	if faceRiso != faceCount-1 {
		t.Errorf("faceRiso = %d, want last face index %d", faceRiso, faceCount-1)
	}
	if faceSupportsBackground(faceRiso) {
		t.Error("riso face should not support wallpaper backgrounds")
	}
	if got := langEN.faceLabel(faceRiso); got != "Riso Christmas" {
		t.Errorf("EN riso label = %q", got)
	}
	if got := langZH.faceLabel(faceRiso); got != "新波普 RISO" {
		t.Errorf("ZH riso label = %q", got)
	}
	now := risoTestNow()
	if got := risoDateText(now); got != "TUE · DEC 22 · 2026" {
		t.Errorf("risoDateText = %q", got)
	}
	if got := risoDateText(time.Date(2026, 12, 25, 9, 0, 0, 0, clock.Belgrade)); got != "FRI · DEC 25 · 2026" {
		t.Errorf("risoDateText christmas = %q", got)
	}
	if risoBlackPillText != "MERRY CHRISTMAS" || risoLimePillText != "DEC 25 · 00:00" || risoIssueText != "GLOBAL CLOCK — CHRISTMAS COUNTDOWN" || risoPaperMark != "NO. 01 · RISO POP" {
		t.Errorf("riso fixed copy changed: %q %q %q %q", risoBlackPillText, risoLimePillText, risoIssueText, risoPaperMark)
	}
	for _, phrase := range risoMarqueePhrases {
		if phrase != "MERRY CHRISTMAS" {
			t.Errorf("riso marquee phrase = %q, want fixed MERRY CHRISTMAS", phrase)
		}
	}
}

func TestRisoFaceCopyIsFixedAcrossLanguages(t *testing.T) {
	now := risoTestNow()
	enImg := renderFace(t, faceRiso, false, testSize, now).Image()
	w := &widget{face: faceRiso, lang: langZH, pinned: defaultPinned}
	w.now = func(time.Time) time.Time { return now }
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	zhImg := tt.Image()
	if !risoPixelsClose(enImg, zhImg, 1) {
		t.Error("riso fixed-copy poster changed with UI language")
	}
}

func renderRisoColorway(t *testing.T, colorway string, dark bool, size int, now time.Time) *image.RGBA {
	t.Helper()
	w := &widget{face: faceRiso, risoColor: colorway, systemDark: dark, pinned: defaultPinned}
	w.now = func(time.Time) time.Time { return now }
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt.Image()
}

func TestRisoFaceColorways(t *testing.T) {
	now := risoTestNow()
	classicLight := renderRisoColorway(t, risoColorwayClassic, false, testSize, now)
	classicDark := renderRisoColorway(t, risoColorwayClassic, true, testSize, now)
	classicChristmas := renderRisoColorway(t, risoColorwayChristmas, false, testSize, now)
	cobalt := renderRisoColorway(t, risoColorwayCobalt, false, testSize, now)
	tomato := renderRisoColorway(t, risoColorwayTomato, false, testSize, now)
	images := []*image.RGBA{classicLight, classicDark, classicChristmas, cobalt, tomato}
	for i := range images {
		for j := 0; j < i; j++ {
			if bytes.Equal(images[i].Pix, images[j].Pix) {
				t.Errorf("riso colorways %d and %d render identically", j, i)
			}
		}
	}
	for _, colorway := range []string{risoColorwayClassic, risoColorwayChristmas, risoColorwayCobalt, risoColorwayTomato} {
		light := renderRisoColorway(t, colorway, false, testSize, now)
		dark := renderRisoColorway(t, colorway, true, testSize, now)
		if bytes.Equal(light.Pix, dark.Pix) {
			t.Errorf("riso colorway %q ignores light and dark themes", colorway)
		}
	}
	if got := normalizeRisoColor(""); got != risoColorwayChristmas {
		t.Errorf("default colorway = %q, want classic christmas", got)
	}
	if got := normalizeRisoColor("original"); got != risoColorwayClassic {
		t.Errorf("normalizeRisoColor(original) = %q", got)
	}
	defaultImg := renderRisoColorway(t, "", false, testSize, now)
	if !risoPixelsClose(defaultImg, classicChristmas, 1) {
		t.Error("empty colorway did not use the classic christmas palette")
	}
	corner := func(img *image.RGBA) color.RGBA { return pixelAt(img, 12, toolbarHeight+30) }
	if c := corner(classicChristmas); c.A != 255 || c.R < 200 || c.G < 190 || c.B < 150 || c.R <= c.B {
		t.Errorf("classic christmas poster corner = %v, want warm ivory paper", c)
	}
	if c := corner(cobalt); c.A != 255 || c.B < 180 || c.R > 120 || c.G > 140 {
		t.Errorf("cobalt poster corner = %v, want cobalt paper", c)
	}
	if c := corner(tomato); c.A != 255 || c.R < 190 || c.G > 130 || c.B > 140 {
		t.Errorf("tomato poster corner = %v, want red paper", c)
	}
	if got := normalizeRisoColor(" Classic-Christmas "); got != risoColorwayChristmas {
		t.Errorf("normalizeRisoColor(Classic-Christmas) = %q", got)
	}
	if got := normalizeRisoColor(" Blue "); got != risoColorwayCobalt {
		t.Errorf("normalizeRisoColor(Blue) = %q", got)
	}
	if got := normalizeRisoColor("RED"); got != risoColorwayTomato {
		t.Errorf("normalizeRisoColor(RED) = %q", got)
	}
	if got := normalizeRisoColor("bogus"); got != risoColorwayChristmas {
		t.Errorf("normalizeRisoColor(bogus) = %q, want default classic christmas", got)
	}
	if got := normalizeStoredRisoColor("bogus"); got != "" {
		t.Errorf("normalizeStoredRisoColor(bogus) = %q, want empty", got)
	}
	christmas := time.Date(2026, 12, 25, 12, 0, 0, 0, clock.Belgrade)
	cobaltXmas := renderRisoColorway(t, risoColorwayCobalt, false, testSize, christmas)
	tomatoXmas := renderRisoColorway(t, risoColorwayTomato, false, testSize, christmas)
	christmasXmas := renderRisoColorway(t, risoColorwayChristmas, false, testSize, christmas)
	if bytes.Equal(cobaltXmas.Pix, tomatoXmas.Pix) {
		t.Error("cobalt and tomato christmas posters render identically")
	}
	if bytes.Equal(christmasXmas.Pix, cobaltXmas.Pix) || bytes.Equal(christmasXmas.Pix, tomatoXmas.Pix) {
		t.Error("classic christmas and other christmas posters render identically")
	}
	if corner := pixelAt(christmasXmas, 12, toolbarHeight+30); corner.A != 255 || corner.R < 190 || corner.R > 246 {
		t.Errorf("classic christmas light overprint corner = %v, want themed light paper", corner)
	}
	christmasXmasDark := renderRisoColorway(t, risoColorwayChristmas, true, testSize, christmas)
	if corner := pixelAt(christmasXmasDark, 12, toolbarHeight+30); corner.A != 255 || corner.R > 48 || corner.R < 15 {
		t.Errorf("classic christmas dark overprint corner = %v, want themed charcoal paper", corner)
	}
}

func TestRisoColorwayPrefsAndDraft(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := savePrefs(path, prefs{Face: faceRiso, RisoColor: " Cobalt "}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"risoColor": "cobalt"`) {
		t.Errorf("saved prefs missing normalized risoColor: %s", raw)
	}
	if got := loadPrefs(path).RisoColor; got != risoColorwayCobalt {
		t.Errorf("loaded risoColor = %q, want cobalt", got)
	}
	if err := savePrefs(path, prefs{Face: faceRiso, RisoColor: "bogus"}); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(path)
	if strings.Contains(string(raw), `"risoColor"`) {
		t.Errorf("invalid risoColor was persisted: %s", raw)
	}
	var saved []prefs
	w := &widget{face: faceRiso, pinned: defaultPinned, deferPersistence: true, saveLook: func(p prefs) { saved = append(saved, p) }}
	w.setRisoColor("tomato")
	if w.risoColor != risoColorwayTomato || len(saved) != 0 {
		t.Errorf("draft risoColor = %q saved=%d, want draft tomato with no persistence", w.risoColor, len(saved))
	}
	w.deferPersistence = false
	w.setRisoColor("cobalt")
	if len(saved) != 1 || saved[0].RisoColor != risoColorwayCobalt {
		t.Errorf("saved risoColor prefs = %+v, want cobalt", saved)
	}
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)
	view := &widget{face: faceRiso, lang: langEN, pinned: defaultPinned}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Width(420).Children(func() {
			view.settingsRisoColorSection(c, 380)
		})
	}, 420, 150, ui.TesterOptions{Now: now})
	tt.Frame()
	if !tt.HasText("Original") || !tt.HasText("Classic Christmas") || !tt.HasText("Cobalt Pop") || !tt.HasText("Tomato Pop") {
		t.Fatal("Riso colorway section missing choices")
	}
	orig, okOrig := tt.Find("Original")
	classic, okClassic := tt.Find("Classic Christmas")
	if !okOrig || !okClassic {
		t.Fatal("Riso colorway choices missing labels")
	}
	if classic.X <= orig.X+orig.W {
		t.Errorf("colorway choices are squeezed together: Original=%+v Classic Christmas=%+v", orig, classic)
	}
	if err := tt.Click("Classic Christmas"); err != nil {
		t.Fatalf("clicking Classic Christmas: %v", err)
	}
	tt.Frame()
	if view.risoColor != risoColorwayChristmas {
		t.Errorf("risoColor after Classic Christmas = %q", view.risoColor)
	}
	if err := tt.Click("Tomato Pop"); err != nil {
		t.Fatalf("clicking Tomato Pop: %v", err)
	}
	tt.Frame()
	if view.risoColor != risoColorwayTomato {
		t.Errorf("risoColor after Tomato Pop = %q", view.risoColor)
	}
}

func TestChristmasReleaseMigration(t *testing.T) {
	legacy := prefs{Face: faceClassic, Theme: "light", Zone: "tokyo", RisoColor: risoColorwayCobalt}
	got, changed := applyChristmasRelease(legacy)
	if !changed {
		t.Fatal("legacy prefs were not migrated to the Christmas release")
	}
	if got.Face != faceRiso || got.RisoColor != risoColorwayChristmas || got.Edition != christmasReleaseEdition {
		t.Errorf("migrated prefs = face %d colorway %q edition %q, want christmas face/colorway", got.Face, got.RisoColor, got.Edition)
	}
	if got.Theme != "light" || got.Zone != "tokyo" {
		t.Errorf("migration changed unrelated prefs: %+v", got)
	}
	if _, changed := applyChristmasRelease(got); changed {
		t.Error("Christmas migration ran twice")
	}
	back := got
	back.Face = faceClassic
	back.RisoColor = risoColorwayClassic
	if p, changed := applyChristmasRelease(back); changed || p.Face != faceClassic || p.RisoColor != risoColorwayClassic {
		t.Errorf("migration overrode a user switching back: %+v changed=%v", p, changed)
	}
	def := defaultPrefs()
	if def.Face != faceRiso || normalizeRisoColor(def.RisoColor) != risoColorwayChristmas || def.Edition != christmasReleaseEdition {
		t.Errorf("default prefs = %+v, want Christmas theme", def)
	}
}

func TestRisoFaceThemeToggleFromSettings(t *testing.T) {
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, clock.Belgrade)
	w := &widget{face: faceRiso, pinned: defaultPinned, lang: langEN, pinnedPlaces: defaultPinnedPlaces()}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	tt.Move(160, 200)
	tt.Frame()
	light := append([]byte(nil), tt.Image().Pix...)
	panel := newSettingsTester(t, w, now)
	panel.switchTab("General")
	if err := panel.tt.Click("Dark"); err != nil {
		t.Fatalf("clicking Dark: %v", err)
	}
	panel.tt.Frame()
	tt.Frame()
	if !w.isDark() {
		t.Fatal("Dark did not switch the desktop widget to dark mode")
	}
	if bytes.Equal(light, tt.Image().Pix) {
		t.Error("Riso poster did not change when switching to dark theme")
	}
}

func TestRisoCountdownPhasesAndText(t *testing.T) {
	loc := clock.Belgrade
	at := func(month time.Month, day, hour, minute, second int) time.Time {
		return time.Date(2026, month, day, hour, minute, second, 0, loc)
	}
	cases := []struct {
		name  string
		at    time.Time
		phase risoPhase
		text  string
	}{
		{"three days out", at(12, 22, 16, 42, 10), risoPhaseCountdown, "3"},
		{"two days before eve", at(12, 23, 23, 59, 0), risoPhaseCountdown, "2"},
		{"just outside twelve hours", at(12, 24, 11, 59, 59), risoPhaseCountdown, "1"},
		{"twelve hours exactly", at(12, 24, 12, 0, 0), risoPhaseFinalHours, "12:00:00"},
		{"inside twelve hours", at(12, 24, 12, 0, 1), risoPhaseFinalHours, "11:59:59"},
		{"final evening", at(12, 24, 18, 30, 5), risoPhaseFinalHours, "05:29:55"},
		{"christmas morning", at(12, 25, 9, 0, 0), risoPhaseChristmasDay, ""},
		{"christmas night", at(12, 25, 23, 59, 59), risoPhaseChristmasDay, ""},
		{"afterglow", at(12, 26, 12, 0, 0), risoPhaseAfterglow, ""},
		{"next year countdown", at(12, 27, 0, 0, 0), risoPhaseCountdown, "363"},
	}
	for _, tc := range cases {
		if got := risoPhaseFor(tc.at); got != tc.phase {
			t.Errorf("%s phase = %v, want %v", tc.name, got, tc.phase)
		}
		if tc.text != "" {
			if got := risoCountdownText(tc.at, tc.phase); got != tc.text {
				t.Errorf("%s countdown = %q, want %q", tc.name, got, tc.text)
			}
		}
	}
	if got := risoDaysUntilNextChristmas(at(12, 26, 12, 0, 0)); got != 364 {
		t.Errorf("afterglow days = %d, want 364", got)
	}
	leap := time.Date(2027, 12, 26, 12, 0, 0, 0, loc)
	if got := risoDaysUntilNextChristmas(leap); got != 365 {
		t.Errorf("leap afterglow days = %d, want 365", got)
	}
}

func TestRisoFaceStatesRenderDistinct(t *testing.T) {
	loc := clock.Belgrade
	times := []time.Time{
		time.Date(2026, 12, 22, 16, 42, 10, 0, loc),
		time.Date(2026, 12, 24, 18, 30, 5, 0, loc),
		time.Date(2026, 12, 25, 12, 0, 0, 0, loc),
		time.Date(2026, 12, 26, 12, 0, 0, 0, loc),
	}
	images := make([]*image.RGBA, len(times))
	for i, at := range times {
		images[i] = renderFace(t, faceRiso, false, testSize, at).Image()
		for j := 0; j < i; j++ {
			if bytes.Equal(images[i].Pix, images[j].Pix) {
				t.Errorf("riso states %d and %d render identically", j, i)
			}
		}
	}
	christmas := images[2]
	if corner := pixelAt(christmas, 12, toolbarHeight+30); corner.A != 255 || corner.R < 190 || corner.R > 246 {
		t.Errorf("light theme christmas poster corner = %v, want light overprint paper", corner)
	}
	darkChristmas := renderFace(t, faceRiso, true, testSize, times[2]).Image()
	darkRegular := renderFace(t, faceRiso, true, testSize, times[0]).Image()
	if bytes.Equal(darkChristmas.Pix, darkRegular.Pix) {
		t.Error("dark theme christmas poster matched regular dark poster")
	}
	if corner := pixelAt(darkChristmas, 12, toolbarHeight+30); corner.A != 255 || corner.R > 48 || corner.R < 15 {
		t.Errorf("dark theme christmas poster corner = %v, want charcoal overprint paper", corner)
	}
}

func TestRisoFaceThemesAndPoster(t *testing.T) {
	now := risoTestNow()
	light := renderRisoColorway(t, risoColorwayClassic, false, testSize, now)
	dark := renderRisoColorway(t, risoColorwayClassic, true, testSize, now)
	if bytes.Equal(light.Pix, dark.Pix) {
		t.Fatal("riso light and dark themes render identically")
	}
	lightPal := risoPaletteFor(false)
	darkPal := risoPaletteFor(true)
	if lightPal.paper == darkPal.paper || lightPal.ink == darkPal.ink {
		t.Error("riso palette paper and ink should swap between themes")
	}
	for name, pal := range map[string]risoPalette{"light": lightPal, "dark": darkPal} {
		if pal.red != lightPal.red || pal.lime != lightPal.lime || pal.cobalt != lightPal.cobalt {
			t.Errorf("%s palette changed an ink color", name)
		}
		if pal.dotAlpha <= 0 || pal.grainAlpha <= 0 {
			t.Errorf("%s palette textures are disabled", name)
		}
	}
	lightTex, darkTex := risoOverlay(false), risoOverlay(true)
	if lightTex.grain == nil || lightTex.dots == nil || darkTex.grain == nil || darkTex.dots == nil {
		t.Error("riso overlay textures missing grain or dots")
	}
	if lightTex.grain == darkTex.grain || lightTex.dots == darkTex.dots {
		t.Error("riso overlays shared between themes")
	}
	lightCorner := pixelAt(light, 12, toolbarHeight+30)
	if lightCorner.A != 255 || lightCorner.R < 190 || lightCorner.R > 246 {
		t.Errorf("light poster corner = %v, want opaque light paper", lightCorner)
	}
	darkCorner := pixelAt(dark, 12, toolbarHeight+30)
	if darkCorner.A != 255 || darkCorner.R > 48 || darkCorner.R < 15 {
		t.Errorf("dark poster corner = %v, want opaque charcoal paper", darkCorner)
	}
	for name, img := range map[string]*image.RGBA{"light": light, "dark": dark} {
		opaque := 0
		for y := toolbarHeight; y < testSize; y += 2 {
			for x := 0; x < testSize; x += 2 {
				if pixelAt(img, x, y).A == 255 {
					opaque++
				}
			}
		}
		if opaque < 10000 {
			t.Errorf("%s poster has %d opaque sampled pixels, want full bleed", name, opaque)
		}
		for _, ink := range []struct {
			name string
			c    ui.Color
		}{{"red", lightPal.red}, {"lime", lightPal.lime}, {"cobalt", lightPal.cobalt}} {
			if n := countColorNear(img, 0, toolbarHeight, testSize, testSize, rgbaOf(ink.c), 36); n < 200 {
				t.Errorf("%s poster has %d %s pixels, want visible ink", name, n, ink.name)
			}
		}
	}
}

func TestRisoFaceIgnores12HourSetting(t *testing.T) {
	now := risoTestNow()
	h24 := renderFaceMode(t, faceRiso, false, false, testSize, now).Image()
	h12 := renderFaceMode(t, faceRiso, false, true, testSize, now).Image()
	if !risoPixelsClose(h24, h12, 1) {
		t.Error("riso countdown changed with the 12-hour clock setting")
	}
}

func TestRisoFaceMinuteChangeAndStamp(t *testing.T) {
	before := time.Date(2026, 12, 22, 16, 42, 10, 0, clock.Belgrade)
	after := time.Date(2026, 12, 22, 16, 43, 10, 0, clock.Belgrade)
	a := renderFace(t, faceRiso, false, testSize, before).Image()
	b := renderFace(t, faceRiso, false, testSize, after).Image()
	if bytes.Equal(a.Pix, b.Pix) {
		t.Error("riso face pixels did not change when the minute changed")
	}
	boundary := time.Date(2026, 12, 22, 16, 42, 0, 0, clock.Belgrade)
	t0 := risoClockSeconds(boundary)
	x0, _ := risoRegistrationOffset(boundary, t0, risoPhaseCountdown)
	xMid, _ := risoRegistrationOffset(boundary.Add(90*time.Millisecond), t0, risoPhaseCountdown)
	xLate, _ := risoRegistrationOffset(boundary.Add(300*time.Millisecond), t0, risoPhaseCountdown)
	if x0 <= xLate+5 {
		t.Errorf("minute stamp x offset = %.2f at boundary, %.2f after 300ms; want about +6 decaying", x0, xLate)
	}
	if !(x0 > xMid && xMid > xLate) {
		t.Errorf("minute stamp did not decay: %.2f, %.2f, %.2f", x0, xMid, xLate)
	}
}

func TestRisoFaceMotionAndDeterminism(t *testing.T) {
	start := time.Date(2026, 12, 22, 10, 8, 42, 0, clock.Belgrade)
	fixedA := renderFace(t, faceRiso, false, testSize, start)
	fixedB := renderFace(t, faceRiso, false, testSize, start)
	if !risoPixelsClose(fixedA.Image(), fixedB.Image(), 1) {
		t.Error("riso fixed-time render is not deterministic")
	}
	if fixedA.FramePending() {
		t.Error("riso fixed-time render requested animation frames")
	}
	w := &widget{face: faceRiso, pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: start})
	tt.Frame()
	if !tt.FramePending() {
		t.Error("live riso face did not request animation frames")
	}
	first := snapshotRGBA(tt.Image())
	tt.Advance(500 * time.Millisecond)
	second := snapshotRGBA(tt.Image())
	r := ui.Rect{X: 0, Y: toolbarHeight, W: testSize, H: testSize - toolbarHeight}
	if d := faceRectDiffCount(first, second, r); d < 100 {
		t.Errorf("live riso face changed %d pixels over 500ms, want animated motion", d)
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FramePending() {
		t.Error("hidden riso face kept requesting animation frames")
	}
}

func TestRisoFaceLiveAnimatesWithoutRebuildingView(t *testing.T) {
	w := &widget{face: faceRiso, pinned: defaultPinned}
	start := time.Date(2026, 12, 22, 10, 8, 42, 0, clock.Belgrade)
	builds := 0
	view := func(c *ui.Context) {
		builds++
		w.view(c)
	}
	tt := ui.NewTesterWith(view, testSize, testSize, ui.TesterOptions{Now: start})
	if builds == 0 {
		t.Fatal("initial frame did not build the view")
	}
	if !tt.FramePending() {
		t.Fatal("live riso face did not ask for animation frames")
	}
	before := builds
	first := snapshotRGBA(tt.Image())
	tt.Advance(500 * time.Millisecond)
	if builds != before {
		t.Errorf("riso animation rebuilt the view %d times, want paint-only frames", builds-before)
	}
	second := snapshotRGBA(tt.Image())
	r := ui.Rect{X: 0, Y: toolbarHeight, W: testSize, H: testSize - toolbarHeight}
	if d := faceRectDiffCount(first, second, r); d < 100 {
		t.Errorf("paint-only riso frames changed %d pixels over 500ms, want animated motion", d)
	}
	if !tt.FramePending() {
		t.Error("paint-only riso animation stopped asking for frames")
	}
}

func TestRisoFaceTimeReadableAtSizes(t *testing.T) {
	now := risoTestNow()
	for _, size := range []int{minSide, 320, 640, maxSide} {
		for _, dark := range []bool{false, true} {
			img := renderFace(t, faceRiso, dark, size, now).Image()
			r := ui.Rect{X: 0, Y: toolbarHeight, W: float32(size), H: float32(size - toolbarHeight)}
			l := risoLayoutFor(r)
			pal, _ := risoFacePalette(dark, risoColorwayChristmas, risoPhaseFor(now))
			x0 := int(math.Floor(float64(l.timeX - 8*l.u)))
			x1 := int(math.Ceil(float64(l.timeX + 462*l.u)))
			y0 := int(math.Floor(float64(l.timeCy - 92*l.u)))
			y1 := int(math.Ceil(float64(l.timeCy + 56*l.u)))
			y0 = max(y0, toolbarHeight)
			ink := risoCountInk(img, x0, y0, x1, y1, pal.ink, 40)
			minInk := 120
			if size == minSide {
				minInk = 80
			}
			if ink < minInk {
				t.Errorf("riso size %d dark=%v time region has %d ink pixels, want >= %d", size, dark, ink, minInk)
			}
			for _, ink := range []struct {
				name string
				c    ui.Color
			}{{"red", pal.red}, {"lime", pal.lime}, {"cobalt", pal.cobalt}} {
				if n := countColorNear(img, 0, toolbarHeight, size, size, rgbaOf(ink.c), 36); n < 40 {
					t.Errorf("riso size %d dark=%v has %d %s pixels, want visible poster ink", size, dark, n, ink.name)
				}
			}
		}
	}
}

func TestRisoFaceRoundedCorners(t *testing.T) {
	now := risoTestNow()
	for _, size := range []int{minSide, 320, 640} {
		for _, dark := range []bool{false, true} {
			img := renderFace(t, faceRiso, dark, size, now).Image()
			corners := [][2]int{
				{1, toolbarHeight + 1},
				{size - 2, toolbarHeight + 1},
				{1, size - 2},
				{size - 2, size - 2},
			}
			for _, pt := range corners {
				if c := pixelAt(img, pt[0], pt[1]); c.A != 0 {
					t.Errorf("riso %d dark=%v corner pixel %v = %v, want transparent", size, dark, pt, c)
				}
			}
			r := ui.Rect{X: 0, Y: toolbarHeight, W: float32(size), H: float32(size - toolbarHeight)}
			rad := int(risoCornerRadius(r))
			for _, pt := range [][2]int{
				{rad + 3, toolbarHeight + rad + 3},
				{size - rad - 4, size - rad - 4},
			} {
				if c := pixelAt(img, pt[0], pt[1]); c.A != 255 {
					t.Errorf("riso %d dark=%v interior near corner %v alpha = %d, want opaque", size, dark, pt, c.A)
				}
			}
		}
	}
}

func TestRisoLayoutScalingStaysContinuous(t *testing.T) {
	small := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: minSide, H: minSide - toolbarHeight})
	if small.stickerR < 11 || small.stickerSize < 6.4 {
		t.Errorf("130px sticker radius %.1f size %.1f, want legible minimums", small.stickerR, small.stickerSize)
	}
	if small.pillBlack.size < 5.8 || small.pillLime.size < 5.6 || small.bandFont < 6 {
		t.Errorf("130px text sizes pill=%.1f/%.1f band=%.1f, want legible minimums", small.pillBlack.size, small.pillLime.size, small.bandFont)
	}
	blackLeft := small.pillBlack.cx - small.pillBlack.w/2
	limeLeft := small.pillLime.cx - small.pillLime.w/2
	if math.Abs(float64(blackLeft-limeLeft)) > 0.01 {
		t.Errorf("130px pills are not left stacked: black left %.1f lime left %.1f", blackLeft, limeLeft)
	}
	if small.pillLime.cy <= small.pillBlack.cy || small.bandTop <= small.pillLime.cy+small.pillLime.h/2 {
		t.Errorf("130px pills and band overlap vertically: black %.1f lime %.1f bandTop %.1f", small.pillBlack.cy, small.pillLime.cy, small.bandTop)
	}
	if small.microAlpha != 0 {
		t.Errorf("130px microcopy alpha = %.2f, want hidden", small.microAlpha)
	}
	large := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: 640, H: 600})
	if math.Abs(float64(large.u-1)) > 0.0001 {
		t.Errorf("640px unit = %.4f, want 1", large.u)
	}
	if math.Abs(float64(large.pillBlack.w-212)) > 0.01 || math.Abs(float64(large.pillBlack.h-40)) > 0.01 || math.Abs(float64(large.pillBlack.size-11.5)) > 0.01 {
		t.Errorf("640px black pill = %.1fx%.1f size %.1f, want 212x40 size 11.5", large.pillBlack.w, large.pillBlack.h, large.pillBlack.size)
	}
	if math.Abs(float64(large.pillLime.w-176)) > 0.01 || math.Abs(float64(large.pillLime.h-38)) > 0.01 || math.Abs(float64(large.pillLime.size-11)) > 0.01 {
		t.Errorf("640px lime pill = %.1fx%.1f size %.1f, want 176x38 size 11", large.pillLime.w, large.pillLime.h, large.pillLime.size)
	}
	if large.pillLime.cx <= large.pillBlack.cx {
		t.Errorf("640px pills not side by side: black cx %.1f lime cx %.1f", large.pillBlack.cx, large.pillLime.cx)
	}
	if math.Abs(float64(large.bandFont-12)) > 0.01 || math.Abs(float64(large.stickerR-46)) > 0.01 || math.Abs(float64(large.stickerSize-26)) > 0.01 {
		t.Errorf("640px band font %.1f sticker %.1f/%.1f, want 12 and 46/26", large.bandFont, large.stickerR, large.stickerSize)
	}
	if large.microAlpha != 1 {
		t.Errorf("640px microcopy alpha = %.2f, want 1", large.microAlpha)
	}

	prev := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: minSide, H: minSide - toolbarHeight})
	for size := minSide + 1; size <= maxSide; size++ {
		r := ui.Rect{X: 0, Y: toolbarHeight, W: float32(size), H: float32(size - toolbarHeight)}
		cur := risoLayoutFor(r)
		checks := []struct {
			name  string
			a, b  float32
			limit float32
		}{
			{"corner radius", risoCornerRadius(prev.rect), risoCornerRadius(cur.rect), 0.2},
			{"clusterX", prev.clusterX, cur.clusterX, 2},
			{"timeSize", prev.timeSize, cur.timeSize, 0.5},
			{"black cx", prev.pillBlack.cx, cur.pillBlack.cx, 2},
			{"black size", prev.pillBlack.size, cur.pillBlack.size, 0.2},
			{"lime cx", prev.pillLime.cx, cur.pillLime.cx, 4},
			{"lime cy", prev.pillLime.cy, cur.pillLime.cy, 2},
			{"lime size", prev.pillLime.size, cur.pillLime.size, 0.2},
			{"band font", prev.bandFont, cur.bandFont, 0.5},
			{"stickerR", prev.stickerR, cur.stickerR, 0.5},
			{"sticker size", prev.stickerSize, cur.stickerSize, 0.5},
			{"micro alpha", prev.microAlpha, cur.microAlpha, 0.05},
		}
		for _, c := range checks {
			if d := float32(math.Abs(float64(c.b - c.a))); d > c.limit {
				t.Fatalf("riso layout jumps at size %d: %s %.2f -> %.2f (delta %.2f > %.2f)", size, c.name, c.a, c.b, d, c.limit)
			}
		}
		prev = cur
	}
	if got := risoConfettiVisibility(6, 0.15); got != 0 {
		t.Errorf("130px extra confetti visibility = %.2f, want 0", got)
	}
	if got := risoConfettiVisibility(6, 0.47); got != 1 {
		t.Errorf("320px extra confetti visibility = %.2f, want 1", got)
	}
	wide := risoLayoutFor(ui.Rect{X: 0, Y: 0, W: 416, H: 208})
	if wide.clusterX < 100 {
		t.Errorf("2:1 preview time cluster x = %.1f, want centered in wide rect", wide.clusterX)
	}
}

func TestRisoDetailFadesOutAtSmallSizes(t *testing.T) {
	if got := risoDetailAlpha(0.15); got != 0 {
		t.Errorf("130px detail alpha = %.2f, want hidden", got)
	}
	if got := risoDetailAlpha(0.5); got != 1 {
		t.Errorf("320px detail alpha = %.2f, want visible", got)
	}
	small := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: minSide, H: minSide - toolbarHeight})
	if small.small != 1 {
		t.Errorf("130px small mode = %.2f, want 1", small.small)
	}
	large := risoLayoutFor(ui.Rect{X: 0, Y: 0, W: 640, H: 600})
	if large.small != 0 {
		t.Errorf("640px small mode = %.2f, want 0", large.small)
	}
	var prev float32
	for size := minSide; size <= maxSide; size++ {
		cur := risoLayoutFor(ui.Rect{X: 0, Y: toolbarHeight, W: float32(size), H: float32(size - toolbarHeight)}).small
		if size > minSide && cur > prev {
			t.Fatalf("small mode increased at size %d: %.3f -> %.3f", size, prev, cur)
		}
		if size > minSide && prev-cur > 0.05 {
			t.Fatalf("small mode jumped at size %d: %.3f -> %.3f", size, prev, cur)
		}
		prev = cur
	}
}

func TestRisoSnowFallsAndFadesIn(t *testing.T) {
	if got := risoSnowVisibility(0, 0.15); got != 1 {
		t.Errorf("130px base snow visibility = %.2f, want 1", got)
	}
	if got := risoSnowVisibility(risoSnowBaseCount, 0.15); got != 0 {
		t.Errorf("130px extra snow visibility = %.2f, want 0", got)
	}
	if got := risoSnowVisibility(risoSnowBaseCount, 0.47); got != 1 {
		t.Errorf("320px extra snow visibility = %.2f, want 1", got)
	}
	if got := risoSnowVisibility(risoSnowDotsCount, 0.15); got != 0 {
		t.Errorf("130px crystal snow visibility = %.2f, want 0", got)
	}
	if got := risoSnowVisibility(risoSnowDotsCount, 0.47); got != 1 {
		t.Errorf("320px crystal snow visibility = %.2f, want 1", got)
	}
	r := ui.Rect{X: 0, Y: toolbarHeight, W: 640, H: 600}
	l := risoLayoutFor(r)
	spec := risoSnowSpecs[0]
	x0, y0 := risoSnowPoint(spec, l, 1000)
	x0b, y0b := risoSnowPoint(spec, l, 1000)
	if x0 != x0b || y0 != y0b {
		t.Error("riso snow position is not deterministic")
	}
	_, y1 := risoSnowPoint(spec, l, 1000.5)
	if y1 <= y0 {
		t.Errorf("riso snow did not fall: y %.2f -> %.2f", y0, y1)
	}
	if x0 < r.X || x0 > r.X+r.W || y0 < r.Y-30 || y0 > r.Y+r.H+30 {
		t.Errorf("riso snow point (%.1f, %.1f) outside poster motion range", x0, y0)
	}
	now := risoTestNow()
	const posterSize = 640
	light := renderFace(t, faceRiso, false, posterSize, now).Image()
	snowPixels := 0
	for y := toolbarHeight; y < posterSize; y++ {
		for x := 0; x < posterSize; x++ {
			c := pixelAt(light, x, y)
			if c.A == 255 && c.R >= 248 && c.G >= 244 && c.B >= 228 {
				snowPixels++
			}
		}
	}
	if snowPixels < 30 {
		t.Errorf("light poster has %d snow pixels, want visible falling snow", snowPixels)
	}
}

func TestRisoMotionSwaysAndBreathes(t *testing.T) {
	var treeMin, treeMax float32 = 1e9, -1e9
	for i := range 120 {
		a := risoTreeRotation(float64(i) * 0.1)
		treeMin = min(treeMin, a)
		treeMax = max(treeMax, a)
		if a < -1.5 || a > 4 {
			t.Errorf("tree rotation %.2f out of gentle sway range", a)
		}
	}
	if treeMax-treeMin < 4.4 {
		t.Errorf("tree sway range %.2f, want visible swing", treeMax-treeMin)
	}
	now := time.Date(2026, 12, 22, 16, 42, 30, 0, clock.Belgrade)
	var xMin, xMax, yMin, yMax float32 = 1e9, -1e9, 1e9, -1e9
	for i := range 120 {
		ox, oy := risoRegistrationOffset(now, float64(i)*0.1, risoPhaseCountdown)
		xMin, xMax = min(xMin, ox), max(xMax, ox)
		yMin, yMax = min(yMin, oy), max(yMax, oy)
	}
	if xMax-xMin < 8.5 || yMax-yMin < 6 {
		t.Errorf("registration breathing range x %.2f y %.2f, want stronger drift", xMax-xMin, yMax-yMin)
	}
}

func TestRisoPointerParallax(t *testing.T) {
	w := &widget{face: faceRiso}
	bounds := mygo.Rectangle{X: 100, Y: 100, Width: 640, Height: 640}
	cursor := mygo.Point{X: 420, Y: 420}
	w.windowBounds = func() mygo.Rectangle { return bounds }
	w.cursor = func() mygo.Point { return cursor }
	fr := ui.Rect{X: 0, Y: toolbarHeight, W: 640, H: 600}
	at := time.Date(2026, 12, 22, 16, 42, 30, 0, clock.Belgrade)
	if p := w.risoPointer(fr, at); p.x != 0 || p.y != 0 {
		t.Errorf("centered cursor parallax = %+v, want zero", p)
	}
	cursor = mygo.Point{X: 820, Y: 220}
	pMid := w.risoPointer(fr, at.Add(40*time.Millisecond))
	pEnd := w.risoPointer(fr, at.Add(600*time.Millisecond))
	if !(pMid.x > 0 && pMid.x < pEnd.x) {
		t.Errorf("parallax did not ease toward cursor: mid %.3f end %.3f", pMid.x, pEnd.x)
	}
	if pEnd.x < 0.5 || pEnd.y > -0.25 {
		t.Errorf("parallax end = %+v, want positive x and negative y", pEnd)
	}
	render := func(pointer risoPointer) []byte {
		now := risoTestNow()
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Box(c).Size(640, 600).Draw(func(p *ui.Painter, r ui.Rect) {
				drawRisoFace(p, r, now, false, risoColorwayClassic, pointer)
			})
		}, 640, 600, ui.TesterOptions{Now: now})
		tt.Frame()
		return append([]byte(nil), tt.Image().Pix...)
	}
	if bytes.Equal(render(risoPointer{}), render(risoPointer{x: 1, y: 0})) {
		t.Error("pointer parallax did not move poster pixels")
	}
}
