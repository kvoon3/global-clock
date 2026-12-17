package main

import (
	"regexp"
	"testing"
)

func TestShortDirHashGoldenVector(t *testing.T) {
	got := shortDirHash(`c:\gc\wt1`)
	if got != "517e310ffb2af9eb" {
		t.Errorf("shortDirHash(`c:\\gc\\wt1`) = %q, want hex of sha256[:8] over the case-folded dir, 517e310ffb2af9eb", got)
	}
}

func TestShortDirHashFormat(t *testing.T) {
	got := shortDirHash(`c:\users\a\clock`)
	if len(got) != 16 {
		t.Fatalf("shortDirHash(%q) = %q, want 16 hex chars (8 truncated sha256 bytes)", `c:\users\a\clock`, got)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(got) {
		t.Errorf("shortDirHash(%q) = %q, want lowercase hex", `c:\users\a\clock`, got)
	}
}

func TestDevInstanceNameGoldenVector(t *testing.T) {
	got := dataDirInstanceName(`c:\gc\wt1`)
	if got != "global-clock-517e310ffb2af9eb" {
		t.Errorf("dataDirInstanceName(`c:\\gc\\wt1`) = %q, want global-clock-517e310ffb2af9eb", got)
	}
}

func TestDevInstanceNameFormat(t *testing.T) {
	got := dataDirInstanceName(`c:\users\a\clock`)
	if !regexp.MustCompile(`^global-clock-[0-9a-f]{16}$`).MatchString(got) {
		t.Errorf("dataDirInstanceName(%q) = %q, want ^global-clock-[0-9a-f]{16}$", `c:\users\a\clock`, got)
	}
}

func TestDevInstanceNameDistinctDirs(t *testing.T) {
	first := dataDirInstanceName(`c:\gc\wt1`)
	second := dataDirInstanceName(`c:\gc\wt2`)
	if first == second {
		t.Errorf("distinct data dirs %q and %q share one instance name %q, want distinct lock identities", `c:\gc\wt1`, `c:\gc\wt2`, first)
	}
}

func TestDevInstanceNameStablePerDir(t *testing.T) {
	first := dataDirInstanceName(`c:\gc\wt1`)
	second := dataDirInstanceName(`c:\gc\wt1`)
	if first != second {
		t.Errorf("same data dir produced %q then %q, want one stable instance name", first, second)
	}
}

func TestDevInstanceNameEmptyDir(t *testing.T) {
	if got := dataDirInstanceName(""); got != "" {
		t.Errorf("dataDirInstanceName(\"\") = %q, want empty so production never renames the app", got)
	}
}
