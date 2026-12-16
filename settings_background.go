package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *widget) wallpaperName(spec string) string {
	if spec == "" {
		return w.lang.tr("settings_background_none")
	}
	if b, ok := builtinBackgroundFromSpec(spec); ok {
		return w.lang.tr(b.NameKey)
	}
	if strings.HasPrefix(spec, onlineGalleryPrefix) {
		return w.lang.tr("settings_background_online_name")
	}
	if id, ok := strings.CutPrefix(spec, liveWallpaperPrefix); ok {
		if preset, found := lookupLiveWallpaper(id); found {
			return w.lang.tr(preset.NameKey)
		}
	}
	if isDayCycleSpec(spec) {
		return w.lang.tr("wallpaper_set_daycycle")
	}
	return filepath.Base(spec)
}

func (w *widget) wallpaperNow() time.Time {
	if w.now != nil {
		return w.now(time.Now())
	}
	return time.Now()
}

func (w *widget) backgroundStatusLabel() string {
	cfg := w.wallpaper
	if cfg.Mode == wallpaperModeRotation {
		active := resolveWallpaperSpec(cfg, w.wallpaperNow())
		if active == "" {
			return w.lang.tr("settings_background_none")
		}
		return w.lang.trf("settings_background_rotating_fmt", w.wallpaperName(active))
	}
	return w.wallpaperName(cfg.Spec)
}

func (w *widget) settingsBackgroundPage(c *ui.Context, cardW float32) {
	w.startGalleryCatalog(false)
	w.settingsBackgroundSection(c, cardW)
	w.settingsDynamicSection(c, cardW)
	w.settingsOnlineSection(c, cardW)
}

func (w *widget) settingsBackgroundSection(c *ui.Context, cardW float32) {
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	settingsSection(c, w.lang.tr("settings_background"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_background_mode")).Width(52).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-bg-mode-single", w.lang.tr("settings_background_mode_single"), !rotating, func() { w.setRotationMode(false) })
			settingsChoice(c, "settings-bg-mode-rotate", w.lang.tr("settings_background_mode_rotate"), rotating, func() { w.setRotationMode(true) })
		})
		statusSpec := w.activeWallpaperSpec(w.wallpaperNow())
		statusColor := uiTextColor
		if statusSpec == "" {
			statusColor = idleLabelColor
		}
		ui.Text(c, w.backgroundStatusLabel()).Width(innerW).FontSize(11).FontWeight(600).TextColor(statusColor).SingleLine()
		if rotating {
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, w.lang.tr("settings_background_interval")).Width(52).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
				for _, min := range rotationIntervalOptions {
					minutes := min
					settingsChoice(c, fmt.Sprintf("settings-bg-interval-%d", minutes), w.lang.tr(intervalLabelKey(minutes)), w.wallpaper.IntervalMinutes == minutes, func() { w.setRotationInterval(minutes) })
				}
			})
		}
		if w.backgroundErr {
			ui.Text(c, w.lang.tr("settings_background_error")).FontSize(10).TextColor(pinActiveColor).SingleLine()
		}
		tileCount := len(builtinBackgrounds)
		if !rotating {
			tileCount++
		}
		ui.Column(c).Width(innerW).Gap(8).Children(func() {
			for i := 0; i < tileCount; i += 3 {
				ui.Row(c).Width(innerW).Gap(8).Children(func() {
					for j := i; j < i+3; j++ {
						if j >= tileCount {
							ui.Box(c).Grow(1).Height(64)
							continue
						}
						if !rotating && j == 0 {
							w.settingsNoneTile(c)
							continue
						}
						idx := j
						if !rotating {
							idx--
						}
						w.settingsBackgroundPreset(c, builtinBackgrounds[idx])
					}
				})
			}
		})
		ui.Row(c).Width(innerW).Gap(6).Children(func() {
			settingsButton(c, "settings-bg-choose", w.lang.tr("btn_choose_image"), false, w.chooseBackground)
		})
	})
}

func intervalLabelKey(minutes int) string {
	return fmt.Sprintf("wallpaper_interval_%d", minutes)
}

