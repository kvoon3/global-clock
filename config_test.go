package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestReleaseConfig(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatalf("reading mygo.json: %v", err)
	}
	var cfg struct {
		Version string `json:"version"`
		Updates struct {
			PublicKey string `json:"publicKey"`
			GitHub    string `json:"github"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parsing mygo.json: %v", err)
	}
	if cfg.Version == "" || cfg.Version != appVersion {
		t.Errorf("mygo.json version %q != appVersion %q; update both together", cfg.Version, appVersion)
	}
	pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(cfg.Updates.PublicKey))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Errorf("updates.publicKey is not a base64 Ed25519 public key (len=%d, err=%v)", len(pub), err)
	}
	if cfg.Updates.GitHub != "kvoon3/global-clock" {
		t.Errorf("updates.github = %q, want kvoon3/global-clock", cfg.Updates.GitHub)
	}
	notes, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("reading CHANGELOG.md: %v", err)
	}
	if !strings.Contains(string(notes), "## "+cfg.Version) {
		t.Errorf("CHANGELOG.md has no section for %s", cfg.Version)
	}
}
