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
	now := defaultSettingsNow()
	if len(times) > 0 && !times[0].IsZero() {
		now = times[0]
	}
	return newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
}

func (st *settingsTester) syncSize() {
	h := settingsWindowHeight(settingsTestWorkArea)
	if h != st.height {
		st.tt.SetSize(settingsWindowW, h)
		st.height = h
	}
}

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
	if d.theme != "dark" || w.theme != "" {
		t.Errorf("after Dark draft: draft=%q desktop=%q", d.theme, w.theme)
	}
	if len(saved) != 0 {
		t.Errorf("Dark persisted before Save: %+v", saved)
	}
	click("Save")
	if w.theme != "dark" || !w.isDark() || len(saved) != 1 || saved[0].Theme != "dark" {
		t.Errorf("after Save Dark: theme=%q saved=%+v", w.theme, saved)
	}
	click("Light")
	if d.theme != "light" || w.theme != "dark" {
		t.Errorf("after Light draft: draft=%q desktop=%q", d.theme, w.theme)
	}
	click("Save")
	if w.theme != "light" || len(saved) != 2 || saved[1].Theme != "light" {
		t.Errorf("after Save Light: theme=%q saved=%+v", w.theme, saved)
	}
	click("System")
	if d.theme != "" || w.theme != "light" {
		t.Errorf("after System draft: draft=%q desktop=%q", d.theme, w.theme)
	}
	click("Save")
	if w.theme != "" || w.isDark() || len(saved) != 3 || saved[2].Theme != "" {
		t.Errorf("after Save System: theme=%q saved=%+v", w.theme, saved)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh main window")
	}
	st.switchTab("Clock")
	if _, ok := tt.Find("Appearance"); ok {
		t.Error("Clock tab shows the Appearance section")
	}
	assertSettingsLabelsInside(t, tt, []string{
		"Clock", "Time zone", "Serbia · Belgrade", "Change Time Zone…", "Time format", "24-hour", "12-hour", "Always on top",
		"Always on top: On", "Start with Windows", "Start with Windows: Off",
	}, st.width, st.height)
	savedCount := len(saved)
	click("12-hour")
	if !d.hour12 || w.hour12 {
		t.Errorf("12-hour draft: draft=%v desktop=%v", d.hour12, w.hour12)
	}
	if len(saved) != savedCount {
		t.Errorf("12-hour persisted during draft preview: %+v", saved[savedCount:])
	}
	click("24-hour")
	if d.hour12 {
		t.Errorf("24-hour did not clear draft hour12: %v", d.hour12)
	}
	if len(saved) != savedCount {
		t.Errorf("24-hour persisted during draft preview: %+v", saved[savedCount:])
	}
	click("Always on top: On")
	if d.pinned || !w.pinned {
		t.Errorf("Always on top draft: draft=%v desktop=%v, want draft false desktop true", d.pinned, w.pinned)
	}
	if _, ok := tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	select {
	case v := <-pinCh:
		t.Errorf("pin callback called during draft preview: %v", v)
	default:
	}
	click("Save")
	select {
	case v := <-pinCh:
		if v {
			t.Error("pin callback got true after unpin, want false")
		}
	case <-time.After(time.Second):
		t.Error("pin callback was not called after Save")
	}
	if w.pinned {
		t.Error("desktop still pinned after Save")
	}
	click("Always on top: Off")
	if !d.pinned {
		t.Error("switch did not re-pin draft")
	}
	if _, ok := tt.Find("Always on top: On"); !ok {
		t.Error("switch label did not update back to Always on top: On")
	}
	click("Save")
	select {
	case v := <-pinCh:
		if !v {
			t.Error("pin callback got false after re-pin Save, want true")
		}
	case <-time.After(time.Second):
		t.Error("pin callback was not called on re-pin Save")
	}
	if !w.pinned {
		t.Error("desktop not re-pinned after Save")
	}
	click("Start with Windows: Off")
	if !d.startAtLogin || w.startAtLogin || loginOn || len(loginCalls) != 0 {
		t.Errorf("startup draft: draft=%v desktop=%v loginOn=%v calls=%v", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	click("Save")
	if !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on after Save: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	if _, ok := tt.Find("Start with Windows: On"); !ok {
		t.Error("startup toggle label did not switch to On after Save")
	}
	click("Start with Windows: On")
	if d.startAtLogin {
		t.Error("startup switch did not clear draft startAtLogin")
	}
	click("Save")
	if w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off after Save: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	loginFail = true
	click("Start with Windows: Off")
	click("Save")
	if w.startAtLogin || !d.loginErr {
		t.Errorf("login failure: desktop startAtLogin=%v draft loginErr=%v, want false and error", w.startAtLogin, d.loginErr)
	}
	if _, ok := tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	st.switchTab("General")
	click("English")
	if d.lang != langEN || d.langPref != "en" || w.langPref != "" {
		t.Errorf("English choice draft: lang=%q pref=%q desktopPref=%q", d.lang, d.langPref, w.langPref)
	}
	click("Save")
	if w.langPref != "en" || saved[len(saved)-1].Language != "en" {
		t.Errorf("English not saved: desktopPref=%q saved=%+v", w.langPref, saved[len(saved)-1])
	}
	click("System language")
	if d.lang != langEN || d.langPref != "" {
		t.Errorf("System language choice draft: lang=%q pref=%q", d.lang, d.langPref)
	}
	click("Save")
	if w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language not saved: desktopPref=%q saved=%+v", w.langPref, saved[len(saved)-1])
	}
	click("简体中文")
	if d.lang != langZH || d.langPref != "zh-Hans" || w.lang != langEN {
		t.Errorf("Chinese choice draft: draftLang=%q pref=%q desktopLang=%q", d.lang, d.langPref, w.lang)
	}
	if _, ok := tt.Find("设置"); !ok {
		t.Error("settings panel did not relocalize to Chinese in draft")
	}
	for _, label := range []string{"通用", "时钟", "表盘", "关于", "最小化", "全屏", "关闭"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("Chinese settings panel missing %q", label)
		}
	}
	click("保存")
	if w.lang != langZH || w.langPref != "zh-Hans" || saved[len(saved)-1].Language != "zh-Hans" {
		t.Errorf("Chinese not saved: desktopLang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
	}
	click("跟随系统语言")
	if d.lang != langEN || d.langPref != "" {
		t.Errorf("System language choice after Chinese draft: lang=%q pref=%q", d.lang, d.langPref)
	}
	click("Save")
	if w.lang != langEN || w.langPref != "" || saved[len(saved)-1].Language != "" {
		t.Errorf("System language after Chinese not saved: desktopLang=%q pref=%q saved=%+v", w.lang, w.langPref, saved[len(saved)-1])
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
		updateAvailable: "0.3.0",
		checkUpdate:     func() {},
	}
	st := newSettingsTester(t, w, now)
	d := st.s.w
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
	if d.theme != "dark" || w.theme != "" {
		t.Errorf("theme draft=%q desktop=%q, want dark draft only", d.theme, w.theme)
	}
	st.click("保存")
	if w.theme != "dark" {
		t.Errorf("theme = %q, want dark after Chinese 深色 Save", w.theme)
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
	scrollSettingsToTop(st, "Caveat")
	if _, ok := st.tt.Find("背景图片"); ok {
		t.Error("handwritten Face tab shows background settings heading")
	}
	if _, ok := st.tt.Find("选择图片…"); ok {
		t.Error("handwritten Face tab shows background choose button")
	}
	st.click("保存")
	if w.handFont != "caveat" {
		t.Errorf("handFont = %q after Chinese Caveat Save, want caveat", w.handFont)
	}
	st.switchTab("关于")
	assertSettingsLabelsInside(t, st.tt, []string{
		"更新", "版本 " + currentAppVersion(), "有可用更新：v0.3.0",
		"启动后自动检查，之后每天检查一次。", "检查更新", "打开发布页",
	}, st.width, st.height)
	zw := &widget{pinned: defaultPinned, face: faceScript, lang: langZH}
	zst := newSettingsTester(t, zw, now)
	zd := zst.s.w
	assertSettingsLabelsInside(t, zst.tt, []string{
		"设置", "通用", "时钟", "表盘", "关于",
	}, zst.width, zst.height)
	zst.switchTab("表盘")
	for _, label := range []string{
		"文字颜色", "样式", "纯色", "渐变", "液态玻璃", "黑白", "白色", "黑色", "灰色", "红色", "橙色", "黄色", "绿色", "青色", "蓝色", "紫色", "粉色", "自定义…",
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
				pinned:   defaultPinned,
				face:     tc.face,
				lang:     langEN,
				now:      fixed,
				saveLook: func(p prefs) { saved = append(saved, p) },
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
				for _, label := range []string{"This background belongs to the selected face only.", "Background", "No image", "No background", "Choose Image…"} {
					bringFaceLabelIntoView(st, label)
					if !hasLabel(st.tt, label) {
						t.Errorf("script Face tab missing background label %q", label)
					}
				}
			}
			for _, label := range []string{
				"Handwriting", "Used by the handwritten faces.", "System script",
				"Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico",
			} {
				bringFaceLabelIntoView(st, label)
			}
			if tc.face == faceScript {
				for _, label := range []string{"Text color", "Style", "Solid", "Gradient", "Liquid Glass", "Black / White", "Custom…"} {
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
			if draft.handFont != "" {
				t.Errorf("draft handFont = %q after System script, want empty", draft.handFont)
			}
			if len(saved) != 0 {
				t.Errorf("saved = %+v after System script, want no save before Save", saved)
			}
			bringFaceLabelIntoView(st, "Caveat")
			st.click("Caveat")
			st.settle()
			st.click("Save")
			st.settle()
			if len(saved) != 1 || saved[0].Font != "caveat" {
				t.Errorf("saved = %+v after Save, want font caveat", saved)
			}
			if w.handFont != "caveat" {
				t.Errorf("base handFont = %q after Save, want caveat", w.handFont)
			}
			if _, ok := st.tt.Find("Remove"); ok {
				t.Errorf("%s Face tab shows Remove", tc.name)
			}
			st.switchTab("General")
			st.click("Dark")
			st.settle()
			if draft.theme != "dark" || w.theme != "" {
				t.Errorf("theme draft=%q base=%q after Dark, want draft only", draft.theme, w.theme)
			}
		})
	}
}

