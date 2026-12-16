package main

import (
	"encoding/json"
	"os"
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
	return writeFileAtomic(path, data)
}
