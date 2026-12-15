package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrefsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := prefs{Face: faceHandwritten, Dark: true, Hour12: true}
	if err := savePrefs(path, want); err != nil {
		t.Fatalf("savePrefs: %v", err)
	}
	if got := loadPrefs(path); got != want {
		t.Fatalf("loadPrefs = %+v, want %+v", got, want)
	}
	if err := savePrefs(path, prefs{Face: 42, Dark: false}); err != nil {
		t.Fatalf("savePrefs invalid face: %v", err)
	}
	if got := loadPrefs(path); got.Face != faceClassic || got.Hour12 {
		t.Fatalf("invalid saved face loaded as %+v, want classic 24h", got)
	}
}

func TestPrefsDefaultsAndBadData(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	if got := loadPrefs(missing); got != (prefs{}) {
		t.Fatalf("missing file loaded %+v, want zero prefs", got)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(bad); got != (prefs{}) {
		t.Fatalf("bad json loaded %+v, want zero prefs", got)
	}
	outOfRange := filepath.Join(dir, "range.json")
	if err := os.WriteFile(outOfRange, []byte(`{"face": 99, "dark": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(outOfRange); got.Face != faceClassic || !got.Dark {
		t.Fatalf("out of range face loaded %+v, want classic dark", got)
	}
}
