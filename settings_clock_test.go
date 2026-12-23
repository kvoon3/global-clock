package main

import (
	"global-clock/clock"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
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
	if !d.hour12 || !w.hour12 {
		t.Errorf("12-hour: draft=%v desktop=%v, want both true immediately", d.hour12, w.hour12)
	}
	if len(saved) != 1 || !saved[0].Hour12 {
		t.Errorf("12-hour persisted %+v, want one record with hour12", saved)
	}
	if _, ok := st.tt.Find("Local time 2:00 PM"); !ok {
		t.Error("zone section did not reformat local time to 12-hour")
	}
	st.click("24-hour")
	st.frame()
	if d.hour12 || w.hour12 {
		t.Errorf("24-hour: draft=%v desktop=%v, want both false immediately", d.hour12, w.hour12)
	}
	if len(saved) != 2 || saved[1].Hour12 {
		t.Errorf("24-hour persisted %+v, want second record with 24-hour", saved)
	}
	if _, ok := st.tt.Find("Local time 14:00"); !ok {
		t.Error("zone section did not restore 24-hour local time")
	}
}

func TestSettingsZonePickerChristmasCountdownSwitchesDraftFace(t *testing.T) {
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.face = faceFlip
		w.wallpapers = defaultFaceWallpapers()
		w.saveLook = func(prefs) {}
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	if _, ok := st.tt.Find("Christmas countdown"); !ok {
		t.Fatal("zone picker is missing the Christmas countdown option")
	}
	st.click("Christmas countdown")
	st.frame()
	if d.face != faceRiso {
		t.Errorf("draft face after countdown = %d, want riso %d", d.face, faceRiso)
	}
	shanghaiIdx, ok := clock.FindPlace("shanghai")
	if !ok {
		t.Fatal("shanghai missing from clock places")
	}
	if d.zone != shanghaiIdx || w.zone != shanghaiIdx {
		t.Errorf("zone after countdown = draft %d desktop %d, want shanghai %d", d.zone, w.zone, shanghaiIdx)
	}
	if w.face != faceFlip {
		t.Errorf("desktop face after countdown = %d, want unchanged draft target %d", w.face, faceFlip)
	}
	if d.zonePickerOpen {
		t.Error("choosing Christmas countdown left the zone picker open")
	}
}

func TestSettingsClockChangeZoneImmediateAndKeepsFaceDraft(t *testing.T) {
	var saved []prefs
	refreshCalls := 0
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.face = faceFlip
		w.wallpapers = defaultFaceWallpapers()
		w.saveLook = func(p prefs) { saved = append(saved, p) }
		w.refresh = func() { refreshCalls++ }
	})
	d := st.s.w
	st.switchTab("Face")
	st.click("Handwritten text")
	if d.face != faceScript || w.face != faceFlip {
		t.Fatalf("face draft: draft=%d desktop=%d, want script draft and flip desktop", d.face, w.face)
	}
	if !st.s.hasUnsavedChanges() {
		t.Fatal("face draft change not marked unsaved")
	}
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
	if d.zone != buenosIdx || w.zone != buenosIdx {
		t.Errorf("zone: draft=%d desktop=%d, want buenos-aires %d immediately", d.zone, w.zone, buenosIdx)
	}
	if d.zonePickerOpen {
		t.Error("choosing a place left the picker open")
	}
	if len(saved) != 1 || saved[0].Zone != "buenos-aires" {
		t.Fatalf("zone persisted %+v, want one record with zone buenos-aires", saved)
	}
	if saved[0].Face != faceFlip {
		t.Errorf("immediate zone save persisted draft face %d, want committed desktop face %d", saved[0].Face, faceFlip)
	}
	if refreshCalls == 0 {
		t.Error("immediate zone change did not refresh the main window")
	}
	if _, ok := st.tt.Find("Argentina · Buenos Aires"); !ok {
		t.Error("Clock tab did not show the chosen place")
	}
	if _, ok := st.tt.Find("Local time 09:00"); !ok {
		t.Error("Clock tab did not show the chosen zone local time")
	}
	if d.face != faceScript || w.face != faceFlip {
		t.Errorf("zone change disturbed face draft: draft=%d desktop=%d", d.face, w.face)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); !ok {
		t.Error("footer did not keep the unsaved face hint")
	}
	st.click("Save")
	if len(saved) != 2 || saved[1].Face != faceScript || saved[1].Zone != "buenos-aires" {
		t.Fatalf("Save persisted %+v, want second record with face script and zone buenos-aires", saved)
	}
	if w.face != faceScript || w.zone != buenosIdx {
		t.Errorf("desktop after Save: face=%d zone=%d, want script/%d", w.face, w.zone, buenosIdx)
	}
	if _, ok := st.tt.Find("Unsaved face changes"); ok {
		t.Error("footer still shows unsaved face hint after Save")
	}
	target, ok := st.s.previousTarget()
	if !ok || target.Face != faceFlip || target.Zone != "buenos-aires" {
		t.Fatalf("previous face target after Save = %+v ok=%v, want flip face with current zone buenos-aires", target, ok)
	}
	st.s.openPreviousPreview()
	st.s.restorePreviousPreview()
	st.frame()
	if d.face != faceFlip || w.face != faceScript {
		t.Errorf("after restoring previous face: draft=%d desktop=%d, want flip draft and script desktop", d.face, w.face)
	}
	if d.zone != buenosIdx || w.zone != buenosIdx {
		t.Errorf("restoring previous face changed zone: draft=%d desktop=%d, want buenos-aires", d.zone, w.zone)
	}
	st.s.saveDraft()
	st.frame()
	if w.face != faceFlip || w.zone != buenosIdx {
		t.Errorf("after saving restored face: desktop face=%d zone=%d, want flip/buenos-aires", w.face, w.zone)
	}
}

