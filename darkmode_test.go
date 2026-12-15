package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

// TestDarkModeFollowsArticleStateMachine mirrors the interactive demo from
// "Dark mode toggles: two states are enough": two visible states, three
// underlying states (system, light, dark), and an override is only added or
// removed on user interaction.
func TestDarkModeFollowsArticleStateMachine(t *testing.T) {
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

	// 1. OS light, nothing stored: follows the OS.
	check("start light system", false, "", "Switch to dark face")
	// 2. Toggle: target dark differs from the light OS, so it is stored.
	w.toggleTheme()
	check("pinned dark", true, "dark", "Switch to light face (system default)")
	if len(saved) != 1 || saved[0].Theme != "dark" {
		t.Fatalf("saved = %+v, want theme dark", saved)
	}
	// 3. OS switches to dark. The override now matches the OS but is kept,
	// and nothing is written.
	w.setSystemDark(true)
	check("OS dark matches override", true, "dark", "Switch to light face")
	if len(saved) != 1 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	// 4. OS switches back to light. The override still keeps the app dark.
	w.setSystemDark(false)
	check("OS light with dark override", true, "dark", "Switch to light face (system default)")
	if len(saved) != 1 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	// 5. Toggle: target light equals the OS light, so the override is removed
	// and the app follows the OS again.
	w.toggleTheme()
	check("returned to system", false, "", "Switch to dark face")
	if len(saved) != 2 || saved[1].Theme != "" {
		t.Fatalf("saved = %+v, want second save with no override", saved)
	}
	if !w.isDark() {
		// OS has changed to dark while no override is stored: follows it.
	}
	w.setSystemDark(true)
	check("system dark follows OS", true, "", "Switch to light face")
	if len(saved) != 2 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	// 6. OS dark, no override, toggle: target light differs, stored as light.
	w.toggleTheme()
	check("pinned light on dark OS", false, "light", "Switch to dark face (system default)")
	// OS turns light: override light now matches it, but stays stored.
	w.setSystemDark(false)
	check("OS light matches light override", false, "light", "Switch to dark face")
	if len(saved) != 3 {
		t.Fatalf("system change saved prefs: %+v", saved)
	}
	// Toggle back: target dark differs from the light OS, so pin dark (the
	// matching-with-system override was not silently dropped earlier).
	w.toggleTheme()
	check("dark pinned after OS light", true, "dark", "Switch to light face (system default)")
	// OS dark -> matches stored dark, override kept; toggle target light
	// differs from dark OS -> pins light.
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
	// With OS dark and no override, the default is dark and the label offers
	// switching to light.
	if !darkW.isDark() || darkW.theme != "" {
		t.Fatalf("system dark default: isDark=%v theme=%q", darkW.isDark(), darkW.theme)
	}
	if _, ok := dark.tt.Find("Switch to light face"); !ok {
		t.Error("system dark default should offer Switch to light face")
	}
	if _, ok := dark.tt.Find("Switch to dark face"); ok {
		t.Error("system dark default should not be labelled Switch to dark face")
	}

	// Live OS change with no override changes the rendered appearance.
	lightW.setSystemDark(true)
	changed := render(lightW)
	if !bytes.Equal(changed.pix, dark.pix) {
		t.Error("switching system to dark with no override did not render the dark face")
	}
	if _, ok := changed.tt.Find("Switch to light face"); !ok {
		t.Error("after system change to dark, label should offer light face")
	}

	// With a stored light override, OS changes never alter the shown theme
	// or remove the override.
	lightW.setSystemDark(true)
	lightW.toggleTheme() // system dark, current dark -> target light != system dark -> pin light
	if lightW.theme != "light" || lightW.isDark() {
		t.Fatalf("expected light override, got theme=%q isDark=%v", lightW.theme, lightW.isDark())
	}
	lightW.setSystemDark(false) // OS light now matches override; keep it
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
