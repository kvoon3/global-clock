package main

import (
	"github.com/egoist/mygo/ui"
)

func (w *widget) settingsTimezonePanel(c *ui.Context, contentW float32) {
	w.settingsClockSection(c, contentW)
}

func (w *widget) settingsClockSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_clock"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_time_format")).Width(72).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-format-24", w.lang.tr("format_24"), !w.hour12, func() { w.setHour12(false) })
			settingsChoice(c, "settings-format-12", w.lang.tr("format_12"), w.hour12, func() { w.setHour12(true) })
		})
		ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_always_on_top")).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			pinLabelKey := "settings_always_on_top_off"
			if w.pinned {
				pinLabelKey = "settings_always_on_top_on"
			}
			settingsSwitch(c, "settings-pin", w.lang.tr(pinLabelKey), w.pinned, func() { w.setPinned(!w.pinned) })
		})
		ui.Column(c).Width(innerW).Gap(3).Children(func() {
			ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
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
