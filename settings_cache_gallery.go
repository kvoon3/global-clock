package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	cacheGalleryGap     = 12
	cacheGalleryPad     = 8
	cacheGalleryImageH  = 84
	cacheGalleryActionH = 28
	cacheGalleryCardH   = cacheGalleryPad*2 + cacheGalleryImageH + 6 + cacheGalleryActionH
	cacheGalleryCols    = 3
	cacheGalleryBackH   = 28
	cacheGalleryNoticeH = 16
)

func (w *widget) settingsCacheGalleryPage(c *ui.Context, contentW float32) {
	g := w.gallery
	cached := g.cachedPhotos()
	keep := w.inUseOnlineIDs()
	snap := g.snapshot()
	kept := 0
	for _, entry := range cached {
		if keep[entry.ID] {
			kept++
		}
	}
	backLabel := w.lang.tr("color_back")
	ui.Column(c).Fill().Width(contentW).Gap(10).Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(8).Children(func() {
			back := ui.ButtonBase(c.Key("settings-cache-back")).Height(cacheGalleryBackH).Padding(0, 10).Radius(8).Label(backLabel)
			backBg := ui.RGBA(255, 255, 255, 0.08)
			if back.Hovered() {
				backBg = controlHoverBg
				if back.Pressed() {
					backBg = controlPressBg
				}
			}
			back.Background(backBg)
			back.Children(func() {
				centeredUI(c, "‹ "+backLabel, 11, 600, uiTextColor)
			})
			back.OnClick(w.closeCacheGallery)
			ui.Text(c, w.lang.tr("settings_background_cache_gallery")).FontSize(15).FontWeight(700).TextColor(uiTextColor).SingleLine()
		})
		if len(cached) > 0 {
			countLabel := w.lang.trf("settings_background_cache_count_fmt", len(cached))
			if len(cached) == 1 {
				countLabel = w.lang.tr("settings_background_cache_count_one")
			}
			ui.Text(c, countLabel).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
		}
		ui.Row(c).Key("settings-cache-notice").Width(contentW).Height(cacheGalleryNoticeH).AlignItems(ui.Center).Children(func() {
			if snap.removedID != "" {
				ui.Text(c, w.lang.trf("settings_background_cache_removed_fmt", snap.removedID)).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			}
		})
		if kept > 0 {
			ui.Text(c, w.lang.tr("settings_background_cache_keep_hint")).FontSize(11.5).TextColor(idleLabelColor).SingleLine()
		}
		ui.Scroll(c).Key("settings-scroll-cache-gallery").Grow(1).Width(contentW).TrackScroll(w.settingsScroll("cache-gallery")).Children(func() {
			if len(cached) == 0 {
				ui.Text(c, w.lang.tr("settings_background_cache_none")).FontSize(12).FontWeight(600).TextColor(idleLabelColor).SingleLine()
				return
			}
			cellW := (contentW - float32(cacheGalleryCols-1)*cacheGalleryGap) / cacheGalleryCols
			ui.Column(c).Width(contentW).Gap(cacheGalleryGap).Children(func() {
				for i := 0; i < len(cached); i += cacheGalleryCols {
					ui.Row(c).Width(contentW).Gap(cacheGalleryGap).AlignItems(ui.Start).Children(func() {
						for j := i; j < i+cacheGalleryCols; j++ {
							if j >= len(cached) {
								ui.Box(c).Width(cellW)
								continue
							}
							w.settingsCacheCard(c, g, cached[j], cellW, keep[cached[j].ID])
						}
					})
				}
			})
		})
	})
}

func (w *widget) settingsCacheCard(c *ui.Context, g *onlineGallery, entry cachedOnlinePhoto, cellW float32, inUse bool) {
	innerW := cellW - 2*cacheGalleryPad
	photoLabel := w.lang.trf("settings_background_cache_photo_fmt", entry.ID)
	thumb := g.cacheThumb(entry.ID)
	ui.Column(c).Key("settings-cache-card-" + entry.ID).Width(cellW).Height(cacheGalleryCardH).Background(ui.RGBA(255, 255, 255, 0.055)).Radius(12).Padding(cacheGalleryPad).Gap(6).Children(func() {
		ui.Box(c).Key("settings-cache-image-" + entry.ID).Label(photoLabel).Width(innerW).Height(cacheGalleryImageH).Draw(func(p *ui.Painter, r ui.Rect) {
			if thumb != nil {
				drawRoundedBitmap(p, thumb, r)
				return
			}
			drawGalleryPlaceholder(p, r)
		})
		if inUse {
			ui.Row(c).Width(innerW).Height(cacheGalleryActionH).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Row(c).Height(22).Padding(0, 10).AlignItems(ui.Center).Radius(11).Background(ui.RGBA(255, 255, 255, 0.14)).Children(func() {
					ui.Text(c, w.lang.tr("settings_background_cache_inuse")).FontSize(10.5).FontWeight(700).TextColor(uiTextColor).SingleLine()
				})
			})
			return
		}
		deleteLabel := w.lang.trf("settings_background_cache_delete_fmt", entry.ID)
		btn := ui.ButtonBase(c.Key("settings-cache-delete-" + entry.ID)).Label(deleteLabel).Width(innerW).Height(cacheGalleryActionH).Radius(9)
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
