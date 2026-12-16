package main

import (
	_ "embed"
	"strings"
)

//go:embed CHANGELOG.md
var changelogMarkdown []byte

var changelogEntries = parseChangelog(changelogMarkdown)

type changelogEntry struct {
	Version string
	Body    string
}

func parseChangelog(data []byte) []changelogEntry {
	var entries []changelogEntry
	var version string
	var body strings.Builder
	flush := func() {
		if version == "" {
			body.Reset()
			return
		}
		if strings.TrimSpace(body.String()) != "" {
			entries = append(entries, changelogEntry{Version: version, Body: body.String()})
		}
		version = ""
		body.Reset()
	}
	for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(raw, "## ") {
			flush()
			version = normalizeVersionTag(strings.TrimSpace(strings.TrimPrefix(raw, "## ")))
			continue
		}
		if version != "" {
			body.WriteString(raw)
			body.WriteString("\n")
		}
	}
	flush()
	return entries
}

func normalizeVersionTag(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func changelogFor(entries []changelogEntry, version string) (changelogEntry, bool) {
	want := normalizeVersionTag(version)
	if want == "" {
		return changelogEntry{}, false
	}
	for _, e := range entries {
		if normalizeVersionTag(e.Version) == want {
			return e, true
		}
	}
	return changelogEntry{}, false
}

func whatsNewDecision(lastSeen, current string, entries []changelogEntry) (changelogEntry, bool) {
	if lastSeen == "" || current == "" {
		return changelogEntry{}, false
	}
	if normalizeVersionTag(lastSeen) == normalizeVersionTag(current) {
		return changelogEntry{}, false
	}
	return changelogFor(entries, current)
}
