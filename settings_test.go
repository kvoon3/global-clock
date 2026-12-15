package main

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func assertSettingsLabelsInside(t *testing.T, tt *ui.Tester, labels []string, width, height float32) {
	t.Helper()
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("%q not found in settings panel", label)
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > width || r.Y+r.H > height {
			t.Errorf("%q at %.1f..%.1f x %.1f..%.1f outside %.0fx%.0f settings panel", label, r.X, r.X+r.W, r.Y, r.Y+r.H, width, height)
		}
	}
}

func TestSettingsPanelClassicFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	var saved []prefs
	updateCalls := 0
	pinCh := make(chan bool, 4)
	refreshCalls := 0
	loginOn := false
	var loginCalls []bool
	loginFail := false
	host := &fakeDropdownHost{}
	w := &widget{
		pinned:          defaultPinned,
		face:            faceClassic,
		lang:            langEN,
		systemLang:      langEN,
		updateAvailable: "0.3.0",
		menuHost:        host,
		saveLook:        func(p prefs) { saved = append(saved, p) },
		pin:             func(v bool) { pinCh <- v },
		checkUpdate:     func() { updateCalls++ },
		refresh:         func() { refreshCalls++ },
		loginOpen:       func() bool { return loginOn },
		loginSet: func(v bool) error {
			loginCalls = append(loginCalls, v)
			if loginFail {
				return errTestLogin
			}
			loginOn = v
			return nil
		},
	}
	width, height := w.dropdownPanelSize(dropdownSettings)
	if width != 344 || height != 380 {
		t.Fatalf("classic settings panel size = %dx%d, want 344x380", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "Appearance", "Theme", "System", "Light", "Dark",
		"Language", "System language", "English", "简体中文",
		"Clock", "Time format", "24-hour", "12-hour", "Always on top",
		"Always on top: On", "Start with Windows", "Start with Windows: Off",
		"Updates", "Version " + currentAppVersion(), "Update available: v0.3.0",
		"Check for Updates", "Open Releases",
	}, float32(width), float32(height))
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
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
	if saved[len(saved)-1].Theme != "light" {
		t.Errorf("Light did not save theme light: %+v", saved[len(saved)-1])
	}
	click("System")
	if w.theme != "" || w.isDark() {
		t.Errorf("after System: theme=%q isDark=%v, want system light", w.theme, w.isDark())
	}
	if saved[len(saved)-1].Theme != "" {
		t.Errorf("System should clear the theme override, saved=%+v", saved[len(saved)-1])
	}
	click("12-hour")
	if !w.hour12 || !saved[len(saved)-1].Hour12 {
		t.Errorf("12-hour did not set hour12: hour12=%v saved=%+v", w.hour12, saved[len(saved)-1])
	}
	click("24-hour")
	if w.hour12 || saved[len(saved)-1].Hour12 {
		t.Errorf("24-hour did not clear hour12: hour12=%v saved=%+v", w.hour12, saved[len(saved)-1])
	}
	click("Always on top: On")
	if w.pinned {
		t.Error("switch did not unpin")
	}
	if _, ok := tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	select {
	case v := <-pinCh:
		if v {
			t.Error("pin callback got true after unpin, want false")
		}
	case <-time.After(time.Second):
		t.Error("pin callback was not called")
	}
	click("Always on top: Off")
	if !w.pinned {
		t.Error("switch did not re-pin")
	}
	if _, ok := tt.Find("Always on top: On"); !ok {
		t.Error("switch label did not update back to Always on top: On")
	}
	select {
	case v := <-pinCh:
		if !v {
			t.Error("pin callback got false after re-pin, want true")
		}
	case <-time.After(time.Second):
		t.Error("pin callback was not called on re-pin")
	}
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
	loginFail = true
	click("Start with Windows: Off")
	if w.startAtLogin || !w.loginErr {
		t.Errorf("login failure: startAtLogin=%v loginErr=%v, want unchanged state and error", w.startAtLogin, w.loginErr)
	}
	if _, ok := tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	click("English")
	if w.lang != langEN || w.langPref != "en" || saved[len(saved)-1].Language != "en" {
		t.Errorf("English choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	click("System language")
	if w.lang != langEN || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	click("简体中文")
	if w.lang != langZH || w.langPref != "zh-Hans" || saved[len(saved)-1].Language != "zh-Hans" {
		t.Errorf("Chinese choice: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	if _, ok := tt.Find("设置"); !ok {
		t.Error("settings panel did not relocalize to Chinese")
	}
	click("跟随系统语言")
	if w.lang != langEN || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language choice after Chinese: lang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	if _, ok := tt.Find("Settings"); !ok {
		t.Error("settings panel did not relocalize back to English")
	}
	click("Check for Updates")
	if updateCalls != 1 {
		t.Errorf("update callback calls = %d, want 1", updateCalls)
	}
	if refreshCalls == 0 {
		t.Error("settings changes did not request a main window refresh")
	}
	if host.refreshes == 0 {
		t.Error("settings changes did not refresh the open dropdown")
	}
}

func TestSettingsPanelHandwritingFaces(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		face int
	}{
		{"handwritten", faceHandwritten},
		{"script", faceScript},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := &fakeDropdownHost{}
			var saved []prefs
			w := &widget{
				pinned:   defaultPinned,
				face:     tc.face,
				lang:     langEN,
				menuHost: host,
				saveLook: func(p prefs) { saved = append(saved, p) },
			}
			width, height := w.dropdownPanelSize(dropdownSettings)
			if width != 344 || height != 600 {
				t.Fatalf("%s settings panel size = %dx%d, want 344x600", tc.name, width, height)
			}
			tt := dropdownPanelTester(t, w, dropdownSettings, now)
			assertSettingsLabelsInside(t, tt, []string{
				"Settings", "Appearance", "Theme", "System", "Light", "Dark",
				"Handwriting", "Used by the handwritten faces.", "System script",
				"Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico",
				"Clock", "Time format", "24-hour", "12-hour", "Always on top",
				"Updates", "Version " + currentAppVersion(), "You're up to date.",
				"Check for Updates", "Open Releases",
			}, float32(width), float32(height))
			if err := tt.Click("Caveat"); err != nil {
				t.Fatalf("clicking Caveat: %v", err)
			}
			tt.Frame()
			if w.handFont != "caveat" {
				t.Errorf("handFont = %q after Caveat, want caveat", w.handFont)
			}
			if len(saved) == 0 || saved[len(saved)-1].Font != "caveat" {
				t.Errorf("saved = %+v, want font caveat", saved)
			}
			if host.refreshes == 0 {
				t.Error("choosing a font did not refresh the open dropdown")
			}
			if err := tt.Click("System script"); err != nil {
				t.Fatalf("clicking System script: %v", err)
			}
			tt.Frame()
			if w.handFont != "" {
				t.Errorf("handFont = %q after System script, want empty", w.handFont)
			}
			if saved[len(saved)-1].Font != "" {
				t.Errorf("saved font = %q after System script, want empty", saved[len(saved)-1].Font)
			}
			if err := tt.Click("Dark"); err != nil {
				t.Fatalf("clicking Dark: %v", err)
			}
			tt.Frame()
			if w.theme != "dark" {
				t.Errorf("theme = %q after Dark, want dark", w.theme)
			}
		})
	}
}