func TestSettingsClockZonePersistsOnCloseWithoutSave(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	st.switchTab("Face")
	st.click("Handwritten face")
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Argentina · Buenos Aires")
	buenosIdx, _ := clock.FindPlace("buenos-aires")
	if w.zone != buenosIdx || w.face != faceClassic {
		t.Fatalf("before close: zone=%d face=%d, want buenos-aires/%d and classic desktop", w.zone, w.face, buenosIdx)
	}
	st.s.close()
	if !st.s.closed {
		t.Fatal("close with nil window did not mark the settings closed")
	}
	if w.zone != buenosIdx {
		t.Errorf("desktop zone = %d after close, want immediate buenos-aires %d", w.zone, buenosIdx)
	}
	if w.face != faceClassic {
		t.Errorf("desktop face = %d after close without Save, want unchanged classic", w.face)
	}
	if len(saved) != 1 || saved[0].Zone != "buenos-aires" || saved[0].Face != faceClassic {
		t.Errorf("persisted %+v, want only immediate zone record with committed classic face", saved)
	}
}

func TestSettingsClockPickerPinTogglesImmediately(t *testing.T) {
	var saved []prefs
	st, w := newClockSettingsTester(t, func(w *widget) {
		w.saveLook = func(p prefs) { saved = append(saved, p) }
	})
	d := st.s.w
	st.switchTab("Clock")
	st.click("Change Time Zone…")
	st.click("Pin Argentina · Buenos Aires")
	if !d.isPinned("buenos-aires") || !w.isPinned("buenos-aires") {
		t.Errorf("pinnedPlaces: draft=%v desktop=%v, want buenos-aires pinned immediately", d.pinnedPlaces, w.pinnedPlaces)
	}
	if d.zone != 0 || w.zone != 0 {
		t.Errorf("zone changed on pin toggle: draft=%d desktop=%d, want belgrade 0", d.zone, w.zone)
	}
	if !d.zonePickerOpen {
		t.Error("pin toggle closed the zone picker")
	}
	if len(saved) != 1 {
		t.Fatalf("pin toggle persisted %d records, want 1", len(saved))
	}
	if len(saved[0].Pinned) != 3 || saved[0].Pinned[2] != "buenos-aires" {
		t.Errorf("immediate pin save pinned = %v, want buenos-aires appended", saved[0].Pinned)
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
	if d.isPinned("shanghai") || w.isPinned("shanghai") {
		t.Errorf("pinnedPlaces: draft=%v desktop=%v, want shanghai unpinned immediately", d.pinnedPlaces, w.pinnedPlaces)
	}
	if len(saved) != 2 {
		t.Fatalf("second pin toggle persisted %d records, want 2", len(saved))
	}
	want := []string{"belgrade", "buenos-aires"}
	if len(saved[1].Pinned) != len(want) || saved[1].Pinned[0] != want[0] || saved[1].Pinned[1] != want[1] {
		t.Errorf("saved pinned = %v, want %v", saved[1].Pinned, want)
	}
	if len(w.pinnedPlaces) != 2 || w.pinnedPlaces[0] != "belgrade" || w.pinnedPlaces[1] != "buenos-aires" {
		t.Errorf("desktop pinnedPlaces = %v, want %v", w.pinnedPlaces, want)
	}
	shanghai, ok := st.tt.Find("China · Shanghai")
	if !ok {
		t.Fatal("unpinned shanghai row missing")
	}
	if !(belgrade.Y < buenos.Y && buenos.Y < shanghai.Y) {
		t.Errorf("shanghai did not move below the pinned rows into all places: belgrade %.1f buenos %.1f shanghai %.1f", belgrade.Y, buenos.Y, shanghai.Y)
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
	if d.zone != tokyoIdx || w.zone != tokyoIdx {
		t.Errorf("zone: draft=%d desktop=%d, want tokyo %d immediately", d.zone, w.zone, tokyoIdx)
	}
	if d.zonePickerOpen {
		t.Error("choosing a deep place left the picker open")
	}
	if _, ok := st.tt.Find("Local time 21:00"); !ok {
		t.Error("Clock tab did not show tokyo local time")
	}
	if len(saved) != 1 || saved[0].Zone != "tokyo" {
		t.Errorf("zone choice persisted %+v, want one record with tokyo", saved)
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
	if d.zone != buenosIdx || w.zone != buenosIdx {
		t.Errorf("zone: draft=%d desktop=%d, want buenos-aires %d immediately", d.zone, w.zone, buenosIdx)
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
	if !d.hour12 || !w.hour12 {
		t.Errorf("12-hour: draft=%v desktop=%v, want both true immediately", d.hour12, w.hour12)
	}
	if len(saved) != 1 || !saved[0].Hour12 {
		t.Errorf("12-hour persisted %+v, want one record with hour12", saved)
	}
	st.click("24-hour")
	if d.hour12 || w.hour12 {
		t.Errorf("24-hour: draft=%v desktop=%v, want both false", d.hour12, w.hour12)
	}
	st.click("Always on top: On")
	waitPinCall(t, pinCh, false)
	if d.pinned || w.pinned {
		t.Errorf("always on top: draft=%v desktop=%v, want false immediately", d.pinned, w.pinned)
	}
	if _, ok := st.tt.Find("Always on top: Off"); !ok {
		t.Error("switch label did not update to Always on top: Off")
	}
	st.click("Always on top: Off")
	waitPinCall(t, pinCh, true)
	if !d.pinned || !w.pinned {
		t.Errorf("always on top back: draft=%v desktop=%v, want both true", d.pinned, w.pinned)
	}
	st.click("Start with Windows: Off")
	if !d.startAtLogin || !w.startAtLogin || !loginOn || len(loginCalls) != 1 || !loginCalls[0] {
		t.Errorf("startup toggle on: draft=%v desktop=%v loginOn=%v calls=%v, want immediate on", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	if _, ok := st.tt.Find("Start with Windows: On"); !ok {
		t.Error("startup label did not update to On")
	}
	st.click("Start with Windows: On")
	if d.startAtLogin || w.startAtLogin || loginOn || len(loginCalls) != 2 || loginCalls[1] {
		t.Errorf("startup toggle off: draft=%v desktop=%v loginOn=%v calls=%v, want immediate off", d.startAtLogin, w.startAtLogin, loginOn, loginCalls)
	}
	loginFail = true
	st.click("Start with Windows: Off")
	if w.startAtLogin || !d.loginErr || !w.loginErr {
		t.Errorf("login failure: desktop=%v draftErr=%v desktopErr=%v, want false and errors", w.startAtLogin, d.loginErr, w.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); !ok {
		t.Error("startup failure hint not shown")
	}
	loginFail = false
	st.click("Start with Windows: Off")
	if !d.startAtLogin || !w.startAtLogin || d.loginErr || w.loginErr {
		t.Errorf("login retry: draft={%v,%v} desktop={%v,%v}, want true without error", d.startAtLogin, d.loginErr, w.startAtLogin, w.loginErr)
	}
	if _, ok := st.tt.Find("Couldn't change the startup setting."); ok {
		t.Error("startup failure hint stayed after a successful retry")
	}
}
