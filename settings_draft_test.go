package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
		Wallpaper:   wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:124", "builtin:beach"}, IntervalMinutes: 30},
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
		Wallpaper:   wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach"},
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
	if !w.loadWallpaperConfig(got.Wallpaper) {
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
