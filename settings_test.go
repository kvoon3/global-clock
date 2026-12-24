package main

import (
	"bytes"
	"errors"
	"image"
	"math"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var errTestLogin = errors.New("startup entry unavailable")

type fakeEyedropPreview struct {
	mu     sync.Mutex
	frames []eyedropPreviewFrame
	closes int
}

func (f *fakeEyedropPreview) update(frame eyedropPreviewFrame) {
	f.mu.Lock()
	f.frames = append(f.frames, frame)
	f.mu.Unlock()
}

func (f *fakeEyedropPreview) close() {
	f.mu.Lock()
	f.closes++
	f.mu.Unlock()
}

func (f *fakeEyedropPreview) framesSnapshot() []eyedropPreviewFrame {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]eyedropPreviewFrame(nil), f.frames...)
}

func (f *fakeEyedropPreview) closeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closes
}

func syntheticEyedropFrame(center ui.Color) eyedropPreviewFrame {
	var grid [11][11]ui.Color
	for y := 0; y < 11; y++ {
		for x := 0; x < 11; x++ {
			grid[y][x] = ui.RGB(uint8(10+x*20), uint8(20+y*18), 180)
		}
	}
	grid[5][5] = center
	return eyedropPreviewFrame{X: 640, Y: 360, Center: center, Grid: grid}
}

func defaultSettingsNow() time.Time {
	return time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
}

type settingsTester struct {
	t      *testing.T
	w      *widget
	s      *settingsWindow
	tt     *ui.Tester
	width  int
	height int
}

func settleSettings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 10 && tt.FramePending(); i++ {
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	if tt.FramePending() {
		t.Fatal("settings animation did not settle")
	}
}

var settingsTestWorkArea = mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1080}

func newSettingsTesterAt(t *testing.T, w *widget, width, height int, now time.Time) *settingsTester {
	t.Helper()
	s := newSettingsWindow(w, nil)
	w.settingsWin = s
	tt := ui.NewTesterWith(s.view, width, height, ui.TesterOptions{Now: now})
	tt.Frame()
	settleSettings(t, tt)
	return &settingsTester{t: t, w: w, s: s, tt: tt, width: width, height: height}
}

func newSettingsTester(t *testing.T, w *widget, times ...time.Time) *settingsTester {
	t.Helper()
	now := defaultSettingsNow()
	if len(times) > 0 && !times[0].IsZero() {
		now = times[0]
	}
	return newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
}

func (st *settingsTester) syncSize() {}

func (st *settingsTester) frame() {
	st.syncSize()
	st.tt.Frame()
}

func (st *settingsTester) settle() {
	settleSettings(st.t, st.tt)
}

func (st *settingsTester) click(label string) {
	st.t.Helper()
	if err := st.tt.Click(label); err != nil {
		st.t.Fatalf("clicking %q: %v", label, err)
	}
	st.syncSize()
	st.tt.Frame()
}

func (st *settingsTester) switchTab(label string) {
	st.t.Helper()
	if err := st.tt.Click(label); err != nil {
		st.t.Fatalf("clicking tab %q: %v", label, err)
	}
	st.syncSize()
	st.tt.Frame()
	settleSettings(st.t, st.tt)
}

func assertSettingsLabelsInside(t *testing.T, tt *ui.Tester, labels []string, width, height int) {
	t.Helper()
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Errorf("%q not found in settings panel", label)
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > float32(width) || r.Y+r.H > float32(height) {
			t.Errorf("%q at %.1f..%.1f x %.1f..%.1f outside %dx%d settings panel", label, r.X, r.X+r.W, r.Y, r.Y+r.H, width, height)
		}
	}
}

func countSettingsText(tt *ui.Tester, text string) int {
	n := 0
	for _, label := range tt.Texts() {
		if label == text {
			n++
		}
	}
	return n
}

func TestSettingsGeneralTab(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	pinCh := make(chan bool, 4)
	refreshCalls := 0
	loginOn := false
	var loginCalls []bool
	loginFail := false
	w := &widget{
		pinned:          defaultPinned,
		face:            faceClassic,
		lang:            langEN,
		systemLang:      langEN,
		updateAvailable: "0.3.0",
		saveLook:        func(p prefs) { saved = append(saved, p) },
		pin:             func(v bool) { pinCh <- v },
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
	st := newSettingsTester(t, w, now)
	st.switchTab("General")
	tt := st.tt
	d := st.s.w
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "General", "Clock", "Face", "About", "Minimize", "Fullscreen", "Close",
		"Appearance", "Theme", "System", "Light", "Dark",
		"Language", "System language", "English", "简体中文",
	}, st.width, st.height)
	for _, label := range []string{
		"Time zone", "Time format", "24-hour", "Always on top", "Start with Windows",
		"No background", "Handwriting", "Text color", "No image", "Choose Image…", "Updates", "Check for Updates",
	} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("General tab shows %q, want that only on other tabs", label)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
	click("Dark")
	if d.theme != "dark" || w.theme != "dark" {
		t.Errorf("after Dark: draft=%q desktop=%q, want both dark immediately", d.theme, w.theme)
	}
	if len(saved) != 1 || saved[0].Theme != "dark" {
		t.Errorf("Dark persisted %+v, want one dark record immediately", saved)
	}
	click("Light")
	if d.theme != "light" || w.theme != "light" || len(saved) != 2 || saved[1].Theme != "light" {
		t.Errorf("after Light: draft=%q desktop=%q saved=%+v", d.theme, w.theme, saved)
	}
	click("System")
	if d.theme != "" || w.theme != "" || len(saved) != 3 || saved[2].Theme != "" {
		t.Errorf("after System: draft=%q desktop=%q saved=%+v", d.theme, w.theme, saved)
	}
	if refreshCalls == 0 {
		t.Error("immediate appearance changes did not refresh main window")
	}
	if _, ok := tt.Find("Save"); !ok {
		t.Error("Save button missing from footer")
	}
	st.switchTab("Clock")
	if _, ok := tt.Find("Appearance"); ok {
		t.Error("Clock tab shows the Appearance section")
	}
	assertSettingsLabelsInside(t, tt, []string{
		"Clock", "Time zone", "Serbia · Belgrade", "Change Time Zone…", "Time format", "24-hour", "12-hour", "Always on top",
		"Always on top: On", "Start with Windows", "Start with Windows: Off",
	}, st.width, st.height)
	click("12-hour")
	if !d.hour12 || !w.hour12 || len(saved) != 4 || !saved[3].Hour12 {
		t.Errorf("12-hour: draft=%v desktop=%v saved=%+v, want immediate true", d.hour12, w.hour12, saved)
	}
	click("24-hour")
	if d.hour12 || w.hour12 || len(saved) != 5 || saved[4].Hour12 {
		t.Errorf("24-hour: draft=%v desktop=%v saved=%+v", d.hour12, w.hour12, saved)
	}
	click("Always on top: On")
	waitPinCall(t, pinCh, false)
	if d.pinned || w.pinned {
		t.Errorf("Always on top: draft=%v desktop=%v, want both false immediately", d.pinned, w.pinned)
	}
	if _, ok := tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	click("Always on top: Off")
	waitPinCall(t, pinCh, true)
	if !d.pinned || !w.pinned {
		t.Errorf("Always on top back: draft=%v desktop=%v, want both true", d.pinned, w.pinned)
	}
	click("Start with Windows: Off")
	if !d.startAtLogin || !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on: draft=%v desktop=%v loginOn=%v calls=%v, want immediate", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	if _, ok := tt.Find("Start with Windows: On"); !ok {
		t.Error("startup toggle label did not switch to On immediately")
	}
	click("Start with Windows: On")
	if d.startAtLogin || w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off: draft=%v desktop=%v loginOn=%v calls=%v, want immediate", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	loginFail = true
	click("Start with Windows: Off")
	if w.startAtLogin || !d.loginErr || !w.loginErr {
		t.Errorf("login failure: desktop=%v draftErr=%v desktopErr=%v, want false with error", w.startAtLogin, d.loginErr, w.loginErr)
	}
	if _, ok := tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	loginFail = false
	click("Start with Windows: Off")
	if !w.startAtLogin || !loginOn || len(loginCalls) != 4 || !loginCalls[3] || d.loginErr || w.loginErr {
		t.Errorf("startup retry: desktop=%v loginOn=%v calls=%v errs=%v/%v", w.startAtLogin, loginOn, loginCalls, d.loginErr, w.loginErr)
	}
	if _, ok := tt.Find("Couldn't change the startup setting."); ok {
		t.Error("startup failure hint stayed after successful retry")
	}
	st.switchTab("General")
	click("English")
	if d.lang != langEN || d.langPref != "en" || w.langPref != "en" || w.lang != langEN {
		t.Errorf("English choice: draft=(%q,%q) desktop=(%q,%q), want immediate en", d.lang, d.langPref, w.lang, w.langPref)
	}
	if saved[len(saved)-1].Language != "en" {
		t.Errorf("English not persisted immediately: %+v", saved[len(saved)-1])
	}
	click("System language")
	if d.lang != langEN || d.langPref != "" || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language: draft=(%q,%q) desktopPref=%q saved=%+v", d.lang, d.langPref, w.langPref, saved[len(saved)-1])
	}
	click("简体中文")
	if d.lang != langZH || d.langPref != "zh-Hans" || w.lang != langZH || w.langPref != "zh-Hans" {
		t.Errorf("Chinese choice: draft=(%q,%q) desktop=(%q,%q)", d.lang, d.langPref, w.lang, w.langPref)
	}
	if saved[len(saved)-1].Language != "zh-Hans" {
		t.Errorf("Chinese not persisted immediately: %+v", saved[len(saved)-1])
	}
	if _, ok := tt.Find("设置"); !ok {
		t.Error("settings panel did not relocalize to Chinese immediately")
	}
	for _, label := range []string{"通用", "时钟", "表盘", "关于", "最小化", "全屏", "关闭"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("Chinese settings panel missing %q", label)
		}
	}
	click("跟随系统语言")
	if d.lang != langEN || d.langPref != "" || w.lang != langEN || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language after Chinese: draft=(%q,%q) desktop=(%q,%q) saved=%+v", d.lang, d.langPref, w.lang, w.langPref, saved[len(saved)-1])
	}
	if _, ok := tt.Find("Settings"); !ok {
		t.Error("settings panel did not relocalize back to English")
	}
}

func TestSettingsChineseTabs(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:          defaultPinned,
		face:            faceHandwritten,
		lang:            langZH,
		systemLang:      langZH,
		updateAvailable: "0.3.0",
		checkUpdate:     func() {},
	}
	st := newSettingsTester(t, w, now)
	d := st.s.w
	st.switchTab("通用")
	assertSettingsLabelsInside(t, st.tt, []string{
		"设置", "通用", "时钟", "表盘", "关于", "最小化", "全屏", "关闭",
		"外观", "主题", "跟随系统", "浅色", "深色",
		"语言", "跟随系统语言", "English", "简体中文",
	}, st.width, st.height)
	about, ok := st.tt.Find("关于")
	if !ok {
		t.Fatal("关于 tab not found")
	}
	aboutCenter := about.Y + about.H/2
	if want := float32(st.height) - settingsPad - settingsSidebarPad - settingsTabItemH/2; math.Abs(float64(aboutCenter-want)) > 3 {
		t.Errorf("关于 tab center y = %.1f, want bottom row center %.1f", aboutCenter, want)
	}
	st.click("深色")
	if d.theme != "dark" || w.theme != "dark" {
		t.Errorf("theme draft=%q desktop=%q, want immediate dark", d.theme, w.theme)
	}
	st.switchTab("时钟")
	assertSettingsLabelsInside(t, st.tt, []string{
		"时区", "塞尔维亚 · 贝尔格莱德", "更改时区…", "决定时钟的本地时间与四时轮转。",
		"时间格式", "24 小时制", "12 小时制", "窗口置顶", "窗口置顶：开",
		"随 Windows 启动", "随 Windows 启动：关",
	}, st.width, st.height)
	st.switchTab("表盘")
	assertSettingsLabelsInside(t, st.tt, []string{
		"预览", "表盘样式", "经典表盘", "手写表盘", "翻页时钟", "手写文字",
	}, st.width, st.height)
	for _, label := range []string{"手写字体", "用于手写表盘和手写文字。", "系统手写", "Caveat", "Pacifico"} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "Caveat")
	st.click("Caveat")
	st.settle()
	if d.handFont != "caveat" || w.handFont != "" {
		t.Errorf("handFont draft=%q desktop=%q, want caveat draft only", d.handFont, w.handFont)
	}
	if hasLabel(st.tt, "背景图片") || hasLabel(st.tt, "选择图片…") {
		t.Error("handwritten Face tab shows background settings")
	}
	st.click("保存")
	if w.handFont != "caveat" {
		t.Errorf("handFont = %q after Chinese Caveat Save, want caveat", w.handFont)
	}
	st.switchTab("关于")
	assertSettingsLabelsInside(t, st.tt, []string{
		"更新", "版本 " + currentAppVersion(), "有可用更新：v0.3.0",
		"启动后自动检查，之后每天检查一次。", "安装更新", "打开发布页",
	}, st.width, st.height)
	zw := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langZH,
		systemLang:   langZH,
		wallpapers:   defaultFaceWallpapers(),
		gallery:      &onlineGallery{list: func(int) ([]onlinePhoto, error) { return nil, nil }, cacheDir: t.TempDir()},
	}
	zst := newSettingsTester(t, zw, now)
	zd := zst.s.w
	assertSettingsLabelsInside(t, zst.tt, []string{
		"设置", "通用", "时钟", "表盘", "关于",
	}, zst.width, zst.height)
	zst.switchTab("表盘")
	for _, label := range []string{
		"文字颜色", "纯色", "渐变", "液态玻璃", "黑白", "白色", "黑色", "灰色", "红色", "橙色", "黄色", "绿色", "青色", "蓝色", "紫色", "粉色", "自定义…",
	} {
		bringFaceLabelIntoView(zst, label)
	}
	bringFaceLabelIntoView(zst, "自定义…")
	zst.click("自定义…")
	zst.settle()
	assertSettingsLabelsInside(t, zst.tt, []string{"返回", "完成", "从屏幕吸色", "文字颜色"}, zst.width, zst.height)
	for _, label := range []string{"未设置", "选择图片…", "黑白"} {
		if _, ok := zst.tt.Find(label); ok {
			t.Errorf("Chinese picker view shows palette label %q", label)
		}
	}
	_ = zd
}

