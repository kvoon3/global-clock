package main

import (
	"github.com/egoist/mygo/ui"
)

func (w *widget) settingsClockSection(c *ui.Context, cardW float32) {
	w.settingsZoneSection(c, cardW)
	w.settingsTimeFormatSection(c, cardW)
	w.settingsWeatherSection(c, cardW)
	w.settingsWindowSection(c, cardW)
}

func (w *widget) settingsZoneSection(c *ui.Context, cardW float32) {
	zone := w.place()
	local := scriptTimeText(w.wallpaperNow().In(zone.Zone), w.hour12, w.lang)
	settingsSection(c, w.lang.tr("settings_time_zone"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.placeLabel(zone.ID)).Width(innerW).FontSize(15).FontWeight(700).TextColor(uiTextColor).SingleLine()
		ui.Text(c, w.lang.trf("settings_time_zone_now_fmt", local)).FontSize(11).FontWeight(600).TextColor(idleLabelColor).SingleLine()
		ui.Text(c, w.lang.tr("settings_time_zone_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		ui.Row(c).Width(innerW).Gap(8).Children(func() {
			settingsButton(c, "settings-change-zone", w.lang.tr("btn_change_zone"), false, func() {
				w.zonePickerOpen = true
				w.refreshSettings()
			})
		})
	})
}

func (w *widget) settingsTimeFormatSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_time_format"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(10).Children(func() {
			settingsChoice(c, "settings-format-24", w.lang.tr("format_24"), !w.hour12, func() { w.setHour12(false) })
			settingsChoice(c, "settings-format-12", w.lang.tr("format_12"), w.hour12, func() { w.setHour12(true) })
		})
	})
}

func (w *widget) settingsWeatherSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_weather"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(10).Children(func() {
			settingsChoice(c, "settings-temp-c", w.lang.tr("unit_celsius"), w.tempUnit != "F", func() { w.setTempUnitF(false) })
			settingsChoice(c, "settings-temp-f", w.lang.tr("unit_fahrenheit"), w.tempUnit == "F", func() { w.setTempUnitF(true) })
		})
		ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_reduce_motion")).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			motionLabelKey := "settings_reduce_motion_off"
			if w.reduceMotion {
				motionLabelKey = "settings_reduce_motion_on"
			}
			settingsSwitch(c, "settings-reduce-motion", w.lang.tr(motionLabelKey), w.reduceMotion, func() { w.setReduceMotion(!w.reduceMotion) })
		})
	})
}

func (w *widget) settingsWindowSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_window"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.tr("settings_always_on_top")).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			pinLabelKey := "settings_always_on_top_off"
			if w.pinned {
				pinLabelKey = "settings_always_on_top_on"
			}
			settingsSwitch(c, "settings-pin", w.lang.tr(pinLabelKey), w.pinned, func() { w.setPinned(!w.pinned) })
		})
		ui.Column(c).Width(innerW).Gap(3).Children(func() {
			ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, w.lang.tr("settings_start_at_login")).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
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
