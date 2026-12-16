package main

func (s *settingsWindow) beginDraft() {
	if s.w.deferPersistence {
		return
	}
	s.w.deferPersistence = true
	s.baseline = normalizePrefs(cloneLook(s.w.lookPrefs()))
}

func (s *settingsWindow) finishDraft() {
	w := s.w
	if !w.deferPersistence {
		return
	}
	w.deferPersistence = false
	if !lookEqual(w.lookPrefs(), s.baseline) {
		w.applyLook(s.baseline)
	}
}

func (s *settingsWindow) hasUnsavedChanges() bool {
	return !lookEqual(s.w.lookPrefs(), s.baseline)
}

func (s *settingsWindow) saveDraft() {
	w := s.w
	cur := normalizePrefs(cloneLook(w.lookPrefs()))
	if lookEqual(cur, s.baseline) {
		return
	}
	prev := cloneLook(s.baseline)
	w.previousLook = &prev
	s.baseline = cur
	w.persistLook()
	w.refreshSettings()
}

func (s *settingsWindow) restorePrevious() {
	w := s.w
	if s.hasUnsavedChanges() {
		w.applyLook(s.baseline)
		return
	}
	if w.previousLook == nil {
		return
	}
	w.applyLook(*w.previousLook)
}
