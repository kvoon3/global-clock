package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	settingsTabGeneral = iota
	settingsTabClock
	settingsTabFace
	settingsTabBackground
	settingsTabAbout
)

const (
	settingsWindowW     = 640
	settingsWindowH     = 720
	settingsWindowMaxH  = 800
	settingsMinH        = 480
	settingsWindowEdge  = 48
	settingsPad         = 20
	settingsRootGap     = 16
	settingsHeaderH     = 32
	settingsSidebarW    = 132
	settingsSidebarPad  = 6
	settingsSidebarGap  = 4
	settingsTabItemH    = 42
	settingsTabTextPad  = 16
	settingsBodyGap     = 20
	settingsContentW    = settingsWindowW - 2*settingsPad - settingsSidebarW - settingsBodyGap
	settingsCloseDelay  = 170 * time.Millisecond
	settingsTabSlide    = 220 * time.Millisecond
	settingsLiveTileH   = 96
	settingsPageGap     = 16
	settingsSectionPadV = 18
	settingsSectionPadH = 18
	settingsSectionGap  = 12
	settingsChoiceH     = 32
	settingsButtonH     = 36
	settingsSwitchW     = 44
	settingsSwitchH     = 24
	settingsFooterH     = 52
)

type settingsWindow struct {
	w            *widget
	main         *mygo.Window
	win          *mygo.Window
	full         bool
	closing      bool
	hidden       bool
	closed       bool
	normalBounds mygo.Rectangle
	baseline     prefs
}

func backgroundDialogParent(settings *settingsWindow, main *mygo.Window) *mygo.Window {
	if settings != nil && settings.win != nil && !settings.hidden {
		return settings.win
	}
	return main
}

func newSettingsWindow(w *widget, main *mygo.Window) *settingsWindow {
	return &settingsWindow{w: w, main: main}
}

func settingsWindowHeight(work mygo.Rectangle) int {
	h := min(settingsWindowH, settingsWindowMaxH)
	if work.Height > 0 {
		minH := settingsMinH
		if fit := work.Height - 16; minH > fit {
			minH = max(fit, 160)
		}
		h = min(h, max(work.Height-settingsWindowEdge, minH))
		h = max(h, minH)
	}
	return h
}

func settingsVisibleTabs(w *widget) []int {
	return []int{settingsTabGeneral, settingsTabClock, settingsTabFace, settingsTabBackground, settingsTabAbout}
}

func settingsNormalizeTab(w *widget) {
	for _, id := range settingsVisibleTabs(w) {
		if id == w.settingsTab {
			return
		}
	}
	w.settingsTab = settingsTabGeneral
}

func settingsTabLabel(w *widget, id int) string {
	switch id {
	case settingsTabGeneral:
		return w.lang.tr("settings_tab_general")
	case settingsTabClock:
		return w.lang.tr("settings_clock")
	case settingsTabFace:
		return w.lang.tr("settings_tab_face")
	case settingsTabBackground:
		return w.lang.tr("settings_background")
	default:
		return w.lang.tr("settings_tab_about")
	}
}

func settingsWindowPosition(work mygo.Rectangle, width, height int) (int, int) {
	return work.X + (work.Width-width)/2, work.Y + (work.Height-height)/2
}

func (s *settingsWindow) windowOptions(x, y, height int) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:             s.w.lang.tr("settings_title"),
		Width:             settingsWindowW,
		Height:            height,
		Position:          &mygo.Point{X: x, Y: y},
		UseContentSize:    true,
		Frameless:         true,
		Transparent:       true,
		DisableResize:     true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		Content:           ui.View(s.view),
	}
}

func (s *settingsWindow) workArea() mygo.Rectangle {
	display := mygo.Screen.PrimaryDisplay()
	if s.main != nil {
		display = mygo.Screen.DisplayMatching(s.main.Bounds())
	}
	if display.WorkArea.Width > 0 && display.WorkArea.Height > 0 {
		return display.WorkArea
	}
	return display.Bounds
}

func (s *settingsWindow) open() {
	w := s.w
	w.settingsWin = s
	w.refreshLoginState()
	settingsNormalizeTab(w)
	s.beginDraft()
	if s.win != nil {
		s.closing = false
		s.hidden = false
		s.closed = false
		s.win.Show()
		s.win.Restore()
		s.win.Focus()
		s.invalidate()
		return
	}
	work := s.workArea()
	height := settingsWindowHeight(work)
	x, y := settingsWindowPosition(work, settingsWindowW, height)
	win := mygo.NewWindow(s.windowOptions(x, y, height))
	s.win = win
	s.full = false
	s.closing = false
	s.hidden = false
	s.closed = false
	win.OnClosed(func() {
		if s.win != win {
			return
		}
		s.win = nil
		s.full = false
		s.closing = false
		s.hidden = false
		s.closed = true
		if w.settingsWin == s {
			w.settingsWin = nil
		}
		s.finishDraft()
		w.pickerOpen = false
		w.zonePickerOpen = false
	})
	win.Show()
	win.Focus()
}

func (s *settingsWindow) close() {
	s.w.pickerOpen = false
	s.w.zonePickerOpen = false
	if s.win == nil {
		s.closed = true
		s.finishDraft()
		return
	}
	if s.closing {
		return
	}
	s.closing = true
	win := s.win
	win.Invalidate()
	time.AfterFunc(settingsCloseDelay, func() {
		if s.win == win && s.closing {
			win.Close()
		}
	})
}

func (s *settingsWindow) hide() {
	s.hidden = true
	if s.win != nil {
		s.win.Hide()
	}
}

func (s *settingsWindow) show() {
	s.hidden = false
	if s.win != nil {
		s.win.Show()
		s.win.Focus()
		s.win.Invalidate()
	}
}

func (s *settingsWindow) invalidate() {
	if s.win == nil {
		return
	}
	s.win.SetTitle(s.w.lang.tr("settings_title"))
	if !s.full {
		s.syncHeight()
	}
	s.win.Invalidate()
}

func (s *settingsWindow) syncHeight() {
	desired := settingsWindowHeight(s.workArea())
	bounds := s.win.Bounds()
	if bounds.Height == desired && bounds.Width == settingsWindowW {
		return
	}
	work := s.workArea()
	y := bounds.Y
	if y+desired > work.Y+work.Height {
		y = work.Y + work.Height - desired
	}
	if y < work.Y {
		y = work.Y
	}
	s.win.SetBounds(mygo.Rectangle{X: bounds.X, Y: y, Width: settingsWindowW, Height: desired})
}

func (s *settingsWindow) minimize() {
	if s.win != nil {
		s.win.Minimize()
	}
}

func (s *settingsWindow) toggleFull() {
	if s.win == nil {
		s.full = !s.full
		return
	}
	if !s.full {
		s.normalBounds = s.win.Bounds()
		display := mygo.Screen.DisplayMatching(s.normalBounds)
		target := display.Bounds
		if target.Width <= 0 || target.Height <= 0 {
			target = display.WorkArea
		}
		s.full = true
		s.win.SetBounds(target)
	} else {
		s.full = false
		s.win.SetBounds(s.normalBounds)
	}
	s.win.Invalidate()
}
