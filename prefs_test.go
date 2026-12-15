package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPrefsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := prefs{Face: faceHandwritten, Theme: "dark", Hour12: true, Zone: "tokyo", Pinned: []string{"tokyo", "belgrade"}, Language: "zh-Hans", Font: "caveat", ScriptColor: "#ef4444", Background: `C:\pics\sky.png`}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"font": "caveat"`) {
		t.Errorf("saved settings missing font: %s", raw)
	}
	if !containsString(string(raw), `"scriptColor": "#ef4444"`) {
		t.Errorf("saved settings missing scriptColor: %s", raw)
	}
	if !containsString(string(raw), `"background": "C:\\pics\\sky.png"`) {
		t.Errorf("saved settings missing background: %s", raw)
	}
	if got := loadPrefs(path); !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPrefs = %+v, want %+v", got, want)
	}
	if err := savePrefs(path, prefs{Face: 42}); err != nil {
		t.Fatalf("savePrefs invalid face: %v", err)
	}
	got := loadPrefs(path)
	if got.Face != faceClassic || got.Hour12 || got.Theme != "" || got.Font != "" || !reflect.DeepEqual(got.Pinned, defaultPinnedPlaces()) {
		t.Fatalf("invalid saved face loaded as %+v, want classic 24h system theme with default pinned places", got)
	}
	raw, _ = os.ReadFile(path)
	for _, forbidden := range []string{`"theme"`, `"dark":`, `"font"`, `"scriptColor"`, `"background"`} {
		if containsString(string(raw), forbidden) {
			t.Errorf("system-following settings should not contain %s: %s", forbidden, raw)
		}
	}
}

func TestPrefsFontNormalization(t *testing.T) {
	dir := t.TempDir()
	for name, raw := range map[string]string{
		"invalid": `{"font": "comic-sans"}`,
		"system":  `{"font": "system"}`,
	} {
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := loadPrefs(path); got.Font != "" {
			t.Errorf("%s stored font loaded as %q, want empty", name, got.Font)
		}
	}
	normalized := filepath.Join(dir, "normalized.json")
	if err := os.WriteFile(normalized, []byte(`{"font": " Caveat "}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(normalized); got.Font != "caveat" {
		t.Errorf("normalized stored font = %q, want caveat", got.Font)
	}
	invalidSave := filepath.Join(dir, "invalid-save.json")
	if err := savePrefs(invalidSave, prefs{Face: faceClassic, Font: "comic-sans"}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(invalidSave)
	if err != nil {
		t.Fatal(err)
	}
	if containsString(string(raw), `"font"`) {
		t.Errorf("invalid font should be omitted on save: %s", raw)
	}
	validSave := filepath.Join(dir, "valid-save.json")
	if err := savePrefs(validSave, prefs{Face: faceClassic, Font: " Dancing "}); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(validSave)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"font": "dancing"`) {
		t.Errorf("normalized font not saved: %s", raw)
	}
	if got := loadPrefs(validSave); got.Font != "dancing" {
		t.Errorf("saved normalized font loaded as %q, want dancing", got.Font)
	}
}

func TestPrefsScriptColorNormalization(t *testing.T) {
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		raw  string
		want string
	}{
		"canonical": {`{"scriptColor": " #EF4444 "}`, "#ef4444"},
		"alpha":     {`{"scriptColor": "#3B82F680"}`, "#3b82f680"},
		"short":     {`{"scriptColor": "#F0A"}`, "#ff00aa"},
		"unknown":   {`{"scriptColor": "red"}`, ""},
		"no-hash":   {`{"scriptColor": "ef4444"}`, ""},
		"auto":      {`{"scriptColor": "auto"}`, ""},
	} {
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := loadPrefs(path); got.ScriptColor != tc.want {
			t.Errorf("%s stored scriptColor loaded as %q, want %q", name, got.ScriptColor, tc.want)
		}
	}
	normalized := filepath.Join(dir, "normalized.json")
	if err := savePrefs(normalized, prefs{Face: faceClassic, ScriptColor: " #F00 "}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(normalized)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"scriptColor": "#ff0000"`) {
		t.Errorf("normalized scriptColor not saved: %s", raw)
	}
	if got := loadPrefs(normalized); got.ScriptColor != "#ff0000" {
		t.Errorf("saved normalized scriptColor loaded as %q, want #ff0000", got.ScriptColor)
	}
	invalidSave := filepath.Join(dir, "invalid-save.json")
	if err := savePrefs(invalidSave, prefs{Face: faceClassic, ScriptColor: "bogus"}); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(invalidSave)
	if err != nil {
		t.Fatal(err)
	}
	if containsString(string(raw), `"scriptColor"`) {
		t.Errorf("invalid scriptColor should be omitted on save: %s", raw)
	}
}