func (w *widget) settingsNoneTile(c *ui.Context) {
	label := w.lang.tr("settings_background_none_item")
	w.settingsTileButton(c, "settings-bg-none", label, 64, w.wallpaper.Spec == "", func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ui.RGBA(255, 255, 255, 0.06), 8)
		cx, cy := r.X+r.W/2, r.Y+24
		drawPhotoGlyph(p, cx, cy, idleLabelColor)
		p.StrokePolyline([][2]float32{{cx - 18, cy + 13}, {cx + 18, cy - 13}}, 2.2, uiTextColor)
		span := ui.Span{Text: label, Size: 9, Weight: 600, Color: idleLabelColor}
		tw, _ := p.MeasureText(0, span)
		p.RichText(cx-tw/2, r.Y+r.H-17, 0, span)
	}, w.clearBackground)
}

func drawPhotoGlyph(p *ui.Painter, cx, cy float32, ink ui.Color) {
	p.StrokePolyline([][2]float32{
		{cx - 15, cy - 9}, {cx + 15, cy - 9}, {cx + 15, cy + 9}, {cx - 15, cy + 9}, {cx - 15, cy - 9},
	}, 1.5, ink)
	var sun ui.Path
	sun.Circle(cx+8, cy-3, 2)
	p.FillPath(&sun, ink)
	p.StrokePolyline([][2]float32{
		{cx - 11, cy + 5}, {cx - 4, cy - 2}, {cx + 1, cy + 3}, {cx + 5, cy}, {cx + 11, cy + 5},
	}, 1.5, ink)
}

func drawGalleryPlaceholder(p *ui.Painter, r ui.Rect) {
	p.Fill(r, ui.RGBA(255, 255, 255, 0.07), 8)
	drawPhotoGlyph(p, r.X+r.W/2, r.Y+r.H/2, idleLabelColor.Alpha(0.55))
}

func (w *widget) settingsBackgroundPreset(c *ui.Context, preset builtinBackground) {
	spec := builtinBackgroundPrefix + preset.ID
	label := w.lang.tr(preset.NameKey)
	w.settingsWallpaperTile(c, "settings-bg-preset-"+preset.ID, label, spec, 64, func(p *ui.Painter, r ui.Rect) {
		if preset.Bitmap != nil {
			p.Clip(r, 8, func() {
				p.Image(preset.Bitmap, r, ui.Cover)
			})
		}
	})
}

func (w *widget) settingsDynamicSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_dynamic"), cardW, func(innerW float32) {
		tiles := []struct {
			spec  string
			label string
			draw  func(p *ui.Painter, r ui.Rect)
		}{
			{"live:aurora", w.lang.tr("wallpaper_live_aurora"), func(p *ui.Painter, r ui.Rect) { drawPoster(p, r, liveWallpaperPoster("aurora")) }},
			{"live:stars", w.lang.tr("wallpaper_live_stars"), func(p *ui.Painter, r ui.Rect) { drawPoster(p, r, liveWallpaperPoster("stars")) }},
			{"live:water", w.lang.tr("wallpaper_live_water"), func(p *ui.Painter, r ui.Rect) { drawPoster(p, r, liveWallpaperPoster("water")) }},
			{dayCycleSpec, w.lang.tr("wallpaper_set_daycycle"), func(p *ui.Painter, r ui.Rect) { drawDayCyclePoster(p, r) }},
		}
		ui.Column(c).Width(innerW).Gap(8).Children(func() {
			for i := 0; i < len(tiles); i += 2 {
				ui.Row(c).Width(innerW).Gap(8).Children(func() {
					for j := i; j < i+2 && j < len(tiles); j++ {
						tile := tiles[j]
						keyID := strings.TrimPrefix(strings.TrimPrefix(tile.spec, liveWallpaperPrefix), "set:")
						w.settingsWallpaperTile(c, "settings-bg-dynamic-"+keyID, tile.label, tile.spec, settingsLiveTileH, tile.draw)
					}
				})
			}
		})
	})
}