func TestSettingsHandwritingTabFaces(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	for _, tc := range []struct {
		name string
		face int
	}{
		{"handwritten", faceHandwritten},
		{"script", faceScript},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var saved []prefs
			w := &widget{
				pinned:       defaultPinned,
				pinnedPlaces: defaultPinnedPlaces(),
				face:         tc.face,
				lang:         langEN,
				systemLang:   langEN,
				now:          fixed,
				wallpapers:   defaultFaceWallpapers(),
				saveLook:     func(p prefs) { saved = append(saved, p) },
			}
			st := newSettingsTester(t, w, now)
			draft := faceDraftForTest(st)
			st.switchTab("Face")
			assertSettingsLabelsInside(t, st.tt, []string{
				"Settings", "General", "Clock", "Face", "About",
				"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
			}, st.width, st.height)
			if hasLabel(st.tt, "Appearance") {
				t.Errorf("%s Face tab shows General tab content", tc.name)
			}
			if tc.face == faceHandwritten {
				for _, label := range []string{"Background", "This background belongs to the selected face only.", "No image", "No background", "Choose Image…", "Dynamic", "Online gallery", "Online image cache"} {
					if hasLabel(st.tt, label) {
						t.Errorf("handwritten Face tab shows background label %q, want none", label)
					}
				}
			} else {
				assertSettingsLabelsInside(t, st.tt, []string{"Style", "Background"}, st.width, st.height)
				selectFaceSubtab(t, st, "Background")
				for _, label := range []string{"This background belongs to the selected face only.", "No image", "No background", "Choose Image…"} {
					bringFaceLabelIntoView(st, label)
					if !hasLabel(st.tt, label) {
						t.Errorf("script Background tab missing %q", label)
					}
				}
				selectFaceSubtab(t, st, "Style")
			}
			for _, label := range []string{
				"Handwriting", "Used by the handwritten faces.", "System script",
				"Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico",
			} {
				bringFaceLabelIntoView(st, label)
			}
			if tc.face == faceScript {
				for _, label := range []string{"Text color", "Solid", "Gradient", "Liquid Glass", "Black / White", "Custom…"} {
					bringFaceLabelIntoView(st, label)
				}
			} else {
				for _, label := range []string{"Text color", "Black / White", "Custom…"} {
					if hasLabel(st.tt, label) {
						t.Errorf("%s Face tab shows %q, want text color only on script face", tc.name, label)
					}
				}
			}
			bringFaceLabelIntoView(st, "Caveat")
			st.click("Caveat")
			st.settle()
			if draft.handFont != "caveat" || w.handFont != "" {
				t.Errorf("after Caveat draft=%q base=%q, want caveat on draft only", draft.handFont, w.handFont)
			}
			if len(saved) != 0 {
				t.Errorf("saved = %+v after Caveat, want no save before Save", saved)
			}
			bringFaceLabelIntoView(st, "System script")
			st.click("System script")
			st.settle()
			if draft.handFont != "" || len(saved) != 0 {
				t.Errorf("after System script: draft=%q saved=%+v", draft.handFont, saved)
			}
			bringFaceLabelIntoView(st, "Caveat")
			st.click("Caveat")
			st.settle()
			st.click("Save")
			st.settle()
			if len(saved) != 1 || saved[0].Font != "caveat" || w.handFont != "caveat" {
				t.Errorf("saved=%+v baseFont=%q after Save, want caveat", saved, w.handFont)
			}
			if _, ok := st.tt.Find("Remove"); ok {
				t.Errorf("%s Face tab shows Remove", tc.name)
			}
			st.switchTab("General")
			st.click("Dark")
			st.settle()
			if draft.theme != "dark" || w.theme != "dark" || len(saved) != 2 || saved[1].Theme != "dark" {
				t.Errorf("theme draft=%q base=%q saved=%+v after Dark, want immediate", draft.theme, w.theme, saved)
			}
		})
	}
}

func TestSettingsTabsHideHandwritingOnOtherFaces(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	for _, face := range []int{faceClassic, faceFlip} {
		w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), face: face, lang: langEN, now: fixed, wallpapers: defaultFaceWallpapers()}
		st := newSettingsTester(t, w, now)
		st.switchTab("General")
		for _, label := range []string{"Handwriting", "System script", "Caveat", "Text color", "Black / White", "Custom…", "Preview", "Face style"} {
			if hasLabel(st.tt, label) {
				t.Errorf("face %d General tab shows %q", face, label)
			}
		}
		assertSettingsLabelsInside(t, st.tt, []string{"General", "Clock", "Face", "About"}, st.width, st.height)
		st.switchTab("Clock")
		for _, label := range []string{"Handwriting", "Caveat", "Text color", "Preview", "Face style", "No background"} {
			if hasLabel(st.tt, label) {
				t.Errorf("face %d Clock tab shows %q", face, label)
			}
		}
		assertSettingsLabelsInside(t, st.tt, []string{"Time format", "24-hour", "12-hour"}, st.width, st.height)
		st.switchTab("Face")
		for _, label := range []string{"Handwriting", "System script", "Caveat", "Text color", "Black / White", "Custom…"} {
			if hasLabel(st.tt, label) {
				t.Errorf("face %d Face tab shows %q, want style controls only for faces that use them", face, label)
			}
		}
		assertSettingsLabelsInside(t, st.tt, []string{
			"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
		}, st.width, st.height)
		if face == faceClassic {
			for _, label := range []string{"Background", "This background belongs to the selected face only.", "No image", "No background", "Choose Image…", "Dynamic", "Online gallery", "Online image cache"} {
				if hasLabel(st.tt, label) {
					t.Errorf("classic Face tab shows background label %q, want none", label)
				}
			}
		} else {
			selectFaceSubtab(t, st, "Background")
			for _, label := range []string{"This background belongs to the selected face only.", "No image", "No background", "Choose Image…"} {
				bringFaceLabelIntoView(st, label)
				if !hasLabel(st.tt, label) {
					t.Errorf("flip Background tab missing %q", label)
				}
			}
		}
		if _, ok := st.tt.Find("Remove"); ok {
			t.Errorf("face %d Face tab shows Remove", face)
		}
	}
}

func TestSettingsAboutTab(t *testing.T) {
	now := defaultSettingsNow()
	updateCalls := 0
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, checkUpdate: func() { updateCalls++ }}
	st := newSettingsTester(t, w, now)
	st.switchTab("About")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Settings", "General", "Clock", "Face", "About",
		"Updates", "Version " + currentAppVersion(), "You're up to date.",
		"Checks automatically after launch and once a day.",
		"Check for Updates", "Open Releases", "Open GitHub repository", "What's New",
	}, st.width, st.height)
	for _, label := range []string{"Appearance", "No image", "No background", "Handwriting", "Time format"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("About tab shows %q, want that only on other tabs", label)
		}
	}
	st.click("Check for Updates")
	if updateCalls != 1 {
		t.Errorf("update callback calls = %d, want 1", updateCalls)
	}
	st.s.w.updateAvailable = "0.3.0"
	st.frame()
	if _, ok := st.tt.Find("Update available: v0.3.0"); !ok {
		t.Error("About tab does not show update available status")
	}
	if _, ok := st.tt.Find("You're up to date."); ok {
		t.Error("About tab still shows up to date when an update is available")
	}
}

func TestGitHubButtonInAboutTab(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	st.switchTab("About")
	gh, ok := st.tt.Find("Open GitHub repository")
	if !ok {
		t.Fatal("About tab missing the GitHub repository button")
	}
	if gh.W != settingsButtonH || gh.H != settingsButtonH {
		t.Errorf("GitHub button = %.0fx%.0f, want %dx%d", gh.W, gh.H, settingsButtonH, settingsButtonH)
	}
	rel, ok := st.tt.Find("Open Releases")
	if !ok {
		t.Fatal("About tab missing the Open Releases button")
	}
	if gh.X < rel.X+rel.W {
		t.Errorf("GitHub button at %.1f is not right of Open Releases at %.1f..%.1f", gh.X, rel.X, rel.X+rel.W)
	}
	if gh.Y > rel.Y || rel.Y+rel.H > gh.Y+gh.H {
		t.Errorf("GitHub button row %.1f..%.1f does not share the row with Open Releases text at %.1f..%.1f", gh.Y, gh.Y+gh.H, rel.Y, rel.Y+rel.H)
	}
	updates, ok := st.tt.Find("Updates")
	if !ok {
		t.Fatal("About tab missing the Updates section title")
	}
	if gh.Y < updates.Y || gh.X+gh.W > float32(st.width) || gh.Y+gh.H > float32(st.height) {
		t.Errorf("GitHub button %.1f..%.1f x %.1f..%.1f outside the Updates section bounds", gh.X, gh.X+gh.W, gh.Y, gh.Y+gh.H)
	}
	wn, ok := st.tt.Find("What's New")
	if !ok {
		t.Fatal("About tab missing the What's New reopen button")
	}
	if wn.Y <= gh.Y+gh.H {
		t.Errorf("What's New button Y = %.1f, want below the button row ending at %.1f", wn.Y, gh.Y+gh.H)
	}
	whatsNewCalls := 0
	st.s.w.openWhatsNew = func() { whatsNewCalls++ }
	st.click("What's New")
	if whatsNewCalls != 1 {
		t.Errorf("openWhatsNew calls = %d, want 1", whatsNewCalls)
	}
	if githubIcon == nil {
		t.Fatal("embedded GitHub icon did not parse")
	}
}

func brightRingPixels(img image.Image, r ui.Rect) int {
	cx := int(math.Round(float64(r.X + r.W/2)))
	cy := int(math.Round(float64(r.Y + r.H/2)))
	n := 0
	for dy := -20; dy <= 20; dy++ {
		for dx := -20; dx <= 20; dx++ {
			d := math.Hypot(float64(dx), float64(dy))
			if d < 15 || d > 19 {
				continue
			}
			c := pixelAt(img, cx+dx, cy+dy)
			if c.A > 150 && c.R > 180 && c.G > 180 && c.B > 180 {
				n++
			}
		}
	}
	return n
}

func edgeBrightPixels(img image.Image, r ui.Rect) int {
	x0 := int(math.Round(float64(r.X)))
	y0 := int(math.Round(float64(r.Y)))
	x1 := int(math.Round(float64(r.X+r.W))) - 1
	y1 := int(math.Round(float64(r.Y+r.H))) - 1
	n := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x > x0+2 && x < x1-2 && y > y0+2 && y < y1-2 {
				continue
			}
			c := pixelAt(img, x, y)
			if c.A > 180 && c.R > 210 && c.G > 210 && c.B > 210 {
				n++
			}
		}
	}
	return n
}

