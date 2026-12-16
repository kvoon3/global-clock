package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func containsString(s, sub string) bool {
	return strings.Contains(s, sub)
}

func writePrefsFile(t *testing.T, dir, name, raw string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPrefsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := prefs{
		Face: faceHandwritten, Theme: "dark", Hour12: true, Zone: "tokyo",
		Pinned: []string{"tokyo", "belgrade"}, Language: "zh-Hans", Font: "caveat",
		ScriptColor: "#ef4444",
		Wallpapers:  legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeRotation, Spec: "builtin:beach", Pool: []string{"builtin:beach", "live:aurora", dayCycleSpec}, IntervalMinutes: 15}),
	}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, wantField := range []string{`"version": 3`, `"font": "caveat"`, `"scriptColor": "#ef4444"`, `"wallpaper"`, `"live:aurora"`, `"intervalMinutes": 15`} {
		if !containsString(string(raw), wantField) {
			t.Errorf("saved settings missing %s: %s", wantField, raw)
		}
	}
	if containsString(string(raw), `"background"`) {
		t.Errorf("saved settings should not write legacy background field: %s", raw)
	}
	if got := loadPrefs(path); !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPrefs = %+v, want %+v", got, want)
	}
	if err := savePrefs(path, prefs{Face: 42}); err != nil {
		t.Fatalf("savePrefs invalid face: %v", err)
	}
	got := loadPrefs(path)
	if got.Face != faceClassic || got.Hour12 || got.Theme != "" || got.Font != "" || !reflect.DeepEqual(got.Pinned, defaultPinnedPlaces()) || got.Wallpapers[faceBackgroundFlip].Spec != "" {
		t.Fatalf("invalid saved prefs loaded as %+v, want defaults", got)
	}
	raw, _ = os.ReadFile(path)
	for _, forbidden := range []string{`"theme"`, `"dark":`, `"font"`, `"scriptColor"`, `"spec"`} {
		if containsString(string(raw), forbidden) {
			t.Errorf("empty settings should not contain %s: %s", forbidden, raw)
		}
	}
}

func TestPrefsLegacyV1Compatibility(t *testing.T) {
	dir := t.TempDir()
	legacy := `{
  "face": 3,
  "dark": true,
  "hour12": true,
  "zone": "tokyo",
  "pinned": ["tokyo", "belgrade"],
  "language": "zh-Hans",
  "font": "caveat",
  "scriptColor": "#EF4444",
  "background": "builtin:beach"
}`
	got := loadPrefs(writePrefsFile(t, dir, "legacy.json", legacy))
	wantWallpaper := wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach"}
	if got.Face != faceScript || got.Theme != "dark" || !got.Hour12 || got.Zone != "tokyo" || got.Language != "zh-Hans" || got.Font != "caveat" || got.ScriptColor != "#ef4444" {
		t.Fatalf("legacy fields not preserved: %+v", got)
	}
	if !reflect.DeepEqual(got.Pinned, []string{"tokyo", "belgrade"}) {
		t.Errorf("legacy pinned = %v", got.Pinned)
	}
	if !reflect.DeepEqual(got.Wallpapers[faceBackgroundFlip], wantWallpaper) {
		t.Errorf("legacy wallpaper = %+v, want %+v", got.Wallpapers[faceBackgroundFlip], wantWallpaper)
	}
	saved := filepath.Join(dir, "upgraded.json")
	if err := savePrefs(saved, got); err != nil {
		t.Fatal(err)
	}
	if again := loadPrefs(saved); !reflect.DeepEqual(again, got) {
		t.Errorf("upgraded round trip = %+v, want %+v", again, got)
	}
	for name, tc := range map[string]struct{ raw, want string }{
		"custom":    {`{"background": "  C:\\pics\\sky.png  "}`, `C:\pics\sky.png`},
		"omitted":   {`{"face": 0}`, ""},
		"empty":     {`{"background": "   "}`, ""},
		"badBuilt":  {`{"background": "builtin:nope"}`, ""},
		"badLive":   {`{"background": "live:nope"}`, ""},
		"live":      {`{"background": "live:aurora"}`, "live:aurora"},
		"dayCycle":  {`{"background": "set:daycycle"}`, dayCycleSpec},
		"badSet":    {`{"background": "set:nope"}`, ""},
		"liveSpace": {`{"background": " live:stars "}`, "live:stars"},
	} {
		if got := loadPrefs(writePrefsFile(t, dir, name+".json", tc.raw)).Wallpapers[faceBackgroundFlip].Spec; got != tc.want {
			t.Errorf("%s spec = %q, want %q", name, got, tc.want)
		}
	}
}

