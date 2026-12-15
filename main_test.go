package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirOverride(t *testing.T) {
	if dir, err := dataDirOverride(""); err != nil || dir != "" {
		t.Fatalf("empty env: dir=%q err=%v", dir, err)
	}

	base := t.TempDir()
	want := filepath.Join(base, "isolated")
	dir, err := dataDirOverride(want)
	if err != nil {
		t.Fatalf("absolute dir: %v", err)
	}
	if dir != want {
		t.Fatalf("absolute dir: got %q, want %q", dir, want)
	}
	if fi, err := os.Stat(want); err != nil || !fi.IsDir() {
		t.Fatalf("directory %q was not created", want)
	}

	t.Chdir(base)
	dir, err = dataDirOverride("leaf")
	if err != nil {
		t.Fatalf("relative dir: %v", err)
	}
	if dir != filepath.Join(base, "leaf") {
		t.Fatalf("relative dir: got %q, want %q", dir, filepath.Join(base, "leaf"))
	}
}