func TestSettingsScriptInkStyles(t *testing.T) {
	if testing.Short() {
		t.Skip("hundreds of animated preview frames; run without -short")
	}
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langEN,
		now:      fixed,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	tt := st.tt
	assertSettingsLabelsInside(t, tt, []string{
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
	for _, label := range []string{
		"Text color", "Solid", "Gradient", "Liquid Glass",
		"Black / White", "White", "Red", "Custom…",
	} {
		bringFaceLabelIntoView(st, label)
	}
	for _, label := range []string{"Sunset", "Ocean", "Clear", "Frosted", "Prism"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("Solid style shows %q", label)
		}
	}
	clockImg := func() *image.RGBA {
		t.Helper()
		mainTT := ui.NewTesterWith(w.view, 160, 160, ui.TesterOptions{Now: now})
		mainTT.Frame()
		return mainTT.Image()
	}
	solidImg := clockImg()
	bringFaceLabelIntoView(st, "Gradient")
	st.click("Gradient")
	st.settle()
	if draft.scriptColor != "gradient:sunset" {
		t.Errorf("draft scriptColor = %q after Gradient style, want gradient:sunset", draft.scriptColor)
	}
	if w.scriptColor != "" {
		t.Errorf("base scriptColor = %q after draft Gradient, want empty", w.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Gradient style, want no save before Save", saved)
	}
	if refreshCalls != 0 {
		t.Errorf("draft Gradient style refreshed the desktop clock %d times, want 0 before Save", refreshCalls)
	}
	if !bytes.Equal(solidImg.Pix, clockImg().Pix) {
		t.Error("main clock rendering changed while choosing Gradient in the draft")
	}
	for _, label := range []string{
		"Solid", "Gradient", "Liquid Glass",
		"Sunset", "Ocean", "Aurora", "Candy", "Gold", "Neon", "Galaxy", "Mint",
		"A shimmering blend across the clock text.",
	} {
		bringFaceLabelIntoView(st, label)
	}
	for _, label := range []string{"Black / White", "Custom…", "Clear", "Frosted", "Prism"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("Gradient style shows %q", label)
		}
	}
	cardMinX := float32(settingsPad + settingsSidebarW + settingsBodyGap + 14)
	cardMaxX := float32(settingsWindowW - settingsPad - 14)
	rowCounts := map[int]int{}
	for _, p := range scriptInkPresetsFor(scriptInkKindGradient) {
		label := langEN.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if r.X < cardMinX-1 || r.X+r.W > cardMaxX+1 {
			t.Errorf("gradient tile %q spans x %.1f..%.1f outside card content %.0f..%.0f", label, r.X, r.X+r.W, cardMinX, cardMaxX)
		}
		if math.Abs(float64(r.H-settingsGradientTileH)) > 0.5 {
			t.Errorf("gradient tile %q height = %.1f, want %d", label, r.H, settingsGradientTileH)
		}
		rowCounts[int(math.Round(float64(r.Y)))]++
	}
	if len(rowCounts) != 2 {
		t.Errorf("gradient tile rows = %v, want 2 rows", rowCounts)
	}
	for y, n := range rowCounts {
		if n != 4 {
			t.Errorf("gradient row at y=%d has %d tiles, want 4", y, n)
		}
	}
	bringFaceLabelIntoView(st, "Ocean")
	sunsetR, ok := tt.Find("Sunset")
	if !ok {
		t.Fatal("Sunset tile not found")
	}
	oceanR, ok := tt.Find("Ocean")
	if !ok {
		t.Fatal("Ocean tile not found")
	}
	if n := edgeBrightPixels(tt.Image(), sunsetR); n < 30 {
		t.Errorf("selected Sunset tile edge bright pixels = %d, want selection ring", n)
	}
	if n := edgeBrightPixels(tt.Image(), oceanR); n != 0 {
		t.Errorf("unselected Ocean tile has %d bright edge pixels, want none", n)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].ScriptColor != "gradient:sunset" {
		t.Errorf("saved after gradient Save = %+v, want gradient:sunset", saved)
	}
	if w.scriptColor != "gradient:sunset" {
		t.Errorf("base scriptColor = %q after gradient Save, want gradient:sunset", w.scriptColor)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh the main window")
	}
	gradientImg := clockImg()
	if bytes.Equal(solidImg.Pix, gradientImg.Pix) {
		t.Error("clock rendering did not change after saving a gradient")
	}
	bringFaceLabelIntoView(st, "Ocean")
	st.click("Ocean")
	st.settle()
	if draft.scriptColor != "gradient:ocean" {
		t.Errorf("draft scriptColor = %q after Ocean, want gradient:ocean", draft.scriptColor)
	}
	if w.scriptColor != "gradient:sunset" {
		t.Errorf("base scriptColor = %q after draft Ocean, want committed gradient:sunset", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "gradient:sunset" {
		t.Errorf("saved = %+v after Ocean, want Ocean still unsaved", saved)
	}
	if !bytes.Equal(gradientImg.Pix, clockImg().Pix) {
		t.Error("draft Ocean changed the main clock before Save")
	}
	bringFaceLabelIntoView(st, "Ocean")
	oceanR, _ = tt.Find("Ocean")
	sunsetR, _ = tt.Find("Sunset")
	if edgeBrightPixels(tt.Image(), oceanR) == 0 || edgeBrightPixels(tt.Image(), sunsetR) != 0 {
		t.Error("gradient tile selection ring did not move from Sunset to Ocean")
	}
	bringFaceLabelIntoView(st, "Liquid Glass")
	st.click("Liquid Glass")
	st.settle()
	if draft.scriptColor != "glass:clear" {
		t.Errorf("draft scriptColor = %q after Liquid Glass style, want glass:clear", draft.scriptColor)
	}
	if w.scriptColor != "gradient:sunset" {
		t.Errorf("base scriptColor = %q after draft Liquid Glass, want committed gradient:sunset", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "gradient:sunset" {
		t.Errorf("saved = %+v after Liquid Glass, want glass still unsaved", saved)
	}
	for _, label := range []string{
		"Solid", "Gradient", "Liquid Glass",
		"Clear", "Frosted", "Prism", "Refracts the background through the letters.",
	} {
		bringFaceLabelIntoView(st, label)
	}
	for _, label := range []string{"Sunset", "Ocean", "Black / White", "Custom…"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("Liquid Glass style shows %q", label)
		}
	}
	var glassRowY float32
	firstGlass := true
	for _, p := range scriptInkPresetsFor(scriptInkKindGlass) {
		label := langEN.tr(p.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if r.X < cardMinX-1 || r.X+r.W > cardMaxX+1 {
			t.Errorf("glass tile %q spans x %.1f..%.1f outside card content %.0f..%.0f", label, r.X, r.X+r.W, cardMinX, cardMaxX)
		}
		if math.Abs(float64(r.H-settingsGlassTileH)) > 0.5 || r.H < 70 {
			t.Errorf("glass tile %q height = %.1f, want loose %d", label, r.H, settingsGlassTileH)
		}
		if firstGlass {
			glassRowY, firstGlass = r.Y, false
		} else if math.Abs(float64(r.Y-glassRowY)) > 1 {
			t.Errorf("glass tile %q at y %.1f, want single row at %.1f", label, r.Y, glassRowY)
		}
	}
	clearR, _ := tt.Find("Clear")
	prismR, _ := tt.Find("Prism")
	if edgeBrightPixels(tt.Image(), clearR) == 0 || edgeBrightPixels(tt.Image(), prismR) != 0 {
		t.Error("glass style selection ring not on Clear")
	}
	st.click("Prism")
	st.settle()
	if draft.scriptColor != "glass:prism" {
		t.Errorf("draft scriptColor = %q after Prism, want glass:prism", draft.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "gradient:sunset" {
		t.Errorf("saved = %+v after Prism, want glass still unsaved", saved)
	}
	glassImg := clockImg()
	if !bytes.Equal(gradientImg.Pix, glassImg.Pix) {
		t.Error("draft Liquid Glass changed the main clock before Save")
	}
	st.switchTab("General")
	if _, ok := tt.Find("Prism"); ok {
		t.Error("General tab shows glass tile")
	}
	st.switchTab("Face")
	bringFaceLabelIntoView(st, "Prism")
	prismR, ok = tt.Find("Prism")
	if !ok || edgeBrightPixels(tt.Image(), prismR) == 0 {
		t.Error("glass selection not preserved after switching tabs")
	}
	bringFaceLabelIntoView(st, "Solid")
	st.click("Solid")
	st.settle()
	if draft.scriptColor != "" {
		t.Errorf("draft scriptColor = %q after Solid style, want empty auto", draft.scriptColor)
	}
	if w.scriptColor != "gradient:sunset" {
		t.Errorf("base scriptColor = %q after draft Solid, want committed gradient:sunset", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "gradient:sunset" {
		t.Errorf("saved = %+v after Solid style, want still one gradient save", saved)
	}
	bringFaceLabelIntoView(st, "Red")
	if _, ok := tt.Find("Prism"); ok {
		t.Error("Solid style still shows glass tiles")
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("Custom… did not open the color picker after style changes")
	}
	if w.pickerOpen {
		t.Error("draft picker open mutated the base widget")
	}
	tt.Frame()
	if err := tt.Click("Done"); err != nil {
		t.Fatalf("clicking Done: %v", err)
	}
	st.syncSize()
	tt.Frame()
	if draft.pickerOpen {
		t.Error("Done did not close the color picker")
	}
	bringFaceLabelIntoView(st, "Black / White")
	if _, ok := tt.Find("Black / White"); !ok {
		t.Error("Solid palette missing after closing the picker")
	}
	st.click("Save")
	st.settle()
	if len(saved) != 2 || saved[1].ScriptColor != "" {
		t.Errorf("saved after final Save = %+v, want second record with empty script color", saved)
	}
	if w.scriptColor != "" {
		t.Errorf("base scriptColor = %q after final Save, want empty auto", w.scriptColor)
	}
	if !bytes.Equal(solidImg.Pix, clockImg().Pix) {
		t.Error("clock rendering did not return to the solid style after final Save")
	}
}

func TestSettingsScriptInkStylesChinese(t *testing.T) {
	if testing.Short() {
		t.Skip("hundreds of animated preview frames; run without -short")
	}
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langZH,
		now:      func(time.Time) time.Time { return now },
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("表盘")
	assertSettingsLabelsInside(t, st.tt, []string{
		"预览", "表盘样式", "经典表盘", "手写表盘", "翻页时钟", "手写文字",
	}, st.width, st.height)
	for _, label := range []string{
		"文字颜色", "纯色", "渐变", "液态玻璃",
		"黑白", "白色", "黑色", "红色", "自定义…",
	} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "渐变")
	st.click("渐变")
	st.settle()
	if draft.scriptColor != "gradient:sunset" {
		t.Errorf("draft scriptColor = %q after Chinese 渐变, want gradient:sunset", draft.scriptColor)
	}
	if w.scriptColor != "" {
		t.Errorf("base scriptColor = %q after Chinese 渐变, want empty", w.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Chinese 渐变, want no save before Save", saved)
	}
	for _, label := range []string{
		"纯色", "渐变", "液态玻璃",
		"日落", "海洋", "极光", "糖果", "流金", "霓虹", "星河", "薄荷",
		"为时钟文字铺上流动的色彩。",
	} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "海洋")
	st.click("海洋")
	st.settle()
	if draft.scriptColor != "gradient:ocean" {
		t.Errorf("draft scriptColor = %q after Chinese 海洋, want gradient:ocean", draft.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Chinese 海洋, want no save before Save", saved)
	}
	bringFaceLabelIntoView(st, "液态玻璃")
	st.click("液态玻璃")
	st.settle()
	if draft.scriptColor != "glass:clear" {
		t.Errorf("draft scriptColor = %q after Chinese 液态玻璃, want glass:clear", draft.scriptColor)
	}
	for _, label := range []string{
		"清透", "磨砂", "虹彩", "让背景透过文字折射出玻璃质感。",
	} {
		bringFaceLabelIntoView(st, label)
	}
	bringFaceLabelIntoView(st, "磨砂")
	st.click("磨砂")
	st.settle()
	if draft.scriptColor != "glass:frosted" {
		t.Errorf("draft scriptColor = %q after Chinese 磨砂, want glass:frosted", draft.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Chinese 磨砂, want no save before Save", saved)
	}
	st.click("保存")
	st.settle()
	if len(saved) != 1 || saved[0].ScriptColor != "glass:frosted" {
		t.Errorf("saved = %+v after Save, want glass:frosted", saved)
	}
	if w.scriptColor != "glass:frosted" {
		t.Errorf("base scriptColor = %q after Save, want glass:frosted", w.scriptColor)
	}
	bringFaceLabelIntoView(st, "纯色")
	st.click("纯色")
	st.settle()
	if draft.scriptColor != "" {
		t.Errorf("draft scriptColor = %q after Chinese 纯色, want empty auto", draft.scriptColor)
	}
	if w.scriptColor != "glass:frosted" {
		t.Errorf("base scriptColor = %q after draft 纯色, want committed glass:frosted", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "glass:frosted" {
		t.Errorf("saved = %+v after 纯色, want still one saved glass look", saved)
	}
	bringFaceLabelIntoView(st, "红色")
	if _, ok := st.tt.Find("红色"); !ok {
		t.Error("Chinese Solid style missing color dots")
	}
}

func TestSettingsScriptColorPalette(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langEN,
		now:      func(time.Time) time.Time { return now },
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
	}
	st := newSettingsTester(t, w, now)
	st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	tt := st.tt
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "General", "Clock", "Face", "About",
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
	selectFaceSubtab(t, st, "Background")
	for _, label := range []string{"No image", "No background", "Choose Image…"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(tt, label) {
			t.Errorf("script Background tab missing label %q", label)
		}
	}
	selectFaceSubtab(t, st, "Style")
	for _, label := range []string{
		"Text color", "Black / White", "White", "Black", "Gray", "Red", "Orange", "Yellow",
		"Green", "Teal", "Blue", "Purple", "Pink", "Custom…",
	} {
		bringFaceLabelIntoView(st, label)
	}
	cardMinX := float32(settingsPad + settingsSidebarW + settingsBodyGap + 14)
	cardMaxX := float32(settingsWindowW - settingsPad - 14)
	rowCols := map[int]int{}
	for _, opt := range scriptColorOptions {
		label := w.lang.tr(opt.LabelKey)
		r := bringFaceLabelIntoView(st, label)
		if r.X < cardMinX-1 || r.X+r.W > cardMaxX+1 {
			t.Errorf("palette dot %q spans x %.1f..%.1f outside card content %.0f..%.0f", label, r.X, r.X+r.W, cardMinX, cardMaxX)
		}
		if r.W < 48 || r.H < 48 {
			t.Errorf("palette cell %q size = %.1fx%.1f, want comfortable swatch cell", label, r.W, r.H)
		}
		rowCols[int(math.Round(float64(r.Y)))]++
	}
	firstY, secondY := 1<<30, -1
	for y := range rowCols {
		if y < firstY {
			firstY = y
		}
		if y > secondY {
			secondY = y
		}
	}
	if len(rowCols) != 2 || rowCols[firstY] != 7 || rowCols[secondY] != 6 {
		t.Errorf("palette rows = %v, want two rows of 7 and 6 swatches", rowCols)
	}
	bringFaceLabelIntoView(st, "Red")
	redRect, ok := tt.Find("Red")
	if !ok {
		t.Fatal("Red palette dot not found")
	}
	beforeRing := brightRingPixels(tt.Image(), redRect)
	if beforeRing != 0 {
		t.Errorf("unselected Red dot ring pixels = %d, want none", beforeRing)
	}
	st.click("Red")
	st.settle()
	if draft.scriptColor != "#ef4444" {
		t.Errorf("draft scriptColor = %q after Red, want #ef4444", draft.scriptColor)
	}
	if w.scriptColor != "" {
		t.Errorf("base scriptColor = %q after draft Red, want empty", w.scriptColor)
	}
	if len(saved) != 0 {
		t.Errorf("saved = %+v after Red, want no save before Save", saved)
	}
	if refreshCalls != 0 {
		t.Errorf("draft Red refreshed the desktop clock %d times, want 0 before Save", refreshCalls)
	}
	redRect, _ = tt.Find("Red")
	afterRing := brightRingPixels(tt.Image(), redRect)
	if afterRing <= beforeRing || afterRing < 8 {
		t.Errorf("selected Red dot ring pixels = %d (before %d), want visible selection ring", afterRing, beforeRing)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].ScriptColor != "#ef4444" {
		t.Errorf("saved = %+v after Save, want script color #ef4444", saved)
	}
	if w.scriptColor != "#ef4444" {
		t.Errorf("base scriptColor = %q after Save, want #ef4444", w.scriptColor)
	}
	bringFaceLabelIntoView(st, "Black / White")
	st.click("Black / White")
	st.settle()
	if draft.scriptColor != "" {
		t.Errorf("draft scriptColor = %q after Black / White, want empty auto", draft.scriptColor)
	}
	if w.scriptColor != "#ef4444" {
		t.Errorf("base scriptColor = %q after draft Black / White, want committed #ef4444", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "#ef4444" {
		t.Errorf("saved = %+v after Black / White, want new look unsaved", saved)
	}
	bringFaceLabelIntoView(st, "Red")
	redRect, _ = tt.Find("Red")
	if n := brightRingPixels(tt.Image(), redRect); n != 0 {
		t.Errorf("Red dot still has %d ring pixels after choosing Black / White", n)
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("Custom… did not open the color picker")
	}
	if w.pickerOpen {
		t.Error("draft picker open mutated the base widget")
	}
	if draft.pickerColor != handwrittenPalette(false).hand {
		t.Errorf("draft picker initial color = %v, want default light ink %v", draft.pickerColor, handwrittenPalette(false).hand)
	}
	tt.Frame()
	assertSettingsLabelsInside(t, tt, []string{
		"Back", "Text color", "Done", "Pick from Screen",
	}, st.width, st.height)
	for _, label := range []string{
		"Black / White", "Custom…", "No image", "No background", "Choose Image…",
	} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("picker view still shows palette label %q", label)
		}
	}
	if _, ok := tt.Find("#2f2b25"); !ok {
		t.Error("picker view does not show the initial hex color #2f2b25")
	}
	pickerTop, pickerBottom := settingsViewport(st)
	pickerState := st.s.scrollState("face-picker")
	for i := 0; i < 20; i++ {
		r, ok := tt.Find("Blue")
		if ok && r.H > 0 && r.Y > pickerTop+0.5 && r.Y+r.H < pickerBottom-0.5 {
			break
		}
		pickerState.ScrollTo(0, pickerState.Y+120, ui.Smooth)
		tt.Frame()
	}
	if err := tt.Click("Blue"); err != nil {
		t.Fatalf("clicking picker swatch Blue: %v", err)
	}
	st.settle()
	if draft.pickerColor != ui.Hex("#3b82f6") {
		t.Errorf("draft pickerColor = %v after Blue swatch, want #3b82f6", draft.pickerColor)
	}
	if draft.scriptColor != "#3b82f6" {
		t.Errorf("draft scriptColor = %q after picker Blue swatch, want #3b82f6", draft.scriptColor)
	}
	if w.scriptColor != "#ef4444" {
		t.Errorf("base scriptColor = %q after picker Blue swatch, want committed #ef4444", w.scriptColor)
	}
	if len(saved) != 1 || saved[0].ScriptColor != "#ef4444" {
		t.Errorf("saved = %+v after picker Blue swatch, want still unsaved", saved)
	}
	if _, ok := tt.Find("#3b82f6"); !ok {
		t.Error("picker view does not show updated hex #3b82f6")
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatalf("clicking Done: %v", err)
	}
	st.settle()
	if draft.pickerOpen {
		t.Error("Done did not close the color picker view")
	}
	if _, ok := tt.Find("Back"); ok {
		t.Error("palette view still shows Back after Done")
	}
	bringFaceLabelIntoView(st, "Blue")
	blueRect, ok := tt.Find("Blue")
	if !ok {
		t.Fatal("Blue dot not found after Done")
	}
	if n := brightRingPixels(tt.Image(), blueRect); n < 8 {
		t.Errorf("selected Blue dot ring pixels = %d after Done, want selection preserved", n)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 2 || saved[1].ScriptColor != "#3b82f6" {
		t.Errorf("saved = %+v after second Save, want script color #3b82f6", saved)
	}
	if w.scriptColor != "#3b82f6" {
		t.Errorf("base scriptColor = %q after second Save, want #3b82f6", w.scriptColor)
	}
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("second Custom… did not open the picker")
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("clicking Back: %v", err)
	}
	st.settle()
	if draft.pickerOpen {
		t.Error("Back did not close the color picker view")
	}
	bringFaceLabelIntoView(st, "Blue")
	blueRect, ok = tt.Find("Blue")
	if !ok {
		t.Fatal("Blue dot not found after Back")
	}
	if n := brightRingPixels(tt.Image(), blueRect); n < 8 {
		t.Errorf("selected Blue dot ring pixels = %d after Back, want selection preserved", n)
	}
}

func TestSettingsPickerHiddenOnOtherTabs(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceScript, lang: langEN}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	bringFaceLabelIntoView(st, "Custom…")
	st.click("Custom…")
	st.settle()
	if !draft.pickerOpen {
		t.Fatal("Custom… did not open the picker")
	}
	if w.pickerOpen {
		t.Error("draft picker open mutated the base widget")
	}
	st.frame()
	if _, ok := st.tt.Find("Pick from Screen"); !ok {
		t.Fatal("picker not shown on Face tab")
	}
	st.switchTab("General")
	if _, ok := st.tt.Find("Pick from Screen"); ok {
		t.Error("picker still shown on General tab")
	}
	if _, ok := st.tt.Find("Appearance"); !ok {
		t.Error("General tab content missing while picker open")
	}
	if !draft.pickerOpen {
		t.Error("switching tabs cleared pickerOpen")
	}
	st.switchTab("Face")
	if _, ok := st.tt.Find("Pick from Screen"); !ok {
		t.Error("picker did not return when switching back to Face tab")
	}
}

func TestSettingsScriptColorEyedropper(t *testing.T) {
	if !screenColorSupported {
		t.Skip("screen eyedropper requires Windows")
	}
	now := defaultSettingsNow()
	t.Run("picks screen color", func(t *testing.T) {
		var saved []prefs
		refreshCalls := 0
		sampled := make(chan struct{})
		release := make(chan struct{})
		done := make(chan struct{})
		w := &widget{
			pinned:   defaultPinned,
			face:     faceScript,
			lang:     langEN,
			saveLook: func(p prefs) { saved = append(saved, p) },
			refresh:  func() { refreshCalls++ },
		}
		preview := &fakeEyedropPreview{}
		created := 0
		frame := syntheticEyedropFrame(ui.RGB(0, 255, 0))
		w.makeEyedropPreview = func() eyedropPreview {
			created++
			return preview
		}
		w.sampleColor = func(publish func(eyedropPreviewFrame)) (ui.Color, bool) {
			publish(frame)
			close(sampled)
			<-release
			return ui.RGB(0, 255, 0), true
		}
		w.onMain = func(fn func()) {
			fn()
			close(done)
		}
		st := newSettingsTester(t, w, now)
		draft := faceDraftForTest(st)
		st.switchTab("Face")
		bringFaceLabelIntoView(st, "Custom…")
		st.click("Custom…")
		st.settle()
		st.frame()
		beforeRefreshCalls := refreshCalls
		if err := st.tt.Click("Pick from Screen"); err != nil {
			t.Fatalf("clicking Pick from Screen: %v", err)
		}
		st.frame()
		select {
		case <-sampled:
		case <-time.After(2 * time.Second):
			t.Fatal("sampleColor was not called")
		}
		if created != 1 {
			t.Errorf("preview created %d times, want 1", created)
		}
		if frames := preview.framesSnapshot(); len(frames) != 1 || frames[0] != frame {
			t.Errorf("preview frames = %+v, want the published frame", frames)
		}
		if preview.closeCount() != 0 {
			t.Errorf("preview closed while sampling, closes = %d", preview.closeCount())
		}
		if !st.s.hidden {
			t.Error("settings window was not hidden while sampling the screen")
		}
		close(release)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("eyedropper did not post back to the main thread")
		}
		if preview.closeCount() != 1 {
			t.Errorf("preview closes = %d after success, want 1", preview.closeCount())
		}
		if st.s.hidden {
			t.Error("settings window stayed hidden after eyedropper")
		}
		if draft.scriptColor != "#00ff00" {
			t.Errorf("draft scriptColor = %q after eyedropper, want #00ff00", draft.scriptColor)
		}
		if w.scriptColor != "" {
			t.Errorf("base scriptColor = %q after eyedropper, want empty until Save", w.scriptColor)
		}
		if len(saved) != 0 {
			t.Errorf("saved = %+v after eyedropper, want draft preview before Save", saved)
		}
		if !draft.pickerOpen {
			t.Error("eyedropper did not keep the picker view open")
		}
		if w.pickerOpen {
			t.Error("eyedropper picker state leaked onto the base widget")
		}
		if draft.pickerColor != ui.RGB(0, 255, 0) {
			t.Errorf("draft pickerColor = %v after eyedropper, want sample color", draft.pickerColor)
		}
		if refreshCalls != beforeRefreshCalls {
			t.Errorf("eyedropper refreshed the desktop clock %d times before Save, want 0", refreshCalls-beforeRefreshCalls)
		}
		st.frame()
		assertSettingsLabelsInside(t, st.tt, []string{"Back", "Done", "Pick from Screen", "Text color", "#00ff00"}, st.width, st.height)
		if err := st.tt.Click("Done"); err != nil {
			t.Fatalf("clicking Done after eyedropper: %v", err)
		}
		st.settle()
		if draft.pickerOpen {
			t.Error("Done did not close the picker after eyedropper")
		}
		st.click("Save")
		st.settle()
		if len(saved) != 1 || saved[0].ScriptColor != "#00ff00" {
			t.Errorf("saved = %+v after Save, want one record with script color #00ff00", saved)
		}
		if w.scriptColor != "#00ff00" {
			t.Errorf("base scriptColor = %q after Save, want #00ff00", w.scriptColor)
		}
	})
	t.Run("cancel keeps previous color", func(t *testing.T) {
		var saved []prefs
		sampled := make(chan struct{})
		release := make(chan struct{})
		done := make(chan struct{})
		w := &widget{
			pinned:      defaultPinned,
			face:        faceScript,
			lang:        langEN,
			scriptColor: "#ef4444",
			saveLook:    func(p prefs) { saved = append(saved, p) },
		}
		preview := &fakeEyedropPreview{}
		frame := syntheticEyedropFrame(ui.RGB(0, 255, 0))
		w.makeEyedropPreview = func() eyedropPreview { return preview }
		w.sampleColor = func(publish func(eyedropPreviewFrame)) (ui.Color, bool) {
			publish(frame)
			close(sampled)
			<-release
			return ui.Color{}, false
		}
		w.onMain = func(fn func()) {
			fn()
			close(done)
		}
		st := newSettingsTester(t, w, now)
		draft := faceDraftForTest(st)
		st.switchTab("Face")
		bringFaceLabelIntoView(st, "Custom…")
		st.click("Custom…")
		st.settle()
		st.frame()
		if !draft.pickerOpen {
			t.Fatal("Custom… did not open the picker")
		}
		if draft.pickerColor != ui.Hex("#ef4444") {
			t.Fatalf("draft pickerColor = %v, want preset red", draft.pickerColor)
		}
		if err := st.tt.Click("Pick from Screen"); err != nil {
			t.Fatalf("clicking Pick from Screen: %v", err)
		}
		st.frame()
		select {
		case <-sampled:
		case <-time.After(2 * time.Second):
			t.Fatal("sampleColor was not called")
		}
		if frames := preview.framesSnapshot(); len(frames) != 1 || frames[0] != frame {
			t.Errorf("preview frames = %+v, want the published frame", frames)
		}
		if !st.s.hidden {
			t.Error("settings window was not hidden while sampling the screen")
		}
		close(release)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("eyedropper cancel did not post back to the main thread")
		}
		if preview.closeCount() != 1 {
			t.Errorf("preview closes = %d after cancel, want 1", preview.closeCount())
		}
		if st.s.hidden {
			t.Error("settings window stayed hidden after canceled eyedropper")
		}
		if draft.scriptColor != "#ef4444" {
			t.Errorf("draft scriptColor = %q after canceled eyedropper, want #ef4444", draft.scriptColor)
		}
		if w.scriptColor != "#ef4444" {
			t.Errorf("base scriptColor = %q after canceled eyedropper, want #ef4444", w.scriptColor)
		}
		if len(saved) != 0 {
			t.Errorf("saved = %+v after canceled eyedropper, want no saves", saved)
		}
		if !draft.pickerOpen {
			t.Error("canceled eyedropper did not return to the picker view")
		}
		if w.pickerOpen {
			t.Error("canceled eyedropper leaked picker state onto the base widget")
		}
		if draft.pickerColor != ui.Hex("#ef4444") {
			t.Errorf("draft pickerColor = %v after cancel, want #ef4444", draft.pickerColor)
		}
		st.frame()
		assertSettingsLabelsInside(t, st.tt, []string{"Back", "Done", "Pick from Screen", "#ef4444"}, st.width, st.height)
		if _, ok := st.tt.Find("Black / White"); ok {
			t.Error("canceled eyedropper reopened the palette view instead of the picker")
		}
	})
	t.Run("opens settings when no window exists", func(t *testing.T) {
		done := make(chan struct{})
		opened := 0
		w := &widget{pinned: defaultPinned, face: faceScript, lang: langEN}
		preview := &fakeEyedropPreview{}
		frame := syntheticEyedropFrame(ui.RGB(0, 255, 0))
		w.makeEyedropPreview = func() eyedropPreview { return preview }
		w.sampleColor = func(publish func(eyedropPreviewFrame)) (ui.Color, bool) {
			publish(frame)
			return ui.Color{}, false
		}
		w.onMain = func(fn func()) {
			fn()
			close(done)
		}
		w.openSettings = func() { opened++ }
		w.startEyedropper()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("eyedropper did not post back to the main thread")
		}
		if preview.closeCount() != 1 {
			t.Errorf("preview closes = %d without settings window, want 1", preview.closeCount())
		}
		if frames := preview.framesSnapshot(); len(frames) != 1 || frames[0] != frame {
			t.Errorf("preview frames = %+v, want the published frame", frames)
		}
		if opened != 1 {
			t.Errorf("openSettings calls = %d, want 1", opened)
		}
		if !w.pickerOpen {
			t.Error("eyedropper did not open the picker view")
		}
	})
}

func TestSettingsWindowControls(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	for _, label := range []string{"Minimize", "Fullscreen", "Close"} {
		if _, ok := st.tt.Find(label); !ok {
			t.Errorf("window control %q not found", label)
		}
	}
	closeRect, _ := st.tt.Find("Close")
	if closeRect.X+closeRect.W > settingsWindowW || closeRect.Y+closeRect.H > float32(st.height) {
		t.Errorf("close button outside window: %+v", closeRect)
	}
	st.tt.Move(settingsWindowW/2, float32(st.height)-settingsPad/2)
	st.tt.Frame()
	beforeIcon := snapshotRGBA(st.tt.Image())
	if err := st.tt.Click("Fullscreen"); err != nil {
		t.Fatalf("clicking Fullscreen: %v", err)
	}
	st.tt.Frame()
	if !st.s.full {
		t.Fatal("Fullscreen click did not set s.full")
	}
	if _, ok := st.tt.Find("Exit fullscreen"); !ok {
		t.Error("fullscreen button did not relabel to Exit fullscreen")
	}
	if _, ok := st.tt.Find("Fullscreen"); ok {
		t.Error("fullscreen label still shown after entering fullscreen")
	}
	fullRect, _ := st.tt.Find("Exit fullscreen")
	changed := false
	img := st.tt.Image()
	for y := int(fullRect.Y); y < int(fullRect.Y+fullRect.H) && !changed; y++ {
		for x := int(fullRect.X); x < int(fullRect.X+fullRect.W); x++ {
			if pixelAt(beforeIcon, x, y) != pixelAt(img, x, y) {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Error("fullscreen button icon did not change when fullscreen toggled")
	}
	if err := st.tt.Click("Exit fullscreen"); err != nil {
		t.Fatalf("clicking Exit fullscreen: %v", err)
	}
	st.tt.Frame()
	if st.s.full {
		t.Error("Exit fullscreen click did not clear s.full")
	}
	if _, ok := st.tt.Find("Fullscreen"); !ok {
		t.Error("fullscreen label not restored after leaving fullscreen")
	}
	st.s.minimize()
	st.s.toggleFull()
	st.s.toggleFull()
	if _, ok := st.tt.Find("Minimize"); !ok {
		t.Error("minimize button missing")
	}
	if err := st.tt.Click("Minimize"); err != nil {
		t.Fatalf("clicking Minimize with nil window: %v", err)
	}
	st.tt.Frame()
	st.s.w.pickerOpen = true
	st.switchTab("Clock")
	if err := st.tt.Click("Close"); err != nil {
		t.Fatalf("clicking Close with nil window: %v", err)
	}
	if !st.s.closed {
		t.Error("Close click with nil window did not mark closed")
	}
	if st.s.w != nil && st.s.w.pickerOpen {
		t.Error("Close click left draft pickerOpen true")
	}
	if w.pickerOpen {
		t.Error("Close click changed desktop pickerOpen")
	}
}

func TestSettingsWindowFullscreenLayout(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	s := newSettingsWindow(w, nil)
	s.full = true
	w.settingsWin = s
	tt := ui.NewTesterWith(s.view, 1000, 700, ui.TesterOptions{Now: now})
	tt.Frame()
	settleSettings(t, tt)
	if err := tt.Click("General"); err != nil {
		t.Fatalf("clicking General tab in fullscreen: %v", err)
	}
	tt.Frame()
	settleSettings(t, tt)
	assertSettingsLabelsInside(t, tt, []string{"Settings", "General", "Clock", "Face", "About", "Appearance", "Theme", "System", "Light", "Dark"}, 1000, 700)
	origin := float32(settingsPad)
	general, ok := tt.Find("General")
	if !ok {
		t.Fatal("General tab not found in fullscreen")
	}
	if general.X < origin+settingsSidebarPad-2 || general.X+general.W > origin+settingsSidebarW+2 {
		t.Errorf("fullscreen sidebar tab spans x=%.1f..%.1f, want inside sidebar block at %.0f..%.0f", general.X, general.X+general.W, origin+settingsSidebarPad, origin+settingsSidebarW)
	}
	appearance, ok := tt.Find("Appearance")
	if !ok {
		t.Fatal("Appearance label not found in fullscreen")
	}
	contentMin := origin + settingsSidebarW + settingsBodyGap + float32(settingsSectionPadH)
	if appearance.X < contentMin {
		t.Errorf("fullscreen content starts at x=%.1f, want right of sidebar past x=%.0f", appearance.X, contentMin)
	}
	aboutTab, ok := tt.Find("About")
	if !ok {
		t.Fatal("About tab not found in fullscreen")
	}
	if aboutTab.X < general.X || aboutTab.X+aboutTab.W > origin+settingsSidebarW+2 {
		t.Errorf("fullscreen About tab spans x=%.1f..%.1f, want inside sidebar", aboutTab.X, aboutTab.X+aboutTab.W)
	}
	contentRight := float32(1000) - settingsPad
	appearanceRowRight := appearance.X + appearance.W
	if appearanceRowRight > contentRight+1 {
		t.Errorf("fullscreen appearance content ends at %.1f, beyond window padding %.1f", appearanceRowRight, contentRight)
	}
}

func TestSettingsWindowHeightAndPosition(t *testing.T) {
	cases := []struct {
		work mygo.Rectangle
		want int
	}{
		{mygo.Rectangle{Height: 1032}, 720},
		{mygo.Rectangle{Height: 900}, 720},
		{mygo.Rectangle{Height: 700}, 652},
		{mygo.Rectangle{Height: 500}, 484},
		{mygo.Rectangle{Height: 440}, 424},
		{mygo.Rectangle{Height: 300}, 284},
		{mygo.Rectangle{Height: 200}, 240},
		{mygo.Rectangle{Height: 100}, 240},
	}
	for _, tc := range cases {
		if got := settingsWindowHeight(tc.work); got != tc.want {
			t.Errorf("settingsWindowHeight(%+v) = %d, want %d", tc.work, got, tc.want)
		}
	}
	x, y := settingsWindowPosition(mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1080}, settingsWindowW, 720)
	if x != 640 || y != 180 {
		t.Errorf("primary work area position = (%d, %d), want (640, 180)", x, y)
	}
	x, y = settingsWindowPosition(mygo.Rectangle{X: 1920, Y: 40, Width: 1920, Height: 1040}, settingsWindowW, 600)
	if x != 2560 || y != 260 {
		t.Errorf("secondary work area position = (%d, %d), want (2560, 260)", x, y)
	}
}

func TestSettingsRootHasNoOuterBorder(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	st.tt.Move(230, 55)
	st.tt.Frame()
	st.settle()
	img := st.tt.Image()
	if c := pixelAt(img, 0, 0); c.A != 0 {
		t.Errorf("rounded corner pixel = %v, want transparent", c)
	}
	edge := pixelAt(img, 0, st.height/2)
	if edge.A != 255 || edge.R > 4 || edge.G > 4 || edge.B > 4 {
		t.Errorf("left edge pixel = %v, want opaque pure black without gray border", edge)
	}
	interior := pixelAt(img, settingsPad+settingsSidebarW+settingsBodyGap/2, st.height/2)
	if interior.A != 255 || interior.R != 0 || interior.G != 0 || interior.B != 0 {
		t.Errorf("root interior pixel = %v, want fully opaque pure black", interior)
	}
}

func TestSettingsRootOpaqueOverBrightBackdrop(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	s := newSettingsWindow(w, nil)
	w.settingsWin = s
	height := settingsWindowHeight(settingsTestWorkArea)
	backdrop := func(c *ui.Context) {
		s.view(c)
		c.Root().Background(ui.RGB(255, 64, 32))
	}
	tt := ui.NewTesterWith(backdrop, settingsWindowW, height, ui.TesterOptions{Now: now})
	tt.Frame()
	settleSettings(t, tt)
	img := tt.Image()
	gap := pixelAt(img, settingsPad+settingsSidebarW+settingsBodyGap/2, height/2)
	if gap.A != 255 || gap.R != 0 || gap.G != 0 || gap.B != 0 {
		t.Errorf("root interior over red backdrop = %v, want opaque black that hides the backdrop", gap)
	}
	bottom := pixelAt(img, settingsWindowW/2, height-settingsPad/2)
	if bottom.A != 255 || bottom.R > 4 || bottom.G > 4 || bottom.B > 4 {
		t.Errorf("bottom padding pixel = %v, want opaque pure black", bottom)
	}
}

func TestSettingsOpenAnimation(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	s := newSettingsWindow(w, nil)
	w.settingsWin = s
	height := settingsWindowHeight(settingsTestWorkArea)
	tt := ui.NewTesterWith(s.view, settingsWindowW, height, ui.TesterOptions{Now: now})
	first := snapshotRGBA(tt.Image())
	if c := pixelAt(first, settingsWindowW/2, height/2); c.A > 10 {
		t.Errorf("first open frame center alpha = %d, want faded out", c.A)
	}
	if !tt.FramePending() {
		t.Fatal("open animation not pending after first frame")
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	settleSettings(t, tt)
	settled := tt.Image()
	if c := pixelAt(settled, settingsWindowW/2, height/2); c.A != 255 {
		t.Errorf("settled center alpha = %d, want fully opaque panel", c.A)
	}
	if bytes.Equal(first.Pix, settled.Pix) {
		t.Error("first open frame equals settled frame; open pose did not animate")
	}
}

func TestSettingsSwitchAnimates(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	st.switchTab("Clock")
	rect, ok := st.tt.Find("Always on top: On")
	if !ok {
		t.Fatal("Always on top switch not found")
	}
	st.tt.Move(settingsWindowW/2, float32(st.height)-settingsPad/2)
	st.tt.Frame()
	st.settle()
	startImg := snapshotRGBA(st.tt.Image())
	if err := st.tt.Click("Always on top: On"); err != nil {
		t.Fatalf("clicking switch: %v", err)
	}
	st.tt.Frame()
	start := snapshotRGBA(st.tt.Image())
	if !st.tt.FramePending() {
		t.Error("switch change did not request animation frames")
	}
	st.tt.Advance(80 * time.Millisecond)
	st.tt.Frame()
	mid := snapshotRGBA(st.tt.Image())
	st.tt.Advance(140 * time.Millisecond)
	st.tt.Frame()
	settleSettings(t, st.tt)
	end := snapshotRGBA(st.tt.Image())
	if rectPixelsEqual(start, mid, rect) {
		t.Error("switch mid frame matches start frame; knob did not animate")
	}
	if rectPixelsEqual(mid, end, rect) {
		t.Error("switch mid frame matches settled frame; animation snapped")
	}
	if rectPixelsEqual(startImg, end, rect) {
		t.Error("switch settled pixels match initial state; switch did not toggle visually")
	}
	if _, ok := st.tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update after click")
	}
}

func TestSettingsTabTransition(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceHandwritten, lang: langEN}
	st := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowH, now)
	if err := st.tt.Click("General"); err != nil {
		t.Fatalf("clicking General tab: %v", err)
	}
	st.tt.Frame()
	settleSettings(t, st.tt)
	start := snapshotRGBA(st.tt.Image())
	if err := st.tt.Click("Face"); err != nil {
		t.Fatalf("clicking Face tab: %v", err)
	}
	st.tt.Frame()
	if st.s.w.settingsTab != settingsTabFace {
		t.Fatalf("draft settingsTab = %d after Face click, want %d", st.s.w.settingsTab, settingsTabFace)
	}
	if !st.tt.FramePending() {
		t.Fatal("tab switch did not request transition frames")
	}
	st.tt.Advance(100 * time.Millisecond)
	st.tt.Frame()
	mid := snapshotRGBA(st.tt.Image())
	if !st.tt.FramePending() {
		t.Fatal("tab transition settled too early at 100ms")
	}
	st.tt.Advance(160 * time.Millisecond)
	st.tt.Frame()
	settleSettings(t, st.tt)
	settled := snapshotRGBA(st.tt.Image())
	if bytes.Equal(mid.Pix, settled.Pix) {
		t.Error("tab transition mid frame equals settled frame")
	}
	if bytes.Equal(start.Pix, settled.Pix) {
		t.Error("tab switch did not change rendered page")
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
	for _, label := range []string{"Appearance", "Choose Image…", "No image", "No background"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("Face page still shows %q after switching tabs", label)
		}
	}
}

func TestSettingsBackgroundPresetGrid(t *testing.T) {
	now := defaultSettingsNow()
	presetLabels := []string{"Mountain dusk", "Beach sunset", "Forest light", "Misty ridge", "Starry peak", "Emerald lake", "Brutal geometry", "Concrete stairs", "Dune ripples", "Fog forest", "Dusk cliff", "Lone streetlight"}
	tileLabels := append([]string{"No background"}, presetLabels...)
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	_, tileW, tileH := wallpaperGridSize(innerW, false)
	for _, face := range []int{faceFlip, faceScript} {
		w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), face: face, lang: langEN, wallpapers: defaultFaceWallpapers(), now: func(time.Time) time.Time { return now }}
		st := newSettingsTester(t, w, now)
		st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		openBackgroundSection(st)
		assertSettingsLabelsInside(t, st.tt, []string{"Style", "Background"}, st.width, st.height)
		for i, label := range tileLabels {
			r := scrollSubLabelFully(st, label)
			if math.Abs(float64(r.W-tileW)) > 0.5 || math.Abs(float64(r.H-tileH)) > 0.5 {
				t.Errorf("face %d tile #%d %q size = %.1fx%.1f, want %.1fx%.1f", face, i, label, r.W, r.H, tileW, tileH)
			}
		}
		scrollSubLabelFully(st, "Choose Image…")
		if !hasLabel(st.tt, "Choose Image…") {
			t.Errorf("face %d Background tab missing Choose Image…", face)
		}
	}
}

func TestSettingsBackgroundPresetSelection(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() { refreshCalls++ },
	}
	st := newSettingsTester(t, w, now)
	st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(st)
	d := st.s.w
	if got := countSettingsText(st.tt, "Beach sunset"); got != 1 {
		t.Fatalf("Beach sunset labels before selection = %d, want 1 tile label", got)
	}
	noneRect := scrollSubLabelFully(st, "No background")
	noneEdgeX, noneEdgeY := int(noneRect.X+noneRect.W/2), int(noneRect.Y)+1
	if c := pixelAt(st.tt.Image(), noneEdgeX, noneEdgeY); c.R < 230 || c.G < 230 || c.B < 230 || c.A < 230 {
		t.Errorf("No background tile edge pixel without a background = %v, want white outline", c)
	}
	scrollSubLabelFully(st, "Beach sunset")
	st.click("Beach sunset")
	st.settle()
	if d.wallpaper.Spec != "builtin:beach" || d.background == nil || d.backgroundErr {
		t.Errorf("after Beach sunset draft: path=%q background=%v err=%v", d.wallpaper.Spec, d.background != nil, d.backgroundErr)
	}
	if w.wallpaper.Spec != "" || w.background != nil {
		t.Errorf("desktop widget changed before Save: path=%q background=%v", w.wallpaper.Spec, w.background != nil)
	}
	if len(saved) != 0 || refreshCalls != 0 {
		t.Errorf("draft selection persisted=%+v refreshed=%d before Save", saved, refreshCalls)
	}
	noneRect = scrollSubLabelFully(st, "No background")
	if got := countSettingsText(st.tt, "Beach sunset"); got != 2 {
		t.Errorf("Beach sunset labels after selection = %d, want status and tile", got)
	}
	if c := pixelAt(st.tt.Image(), int(noneRect.X+noneRect.W/2), int(noneRect.Y)+1); c.R >= 230 && c.G >= 230 && c.B >= 230 {
		t.Errorf("No background tile still outlined after selecting a preset: %v", c)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "builtin:beach" || w.wallpaper.Spec != "builtin:beach" || refreshCalls == 0 {
		t.Errorf("after Save: saved=%+v base=%+v refreshed=%d", saved, w.wallpaper, refreshCalls)
	}
	starryRect := scrollSubLabelFully(st, "Starry peak")
	beforeEdge := pixelAt(st.tt.Image(), int(starryRect.X+starryRect.W/2), int(starryRect.Y)+1)
	st.click("Starry peak")
	st.settle()
	if d.wallpaper.Spec != "builtin:night-peak" || w.wallpaper.Spec != "builtin:beach" || len(saved) != 1 {
		t.Errorf("Starry peak preview: draft=%+v base=%+v saved=%+v", d.wallpaper, w.wallpaper, saved)
	}
	if got := countSettingsText(st.tt, "Starry peak"); got != 2 {
		t.Errorf("Starry peak labels after selection = %d, want status and tile", got)
	}
	if got := countSettingsText(st.tt, "Beach sunset"); got != 1 {
		t.Errorf("Beach sunset labels after switching = %d, want tile only", got)
	}
	afterEdge := pixelAt(st.tt.Image(), int(starryRect.X+starryRect.W/2), int(starryRect.Y)+1)
	if afterEdge == beforeEdge || afterEdge.R < 230 || afterEdge.G < 230 || afterEdge.B < 230 {
		t.Errorf("selected Starry peak tile edge = %v (before %v), want white outline", afterEdge, beforeEdge)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != "builtin:night-peak" {
		t.Errorf("saved = %+v, want night-peak", saved)
	}
	scrollSubLabelFully(st, "No background")
	st.click("No background")
	st.settle()
	if d.wallpaper.Spec != "" || d.background != nil || w.wallpaper.Spec != "builtin:night-peak" || len(saved) != 2 {
		t.Errorf("No background preview: draft=%+v base=%+v saved=%+v", d.wallpaper, w.wallpaper, saved)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 3 || saved[2].Wallpapers[faceBackgroundFlip].Spec != "" {
		t.Errorf("No background Save = %+v, want empty background", saved)
	}
	if got := countSettingsText(st.tt, "No image"); got != 1 {
		t.Errorf("No image labels after clearing = %d, want 1", got)
	}
	if got := countSettingsText(st.tt, "No background"); got != 1 {
		t.Errorf("No background labels after clearing = %d, want tile only", got)
	}
	if got := countSettingsText(st.tt, "Starry peak"); got != 1 {
		t.Errorf("Starry peak labels after clearing = %d, want tile only", got)
	}
	if _, ok := st.tt.Find("Remove"); ok {
		t.Error("Remove button shown after clearing the background")
	}
	scrollSubLabelFully(st, "Choose Image…")
	if err := st.tt.Click("Choose Image…"); err != nil {
		t.Fatalf("clicking Choose Image…: %v", err)
	}
	st.settle()
	if len(saved) != 3 {
		t.Errorf("Choose Image… persisted before Save: %+v", saved)
	}
}

func TestSettingsBackgroundPresetChinese(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	names := []string{"雪山云海", "海滩日落", "林间阳光", "云雾山脊", "星空山峰", "碧绿湖泊", "粗野几何", "混凝土阶梯", "沙丘波纹", "雾中森林", "暮色海崖", "孤灯"}
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langZH,
		langPref:     "zh-Hans",
		wallpapers:   defaultFaceWallpapers(),
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(st)
	assertSettingsLabelsInside(t, st.tt, []string{"样式", "背景", "背景图片", "模式", "单张", "轮换"}, st.width, st.height)
	for _, label := range append([]string{"无背景图"}, names...) {
		scrollSubLabelFully(st, label)
	}
	if got := countSettingsText(st.tt, "未设置"); got != 1 {
		t.Errorf("未设置 labels before selection = %d, want 1 status", got)
	}
	scrollSubLabelFully(st, "海滩日落")
	st.click("海滩日落")
	st.settle()
	d := st.s.w
	if d.wallpaper.Spec != "builtin:beach" || w.wallpaper.Spec != "" || len(saved) != 0 {
		t.Errorf("海滩日落 draft=%+v base=%+v saved=%+v", d.wallpaper, w.wallpaper, saved)
	}
	if got := countSettingsText(st.tt, "海滩日落"); got != 2 {
		t.Errorf("海滩日落 labels after selection = %d, want status and tile", got)
	}
	st.click("保存")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundScript].Spec != "builtin:beach" {
		t.Errorf("saved = %+v, want background builtin:beach", saved)
	}
	scrollSubLabelFully(st, "无背景图")
	st.click("无背景图")
	st.settle()
	if d.wallpaper.Spec != "" || w.wallpaper.Spec != "builtin:beach" || len(saved) != 1 {
		t.Errorf("无背景图 preview: draft=%+v base=%+v saved=%+v", d.wallpaper, w.wallpaper, saved)
	}
	st.click("保存")
	st.settle()
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundScript].Spec != "" {
		t.Errorf("saved after 无背景图 = %+v, want empty background", saved)
	}
	if got := countSettingsText(st.tt, "未设置"); got != 1 {
		t.Errorf("未设置 labels after 无背景图 = %d, want 1", got)
	}
	if _, ok := st.tt.Find("移除"); ok {
		t.Error("移除 button shown after clearing the background")
	}
	scrollSubLabelFully(st, "选择图片…")
	if !hasLabel(st.tt, "选择图片…") {
		t.Error("Chinese Background tab missing 选择图片…")
	}
}

func TestSettingsFixedHeight(t *testing.T) {
	big := settingsTestWorkArea
	if got := settingsWindowHeight(big); got != settingsWindowH {
		t.Errorf("initial height on large work area = %d, want %d", got, settingsWindowH)
	}
	if settingsWindowMinH > settingsWindowH {
		t.Errorf("settingsWindowMinH = %d exceeds default height %d", settingsWindowMinH, settingsWindowH)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 500}); got != 484 {
		t.Errorf("small work area height = %d, want 484 for fit", got)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 440}); got != 424 {
		t.Errorf("work area just under min = %d, want 424", got)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 300}); got != 284 {
		t.Errorf("tiny work area height = %d, want 284", got)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 200}); got != 240 {
		t.Errorf("very small work area height = %d, want floor 240", got)
	}
}

