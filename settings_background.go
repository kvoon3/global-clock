package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	backgroundTileH          = 84
	backgroundLiveTileH      = 104
	backgroundTileGap        = 10
	backgroundTileRadius     = 11
	backgroundRevealFeather  = 22
	backgroundOnlineGridRows = 4
	backgroundOnlineGridCols = 3
	backgroundOnlineGridH    = backgroundOnlineGridRows*backgroundTileH + (backgroundOnlineGridRows-1)*backgroundTileGap
	backgroundOnlineStatusH  = 18
	backgroundPagerW         = 104
	backgroundPagerH         = 34
)

var (
	backgroundDimOverlay = ui.RGBA(0, 0, 0, 0.58)
	backgroundHoverLight = ui.RGBA(255, 255, 255, 0.06)
	backgroundRevealDim  = ui.RGBA(18, 20, 24, 0.72)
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
	if !faceSupportsBackground(w.face) {
		return
	}
	w.startGalleryCatalog(false)
	w.settingsBackgroundSection(c, cardW)
	w.settingsDynamicSection(c, cardW)
	w.settingsOnlineSection(c, cardW)
	w.settingsCacheSection(c, cardW)
}

func (w *widget) settingsBackgroundSection(c *ui.Context, cardW float32) {
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	settingsSection(c, w.lang.tr("settings_background"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.tr("settings_face_background_hint")).FontSize(11.5).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, w.lang.tr("settings_background_mode")).Width(60).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-bg-mode-single", w.lang.tr("settings_background_mode_single"), !rotating, func() { w.setRotationMode(false) })
			settingsChoice(c, "settings-bg-mode-rotate", w.lang.tr("settings_background_mode_rotate"), rotating, func() { w.setRotationMode(true) })
		})
		statusSpec := w.activeWallpaperSpec(w.wallpaperNow())
		statusColor := uiTextColor
		if statusSpec == "" {
			statusColor = idleLabelColor
		}
		ui.Text(c, w.backgroundStatusLabel()).Width(innerW).FontSize(12).FontWeight(600).TextColor(statusColor).SingleLine()
		if rotating {
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, w.lang.tr("settings_background_interval")).Width(60).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
				for _, min := range rotationIntervalOptions {
					minutes := min
					settingsChoice(c, fmt.Sprintf("settings-bg-interval-%d", minutes), w.lang.tr(intervalLabelKey(minutes)), w.wallpaper.IntervalMinutes == minutes, func() { w.setRotationInterval(minutes) })
				}
			})
		}
		if w.backgroundErr {
			ui.Text(c, w.lang.tr("settings_background_error")).FontSize(11).TextColor(pinActiveColor).SingleLine()
		}
		tileCount := len(builtinBackgrounds)
		if !rotating {
			tileCount++
		}
		ui.Column(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
			for i := 0; i < tileCount; i += 3 {
				ui.Row(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
					for j := i; j < i+3; j++ {
						if j >= tileCount {
							ui.Box(c).Grow(1).Height(backgroundTileH)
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
		ui.Row(c).Width(innerW).Gap(8).Children(func() {
			settingsButton(c, "settings-bg-choose", w.lang.tr("btn_choose_image"), false, w.chooseBackground)
		})
	})
}

func intervalLabelKey(minutes int) string {
	return fmt.Sprintf("wallpaper_interval_%d", minutes)
}

func (w *widget) settingsNoneTile(c *ui.Context) {
	label := w.lang.tr("settings_background_none_item")
	w.settingsTileButton(c, "settings-bg-none", label, backgroundTileH, w.wallpaper.Spec == "", func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ui.RGBA(255, 255, 255, 0.06), backgroundTileRadius)
		cx, cy := r.X+r.W/2, r.Y+31
		drawPhotoGlyph(p, cx, cy, idleLabelColor)
		p.StrokePolyline([][2]float32{{cx - 18, cy + 13}, {cx + 18, cy - 13}}, 2.2, uiTextColor)
		span := ui.Span{Text: label, Size: 10, Weight: 600, Color: idleLabelColor}
		tw, _ := p.MeasureText(0, span)
		p.RichText(cx-tw/2, r.Y+r.H-22, 0, span)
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

func drawRoundedBitmap(p *ui.Painter, bmp *ui.Bitmap, r ui.Rect) {
	if bmp == nil {
		return
	}
	p.Clip(r, backgroundTileRadius, func() {
		p.Image(bmp, r, ui.Cover)
	})
}

func drawGalleryPlaceholder(p *ui.Painter, r ui.Rect) {
	p.Fill(r, ui.RGBA(255, 255, 255, 0.07), backgroundTileRadius)
	drawPhotoGlyph(p, r.X+r.W/2, r.Y+r.H/2, idleLabelColor.Alpha(0.5))
}

func drawLoadingTile(p *ui.Painter, r ui.Rect, now time.Time) {
	period := gallerySweepPeriod.Milliseconds()
	phase := float32(now.UnixMilli()%period) / float32(period)
	if phase < 0 {
		phase++
	}
	p.Clip(r, backgroundTileRadius, func() {
		p.Fill(r, ui.RGBA(255, 255, 255, 0.07), 0)
		drawPhotoGlyph(p, r.X+r.W/2, r.Y+r.H/2, idleLabelColor.Alpha(0.42))
		top := r.Y + r.H - phase*2*r.H
		p.FillGradient(ui.Rect{X: r.X, Y: top, W: r.W, H: 2 * r.H}, ui.LinearGradient{
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 255, 255, 0), At: 0},
				{Color: ui.RGBA(255, 255, 255, 0.17), At: 0.5},
				{Color: ui.RGBA(255, 255, 255, 0), At: 1},
			},
			Angle: 180,
		}, 0)
	})
}

