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
	st.switchTab("Clock")
	assertSettingsLabelsInside(t, st.tt, []string{
		"Time zone", "Serbia · Belgrade", "Local time 14:00",
		"Sets the clock's local time and day cycle.", "Change Time Zone…",
		"Time format", "24-hour", "12-hour",
		"Always on top", "Always on top: On", "Start with Windows", "Start with Windows: Off",
	}, st.width, st.height)
	st.click("12-hour")
	st.frame()
	if !w.hour12 {
		t.Error("12-hour choice did not update hour12")
	}
	if _, ok := st.tt.Find("Local time 2:00 PM"); !ok {
		t.Error("zone section did not reformat local time to 12-hour")
	}
	st.click("24-hour")
	st.frame()
	if w.hour12 {
		t.Error("24-hour choice did not clear hour12")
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
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	if !w.zonePickerOpen {
		t.Fatal("Change Time Zone… did not open the zone picker")
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"Back", "Choose time zone", "Pinned", "China · Shanghai", "Serbia · Belgrade",
		"All places", "Argentina · Buenos Aires",
	}, st.width, st.height)
	st.click("Back")
	if w.zonePickerOpen {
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
	if w.zone != buenosIdx {
		t.Errorf("zone = %d, want buenos-aires %d", w.zone, buenosIdx)
	}
	if w.zonePickerOpen {
		t.Error("choosing a place left the picker open")
	}
	if refreshCalls == 0 {
		t.Error("choosing a place did not refresh the main window")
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
	if _, ok := st.tt.Find("Previewing unsaved changes"); ok {
		t.Error("footer still shows unsaved preview after Save")
	}
	if _, ok := st.tt.Find("Previous settings"); !ok {
		t.Fatal("Previous settings button missing after Save")
	}
	st.click("Previous settings")
	if w.zone != 0 {
		t.Errorf("zone = %d after Previous settings, want baseline belgrade", w.zone)
	}
	if _, ok := st.tt.Find("Serbia · Belgrade"); !ok {
		t.Error("Previous settings did not restore the baseline place label")
	}
	if len(saved) != 1 {
		t.Errorf("Previous settings persisted a new record: %+v", saved)
	}
}

func TestSettingsClockZoneRevertsOnCloseWithoutSave(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Argentina · Buenos Aires")
	if w.zone == 0 {
		t.Fatal("zone choice did not change the draft zone")
	}
	st.s.close()
	if !st.s.closed {
		t.Fatal("close with nil window did not mark the settings closed")
	}
	if w.zone != 0 {
		t.Errorf("zone = %d after closing without Save, want baseline belgrade", w.zone)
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
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Pin Argentina · Buenos Aires")
	if !w.isPinned("buenos-aires") {
		t.Errorf("pinnedPlaces = %v, want buenos-aires pinned", w.pinnedPlaces)
	}
	if w.zone != 0 {
		t.Errorf("zone = %d after pin toggle, want unchanged belgrade", w.zone)
	}
	if !w.zonePickerOpen {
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
	if w.isPinned("shanghai") {
		t.Errorf("pinnedPlaces = %v, want shanghai unpinned", w.pinnedPlaces)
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
}

func TestSettingsClockPickerScrollsToDeepPlace(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	scrollClockPickerTo(t, st, "Japan · Tokyo")
	st.click("Japan · Tokyo")
	tokyoIdx, ok := clock.FindPlace("tokyo")
	if !ok {
		t.Fatal("tokyo missing from clock places")
	}
	if w.zone != tokyoIdx {
		t.Errorf("zone = %d, want tokyo %d", w.zone, tokyoIdx)
	}
	if w.zonePickerOpen {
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
	st.switchTab("时钟")
	assertSettingsLabelsInside(t, st.tt, []string{
		"时区", "塞尔维亚 · 贝尔格莱德", "当地时间 14:00", "决定时钟的本地时间与四时轮转。", "更改时区…",
	}, st.width, st.height)
	st.click("更改时区…")
	if !w.zonePickerOpen {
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
	if w.zone != buenosIdx {
		t.Errorf("zone = %d, want buenos-aires %d", w.zone, buenosIdx)
	}
	assertSettingsLabelsInside(t, st.tt, []string{
		"时区", "阿根廷 · 布宜诺斯艾利斯", "当地时间 09:00",
	}, st.width, st.height)
}

func TestSettingsClockControls(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	pinCh := make(chan bool, 4)
	loginOn := false
	loginFail := false
	var loginCalls []bool
	w := &widget{
		pinned:       defaultPinned,
		face:         faceClassic,
		lang:         langEN,
		now:          fixedClockSettingsNow(),
		saveLook:     func(p prefs) { saved = append(saved, p) },
		pin:          func(v bool) { pinCh <- v },
		loginOpen:    func() bool { return loginOn },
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
	st.switchTab("Clock")
	st.click("12-hour")
	if !w.hour12 {
		t.Error("12-hour choice did not set hour12")
	}
	if len(saved) != 0 {
		t.Errorf("12-hour choice persisted during draft preview: %+v", saved)
	}
	st.click("24-hour")
	if w.hour12 {
		t.Error("24-hour choice did not clear hour12")
	}
	st.click("Always on top: On")
	if w.pinned {
		t.Error("switch did not unpin")
	}
	if _, ok := st.tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	select {
	case v := <-pinCh:
		if v {
			t.Error("pin callback got true after unpin, want false")
		}
	case <-time.After(time.Second):
		t.Fatal("pin callback was not called")
	}
	st.click("Always on top: Off")
	if !w.pinned {
		t.Error("switch did not re-pin")
	}
	select {
	case v := <-pinCh:
		if !v {
			t.Error("pin callback got false after re-pin, want true")
		}
	case <-time.After(time.Second):
		t.Fatal("pin callback was not called on re-pin")
	}
	st.click("Start with Windows: Off")
	if !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	st.click("Start with Windows: On")
	if w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off: startAtLogin=%v loginOn=%v calls=%v", w.startAtLogin, loginOn, loginCalls)
	}
	loginFail = true
	st.click("Start with Windows: Off")
	if w.startAtLogin || !w.loginErr {
		t.Errorf("login failure: startAtLogin=%v loginErr=%v, want unchanged state and error", w.startAtLogin, w.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	loginFail = false
	st.click("Start with Windows: Off")
	if !w.startAtLogin || w.loginErr {
		t.Errorf("login retry: startAtLogin=%v loginErr=%v, want success and cleared error", w.startAtLogin, w.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); ok {
		t.Error("startup failure hint stayed after a successful retry")
	}
}