func TestSettingsRenderAllTabsAtFixedHeight(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	sidebar := []string{"General", "Clock", "Face", "About"}
	faceTop := []string{"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text"}
	cases := []struct {
		name   string
		mutate func(*widget)
		labels []string
	}{
		{"general", func(w *widget) { w.settingsTab = settingsTabGeneral }, append(sidebar, "Appearance", "Theme", "System", "Language", "简体中文")},
		{"clock", func(w *widget) { w.settingsTab = settingsTabClock }, append(sidebar, "Time zone", "Serbia · Belgrade", "Local time 14:00", "Change Time Zone…", "Time format", "24-hour", "12-hour", "Always on top", "Start with Windows")},
		{"face-classic", func(w *widget) { w.face = faceClassic; w.settingsTab = settingsTabFace }, append(sidebar, faceTop...)},
		{"face-handwritten", func(w *widget) { w.face = faceHandwritten; w.settingsTab = settingsTabFace }, append(sidebar, faceTop...)},
		{"face-flip", func(w *widget) { w.face = faceFlip; w.settingsTab = settingsTabFace }, append(sidebar, faceTop...)},
		{"face-script", func(w *widget) { w.face = faceScript; w.settingsTab = settingsTabFace }, append(sidebar, faceTop...)},
		{"face-script-gradient", func(w *widget) {
			w.face = faceScript
			w.settingsTab = settingsTabFace
			w.scriptColor = "gradient:sunset"
		}, append(sidebar, faceTop...)},
		{"face-script-glass", func(w *widget) {
			w.face = faceScript
			w.settingsTab = settingsTabFace
			w.scriptColor = "glass:prism"
		}, append(sidebar, faceTop...)},
		{"face-picker", func(w *widget) { w.face = faceScript; w.settingsTab = settingsTabFace; w.pickerOpen = true }, append(sidebar, "Back", "Done", "Pick from Screen", "Saturation and brightness", "Hue", "Opacity")},
		{"about", func(w *widget) { w.settingsTab = settingsTabAbout }, append(sidebar, "Updates", "Check for Updates", "Open Releases", "Open GitHub repository", "What's New")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, now: fixed}
			if tc.mutate != nil {
				tc.mutate(w)
			}
			height := settingsWindowHeight(settingsTestWorkArea)
			if height != settingsWindowH {
				t.Fatalf("height = %d, want fixed %d", height, settingsWindowH)
			}
			st := newSettingsTesterAt(t, w, settingsWindowW, height, now)
			if tc.name == "face-picker" {
				st.s.w.pickerOpen = true
				st.tt.Frame()
			}
			assertSettingsLabelsInside(t, st.tt, tc.labels, settingsWindowW, st.height)
		})
	}
}

