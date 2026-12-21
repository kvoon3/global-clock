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

func boolPtr(v bool) *bool {
	return &v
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
		AlwaysOnTop: boolPtr(true),
		Pinned:      []string{"tokyo", "belgrade"}, Language: "zh-Hans", Font: "caveat",
		ScriptColor: "#ef4444",
		Wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Mode: wallpaperModeRotation, Spec: "builtin:beach", Pool: []string{"builtin:beach", "live:aurora", dayCycleSpec}, IntervalMinutes: 15},
			faceBackgroundScript: {Mode: wallpaperModeSingle, Spec: "builtin:forest"},
		},
	}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, wantField := range []string{`"version": 5`, `"alwaysOnTop": true`, `"font": "caveat"`, `"scriptColor": "#ef4444"`, `"wallpapers"`, `"flip"`, `"script"`, `"live:aurora"`, `"intervalMinutes": 15`} {
		if !containsString(string(raw), wantField) {
			t.Errorf("saved settings missing %s: %s", wantField, raw)
		}
	}
	for _, forbidden := range []string{`"background"`, `"wallpaper":`} {
		if containsString(string(raw), forbidden) {
			t.Errorf("saved settings should not write legacy %s field: %s", forbidden, raw)
		}
	}
	if got := loadPrefs(path); !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPrefs = %+v, want %+v", got, want)
	}
	if err := savePrefs(path, prefs{Face: 42}); err != nil {
		t.Fatalf("savePrefs invalid face: %v", err)
	}
	got := loadPrefs(path)
	if got.Face != faceClassic || got.Hour12 || got.Theme != "" || got.Font != "" || !reflect.DeepEqual(got.Pinned, defaultPinnedPlaces()) || got.Wallpapers[faceBackgroundFlip].Spec != "" || got.Wallpapers[faceBackgroundScript].Spec != "" {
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
	if !reflect.DeepEqual(got.Wallpapers[faceBackgroundFlip], wantWallpaper) || !reflect.DeepEqual(got.Wallpapers[faceBackgroundScript], wantWallpaper) {
		t.Errorf("legacy wallpaper = %+v, want %+v on flip and script", got.Wallpapers, wantWallpaper)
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
		loaded := loadPrefs(writePrefsFile(t, dir, name+".json", tc.raw))
		if got := loaded.Wallpapers[faceBackgroundFlip].Spec; got != tc.want {
			t.Errorf("%s flip spec = %q, want %q", name, got, tc.want)
		}
		if got := loaded.Wallpapers[faceBackgroundScript].Spec; got != tc.want {
			t.Errorf("%s script spec = %q, want %q", name, got, tc.want)
		}
	}
}

func TestPrefsAlwaysOnTopMigration(t *testing.T) {
	dir := t.TempDir()
	if got := loadPrefs(writePrefsFile(t, dir, "v4.json", `{"face": 0, "zone": "tokyo"}`)); got.alwaysOnTopOrDefault() != defaultPinned {
		t.Errorf("v4 file without the field loaded alwaysOnTopOrDefault()=%v, want defaultPinned", got.alwaysOnTopOrDefault())
	}
	path := filepath.Join(dir, "off.json")
	if err := savePrefs(path, prefs{Face: faceClassic, AlwaysOnTop: boolPtr(false)}); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	if got := loadPrefs(path); got.alwaysOnTopOrDefault() {
		t.Errorf("explicitly unpinned prefs loaded as pinned: %+v", got)
	}
	if got := loadPrefs(filepath.Join(dir, "missing.json")); !got.alwaysOnTopOrDefault() {
		t.Errorf("missing file loaded alwaysOnTopOrDefault()=%v, want defaultPinned", got.alwaysOnTopOrDefault())
	}
}

