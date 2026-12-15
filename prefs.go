package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const settingsFile = "settings.json"

type prefs struct {
	Face   int  `json:"face"`
	Dark   bool `json:"dark"`
	Hour12 bool `json:"hour12"`
}

func loadPrefs(path string) prefs {
	data, err := os.ReadFile(path)
	if err != nil {
		return prefs{}
	}
	var p prefs
	if err := json.Unmarshal(data, &p); err != nil {
		return prefs{}
	}
	if p.Face < 0 || p.Face >= faceCount {
		p.Face = faceClassic
	}
	return p
}

func savePrefs(path string, p prefs) error {
	if p.Face < 0 || p.Face >= faceCount {
		p.Face = faceClassic
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
