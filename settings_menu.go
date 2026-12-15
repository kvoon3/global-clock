package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func currentAppVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return appVersion
}

func (s *settingsWindow) view(c *ui.Context) {
	settingsNormalizeTab(s.w)
	c.Root().Background(ui.Transparent)
	root := ui.Column(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(settingsPad).Gap(settingsRootGap)
	if s.full {
		root.Radius(0)
	} else {
		root.Radius(18)
	}
	root.Children(func() {
		s.header(c)
		contentW := float32(settingsContentW)
		body := ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Gap(settingsBodyGap)
		if s.full {
			if winW, _ := c.Size(); winW > 0 {
				contentW = min(float32(560), max(float32(320), winW-2*settingsPad-settingsSidebarW-settingsBodyGap))
			}
			body.Justify(ui.Center)
		}
		body.Children(func() {
			s.sidebar(c)
			s.contentBox(c, contentW)
		})
	})
	entered := ui.Local(root, "entered", func() bool { return false })
	pose := ui.Pose{}
	if !*entered {
		pose = ui.Pose{Y: 10, Scale: 0.97, Fade: 1}
		if s.closing {
			pose = ui.Pose{Y: 8, Scale: 0.97, Fade: 1}
		}
		*entered = true
		c.Invalidate()
	} else if s.closing {
		pose = ui.Pose{Y: 8, Scale: 0.97, Fade: 1}
	}
	root.AnimatePose(pose, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
}

func (s *settingsWindow) header(c *ui.Context) {
	w := s.w
	ui.Row(c).FillWidth().Height(settingsHeaderH).AlignItems(ui.Center).Gap(8).DragWindow().Children(func() {
		ui.Text(c, w.lang.tr("settings_title")).FontSize(16).FontWeight(700).TextColor(uiTextColor).SingleLine()
		ui.Box(c).Grow(1)
		s.windowButton(c, "settings-win-minimize", w.lang.tr("window_minimize"), false, s.minimize, func(p *ui.Painter, cx, cy float32, col ui.Color) {
			p.Line(cx-5, cy, cx+5, cy, 1.6, col)
		})
		fullLabel := w.lang.tr("window_fullscreen")
		if s.full {
			fullLabel = w.lang.tr("window_restore")
		}
		s.windowButton(c, "settings-win-fullscreen", fullLabel, false, s.toggleFull, func(p *ui.Painter, cx, cy float32, col ui.Color) {
			drawWindowFullIcon(p, cx, cy, col, s.full)
		})
		s.windowButton(c, "settings-win-close", w.lang.tr("close"), true, s.close, func(p *ui.Painter, cx, cy float32, col ui.Color) {
			d := float32(4.5)
			p.StrokePolyline([][2]float32{{cx - d, cy - d}, {cx + d, cy + d}}, 1.6, col)
			p.StrokePolyline([][2]float32{{cx + d, cy - d}, {cx - d, cy + d}}, 1.6, col)
		})
	})
}

func (s *settingsWindow) windowButton(c *ui.Context, key, label string, closeBtn bool, onClick func(), draw func(p *ui.Painter, cx, cy float32, col ui.Color)) {
	b := ui.ButtonBase(c.Key(key)).Width(28).Height(28).Radius(8).Label(label)
	hovered := b.Hovered()
	pressed := b.Pressed()
	bg := ui.Transparent
	fg := iconColor
	if hovered {
		fg = iconHoverColor
		if closeBtn {
			bg = closeHoverBg
			fg = closeHoverColor
		} else {
			bg = controlHoverBg
			if pressed {
				bg = controlPressBg
			}
		}
	}
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut}
	b.Background(b.AnimateColor("bg", bg, anim))
	fg = b.AnimateColor("fg", fg, anim)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		draw(p, r.X+r.W/2, r.Y+r.H/2, fg)
	})
	b.OnClick(onClick)
}