func whiteCapsuleBounds(img image.Image, x0, y0, x1, y1 int) (ui.Rect, bool) {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := pixelAt(img, x, y)
			if c.A >= 250 && c.R >= 250 && c.G >= 250 && c.B >= 250 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: float32(minX), Y: float32(minY), W: float32(maxX - minX + 1), H: float32(maxY - minY + 1)}, true
}

func capsuleScanRegion(height int) (int, int, int, int) {
	x0 := settingsPad
	x1 := settingsPad + settingsSidebarW + 1
	y0 := settingsPad + settingsHeaderH + settingsRootGap
	y1 := height - 1
	return x0, y0, x1, y1
}

func checkCapsuleAt(t *testing.T, img image.Image, height int, wantCenter float32, label string) ui.Rect {
	t.Helper()
	x0, y0, x1, y1 := capsuleScanRegion(height)
	bounds, ok := whiteCapsuleBounds(img, x0, y0, x1, y1)
	if !ok {
		t.Fatalf("%s: no white capsule found in the sidebar", label)
	}
	inner := float32(settingsSidebarW - 2*settingsSidebarPad)
	if math.Abs(float64(bounds.W-inner)) > 3 || math.Abs(float64(bounds.H-settingsTabItemH)) > 3 {
		t.Errorf("%s: capsule size %.0fx%.0f, want pill about %.0fx%d", label, bounds.W, bounds.H, inner, settingsTabItemH)
	}
	center := bounds.Y + bounds.H/2
	if math.Abs(float64(center-wantCenter)) > 2 {
		t.Errorf("%s: capsule center y = %.1f, want row center %.1f", label, center, wantCenter)
	}
	corner := pixelAt(img, int(bounds.X)+1, int(bounds.Y)+1)
	if corner.R > 120 || corner.G > 120 || corner.B > 120 {
		t.Errorf("%s: capsule top-left corner pixel = %v, want rounded corner showing sidebar background", label, corner)
	}
	edge := pixelAt(img, int(bounds.X)+2, int(center))
	if edge.A < 250 || edge.R < 250 || edge.G < 250 || edge.B < 250 {
		t.Errorf("%s: capsule left edge pixel = %v, want white pill fill", label, edge)
	}
	return bounds
}