func TestSettingsTabsHideHandwritingOnOtherFaces(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	for _, face := range []int{faceClassic, faceFlip} {
		w := &widget{pinned: defaultPinned, face: face, lang: langEN, now: fixed}
		st := newSettingsTester(t, w, now)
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
			for _, label := range []string{"This background belongs to the selected face only.", "Background", "No image", "No background", "Choose Image…"} {
				bringFaceLabelIntoView(st, label)
				if !hasLabel(st.tt, label) {
					t.Errorf("flip Face tab missing %q", label)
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
		"Check for Updates", "Open Releases",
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
		"Text color", "Style", "Solid", "Gradient", "Liquid Glass",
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
		"Style", "Solid", "Gradient", "Liquid Glass",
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
		"Style", "Solid", "Gradient", "Liquid Glass",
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
		"文字颜色", "样式", "纯色", "渐变", "液态玻璃",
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
		"样式", "纯色", "渐变", "液态玻璃",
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
	draft := faceDraftForTest(st)
	st.switchTab("Face")
	tt := st.tt
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "General", "Clock", "Face", "About",
		"Preview", "Face style", "Classic face", "Handwritten face", "Flip clock", "Handwritten text",
	}, st.width, st.height)
	for _, label := range []string{"No image", "No background", "Choose Image…"} {
		bringFaceLabelIntoView(st, label)
		if !hasLabel(tt, label) {
			t.Errorf("script Face tab missing background label %q", label)
		}
	}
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
		"Saturation and brightness", "Hue", "Opacity", "Hex", "Red", "Orange", "Yellow", "Green", "Teal", "Blue", "Purple", "Pink", "Gray", "Black",
	}, st.width, st.height)
	for _, label := range []string{"Black / White", "Custom…", "No image", "No background", "Choose Image…"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("picker view still shows palette label %q", label)
		}
	}
	if _, ok := tt.Find("#2f2b25"); !ok {
		t.Error("picker view does not show the initial hex color #2f2b25")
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
	assertSettingsLabelsInside(t, tt, []string{"Settings", "General", "Clock", "Face", "About", "Appearance", "Theme", "System", "Light", "Dark"}, 1000, 700)
	origin := settingsPad + (float32(1000)-2*settingsPad-float32(settingsSidebarW+settingsBodyGap+settingsContentW))/2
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
}

