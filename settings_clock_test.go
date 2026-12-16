package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

func fixedClockSettingsNow() func(time.Time) time.Time {
	return func(time.Time) time.Time { return defaultSettingsNow() }
}

func newClockSettingsTester(t *testing.T, mutate func(*widget)) (*settingsTester, *widget) {
	t.Helper()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceClassic,
		lang:         langEN,
		now:          fixedClockSettingsNow(),
	}
	if mutate != nil {
		mutate(w)
	}
	return newSettingsTester(t, w, defaultSettingsNow()), w
}

func scrollClockPickerTo(t *testing.T, st *settingsTester, label string) ui.Rect {
	t.Helper()
	contentTop := float32(settingsPad + settingsHeaderH + settingsRootGap)
	bottom := float32(st.height) - settingsFooterH
	for i := 0; i < 14; i++ {
		if r, ok := st.tt.Find(label); ok && r.Y >= contentTop-2 && r.Y+r.H <= bottom+2 {
			return r
		}
		st.tt.Scroll(340, float32(st.height)/2, 0, 300)
		st.tt.Frame()
	}
	st.t.Fatalf("scrolling the zone picker never revealed %q inside the window", label)
	return ui.Rect{}
}

func TestSettingsClockTabShowsTimeZoneSection(t *testing.T) {
	st, w := newClockSettingsTester(t, nil)
	d := st.s.w
	st.switchTab("Clock")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Time zone", "Serbia · Belgrade", "Local time 14:00",
		"Sets the clock's local time and day cycle.", "Change Time Zone…",
		"Time format", "24-hour", "12-hour",
		"Always on top", "Always on top: On", "Start with Windows", "Start with Windows: Off",
	}, st.width, st.height)
	st.click("12-hour")
	st.frame()
	if !d.hour12 {
		t.Error("12-hour choice did not update draft hour12")
	}
	if w.hour12 {
		t.Error("preview changed desktop hour12 before Save")
	}
	if _, ok := st.tt.Find("Local time 2:00 PM"); !ok {
		t.Error("zone section did not reformat local time to 12-hour")
	}
	st.click("24-hour")
	st.frame()
	if d.hour12 {
		t.Error("24-hour choice did not clear draft hour12")
	}
	if _, ok := st.tt.Find("Local time 14:00"); !ok {
		t.Error("zone section did not restore 24-hour local time")
	}
}