func TestPrefsBackgroundNormalization(t *testing.T) {
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		raw  string
		want string
	}{
		"trimmed":         {`{"background": "  C:\\pics\\sky.png  "}`, `C:\pics\sky.png`},
		"spaces":          {`{"background": "   "}`, ""},
		"empty":           {`{"background": ""}`, ""},
		"omitted":         {`{"face": 0}`, ""},
		"builtin":         {`{"background": "builtin:beach"}`, "builtin:beach"},
		"builtin-spaces":  {`{"background": "  builtin:beach  "}`, "builtin:beach"},
		"builtin-unknown": {`{"background": "builtin:nope"}`, ""},
		"builtin-empty":   {`{"background": "builtin:"}`, ""},
	} {
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := loadPrefs(path); got.Background != tc.want {
			t.Errorf("%s stored background loaded as %q, want %q", name, got.Background, tc.want)
		}
	}
	normalized := filepath.Join(dir, "normalized.json")
	if err := savePrefs(normalized, prefs{Face: faceClassic, Background: "  /tmp/bg.png  "}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(normalized)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"background": "/tmp/bg.png"`) {
		t.Errorf("normalized background not saved: %s", raw)
	}
	if got := loadPrefs(normalized); got.Background != "/tmp/bg.png" {
		t.Errorf("saved normalized background loaded as %q, want /tmp/bg.png", got.Background)
	}
	emptySave := filepath.Join(dir, "empty-save.json")
	if err := savePrefs(emptySave, prefs{Face: faceClassic, Background: "   "}); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(emptySave)
	if err != nil {
		t.Fatal(err)
	}
	if containsString(string(raw), `"background"`) {
		t.Errorf("empty background should be omitted on save: %s", raw)
	}
}

func TestPrefsBuiltinBackgroundRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	want := prefs{Face: faceClassic, Pinned: defaultPinnedPlaces(), Background: "builtin:beach"}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(string(raw), `"background": "builtin:beach"`) {
		t.Errorf("saved settings missing builtin background: %s", raw)
	}
	if got := loadPrefs(path); !reflect.DeepEqual(got, want) {
		t.Fatalf("loadPrefs = %+v, want %+v", got, want)
	}
	invalid := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(invalid, []byte(`{"background": "builtin:nope"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(invalid); got.Background != "" {
		t.Errorf("invalid builtin background loaded as %q, want empty", got.Background)
	}
	unknownSave := filepath.Join(dir, "unknown-save.json")
	if err := savePrefs(unknownSave, prefs{Face: faceClassic, Pinned: defaultPinnedPlaces(), Background: "builtin:nope"}); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(unknownSave)
	if err != nil {
		t.Fatal(err)
	}
	if containsString(string(raw), `"background"`) {
		t.Errorf("unknown builtin background should be omitted on save: %s", raw)
	}
	if got := loadPrefs(unknownSave); got.Background != "" {
		t.Errorf("saved unknown builtin background loaded as %q, want empty", got.Background)
	}
}

func TestPrefsDefaultsAndBadData(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	wantDefault := defaultPrefs()
	if got := loadPrefs(missing); !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("missing file loaded %+v, want %+v", got, wantDefault)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(bad); !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("bad json loaded %+v, want %+v", got, wantDefault)
	}
	outOfRange := filepath.Join(dir, "range.json")
	if err := os.WriteFile(outOfRange, []byte(`{"face": 99, "theme": "dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(outOfRange); got.Face != faceClassic || got.Theme != "dark" || !reflect.DeepEqual(got.Pinned, defaultPinnedPlaces()) {
		t.Fatalf("out of range face loaded %+v, want classic dark theme with default pins", got)
	}
	badZone := filepath.Join(dir, "zone.json")
	if err := os.WriteFile(badZone, []byte(`{"face": 2, "zone": "atlantis"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(badZone); got.Zone != "" || got.Face != faceFlip {
		t.Fatalf("invalid zone loaded %+v, want empty zone and face flip", got)
	}
	invalidTheme := filepath.Join(dir, "theme.json")
	if err := os.WriteFile(invalidTheme, []byte(`{"theme": "sepia"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(invalidTheme); got.Theme != "" {
		t.Fatalf("invalid theme loaded as %q, want system-following empty override", got.Theme)
	}
	upperTheme := filepath.Join(dir, "upper.json")
	if err := os.WriteFile(upperTheme, []byte(`{"theme": " Dark "}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(upperTheme); got.Theme != "dark" {
		t.Fatalf("normalized theme = %q, want dark", got.Theme)
	}
	langCases := map[string]string{
		"":           "",
		"en":         "en",
		"en-US":      "en",
		"zh":         "zh-Hans",
		"zh_CN":      "zh-Hans",
		"zh-Hant":    "zh-Hans",
		"klingon":    "",
		"  English ": "en",
	}
	for in, want := range langCases {
		if got := normalizeLanguage(in); got != want {
			t.Errorf("normalizeLanguage(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPrefsLegacyDarkMigration(t *testing.T) {
	dir := t.TempDir()
	darkPath := filepath.Join(dir, "legacy-dark.json")
	if err := os.WriteFile(darkPath, []byte(`{"face": 1, "dark": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(darkPath); got.Theme != "dark" || got.Face != faceHandwritten {
		t.Fatalf("legacy dark=true loaded %+v, want theme dark", got)
	}
	lightPath := filepath.Join(dir, "legacy-light.json")
	if err := os.WriteFile(lightPath, []byte(`{"face": 0, "dark": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(lightPath); got.Theme != "" {
		t.Fatalf("legacy dark=false loaded with override %q, want system-following empty", got.Theme)
	}
	bothPath := filepath.Join(dir, "both.json")
	if err := os.WriteFile(bothPath, []byte(`{"dark": true, "theme": "light"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(bothPath); got.Theme != "light" {
		t.Fatalf("theme+legacy dark loaded with %q, want explicit light override", got.Theme)
	}
	out := filepath.Join(dir, "migrated.json")
	if err := savePrefs(out, loadPrefs(darkPath)); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(out)
	if containsString(string(raw), `"dark":`) || !containsString(string(raw), `"theme": "dark"`) {
		t.Fatalf("migrated settings = %s, want theme dark and no dark key", raw)
	}
}

func TestPrefsPinnedPlaces(t *testing.T) {
	dir := t.TempDir()
	emptyPath := filepath.Join(dir, "empty.json")
	if err := savePrefs(emptyPath, prefs{Face: faceClassic, Pinned: []string{}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(emptyPath)
	if string(raw) == "" || !containsString(string(raw), `"pinned": []`) {
		t.Fatalf("empty pinned list not written explicitly: %s", raw)
	}
	got := loadPrefs(emptyPath)
	if got.Pinned == nil || len(got.Pinned) != 0 {
		t.Fatalf("empty pinned list loaded %#v, want non-nil empty", got.Pinned)
	}
	dirty := filepath.Join(dir, "dirty.json")
	if err := os.WriteFile(dirty, []byte(`{"pinned": ["Tokyo", "atlantis", "tokyo", "new-york"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(dirty); !reflect.DeepEqual(got.Pinned, []string{"tokyo", "new-york"}) {
		t.Fatalf("dirty pinned list loaded %v, want [tokyo new-york]", got.Pinned)
	}
}

func containsString(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