func TestSettingsWindowHeightAndPosition(t *testing.T) {
	cases := []struct {
		work mygo.Rectangle
		want int
	}{
		{mygo.Rectangle{Height: 1032}, 720},
		{mygo.Rectangle{Height: 900}, 720},
		{mygo.Rectangle{Height: 700}, 652},
		{mygo.Rectangle{Height: 500}, 480},
		{mygo.Rectangle{Height: 440}, 424},
		{mygo.Rectangle{Height: 300}, 284},
		{mygo.Rectangle{Height: 200}, 184},
		{mygo.Rectangle{Height: 100}, 160},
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
	st := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowMaxH, now)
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
	tileW := (innerW - 2*backgroundTileGap) / 3
	for _, face := range []int{faceFlip, faceScript} {
		w := &widget{pinned: defaultPinned, face: face, lang: langEN}
		st := newSettingsTester(t, w, now)
		openBackgroundPage(st)
		scrollSettingsToTop(st, "Background")
		assertSettingsLabelsInside(t, st.tt, []string{"Background", "No image"}, st.width, st.height)
		scrollSettingsToTop(st, "Choose Image…")
		assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
		scrollSettingsBy(st, -5000)
		scrollSettingsToTop(st, "Background")
		scrollSettingsBy(st, 120)
		rects := make([]ui.Rect, len(tileLabels))
		for i, label := range tileLabels {
			r, ok := st.tt.Find(label)
			if !ok {
				t.Fatalf("face %d missing tile label %q", face, label)
			}
			rects[i] = r
			if math.Abs(float64(r.W-tileW)) > 0.5 || math.Abs(float64(r.H-backgroundTileH)) > 0.5 {
				t.Errorf("face %d tile %q size = %.1fx%.1f, want %.1fx%d", face, label, r.W, r.H, tileW, backgroundTileH)
			}
		}
		if len(rects) != 13 {
			t.Fatalf("face %d tile count = %d, want 13", face, len(rects))
		}
		for i := range rects {
			row, col := i/3, i%3
			if col > 0 {
				prev := rects[i-1]
				if math.Abs(float64(rects[i].Y-prev.Y)) > 0.5 {
					t.Errorf("face %d row %d col %d y = %.1f, want %.1f", face, row, col, rects[i].Y, prev.Y)
				}
				if gap := rects[i].X - (prev.X + prev.W); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
					t.Errorf("face %d row %d gap after col %d = %.1f, want %d", face, row, col-1, gap, backgroundTileGap)
				}
			} else if row > 0 {
				if gap := rects[i].Y - (rects[i-3].Y + rects[i-3].H); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
					t.Errorf("face %d row gap = %.1f, want %d", face, gap, backgroundTileGap)
				}
			}
		}
	}
}