func TestSettingsSidebarCapsuleSlides(t *testing.T) {
	if testing.Short() {
		t.Skip("animated capsule slide frames; run without -short")
	}
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	tt := st.tt
	tt.Move(settingsWindowW/2, float32(st.height)-settingsPad/2)
	tt.Frame()
	st.settle()
	genR, ok := tt.Find("General")
	if !ok {
		t.Fatal("General tab label not found")
	}
	clockR, ok := tt.Find("Clock")
	if !ok {
		t.Fatal("Clock tab label not found")
	}
	faceR, ok := tt.Find("Face")
	if !ok {
		t.Fatal("Face tab label not found")
	}
	aboutR, ok := tt.Find("About")
	if !ok {
		t.Fatal("About tab label not found")
	}
	genC := genR.Y + genR.H/2
	clockC := clockR.Y + clockR.H/2
	faceC := faceR.Y + faceR.H/2
	aboutC := aboutR.Y + aboutR.H/2
	if !(faceC < genC && genC < clockC && clockC < aboutC) {
		t.Fatalf("sidebar rows out of order or About not at the bottom: face %.1f general %.1f clock %.1f about %.1f", faceC, genC, clockC, aboutC)
	}
	if aboutC-clockC <= float32(settingsTabItemH+settingsSidebarGap)+6 {
		t.Errorf("gap above bottom About row = %.1f, want a flexible spacer between the top tabs and About", aboutC-clockC)
	}
	img := tt.Image()
	idle := checkCapsuleAt(t, img, st.height, faceC, "settled Face")
	for _, sample := range []struct{ x float32 }{{settingsPad + 14}, {settingsPad + settingsSidebarW - settingsSidebarPad - 6}} {
		c := pixelAt(img, int(sample.x), int(clockC))
		if c.R > 20 || c.G > 20 || c.B > 20 {
			t.Errorf("unselected Clock row pixel at x=%.0f = %v, want plain sidebar background with no button surface", sample.x, c)
		}
	}
	clickTab := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %s tab: %v", label, err)
		}
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("capsule slide to %s did not request animation frames", label)
		}
	}
	slideMid := func(wantLow, wantHigh float32, label string) float32 {
		t.Helper()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("capsule slide toward %s finished before 80ms; capsule snapped", label)
		}
		sx0, sy0, sx1, sy1 := capsuleScanRegion(st.height)
		mid, ok := whiteCapsuleBounds(tt.Image(), sx0, sy0, sx1, sy1)
		if !ok {
			t.Fatalf("no white capsule mid-slide toward %s", label)
		}
		midC := mid.Y + mid.H/2
		if !(midC > wantLow+2 && midC < wantHigh-2) {
			t.Errorf("mid capsule center y = %.1f, want strictly between %.1f and %.1f while sliding to %s", midC, wantLow, wantHigh, label)
		}
		if math.Abs(float64(mid.W-idle.W)) > 1 {
			t.Errorf("mid capsule width %.0f changed from settled %.0f; capsule should only slide vertically", mid.W, idle.W)
		}
		return midC
	}
	clickTab("General")
	slideMid(faceC, genC, "General")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, genC, "settled General")
	clickTab("Clock")
	slideMid(genC, clockC, "Clock")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, clockC, "settled Clock")
	clickTab("About")
	slideMid(clockC, aboutC, "About")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, aboutC, "settled About")
	clickTab("General")
	slideMid(genC, aboutC, "General from About")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, genC, "settled General from About")
	clickTab("Face")
	slideMid(faceC, genC, "Face from General")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, faceC, "settled Face again")
}