func drawOnlineThumb(p *ui.Painter, r ui.Rect, bmp *ui.Bitmap, progress float32) {
	if bmp == nil {
		drawGalleryPlaceholder(p, r)
		return
	}
	if progress >= 1 {
		drawRoundedBitmap(p, bmp, r)
		return
	}
	if progress < 0 {
		progress = 0
	}
	p.Clip(r, backgroundTileRadius, func() {
		p.Image(bmp, r, ui.Cover)
		p.Fill(r, backgroundRevealDim, 0)
		top := r.Y + r.H*(1-progress)
		height := r.Y + r.H - top
		p.Clip(ui.Rect{X: r.X, Y: top, W: r.W, H: height}, 0, func() {
			p.Image(bmp, r, ui.Cover)
			feather := min(height, float32(backgroundRevealFeather))
			if feather > 0 {
				p.FillGradient(ui.Rect{X: r.X, Y: top, W: r.W, H: feather}, ui.LinearGradient{
					From:  backgroundRevealDim,
					To:    backgroundRevealDim.Alpha(0),
					Angle: 180,
				}, 0)
			}
		})
	})
}

func drawTileCheckBadge(p *ui.Painter, r ui.Rect) {
	cx := r.X + r.W - 15
	cy := r.Y + r.H - 15
	p.Fill(ui.Rect{X: cx - 9, Y: cy - 9, W: 18, H: 18}, ui.RGBA(0, 0, 0, 0.72), 9)
	p.StrokePolyline([][2]float32{
		{cx - 4, cy + 0.5}, {cx - 1, cy + 3.5}, {cx + 4.5, cy - 3},
	}, 2, uiTextColor)
}

