package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func TestDarkModeOverrideStateMachine(t *testing.T) {
	var saved []prefs
	w := &widget{systemDark: false, saveLook: func(p prefs) { saved = append(saved, p) }}
	check := func(step string, wantDark bool, wantTheme string, wantLabel string) {
		t.Helper()
		if got := w.isDark(); got != wantDark {
			t.Errorf("%s: isDark=%v, want %v", step, got, wantDark)
		}
		if w.theme != wantTheme {
			t.Errorf("%s: override=%q, want %q", step, w.theme, wantTheme)
		}
		if got := w.themeLabel(); got != wantLabel {
			t.Errorf("%s: label=%q, want %q", step, got, wantLabel)
		}
	}

	check("start light system", false, "", "Switch to dark face")
	w.toggleTheme()
	check("pinned dark", true, "dark", "Switch to light face (system default)")
	if len(saved) != 1 || saved[0].Theme != "dark" {
		t.Fatalf("saved = %+v, want theme dark", saved)
	}
	w.setSystemDark(true)
	check("OS dark matches override", true, "dark", "Switch to light face")
	if len(saved) != 1 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	w.setSystemDark(false)
	check("OS light with dark override", true, "dark", "Switch to light face (system default)")
	if len(saved) != 1 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	w.toggleTheme()
	check("returned to system", false, "", "Switch to dark face")
	if len(saved) != 2 || saved[1].Theme != "" {
		t.Fatalf("saved = %+v, want second save with no override", saved)
	}
	w.setSystemDark(true)
	check("system dark follows OS", true, "", "Switch to light face")
	if len(saved) != 2 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	w.toggleTheme()
	check("pinned light on dark OS", false, "light", "Switch to dark face (system default)")
	w.setSystemDark(false)
	check("OS light matches light override", false, "light", "Switch to dark face")
	if len(saved) != 3 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	w.toggleTheme()
	check("dark pinned after OS light", true, "dark", "Switch to light face (system default)")
	w.setSystemDark(true)
	check("OS dark matches dark override", true, "dark", "Switch to light face")
	w.toggleTheme()
	check("light pinned on dark OS", false, "light", "Switch to dark face (system default)")
	w.toggleTheme()
	check("back to system dark", true, "", "Switch to light face")
	if len(saved) != 6 || saved[5].Theme != "" {
		t.Fatalf("saved = %+v, want 6 saves with final save having no override", saved)
	}
}

func TestDarkModeSystemDefaultRendersWithoutOverride(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	render := func(w *widget) *imageData {
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(160, 200)
		tt.Frame()
		return &imageData{pix: append([]byte(nil), tt.Image().Pix...), tt: tt}
	}
	lightW := &widget{pinned: defaultPinned, systemDark: false}
	darkW := &widget{pinned: defaultPinned, systemDark: true}
	light := render(lightW)
	dark := render(darkW)
	if bytes.Equal(light.pix, dark.pix) {
		t.Fatal("system light and system dark render identical faces")
	}
	if !darkW.isDark() || darkW.theme != "" {
		t.Fatalf("system dark default: isDark=%v theme=%q", darkW.isDark(), darkW.theme)
	}
	if _, ok := dark.tt.Find("Switch to light face"); !ok {
		t.Error("system dark default should offer Switch to light face")
	}
	if _, ok := dark.tt.Find("Switch to dark face"); ok {
		t.Error("system dark default should not be labelled Switch to dark face")
	}

	lightW.setSystemDark(true)
	changed := render(lightW)
	if !bytes.Equal(changed.pix, dark.pix) {
		t.Error("switching system to dark with no override did not render the dark face")
	}
	if _, ok := changed.tt.Find("Switch to light face"); !ok {
		t.Error("after system change to dark, label should offer light face")
	}

	lightW.setSystemDark(true)
	lightW.toggleTheme()
	if lightW.theme != "light" || lightW.isDark() {
		t.Fatalf("expected light override, got theme=%q isDark=%v", lightW.theme, lightW.isDark())
	}
	lightW.setSystemDark(false)
	if lightW.theme != "light" || lightW.isDark() {
		t.Fatalf("OS change altered override: theme=%q isDark=%v", lightW.theme, lightW.isDark())
	}
	if _, ok := render(lightW).tt.Find("Switch to dark face"); !ok {
		t.Error("override matching OS should still be labelled Switch to dark face (not system default)")
	}
}

type imageData struct {
	pix []byte
	tt  *ui.Tester
}

func TestDarkModeChineseSystemDefaultLabels(t *testing.T) {
	w := &widget{lang: langZH, systemDark: false}
	w.toggleTheme()
	if got, want := w.themeLabel(), "切换到浅色表盘（跟随系统）"; got != want {
		t.Errorf("zh label = %q, want %q", got, want)
	}
	w.systemDark = true
	w.theme = "light"
	if got, want := w.themeLabel(), "切换到深色表盘（跟随系统）"; got != want {
		t.Errorf("zh label = %q, want %q", got, want)
	}
}