func TestSettingsAboutPinnedToSidebarBottom(t *testing.T) {
	now := defaultSettingsNow()
	for _, tc := range []struct {
		name    string
		face    int
		topTabs []string
		hidden  []string
	}{
		{"classic", faceClassic, []string{"Face", "General", "Clock"}, nil},
		{"script", faceScript, []string{"Face", "General", "Clock"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{pinned: defaultPinned, face: tc.face, lang: langEN, settingsTab: settingsTabFace}
			height := settingsWindowHeight(settingsTestWorkArea)
			if height != settingsWindowH {
				t.Fatalf("%s Background tab height = %d, want fixed %d", tc.name, height, settingsWindowH)
			}
			st := newSettingsTesterAt(t, w, settingsWindowW, height, now)
			prevCenter := float32(-100)
			for _, label := range tc.topTabs {
				r, ok := st.tt.Find(label)
				if !ok {
					t.Fatalf("%s sidebar missing %q tab", tc.name, label)
				}
				center := r.Y + r.H/2
				if center < prevCenter+settingsTabItemH+settingsSidebarGap-1 {
					t.Errorf("%s tab %q center %.1f overlaps the row above at %.1f", tc.name, label, center, prevCenter)
				}
				prevCenter = center
			}
			for _, label := range tc.hidden {
				if _, ok := st.tt.Find(label); ok {
					t.Errorf("%s sidebar shows hidden tab %q", tc.name, label)
				}
			}
			about, ok := st.tt.Find("About")
			if !ok {
				t.Fatalf("%s sidebar missing About tab", tc.name)
			}
			aboutCenter := about.Y + about.H/2
			if aboutCenter < prevCenter+settingsTabItemH+settingsSidebarGap+6 {
				t.Errorf("%s About center %.1f is only %.1f below the last top tab %.1f, want a spacer gap above it", tc.name, aboutCenter, aboutCenter-prevCenter, prevCenter)
			}
			wantCenter := float32(st.height) - settingsPad - settingsSidebarPad - settingsTabItemH/2
			if math.Abs(float64(aboutCenter-wantCenter)) > 3 {
				t.Errorf("%s About center = %.1f, want bottom row center %.1f", tc.name, aboutCenter, wantCenter)
			}
		})
	}
}

func TestSettingsTabNormalizesOnFaceChange(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:      defaultPinned,
		face:        faceScript,
		lang:        langEN,
		settingsTab: settingsTabFace,
		now:         func(time.Time) time.Time { return now },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	bringFaceLabelIntoView(st, "Black / White")
	scrollFaceTop(st)
	draft.setFaceDraft(faceClassic)
	draft.refreshSettings()
	st.frame()
	if draft.settingsTab != settingsTabFace {
		t.Fatalf("draft settingsTab = %d after face change, want Face tab kept", draft.settingsTab)
	}
	if w.face != faceScript {
		t.Errorf("base face = %d after draft face change, want script untouched", w.face)
	}
	scrollFaceTop(st)
	assertSettingsLabelsInside(t, st.tt, []string{
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
	if _, ok := st.tt.Find("Black / White"); ok {
		t.Error("Text color controls still shown after the face changed to classic")
	}
	if _, ok := st.tt.Find("Appearance"); ok {
		t.Error("General page shown after the face changed inside the Face tab")
	}
	draft.settingsTab = 99
	draft.refreshSettings()
	st.frame()
	if draft.settingsTab != settingsTabFace {
		t.Fatalf("draft settingsTab = %d after invalid tab, want normalized to %d", draft.settingsTab, settingsTabFace)
	}
	st.frame()
	if _, ok := st.tt.Find("Appearance"); ok {
		t.Error("General page shown after invalid tab normalized to Face")
	}
	scrollFaceTop(st)
	assertSettingsLabelsInside(t, st.tt, []string{
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
}

func TestSettingsSmallWindowScrollsSubtabAndKeepsPreviewFixed(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		settingsTab:  settingsTabFace,
		gallery:      &onlineGallery{list: func(int) ([]onlinePhoto, error) { return nil, nil }, cacheDir: t.TempDir()},
	}
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1200, Height: 440}
	height := settingsWindowHeight(work)
	if height != 424 {
		t.Fatalf("window height on small work area = %d, want 424", height)
	}
	st := newSettingsTesterAt(t, w, settingsWindowW, height, now)
	tt := st.tt
	preview, _ := facePreviewAtTop(t, st)
	if preview.Y != faceContentTop() || math.Abs(float64(preview.H-settingsFacePreviewMinH)) > 0.5 {
		t.Errorf("small-window preview = %+v, want fixed top with min adaptive height %d", preview, settingsFacePreviewMinH)
	}
	selectFaceSubtab(t, st, "Background")
	subTop := faceSubcontentTop(st)
	subBottom := faceContentBottom(st)
	choose, ok := tt.Find("Choose Image…")
	if !ok {
		t.Fatal("Choose Image… label not found in Background tab")
	}
	if choose.Y+choose.H <= subBottom {
		t.Fatalf("Choose Image… at %.1f..%.1f already inside subcontent bottom %.1f; content does not overflow", choose.Y, choose.Y+choose.H, subBottom)
	}
	genBefore, _ := tt.Find("General")
	aboutBefore, ok := tt.Find("About")
	if !ok {
		t.Fatal("About tab label not found")
	}
	bgY := float32((subTop + subBottom) / 2)
	tt.Scroll(faceScrollX, bgY, 0, 300)
	st.frame()
	genAfter, _ := tt.Find("General")
	aboutAfter, _ := tt.Find("About")
	if genBefore != genAfter || aboutBefore != aboutAfter {
		t.Errorf("sidebar moved while scrolling: General %+v -> %+v, About %+v -> %+v", genBefore, genAfter, aboutBefore, aboutAfter)
	}
	previewAfter, _ := facePreviewAtTop(t, st)
	if previewAfter != preview {
		t.Errorf("preview moved while subtab scrolled: %+v -> %+v", preview, previewAfter)
	}
	scrolled, ok := tt.Find("Choose Image…")
	for i := 0; i < 12 && (!ok || scrolled.Y+scrolled.H > subBottom || scrolled.Y < subTop-1); i++ {
		tt.Scroll(faceScrollX, float32((subTop+faceContentBottom(st))/2), 0, 160)
		st.frame()
		scrolled, ok = tt.Find("Choose Image…")
	}
	if !ok {
		t.Fatal("Choose Image… label not found after scrolling")
	}
	if scrolled.Y+scrolled.H > subBottom+1 || scrolled.Y < subTop-1 {
		t.Errorf("Choose Image… at %.1f..%.1f still clipped in %.1f..%.1f", scrolled.Y, scrolled.Y+scrolled.H, subTop, subBottom)
	}
	if scrolled.Y >= choose.Y {
		t.Errorf("Choose Image… did not move up after scrolling: %.1f -> %.1f", choose.Y, scrolled.Y)
	}
	if st.s.scrollState("face-background").Y <= 0 {
		t.Error("Background scroll state did not record scrolling")
	}
}

func TestSettingsDynamicWallpapersAndRotation(t *testing.T) {
	if testing.Short() {
		t.Skip("hundreds of animated preview frames; run without -short")
	}
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(st)
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "Mode", "Single", "Rotate"}, st.width, st.height)
	scrollSubLabelFully(st, "No background")
	scrollSubLabelFully(st, "Mountain dusk")
	scrollSubLabelFully(st, "Beach sunset")
	scrollSubLabelFully(st, "Choose Image…")
	d := st.s.w
	for _, label := range []string{"Dynamic", "Aurora Flow", "Night Drift", "Water Light", "Day Cycle"} {
		scrollSubLabelFully(st, label)
	}
	scrollSubLabelFully(st, "Aurora Flow")
	st.click("Aurora Flow")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeSingle || d.wallpaper.Spec != "live:aurora" || d.background != nil {
		t.Fatalf("after Aurora Flow draft: wallpaper=%+v bitmap=%v", d.wallpaper, d.background != nil)
	}
	if w.wallpaper.Spec == "live:aurora" || len(saved) != 0 {
		t.Errorf("Aurora Flow preview touched base or saved: base=%+v saved=%+v", w.wallpaper, saved)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "live:aurora" || w.wallpaper.Spec != "live:aurora" {
		t.Errorf("Aurora Flow not saved: saved=%+v base=%+v", saved, w.wallpaper)
	}
	scrollSubLabelFully(st, "Day Cycle")
	st.click("Day Cycle")
	st.settle()
	if d.wallpaper.Spec != dayCycleSpec || len(saved) != 1 {
		t.Errorf("Day Cycle draft=%+v saved=%+v", d.wallpaper, saved)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != dayCycleSpec {
		t.Errorf("Day Cycle not saved: %+v", saved)
	}
	scrollSettingsToTop(st, "Rotate")
	st.click("Rotate")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(d.wallpaper.Pool, []string{dayCycleSpec}) || d.wallpaper.IntervalMinutes != defaultRotationMinutes {
		t.Fatalf("rotation enabled draft wallpaper = %+v", d.wallpaper)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 3 || !reflect.DeepEqual(saved[2].Wallpapers[faceBackgroundFlip], d.wallpaper) {
		t.Errorf("rotation config not saved: %+v", saved)
	}
	rot := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
	rot.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(rot)
	rd := rot.s.w
	if rd.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec}) {
		t.Fatalf("reopened rotation draft = %+v", rd.wallpaper)
	}
	assertSettingsLabelsInside(t, rot.tt, []string{"Background", "Mode", "Single", "Rotate", "Rotating · Day Cycle"}, rot.width, rot.height)
	for _, label := range []string{"Every", "5 min", "15 min", "30 min", "1 hour", "1 day"} {
		scrollSubLabelFully(rot, label)
	}
	scrollSubLabelFully(rot, "Choose Image…")
	for _, label := range []string{"Dynamic", "Aurora Flow", "Night Drift"} {
		scrollSubLabelFully(rot, label)
	}
	if _, ok := rot.tt.Find("No background"); ok {
		t.Error("rotation tab shows the No background tile")
	}
	scrollSubLabelFully(rot, "Aurora Flow")
	rot.click("Aurora Flow")
	rot.settle()
	if !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec, "live:aurora"}) {
		t.Errorf("rotation pool after adding Aurora = %v", rd.wallpaper.Pool)
	}
	scrollSubLabelFully(rot, "Aurora Flow")
	rot.click("Aurora Flow")
	rot.settle()
	if !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec}) {
		t.Errorf("rotation pool after removing Aurora = %v", rd.wallpaper.Pool)
	}
	scrollSettingsToTop(rot, "30 min")
	rot.click("30 min")
	rot.settle()
	if rd.wallpaper.IntervalMinutes != 30 {
		t.Errorf("interval after 30 min = %d", rd.wallpaper.IntervalMinutes)
	}
	rot.click("Save")
	rot.settle()
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].IntervalMinutes != 30 {
		t.Errorf("interval change not saved: %+v", saved)
	}
	rot.click("Single")
	rot.settle()
	if rd.wallpaper.Mode != wallpaperModeSingle || rd.wallpaper.Spec != dayCycleSpec || len(rd.wallpaper.Pool) != 0 {
		t.Errorf("back to single draft wallpaper = %+v", rd.wallpaper)
	}
	rot.click("Save")
	rot.settle()
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].Spec != dayCycleSpec || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].Mode != wallpaperModeSingle {
		t.Errorf("single wallpaper after rotation not saved: %+v", saved)
	}
}