func TestSettingsBackgroundPresetSelection(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	refreshCalls := 0
	pickerCalls := make(chan string, 1)
	w := &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     langEN,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
		backgroundPicker: func(title string, parent *mygo.Window) (string, error) {
			pickerCalls <- title
			return "", nil
		},
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "Background")
	d := st.s.w
	if got := countSettingsText(st.tt, "Beach sunset"); got != 1 {
		t.Fatalf("Beach sunset labels before selection = %d, want 1 tile label", got)
	}
	noneRect, ok := st.tt.Find("No background")
	if !ok {
		t.Fatal("No background tile not found")
	}
	noneEdgeX := int(math.Round(float64(noneRect.X + noneRect.W/2)))
	noneEdgeY := int(noneRect.Y) + 1
	if c := pixelAt(st.tt.Image(), noneEdgeX, noneEdgeY); c.R < 230 || c.G < 230 || c.B < 230 || c.A < 230 {
		t.Errorf("No background tile edge pixel without a background = %v, want white outline", c)
	}
	st.click("Beach sunset")
	if d.wallpaper.Spec != "builtin:beach" || d.background == nil || d.backgroundErr {
		t.Errorf("after Beach sunset draft: path=%q background=%v err=%v", d.wallpaper.Spec, d.background != nil, d.backgroundErr)
	}
	if w.wallpaper.Spec != "" || w.background != nil {
		t.Errorf("desktop widget changed before Save: path=%q background=%v", w.wallpaper.Spec, w.background != nil)
	}
	if c := pixelAt(st.tt.Image(), noneEdgeX, noneEdgeY); c.R > 120 || c.G > 120 || c.B > 120 {
		t.Errorf("No background tile edge pixel after choosing a preset = %v, want unselected", c)
	}
	if len(saved) != 0 {
		t.Errorf("saved on preview = %+v, want draft only", saved)
	}
	if refreshCalls != 0 {
		t.Errorf("preview refreshed desktop %d times before Save, want 0", refreshCalls)
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "builtin:beach" {
		t.Errorf("saved = %+v, want background builtin:beach", saved)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh the main window")
	}
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("desktop spec after Save = %q, want builtin:beach", w.wallpaper.Spec)
	}
	if got := countSettingsText(st.tt, "Beach sunset"); got != 2 {
		t.Errorf("Beach sunset labels after selection = %d, want status and tile", got)
	}
	if r, ok := st.tt.Find("Beach sunset"); !ok || r.W < 300 {
		t.Errorf("status label rect = %+v ok=%v, want full-width preset name", r, ok)
	}
	starryRect, ok := st.tt.Find("Starry peak")
	if !ok {
		t.Fatal("Starry peak tile not found")
	}
	edgeX := int(math.Round(float64(starryRect.X + starryRect.W/2)))
	edgeY := int(starryRect.Y) + 1
	beforeEdge := pixelAt(st.tt.Image(), edgeX, edgeY)
	st.click("Starry peak")
	if d.wallpaper.Spec != "builtin:night-peak" {
		t.Errorf("backgroundPath = %q after Starry peak, want builtin:night-peak", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("desktop spec changed on Starry preview = %q, want builtin:beach", w.wallpaper.Spec)
	}
	if len(saved) != 1 {
		t.Errorf("saved on Starry preview = %+v, want draft only", saved)
	}
	if got := countSettingsText(st.tt, "Starry peak"); got != 2 {
		t.Errorf("Starry peak labels after selection = %d, want status and tile", got)
	}
	if got := countSettingsText(st.tt, "Beach sunset"); got != 1 {
		t.Errorf("Beach sunset labels after switching = %d, want tile only", got)
	}
	afterEdge := pixelAt(st.tt.Image(), edgeX, edgeY)
	if afterEdge == beforeEdge {
		t.Errorf("selected tile edge pixel unchanged at %v; want outline", afterEdge)
	}
	if afterEdge.R < 230 || afterEdge.G < 230 || afterEdge.B < 230 || afterEdge.A < 230 {
		t.Errorf("selected tile edge pixel = %v, want white outline", afterEdge)
	}
	if c := pixelAt(st.tt.Image(), edgeX, int(starryRect.Y+32)); c.A < 200 {
		t.Errorf("selected tile center pixel = %v, want visible thumbnail image", c)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != "builtin:night-peak" {
		t.Errorf("saved = %+v, want background builtin:night-peak", saved)
	}
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	st.click("No background")
	if d.wallpaper.Spec != "" || d.background != nil || d.backgroundErr {
		t.Errorf("after No background draft: path=%q background=%v err=%v, want cleared", d.wallpaper.Spec, d.background != nil, d.backgroundErr)
	}
	if w.wallpaper.Spec != "builtin:night-peak" {
		t.Errorf("desktop spec changed on No background preview = %q, want builtin:night-peak", w.wallpaper.Spec)
	}
	if len(saved) != 2 {
		t.Errorf("saved on No background preview = %+v, want draft only", saved)
	}
	st.click("Save")
	if len(saved) != 3 || saved[2].Wallpapers[faceBackgroundFlip].Spec != "" {
		t.Errorf("saved after No background = %+v, want empty background", saved)
	}
	if got := countSettingsText(st.tt, "No image"); got != 1 {
		t.Errorf("No image labels after No background = %d, want 1", got)
	}
	if got := countSettingsText(st.tt, "No background"); got != 1 {
		t.Errorf("No background labels after clearing = %d, want tile only", got)
	}
	if got := countSettingsText(st.tt, "Starry peak"); got != 1 {
		t.Errorf("Starry peak labels after No background = %d, want tile only", got)
	}
	if _, ok := st.tt.Find("Remove"); ok {
		t.Error("Remove button shown after clearing the background")
	}
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	if c := pixelAt(st.tt.Image(), edgeX, edgeY); c != beforeEdge {
		t.Errorf("unselected tile edge pixel = %v, want original %v", c, beforeEdge)
	}
	if c := pixelAt(st.tt.Image(), noneEdgeX, noneEdgeY); c.R < 230 || c.G < 230 || c.B < 230 || c.A < 230 {
		t.Errorf("No background tile edge pixel after clearing = %v, want white outline", c)
	}
	scrollSettingsToTop(st, "Choose Image…")
	if err := st.tt.Click("Choose Image…"); err != nil {
		t.Fatalf("clicking Choose Image…: %v", err)
	}
	st.tt.Frame()
	select {
	case title := <-pickerCalls:
		if title != w.lang.tr("settings_background_pick_title") {
			t.Errorf("picker title = %q, want %q", title, w.lang.tr("settings_background_pick_title"))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Choose Image… did not open the picker")
	}
}

func TestSettingsBackgroundPresetChinese(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	names := []string{"雪山云海", "海滩日落", "林间阳光", "云雾山脊", "星空山峰", "碧绿湖泊", "粗野几何", "混凝土阶梯", "沙丘波纹", "雾中森林", "暮色海崖", "孤灯"}
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langZH,
		langPref: "zh-Hans",
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "背景图片")
	assertSettingsLabelsInside(t, st.tt, append([]string{"背景图片", "未设置"}, names[:6]...), st.width, st.height)
	d := st.s.w
	if got := countSettingsText(st.tt, "海滩日落"); got != 1 {
		t.Fatalf("海滩日落 labels before selection = %d, want 1 tile label", got)
	}
	st.click("海滩日落")
	if d.wallpaper.Spec != "builtin:beach" {
		t.Errorf("backgroundPath = %q after 海滩日落, want builtin:beach", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec != "" {
		t.Errorf("desktop spec changed before Save = %q, want untouched", w.wallpaper.Spec)
	}
	if len(saved) != 0 {
		t.Errorf("saved on preview = %+v, want draft only", saved)
	}
	st.click("保存")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundScript].Spec != "builtin:beach" {
		t.Errorf("saved = %+v, want background builtin:beach", saved)
	}
	if got := countSettingsText(st.tt, "海滩日落"); got != 2 {
		t.Errorf("海滩日落 labels after selection = %d, want status and tile", got)
	}
	if r, ok := st.tt.Find("海滩日落"); !ok || r.W < 300 {
		t.Errorf("status label rect = %+v ok=%v, want full-width preset name", r, ok)
	}
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "背景图片")
	st.click("无背景图")
	if d.wallpaper.Spec != "" || d.background != nil || d.backgroundErr {
		t.Errorf("after 无背景图 draft: path=%q background=%v err=%v, want cleared", d.wallpaper.Spec, d.background != nil, d.backgroundErr)
	}
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("desktop spec changed on 无背景图 preview = %q, want builtin:beach", w.wallpaper.Spec)
	}
	if len(saved) != 1 {
		t.Errorf("saved on preview = %+v, want draft only", saved)
	}
	st.click("保存")
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundScript].Spec != "" {
		t.Errorf("saved after 无背景图 = %+v, want empty background", saved)
	}
	if got := countSettingsText(st.tt, "未设置"); got != 1 {
		t.Errorf("未设置 labels after 无背景图 = %d, want 1", got)
	}
	if _, ok := st.tt.Find("移除"); ok {
		t.Error("移除 button shown after clearing the background")
	}
	scrollSettingsToTop(st, "选择图片…")
	assertSettingsLabelsInside(t, st.tt, []string{"选择图片…"}, st.width, st.height)
}

