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
	refreshed := 0
	w := &widget{
		face:         faceFlip,
		zone:         1,
		hour12:       true,
		systemDark:   false,
		pinnedPlaces: defaultPinnedPlaces(),
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() { refreshed++ },
	}
	check := func(step string, wantDark bool, wantTheme string, wantSaves int) {
		t.Helper()
		if got := w.isDark(); got != wantDark {
			t.Errorf("%s: isDark=%v, want %v", step, got, wantDark)
		}
		if w.theme != wantTheme {
			t.Errorf("%s: override=%q, want %q", step, w.theme, wantTheme)
		}
		if len(saved) != wantSaves {
			t.Fatalf("%s: saves=%d, want %d (%+v)", step, len(saved), wantSaves, saved)
		}
		if len(saved) > 0 && saved[len(saved)-1].Theme != wantTheme {
			t.Errorf("%s: saved theme=%q, want %q", step, saved[len(saved)-1].Theme, wantTheme)
		}
	}
	check("start light system", false, "", 0)
	w.setThemePreference("dark")
	check("dark override", true, "dark", 1)
	if refreshed != 1 {
		t.Errorf("after dark override: refresh=%d, want 1", refreshed)
	}
	first := saved[0]
	if first.Face != faceFlip || first.Zone != "shanghai" || !first.Hour12 || first.Theme != "dark" {
		t.Errorf("saved payload = %+v, want face flip, zone shanghai, hour12, theme dark", first)
	}
	w.setSystemDark(true)
	check("OS dark matches override", true, "dark", 1)
	w.setSystemDark(false)
	check("OS light with dark override", true, "dark", 1)
	w.setThemePreference("dark")
	check("same override saves nothing", true, "dark", 1)
	if refreshed != 1 {
		t.Errorf("unchanged theme refreshed: refresh=%d, want 1", refreshed)
	}
	w.setThemePreference("")
	check("returned to system", false, "", 2)
	w.setSystemDark(true)
	check("system dark follows OS", true, "", 2)
	w.setThemePreference("light")
	check("light override on dark OS", false, "light", 3)
	w.setSystemDark(false)
	check("OS light matches light override", false, "light", 3)
	w.setThemePreference(" Dark ")
	check("normalized dark override", true, "dark", 4)
	w.setThemePreference("light")
	check("light override", false, "light", 5)
	w.setSystemDark(true)
	check("OS dark with light override", false, "light", 5)
	w.setThemePreference("")
	check("back to system dark", true, "", 6)
	if len(saved) != 6 || saved[5].Theme != "" {
		t.Fatalf("saved = %+v, want 6 saves with final save having no override", saved)
	}
	if refreshed != 6 {
		t.Errorf("refreshes = %d, want 6", refreshed)
	}
}

func TestDarkModeSystemDefaultRendersWithoutOverride(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, clock.Belgrade)
	render := func(w *widget) []byte {
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		tt.Move(160, 200)
		tt.Frame()
		return append([]byte(nil), tt.Image().Pix...)
	}
	lightW := &widget{pinned: defaultPinned, systemDark: false}
	darkW := &widget{pinned: defaultPinned, systemDark: true}
	light := render(lightW)
	dark := render(darkW)
	if bytes.Equal(light, dark) {
		t.Fatal("system light and system dark render identical faces")
	}
	if !darkW.isDark() || darkW.theme != "" {
		t.Fatalf("system dark default: isDark=%v theme=%q", darkW.isDark(), darkW.theme)
	}
	lightW.setSystemDark(true)
	changed := render(lightW)
	if !bytes.Equal(changed, dark) {
		t.Error("switching system to dark with no override did not render the dark face")
	}
	if lightW.theme != "" {
		t.Fatalf("system change set override %q, want none", lightW.theme)
	}
	lightW.setThemePreference("light")
	if lightW.theme != "light" || lightW.isDark() {
		t.Fatalf("expected light override, got theme=%q isDark=%v", lightW.theme, lightW.isDark())
	}
	if !bytes.Equal(render(lightW), light) {
		t.Error("light override on dark system did not render the light face")
	}
	lightW.setSystemDark(false)
	if lightW.theme != "light" || lightW.isDark() {
		t.Fatalf("OS change altered override: theme=%q isDark=%v", lightW.theme, lightW.isDark())
	}
	darkW.setThemePreference("light")
	if darkW.isDark() || darkW.theme != "light" || !bytes.Equal(render(darkW), light) {
		t.Errorf("dark system with light override: isDark=%v theme=%q", darkW.isDark(), darkW.theme)
	}
	lightW.setThemePreference("dark")
	if !lightW.isDark() || lightW.theme != "dark" || !bytes.Equal(render(lightW), dark) {
		t.Errorf("light system with dark override: isDark=%v theme=%q", lightW.isDark(), lightW.theme)
	}
}

func TestDarkModeChineseSettingsLabels(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, lang: langZH, systemDark: false}
	panel := newSettingsTester(t, w, now)
	for _, label := range []string{"跟随系统", "浅色", "深色"} {
		if _, ok := panel.tt.Find(label); !ok {
			t.Errorf("Chinese settings panel missing theme choice %q", label)
		}
	}
	if err := panel.tt.Click("浅色"); err != nil {
		t.Fatalf("clicking 浅色: %v", err)
	}
	panel.tt.Frame()
	if panel.s.w.theme != "light" || w.theme != "" {
		t.Errorf("after 浅色: draft=%q desktop=%q, want draft light and desktop untouched", panel.s.w.theme, w.theme)
	}
	panel.click("保存")
	if w.theme != "light" || w.isDark() {
		t.Errorf("after saving 浅色: theme=%q isDark=%v, want light", w.theme, w.isDark())
	}
	if err := panel.tt.Click("跟随系统"); err != nil {
		t.Fatalf("clicking 跟随系统: %v", err)
	}
	panel.tt.Frame()
	if panel.s.w.theme != "" || w.theme != "light" {
		t.Errorf("after 跟随系统: draft=%q desktop=%q, want draft system and desktop still light", panel.s.w.theme, w.theme)
	}
	panel.click("保存")
	if w.theme != "" || w.isDark() {
		t.Errorf("after saving 跟随系统: theme=%q isDark=%v, want system light", w.theme, w.isDark())
	}
}
