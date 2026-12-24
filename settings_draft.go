package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	settingsWheelStep     = 0.36
	settingsWheelDuration = 280 * time.Millisecond
)

func (w *widget) cloneForDraft() *widget {
	d := *w
	d.draft = true
	d.deferPersistence = true
	d.wallpapers = cloneFaceWallpapers(w.snapshotWallpapers())
	d.pinnedPlaces = append([]string{}, w.pinnedPlaces...)
	d.backgroundCache = map[string]*ui.Bitmap{}
	for spec, bmp := range w.backgroundCache {
		d.backgroundCache[spec] = bmp
	}
	d.settingsWin = nil
	d.menuHost = nil
	d.menu = dropdownNone
	d.fillCanvas = nil
	d.fillCanvasSize = [2]int{}
	d.previewFillCanvas = nil
	d.previewFillCanvasSize = [2]int{}
	d.refresh = nil
	d.saveLook = nil
	d.pin = nil
	d.pinChanged = nil
	d.loginOpen = nil
	d.loginSet = nil
	d.tray = nil
	d.openSettings = nil
	d.present = nil
	d.pickerOpen = false
	d.zonePickerOpen = false
	d.previousPreviewOpen = false
	d.faceSubTab = 0
	d.onlineLoadedCount = 0
	d.previousLook = nil
	d.loginErr = false
	d.previewEpoch = time.Time{}
	return &d
}

func (s *settingsWindow) startDraft() {
	if s.base == nil {
		return
	}
	d := s.base.cloneForDraft()
	d.settingsWin = s
	s.w = d
	s.drafting = true
	s.baseline = normalizePrefs(cloneLook(s.base.lookPrefs()))
	s.scrollStates = map[string]*ui.ScrollState{}
	s.scrollTargets = map[string]float32{}
	s.previousPreviewOpen = false
	s.previousPreviewLook = prefs{}
	s.previousPreviewEpoch = time.Time{}
	s.base.settingsWin = s
}

func (s *settingsWindow) beginDraft() {
	if !s.drafting {
		s.startDraft()
	}
}

func (s *settingsWindow) finishDraft() {
	if !s.drafting {
		return
	}
	s.drafting = false
	if s.base != nil && s.base.settingsWin == s {
		s.base.settingsWin = nil
	}
}

func (s *settingsWindow) syncGlobalsFromBase() {
	d, b := s.w, s.base
	if d == nil || b == nil {
		return
	}
	d.theme = b.theme
	d.hour12 = b.hour12
	d.tempUnit = b.tempUnit
	d.reduceMotion = b.reduceMotion
	if d.zone != b.zone {
		d.previewEpoch = time.Time{}
	}
	d.zone = b.zone
	d.pinnedPlaces = append([]string{}, b.pinnedPlaces...)
	d.langPref = b.langPref
	d.lang = b.lang
	d.systemLang = b.systemLang
	d.systemDark = b.systemDark
	d.pinned = b.pinned
	d.startAtLogin = b.startAtLogin
	d.loginErr = b.loginErr
	d.updateAvailable = b.updateAvailable
	d.updateInstalling = b.updateInstalling
	d.updateInstalled = b.updateInstalled
}

func (s *settingsWindow) hasUnsavedChanges() bool {
	w := s.w
	if w == nil {
		return false
	}
	return !faceLookEqual(w.faceLook(), faceLookFromPrefs(s.baseline))
}

func (s *settingsWindow) saveDraft() {
	w := s.w
	b := s.base
	if w == nil || b == nil {
		return
	}
	cur := cloneFaceLook(w.faceLook())
	if faceLookEqual(cur, faceLookFromPrefs(s.baseline)) {
		return
	}
	prev := normalizePrefs(cloneLook(b.lookPrefs()))
	b.previousLook = &prev
	b.applyFaceLook(cur)
	s.baseline = normalizePrefs(cloneLook(b.lookPrefs()))
	b.persistLook()
	b.notifyChanged()
	if s.win != nil {
		s.invalidate()
	}
}

func (s *settingsWindow) previousTarget() (prefs, bool) {
	if s.w == nil || s.base == nil {
		return prefs{}, false
	}
	var fl faceLook
	switch {
	case s.hasUnsavedChanges():
		fl = faceLookFromPrefs(s.baseline)
	case s.base.previousLook != nil:
		fl = faceLookFromPrefs(*s.base.previousLook)
	default:
		return prefs{}, false
	}
	base := normalizePrefs(cloneLook(s.base.lookPrefs()))
	return base.withFaceLook(fl), true
}

func (s *settingsWindow) openPreviousPreview() {
	target, ok := s.previousTarget()
	if !ok {
		return
	}
	s.previousPreviewLook = target
	s.previousPreviewOpen = true
	s.previousPreviewEpoch = time.Time{}
	s.w.previousPreviewOpen = true
	s.w.pickerOpen = false
	s.invalidate()
}

func (s *settingsWindow) closePreviousPreview() {
	s.previousPreviewOpen = false
	if s.w != nil {
		s.w.previousPreviewOpen = false
	}
	s.invalidate()
}

func (s *settingsWindow) restorePreviousPreview() {
	if s.w == nil || !s.previousPreviewOpen {
		return
	}
	s.w.applyFaceLook(faceLookFromPrefs(s.previousPreviewLook))
	s.previousPreviewOpen = false
	s.w.previousPreviewOpen = false
	s.w.notifyChanged()
	s.invalidate()
}

func (w *widget) settingsScroll(key string) *ui.ScrollState {
	if w != nil && w.settingsWin != nil {
		return w.settingsWin.scrollState(key)
	}
	return &ui.ScrollState{}
}

func (s *settingsWindow) smoothScrollTo(key string, y float32) {
	st := s.scrollState(key)
	st.ScrollTo(0, y, ui.Animation{Duration: settingsWheelDuration, Ease: ui.EaseOut})
	if s.win != nil {
		s.win.Invalidate()
	}
}

func (s *settingsWindow) scrollState(key string) *ui.ScrollState {
	if s.scrollStates == nil {
		s.scrollStates = map[string]*ui.ScrollState{}
	}
	st := s.scrollStates[key]
	if st == nil {
		st = &ui.ScrollState{}
		s.scrollStates[key] = st
	}
	return st
}

func (s *settingsWindow) smoothScrollInput(key string, st *ui.ScrollState) func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll {
			return false
		}
		if ev.Precise || ev.DX != 0 {
			delete(s.scrollTargets, key)
			return false
		}
		if ev.DY == 0 {
			return false
		}
		base := st.Y
		if st.Scrolling() {
			if target, ok := s.scrollTargets[key]; ok {
				base = target
			}
		}
		target := base + ev.DY*settingsWheelStep
		if target < 0 {
			target = 0
		}
		if st.MaxY > 0 && target > st.MaxY {
			target = st.MaxY
		}
		if !st.Scrolling() && target == st.Y {
			return true
		}
		if s.scrollTargets == nil {
			s.scrollTargets = map[string]float32{}
		}
		s.scrollTargets[key] = target
		st.ScrollTo(0, target, ui.Animation{Duration: settingsWheelDuration, Ease: ui.EaseOut})
		if s.win != nil {
			s.win.Invalidate()
		}
		return true
	}
}

func (s *settingsWindow) settingsScrollView(c *ui.Context, key string, gap float32, children func()) ui.Element {
	st := s.scrollState(key)
	return ui.Scroll(c).Key("settings-scroll-" + key).Fill().Gap(gap).TrackScroll(st).HandleInput(s.smoothScrollInput(key, st)).Children(children)
}