func TestSettingsFixedHeight(t *testing.T) {
	big := settingsTestWorkArea
	if got := settingsWindowHeight(big); got != settingsWindowH {
		t.Errorf("fixed height on large work area = %d, want %d", got, settingsWindowH)
	}
	if settingsWindowH > settingsWindowMaxH {
		t.Errorf("settingsWindowH = %d exceeds max %d", settingsWindowH, settingsWindowMaxH)
	}
	if settingsMinH > settingsWindowH {
		t.Errorf("settingsMinH = %d exceeds fixed height %d", settingsMinH, settingsWindowH)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 500}); got != settingsMinH {
		t.Errorf("small work area height = %d, want minimum %d", got, settingsMinH)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 440}); got != 424 {
		t.Errorf("work area just under min = %d, want 424", got)
	}
	if got := settingsWindowHeight(mygo.Rectangle{Width: 1200, Height: 300}); got != 284 {
		t.Errorf("tiny work area height = %d, want 284", got)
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
		{"general", nil, append(sidebar, "Appearance", "Theme", "System", "Language", "简体中文")},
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
		{"about", func(w *widget) { w.settingsTab = settingsTabAbout }, append(sidebar, "Updates", "Check for Updates", "Open Releases")},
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
	if !(genC < clockC && clockC < faceC && faceC < aboutC) {
		t.Fatalf("sidebar rows out of order or About not at the bottom: %.1f %.1f %.1f %.1f", genC, clockC, faceC, aboutC)
	}
	if aboutC-faceC <= float32(settingsTabItemH+settingsSidebarGap)+6 {
		t.Errorf("gap above bottom About row = %.1f, want a flexible spacer between the top tabs and About", aboutC-faceC)
	}
	img := tt.Image()
	idle := checkCapsuleAt(t, img, st.height, genC, "settled General")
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
	clickTab("Clock")
	slideMid(genC, clockC, "Clock")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, clockC, "settled Clock")
	clickTab("Face")
	slideMid(clockC, faceC, "Face")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, faceC, "settled Face")
	clickTab("About")
	slideMid(faceC, aboutC, "About")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, aboutC, "settled About")
	clickTab("Clock")
	slideMid(clockC, aboutC, "Clock from About")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	st.settle()
	checkCapsuleAt(t, tt.Image(), st.height, clockC, "settled Clock again")
}

