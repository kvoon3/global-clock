package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	settingsWindowW    = 460
	settingsWindowMaxH = 680
	settingsWindowEdge = 48
	settingsPad        = 18
	settingsMinH       = 240
	settingsCloseDelay = 170 * time.Millisecond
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
	h := min(settingsWindowMaxH, work.Height-settingsWindowEdge)
	if h < settingsMinH {
		h = max(settingsMinH, work.Height-16)
	}
	return h
}

func settingsWindowPosition(work mygo.Rectangle, width, height int) (int, int) {
	return work.X + (work.Width-width)/2, work.Y + (work.Height-height)/2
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
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             w.lang.tr("settings_title"),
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
		AlwaysOnTop:       true,
		Content:           ui.View(s.view),
	})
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
		w.pickerOpen = false
	})
	win.Show()
	win.Focus()
}

func (s *settingsWindow) close() {
	s.w.pickerOpen = false
	if s.win == nil {
		s.closed = true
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
	s.win.Invalidate()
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