func TestSettingsPanelHidesHandwritingOnOtherFaces(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	for _, face := range []int{faceClassic, faceFlip} {
		w := &widget{pinned: defaultPinned, face: face, lang: langEN}
		width, height := w.dropdownPanelSize(dropdownSettings)
		if width != 344 || height != 380 {
			t.Errorf("face %d settings panel size = %dx%d, want 344x380", face, width, height)
		}
		tt := dropdownPanelTester(t, w, dropdownSettings, now)
		for _, label := range []string{"Handwriting", "System script", "Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico"} {
			if _, ok := tt.Find(label); ok {
				t.Errorf("face %d settings panel shows %q", face, label)
			}
		}
		if _, ok := tt.Find("Clock"); !ok {
			t.Errorf("face %d settings panel missing Clock section", face)
		}
	}
}

func TestSettingsPanelChinese(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{
		pinned:          defaultPinned,
		face:            faceHandwritten,
		lang:            langZH,
		updateAvailable: "0.3.0",
		checkUpdate:     func() {},
	}
	width, height := w.dropdownPanelSize(dropdownSettings)
	if width != 344 || height != 600 {
		t.Fatalf("Chinese handwritten settings panel size = %dx%d, want 344x600", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"设置", "外观", "主题", "跟随系统", "浅色", "深色",
		"语言", "跟随系统语言", "English", "简体中文",
		"手写字体", "用于手写表盘和手写文字。", "系统手写", "Caveat", "Pacifico",
		"时钟", "时间格式", "24 小时制", "12 小时制", "窗口置顶", "窗口置顶：开",
		"随 Windows 启动", "随 Windows 启动：关",
		"更新", "版本 " + currentAppVersion(), "有可用更新：v0.3.0",
		"检查更新", "打开发布页",
	}, float32(width), float32(height))
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("clicking 深色: %v", err)
	}
	tt.Frame()
	if w.theme != "dark" {
		t.Errorf("theme = %q, want dark after Chinese 深色", w.theme)
	}
	if err := tt.Click("Caveat"); err != nil {
		t.Fatalf("clicking Caveat: %v", err)
	}
	tt.Frame()
	if w.handFont != "caveat" {
		t.Errorf("handFont = %q, want caveat after Chinese Caveat", w.handFont)
	}
}

func TestSettingsPanelUpToDateStatus(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	if _, ok := tt.Find("You're up to date."); !ok {
		t.Error("up-to-date status not shown when no update is available")
	}
}

var errTestLogin = errors.New("startup entry unavailable")