func TestSettingsAboutPinnedToSidebarBottom(t *testing.T) {
	now := defaultSettingsNow()
	for _, tc := range []struct {
		name    string
		face    int
		topTabs []string
		hidden  []string
	}{
		{"classic", faceClassic, []string{"General", "Clock", "Face"}, nil},
		{"script", faceScript, []string{"General", "Clock", "Face"}, nil},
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
	if draft.settingsTab != settingsTabGeneral {
		t.Fatalf("draft settingsTab = %d after invalid tab, want normalized to %d", draft.settingsTab, settingsTabGeneral)
	}
	st.frame()
	if _, ok := st.tt.Find("Appearance"); !ok {
		t.Error("normalized General page not shown after invalid tab")
	}
}

func TestSettingsMaxHeightScrollsOverflow(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceScript, lang: langEN, settingsTab: settingsTabFace}
	work := mygo.Rectangle{X: 0, Y: 0, Width: 1200, Height: 440}
	height := settingsWindowHeight(work)
	if height != 424 {
		t.Fatalf("window height on small work area = %d, want 424", height)
	}
	st := newSettingsTesterAt(t, w, settingsWindowW, height, now)
	tt := st.tt
	choose, ok := tt.Find("Choose Image…")
	if !ok {
		t.Fatal("Choose Image… label not found")
	}
	if choose.Y+choose.H <= float32(st.height) {
		t.Fatalf("Choose Image… at %.1f..%.1f already inside %d-high window; content does not overflow", choose.Y, choose.Y+choose.H, st.height)
	}
	genBefore, _ := tt.Find("General")
	aboutBefore, ok := tt.Find("About")
	if !ok {
		t.Fatal("About tab label not found")
	}
	contentTop := float32(settingsPad + settingsHeaderH + settingsRootGap)
	tt.Scroll(340, float32(st.height)/2, 0, 300)
	tt.Frame()
	genAfter, _ := tt.Find("General")
	aboutAfter, _ := tt.Find("About")
	if genBefore != genAfter || aboutBefore != aboutAfter {
		t.Errorf("sidebar moved while scrolling: General %+v -> %+v, About %+v -> %+v, want fixed sidebar", genBefore, genAfter, aboutBefore, aboutAfter)
	}
	scrolled, ok := tt.Find("Choose Image…")
	for i := 0; i < 12 && (!ok || scrolled.Y+scrolled.H > float32(st.height) || scrolled.Y < contentTop-2); i++ {
		tt.Scroll(340, float32(st.height)/2, 0, 300)
		tt.Frame()
		scrolled, ok = tt.Find("Choose Image…")
	}
	if !ok {
		t.Fatal("Choose Image… label not found after scrolling")
	}
	if scrolled.Y+scrolled.H > float32(st.height) || scrolled.Y < contentTop-2 {
		t.Errorf("Choose Image… at %.1f..%.1f still clipped in %d-high window after scrolling", scrolled.Y, scrolled.Y+scrolled.H, st.height)
	}
	if scrolled.Y >= choose.Y {
		t.Errorf("Choose Image… did not move up after scrolling: %.1f -> %.1f", choose.Y, scrolled.Y)
	}
}

