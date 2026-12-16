package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func TestSettingsDraftSaveRevertAndDesktopIsolation(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceClassic,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	if st.s.w == w {
		t.Fatal("settings draft must be a clone, not the desktop widget")
	}
	if w.theme != "" {
		t.Fatalf("base theme = %q before edits", w.theme)
	}
	if _, ok := st.tt.Find("Save"); !ok {
		t.Fatal("Save button not found")
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("unsaved hint shown on clean settings")
	}
	st.click("Dark")
	if st.s.w.theme != "dark" {
		t.Fatalf("draft theme = %q after Dark, want dark preview", st.s.w.theme)
	}
	if w.theme != "" {
		t.Fatalf("desktop theme = %q after Dark preview, want untouched", w.theme)
	}
	if len(saved) != 0 {
		t.Fatalf("draft change persisted before Save: %+v", saved)
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); !ok {
		t.Error("unsaved hint not shown after draft change")
	}
	st.settle()
	st.click("Save")
	if len(saved) != 1 || saved[0].Theme != "dark" {
		t.Fatalf("saved after Save = %+v, want one dark record", saved)
	}
	if w.theme != "dark" {
		t.Fatalf("desktop theme = %q after Save, want dark", w.theme)
	}
	if saved[0].Previous == nil || saved[0].Previous.Theme != "" {
		t.Fatalf("first Save previous = %+v, want remembered baseline without theme", saved[0].Previous)
	}
	if w.previousLook == nil || w.previousLook.Theme != "" {
		t.Fatalf("widget previousLook = %+v, want clean baseline", w.previousLook)
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("unsaved hint still shown after Save")
	}
	st.click("Light")
	if st.s.w.theme != "light" {
		t.Fatalf("draft theme = %q after Light preview, want light", st.s.w.theme)
	}
	if w.theme != "dark" {
		t.Fatalf("desktop theme = %q after Light preview, want still dark", w.theme)
	}
	st.s.close()
	if w.theme != "dark" {
		t.Errorf("desktop theme = %q after closing without Save, want dark", w.theme)
	}
	if len(saved) != 1 {
		t.Errorf("closing without Save persisted prefs: %+v", saved)
	}
}

