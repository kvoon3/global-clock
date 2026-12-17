package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	cacheGalleryGap         = 12
	cacheGalleryPad         = 8
	cacheGalleryMinCardW    = 136
	cacheGalleryImageAspect = 1.5
	cacheGalleryCardGap     = 6
	cacheGalleryActionH     = 28
	cacheGalleryNoticeH     = 16
)

func (w *widget) settingsCacheSection(c *ui.Context, cardW float32) {
	g := w.gallery
	if g == nil {
		return
	}
	cached := g.cachedPhotos()
	keep := w.inUseOnlineIDs()
	snap := g.snapshot()
	kept := 0
	for _, entry := range cached {
		if keep[entry.ID] {
			kept++
		}
	}
	settingsSection(c, w.lang.tr("settings_background_cache"), cardW, func(innerW float32) {
		if len(cached) == 0 {
			ui.Text(c, w.lang.tr("settings_background_cache_none")).FontSize(12).FontWeight(600).TextColor(idleLabelColor).SingleLine()
		} else if len(cached) == 1 {
			ui.Text(c, w.lang.tr("settings_background_cache_count_one")).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
		} else {
			ui.Text(c, w.lang.trf("settings_background_cache_count_fmt", len(cached))).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
		}
		if kept > 0 {
			ui.Text(c, w.lang.trf("settings_background_cache_inuse_fmt", kept)).FontSize(11.5).TextColor(idleLabelColor).SingleLine()
			ui.Text(c, w.lang.tr("settings_background_cache_keep_hint")).FontSize(11.5).TextColor(idleLabelColor).SingleLine()
		}
		ui.Row(c).Key("settings-cache-notice").Width(innerW).Height(cacheGalleryNoticeH).AlignItems(ui.Center).Children(func() {
			if snap.removedID != "" {
				ui.Text(c, w.lang.trf("settings_background_cache_removed_fmt", snap.removedID)).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
				return
			}
			if snap.cacheNotice == 1 {
				ui.Text(c, w.lang.tr("settings_background_cache_cleared_one")).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			} else if snap.cacheNotice >= 0 {
				ui.Text(c, w.lang.trf("settings_background_cache_cleared_fmt", snap.cacheNotice)).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			}
		})
		ui.Row(c).Width(innerW).Gap(10).Children(func() {
			settingsActionButton(c, "settings-bg-cache-clear", w.lang.tr("settings_background_cache_clear"), settingsButtonH, len(cached) > 0, w.clearGalleryCache)
		})
	})
	if len(cached) == 0 {
		return
	}
	cols := responsiveGridCols(cardW, cacheGalleryGap, cacheGalleryMinCardW)
	cellW, _ := responsiveGridTile(cardW, cacheGalleryGap, cols, 1)
	innerW := cellW - 2*cacheGalleryPad
	imageH := innerW / cacheGalleryImageAspect
	if imageH < 1 {
		imageH = 1
	}
	cardH := 2*cacheGalleryPad + imageH + cacheGalleryCardGap + cacheGalleryActionH
	ui.Column(c).Width(cardW).Gap(cacheGalleryGap).Children(func() {
		for i := 0; i < len(cached); i += cols {
			ui.Row(c).Width(cardW).Gap(cacheGalleryGap).AlignItems(ui.Start).Children(func() {
				for j := i; j < i+cols; j++ {
					if j >= len(cached) {
						ui.Box(c).Width(cellW).Height(cardH)
						continue
					}
					w.settingsCacheCard(c, g, cached[j], cellW, imageH, cardH, keep[cached[j].ID])
				}
			})
		}
	})
}

func (w *widget) settingsCacheCard(c *ui.Context, g *onlineGallery, entry cachedOnlinePhoto, cellW, imageH, cardH float32, inUse bool) {
	innerW := cellW - 2*cacheGalleryPad
	photoLabel := w.lang.trf("settings_background_cache_photo_fmt", entry.ID)
	thumb := g.cacheThumb(entry.ID)
	ui.Column(c).Key("settings-cache-card-" + entry.ID).Width(cellW).Height(cardH).Background(ui.RGBA(255, 255, 255, 0.055)).Radius(radiusCard).Padding(cacheGalleryPad).Gap(cacheGalleryCardGap).Children(func() {
		ui.Box(c).Key("settings-cache-image-" + entry.ID).Label(photoLabel).Width(innerW).Height(imageH).Draw(func(p *ui.Painter, r ui.Rect) {
			if thumb != nil {
				drawRoundedBitmap(p, thumb, r)
				return
			}
			drawGalleryPlaceholder(p, r)
		})
		if inUse {
			ui.Row(c).Width(innerW).Height(cacheGalleryActionH).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Row(c).Height(22).Padding(0, 10).AlignItems(ui.Center).Radius(radiusPill).Background(ui.RGBA(255, 255, 255, 0.14)).Children(func() {
					ui.Text(c, w.lang.tr("settings_background_cache_inuse")).FontSize(10.5).FontWeight(700).TextColor(uiTextColor).SingleLine()
				})
			})
			return
		}
		deleteLabel := w.lang.trf("settings_background_cache_delete_fmt", entry.ID)
		btn := ui.ButtonBase(c.Key("settings-cache-delete-" + entry.ID)).Label(deleteLabel).Width(innerW).Height(cacheGalleryActionH).Radius(radiusButton)
		hovered := btn.Hovered()
		pressed := btn.Pressed()
		targetBg := ui.RGBA(255, 255, 255, 0.07)
		ink := idleLabelColor
		if hovered {
			targetBg = controlHoverBg
			ink = uiTextColor
			if pressed {
				targetBg = controlPressBg
			}
		}
		btn.Background(btn.AnimateColor("bg", targetBg, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}))
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			drawTrashIcon(p, r.X+r.W/2, r.Y+r.H/2, ink)
		})
		btn.OnClick(func() { w.deleteCachedPhoto(entry.ID) })
	})
}

func drawTrashIcon(p *ui.Painter, cx, cy float32, ink ui.Color) {
	p.StrokePolyline([][2]float32{{cx - 6, cy - 5}, {cx + 6, cy - 5}}, 1.6, ink)
	p.StrokePolyline([][2]float32{{cx - 2.5, cy - 5}, {cx - 2, cy - 7.5}, {cx + 2, cy - 7.5}, {cx + 2.5, cy - 5}}, 1.6, ink)
	p.StrokePolyline([][2]float32{{cx - 4.5, cy - 5}, {cx - 3.8, cy + 6}, {cx + 3.8, cy + 6}, {cx + 4.5, cy - 5}}, 1.6, ink)
	p.StrokePolyline([][2]float32{{cx - 1, cy - 2.5}, {cx - 1, cy + 3}}, 1.4, ink)
	p.StrokePolyline([][2]float32{{cx + 1, cy - 2.5}, {cx + 1, cy + 3}}, 1.4, ink)
}
