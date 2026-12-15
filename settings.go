package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	settingsW          = 540
	settingsH          = 680
	settingsPadX       = 24
	settingsPadY       = 18
	settingsContentW   = settingsW - 2*settingsPadX
	settingsCardW      = settingsContentW - scrollbarPad
	settingsCardInnerW = settingsCardW - 32
	scrollbarPad       = 12
)

func currentAppVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return appVersion
}

type settingsWindow struct {
	w   *widget
	win *mygo.Window
}

func (s *settingsWindow) open() {
	s.w.refreshLoginState()
	if s.win != nil {
		s.win.SetTitle(s.w.lang.tr("settings_title"))
		s.win.Invalidate()
		s.win.Show()
		s.win.Focus()
		return
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             s.w.lang.tr("settings_title"),
		Width:             settingsW,
		Height:            settingsH,
		UseContentSize:    true,
		DisableResize:     true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		Content:           ui.View(s.view),
	})
	s.win = win
	s.w.settingsWin = s
	win.OnClosed(func() {
		if s.win == win {
			s.win = nil
		}
		if s.w.settingsWin == s {
			s.w.settingsWin = nil
		}
	})
	win.Focus()
}

func (s *settingsWindow) invalidate() {
	if s.win != nil {
		s.win.SetTitle(s.w.lang.tr("settings_title"))
		s.win.Invalidate()
	}
}

func (s *settingsWindow) close() {
	if s.win != nil {
		s.win.Close()
	}
}

func (s *settingsWindow) view(c *ui.Context) {
	w := s.w
	root := ui.Column(c).Fill().Background(updBg).Padding(settingsPadY, settingsPadX).Gap(12)
	root.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			if updateIconBitmap != nil {
				ui.Image(c, updateIconBitmap).Size(44, 44).Fit(ui.Contain)
			}
			ui.Column(c).Gap(1).Children(func() {
				ui.Text(c, w.lang.trf("settings_eyebrow_fmt", currentAppVersion())).FontSize(11).FontWeight(700).TextColor(updMuted).SingleLine()
				ui.Text(c, w.lang.tr("settings_title")).FontSize(21).FontWeight(700).TextColor(updInk).SingleLine()
			})
		})
		ui.Scroll(c).Grow(1).Width(settingsContentW).Padding(0, 12, 0, 0).Gap(10).Children(func() {
			s.appearanceSection(c)
			s.clockSection(c)
			s.updatesSection(c)
			ui.Box(c).Height(2)
		})
		ui.Row(c).Width(settingsContentW).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			settingsButton(c, "settings-close", w.lang.tr("btn_close"), true, func() { go s.close() })
		})
	})
}

func settingsCard(c *ui.Context, title string, children func()) {
	ui.Column(c).Width(settingsCardW).Background(updPanel).Radius(14).Padding(9, 16).Gap(7).Children(func() {
		ui.Text(c, title).FontSize(11).FontWeight(700).TextColor(updMuted).SingleLine()
		children()
	})
}

func settingsFieldLabel(c *ui.Context, label, hint string) {
	ui.Column(c).Gap(1).Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(updInk).SingleLine()
		if hint != "" {
			ui.Text(c, hint).FontSize(11).TextColor(updMuted).Width(settingsCardInnerW)
		}
	})
}

func (s *settingsWindow) appearanceSection(c *ui.Context) {
	w := s.w
	settingsCard(c, w.lang.tr("settings_appearance"), func() {
		settingsFieldLabel(c, w.lang.tr("settings_theme"), w.lang.tr("settings_theme_hint"))
		ui.Row(c).Gap(8).Children(func() {
			settingsChoice(c, "settings-theme-system", w.lang.tr("theme_system"), w.theme == "", func() { w.setThemePreference("") })
			settingsChoice(c, "settings-theme-light", w.lang.tr("theme_light"), w.theme == "light", func() { w.setThemePreference("light") })
			settingsChoice(c, "settings-theme-dark", w.lang.tr("theme_dark"), w.theme == "dark", func() { w.setThemePreference("dark") })
		})
		ui.Box(c).Height(1).Background(updBorder)
		settingsFieldLabel(c, w.lang.tr("settings_language"), "")
		ui.Row(c).Gap(8).Children(func() {
			settingsChoice(c, "settings-lang-system", w.lang.tr("lang_system"), w.langPref == "", func() { w.setLanguagePref("") })
			settingsChoice(c, "settings-lang-english", w.lang.tr("lang_english"), w.langPref == "en", func() { w.setLanguagePref("en") })
			settingsChoice(c, "settings-lang-chinese", w.lang.tr("lang_chinese"), w.langPref == "zh-Hans", func() { w.setLanguagePref("zh-Hans") })
		})
	})
}

