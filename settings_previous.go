package main

import (
	"github.com/egoist/mygo/ui"
)

func (s *settingsWindow) footerPreviousControl(c *ui.Context, enabled bool) {
	w := s.w
	settingsFooterButton(c, "settings-previous", w.lang.tr("btn_previous_settings"), false, enabled, s.openPreviousPreview)
}

func (s *settingsWindow) settingsPreviousPage(c *ui.Context, contentW float32) {
	w := s.w
	st := s.scrollState("previous-preview")
	ui.Scroll(c).Key("settings-scroll-previous-preview").Fill().Gap(settingsPageGap).TrackScroll(st).Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(10).Children(func() {
			settingsButton(c, "settings-previous-back", w.lang.tr("color_back"), false, s.closePreviousPreview)
			ui.Text(c, w.lang.tr("settings_previous_title")).FontSize(16).FontWeight(700).TextColor(uiTextColor).SingleLine()
		})
		ui.Text(c, w.lang.tr("settings_previous_hint")).FontSize(12).TextColor(idleLabelColor)
		settingsButton(c, "settings-previous-restore", w.lang.tr("btn_restore_previous"), true, s.restorePreviousPreview)
	})
}
