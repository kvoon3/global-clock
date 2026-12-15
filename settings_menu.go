package main

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func currentAppVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return appVersion
}

func (w *widget) settingsMenuView(c *ui.Context) {
	root := ui.Column(c).Fill().Background(pillColor).Border(1, pillBorder).Radius(14).Padding(12).Gap(8)
	root.Children(func() {
		ui.Row(c).Width(312).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_title")).FontSize(16).FontWeight(700).TextColor(uiTextColor).SingleLine()
			ui.Text(c, fmt.Sprintf("v%s", currentAppVersion())).FontSize(10).FontWeight(600).TextColor(idleLabelColor.Alpha(0.55)).SingleLine()
		})
		ui.Scroll(c).Key("settings-scroll").Grow(1).Width(312).Gap(7).Children(func() {
			w.settingsAppearanceSection(c)
			if faceUsesHandFont(w.face) {
				w.settingsHandwritingSection(c)
			}
			w.settingsClockSection(c)
			w.settingsUpdatesSection(c)
		})
	})
}

func settingsSection(c *ui.Context, title string, children func()) {
	ui.Column(c).Width(312).Background(ui.RGBA(255, 255, 255, 0.06)).Radius(10).Padding(8, 10).Gap(5).Children(func() {
		ui.Text(c, title).FontSize(10).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).SingleLine()
		children()
	})
}

func (w *widget) settingsAppearanceSection(c *ui.Context) {
	settingsSection(c, w.lang.tr("settings_appearance"), func() {
		ui.Row(c).Width(292).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_theme")).Width(58).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-theme-system", w.lang.tr("theme_system"), w.theme == "", func() { w.setThemePreference("") })
			settingsChoice(c, "settings-theme-light", w.lang.tr("theme_light"), w.theme == "light", func() { w.setThemePreference("light") })
			settingsChoice(c, "settings-theme-dark", w.lang.tr("theme_dark"), w.theme == "dark", func() { w.setThemePreference("dark") })
		})
		ui.Row(c).Width(292).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_language")).Width(58).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-lang-system", w.lang.tr("lang_system"), w.langPref == "", func() { w.setLanguagePref("") })
			settingsChoice(c, "settings-lang-english", w.lang.tr("lang_english"), w.langPref == "en", func() { w.setLanguagePref("en") })
			settingsChoice(c, "settings-lang-chinese", w.lang.tr("lang_chinese"), w.langPref == "zh-Hans", func() { w.setLanguagePref("zh-Hans") })
		})
	})
}

func (w *widget) settingsHandwritingSection(c *ui.Context) {
	settingsSection(c, w.lang.tr("settings_handwriting"), func() {
		ui.Text(c, w.lang.tr("settings_font_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		ui.Column(c).Width(292).Gap(6).Children(func() {
			for i := 0; i < len(handFontOptions); i += 2 {
				ui.Row(c).Width(292).Gap(6).Children(func() {
					for j := i; j < i+2; j++ {
						if j >= len(handFontOptions) {
							ui.Box(c).Grow(1).Height(42)
							continue
						}
						w.settingsFontCell(c, handFontOptions[j])
					}
				})
			}
		})
	})
}

func (w *widget) settingsFontCell(c *ui.Context, opt handFontOption) {
	key := opt.ID
	displayName := opt.Name
	if opt.ID == "" {
		key = "system"
		displayName = w.lang.tr("font_system")
	}
	b := ui.ButtonBase(c.Key("settings-font-" + key)).Label(displayName).Grow(1).Height(42).Radius(8)
	selected := w.handFont == opt.ID
	bg := ui.Transparent
	borderColor := ui.RGBA(255, 255, 255, 0.10)
	if selected {
		bg = controlHoverBg
		borderColor = uiTextColor.Alpha(0.7)
	} else if b.Hovered() {
		bg = controlHoverBg
	}
	b.Background(bg).Border(1, borderColor)
	b.Children(func() {
		ui.Column(c).Center().Gap(0).Children(func() {
			centeredUI(c, "12:34", 15, 600, uiTextColor).Font(opt.Family)
			centeredUI(c, displayName, 9, 600, idleLabelColor.Alpha(0.65))
		})
	})
	b.OnClick(func() { w.setHandFont(opt.ID) })
}

