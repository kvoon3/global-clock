package main

import (
	"errors"
	"image"
	"math"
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
	if width != 344 || height != 460 {
		t.Fatalf("classic settings panel size = %dx%d, want 344x460", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "Appearance", "Theme", "System", "Light", "Dark",
		"Language", "System language", "English", "简体中文",
		"Background", "No image", "Choose Image…",
		"Clock", "Time format", "24-hour", "12-hour", "Always on top",
		"Always on top: On", "Start with Windows", "Start with Windows: Off",
		"Updates", "Version " + currentAppVersion(), "Update available: v0.3.0",
		"Check for Updates", "Open Releases",
	}, float32(width), float32(height))
	for _, label := range []string{"Remove", "Handwriting", "Text color"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("classic settings panel shows %q, want none", label)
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
		name   string
		face   int
		height int
	}{
		{"handwritten", faceHandwritten, 700},
		{"script", faceScript, 820},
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
			if width != 344 || height != tc.height {
				t.Fatalf("%s settings panel size = %dx%d, want 344x%d", tc.name, width, height, tc.height)
			}
			tt := dropdownPanelTester(t, w, dropdownSettings, now)
			labels := []string{
				"Settings", "Appearance", "Theme", "System", "Light", "Dark",
				"Handwriting", "Used by the handwritten faces.", "System script",
				"Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico",
				"Background", "No image", "Choose Image…",
				"Clock", "Time format", "24-hour", "12-hour", "Always on top",
				"Updates", "Version " + currentAppVersion(), "You're up to date.",
				"Check for Updates", "Open Releases",
			}
			if tc.face == faceScript {
				labels = append(labels,
					"Text color", "Black / White", "White", "Black", "Gray", "Red", "Orange", "Yellow",
					"Green", "Teal", "Blue", "Purple", "Pink", "Custom…",
				)
			}
			assertSettingsLabelsInside(t, tt, labels, float32(width), float32(height))
			if _, ok := tt.Find("Remove"); ok {
				t.Errorf("%s settings panel shows Remove without a background", tc.name)
			}
			if tc.face == faceHandwritten {
				for _, label := range []string{"Text color", "Black / White", "Custom…"} {
					if _, ok := tt.Find(label); ok {
						t.Errorf("handwritten settings panel shows %q, want no text color section", label)
					}
				}
			}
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
		if width != 344 || height != 460 {
			t.Errorf("face %d settings panel size = %dx%d, want 344x460", face, width, height)
		}
		tt := dropdownPanelTester(t, w, dropdownSettings, now)
		for _, label := range []string{"Handwriting", "System script", "Caveat", "Shadows Into Light", "Indie Flower", "Sacramento", "Dancing Script", "Pacifico", "Text color", "Black / White", "Custom…"} {
			if _, ok := tt.Find(label); ok {
				t.Errorf("face %d settings panel shows %q", face, label)
			}
		}
		for _, label := range []string{"Background", "No image", "Choose Image…"} {
			if _, ok := tt.Find(label); !ok {
				t.Errorf("face %d settings panel missing %q", face, label)
			}
		}
		if _, ok := tt.Find("Remove"); ok {
			t.Errorf("face %d settings panel shows Remove without a background", face)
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
	if width != 344 || height != 700 {
		t.Fatalf("Chinese handwritten settings panel size = %dx%d, want 344x700", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"设置", "外观", "主题", "跟随系统", "浅色", "深色",
		"语言", "跟随系统语言", "English", "简体中文",
		"手写字体", "用于手写表盘和手写文字。", "系统手写", "Caveat", "Pacifico",
		"背景图片", "未设置", "选择图片…",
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
	zw := &widget{pinned: defaultPinned, face: faceScript, lang: langZH}
	zwidth, zheight := zw.dropdownPanelSize(dropdownSettings)
	if zwidth != 344 || zheight != 820 {
		t.Fatalf("Chinese script settings panel size = %dx%d, want 344x820", zwidth, zheight)
	}
	ztt := dropdownPanelTester(t, zw, dropdownSettings, now)
	assertSettingsLabelsInside(t, ztt, []string{
		"文字颜色", "黑白", "白色", "黑色", "灰色", "红色", "橙色", "黄色", "绿色", "青色", "蓝色", "紫色", "粉色", "自定义…",
		"背景图片", "未设置", "选择图片…",
	}, float32(zwidth), float32(zheight))
	if err := ztt.Click("自定义…"); err != nil {
		t.Fatalf("clicking 自定义…: %v", err)
	}
	ztt.Frame()
	pwidth, pheight := zw.dropdownPanelSize(dropdownSettings)
	if pwidth != 344 || pheight != 560 {
		t.Fatalf("Chinese script picker size = %dx%d, want 344x560", pwidth, pheight)
	}
	ptt := dropdownPanelTester(t, zw, dropdownSettings, now)
	assertSettingsLabelsInside(t, ptt, []string{"返回", "完成", "从屏幕吸色", "文字颜色"}, float32(pwidth), float32(pheight))
	for _, label := range []string{"背景图片", "未设置", "选择图片…"} {
		if _, ok := ptt.Find(label); ok {
			t.Errorf("Chinese picker view shows background label %q", label)
		}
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

func brightRingPixels(img image.Image, r ui.Rect) int {
	cx := int(math.Round(float64(r.X + r.W/2)))
	cy := int(math.Round(float64(r.Y + r.H/2)))
	n := 0
	for dy := -16; dy <= 16; dy++ {
		for dx := -16; dx <= 16; dx++ {
			d := math.Hypot(float64(dx), float64(dy))
			if d < 11 || d > 14 {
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

func TestSettingsPanelScriptColorPalette(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	host := &fakeDropdownHost{}
	var saved []prefs
	refreshCalls := 0
	w := &widget{
		pinned:   defaultPinned,
		face:     faceScript,
		lang:     langEN,
		menuHost: host,
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() { refreshCalls++ },
	}
	width, height := w.dropdownPanelSize(dropdownSettings)
	if width != 344 || height != 820 {
		t.Fatalf("script settings panel size = %dx%d, want 344x820", width, height)
	}
	tt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, tt, []string{
		"Settings", "Appearance", "Theme", "Handwriting", "Handwriting",
		"Text color", "Black / White", "White", "Black", "Gray", "Red", "Orange", "Yellow",
		"Green", "Teal", "Blue", "Purple", "Pink", "Custom…",
		"Background", "No image", "Choose Image…",
		"Clock", "Updates", "Check for Updates", "Open Releases",
	}, float32(width), float32(height))
	if _, ok := tt.Find("Remove"); ok {
		t.Error("script settings panel shows Remove without a background")
	}
	handwriting, okH := tt.Find("Handwriting")
	textColor, okT := tt.Find("Text color")
	background, okB := tt.Find("Background")
	clock, okC := tt.Find("Clock")
	if !okH || !okT || !okB || !okC || !(handwriting.Y < textColor.Y && textColor.Y < background.Y && background.Y < clock.Y) {
		t.Errorf("section order: Handwriting %v, Text color %v, Background %v, Clock %v", handwriting.Y, textColor.Y, background.Y, clock.Y)
	}
	redRect, ok := tt.Find("Red")
	if !ok {
		t.Fatal("Red palette dot not found")
	}
	beforeRing := brightRingPixels(tt.Image(), redRect)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("clicking %q: %v", label, err)
		}
		tt.Frame()
	}
	click("Red")
	if w.scriptColor != "#ef4444" {
		t.Errorf("scriptColor = %q after Red, want #ef4444", w.scriptColor)
	}
	if len(saved) == 0 || saved[len(saved)-1].ScriptColor != "#ef4444" {
		t.Errorf("saved = %+v, want script color #ef4444", saved)
	}
	if host.refreshes == 0 {
		t.Error("choosing a color did not refresh the open dropdown")
	}
	if refreshCalls == 0 {
		t.Error("choosing a color did not refresh the main window")
	}
	redRect, _ = tt.Find("Red")
	afterRing := brightRingPixels(tt.Image(), redRect)
	if afterRing <= beforeRing || afterRing < 8 {
		t.Errorf("selected Red dot ring pixels = %d (before %d), want visible selection ring", afterRing, beforeRing)
	}
	click("Black / White")
	if w.scriptColor != "" {
		t.Errorf("scriptColor = %q after Black / White, want empty auto", w.scriptColor)
	}
	if saved[len(saved)-1].ScriptColor != "" {
		t.Errorf("saved script color = %q after Black / White, want empty", saved[len(saved)-1].ScriptColor)
	}
	redRect, _ = tt.Find("Red")
	if n := brightRingPixels(tt.Image(), redRect); n != 0 {
		t.Errorf("Red dot still has %d ring pixels after choosing Black / White", n)
	}
	beforeOpenRefreshes := host.refreshes
	click("Custom…")
	if !w.pickerOpen {
		t.Fatal("Custom… did not open the color picker")
	}
	if pw, ph := w.dropdownPanelSize(dropdownSettings); pw != 344 || ph != 560 {
		t.Fatalf("picker panel size = %dx%d, want 344x560", pw, ph)
	}
	if w.pickerColor != handwrittenPalette(false).hand {
		t.Errorf("picker initial color = %v, want default light ink %v", w.pickerColor, handwrittenPalette(false).hand)
	}
	if host.refreshes <= beforeOpenRefreshes {
		t.Error("opening the picker did not refresh the dropdown host")
	}
	ptt := dropdownPanelTester(t, w, dropdownSettings, now)
	assertSettingsLabelsInside(t, ptt, []string{
		"Back", "Text color", "Done", "Pick from Screen",
		"Saturation and brightness", "Hue", "Opacity", "Hex", "Red", "Orange", "Yellow", "Green", "Teal", "Blue", "Purple", "Pink", "Gray", "Black",
	}, 344, 560)
	for _, label := range []string{"Black / White", "Custom…", "Background", "No image", "Choose Image…"} {
		if _, ok := ptt.Find(label); ok {
			t.Errorf("picker view still shows palette label %q", label)
		}
	}
	if _, ok := ptt.Find("#2f2b25"); !ok {
		t.Error("picker view does not show the initial hex color #2f2b25")
	}
	beforePickerRefreshes := host.refreshes
	if err := ptt.Click("Red"); err != nil {
		t.Fatalf("clicking picker swatch Red: %v", err)
	}
	ptt.Frame()
	if w.pickerColor != ui.Hex("#ef4444") {
		t.Errorf("pickerColor = %v after Red swatch, want #ef4444", w.pickerColor)
	}
	if w.scriptColor != "#ef4444" {
		t.Errorf("scriptColor = %q after picker Red swatch, want #ef4444", w.scriptColor)
	}
	if saved[len(saved)-1].ScriptColor != "#ef4444" {
		t.Errorf("saved script color = %q after picker Red swatch, want #ef4444", saved[len(saved)-1].ScriptColor)
	}
	if host.refreshes <= beforePickerRefreshes {
		t.Error("picker color change did not refresh the dropdown host")
	}
	if _, ok := ptt.Find("#ef4444"); !ok {
		t.Error("picker view does not show updated hex #ef4444")
	}
	if err := ptt.Click("Done"); err != nil {
		t.Fatalf("clicking Done: %v", err)
	}
	ptt.Frame()
	if w.pickerOpen {
		t.Error("Done did not close the color picker view")
	}
	if pw, ph := w.dropdownPanelSize(dropdownSettings); pw != 344 || ph != 820 {
		t.Fatalf("panel size after Done = %dx%d, want 344x820", pw, ph)
	}
	backTT := dropdownPanelTester(t, w, dropdownSettings, now)
	if _, ok := backTT.Find("Back"); ok {
		t.Error("palette view still shows Back after Done")
	}
	redRect, ok = backTT.Find("Red")
	if !ok {
		t.Fatal("Red dot not found after Done")
	}
	if n := brightRingPixels(backTT.Image(), redRect); n < 8 {
		t.Errorf("selected Red dot ring pixels = %d after Done, want selection preserved", n)
	}
	beforeBackRefreshes := host.refreshes
	if err := backTT.Click("Custom…"); err != nil {
		t.Fatalf("clicking Custom… again: %v", err)
	}
	backTT.Frame()
	if !w.pickerOpen {
		t.Fatal("second Custom… did not open the picker")
	}
	picker2 := dropdownPanelTester(t, w, dropdownSettings, now)
	if err := picker2.Click("Back"); err != nil {
		t.Fatalf("clicking Back: %v", err)
	}
	picker2.Frame()
	if w.pickerOpen {
		t.Error("Back did not close the color picker view")
	}
	if pw, ph := w.dropdownPanelSize(dropdownSettings); pw != 344 || ph != 820 {
		t.Fatalf("panel size after Back = %dx%d, want 344x820", pw, ph)
	}
	if host.refreshes <= beforeBackRefreshes {
		t.Error("Back did not refresh the dropdown host")
	}
}

func TestSettingsPanelScriptColorEyedropper(t *testing.T) {
	if !screenColorSupported {
		t.Skip("screen eyedropper requires Windows")
	}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	t.Run("picks screen color", func(t *testing.T) {
		host := &fakeDropdownHost{}
		var saved []prefs
		refreshCalls := 0
		sampled := make(chan struct{})
		release := make(chan struct{})
		done := make(chan struct{})
		w := &widget{
			pinned:   defaultPinned,
			face:     faceScript,
			lang:     langEN,
			menuHost: host,
			saveLook: func(p prefs) { saved = append(saved, p) },
			refresh:  func() { refreshCalls++ },
		}
		w.sampleColor = func() (ui.Color, bool) {
			close(sampled)
			<-release
			return ui.RGB(0, 255, 0), true
		}
		w.onMain = func(fn func()) {
			fn()
			close(done)
		}
		w.openDropdown(dropdownSettings, ui.Rect{X: 10, Y: 10, W: 24, H: 24})
		tt := dropdownPanelTester(t, w, dropdownSettings, now)
		if err := tt.Click("Custom…"); err != nil {
			t.Fatalf("clicking Custom…: %v", err)
		}
		tt.Frame()
		picker := dropdownPanelTester(t, w, dropdownSettings, now)
		beforeRefreshCalls := refreshCalls
		if err := picker.Click("Pick from Screen"); err != nil {
			t.Fatalf("clicking Pick from Screen: %v", err)
		}
		picker.Frame()
		select {
		case <-sampled:
		case <-time.After(2 * time.Second):
			t.Fatal("sampleColor was not called")
		}
		if w.menu != dropdownNone || host.closes != 1 {
			t.Errorf("before sampling menu=%d closes=%d, want dropdown closed first", w.menu, host.closes)
		}
		close(release)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("eyedropper did not post back to the main thread")
		}
		if w.scriptColor != "#00ff00" {
			t.Errorf("scriptColor = %q after eyedropper, want #00ff00", w.scriptColor)
		}
		if len(saved) != 1 || saved[0].ScriptColor != "#00ff00" {
			t.Errorf("saved = %+v, want one record with script color #00ff00", saved)
		}
		if !w.pickerOpen {
			t.Error("eyedropper did not keep the picker view open")
		}
		if w.menu != dropdownSettings {
			t.Errorf("menu = %d after eyedropper, want settings reopen", w.menu)
		}
		if len(host.opens) != 2 || host.opens[1].kind != dropdownSettings {
			t.Errorf("host opens = %+v, want settings reopened after eyedropper", host.opens)
		}
		if w.pickerColor != ui.RGB(0, 255, 0) {
			t.Errorf("pickerColor = %v after eyedropper, want sample color", w.pickerColor)
		}
		if refreshCalls <= beforeRefreshCalls {
			t.Error("eyedropper did not refresh the main window")
		}
		fresh := dropdownPanelTester(t, w, dropdownSettings, now)
		if pw, ph := w.dropdownPanelSize(dropdownSettings); pw != 344 || ph != 560 {
			t.Errorf("reopened panel size = %dx%d, want 344x560", pw, ph)
		}
		assertSettingsLabelsInside(t, fresh, []string{"Back", "Done", "Pick from Screen", "Text color", "#00ff00"}, 344, 560)
	})
	t.Run("cancel keeps previous color", func(t *testing.T) {
		host := &fakeDropdownHost{}
		var saved []prefs
		sampled := make(chan struct{})
		release := make(chan struct{})
		done := make(chan struct{})
		w := &widget{
			pinned:      defaultPinned,
			face:        faceScript,
			lang:        langEN,
			scriptColor: "#ef4444",
			menuHost:    host,
			saveLook:    func(p prefs) { saved = append(saved, p) },
		}
		w.sampleColor = func() (ui.Color, bool) {
			close(sampled)
			<-release
			return ui.Color{}, false
		}
		w.onMain = func(fn func()) {
			fn()
			close(done)
		}
		w.openDropdown(dropdownSettings, ui.Rect{X: 10, Y: 10, W: 24, H: 24})
		w.openColorPicker()
		if w.pickerColor != ui.Hex("#ef4444") {
			t.Fatalf("pickerColor = %v, want preset red", w.pickerColor)
		}
		picker := dropdownPanelTester(t, w, dropdownSettings, now)
		if err := picker.Click("Pick from Screen"); err != nil {
			t.Fatalf("clicking Pick from Screen: %v", err)
		}
		picker.Frame()
		select {
		case <-sampled:
		case <-time.After(2 * time.Second):
			t.Fatal("sampleColor was not called")
		}
		if w.menu != dropdownNone || host.closes != 1 {
			t.Errorf("before sampling menu=%d closes=%d, want dropdown closed first", w.menu, host.closes)
		}
		close(release)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("eyedropper cancel did not post back to the main thread")
		}
		if w.scriptColor != "#ef4444" {
			t.Errorf("scriptColor = %q after canceled eyedropper, want #ef4444", w.scriptColor)
		}
		if len(saved) != 0 {
			t.Errorf("saved = %+v after canceled eyedropper, want no saves", saved)
		}
		if !w.pickerOpen {
			t.Error("canceled eyedropper did not return to the picker view")
		}
		if w.pickerColor != ui.Hex("#ef4444") {
			t.Errorf("pickerColor = %v after cancel, want #ef4444", w.pickerColor)
		}
		if w.menu != dropdownSettings {
			t.Errorf("menu = %d after cancel, want settings reopened", w.menu)
		}
		if len(host.opens) != 2 || host.opens[1].kind != dropdownSettings {
			t.Errorf("host opens = %+v, want settings reopened after cancel", host.opens)
		}
		fresh := dropdownPanelTester(t, w, dropdownSettings, now)
		if pw, ph := w.dropdownPanelSize(dropdownSettings); pw != 344 || ph != 560 {
			t.Errorf("reopened panel size = %dx%d, want 344x560", pw, ph)
		}
		assertSettingsLabelsInside(t, fresh, []string{"Back", "Done", "Pick from Screen", "#ef4444"}, 344, 560)
		if _, ok := fresh.Find("Black / White"); ok {
			t.Error("canceled eyedropper reopened the palette view instead of the picker")
		}
	})
}

func TestClosingSettingsResetsColorPicker(t *testing.T) {
	host := &fakeDropdownHost{}
	w := &widget{face: faceScript, pickerOpen: true, menu: dropdownSettings, menuHost: host}
	w.closeDropdown()
	if w.pickerOpen {
		t.Error("closeDropdown left pickerOpen true")
	}
	if host.closes != 1 {
		t.Errorf("host closes = %d after closeDropdown, want 1", host.closes)
	}
	w.menu = dropdownSettings
	w.pickerOpen = true
	w.dropdownDismissed(dropdownSettings)
	if w.pickerOpen {
		t.Error("dropdownDismissed left pickerOpen true")
	}
	if w.menu != dropdownNone {
		t.Errorf("menu = %d after dropdownDismissed, want none", w.menu)
	}
}

var errTestLogin = errors.New("startup entry unavailable")
