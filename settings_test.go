package main

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSettingsWindowControls(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var saved []prefs
	updateCalls := 0
	var pinCalls []bool
	refreshCalls := 0
	w := &widget{
		pinned:          defaultPinned,
		lang:            langEN,
		updateAvailable: "0.3.0",
		saveLook:        func(p prefs) { saved = append(saved, p) },
		pin:             func(v bool) { pinCalls = append(pinCalls, v) },
		checkUpdate:     func() { updateCalls++ },
		refresh:         func() { refreshCalls++ },
	}
	s := &settingsWindow{w: w}
	tt := ui.NewTesterWith(s.view, settingsW, settingsH, ui.TesterOptions{Now: now})
	tt.Frame()
	labels := []string{
		"Settings", "Appearance", "Theme", "System", "Light", "Dark",
		"Clock", "Time format", "24-hour", "12-hour", "Always on top",
		"Updates", "Version " + currentAppVersion(), "Update available: v0.3.0",
		"Check for Updates", "Close",
	}
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("%q not found in settings window", label)
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > settingsW || r.Y+r.H > settingsH {
			t.Errorf("%q at %.1f..%.1f x %.1f..%.1f outside settings window", label, r.X, r.X+r.W, r.Y, r.Y+r.H)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
	// Theme is a tri-state choice in the separate settings panel: System,
	// Light, Dark. Each selection writes the matching override or clears it.
	click("Dark")
	if w.theme != "dark" || !w.isDark() {
		t.Errorf("after Dark: theme=%q isDark=%v", w.theme, w.isDark())
	}
	if len(saved) == 0 || saved[len(saved)-1].Theme != "dark" {
		t.Errorf("Dark did not save theme dark: %+v", saved)
	}
	click("Light")
	if w.theme != "light" || w.isDark() {
		t.Errorf("after Light: theme=%q isDark=%v", w.theme, w.isDark())
	}
	click("System")
	if w.theme != "" || w.isDark() {
		t.Errorf("after System: theme=%q isDark=%v, want system light", w.theme, w.isDark())
	}
	if saved[len(saved)-1].Theme != "" {
		t.Errorf("System should clear the theme override, saved=%+v", saved[len(saved)-1])
	}

	// Time format for the flip clock.
	click("12-hour")
	if !w.hour12 || !saved[len(saved)-1].Hour12 {
		t.Errorf("12-hour did not set hour12")
	}
	click("24-hour")
	if w.hour12 {
		t.Error("24-hour did not clear hour12")
	}
	// Always on top switch.
	click("Always on top: On")
	if w.pinned {
		t.Error("switch did not unpin")
	}
	if _, ok := tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	click("Always on top: Off")
	if !w.pinned {
		t.Error("switch did not re-pin")
	}
	if len(pinCalls) < 2 {
		t.Errorf("pin callback calls = %v, want at least two", pinCalls)
	}
	// Check for Updates opens the update flow.
	click("Check for Updates")
	if updateCalls != 1 {
		t.Errorf("update callback calls = %d, want 1", updateCalls)
	}
	if refreshCalls == 0 {
		t.Error("settings changes did not request a main window refresh")
	}
}

func TestSettingsWindowChinese(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, lang: langZH, updateAvailable: "0.3.0", checkUpdate: func() {}}
	s := &settingsWindow{w: w}
	tt := ui.NewTesterWith(s.view, settingsW, settingsH, ui.TesterOptions{Now: now})
	tt.Frame()
	for _, label := range []string{
		"设置", "外观", "主题", "跟随系统", "浅色", "深色",
		"时钟", "时间格式", "24 小时制", "12 小时制",
		"窗口置顶", "窗口置顶：开", "更新", "版本 " + currentAppVersion(),
		"有可用更新：v0.3.0", "检查更新", "关闭",
	} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("Chinese settings label %q not found", label)
		}
	}
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("clicking 深色: %v", err)
	}
	tt.Frame()
	if w.theme != "dark" {
		t.Errorf("theme = %q, want dark after Chinese 深色", w.theme)
	}

}

func TestSettingsLanguageAndStartup(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var saved []prefs
	loginOn := false
	var loginCalls []bool
	loginFail := false
	w := &widget{
		pinned:     defaultPinned,
		lang:       langEN,
		systemLang: langEN,
		langPref:   "",
		saveLook:   func(p prefs) { saved = append(saved, p) },
		loginOpen:  func() bool { return loginOn },
		loginSet: func(v bool) error {
			loginCalls = append(loginCalls, v)
			if loginFail {
				return errTestLogin
			}
			loginOn = v
			return nil
		},
	}
	s := &settingsWindow{w: w}
	tt := ui.NewTesterWith(s.view, settingsW, settingsH, ui.TesterOptions{Now: now})
	tt.Frame()
	for _, label := range []string{"Language", "System language", "English", "简体中文", "Start with Windows", "Start with Windows: Off", "Open Releases"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("settings label %q not found", label)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
	click("English")
	if w.lang != langEN || w.langPref != "en" || saved[len(saved)-1].Language != "en" {
		t.Errorf("English choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	click("简体中文")
	if w.lang != langZH || w.langPref != "zh-Hans" || saved[len(saved)-1].Language != "zh-Hans" {
		t.Errorf("Chinese choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	if _, ok := tt.Find("语言"); !ok {
		t.Error("settings window did not relocalize to Chinese")
	}
	if _, ok := tt.Find("随 Windows 启动：关"); !ok {
		t.Error("Chinese startup toggle label not found")
	}
	if _, ok := tt.Find("打开发布页"); !ok {
		t.Error("Chinese Open Releases button not found")
	}
	// System language returns to the system-resolved language (English here).
	click("跟随系统语言")
	if w.lang != langEN || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	// Start with Windows toggle calls the OS login-item setter and reflects state.
	click("Start with Windows: Off")
	if !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	if _, ok := tt.Find("Start with Windows: On"); !ok {
		t.Error("startup toggle label did not switch to On")
	}
	click("Start with Windows: On")
	if w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	// A failure from the OS keeps the old state and shows the hint.
	loginFail = true
	click("Start with Windows: Off")
	if w.startAtLogin || !w.loginErr {
		t.Errorf("login failure: startAtLogin=%v loginErr=%v, want unchanged state and error", w.startAtLogin, w.loginErr)
	}
	if _, ok := tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
}

func TestSettingsWindowUpToDateStatus(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, lang: langEN}
	s := &settingsWindow{w: w}
	tt := ui.NewTesterWith(s.view, settingsW, settingsH, ui.TesterOptions{Now: now})
	tt.Frame()
	if _, ok := tt.Find("You're up to date."); !ok {
		t.Error("up-to-date status not shown when no update is available")
	}
}

var errTestLogin = errors.New("startup entry unavailable")