func (w *widget) settingsClockSection(c *ui.Context) {
	settingsSection(c, w.lang.tr("settings_clock"), func() {
		ui.Row(c).Width(292).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_time_format")).Width(72).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-format-24", w.lang.tr("format_24"), !w.hour12, func() { w.setHour12(false) })
			settingsChoice(c, "settings-format-12", w.lang.tr("format_12"), w.hour12, func() { w.setHour12(true) })
		})
		ui.Row(c).Width(292).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_always_on_top")).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			pinLabelKey := "settings_always_on_top_off"
			if w.pinned {
				pinLabelKey = "settings_always_on_top_on"
			}
			settingsSwitch(c, "settings-pin", w.lang.tr(pinLabelKey), w.pinned, func() { w.setPinned(!w.pinned) })
		})
		ui.Column(c).Width(292).Gap(3).Children(func() {
			ui.Row(c).Width(292).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, w.lang.tr("settings_start_at_login")).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
				loginLabelKey := "settings_start_at_login_off"
				if w.startAtLogin {
					loginLabelKey = "settings_start_at_login_on"
				}
				settingsSwitch(c, "settings-start-at-login", w.lang.tr(loginLabelKey), w.startAtLogin, func() {
					w.setStartAtLogin(!w.startAtLogin)
				})
			})
			if w.loginErr {
				ui.Text(c, w.lang.tr("settings_login_failed")).FontSize(10).TextColor(pinActiveColor)
			}
		})
	})
}

func (w *widget) settingsUpdatesSection(c *ui.Context) {
	settingsSection(c, w.lang.tr("settings_updates"), func() {
		ui.Row(c).Width(292).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.trf("settings_version_fmt", currentAppVersion())).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			status := w.lang.tr("settings_update_uptodate")
			statusColor := idleLabelColor
			if w.updateAvailable != "" {
				status = w.lang.trf("settings_update_available_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			}
			ui.Text(c, status).FontSize(10).FontWeight(600).TextColor(statusColor).SingleLine()
		})
		ui.Row(c).Gap(6).Children(func() {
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
	b := ui.ButtonBase(c.Key(key)).Height(24).Padding(0, 10).Radius(999)
	hovered := b.Hovered()
	bg := ui.Transparent
	fg := idleLabelColor
	if selected {
		bg = uiTextColor
		fg = ui.Hex("#0a0a0a")
	} else if hovered {
		bg = controlHoverBg
		if b.Pressed() {
			bg = controlPressBg
		}
	}
	b.Background(bg)
	b.Children(func() {
		centeredUI(c, label, 11, 600, fg)
	})
	b.OnClick(onClick)
}

func settingsSwitch(c *ui.Context, key, label string, on bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Width(38).Height(20).Radius(999)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		track := ui.RGBA(255, 255, 255, 0.22)
		if on {
			track = uiTextColor
		} else if b.Hovered() {
			track = ui.RGBA(255, 255, 255, 0.30)
		}
		p.Fill(r, track, r.H/2)
		kx := r.X + 10
		knobColor := uiTextColor
		if on {
			kx = r.X + r.W - 10
			knobColor = ui.Hex("#0a0a0a")
		}
		var knob ui.Path
		knob.Circle(kx, r.Y+r.H/2, 7)
		p.FillPath(&knob, knobColor)
	})
	b.OnClick(onClick)
}

func settingsButton(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(30).Padding(0, 12).Radius(8)
	hovered := b.Hovered()
	bg := ui.Transparent
	fg := uiTextColor
	border := pillBorder
	if primary {
		bg, fg, border = uiTextColor, ui.Hex("#0a0a0a"), uiTextColor
	} else if hovered {
		bg = controlHoverBg
		if b.Pressed() {
			bg = controlPressBg
		}
	}
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	b.OnClick(onClick)
}