func TestSettingsClockChangeZoneDraftSavePrevious(t *testing.T) {
	var saved []prefs
	refreshCalls := 0
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
		w.refresh = func() { refreshCalls++ }
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	if !d.zonePickerOpen {
		t.Fatal("Change Time Zone… did not open the draft zone picker")
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"Back", "Choose time zone", "Pinned", "China · Shanghai", "Serbia · Belgrade",
		"All places", "Argentina · Buenos Aires",
	}, st.width, st.height)
	st.click("Back")
	if d.zonePickerOpen {
		t.Fatal("Back did not close the zone picker")
	}
	if _, ok := st.tt.Find("Change Time Zone…"); !ok {
		t.Fatal("Back did not return to the Clock tab")
	}
	st.click("Change Time Zone…")
	st.click("Argentina · Buenos Aires")
	buenosIdx, ok := clock.FindPlace("buenos-aires")
	if !ok {
		t.Fatal("buenos-aires missing from clock places")
	}
	if d.zone != buenosIdx {
		t.Errorf("draft zone = %d, want buenos-aires %d", d.zone, buenosIdx)
	}
	if w.zone != 0 {
		t.Errorf("desktop zone = %d after preview, want belgrade 0", w.zone)
	}
	if d.zonePickerOpen {
		t.Error("choosing a place left the picker open")
	}
	if refreshCalls != 0 {
		t.Errorf("preview refreshed desktop %d times, want no live desktop refresh before Save", refreshCalls)
	}
	if _, ok := st.tt.Find("Argentina · Buenos Aires"); !ok {
		t.Error("Clock tab did not preview the chosen place")
	}
	if _, ok := st.tt.Find("Local time 09:00"); !ok {
		t.Error("Clock tab did not preview the chosen zone local time")
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); !ok {
		t.Error("footer did not show unsaved preview state")
	}
	if len(saved) != 0 {
		t.Errorf("zone choice persisted before Save: %+v", saved)
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Zone != "buenos-aires" {
		t.Errorf("Save persisted %+v, want one record with zone buenos-aires", saved)
	}
	if w.zone != buenosIdx {
		t.Errorf("desktop zone = %d after Save, want buenos-aires %d", w.zone, buenosIdx)
	}
	if refreshCalls == 0 {
		t.Error("Save did not refresh the main window")
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("footer still shows unsaved preview after Save")
	}
	target, ok := st.s.previousTarget()
	if !ok || target.Zone != "belgrade" {
		t.Fatalf("previous target after Save = %+v ok=%v, want belgrade", target, ok)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	st.frame()
	if d.zone != 0 {
		t.Errorf("draft zone = %d after restoring previous target, want belgrade", d.zone)
	}
	if w.zone != buenosIdx {
		t.Errorf("desktop zone = %d after preview restore, want still buenos-aires until Save", w.zone)
	}
	if _, ok := st.tt.Find("Serbia · Belgrade"); !ok {
		t.Error("restored draft did not show baseline place label")
	}
	st.s.saveDraft()
	st.frame()
	if w.zone != 0 || len(saved) != 2 {
		t.Errorf("after saving restored baseline: desktop zone=%d saved=%+v", w.zone, saved)
	}
}

func TestSettingsClockZoneRevertsOnCloseWithoutSave(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Argentina · Buenos Aires")
	if d.zone == 0 {
		t.Fatal("zone choice did not change the draft zone")
	}
	if w.zone != 0 {
		t.Fatal("zone choice changed desktop zone during preview")
	}
	st.s.close()
	if !st.s.closed {
		t.Fatal("close with nil window did not mark the settings closed")
	}
	if w.zone != 0 {
		t.Errorf("desktop zone = %d after closing without Save, want belgrade", w.zone)
	}
	if len(saved) != 0 {
		t.Errorf("closing without Save persisted %+v", saved)
	}
}

func TestSettingsClockPickerPinTogglePersistsOnSave(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Pin Argentina · Buenos Aires")
	if !d.isPinned("buenos-aires") {
		t.Errorf("draft pinnedPlaces = %v, want buenos-aires pinned", d.pinnedPlaces)
	}
	if w.isPinned("buenos-aires") {
		t.Errorf("desktop pinnedPlaces = %v changed before Save", w.pinnedPlaces)
	}
	if d.zone != 0 {
		t.Errorf("draft zone = %d after pin toggle, want unchanged belgrade", d.zone)
	}
	if !d.zonePickerOpen {
		t.Error("pin toggle closed the zone picker")
	}
	if len(saved) != 0 {
		t.Errorf("pin toggle persisted before Save: %+v", saved)
	}
	buenos, ok := st.tt.Find("Argentina · Buenos Aires")
	if !ok {
		t.Fatal("pinned row label missing after pin toggle")
	}
	belgrade, ok := st.tt.Find("Serbia · Belgrade")
	if !ok {
		t.Fatal("pinned belgrade row missing")
	}
	sydney, ok := st.tt.Find("Australia · Sydney")
	if !ok {
		t.Fatal("unpinned sydney row missing")
	}
	if !(belgrade.Y < buenos.Y && buenos.Y < sydney.Y) {
		t.Errorf("pinned section order wrong: belgrade %.1f buenos %.1f sydney %.1f", belgrade.Y, buenos.Y, sydney.Y)
	}
	if _, ok := st.tt.Find("Unpin Argentina · Buenos Aires"); !ok {
		t.Error("pin button did not relabel to Unpin")
	}
	st.click("Unpin China · Shanghai")
	if d.isPinned("shanghai") {
		t.Errorf("draft pinnedPlaces = %v, want shanghai unpinned", d.pinnedPlaces)
	}
	shanghai, ok := st.tt.Find("China · Shanghai")
	if !ok {
		t.Fatal("unpinned shanghai row missing")
	}
	if !(belgrade.Y < buenos.Y && buenos.Y < shanghai.Y) {
		t.Errorf("shanghai did not move below the pinned rows into all places: belgrade %.1f buenos %.1f shanghai %.1f", belgrade.Y, buenos.Y, shanghai.Y)
	}
	st.click("Save")
	if len(saved) != 1 {
		t.Fatalf("Save persisted %+v, want one record", saved)
	}
	want := []string{"belgrade", "buenos-aires"}
	if len(saved[0].Pinned) != len(want) || saved[0].Pinned[0] != want[0] || saved[0].Pinned[1] != want[1] {
		t.Errorf("saved pinned = %v, want %v", saved[0].Pinned, want)
	}
	if len(w.pinnedPlaces) != 2 || w.pinnedPlaces[0] != "belgrade" || w.pinnedPlaces[1] != "buenos-aires" {
		t.Errorf("desktop pinnedPlaces = %v after Save, want %v", w.pinnedPlaces, want)
	}
}

func TestSettingsClockPickerScrollsToDeepPlace(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	scrollClockPickerTo(t, st, "Japan · Tokyo")
	st.click("Japan · Tokyo")
	tokyoIdx, ok := clock.FindPlace("tokyo")
	if !ok {
		t.Fatal("tokyo missing from clock places")
	}
	if d.zone != tokyoIdx {
		t.Errorf("draft zone = %d, want tokyo %d", d.zone, tokyoIdx)
	}
	if w.zone != 0 {
		t.Errorf("desktop zone = %d changed during preview", w.zone)
	}
	if d.zonePickerOpen {
		t.Error("choosing a deep place left the picker open")
	}
	if _, ok := st.tt.Find("Local time 21:00"); !ok {
		t.Error("Clock tab did not preview tokyo local time")
	}
	if len(saved) != 0 {
		t.Errorf("zone choice persisted before Save: %+v", saved)
	}
}

func TestSettingsClockChineseTimeZone(t *testing.T) {
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceClassic,
		lang:         langZH,
		now:          fixedClockSettingsNow(),
	}
	st := newSettingsTester(t, w, defaultSettingsNow())
	d := st.s.w
	st.switchTab("时钟")
	assertSettingsLabelsInside(t, st.tt, []string{
		"时区", "塞尔维亚 · 贝尔格莱德", "当地时间 14:00", "决定时钟的本地时间与四时轮转。", "更改时区…",
	}, st.width, st.height)
	st.click("更改时区…")
	if !d.zonePickerOpen {
		t.Fatal("更改时区… did not open the zone picker")
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"返回", "选择时区", "置顶", "中国 · 上海", "全部地区", "阿根廷 · 布宜诺斯艾利斯",
	}, st.width, st.height)
	st.click("阿根廷 · 布宜诺斯艾利斯")
	buenosIdx, ok := clock.FindPlace("buenos-aires")
	if !ok {
		t.Fatal("buenos-aires missing from clock places")
	}
	if d.zone != buenosIdx {
		t.Errorf("draft zone = %d, want buenos-aires %d", d.zone, buenosIdx)
	}
	if w.zone != 0 {
		t.Errorf("desktop zone = %d changed during preview", w.zone)
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"时区", "阿根廷 · 布宜诺斯艾利斯", "当地时间 09:00",
	}, st.width, st.height)
}

