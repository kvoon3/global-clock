package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func TestSettingsDraftSaveRevertAndPrevious(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceClassic,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	if _, ok := st.tt.Find("Save"); !ok {
		t.Fatal("Save button not found")
	}
	if _, ok := st.tt.Find("Previous settings"); !ok {
		t.Fatal("Previous settings button not found")
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("unsaved hint shown on clean settings")
	}
	st.click("Dark")
	if w.theme != "dark" {
		t.Fatalf("theme = %q after Dark, want dark preview", w.theme)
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
	st.settle()
	if w.theme != "light" {
		t.Fatalf("theme = %q after Light preview, want light", w.theme)
	}
	st.click("Previous settings")
	st.settle()
	if w.theme != "dark" {
		t.Fatalf("theme = %q after Previous settings with dirty draft, want last saved dark", w.theme)
	}
	if st.s.hasUnsavedChanges() {
		t.Error("draft still dirty after reverting to last saved")
	}
	st.click("Previous settings")
	st.settle()
	if w.theme != "" {
		t.Fatalf("theme = %q after restoring remembered previous, want empty theme", w.theme)
	}
	if !st.s.hasUnsavedChanges() {
		t.Error("restored previous look should be a dirty draft until saved")
	}
	st.click("Save")
	st.settle()
	if len(saved) != 2 || saved[1].Theme != "" || saved[1].Previous == nil || saved[1].Previous.Theme != "dark" {
		t.Fatalf("saved after saving previous = %+v, want empty theme with previous dark", saved)
	}
	if w.previousLook == nil || w.previousLook.Theme != "dark" {
		t.Fatalf("previousLook after swap = %+v, want dark", w.previousLook)
	}
	st.click("Light")
	if w.theme != "light" {
		t.Fatalf("theme = %q before close, want light draft", w.theme)
	}
	st.s.close()
	if w.theme != "" {
		t.Errorf("theme = %q after closing without Save, want restored baseline", w.theme)
	}
	if len(saved) != 2 {
		t.Errorf("closing without Save persisted prefs: %+v", saved)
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
		Wallpapers:  legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:124", "builtin:beach"}, IntervalMinutes: 30}),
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
		Wallpapers:  legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach"}),
		Previous:    &wantPrev,
	}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"version": 3`) || !strings.Contains(string(raw), `"previous"`) {
		t.Fatalf("settings.json missing v3 previous snapshot:\n%s", raw)
	}
	got := loadPrefs(path)
	if !lookEqual(got, want) {
		t.Errorf("loaded look = %+v, want %+v", got, want)
	}
	if got.Previous == nil {
		t.Fatal("loaded previous look is nil")
	}
	if !lookEqual(*got.Previous, wantPrev) {
		t.Errorf("loaded previous = %+v, want %+v", *got.Previous, wantPrev)
	}
	zoneIdx := 0
	if i, ok := clock.FindPlace(got.Zone); ok {
		zoneIdx = i
	}
	w := &widget{pinned: defaultPinned, face: got.Face, theme: got.Theme, hour12: got.Hour12, zone: zoneIdx, lang: langEN, langPref: got.Language, handFont: got.Font, scriptColor: got.ScriptColor, pinnedPlaces: got.Pinned, previousLook: cloneLookPtr(got.Previous)}
	if !w.loadWallpaperConfig(got.Wallpapers[faceBackgroundFlip]) {
		t.Fatal("loadWallpaperConfig failed for persisted look")
	}
	st := newSettingsTester(t, w, now)
	st.click("Previous settings")
	st.settle()
	if w.face != faceScript || w.theme != "light" || !w.hour12 || w.place().ID != "tokyo" || w.handFont != "caveat" || w.scriptColor != "glass:prism" {
		t.Errorf("after restoring previous: face=%d theme=%q hour12=%v zone=%q font=%q ink=%q", w.face, w.theme, w.hour12, w.place().ID, w.handFont, w.scriptColor)
	}
	if w.wallpaper.Mode != wallpaperModeRotation || w.wallpaper.IntervalMinutes != 30 || len(w.wallpaper.Pool) != 2 {
		t.Errorf("after restoring previous wallpaper = %+v", w.wallpaper)
	}
	if w.langPref != "zh-Hans" || w.lang != langZH {
		t.Errorf("after restoring previous language pref=%q lang=%q, want zh-Hans", w.langPref, w.lang)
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
	if len(saved) != 0 {
		t.Fatalf("draft theme persisted before Save: %+v", saved)
	}
	facePanel := dropdownPanelTester(t, w, dropdownFace, now)
	if err := facePanel.Click("Flip clock"); err != nil {
		t.Fatalf("choosing Flip clock from toolbar while settings open: %v", err)
	}
	if w.face != faceFlip {
		t.Fatalf("face = %d after toolbar choice, want flip", w.face)
	}
	if len(saved) != 1 || saved[0].Face != faceFlip || saved[0].Theme != "dark" {
		t.Fatalf("toolbar change did not flush draft: saved=%+v", saved)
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

func TestClearGalleryCacheKeepsDraftBaselineOnlineImage(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"10", "11", "12"} {
		if err := writeGalleryCache(dir, id, []byte("img-"+id)); err != nil {
			t.Fatalf("writeGalleryCache %s: %v", id, err)
		}
	}
	g := &onlineGallery{cacheDir: dir}
	w := &widget{
		pinned:          defaultPinned,
		face:            faceClassic,
		lang:            langEN,
		gallery:         g,
		wallpaper:       wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:11"},
		saveLook:        func(prefs) {},
		backgroundCache: map[string]*ui.Bitmap{"online:11": nil, "online:12": nil},
	}
	s := newSettingsWindow(w, nil)
	w.settingsWin = s
	w.deferPersistence = true
	s.baseline = normalizePrefs(prefs{Wallpapers: legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"})})
	w.clearGalleryCache()
	for _, id := range []string{"10", "11"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("cache file for kept online:%s missing: %v", id, err)
		}
	}
	if _, err := os.Stat(galleryCachePath(dir, "12")); !os.IsNotExist(err) {
		t.Errorf("non-in-use cache file 12 still exists: %v", err)
	}
	if _, ok := w.backgroundCache["online:12"]; ok {
		t.Error("removed online:12 still in backgroundCache")
	}
	if snap := g.snapshot(); snap.cacheNotice != 1 {
		t.Errorf("cache notice = %d, want 1 removed image", snap.cacheNotice)
	}
	if got := w.lang.tr("settings_background_cache_count_one"); got == "settings_background_cache_count_one" {
		t.Error("singular cache count translation missing")
	}
}