func TestPrefsV3WallpaperAndPreviousMigration(t *testing.T) {
	dir := t.TempDir()
	v3 := `{
  "version": 3,
  "face": 2,
  "wallpaper": {"mode": "rotation", "spec": "builtin:forest", "pool": ["builtin:beach", " live:aurora ", "builtin:beach", "live:nope", "set:daycycle", "/tmp/custom.png"], "intervalMinutes": 999},
  "previous": {"face": 3, "theme": "dark", "wallpaper": {"mode": "single", "spec": "builtin:beach"}}
}`
	got := loadPrefs(writePrefsFile(t, dir, "v3.json", v3))
	wantPool := []string{"builtin:beach", "live:aurora", dayCycleSpec, "/tmp/custom.png"}
	for _, key := range []string{faceBackgroundFlip, faceBackgroundScript} {
		cfg := got.Wallpapers[key]
		if cfg.Mode != wallpaperModeRotation || cfg.IntervalMinutes != defaultRotationMinutes || cfg.Spec != "builtin:forest" || !reflect.DeepEqual(cfg.Pool, wantPool) {
			t.Errorf("v3 migration %s = %+v, want normalized rotation with pool %v", key, cfg, wantPool)
		}
	}
	if got.Previous == nil {
		t.Fatal("v3 previous not migrated")
	}
	if got.Previous.Face != faceScript || got.Previous.Theme != "dark" {
		t.Errorf("v3 previous look = %+v", *got.Previous)
	}
	for _, key := range []string{faceBackgroundFlip, faceBackgroundScript} {
		if cfg := got.Previous.Wallpapers[key]; cfg.Mode != wallpaperModeSingle || cfg.Spec != "builtin:beach" {
			t.Errorf("v3 previous wallpaper %s = %+v, want builtin:beach", key, cfg)
		}
	}
	emptyPool := `{"version":2,"face":0,"wallpaper":{"mode":"rotation","spec":"builtin:beach","pool":["builtin:nope"],"intervalMinutes":15}}`
	got = loadPrefs(writePrefsFile(t, dir, "empty-pool.json", emptyPool))
	if cfg := got.Wallpapers[faceBackgroundFlip]; cfg.Mode != wallpaperModeSingle || len(cfg.Pool) != 0 || cfg.IntervalMinutes != 0 {
		t.Errorf("empty rotation pool normalized to %+v, want single", cfg)
	}
	unknownMode := `{"version":2,"face":0,"wallpaper":{"mode":"weird","spec":"live:water","pool":["builtin:beach"],"intervalMinutes":30}}`
	got = loadPrefs(writePrefsFile(t, dir, "unknown-mode.json", unknownMode))
	if cfg := got.Wallpapers[faceBackgroundFlip]; cfg.Mode != wallpaperModeSingle || cfg.Spec != "live:water" || len(cfg.Pool) != 0 || cfg.IntervalMinutes != 0 {
		t.Errorf("unknown mode normalized to %+v, want single without pool", cfg)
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

func TestFaceWallpaperNormalization(t *testing.T) {
	in := faceWallpapers{
		faceBackgroundFlip:   {Mode: "rotation", Pool: []string{"builtin:beach", "live:nope", "builtin:beach"}, IntervalMinutes: 30},
		faceBackgroundScript: {Mode: "single", Spec: " online:42 "},
		"classic":            {Mode: "single", Spec: "builtin:beach"},
		"handwritten":        {Mode: "single", Spec: "builtin:forest"},
	}
	got := normalizeFaceWallpapers(in)
	if len(got) != 2 {
		t.Fatalf("normalized face wallpapers keys = %v, want only flip and script", got)
	}
	if got[faceBackgroundFlip].Mode != wallpaperModeRotation || !reflect.DeepEqual(got[faceBackgroundFlip].Pool, []string{"builtin:beach"}) || got[faceBackgroundFlip].IntervalMinutes != 30 {
		t.Errorf("flip normalized = %+v", got[faceBackgroundFlip])
	}
	if got[faceBackgroundScript].Spec != "online:42" {
		t.Errorf("script normalized = %+v", got[faceBackgroundScript])
	}
	if _, ok := got["classic"]; ok {
		t.Error("classic wallpaper must not be stored")
	}
	if faceSupportsBackground(faceClassic) || faceSupportsBackground(faceHandwritten) {
		t.Error("classic and handwritten must not support backgrounds")
	}
	if !faceSupportsBackground(faceFlip) || !faceSupportsBackground(faceScript) {
		t.Error("flip and script must support backgrounds")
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

func TestWallpaperPlacementPrefsAndEquality(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	want := prefs{Face: faceScript, Pinned: defaultPinnedPlaces(), Wallpapers: faceWallpapers{
		faceBackgroundFlip:   {Mode: wallpaperModeSingle},
		faceBackgroundScript: {Mode: wallpaperModeSingle, Spec: "builtin:beach", Placement: wallpaperPlacementText},
	}}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"placement": "text"`) {
		t.Errorf("saved settings missing placement: %s", raw)
	}
	if got := loadPrefs(path); !reflect.DeepEqual(got, want) {
		t.Errorf("loadPrefs = %+v, want %+v", got, want)
	}
	plain := loadPrefs(writePrefsFile(t, dir, "no-key.json", `{"face": 3, "wallpapers": {"script": {"mode": "single", "spec": "builtin:beach"}}}`))
	if got := plain.Wallpapers[faceBackgroundScript].Placement; got != "" {
		t.Errorf("file without placement key loaded %q, want empty", got)
	}
	if got := loadPrefs(writePrefsFile(t, dir, "mixed.json", `{"face": 3, "wallpapers": {"script": {"placement": " Text "}}}`)).Wallpapers[faceBackgroundScript].Placement; got != wallpaperPlacementText {
		t.Errorf("mixed-case placement = %q, want text", got)
	}
	if got := loadPrefs(writePrefsFile(t, dir, "unknown.json", `{"face": 3, "wallpapers": {"script": {"placement": "diagonal"}}}`)).Wallpapers[faceBackgroundScript].Placement; got != "" {
		t.Errorf("unknown placement = %q, want empty", got)
	}
	text := wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach", Placement: wallpaperPlacementText}
	cover := wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach"}
	if wallpaperConfigEqual(text, cover) {
		t.Error("wallpaperConfigEqual ignored placement")
	}
	if !wallpaperConfigEqual(text, wallpaperConfig{Mode: wallpaperModeSingle, Spec: "builtin:beach", Placement: "text"}) {
		t.Error("wallpaperConfigEqual rejected equal placements")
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
