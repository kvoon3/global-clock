package main

import (
	"github.com/egoist/mygo/ui"
)

func (w *widget) settingsCacheGalleryPage(c *ui.Context, contentW float32) {
	ui.Column(c).Width(contentW).Children(func() {
		ui.Text(c, w.lang.tr("settings_background_cache_gallery")).FontSize(16).FontWeight(700).TextColor(uiTextColor)
	})
}