func (w *widget) settingsBackgroundPreset(c *ui.Context, preset builtinBackground) {
	spec := builtinBackgroundPrefix + preset.ID
	label := w.lang.tr(preset.NameKey)
	w.settingsWallpaperTile(c, "settings-bg-preset-"+preset.ID, label, spec, backgroundTileH, func(p *ui.Painter, r ui.Rect) {
		drawRoundedBitmap(p, preset.Bitmap, r)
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
		ui.Column(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
			for i := 0; i < len(tiles); i += 2 {
				ui.Row(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
					for j := i; j < i+2 && j < len(tiles); j++ {
						tile := tiles[j]
						keyID := strings.TrimPrefix(strings.TrimPrefix(tile.spec, liveWallpaperPrefix), "set:")
						w.settingsWallpaperTile(c, "settings-bg-dynamic-"+keyID, tile.label, tile.spec, backgroundLiveTileH, tile.draw)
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
		ui.Text(c, w.lang.tr("settings_background_online_hint")).FontSize(11.5).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		statusText, statusColor := w.onlineStatus(snap)
		ui.Row(c).Key("settings-bg-online-status").Width(innerW).Height(backgroundOnlineStatusH).AlignItems(ui.Center).Children(func() {
			if statusText != "" {
				ui.Text(c, statusText).FontSize(11.5).FontWeight(600).TextColor(statusColor).SingleLine()
			}
		})
		w.settingsOnlineGrid(c, innerW, snap)
		w.settingsOnlinePager(c, innerW, snap)
		ui.Text(c, w.lang.tr("settings_background_online_source")).FontSize(10).TextColor(idleLabelColor.Alpha(0.5)).SingleLine()
	})
}

func (w *widget) onlineStatus(snap gallerySnapshot) (string, ui.Color) {
	switch {
	case snap.downloading != "":
		return w.lang.tr("settings_background_online_downloading"), uiTextColor
	case snap.state == galleryLoading || snap.state == galleryIdle:
		return w.lang.tr("settings_background_online_loading"), idleLabelColor
	case snap.downloadErr:
		return w.lang.tr("settings_background_online_download_error"), pinActiveColor
	case snap.state == galleryLoaded && snap.atEnd:
		return w.lang.tr("settings_background_online_empty"), idleLabelColor
	}
	return "", idleLabelColor
}

func (w *widget) settingsOnlineGrid(c *ui.Context, innerW float32, snap gallerySnapshot) {
	ui.Column(c).Key("settings-bg-online-grid").Width(innerW).Height(backgroundOnlineGridH).Gap(backgroundTileGap).Children(func() {
		switch snap.state {
		case galleryFailed:
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, w.lang.tr("settings_background_online_error")).FontSize(12).FontWeight(600).TextColor(pinActiveColor).SingleLine()
				settingsButton(c, "settings-bg-online-retry", w.lang.tr("settings_background_online_retry"), false, w.retryGallery)
			})
		case galleryLoaded:
			if len(snap.photos) == 0 {
				w.settingsOnlineSkeleton(c, innerW, true)
				return
			}
			for row := 0; row < backgroundOnlineGridRows; row++ {
				ui.Row(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
					for col := 0; col < backgroundOnlineGridCols; col++ {
						i := row*backgroundOnlineGridCols + col
						if i < len(snap.photos) {
							w.settingsOnlineTile(c, snap, snap.photos[i])
							continue
						}
						ui.Box(c).Grow(1).Height(backgroundTileH)
					}
				})
			}
		default:
			w.settingsOnlineSkeleton(c, innerW, false)
		}
	})
}

func (w *widget) settingsOnlineSkeleton(c *ui.Context, innerW float32, static bool) {
	for row := 0; row < backgroundOnlineGridRows; row++ {
		ui.Row(c).Width(innerW).Gap(backgroundTileGap).Children(func() {
			for col := 0; col < backgroundOnlineGridCols; col++ {
				ui.Box(c).Grow(1).Height(backgroundTileH).Draw(func(p *ui.Painter, r ui.Rect) {
					if static || p.Preferences().ReduceMotion {
						drawGalleryPlaceholder(p, r)
						return
					}
					drawLoadingTile(p, r, p.Now())
					p.AnimationFrame()
				})
			}
		})
	}
}

func (w *widget) settingsOnlinePager(c *ui.Context, innerW float32, snap gallerySnapshot) {
	page := snap.page
	if page < 1 {
		page = onlineGalleryStartPage
	}
	loading := snap.state == galleryLoading
	prevEnabled := !loading && page > 1
	nextEnabled := !loading && snap.state == galleryLoaded && !snap.atEnd
	prevLabel := w.lang.tr("settings_background_online_prev")
	nextLabel := w.lang.tr("settings_background_online_next")
	ui.Row(c).Key("settings-bg-online-pager").Width(innerW).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		settingsPagerButton(c, "settings-bg-online-prev", prevLabel, "‹ "+prevLabel, prevEnabled, w.galleryPrevPage)
		ui.Text(c, w.lang.trf("settings_background_online_page_fmt", page)).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
		settingsPagerButton(c, "settings-bg-online-next", nextLabel, nextLabel+" ›", nextEnabled, w.galleryNextPage)
	})
}

