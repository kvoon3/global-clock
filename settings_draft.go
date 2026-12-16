package main

import (
	"github.com/egoist/mygo/ui"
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
	d.cacheGalleryOpen = false
	d.previousPreviewOpen = false
	d.previousLook = nil
	d.loginErr = false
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
	s.savedPinned = s.base.pinned
	s.savedStartAtLogin = s.base.startAtLogin
	s.scrollStates = map[string]*ui.ScrollState{}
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

func (s *settingsWindow) hasUnsavedChanges() bool {
	w := s.w
	if w == nil {
		return false
	}
	return !lookEqual(w.lookPrefs(), s.baseline) ||
		w.pinned != s.savedPinned ||
		w.startAtLogin != s.savedStartAtLogin
}

func (s *settingsWindow) saveDraft() {
	w := s.w
	b := s.base
	if w == nil || b == nil {
		return
	}
	cur := normalizePrefs(cloneLook(w.lookPrefs()))
	dirtyLook := !lookEqual(cur, s.baseline)
	pinChanged := w.pinned != b.pinned
	loginChanged := w.startAtLogin != b.startAtLogin
	if !dirtyLook && !pinChanged && !loginChanged {
		return
	}
	if loginChanged && b.loginSet != nil {
		if err := b.loginSet(w.startAtLogin); err != nil {
			w.loginErr = true
			w.startAtLogin = b.startAtLogin
			w.notifyChanged()
			return
		}
	}
	if loginChanged {
		b.startAtLogin = w.startAtLogin
		w.loginErr = false
	}
	refreshed := false
	if dirtyLook {
		prev := cloneLook(s.baseline)
		b.previousLook = &prev
		b.applyLook(cur)
		s.baseline = cloneLook(cur)
		refreshed = true
	}
	if pinChanged {
		b.pinned = w.pinned
		if b.pin != nil {
			go b.pin(w.pinned)
		}
		if b.pinChanged != nil {
			b.pinChanged(w.pinned)
		}
	}
	s.savedPinned = b.pinned
	s.savedStartAtLogin = b.startAtLogin
	b.persistLook()
	if !refreshed || pinChanged || loginChanged {
		b.notifyChanged()
	}
	if s.win != nil {
		s.invalidate()
	}
}

func (s *settingsWindow) previousTarget() (prefs, bool) {
	if s.w == nil {
		return prefs{}, false
	}
	if s.hasUnsavedChanges() {
		return normalizePrefs(cloneLook(s.baseline)), true
	}
	if s.base != nil && s.base.previousLook != nil {
		return normalizePrefs(cloneLook(*s.base.previousLook)), true
	}
	return prefs{}, false
}

func (s *settingsWindow) openPreviousPreview() {
	target, ok := s.previousTarget()
	if !ok {
		return
	}
	s.previousPreviewLook = target
	s.previousPreviewDirty = s.hasUnsavedChanges()
	s.previousPreviewOpen = true
	s.w.previousPreviewOpen = true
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
	s.w.applyLook(s.previousPreviewLook)
	if s.previousPreviewDirty {
		s.w.pinned = s.savedPinned
		s.w.startAtLogin = s.savedStartAtLogin
		s.w.loginErr = false
	}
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
	st.ScrollTo(0, y, ui.Smooth)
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