func drawWindowFullIcon(p *ui.Painter, cx, cy float32, col ui.Color, restore bool) {
	const outer = float32(4.5)
	const inner = float32(1.5)
	var brackets [][][2]float32
	if restore {
		brackets = [][][2]float32{
			{{cx - outer, cy - inner}, {cx - inner, cy - inner}, {cx - inner, cy - outer}},
			{{cx + inner, cy - outer}, {cx + inner, cy - inner}, {cx + outer, cy - inner}},
			{{cx + outer, cy + inner}, {cx + inner, cy + inner}, {cx + inner, cy + outer}},
			{{cx - inner, cy + outer}, {cx - inner, cy + inner}, {cx - outer, cy + inner}},
		}
	} else {
		brackets = [][][2]float32{
			{{cx - outer, cy - inner}, {cx - outer, cy - outer}, {cx - inner, cy - outer}},
			{{cx + inner, cy - outer}, {cx + outer, cy - outer}, {cx + outer, cy - inner}},
			{{cx + outer, cy + inner}, {cx + outer, cy + outer}, {cx + inner, cy + outer}},
			{{cx - inner, cy + outer}, {cx - outer, cy + outer}, {cx - outer, cy + inner}},
		}
	}
	for _, pts := range brackets {
		p.StrokePolyline(pts, 1.5, col)
	}
}

func (s *settingsWindow) sidebar(c *ui.Context) {
	w := s.w
	tabs := settingsVisibleTabs(w)
	topCount := len(tabs) - 1
	block := ui.Column(c).Width(settingsSidebarW).Radius(12).Background(ui.RGBA(255, 255, 255, 0.06)).Padding(settingsSidebarPad).Gap(settingsSidebarGap)
	slot := float32(0)
	for i, id := range tabs {
		if id == w.settingsTab {
			slot = float32(i)
			break
		}
	}
	pos := block.AnimateWith("settings-tab-capsule", slot, settingsTabSlide, ui.EaseOut)
	block.Draw(func(p *ui.Painter, r ui.Rect) {
		y := settingsCapsuleY(r, pos, topCount)
		bar := ui.Rect{X: r.X + settingsSidebarPad, Y: y, W: r.W - 2*settingsSidebarPad, H: settingsTabItemH}
		p.Fill(bar, uiTextColor, settingsTabItemH/2)
	})
	block.Children(func() {
		for _, id := range tabs[:topCount] {
			s.sidebarTabItem(c, id)
		}
		ui.Box(c).Grow(1)
		s.sidebarTabItem(c, tabs[topCount])
	})
}

func settingsCapsuleY(r ui.Rect, slot float32, topCount int) float32 {
	top := r.Y + settingsSidebarPad
	if slot <= float32(topCount-1) {
		return top + slot*(settingsTabItemH+settingsSidebarGap)
	}
	lastTop := top + float32(topCount-1)*(settingsTabItemH+settingsSidebarGap)
	bottom := r.Y + r.H - settingsSidebarPad - settingsTabItemH
	return lastTop + (slot-float32(topCount-1))*(bottom-lastTop)
}