func waitPinCall(t *testing.T, pinCh <-chan bool, want bool) {
	t.Helper()
	select {
	case got := <-pinCh:
		if got != want {
			t.Errorf("pin callback = %v, want %v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatalf("pin callback %v was not called", want)
	}
}

func TestSettingsClockControls(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	pinCh := make(chan bool, 4)
	loginOn := false
	loginFail := false
	var loginCalls []bool
	w := &widget{
		pinned:    defaultPinned,
		face:      faceClassic,
		lang:      langEN,
		now:       fixedClockSettingsNow(),
		saveLook:  func(p prefs) { saved = append(saved, p) },
		pin:       func(v bool) { pinCh <- v },
		loginOpen: func() bool { return loginOn },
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
	d := st.s.w
	st.switchTab("Clock")
	st.click("12-hour")
	if !d.hour12 || w.hour12 {
		t.Errorf("12-hour: draft=%v desktop=%v, want draft true desktop false", d.hour12, w.hour12)
	}
	if len(saved) != 0 {
		t.Errorf("12-hour choice persisted during draft preview: %+v", saved)
	}
	st.click("24-hour")
	if d.hour12 {
		t.Error("24-hour choice did not clear draft hour12")
	}
	st.click("Always on top: On")
	if d.pinned || !w.pinned {
		t.Errorf("always on top: draft=%v desktop=%v, want draft false desktop true", d.pinned, w.pinned)
	}
	if _, ok := st.tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	select {
	case v := <-pinCh:
		t.Errorf("pin callback called during draft preview: %v", v)
	default:
	}
	st.click("Save")
	waitPinCall(t, pinCh, false)
	if w.pinned {
		t.Error("desktop still pinned after Save")
	}
	st.click("Always on top: Off")
	if !d.pinned || w.pinned {
		t.Errorf("always on top back: draft=%v desktop=%v, want draft true desktop false", d.pinned, w.pinned)
	}
	st.click("Save")
	waitPinCall(t, pinCh, true)
	if !w.pinned {
		t.Error("desktop not re-pinned after Save")
	}
	st.click("Start with Windows: Off")
	if !d.startAtLogin || w.startAtLogin || loginOn || len(loginCalls) != 0 {
		t.Errorf("startup draft: draft=%v desktop=%v loginOn=%v calls=%v, want draft true, no side effect yet", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	st.click("Save")
	if !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on after Save: desktop=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	st.click("Start with Windows: On")
	if d.startAtLogin {
		t.Error("startup switch did not clear draft startAtLogin")
	}
	st.click("Save")
	if w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off after Save: desktop=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	loginFail = true
	st.click("Start with Windows: Off")
	if !d.startAtLogin {
		t.Error("startup switch did not set draft startAtLogin")
	}
	st.click("Save")
	if w.startAtLogin || !d.loginErr {
		t.Errorf("login failure: desktop startAtLogin=%v draft loginErr=%v, want false and error", w.startAtLogin, d.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	loginFail = false
	st.click("Start with Windows: Off")
	if !d.startAtLogin || d.loginErr {
		t.Errorf("login retry draft: startAtLogin=%v loginErr=%v, want true, cleared", d.startAtLogin, d.loginErr)
	}
	st.click("Save")
	if !w.startAtLogin || d.loginErr {
		t.Errorf("login retry after Save: desktop startAtLogin=%v loginErr=%v, want true without error", w.startAtLogin, d.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); ok {
		t.Error("startup failure hint stayed after a successful retry")
	}
}