func TestSettingsPreviousTargetsAndRestore(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceClassic,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	if _, ok := st.s.previousTarget(); ok {
		t.Error("clean fresh settings should have no previous target")
	}
	st.click("Dark")
	st.s.saveDraft()
	st.settle()
	if w.theme != "dark" || w.previousLook == nil || w.previousLook.Theme != "" {
		t.Fatalf("after first Save: base theme=%q previous=%+v", w.theme, w.previousLook)
	}
	target, ok := st.s.previousTarget()
	if !ok || target.Theme != "" {
		t.Fatalf("clean previous target = %+v ok=%v, want remembered previous without theme", target, ok)
	}
	st.click("Light")
	target, ok = st.s.previousTarget()
	if !ok || target.Theme != "dark" {
		t.Fatalf("dirty previous target = %+v ok=%v, want last saved dark", target, ok)
	}
	st.s.openPreviousPreview()
	if !st.s.previousPreviewOpen || !st.s.w.previousPreviewOpen {
		t.Fatal("openPreviousPreview did not set preview open state")
	}
	if st.s.previousPreviewLook.Theme != "dark" {
		t.Fatalf("preview look theme = %q, want dark baseline", st.s.previousPreviewLook.Theme)
	}
	if st.s.w.theme != "light" || w.theme != "dark" {
		t.Fatalf("opening preview changed state: draft=%q desktop=%q", st.s.w.theme, w.theme)
	}
	st.s.closePreviousPreview()
	if st.s.w.theme != "light" {
		t.Errorf("closing preview changed draft theme to %q, want light", st.s.w.theme)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	if st.s.previousPreviewOpen || st.s.w.previousPreviewOpen {
		t.Error("restorePreviousPreview left preview open")
	}
	if st.s.w.theme != "dark" || st.s.hasUnsavedChanges() {
		t.Errorf("restore baseline: draft theme=%q dirty=%v, want dark clean", st.s.w.theme, st.s.hasUnsavedChanges())
	}
	if w.theme != "dark" {
		t.Errorf("desktop theme = %q after restoring draft, want unchanged dark", w.theme)
	}
	// clean now: previous target is the remembered previous look (no theme)
	target, ok = st.s.previousTarget()
	if !ok || target.Theme != "" {
		t.Fatalf("clean target after baseline restore = %+v ok=%v, want remembered previous without theme", target, ok)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	if st.s.w.theme != "" || !st.s.hasUnsavedChanges() {
		t.Errorf("restore previous: draft theme=%q dirty=%v, want empty dirty", st.s.w.theme, st.s.hasUnsavedChanges())
	}
	if w.theme != "dark" {
		t.Errorf("desktop theme = %q after restoring previous draft, want unchanged dark until Save", w.theme)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Theme != "" || saved[1].Previous == nil || saved[1].Previous.Theme != "dark" {
		t.Fatalf("saved after saving previous = %+v, want empty theme with previous dark", saved)
	}
	if w.theme != "" || w.previousLook == nil || w.previousLook.Theme != "dark" {
		t.Fatalf("base after Save previous: theme=%q previous=%+v", w.theme, w.previousLook)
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
	if !strings.Contains(string(raw), `"version": 4`) || !strings.Contains(string(raw), `"previous"`) {
		t.Fatalf("settings.json missing v4 previous snapshot:\n%s", raw)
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
	if d.face != faceScript || d.theme != "light" || !d.hour12 || d.place().ID != "tokyo" || d.handFont != "caveat" || d.scriptColor != "glass:prism" {
		t.Errorf("after restoring previous draft: face=%d theme=%q hour12=%v zone=%q font=%q ink=%q", d.face, d.theme, d.hour12, d.place().ID, d.handFont, d.scriptColor)
	}
	if d.wallpaper.Mode != wallpaperModeRotation || d.wallpaper.IntervalMinutes != 30 || len(d.wallpaper.Pool) != 2 {
		t.Errorf("after restoring previous wallpaper = %+v", d.wallpaper)
	}
	if d.langPref != "zh-Hans" || d.lang != langZH {
		t.Errorf("after restoring previous language pref=%q lang=%q, want zh-Hans", d.langPref, d.lang)
	}
	if w.face != faceClassic || w.theme != "dark" || w.scriptColor != "gradient:ocean" {
		t.Errorf("desktop changed before Save: face=%d theme=%q ink=%q", w.face, w.theme, w.scriptColor)
	}
	st.s.saveDraft()
	if w.face != faceScript || w.theme != "light" || w.place().ID != "tokyo" || w.scriptColor != "glass:prism" || w.langPref != "zh-Hans" {
		t.Errorf("after Save desktop: face=%d theme=%q zone=%q ink=%q lang=%q", w.face, w.theme, w.place().ID, w.scriptColor, w.langPref)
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
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.click("Dark")
	if w.theme != "" || st.s.w.theme != "dark" || len(saved) != 0 {
		t.Fatalf("after draft Dark: desktop=%q draft=%q saved=%+v", w.theme, st.s.w.theme, saved)
	}
	facePanel := dropdownPanelTester(t, w, dropdownFace, now)
	if err := facePanel.Click("Flip clock"); err != nil {
		t.Fatalf("choosing Flip clock from toolbar while settings open: %v", err)
	}
	if w.face != faceFlip || w.theme != "dark" {
		t.Fatalf("toolbar flush: desktop face=%d theme=%q, want flip dark", w.face, w.theme)
	}
	if len(saved) != 1 || saved[0].Face != faceFlip || saved[0].Theme != "dark" {
		t.Fatalf("toolbar change did not commit draft: saved=%+v", saved)
	}
	st.frame()
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("draft still marked unsaved after toolbar flush")
	}
	st.s.close()
	if w.face != faceFlip || w.theme != "dark" {
		t.Errorf("closing settings reverted flushed look: face=%d theme=%q", w.face, w.theme)
	}

	var saved2 []prefs
	w2 := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		saveLook:     func(p prefs) { saved2 = append(saved2, p) },
	}
	st2 := newSettingsTester(t, w2, now)
	placePanel := dropdownPanelTester(t, w2, dropdownPlace, now)
	if err := placePanel.Click("China · Shanghai"); err != nil {
		t.Fatalf("choosing Shanghai from toolbar while settings open: %v", err)
	}
	if w2.place().ID != "shanghai" {
		t.Fatalf("zone = %q after toolbar place choice, want shanghai", w2.place().ID)
	}
	if len(saved2) != 1 || saved2[0].Zone != "shanghai" {
		t.Fatalf("toolbar place change did not persist: %+v", saved2)
	}
	pinPanel := dropdownPanelTester(t, w2, dropdownPlace, now)
	if err := pinPanel.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("pinning Buenos Aires from toolbar while settings open: %v", err)
	}
	if len(saved2) != 2 || !w2.isPinned("buenos-aires") {
		t.Fatalf("toolbar pin did not persist: saved=%+v pins=%v", saved2, w2.pinnedPlaces)
	}
	st2.s.close()
	if w2.place().ID != "shanghai" || !w2.isPinned("buenos-aires") {
		t.Errorf("closing settings reverted toolbar place/pin: zone=%q pins=%v", w2.place().ID, w2.pinnedPlaces)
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
	s := newSettingsWindow(w, nil)
	st := newSettingsTester(t, w, defaultSettingsNow())
	s = st.s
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