func TestSettingsDynamicWallpapersAndRotation(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     langEN,
		now:      fixed,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() {},
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "Background")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Mode", "Single", "Rotate", "Background", "No background",
		"Mountain dusk", "Beach sunset",
	}, st.width, st.height)
	scrollSettingsToTop(st, "Choose Image…")
	assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
	d := st.s.w
	scrollSettingsToTop(st, "Dynamic")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Dynamic", "Aurora Flow", "Night Drift", "Water Light", "Day Cycle",
	}, st.width, st.height)
	scrollSettingsToTop(st, "Aurora Flow")
	st.click("Aurora Flow")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeSingle || d.wallpaper.Spec != "live:aurora" || d.background != nil {
		t.Fatalf("after Aurora Flow draft: wallpaper=%+v bitmap=%v", d.wallpaper, d.background != nil)
	}
	if w.wallpaper.Spec == "live:aurora" {
		t.Error("Aurora Flow preview modified the desktop widget before Save")
	}
	if len(saved) != 0 {
		t.Errorf("Aurora Flow saved before Save: %+v", saved)
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "live:aurora" {
		t.Errorf("Aurora Flow not saved: %+v", saved)
	}
	if w.wallpaper.Spec != "live:aurora" {
		t.Errorf("desktop spec after Save = %q, want live:aurora", w.wallpaper.Spec)
	}
	st.frame()
	if got := countSettingsText(st.tt, "Aurora Flow"); got != 2 {
		t.Errorf("Aurora Flow labels after selection = %d, want status and tile", got)
	}
	scrollSettingsToTop(st, "Day Cycle")
	st.click("Day Cycle")
	st.settle()
	if d.wallpaper.Spec != dayCycleSpec {
		t.Errorf("after Day Cycle draft spec = %q", d.wallpaper.Spec)
	}
	if len(saved) != 1 {
		t.Errorf("Day Cycle saved before Save: %+v", saved)
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundFlip].Spec != dayCycleSpec {
		t.Errorf("Day Cycle not saved: %+v", saved)
	}
	st.frame()
	if got := countSettingsText(st.tt, "Day Cycle"); got != 2 {
		t.Errorf("Day Cycle labels after selection = %d, want status and tile", got)
	}
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	st.click("Rotate")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(d.wallpaper.Pool, []string{dayCycleSpec}) || d.wallpaper.IntervalMinutes != defaultRotationMinutes {
		t.Fatalf("rotation enabled draft wallpaper = %+v", d.wallpaper)
	}
	st.click("Save")
	if len(saved) != 3 || !reflect.DeepEqual(saved[2].Wallpapers[faceBackgroundFlip], d.wallpaper) {
		t.Errorf("rotation config not saved: %+v", saved)
	}
	rot := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
	openBackgroundPage(rot)
	rd := rot.s.w
	if rd.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec}) {
		t.Fatalf("reopened rotation draft = %+v", rd.wallpaper)
	}
	scrollSettingsToTop(rot, "Background")
	assertSettingsLabelsInside(t, rot.tt, []string{
		"Mode", "Single", "Rotate", "Rotating · Day Cycle",
		"Every", "5 min", "15 min", "30 min", "1 hour", "1 day",
	}, rot.width, rot.height)
	scrollSettingsToTop(rot, "Choose Image…")
	assertSettingsLabelsInside(t, rot.tt, []string{"Choose Image…"}, rot.width, rot.height)
	scrollSettingsToTop(rot, "Dynamic")
	assertSettingsLabelsInside(t, rot.tt, []string{
		"Dynamic", "Aurora Flow", "Night Drift", "Water Light", "Day Cycle",
	}, rot.width, rot.height)
	if _, ok := rot.tt.Find("No background"); ok {
		t.Error("rotation mode shows the No background tile")
	}
	if _, ok := rot.tt.Find("Remove"); ok {
		t.Error("rotation mode shows Remove button")
	}
	scrollSettingsToTop(rot, "Aurora Flow")
	rot.click("Aurora Flow")
	rot.settle()
	if !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec, "live:aurora"}) {
		t.Errorf("rotation pool after adding Aurora = %v", rd.wallpaper.Pool)
	}
	scrollSettingsToTop(rot, "Aurora Flow")
	rot.click("Aurora Flow")
	rot.settle()
	if !reflect.DeepEqual(rd.wallpaper.Pool, []string{dayCycleSpec}) {
		t.Errorf("rotation pool after removing Aurora = %v", rd.wallpaper.Pool)
	}
	scrollSettingsBy(rot, -5000)
	scrollSettingsToTop(rot, "Background")
	rot.click("30 min")
	rot.settle()
	if rd.wallpaper.IntervalMinutes != 30 {
		t.Errorf("interval after 30 min = %d", rd.wallpaper.IntervalMinutes)
	}
	rot.click("Save")
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].IntervalMinutes != 30 {
		t.Errorf("interval change not saved: %+v", saved)
	}
	scrollSettingsBy(rot, -5000)
	scrollSettingsToTop(rot, "Background")
	rot.click("Single")
	rot.settle()
	if rd.wallpaper.Mode != wallpaperModeSingle || rd.wallpaper.Spec != dayCycleSpec || len(rd.wallpaper.Pool) != 0 {
		t.Errorf("back to single draft wallpaper = %+v", rd.wallpaper)
	}
	rot.click("Save")
	if len(saved) == 0 || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].Spec != dayCycleSpec || saved[len(saved)-1].Wallpapers[faceBackgroundFlip].Mode != wallpaperModeSingle {
		t.Errorf("single wallpaper after rotation not saved: %+v", saved)
	}
}