func (s *settingsWindow) sidebarTabItem(c *ui.Context, id int) {
	w := s.w
	label := settingsTabLabel(w, id)
	b := ui.ButtonBase(c.Key(fmt.Sprintf("settings-tab-%d", id))).Width(settingsSidebarW - 2*settingsSidebarPad).Height(settingsTabItemH).Center().Radius(settingsTabItemH / 2).Label(label)
	fg := idleLabelColor
	if id == w.settingsTab {
		fg = ui.Hex("#0a0a0a")
	}
	fg = b.AnimateColor("fg", fg, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	b.Background(ui.Transparent)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	b.OnClick(func() {
		w.settingsTab = id
		w.refreshSettings()
	})
}

func (s *settingsWindow) contentBox(c *ui.Context, contentW float32) {
	w := s.w
	ui.Box(c).Width(contentW).Clip().Children(func() {
		page := ui.Column(c).Key(fmt.Sprintf("settings-page-%d", w.settingsTab)).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		page.Transition(ui.ElementTransition{
			Duration: 200 * time.Millisecond,
			Enter:    &ui.Motion{Opacity: 0, Scale: 0.98, Blur: 4, Y: 6},
			Exit:     &ui.Motion{Opacity: 0, Scale: 1.02, Blur: 4, Y: -6},
		})
		page.Children(func() {
			if w.settingsTab == settingsTabTextColor && w.pickerOpen {
				w.settingsColorPickerPanel(c, contentW)
				return
			}
			ui.Scroll(c).Fill().Gap(10).Children(func() {
				switch w.settingsTab {
				case settingsTabClock:
					w.settingsClockSection(c, contentW)
				case settingsTabHandwriting:
					w.settingsHandwritingSection(c, contentW)
				case settingsTabTextColor:
					w.settingsTextColorSection(c, contentW)
				case settingsTabBackground:
					w.settingsBackgroundPage(c, contentW)
				case settingsTabAbout:
					w.settingsAboutPage(c, contentW)
				default:
					w.settingsGeneralPage(c, contentW)
				}
			})
		})
	})
}

func (w *widget) settingsGeneralPage(c *ui.Context, cardW float32) {
	w.settingsAppearanceSection(c, cardW)
}

func (w *widget) settingsAboutPage(c *ui.Context, cardW float32) {
	w.settingsUpdatesSection(c, cardW)
}

func settingsSection(c *ui.Context, title string, cardW float32, children func(innerW float32)) {
	innerW := cardW - 28
	ui.Column(c).Width(cardW).Background(ui.RGBA(255, 255, 255, 0.06)).Radius(10).Padding(10, 14).Gap(5).Children(func() {
		ui.Text(c, title).FontSize(10).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).SingleLine()
		children(innerW)
	})
}

func (w *widget) settingsAppearanceSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_appearance"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_theme")).Width(58).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-theme-system", w.lang.tr("theme_system"), w.theme == "", func() { w.setThemePreference("") })
			settingsChoice(c, "settings-theme-light", w.lang.tr("theme_light"), w.theme == "light", func() { w.setThemePreference("light") })
			settingsChoice(c, "settings-theme-dark", w.lang.tr("theme_dark"), w.theme == "dark", func() { w.setThemePreference("dark") })
		})
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_language")).Width(58).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoice(c, "settings-lang-system", w.lang.tr("lang_system"), w.langPref == "", func() { w.setLanguagePref("") })
			settingsChoice(c, "settings-lang-english", w.lang.tr("lang_english"), w.langPref == "en", func() { w.setLanguagePref("en") })
			settingsChoice(c, "settings-lang-chinese", w.lang.tr("lang_chinese"), w.langPref == "zh-Hans", func() { w.setLanguagePref("zh-Hans") })
		})
	})
}

func (w *widget) settingsHandwritingSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_handwriting"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.tr("settings_font_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		ui.Column(c).Width(innerW).Gap(6).Children(func() {
			for i := 0; i < len(handFontOptions); i += 2 {
				ui.Row(c).Width(innerW).Gap(6).Children(func() {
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
	targetBg := ui.Transparent
	targetBorder := ui.RGBA(255, 255, 255, 0.10)
	if selected {
		targetBg = controlHoverBg
		targetBorder = uiTextColor.Alpha(0.7)
	} else if b.Hovered() {
		targetBg = controlHoverBg
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	b.Background(bg).Border(1, border)
	b.Children(func() {
		ui.Column(c).Center().Gap(0).Children(func() {
			centeredUI(c, "12:34", 15, 600, uiTextColor).Font(opt.Family)
			centeredUI(c, displayName, 9, 600, idleLabelColor.Alpha(0.65))
		})
	})
	b.OnClick(func() { w.setHandFont(opt.ID) })
}

func (w *widget) settingsTextColorSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_text_color"), cardW, func(innerW float32) {
		selected := scriptColorOptionKey(w.scriptColor)
		ui.Row(c).Width(innerW).Justify(ui.Center).Gap(2).Children(func() {
			for _, opt := range scriptColorOptions {
				w.settingsColorDot(c, opt, selected == opt.Key)
			}
		})
	})
}

func (w *widget) settingsColorDot(c *ui.Context, opt scriptColorOption, selected bool) {
	label := w.lang.tr(opt.LabelKey)
	b := ui.ButtonBase(c.Key("script-color-" + opt.Key)).Width(26).Height(30).Radius(999).Label(label)
	hovered := b.Hovered()
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		drawScriptColorDot(p, opt, r.X+r.W/2, r.Y+r.H/2, 8.5, selected, hovered)
	})
	b.OnClick(func() {
		if opt.Custom {
			w.openColorPicker()
			return
		}
		w.setScriptColor(opt.Hex)
	})
}

func darkPickerTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = ui.Transparent
	t.Surface = ui.RGBA(255, 255, 255, 0.10)
	t.SurfaceHover = ui.RGBA(255, 255, 255, 0.16)
	t.SurfacePressed = ui.RGBA(255, 255, 255, 0.22)
	t.Border = ui.RGBA(255, 255, 255, 0.16)
	t.Text = uiTextColor
	t.TextMuted = idleLabelColor
	t.Accent = uiTextColor
	t.AccentText = ui.Hex("#0a0a0a")
	t.Focus = ui.RGBA(255, 255, 255, 0.5)
	return &t
}

func (w *widget) wallpaperName(spec string) string {
	if spec == "" {
		return w.lang.tr("settings_background_none")
	}
	if b, ok := builtinBackgroundFromSpec(spec); ok {
		return w.lang.tr(b.NameKey)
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
	w.settingsBackgroundSection(c, cardW)
	w.settingsDynamicSection(c, cardW)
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
		ui.Column(c).Width(innerW).Gap(8).Children(func() {
			for i := 0; i < len(builtinBackgrounds); i += 3 {
				ui.Row(c).Width(innerW).Gap(8).Children(func() {
					for j := i; j < i+3; j++ {
						if j >= len(builtinBackgrounds) {
							ui.Box(c).Grow(1).Height(64)
							continue
						}
						w.settingsBackgroundPreset(c, builtinBackgrounds[j])
					}
				})
			}
		})
		ui.Row(c).Width(innerW).Gap(6).Children(func() {
			settingsButton(c, "settings-bg-choose", w.lang.tr("btn_choose_image"), false, w.chooseBackground)
			if !rotating && w.wallpaper.Spec != "" {
				settingsButton(c, "settings-bg-remove", w.lang.tr("btn_remove_image"), false, w.clearBackground)
			}
		})
	})
}

func intervalLabelKey(minutes int) string {
	return fmt.Sprintf("wallpaper_interval_%d", minutes)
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
	b := ui.ButtonBase(c.Key(key)).Label(label).Grow(1).Height(height).Radius(8)
	rotating := w.wallpaper.Mode == wallpaperModeRotation
	selected := w.wallpaper.Spec == spec
	if rotating {
		selected = wallpaperInRotationPool(w.wallpaper, spec)
	}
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
	b.OnClick(func() {
		if rotating {
			w.toggleRotationItem(spec)
			return
		}
		w.setWallpaperSpec(spec)
	})
}