func TestPrefsWallpaperConfigMigrationAndNormalization(t *testing.T) {
	dir := t.TempDir()
	rotation := `{
  "version": 2,
  "face": 1,
  "wallpaper": {
    "mode": "rotation",
    "spec": "builtin:forest",
    "pool": ["builtin:beach", " live:aurora ", "builtin:beach", "live:nope", "set:daycycle", "/tmp/custom.png"],
    "intervalMinutes": 999
  }
}`
	got := loadPrefs(writePrefsFile(t, dir, "rotation.json", rotation))
	if got.Wallpapers[faceBackgroundFlip].Mode != wallpaperModeRotation || got.Wallpapers[faceBackgroundFlip].IntervalMinutes != defaultRotationMinutes {
		t.Fatalf("rotation normalize = %+v, want rotation with default interval", got.Wallpapers[faceBackgroundFlip])
	}
	wantPool := []string{"builtin:beach", "live:aurora", dayCycleSpec, "/tmp/custom.png"}
	if !reflect.DeepEqual(got.Wallpapers[faceBackgroundFlip].Pool, wantPool) {
		t.Errorf("rotation pool = %v, want %v", got.Wallpapers[faceBackgroundFlip].Pool, wantPool)
	}
	if got.Wallpapers[faceBackgroundFlip].Spec != "builtin:forest" {
		t.Errorf("single spec fallback = %q, want builtin:forest", got.Wallpapers[faceBackgroundFlip].Spec)
	}
	emptyPool := `{"version":2,"face":0,"wallpaper":{"mode":"rotation","spec":"builtin:beach","pool":["builtin:nope"],"intervalMinutes":15}}`
	got = loadPrefs(writePrefsFile(t, dir, "empty-pool.json", emptyPool))
	if got.Wallpapers[faceBackgroundFlip].Mode != wallpaperModeSingle || len(got.Wallpapers[faceBackgroundFlip].Pool) != 0 || got.Wallpapers[faceBackgroundFlip].IntervalMinutes != 0 {
		t.Errorf("empty rotation pool normalized to %+v, want single", got.Wallpapers[faceBackgroundFlip])
	}
	unknownMode := `{"version":2,"face":0,"wallpaper":{"mode":"weird","spec":"live:water","pool":["builtin:beach"],"intervalMinutes":30}}`
	got = loadPrefs(writePrefsFile(t, dir, "unknown-mode.json", unknownMode))
	if got.Wallpapers[faceBackgroundFlip].Mode != wallpaperModeSingle || got.Wallpapers[faceBackgroundFlip].Spec != "live:water" || len(got.Wallpapers[faceBackgroundFlip].Pool) != 0 || got.Wallpapers[faceBackgroundFlip].IntervalMinutes != 0 {
		t.Errorf("unknown mode normalized to %+v, want single without pool", got.Wallpapers[faceBackgroundFlip])
	}
	for _, minutes := range []int{5, 15, 30, 60, 1440} {
		cfg := normalizeWallpaperConfig(wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"builtin:beach"}, IntervalMinutes: minutes})
		if cfg.IntervalMinutes != minutes {
			t.Errorf("interval %d normalized to %d", minutes, cfg.IntervalMinutes)
		}
	}
	savedPath := filepath.Join(dir, "rotation-roundtrip.json")
	if err := savePrefs(savedPath, got); err != nil {
		t.Fatal(err)
	}
	if again := loadPrefs(savedPath); !reflect.DeepEqual(again, got) {
		t.Errorf("rotation round trip = %+v, want %+v", again, got)
	}
}