func TestSettingsDynamicWallpapersChinese(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langZH,
		langPref: "zh-Hans",
		now:      fixed,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() {},
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "背景图片")
	assertSettingsLabelsInside(t, st.tt, []string{
		"模式", "单张", "轮换", "无背景图",
		"雪山云海", "海滩日落",
	}, st.width, st.height)
	scrollSettingsToTop(st, "选择图片…")
	assertSettingsLabelsInside(t, st.tt, []string{"选择图片…"}, st.width, st.height)
	d := st.s.w
	scrollSettingsToTop(st, "动态壁纸")
	assertSettingsLabelsInside(t, st.tt, []string{
		"动态壁纸", "极光流影", "星夜微光", "水光微澜", "四时轮转",
	}, st.width, st.height)
	scrollSettingsToTop(st, "极光流影")
	st.click("极光流影")
	st.settle()
	if d.wallpaper.Spec != "live:aurora" {
		t.Errorf("spec after 极光流影 = %q", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec == "live:aurora" {
		t.Error("极光流影 preview modified the desktop widget before Save")
	}
	if len(saved) != 0 {
		t.Errorf("极光流影 saved before Save: %+v", saved)
	}
	st.click("保存")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundScript].Spec != "live:aurora" {
		t.Errorf("极光流影 not saved: %+v", saved)
	}
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "背景图片")
	st.click("轮换")
	st.settle()
	if d.wallpaper.Mode != wallpaperModeRotation {
		t.Fatalf("mode after 轮换 = %+v", d.wallpaper)
	}
	if len(saved) != 1 {
		t.Errorf("轮换 saved before Save: %+v", saved)
	}
	st.click("保存")
	if len(saved) != 2 || saved[1].Wallpapers[faceBackgroundScript].Mode != wallpaperModeRotation {
		t.Errorf("轮换 not saved: %+v", saved)
	}
	rot := newSettingsTesterAt(t, w, settingsWindowW, settingsWindowHeight(settingsTestWorkArea), now)
	openBackgroundPage(rot)
	rd := rot.s.w
	scrollSettingsToTop(rot, "背景图片")
	assertSettingsLabelsInside(t, rot.tt, []string{
		"模式", "单张", "轮换", "轮换中 · 极光流影",
		"间隔", "5 分钟", "15 分钟", "30 分钟", "1 小时", "1 天",
	}, rot.width, rot.height)
	scrollSettingsToTop(rot, "选择图片…")
	assertSettingsLabelsInside(t, rot.tt, []string{"选择图片…"}, rot.width, rot.height)
	scrollSettingsToTop(rot, "动态壁纸")
	assertSettingsLabelsInside(t, rot.tt, []string{
		"动态壁纸", "极光流影", "四时轮转",
	}, rot.width, rot.height)
	if _, ok := rot.tt.Find("无背景图"); ok {
		t.Error("rotation mode shows the 无背景图 tile")
	}
	scrollSettingsBy(rot, -5000)
	scrollSettingsToTop(rot, "背景图片")
	rot.click("1 小时")
	rot.settle()
	if rd.wallpaper.IntervalMinutes != 60 {
		t.Errorf("interval after 1 小时 = %d", rd.wallpaper.IntervalMinutes)
	}
	rot.click("保存")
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
				if label != "General" {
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