func (w *widget) settingsOnlineSection(c *ui.Context, cardW float32) {
	g := w.gallery
	if g == nil {
		return
	}
	snap := g.snapshot()
	settingsSection(c, w.lang.tr("settings_background_online"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.tr("settings_background_online_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		statusKey := ""
		statusColor := idleLabelColor
		if snap.downloading != "" {
			statusKey = "settings_background_online_downloading"
			statusColor = uiTextColor
		} else if snap.downloadErr {
			statusKey = "settings_background_online_download_error"
			statusColor = pinActiveColor
		}
		ui.Row(c).Width(innerW).Height(14).AlignItems(ui.Center).Children(func() {
			if statusKey != "" {
				ui.Text(c, w.lang.tr(statusKey)).FontSize(10).FontWeight(600).TextColor(statusColor).SingleLine()
			}
		})
		switch snap.state {
		case galleryFailed:
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, w.lang.tr("settings_background_online_error")).FontSize(11).FontWeight(600).TextColor(pinActiveColor).SingleLine()
				settingsButton(c, "settings-bg-online-retry", w.lang.tr("settings_background_online_retry"), false, w.retryGallery)
			})
		case galleryLoaded:
			ui.Column(c).Width(innerW).Gap(8).Children(func() {
				for i := 0; i < len(snap.photos); i += 3 {
					ui.Row(c).Width(innerW).Gap(8).Children(func() {
						for j := i; j < i+3; j++ {
							if j >= len(snap.photos) {
								ui.Box(c).Grow(1).Height(64)
								continue
							}
							w.settingsOnlineTile(c, snap, snap.photos[j])
						}
					})
				}
			})
		default:
			ui.Text(c, w.lang.tr("settings_background_online_loading")).FontSize(11).FontWeight(600).TextColor(idleLabelColor).SingleLine()
			ui.Row(c).Width(innerW).Gap(8).Children(func() {
				for i := 0; i < 3; i++ {
					ui.Box(c).Grow(1).Height(64).Radius(8).Background(ui.RGBA(255, 255, 255, 0.05))
				}
			})
		}
		ui.Text(c, w.lang.tr("settings_background_online_source")).FontSize(9).TextColor(idleLabelColor.Alpha(0.5)).SingleLine()
	})
}

func (w *widget) settingsOnlineTile(c *ui.Context, snap gallerySnapshot, photo onlinePhoto) {
	id := photo.ID
	spec := onlineGalleryPrefix + id
	label := w.lang.trf("settings_background_online_by_fmt", photo.Author)
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	selected := w.wallpaper.Spec == spec
	if rotating {
		selected = wallpaperInRotationPool(w.wallpaper, spec)
	}
	thumb := snap.thumbs[id]
	downloading := snap.downloading == id
	w.settingsTileButton(c, "settings-bg-online-"+id, label, 64, selected, func(p *ui.Painter, r ui.Rect) {
		if thumb != nil {
			p.Clip(r, 8, func() {
				p.Image(thumb, r, ui.Cover)
			})
		} else {
			drawGalleryPlaceholder(p, r)
		}
		if downloading {
			p.Fill(r, ui.RGBA(0, 0, 0, 0.55), 8)
		}
	}, func() { w.selectOnlinePhoto(id) })
	w.requestGalleryThumb(id)
}

func drawPoster(p *ui.Painter, r ui.Rect, bitmap *ui.Bitmap) {
	if bitmap == nil {
		return
	}
	p.Clip(r, 8, func() {
		p.Image(bitmap, r, ui.Cover)
	})
}

func drawDayCyclePoster(p *ui.Painter, r ui.Rect) {
	hours := [4]float32{0, 6, 12, 18}
	p.Clip(r, 8, func() {
		for i, hour := range hours {
			col := float32(i % 2)
			row := float32(i / 2)
			pane := ui.Rect{X: r.X + col*r.W/2, Y: r.Y + row*r.H/2, W: r.W / 2, H: r.H / 2}
			if bm := dayCyclePoster(hour); bm != nil {
				p.Image(bm, pane, ui.Cover)
			}
		}
	})
}

func (w *widget) settingsWallpaperTile(c *ui.Context, key, label, spec string, height float32, draw func(p *ui.Painter, r ui.Rect)) {
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	selected := w.wallpaper.Spec == spec
	if rotating {
		selected = wallpaperInRotationPool(w.wallpaper, spec)
	}
	w.settingsTileButton(c, key, label, height, selected, draw, func() {
		if rotating {
			w.toggleRotationItem(spec)
			return
		}
		w.setWallpaperSpec(spec)
	})
}

func (w *widget) settingsTileButton(c *ui.Context, key, label string, height float32, selected bool, draw func(p *ui.Painter, r ui.Rect), onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Grow(1).Height(height).Radius(8)
	hovered := b.Hovered()
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		draw(p, r)
		if selected {
			p.Stroke(r, uiTextColor, 8, 2)
		} else if hovered {
			p.Stroke(r, ui.RGBA(255, 255, 255, 0.35), 8, 1.5)
		}
	})
	b.OnClick(onClick)
}