func TestPrefsFontAndScriptColorNormalization(t *testing.T) {
	dir := t.TempDir()
	if got := loadPrefs(writePrefsFile(t, dir, "font.json", `{"font": " Caveat "}`)).Font; got != "caveat" {
		t.Errorf("font normalized = %q, want caveat", got)
	}
	if got := loadPrefs(writePrefsFile(t, dir, "font-bad.json", `{"font": "comic-sans"}`)).Font; got != "" {
		t.Errorf("invalid font = %q, want empty", got)
	}
	for name, tc := range map[string]struct{ raw, want string }{
		"alpha":   {`{"scriptColor": "#3B82F680"}`, "#3b82f680"},
		"short":   {`{"scriptColor": "#F0A"}`, "#ff00aa"},
		"unknown": {`{"scriptColor": "red"}`, ""},
		"nohash":  {`{"scriptColor": "ef4444"}`, ""},
		"auto":    {`{"scriptColor": "auto"}`, ""},
	} {
		if got := loadPrefs(writePrefsFile(t, dir, name+".json", tc.raw)).ScriptColor; got != tc.want {
			t.Errorf("%s scriptColor = %q, want %q", name, got, tc.want)
		}
	}
	path := filepath.Join(dir, "saved.json")
	if err := savePrefs(path, prefs{Face: faceClassic, Font: " Dancing ", ScriptColor: " #F00 "}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !containsString(string(raw), `"font": "dancing"`) || !containsString(string(raw), `"scriptColor": "#ff0000"`) {
		t.Errorf("normalized fields not saved: %s", raw)
	}
	if err := savePrefs(path, prefs{Face: faceClassic, Font: "bad", ScriptColor: "bogus"}); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(path)
	if containsString(string(raw), `"font"`) || containsString(string(raw), `"scriptColor"`) {
		t.Errorf("invalid font/color should be omitted: %s", raw)
	}
}

func TestPrefsDefaultsAndBadData(t *testing.T) {
	dir := t.TempDir()
	wantDefault := defaultPrefs()
	if got := loadPrefs(filepath.Join(dir, "missing.json")); !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("missing file loaded %+v, want %+v", got, wantDefault)
	}
	if got := loadPrefs(writePrefsFile(t, dir, "bad.json", "{not json")); !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("bad json loaded %+v, want %+v", got, wantDefault)
	}
	got := loadPrefs(writePrefsFile(t, dir, "range.json", `{"face": 99, "theme": "dark"}`))
	if got.Face != faceClassic || got.Theme != "dark" || !reflect.DeepEqual(got.Pinned, defaultPinnedPlaces()) {
		t.Fatalf("out of range face loaded %+v", got)
	}
	got = loadPrefs(writePrefsFile(t, dir, "zone.json", `{"face": 2, "zone": "atlantis"}`))
	if got.Zone != "" || got.Face != faceFlip {
		t.Fatalf("invalid zone loaded %+v", got)
	}
	got = loadPrefs(writePrefsFile(t, dir, "zone-ok.json", `{"face": 2, "zone": "TOKYO"}`))
	if got.Zone != "tokyo" {
		t.Fatalf("canonical zone = %q, want tokyo", got.Zone)
	}
}

func TestSavePrefsAtomicReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := savePrefs(path, prefs{Face: faceClassic, Theme: "dark"}); err != nil {
		t.Fatalf("initial save: %v", err)
	}
	if err := savePrefs(path, prefs{Face: faceFlip, Theme: "light"}); err != nil {
		t.Fatalf("overwrite save: %v", err)
	}
	if got := loadPrefs(path); got.Face != faceFlip || got.Theme != "light" {
		t.Errorf("overwritten prefs = %+v", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Errorf("directory after atomic saves = %v, want only settings.json with no temp files", entries)
	}
	badDir := filepath.Join(dir, "as-dir")
	if err := os.MkdirAll(filepath.Join(badDir, "settings.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := savePrefs(filepath.Join(badDir, "settings.json"), prefs{Face: faceClassic}); err == nil {
		t.Fatal("savePrefs over a directory succeeded, want error")
	}
	entries, _ = os.ReadDir(badDir)
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Errorf("failed atomic save left temp files: %v", entries)
	}
}

func TestWallpaperRotationResolution(t *testing.T) {
	cfg := wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"builtin:beach", "live:aurora", dayCycleSpec}, IntervalMinutes: 15}
	base := time.Unix(0, 0)
	for i := 0; i < 6; i++ {
		want := cfg.Pool[i%len(cfg.Pool)]
		if got := resolveWallpaperSpec(cfg, base.Add(time.Duration(i)*15*time.Minute)); got != want {
			t.Errorf("rotation bucket %d = %q, want %q", i, got, want)
		}
	}
	if got := resolveWallpaperSpec(cfg, base.Add(14*time.Minute+59*time.Second)); got != cfg.Pool[0] {
		t.Errorf("before boundary = %q, want %q", got, cfg.Pool[0])
	}
	if got := resolveWallpaperSpec(cfg, base.Add(15*time.Minute)); got != cfg.Pool[1] {
		t.Errorf("at boundary = %q, want %q", got, cfg.Pool[1])
	}
	single := wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:forest"}
	if got := resolveWallpaperSpec(single, base.Add(time.Hour)); got != "builtin:forest" {
		t.Errorf("single resolve = %q", got)
	}
	backwards := resolveWallpaperSpec(cfg, time.Unix(-1, 0))
	if backwards == "" {
		t.Error("negative epoch rotation resolves empty")
	}
}