func settingsPagerButton(c *ui.Context, key, label, visual string, enabled bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Width(backgroundPagerW).Height(backgroundPagerH).Radius(backgroundPagerH / 2).Disabled(!enabled).DimDisabled(false)
	hovered := b.Hovered() && enabled
	pressed := b.Pressed() && enabled
	targetBg := ui.Transparent
	targetFg := uiTextColor
	border := pillBorder
	if !enabled {
		targetFg = ui.RGBA(255, 255, 255, 0.32)
		border = ui.RGBA(255, 255, 255, 0.07)
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, visual, 12, 600, fg)
	})
	if enabled {
		b.OnClick(onClick)
	}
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
	g := w.gallery
	w.settingsTileButton(c, "settings-bg-online-"+id, label, backgroundTileH, selected, func(p *ui.Painter, r ui.Rect) {
		reduceMotion := p.Preferences().ReduceMotion
		if thumb != nil {
			progress := float32(1)
			if g != nil && !reduceMotion {
				progress = g.revealProgress(id, p.Now())
			}
			drawOnlineThumb(p, r, thumb, progress)
			if progress < 1 {
				p.AnimationFrame()
			}
		} else if g != nil && g.thumbInFlight(id) && !reduceMotion {
			drawLoadingTile(p, r, p.Now())
			p.AnimationFrame()
		} else {
			drawGalleryPlaceholder(p, r)
		}
		if downloading {
			p.Fill(r, ui.RGBA(0, 0, 0, 0.55), backgroundTileRadius)
		}
	}, func() { w.selectOnlinePhoto(id) })
	w.requestGalleryThumb(id)
}

func drawPoster(p *ui.Painter, r ui.Rect, bitmap *ui.Bitmap) {
	drawRoundedBitmap(p, bitmap, r)
}

func drawDayCyclePoster(p *ui.Painter, r ui.Rect) {
	hours := [4]float32{0, 6, 12, 18}
	p.Clip(r, backgroundTileRadius, func() {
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
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	b := ui.ButtonBase(c.Key(key)).Label(label).Grow(1).Height(height).Radius(backgroundTileRadius)
	hovered := b.Hovered()
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		draw(p, r)
		if rotating {
			if !selected {
				p.Fill(r, backgroundDimOverlay, backgroundTileRadius)
			}
			if hovered {
				p.Fill(r, backgroundHoverLight, backgroundTileRadius)
			}
			if selected {
				drawTileCheckBadge(p, r)
			}
			return
		}
		if selected {
			p.Stroke(r, uiTextColor, backgroundTileRadius, 2)
		} else if hovered {
			p.Stroke(r, ui.RGBA(255, 255, 255, 0.35), backgroundTileRadius, 1.5)
		}
	})
	b.OnClick(onClick)
}

func (w *widget) settingsCacheSection(c *ui.Context, cardW float32) {
	g := w.gallery
	if g == nil {
		return
	}
	cached := g.cachedOnlineIDs()
	keep := w.inUseOnlineIDs()
	kept := 0
	for _, id := range cached {
		if keep[id] {
			kept++
		}
	}
	notice := g.snapshot().cacheNotice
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
		}
		if notice == 1 {
			ui.Text(c, w.lang.tr("settings_background_cache_cleared_one")).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
		} else if notice >= 0 {
			ui.Text(c, w.lang.trf("settings_background_cache_cleared_fmt", notice)).FontSize(11.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
		}
		ui.Row(c).Width(innerW).Gap(10).Children(func() {
			settingsActionButton(c, "settings-bg-cache-view", w.lang.tr("settings_background_cache_view"), settingsButtonH, true, w.openCacheGallery)
			settingsActionButton(c, "settings-bg-cache-clear", w.lang.tr("settings_background_cache_clear"), settingsButtonH, len(cached) > 0, w.clearGalleryCache)
		})
	})
}

func settingsActionButton(c *ui.Context, key, label string, height float32, enabled bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(height).Padding(0, 16).Radius(10).Disabled(!enabled).DimDisabled(false)
	hovered := b.Hovered() && enabled
	targetBg := ui.Transparent
	targetFg := uiTextColor
	border := pillBorder
	if !enabled {
		targetFg = ui.RGBA(255, 255, 255, 0.32)
		border = ui.RGBA(255, 255, 255, 0.07)
	} else if hovered {
		targetBg = controlHoverBg
		if b.Pressed() {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	if enabled {
		b.OnClick(onClick)
	}
}
