package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const appStateFile = "state.json"

type appState struct {
	LastSeenVersion string `json:"lastSeenVersion,omitempty"`
}

func loadAppState(path string) appState {
	data, err := os.ReadFile(path)
	if err != nil {
		return appState{}
	}
	var st appState
	if err := json.Unmarshal(data, &st); err != nil {
		return appState{}
	}
	return st
}

func saveAppState(path string, st appState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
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