func TestSettingsDynamicWallpapersChinese(t *testing.T) {
	if testing.Short() {
		t.Skip("hundreds of animated preview frames; run without -short")
	}
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langZH,
		langPref:     "zh-Hans",
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
		refresh:      func() {},
	}
	st := newSettingsTester(t, w, now)
	st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(st)
	assertSettingsLabelsInside(t, st.tt, []string{"背景", "背景图片", "模式", "单张", "轮换"}, st.width, st.height)
	for _, label := range []string{"无背景图", "雪山云海", "海滩日落", "选择图片…"} {
		scrollSubLabelFully(st, label)
	}
	d := st.s.w
	for _, label := range []string{"动态壁纸", "极光流影", "星夜微光", "水光微澜", "四时轮转"} {
		scrollSubLabelFully(st, label)
	}
	scrollSubLabelFully(st, "极光流影")
	st.click("极光流影")
	st.settle()
	if d.wallpaper.Spec != "live:aurora" || w.wallpaper.Spec == "live:aurora" || len(saved) != 0 {
		t.Errorf("极光流影 draft=%+v base=%+v saved=%+v", d.wallpaper, w.wallpaper, saved)
	}
	st.click("保存")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundScript].Spec != "live:aurora" {
		t.Errorf("极光流影 not saved: %+v", saved)
	}
	scrollSettingsToTop(st, "轮换")
	st.click("轮换")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeRotation || len(saved) != 1 {
		t.Fatalf("mode after 轮换 = %+v saved=%+v", d.wallpaper, saved)
	}
	st.click("保存")
	st.settle()
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundScript].Mode != wallpaperModeRotation {
		t.Errorf("轮换 not saved: %+v", saved)
	}
	rot := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
	rot.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	openBackgroundSection(rot)
	rd := rot.s.w
	assertSettingsLabelsInside(t, rot.tt, []string{"背景", "模式", "单张", "轮换", "轮换中 · 极光流影"}, rot.width, rot.height)
	for _, label := range []string{"间隔", "5 分钟", "15 分钟", "30 分钟", "1 小时", "1 天"} {
		scrollSubLabelFully(rot, label)
	}
	scrollSubLabelFully(rot, "选择图片…")
	for _, label := range []string{"动态壁纸", "极光流影", "四时轮转"} {
		scrollSubLabelFully(rot, label)
	}
	if _, ok := rot.tt.Find("无背景图"); ok {
		t.Error("rotation mode shows the 无背景图 tile")
	}
	scrollSettingsToTop(rot, "1 小时")
	rot.click("1 小时")
	rot.settle()
	if rd.wallpaper.IntervalMinutes != 60 {
		t.Errorf("interval after 1 小时 = %d", rd.wallpaper.IntervalMinutes)
	}
	rot.click("保存")
	rot.settle()
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundScript].IntervalMinutes != 60 {
		t.Errorf("1 小时 interval not saved: %+v", saved)
	}
}

func TestSettingsSidebarTabsLeftAligned(t *testing.T) {
	now := defaultSettingsNow()
	padLeft := settingsPad + settingsSidebarPad + settingsTabTextPad
	w := &widget{pinned: defaultPinned, face: faceScript, lang: langEN}
	st := newSettingsTester(t, w, now)
	st.tt.Move(settingsWindowW/2, float32(st.height)-settingsPad/2)
	st.tt.Frame()
	st.settle()
	img := st.tt.Image()
	for _, label := range []string{"General", "Clock", "Face", "About"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("missing tab %q", label)
		}
		minX := 1 << 30
		for y := int(r.Y) + 12; y < int(r.Y+r.H)-12; y++ {
			for x := int(r.X) + 6; x < int(r.X+r.W)-6; x++ {
				c := pixelAt(img, x, y)
				ink := c.A > 200 && c.R < 120
				if label != "Face" {
					ink = c.A > 200 && c.R > 100
				}
				if ink && x < minX {
					minX = x
				}
			}
		}
		if minX == 1<<30 {
			t.Fatalf("tab %q has no visible text pixels", label)
		}
		if float64(minX) < float64(padLeft)-1 || float64(minX) > float64(padLeft)+3 {
			t.Errorf("tab %q text starts at x=%d, want left aligned near %d", label, minX, padLeft)
		}
	}
}

func TestSettingsFaceFirstDefaultAndOrder(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	st := newSettingsTester(t, w, now)
	tt := st.tt
	tt.Move(settingsWindowW/2, float32(st.height)-settingsPad/2)
	tt.Frame()
	st.settle()
	if settingsTabFace != 0 {
		t.Fatalf("settingsTabFace = %d, want zero value", settingsTabFace)
	}
	if got, want := settingsVisibleTabs(w), []int{settingsTabFace, settingsTabGeneral, settingsTabClock, settingsTabAbout}; !reflect.DeepEqual(got, want) {
		t.Fatalf("settingsVisibleTabs = %v, want %v", got, want)
	}
	if st.s.w.settingsTab != settingsTabFace {
		t.Fatalf("fresh settings tab = %d, want Face (%d)", st.s.w.settingsTab, settingsTabFace)
	}
	faceContent := []string{"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text"}
	assertSettingsLabelsInside(t, tt, faceContent, st.width, st.height)
	for _, label := range []string{"Appearance", "Time format", "Updates"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("fresh Face tab shows other tab content %q", label)
		}
	}
	faceR, ok := tt.Find("Face")
	if !ok {
		t.Fatal("Face tab label not found")
	}
	genR, ok := tt.Find("General")
	if !ok {
		t.Fatal("General tab label not found")
	}
	clockR, ok := tt.Find("Clock")
	if !ok {
		t.Fatal("Clock tab label not found")
	}
	aboutR, ok := tt.Find("About")
	if !ok {
		t.Fatal("About tab label not found")
	}
	faceC := faceR.Y + faceR.H/2
	genC := genR.Y + genR.H/2
	clockC := clockR.Y + clockR.H/2
	aboutC := aboutR.Y + aboutR.H/2
	if !(faceC < genC && genC < clockC && clockC < aboutC) {
		t.Fatalf("sidebar row order = face %.1f, general %.1f, clock %.1f, about %.1f; want Face < General < Clock < About", faceC, genC, clockC, aboutC)
	}
	wantAbout := float32(st.height) - settingsPad - settingsSidebarPad - settingsTabItemH/2
	if math.Abs(float64(aboutC-wantAbout)) > 3 {
		t.Errorf("About center = %.1f, want pinned bottom row center %.1f", aboutC, wantAbout)
	}
	if aboutC-clockC <= float32(settingsTabItemH+settingsSidebarGap)+6 {
		t.Errorf("gap above About = %.1f, want flexible spacer under Clock", aboutC-clockC)
	}
	checkCapsuleAt(t, tt.Image(), st.height, faceC, "fresh Face default")
	for _, label := range []string{"General", "Clock"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %s tab: %v", label, err)
		}
		tt.Frame()
		settleSettings(t, tt)
	}
	if st.s.w.settingsTab != settingsTabClock {
		t.Fatalf("tab after clicking Clock = %d, want Clock", st.s.w.settingsTab)
	}
	checkCapsuleAt(t, tt.Image(), st.height, clockC, "Clock selected")
	if err := tt.Click("Face"); err != nil {
		t.Fatalf("clicking Face tab: %v", err)
	}
	tt.Frame()
	settleSettings(t, tt)
	if st.s.w.settingsTab != settingsTabFace {
		t.Fatalf("tab after clicking Face = %d, want Face", st.s.w.settingsTab)
	}
	checkCapsuleAt(t, tt.Image(), st.height, faceC, "Face selected again")
	assertSettingsLabelsInside(t, tt, faceContent, st.width, st.height)
	for _, invalid := range []int{-1, 99} {
		draft := &widget{settingsTab: invalid}
		settingsNormalizeTab(draft)
		if draft.settingsTab != settingsTabFace {
			t.Errorf("settingsNormalizeTab(%d) = %d, want Face %d", invalid, draft.settingsTab, settingsTabFace)
		}
	}
	kept := &widget{settingsTab: settingsTabFace}
	settingsNormalizeTab(kept)
	if kept.settingsTab != settingsTabFace {
		t.Errorf("settingsNormalizeTab changed Face to %d", kept.settingsTab)
	}
	general := &widget{settingsTab: settingsTabGeneral}
	settingsNormalizeTab(general)
	if general.settingsTab != settingsTabGeneral {
		t.Errorf("settingsNormalizeTab changed General to %d", general.settingsTab)
	}
}

func TestSettingsWindowIsNotAlwaysOnTop(t *testing.T) {
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	s := newSettingsWindow(w, nil)
	opts := s.windowOptions(120, 80, settingsWindowH)
	if opts.AlwaysOnTop {
		t.Error("settings window options set AlwaysOnTop; settings should not stay pinned like the clock")
	}
	if opts.Width != settingsWindowW || opts.Height != settingsWindowH {
		t.Errorf("settings window size = %dx%d, want %dx%d", opts.Width, opts.Height, settingsWindowW, settingsWindowH)
	}
	if opts.Position == nil || opts.Position.X != 120 || opts.Position.Y != 80 {
		t.Errorf("settings window position = %+v, want (120, 80)", opts.Position)
	}
}