func (w *widget) settingsColorPickerPanel(c *ui.Context, contentW float32) {
	panel := ui.Column(c).Fill().Width(contentW).Gap(8)
	panel.Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(8).Children(func() {
			backLabel := w.lang.tr("color_back")
			back := ui.ButtonBase(c.Key("settings-color-back")).Height(24).Padding(0, 8).Radius(6).Label(backLabel)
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
			back.OnClick(func() { w.closeColorPicker() })
			ui.Text(c, w.lang.tr("settings_text_color")).FontSize(15).FontWeight(700).TextColor(uiTextColor).SingleLine()
			ui.Box(c).Grow(1)
			ui.Text(c, formatScriptColor(w.pickerColor)).FontSize(11).FontWeight(600).TextColor(idleLabelColor).SingleLine()
		})
		ui.Column(c).Width(contentW).Height(84).Center().Background(ui.RGBA(255, 255, 255, 0.06)).Radius(10).Children(func() {
			centeredUI(c, "12:34", 46, 600, w.pickerColor).Font(w.handFontFamily())
		})
		ui.Scroll(c).Grow(1).Width(contentW).Children(func() {
			ui.Row(c).Width(contentW).Justify(ui.Center).Children(func() {
				ui.Themed(c, darkPickerTheme()).Background(ui.Transparent).Children(func() {
					picker := ui.ColorPicker(c.Key("script-color-picker"), &w.pickerColor)
					if picker.Changed() {
						w.setScriptColor(formatScriptColor(w.pickerColor))
					}
				})
			})
		})
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(8).Children(func() {
			eyedropLabel := w.lang.tr("color_eyedrop")
			eb := ui.ButtonBase(c.Key("settings-color-eyedrop")).Height(30).Padding(0, 12).Radius(8).Label(eyedropLabel).Disabled(!screenColorSupported).DimDisabled(false)
			ebBg := uiTextColor
			ebFg := ui.Hex("#0a0a0a")
			if !screenColorSupported {
				ebBg = ui.RGBA(255, 255, 255, 0.22)
				ebFg = ui.RGBA(255, 255, 255, 0.5)
			}
			eb.Background(ebBg)
			eb.Children(func() {
				centeredUI(c, eyedropLabel, 12, 600, ebFg)
			})
			eb.OnClick(func() { w.startEyedropper() })
			ui.Box(c).Grow(1)
			doneLabel := w.lang.tr("color_done")
			done := ui.ButtonBase(c.Key("settings-color-done")).Height(30).Padding(0, 12).Radius(8).Label(doneLabel)
			doneBg := ui.Transparent
			if done.Hovered() {
				doneBg = controlHoverBg
				if done.Pressed() {
					doneBg = controlPressBg
				}
			}
			done.Background(doneBg).Border(1, pillBorder)
			done.Children(func() {
				centeredUI(c, doneLabel, 12, 600, uiTextColor)
			})
			done.OnClick(func() { w.closeColorPicker() })
		})
	})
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

func (w *widget) settingsUpdatesSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_updates"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.trf("settings_version_fmt", currentAppVersion())).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			status := w.lang.tr("settings_update_uptodate")
			statusColor := idleLabelColor
			if w.updateAvailable != "" {
				status = w.lang.trf("settings_update_available_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			}
			ui.Text(c, status).FontSize(10).FontWeight(600).TextColor(statusColor).SingleLine()
		})
		ui.Text(c, w.lang.tr("settings_update_auto")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		ui.Row(c).Width(innerW).Gap(6).Children(func() {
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
	targetBg := ui.Transparent
	targetFg := idleLabelColor
	if selected {
		targetBg = uiTextColor
		targetFg = ui.Hex("#0a0a0a")
	} else if hovered {
		targetBg = controlHoverBg
		if b.Pressed() {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(bg)
	b.Children(func() {
		centeredUI(c, label, 11, 600, fg)
	})
	b.OnClick(onClick)
}

func settingsSwitch(c *ui.Context, key, label string, on bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Width(38).Height(20).Radius(999)
	hovered := b.Hovered()
	target := float32(0)
	if on {
		target = 1
	}
	k := b.Animate("knob", target, 170*time.Millisecond)
	offTrack := ui.RGBA(255, 255, 255, 0.22)
	if hovered {
		offTrack = ui.RGBA(255, 255, 255, 0.30)
	}
	track := offTrack.Mix(uiTextColor, k)
	knobColor := uiTextColor.Mix(ui.Hex("#0a0a0a"), k)
	knobOffset := k
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, track, r.H/2)
		kx := r.X + 10 + (r.W-20)*knobOffset
		var knob ui.Path
		knob.Circle(kx, r.Y+r.H/2, 7)
		p.FillPath(&knob, knobColor)
	})
	b.OnClick(onClick)
}

func settingsButton(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(30).Padding(0, 12).Radius(8)
	hovered := b.Hovered()
	targetBg := ui.Transparent
	targetFg := uiTextColor
	border := pillBorder
	if primary {
		targetBg, targetFg, border = uiTextColor, ui.Hex("#0a0a0a"), uiTextColor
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
	b.OnClick(onClick)
}
