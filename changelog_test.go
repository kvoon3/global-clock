package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseChangelog(t *testing.T) {
	entries := parseChangelog(changelogMarkdown)
	want := []string{"0.8.0", "0.7.0", "0.6.2", "0.6.1", "0.6.0", "0.5.0", "0.4.0", "0.3.0", "0.2.0", "0.1.0"}
	if len(entries) != len(want) {
		t.Fatalf("parseChangelog(CHANGELOG.md) = %d entries (%v), want %d", len(entries), versions(entries), len(want))
	}
	for i, e := range entries {
		if e.Version != want[i] {
			t.Errorf("entries[%d].Version = %q, want %q", i, e.Version, want[i])
		}
		if strings.TrimSpace(e.Body) == "" {
			t.Errorf("entries[%d] (%s) has an empty body", i, e.Version)
		}
		if strings.Contains(e.Body, "## ") {
			t.Errorf("entries[%d] (%s) body contains a ## header line: %q", i, e.Version, e.Body)
		}
	}

	synthetic := parseChangelog([]byte("Release notes for Global Clock.\n\n## v0.6.0\n\n- Added the What's New window.\n- Fixed a bug.\n\n## 0.5.0\n\n- Old notes.\n"))
	if len(synthetic) != 2 {
		t.Fatalf("synthetic parse = %d entries (%v), want 2", len(synthetic), versions(synthetic))
	}
	if synthetic[0].Version != "0.6.0" {
		t.Errorf("synthetic[0].Version = %q, want 0.6.0 (v prefix stripped)", synthetic[0].Version)
	}
	if !strings.Contains(synthetic[0].Body, "What's New window") || !strings.Contains(synthetic[0].Body, "Fixed a bug") {
		t.Errorf("synthetic[0] body missing its bullets: %q", synthetic[0].Body)
	}
	if strings.Contains(synthetic[0].Body, "Release notes for Global Clock") {
		t.Errorf("pre-header text leaked into the first entry body: %q", synthetic[0].Body)
	}
	if synthetic[1].Version != "0.5.0" || !strings.Contains(synthetic[1].Body, "Old notes") {
		t.Errorf("synthetic[1] = %+v, want 0.5.0 with its bullet", synthetic[1])
	}

	headerless := parseChangelog([]byte("## 0.9.0\n\n\n## 0.8.0\n\n- Real entry.\n"))
	if len(headerless) != 1 || headerless[0].Version != "0.8.0" {
		t.Fatalf("bulletless header parse = %d entries (%v), want only 0.8.0", len(headerless), versions(headerless))
	}

	if parseChangelog([]byte("No headers at all.\n")) != nil {
		t.Error("headerless document should parse to no entries")
	}
}

func versions(entries []changelogEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Version
	}
	return out
}

func TestNormalizeVersionTag(t *testing.T) {
	cases := map[string]string{
		"v0.5.0":    "0.5.0",
		"0.5.0":     "0.5.0",
		" V0.5.0  ": "0.5.0",
		"vv1.2.3":   "v1.2.3",
		"":          "",
		"   ":       "",
	}
	for in, want := range cases {
		if got := normalizeVersionTag(in); got != want {
			t.Errorf("normalizeVersionTag(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestChangelogFor(t *testing.T) {
	entries := []changelogEntry{
		{Version: "0.5.0", Body: "- five"},
		{Version: "0.4.0", Body: "- four"},
	}
	if e, ok := changelogFor(entries, "0.5.0"); !ok || e.Body != "- five" {
		t.Errorf("changelogFor(entries, 0.5.0) = %+v, %v, want the 0.5.0 entry", e, ok)
	}
	if e, ok := changelogFor(entries, "v0.4.0"); !ok || e.Version != "0.4.0" {
		t.Errorf("changelogFor(entries, v0.4.0) = %+v, %v, want the 0.4.0 entry", e, ok)
	}
	if _, ok := changelogFor(entries, "0.9.9"); ok {
		t.Error("unknown version matched an entry")
	}
	if _, ok := changelogFor(entries, ""); ok {
		t.Error("empty version matched an entry")
	}
	if _, ok := changelogFor(nil, "0.5.0"); ok {
		t.Error("empty entry list matched an entry")
	}
}

func TestWhatsNewDecision(t *testing.T) {
	entries := []changelogEntry{
		{Version: "0.7.0", Body: "- seven"},
		{Version: "0.6.0", Body: "- six"},
	}
	cases := []struct {
		name      string
		lastSeen  string
		current   string
		wantEntry string
		wantShow  bool
	}{
		{"first run has no last-seen state and never nags", "", "0.7.0", "", false},
		{"same version shows nothing", "0.7.0", "0.7.0", "", false},
		{"same version compares through the v prefix", "v0.7.0", "0.7.0", "", false},
		{"update with an entry shows once per version", "0.6.0", "0.7.0", "0.7.0", true},
		{"update without an entry stays silent", "0.6.0", "0.8.0", "", false},
		{"rollback shows the running version's entry", "0.7.0", "0.6.0", "0.6.0", true},
		{"multi-version skip shows only the current entry", "0.5.0", "0.7.0", "0.7.0", true},
		{"empty current version never shows", "0.6.0", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, show := whatsNewDecision(tc.lastSeen, tc.current, entries)
			if show != tc.wantShow {
				t.Fatalf("whatsNewDecision(%q, %q) show = %v, want %v", tc.lastSeen, tc.current, show, tc.wantShow)
			}
			if show && entry.Version != tc.wantEntry {
				t.Errorf("whatsNewDecision(%q, %q) entry = %q, want %q", tc.lastSeen, tc.current, entry.Version, tc.wantEntry)
			}
		})
	}
}

func TestAppStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, appStateFile)

	if st := loadAppState(path); st != (appState{}) {
		t.Errorf("missing file: loadAppState = %+v, want zero", st)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if st := loadAppState(path); st != (appState{}) {
		t.Errorf("corrupt json: loadAppState = %+v, want zero", st)
	}
	entry, show := whatsNewDecision(loadAppState(path).LastSeenVersion, "0.5.0", changelogEntries)
	if show {
		t.Errorf("corrupt state behaved as an update, decided %+v", entry)
	}

	want := appState{LastSeenVersion: "0.6.0"}
	if err := saveAppState(path, want); err != nil {
		t.Fatalf("saveAppState: %v", err)
	}
	if got := loadAppState(path); got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"lastSeenVersion": "0.6.0"`) {
		t.Errorf("state.json content %q does not record lastSeenVersion", data)
	}
	listing, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(listing) != 1 || listing[0].Name() != appStateFile {
		t.Errorf("saveAppState left %d files, want only state.json", len(listing))
	}

	nested := filepath.Join(dir, "sub", appStateFile)
	if err := saveAppState(nested, want); err != nil {
		t.Fatalf("saveAppState into a missing directory: %v", err)
	}
	if got := loadAppState(nested); got != want {
		t.Errorf("nested round trip = %+v, want %+v", got, want)
	}
}