func (s *settingsWindow) clockSection(c *ui.Context) {
	w := s.w
	settingsCard(c, w.lang.tr("settings_clock"), func() {
		settingsFieldLabel(c, w.lang.tr("settings_time_format"), w.lang.tr("settings_format_hint"))
		ui.Row(c).Gap(8).Children(func() {
			settingsChoice(c, "settings-format-24", w.lang.tr("format_24"), !w.hour12, func() { w.setHour12(false) })
			settingsChoice(c, "settings-format-12", w.lang.tr("format_12"), w.hour12, func() { w.setHour12(true) })
		})
		ui.Box(c).Height(1).Background(updBorder)
		ui.Row(c).Width(settingsCardInnerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_always_on_top")).FontSize(13).FontWeight(600).TextColor(updInk).SingleLine()
			pinLabelKey := "settings_always_on_top_off"
			if w.pinned {
				pinLabelKey = "settings_always_on_top_on"
			}
			settingsSwitch(c, "settings-pin", w.lang.tr(pinLabelKey), w.pinned, func() { w.setPinned(!w.pinned) })
		})
		ui.Box(c).Height(1).Background(updBorder)
		ui.Column(c).Width(settingsCardInnerW).Gap(3).Children(func() {
			ui.Row(c).Width(settingsCardInnerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, w.lang.tr("settings_start_at_login")).FontSize(13).FontWeight(600).TextColor(updInk).SingleLine()
				loginLabelKey := "settings_start_at_login_off"
				if w.startAtLogin {
					loginLabelKey = "settings_start_at_login_on"
				}
				settingsSwitch(c, "settings-start-at-login", w.lang.tr(loginLabelKey), w.startAtLogin, func() {
					w.setStartAtLogin(!w.startAtLogin)
				})
			})
			if w.loginErr {
				ui.Text(c, w.lang.tr("settings_login_failed")).FontSize(11).TextColor(pinActiveColor)
			}
		})
	})
}

func (s *settingsWindow) updatesSection(c *ui.Context) {
	w := s.w
	settingsCard(c, w.lang.tr("settings_updates"), func() {
		ui.Row(c).Width(settingsCardInnerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.trf("settings_version_fmt", currentAppVersion())).FontSize(13).FontWeight(600).TextColor(updInk).SingleLine()
			status := w.lang.tr("settings_update_uptodate")
			statusColor := updMuted
			if w.updateAvailable != "" {
				status = w.lang.trf("settings_update_available_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			}
			ui.Text(c, status).FontSize(12).FontWeight(600).TextColor(statusColor).SingleLine()
		})
		ui.Text(c, w.lang.tr("settings_update_auto")).FontSize(11).TextColor(updMuted).Width(settingsCardInnerW)
		ui.Row(c).Gap(8).Children(func() {
			settingsButton(c, "settings-check-updates", w.lang.tr("btn_check_updates"), false, func() {
				if w.checkUpdate != nil {
					w.checkUpdate()
				}
			})
			settingsButton(c, "settings-open-releases", w.lang.tr("btn_releases"), false, func() {
				go mygo.Shell.OpenExternal(releasesURL)
			})
		})
	})
}

func settingsChoice(c *ui.Context, key, label string, selected bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Height(30).Padding(0, 14).Radius(999)
	hovered := b.Hovered()
	bg := ui.Hex("#f7f2e8")
	fg := updInk
	border := updBorder
	if selected {
		bg = updInk
		fg = updCream
		border = updInk
	} else if hovered {
		bg = updHover
		if b.Pressed() {
			bg = updPressed
		}
	}
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	b.OnClick(onClick)
}

func settingsSwitch(c *ui.Context, key, label string, on bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Width(46).Height(24).Radius(999)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		track := updBorder
		if on {
			track = updInk
		} else if b.Hovered() {
			track = ui.Hex("#c7bca8")
		}
		p.Fill(r, track, r.H/2)
		kx := r.X + 12
		if on {
			kx = r.X + r.W - 12
		}
		var knob ui.Path
		knob.Circle(kx, r.Y+r.H/2, 9)
		p.FillPath(&knob, updCream)
	})
	b.OnClick(onClick)
}

func settingsButton(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Height(34).Padding(0, 16).Radius(9)
	hovered := b.Hovered()
	bg := ui.Transparent
	fg := updInk
	border := updBorder
	if primary {
		bg, fg, border = updInk, updCream, updInk
		if hovered {
			bg = updPrimary
		}
	} else if hovered {
		bg = updHover
		if b.Pressed() {
			bg = updPressed
		}
	} else if b.Pressed() {
		bg = updPressed
	}
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, label, 13, 600, fg)
	})
	b.OnClick(onClick)
}
