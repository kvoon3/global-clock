package main

import (
	"global-clock/clock"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSettingsFaceDraftSaveAndDesktopIsolation(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		wallpapers:   defaultFaceWallpapers(),
		lang:         langEN,
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	if st.s.w == w {
		t.Fatal("settings draft must be a clone, not the desktop widget")
	}
	if _, ok := st.tt.Find("Save"); !ok {
		t.Fatal("Save button not found")
	}
	if _, ok := st.tt.Find("Unsaved face changes"); ok {
		t.Error("unsaved hint shown on clean settings")
	}
	st.switchTab("General")
	st.click("Dark")
	st.frame()
	if w.theme != "dark" || st.s.w.theme != "dark" {
		t.Fatalf("theme after Dark: desktop=%q draft=%q, want both dark immediately", w.theme, st.s.w.theme)
	}
	if len(saved) != 1 || saved[0].Theme != "dark" {
		t.Fatalf("theme persisted %+v, want one dark record immediately", saved)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); ok {
		t.Error("theme change marked unsaved face changes")
	}
	st.click("Save")
	if len(saved) != 1 {
		t.Fatalf("Save with clean face persisted %d records, want still 1", len(saved))
	}
	st.switchTab("Face")
	st.click("Handwritten text")
	st.frame()
	if st.s.w.face != faceScript || w.face != faceFlip {
		t.Fatalf("face draft: draft=%d desktop=%d, want script draft and flip desktop", st.s.w.face, w.face)
	}
	if len(saved) != 1 {
		t.Fatalf("face draft persisted before Save: %+v", saved)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); !ok {
		t.Error("unsaved hint not shown after face draft change")
	}
	st.tt.Scroll(float32(settingsPad+settingsSidebarW+settingsBodyGap+settingsContentW/2), 500, 0, 400)
	st.frame()
	st.click("Caveat")
	st.frame()
	if st.s.w.handFont != "caveat" || w.handFont != "" {
		t.Fatalf("font draft: draft=%q desktop=%q, want caveat draft and empty desktop", st.s.w.handFont, w.handFont)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Face != faceScript || saved[1].Font != "caveat" || saved[1].Theme != "dark" {
		t.Fatalf("saved after Save = %+v, want second record script caveat with dark theme", saved)
	}
	if w.face != faceScript || w.handFont != "caveat" || w.theme != "dark" {
		t.Fatalf("desktop after Save: face=%d font=%q theme=%q", w.face, w.handFont, w.theme)
	}
	if w.previousLook == nil || w.previousLook.Face != faceFlip || w.previousLook.Theme != "dark" {
		t.Fatalf("widget previousLook = %+v, want previous flip face with dark theme", w.previousLook)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); ok {
		t.Error("unsaved hint still shown after Save")
	}
	st.tt.Scroll(float32(settingsPad+settingsSidebarW+settingsBodyGap+settingsContentW/2), 500, 0, -800)
	st.frame()
	st.click("Classic face")
	st.frame()
	if st.s.w.face != faceClassic || w.face != faceScript {
		t.Fatalf("second draft: draft=%d desktop=%d, want classic draft and script desktop", st.s.w.face, w.face)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); !ok {
		t.Error("unsaved hint not shown after second face draft change")
	}
	st.s.close()
	if w.face != faceScript || w.handFont != "caveat" {
		t.Errorf("desktop after closing without Save: face=%d font=%q, want script caveat", w.face, w.handFont)
	}
	if len(saved) != 2 {
		t.Errorf("closing without Save persisted prefs: %+v", saved)
	}
}

func TestSettingsGlobalChangesApplyImmediately(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		wallpapers:   defaultFaceWallpapers(),
		lang:         langEN,
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() { refreshCalls++ },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	st.click("Handwritten text")
	st.switchTab("General")
	st.click("Light")
	if w.theme != "light" || st.s.w.theme != "light" || len(saved) != 1 || saved[0].Theme != "light" {
		t.Fatalf("theme: desktop=%q draft=%q saved=%+v, want immediate light", w.theme, st.s.w.theme, saved)
	}
	if saved[0].Face != faceFlip {
		t.Errorf("theme save persisted draft face %d, want committed flip", saved[0].Face)
	}
	st.click("简体中文")
	st.frame()
	if w.langPref != "zh-Hans" || st.s.w.langPref != "zh-Hans" || st.s.w.lang != langZH {
		t.Fatalf("language: desktop=%q draft=%q lang=%q, want zh-Hans immediately", w.langPref, st.s.w.langPref, st.s.w.lang)
	}
	if _, ok := st.tt.Find("设置"); !ok {
		t.Error("settings header did not relocalize to Chinese immediately")
	}
	st.click("English")
	st.frame()
	if w.langPref != "en" || st.s.w.lang != langEN {
		t.Fatalf("language back: desktop=%q draft=%q, want en", w.langPref, st.s.w.langPref)
	}
	st.switchTab("Clock")
	st.click("12-hour")
	if !w.hour12 || !st.s.w.hour12 {
		t.Fatalf("hour12: desktop=%v draft=%v, want both true immediately", w.hour12, st.s.w.hour12)
	}
	st.click("Change Time Zone…")
	st.click("Argentina · Buenos Aires")
	buenosIdx, _ := clock.FindPlace("buenos-aires")
	if w.zone != buenosIdx || st.s.w.zone != buenosIdx {
		t.Fatalf("zone: desktop=%d draft=%d, want buenos-aires %d immediately", w.zone, st.s.w.zone, buenosIdx)
	}
	st.click("Change Time Zone…")
	st.click("Pin Argentina · Buenos Aires")
	if !w.isPinned("buenos-aires") || !st.s.w.isPinned("buenos-aires") {
		t.Errorf("pins: desktop=%v draft=%v, want buenos-aires pinned immediately", w.pinnedPlaces, st.s.w.pinnedPlaces)
	}
	if refreshCalls == 0 {
		t.Error("immediate global changes did not refresh the main window")
	}
	if len(saved) < 4 {
		t.Fatalf("global changes persisted %d records, want at least 4: %+v", len(saved), saved)
	}
	last := saved[len(saved)-1]
	if last.Zone != "buenos-aires" || !last.Hour12 || last.Language != "en" || last.Face != faceFlip {
		t.Errorf("last immediate record = %+v, want current globals and committed flip face", last)
	}
	if st.s.w.face != faceScript {
		t.Errorf("draft face = %d after global changes, want unsaved script", st.s.w.face)
	}
	st.s.close()
	if w.face != faceFlip || w.theme != "light" || !w.hour12 || w.zone != buenosIdx || !w.isPinned("buenos-aires") {
		t.Errorf("after close: face=%d theme=%q hour12=%v zone=%d pins=%v, want globals kept and face draft discarded", w.face, w.theme, w.hour12, w.zone, w.pinnedPlaces)
	}
}

func TestSettingsPreviousTargetsAndRestore(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		wallpapers:   defaultFaceWallpapers(),
		lang:         langEN,
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	if _, ok := st.s.previousTarget(); ok {
		t.Error("clean fresh settings should have no previous target")
	}
	st.switchTab("Face")
	st.click("Handwritten text")
	target, ok := st.s.previousTarget()
	if !ok || target.Face != faceFlip {
		t.Fatalf("dirty target before first save = %+v ok=%v, want baseline flip face", target, ok)
	}
	st.s.openPreviousPreview()
	if !st.s.previousPreviewOpen || !st.s.w.previousPreviewOpen {
		t.Fatal("openPreviousPreview did not set preview open state")
	}
	if look := faceLookFromPrefs(st.s.previousPreviewLook); look.Face != faceFlip {
		t.Fatalf("preview look face = %d, want baseline flip", look.Face)
	}
	if st.s.w.face != faceScript || w.face != faceFlip {
		t.Fatalf("opening preview changed state: draft=%d desktop=%d", st.s.w.face, w.face)
	}
	st.s.closePreviousPreview()
	if st.s.w.face != faceScript {
		t.Errorf("closing preview changed draft face to %d, want script", st.s.w.face)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	if st.s.previousPreviewOpen || st.s.w.previousPreviewOpen {
		t.Error("restorePreviousPreview left preview open")
	}
	if st.s.w.face != faceFlip || st.s.hasUnsavedChanges() {
		t.Errorf("restore baseline: draft face=%d dirty=%v, want flip clean", st.s.w.face, st.s.hasUnsavedChanges())
	}
	if w.face != faceFlip {
		t.Errorf("desktop face = %d after restoring draft, want unchanged flip", w.face)
	}
	st.click("Handwritten text")
	st.click("Save")
	if len(saved) != 1 || saved[0].Face != faceScript || saved[0].Previous == nil || saved[0].Previous.Face != faceFlip {
		t.Fatalf("saved after first Save = %+v, want script with previous flip", saved)
	}
	if w.face != faceScript || w.previousLook == nil || w.previousLook.Face != faceFlip {
		t.Fatalf("after first Save: base face=%d previous=%+v", w.face, w.previousLook)
	}
	target, ok = st.s.previousTarget()
	if !ok || target.Face != faceFlip {
		t.Fatalf("clean previous target = %+v ok=%v, want remembered flip", target, ok)
	}
	st.click("Classic face")
	target, ok = st.s.previousTarget()
	if !ok || target.Face != faceScript {
		t.Fatalf("dirty previous target = %+v ok=%v, want last saved script", target, ok)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	if st.s.w.face != faceScript || st.s.hasUnsavedChanges() {
		t.Errorf("restore dirty baseline: draft face=%d dirty=%v, want script clean", st.s.w.face, st.s.hasUnsavedChanges())
	}
	target, ok = st.s.previousTarget()
	if !ok || target.Face != faceFlip {
		t.Fatalf("clean target after baseline restore = %+v ok=%v, want remembered flip", target, ok)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	if st.s.w.face != faceFlip || !st.s.hasUnsavedChanges() {
		t.Errorf("restore previous: draft face=%d dirty=%v, want flip dirty", st.s.w.face, st.s.hasUnsavedChanges())
	}
	if w.face != faceScript {
		t.Errorf("desktop face = %d after restoring previous draft, want unchanged script until Save", w.face)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Face != faceFlip || saved[1].Previous == nil || saved[1].Previous.Face != faceScript {
		t.Fatalf("saved after saving previous = %+v, want flip with previous script", saved)
	}
	if w.face != faceFlip || w.previousLook == nil || w.previousLook.Face != faceScript {
		t.Fatalf("base after Save previous: face=%d previous=%+v", w.face, w.previousLook)
	}
}

func TestSettingsPreviousLookPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, settingsFile)
	now := defaultSettingsNow()
	wantPrev := prefs{
		Face:        faceScript,
		Theme:       "light",
		Hour12:      true,
		Zone:        "tokyo",
		Pinned:      []string{"tokyo", "belgrade"},
		Language:    "zh-Hans",
		Font:        "caveat",
		ScriptColor: "glass:prism",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   defaultWallpaperConfig(),
			faceBackgroundScript: {Mode: wallpaperModeRotation, Pool: []string{"online:124", "builtin:beach"}, IntervalMinutes: 30},
		},
	}
	want := prefs{
		Face:        faceClassic,
		Theme:       "dark",
		Hour12:      false,
		Zone:        "belgrade",
		Pinned:      defaultPinnedPlaces(),
		Language:    "en",
		Font:        "",
		ScriptColor: "gradient:ocean",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: "builtin:beach"},
			faceBackgroundScript: defaultWallpaperConfig(),
		},
		Previous: &wantPrev,
	}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"version": 5`) || !strings.Contains(string(raw), `"previous"`) {
		t.Fatalf("settings.json missing v5 previous snapshot:\n%s", raw)
	}
	got := loadPrefs(path)
	if !lookEqual(got, want) {
		t.Errorf("loaded look = %+v, want %+v", got, want)
	}
	if got.Previous == nil || !lookEqual(*got.Previous, wantPrev) {
		t.Fatalf("loaded previous = %+v, want %+v", got.Previous, wantPrev)
	}
	zoneIdx := 0
	if i, ok := clock.FindPlace(got.Zone); ok {
		zoneIdx = i
	}
	w := &widget{
		pinned:       defaultPinned,
		face:         got.Face,
		theme:        got.Theme,
		hour12:       got.Hour12,
		zone:         zoneIdx,
		lang:         langEN,
		langPref:     got.Language,
		handFont:     got.Font,
		scriptColor:  got.ScriptColor,
		pinnedPlaces: got.Pinned,
		wallpapers:   cloneFaceWallpapers(got.Wallpapers),
		previousLook: cloneLookPtr(got.Previous),
	}
	if !w.loadWallpaperConfig(got.Wallpapers[faceBackgroundFlip]) {
		t.Fatal("loadWallpaperConfig failed for persisted look")
	}
	st := newSettingsTester(t, w, now)
	if !st.s.w.isDark() && w.isDark() {
		t.Fatal("draft clone mismatch")
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	d := st.s.w
	if d.face != faceScript || d.handFont != "caveat" || d.scriptColor != "glass:prism" {
		t.Errorf("after restoring previous draft: face=%d font=%q ink=%q, want script caveat glass:prism", d.face, d.handFont, d.scriptColor)
	}
	if d.theme != "dark" || d.hour12 || d.place().ID != "belgrade" || d.langPref != "en" || d.lang != langEN {
		t.Errorf("restoring previous face changed globals: theme=%q hour12=%v zone=%q lang=%q", d.theme, d.hour12, d.place().ID, d.langPref)
	}
	if d.wallpaper.Mode != wallpaperModeRotation || d.wallpaper.IntervalMinutes != 30 || len(d.wallpaper.Pool) != 2 {
		t.Errorf("after restoring previous wallpaper = %+v", d.wallpaper)
	}
	if w.face != faceClassic || w.theme != "dark" || w.scriptColor != "gradient:ocean" || w.place().ID != "belgrade" {
		t.Errorf("desktop changed before Save: face=%d theme=%q ink=%q zone=%q", w.face, w.theme, w.scriptColor, w.place().ID)
	}
	st.s.saveDraft()
	if w.face != faceScript || w.handFont != "caveat" || w.scriptColor != "glass:prism" {
		t.Errorf("after Save desktop: face=%d font=%q ink=%q, want script caveat glass:prism", w.face, w.handFont, w.scriptColor)
	}
	if w.theme != "dark" || w.hour12 || w.place().ID != "belgrade" || w.langPref != "en" {
		t.Errorf("after Save globals: theme=%q hour12=%v zone=%q lang=%q, want unchanged desktop globals", w.theme, w.hour12, w.place().ID, w.langPref)
	}
	if w.wallpaper.Mode != wallpaperModeRotation || len(w.wallpaper.Pool) != 2 {
		t.Errorf("desktop wallpaper after Save = %+v", w.wallpaper)
	}
}

func TestQuickToolbarLookChangeCommitsOpenDraft(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("General")
	st.click("Dark")
	if w.theme != "dark" || st.s.w.theme != "dark" || len(saved) != 1 {
		t.Fatalf("after Dark: desktop=%q draft=%q saved=%+v, want immediate dark", w.theme, st.s.w.theme, saved)
	}
	st.switchTab("Face")
	st.click("Flip clock")
	if st.s.w.face != faceFlip || w.face != faceClassic {
		t.Fatalf("after draft face: draft=%d desktop=%d, want flip draft", st.s.w.face, w.face)
	}
	facePanel := dropdownPanelTester(t, w, dropdownFace, now)
	if err := facePanel.Click("Handwritten text"); err != nil {
		t.Fatalf("choosing script face from toolbar while settings open: %v", err)
	}
	if w.face != faceScript || w.theme != "dark" {
		t.Fatalf("toolbar flush: desktop face=%d theme=%q, want script dark", w.face, w.theme)
	}
	if len(saved) != 2 || saved[1].Face != faceScript || saved[1].Theme != "dark" || saved[1].Previous == nil || saved[1].Previous.Face != faceClassic {
		t.Fatalf("toolbar change did not commit chosen face: saved=%+v", saved)
	}
	st.frame()
	if _, ok := st.tt.Find("Unsaved face changes"); ok {
		t.Error("draft still marked unsaved after toolbar flush")
	}
	st.s.close()
	if w.face != faceScript || w.theme != "dark" {
		t.Errorf("closing settings reverted flushed look: face=%d theme=%q", w.face, w.theme)
	}

	var saved2 []prefs
	w2 := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved2 = append(saved2, p) },
	}
	st2 := newSettingsTester(t, w2, now)
	st2.switchTab("Face")
	st2.click("Flip clock")
	placePanel := dropdownPanelTester(t, w2, dropdownPlace, now)
	if err := placePanel.Click("China · Shanghai"); err != nil {
		t.Fatalf("choosing Shanghai from toolbar while settings open: %v", err)
	}
	if w2.place().ID != "shanghai" {
		t.Fatalf("zone = %q after toolbar place choice, want shanghai", w2.place().ID)
	}
	if len(saved2) != 1 || saved2[0].Zone != "shanghai" || saved2[0].Face != faceClassic {
		t.Fatalf("toolbar place change did not persist immediate globals with committed face: %+v", saved2)
	}
	if st2.s.w.face != faceFlip || !st2.s.hasUnsavedChanges() || st2.s.w.zone != w2.zone {
		t.Errorf("toolbar place choice disturbed face draft: draft face=%d dirty=%v draft zone=%d desktop zone=%d", st2.s.w.face, st2.s.hasUnsavedChanges(), st2.s.w.zone, w2.zone)
	}
	pinPanel := dropdownPanelTester(t, w2, dropdownPlace, now)
	if err := pinPanel.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("pinning Buenos Aires from toolbar while settings open: %v", err)
	}
	if len(saved2) != 2 || !w2.isPinned("buenos-aires") {
		t.Fatalf("toolbar pin did not persist: saved=%+v pins=%v", saved2, w2.pinnedPlaces)
	}
	if st2.s.w.face != faceFlip || !st2.s.hasUnsavedChanges() {
		t.Errorf("toolbar pin disturbed face draft: face=%d dirty=%v", st2.s.w.face, st2.s.hasUnsavedChanges())
	}
	st2.s.close()
	if w2.place().ID != "shanghai" || !w2.isPinned("buenos-aires") || w2.face != faceClassic {
		t.Errorf("closing settings: zone=%q pins=%v face=%d, want immediate globals kept and face draft discarded", w2.place().ID, w2.pinnedPlaces, w2.face)
	}
}

func TestClearGalleryCacheKeepsDraftAndBaselineOnlineImages(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"10", "11", "12"} {
		if err := writeGalleryCache(dir, id, []byte("img-"+id)); err != nil {
			t.Fatalf("writeGalleryCache %s: %v", id, err)
		}
	}
	g := &onlineGallery{cacheDir: dir}
	baseWPs := faceWallpapers{
		faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: "online:10"},
		faceBackgroundScript: defaultWallpaperConfig(),
	}
	w := &widget{
		pinned:          defaultPinned,
		face:            faceFlip,
		lang:            langEN,
		gallery:         g,
		wallpapers:      cloneFaceWallpapers(baseWPs),
		wallpaper:       baseWPs[faceBackgroundFlip],
		saveLook:        func(prefs) {},
		backgroundCache: map[string]*ui.Bitmap{},
	}
	st := newSettingsTester(t, w, defaultSettingsNow())
	s := st.s
	draft := s.w
	if draft.face != faceFlip {
		t.Fatalf("draft face = %d, want flip", draft.face)
	}
	draft.wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:11"}
	draft.wallpaper = draft.wallpapers[faceBackgroundFlip]
	draft.backgroundCache = map[string]*ui.Bitmap{"online:11": nil, "online:12": nil}
	draft.clearGalleryCache()
	for _, id := range []string{"10", "11"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("cache file for kept online:%s missing: %v", id, err)
		}
	}
	if _, err := os.Stat(galleryCachePath(dir, "12")); !os.IsNotExist(err) {
		t.Errorf("non-in-use cache file 12 still exists: %v", err)
	}
	if _, ok := draft.backgroundCache["online:12"]; ok {
		t.Error("removed online:12 still in draft backgroundCache")
	}
	if snap := g.snapshot(); snap.cacheNotice != 1 {
		t.Errorf("cache notice = %d, want 1 removed image", snap.cacheNotice)
	}
}
