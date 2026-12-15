package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	settingsTabGeneral = iota
	settingsTabClock
	settingsTabHandwriting
	settingsTabTextColor
	settingsTabBackground
	settingsTabAbout
)

const (
	settingsWindowW    = 560
	settingsWindowMaxH = 800
	settingsWindowEdge = 48
	settingsPad        = 16
	settingsRootGap    = 12
	settingsHeaderH    = 28
	settingsSidebarW   = 112
	settingsSidebarPad = 4
	settingsSidebarGap = 2
	settingsTabItemH   = 36
	settingsBodyGap    = 14
	settingsContentW   = settingsWindowW - 2*settingsPad - settingsSidebarW - settingsBodyGap
	settingsMinH       = 240
	settingsCloseDelay = 170 * time.Millisecond
	settingsTabSlide   = 220 * time.Millisecond
)

const (
	settingsLine10         = 14
	settingsLine11         = 15
	settingsChoiceH        = 24
	settingsSwitchH        = 20
	settingsButtonH        = 30
	settingsFontCellH      = 42
	settingsFontGridGap    = 6
	settingsBgTileH        = 64
	settingsLiveTileH      = 78
	settingsBgGridGap      = 8
	settingsSectionPad     = 10
	settingsSectionGap     = 5
	settingsLoginErrGap    = 3
	settingsPickerGap      = 8
	settingsSectionTitleH  = settingsLine10
	settingsPageGap        = 10
	settingsDotH           = 30
	settingsPickerRowH     = 24
	settingsPickerPreviewH = 84
	settingsPickerScrollH  = 322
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

func settingsWindowHeightFor(w *widget, work mygo.Rectangle) int {
	h := min(settingsDesiredHeight(w), settingsWindowHeight(work))
	if h < settingsMinH {
		h = settingsMinH
	}
	return h
}

func settingsVisibleTabs(w *widget) []int {
	tabs := []int{settingsTabGeneral, settingsTabClock}
	if faceUsesHandFont(w.face) {
		tabs = append(tabs, settingsTabHandwriting)
	}
	if w.face == faceScript {
		tabs = append(tabs, settingsTabTextColor)
	}
	return append(tabs, settingsTabBackground, settingsTabAbout)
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
	case settingsTabHandwriting:
		return w.lang.tr("settings_handwriting")
	case settingsTabTextColor:
		return w.lang.tr("settings_text_color")
	case settingsTabBackground:
		return w.lang.tr("settings_background")
	default:
		return w.lang.tr("settings_tab_about")
	}
}

func settingsWindowPosition(work mygo.Rectangle, width, height int) (int, int) {
	return work.X + (work.Width-width)/2, work.Y + (work.Height-height)/2
}

func settingsSidebarMinH(w *widget) int {
	n := len(settingsVisibleTabs(w))
	return 2*settingsSidebarPad + n*settingsTabItemH + (n-1)*settingsSidebarGap
}

func settingsSectionH(children ...int) int {
	h := 2*settingsSectionPad + settingsSectionTitleH
	for _, ch := range children {
		h += settingsSectionGap + ch
	}
	return h
}

func settingsHandGridH() int {
	rows := (len(handFontOptions) + 1) / 2
	return rows*settingsFontCellH + (rows-1)*settingsFontGridGap
}

func settingsBgGridH() int {
	rows := (len(builtinBackgrounds) + 2) / 3
	return rows*settingsBgTileH + (rows-1)*settingsBgGridGap
}

func settingsDynamicGridH() int {
	return 2*settingsLiveTileH + settingsBgGridGap
}

func settingsGeneralContentH() int {
	return settingsSectionH(settingsChoiceH, settingsChoiceH)
}

func settingsClockContentH(loginErr bool) int {
	loginBlock := settingsSwitchH
	if loginErr {
		loginBlock += settingsLoginErrGap + settingsLine10
	}
	return settingsSectionH(settingsChoiceH, settingsSwitchH, loginBlock)
}

func settingsHandwritingContentH() int {
	return settingsSectionH(settingsLine10, settingsHandGridH())
}

func settingsTextColorContentH(pickerOpen bool) int {
	if pickerOpen {
		return settingsPickerContentH()
	}
	return settingsSectionH(settingsDotH)
}

func settingsBackgroundContentH(w *widget) int {
	children := []int{settingsChoiceH, settingsLine11}
	if w.wallpaper.Mode == wallpaperModeRotation {
		children = append(children, settingsChoiceH)
	}
	if w.backgroundErr {
		children = append(children, settingsLine10)
	}
	children = append(children, settingsBgGridH(), settingsButtonH)
	return settingsSectionH(children...) + settingsPageGap + settingsSectionH(settingsDynamicGridH())
}

func settingsAboutContentH() int {
	return settingsSectionH(settingsLine11, settingsLine10, settingsButtonH)
}

func settingsPickerContentH() int {
	return settingsPickerRowH + settingsPickerGap + settingsPickerPreviewH + settingsPickerGap +
		settingsPickerScrollH + settingsPickerGap + settingsButtonH
}

func settingsContentH(w *widget) int {
	switch w.settingsTab {
	case settingsTabClock:
		return settingsClockContentH(w.loginErr)
	case settingsTabHandwriting:
		return settingsHandwritingContentH()
	case settingsTabTextColor:
		return settingsTextColorContentH(w.pickerOpen)
	case settingsTabBackground:
		return settingsBackgroundContentH(w)
	case settingsTabAbout:
		return settingsAboutContentH()
	default:
		return settingsGeneralContentH()
	}
}

func settingsDesiredHeight(w *widget) int {
	body := max(settingsSidebarMinH(w), settingsContentH(w))
	return 2*settingsPad + settingsHeaderH + settingsRootGap + body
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
	height := settingsWindowHeightFor(s.w, work)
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
	if !s.full {
		s.syncHeight()
	}
	s.win.Invalidate()
}

func (s *settingsWindow) syncHeight() {
	desired := settingsWindowHeightFor(s.w, s.workArea())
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
