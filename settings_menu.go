package main

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed resources/github.svg
var githubIconSVG []byte

var githubIcon, _ = ui.ParseSVG(githubIconSVG)

func currentAppVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return appVersion
}

func (s *settingsWindow) view(c *ui.Context) {
	s.beginDraft()
	settingsNormalizeTab(s.w)
	c.Root().Background(ui.Transparent)
	root := ui.Column(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(0, settingsPad, settingsPad, settingsPad).Gap(settingsRootGap)
	if s.full {
		root.Radius(0)
	} else {
		root.Radius(radiusWindow)
	}
	root.Children(func() {
		s.header(c)
		winW, _ := c.Size()
		if winW <= 0 {
			winW = settingsWindowW
		}
		contentW := max(float32(240), winW-2*settingsPad-settingsSidebarW-settingsBodyGap)
		body := ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Gap(settingsBodyGap)
		body.Children(func() {
			s.sidebar(c)
			ui.Column(c).Width(contentW).Children(func() {
				s.contentBox(c, contentW)
				s.footer(c, contentW)
			})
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
	ui.Row(c).FillWidth().Height(settingsPad + settingsHeaderH).PaddingTop(settingsPad).AlignItems(ui.Center).Gap(8).DragWindow().Children(func() {
		ui.Text(c, w.lang.tr("settings_title")).FontSize(18).FontWeight(700).TextColor(uiTextColor).SingleLine()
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
	b := ui.ButtonBase(c.Key(key)).Width(30).Height(30).Radius(radiusButton).Label(label)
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
	block := ui.Column(c).Width(settingsSidebarW).Radius(radiusOverlay).Background(ui.RGBA(255, 255, 255, 0.055)).Padding(settingsSidebarPad).Gap(settingsSidebarGap)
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
	b := ui.ButtonBase(c.Key(fmt.Sprintf("settings-tab-%d", id))).Width(settingsSidebarW - 2*settingsSidebarPad).Height(settingsTabItemH).Radius(radiusPill).Label(label)
	fg := idleLabelColor
	if id == w.settingsTab {
		fg = ui.Hex("#0a0a0a")
	}
	fg = b.AnimateColor("fg", fg, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	b.Background(ui.Transparent)
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Padding(0, settingsTabTextPad).Children(func() {
			centeredUI(c, label, 12.5, 600, fg)
		})
	})
	b.OnClick(func() {
		if id == settingsTabAbout && w.settingsTab != settingsTabAbout {
			if g := w.gallery; g != nil {
				g.resetCacheRemovedNotice()
				g.resetCacheNotice()
			}
		}
		w.settingsTab = id
		w.refreshSettings()
	})
}

func (s *settingsWindow) contentBox(c *ui.Context, contentW float32) {
	w := s.w
	ui.Box(c).FillWidth().Grow(1).Clip().Children(func() {
		page := ui.Column(c).Key(fmt.Sprintf("settings-page-%d", w.settingsTab)).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		page.Transition(ui.ElementTransition{
			Duration: 200 * time.Millisecond,
			Enter:    &ui.Motion{Opacity: 0, Scale: 0.98, Blur: 4, Y: 6},
			Exit:     &ui.Motion{Opacity: 0, Scale: 1.02, Blur: 4, Y: -6},
		})
		page.Children(func() {
			if w.settingsTab == settingsTabClock && w.zonePickerOpen {
				w.settingsTimezonePanel(c, contentW)
				return
			}
			if w.settingsTab == settingsTabFace {
				if w.previousPreviewOpen {
					s.settingsPreviousPage(c, contentW)
					return
				}
				w.settingsFacePage(c, contentW)
				return
			}
			key := fmt.Sprintf("page-%d", w.settingsTab)
			s.settingsScrollView(c, key, settingsPageGap, func() {
				switch w.settingsTab {
				case settingsTabClock:
					w.settingsClockSection(c, contentW)
				case settingsTabAbout:
					w.settingsAboutPage(c, contentW)
				default:
					w.settingsGeneralPage(c, contentW)
				}
			})
		})
	})
}

func (s *settingsWindow) footer(c *ui.Context, contentW float32) {
	w := s.w
	dirty := s.hasUnsavedChanges()
	canPrevious := dirty || (s.base != nil && s.base.previousLook != nil)
	ui.Row(c).Width(contentW).Height(settingsFooterH).AlignItems(ui.Center).Gap(10).Children(func() {
		if dirty {
			ui.Text(c, w.lang.tr("settings_unsaved_preview")).FontSize(11).FontWeight(600).TextColor(idleLabelColor.Alpha(0.75)).SingleLine().Grow(1)
		} else {
			ui.Box(c).Grow(1)
		}
		s.footerPreviousControl(c, canPrevious)
		settingsFooterButton(c, "settings-save", w.lang.tr("btn_save"), true, dirty, s.saveDraft)
	})
}

func settingsFooterButton(c *ui.Context, key, label string, primary, enabled bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(settingsButtonH).Padding(0, 18).Radius(radiusButton).Label(label).Disabled(!enabled).DimDisabled(false)
	hovered := b.Hovered() && enabled
	pressed := b.Pressed() && enabled
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	targetBg := ui.Transparent
	targetFg := uiTextColor
	borderColor := pillBorder
	switch {
	case primary:
		targetBg = uiTextColor
		targetFg = ui.Hex("#0a0a0a")
		borderColor = uiTextColor
		if !enabled {
			targetBg = ui.RGBA(255, 255, 255, 0.14)
			targetFg = ui.RGBA(255, 255, 255, 0.42)
			borderColor = ui.RGBA(255, 255, 255, 0.08)
		}
	case !enabled:
		targetFg = ui.RGBA(255, 255, 255, 0.38)
		borderColor = ui.RGBA(255, 255, 255, 0.07)
	case hovered:
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	bg := b.AnimateColor("bg", targetBg, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	bc := b.AnimateColor("border", borderColor, anim)
	b.Background(bg).Border(1, bc)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	if enabled {
		b.OnClick(onClick)
	}
}

func (w *widget) settingsGeneralPage(c *ui.Context, cardW float32) {
	w.settingsAppearanceSection(c, cardW)
}

func (w *widget) settingsAboutPage(c *ui.Context, cardW float32) {
	w.settingsUpdatesSection(c, cardW)
	w.settingsCacheSection(c, cardW)
}

func settingsSection(c *ui.Context, title string, cardW float32, children func(innerW float32)) {
	innerW := cardW - 2*settingsSectionPadH
	ui.Column(c).Width(cardW).Background(ui.RGBA(255, 255, 255, 0.055)).Radius(radiusCard).Padding(settingsSectionPadV, settingsSectionPadH).Gap(settingsSectionGap).Children(func() {
		ui.Text(c, title).FontSize(11).FontWeight(700).TextColor(idleLabelColor.Alpha(0.62)).SingleLine()
		children(innerW)
	})
}

func (w *widget) settingsAppearanceSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_appearance"), cardW, func(innerW float32) {
		labelW, gap, pad := float32(84), float32(10), float32(14)
		if innerW < 370 {
			labelW, gap, pad = 64, 4, 9
		}
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(gap).Children(func() {
			ui.Text(c, w.lang.tr("settings_theme")).Width(labelW).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoicePadded(c, "settings-theme-system", w.lang.tr("theme_system"), w.theme == "", pad, func() { w.setThemePreference("") })
			settingsChoicePadded(c, "settings-theme-light", w.lang.tr("theme_light"), w.theme == "light", pad, func() { w.setThemePreference("light") })
			settingsChoicePadded(c, "settings-theme-dark", w.lang.tr("theme_dark"), w.theme == "dark", pad, func() { w.setThemePreference("dark") })
		})
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(gap).Children(func() {
			ui.Text(c, w.lang.tr("settings_language")).Width(labelW).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			settingsChoicePadded(c, "settings-lang-system", w.lang.tr("lang_system"), w.langPref == "", pad, func() { w.setLanguagePref("") })
			settingsChoicePadded(c, "settings-lang-english", w.lang.tr("lang_english"), w.langPref == "en", pad, func() { w.setLanguagePref("en") })
			settingsChoicePadded(c, "settings-lang-chinese", w.lang.tr("lang_chinese"), w.langPref == "zh-Hans", pad, func() { w.setLanguagePref("zh-Hans") })
		})
	})
}

func (w *widget) settingsUpdatesSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_updates"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, w.lang.trf("settings_version_fmt", currentAppVersion())).FontSize(12.5).FontWeight(600).TextColor(uiTextColor).SingleLine()
			status := w.lang.tr("settings_update_uptodate")
			statusColor := idleLabelColor
			switch {
			case w.updateInstalled:
				status = w.lang.trf("settings_update_installed_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			case w.updateInstalling:
				status = w.lang.trf("settings_update_downloading_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			case w.updateAvailable != "":
				status = w.lang.trf("settings_update_available_fmt", w.updateAvailable)
				statusColor = pinActiveColor
			}
			ui.Text(c, status).FontSize(11).FontWeight(600).TextColor(statusColor).SingleLine()
		})
		ui.Text(c, w.lang.tr("settings_update_auto")).FontSize(11).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		ui.Row(c).Width(innerW).Gap(10).Children(func() {
			switch {
			case w.updateInstalled:
				settingsButton(c, "settings-restart-update", w.lang.tr("btn_restart"), true, func() {
					if w.restartUpdate != nil {
						w.restartUpdate()
					}
				})
			case w.updateInstalling:
				settingsFooterButton(c, "settings-installing-update", w.lang.tr("update_downloading_heading"), true, false, nil)
			case w.updateAvailable != "":
				settingsButton(c, "settings-install-update", w.lang.tr("btn_install"), true, func() {
					if w.installUpdate != nil {
						w.installUpdate()
					} else if w.checkUpdate != nil {
						w.checkUpdate()
					}
				})
			default:
				settingsButton(c, "settings-check-updates", w.lang.tr("btn_check_updates"), false, func() {
					if w.checkUpdate != nil {
						w.checkUpdate()
					}
				})
			}
			settingsButton(c, "settings-open-releases", w.lang.tr("btn_releases"), false, func() {
				go mygo.Shell.OpenExternal(releasesURL)
			})
			settingsIconButton(c, "settings-open-github", w.lang.tr("btn_github"), githubIcon, func() {
				go mygo.Shell.OpenExternal(repoURL)
			})
		})
		if _, ok := changelogFor(changelogEntries, currentAppVersion()); ok {
			ui.Row(c).Gap(10).Children(func() {
				settingsButton(c, "settings-whatsnew", w.lang.tr("whatsnew_title"), false, func() {
					if w.openWhatsNew != nil {
						w.openWhatsNew()
					}
				})
			})
		}
	})
}

func settingsChoice(c *ui.Context, key, label string, selected bool, onClick func()) {
	settingsChoicePadded(c, key, label, selected, 14, onClick)
}

func settingsChoicePadded(c *ui.Context, key, label string, selected bool, pad float32, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(settingsChoiceH).Padding(0, pad).Radius(radiusPill)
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
		centeredUI(c, label, 12, 600, fg)
	})
	b.OnClick(onClick)
}

func settingsSwitch(c *ui.Context, key, label string, on bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Width(settingsSwitchW).Height(settingsSwitchH).Radius(radiusPill)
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
		kx := r.X + 11.5 + (r.W-23)*knobOffset
		var knob ui.Path
		knob.Circle(kx, r.Y+r.H/2, 8.5)
		p.FillPath(&knob, knobColor)
	})
	b.OnClick(onClick)
}

func settingsButton(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Height(settingsButtonH).Padding(0, 16).Radius(radiusButton)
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

func settingsIconButton(c *ui.Context, key, label string, icon *ui.SVG, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Width(settingsButtonH).Height(settingsButtonH).Radius(radiusButton).Label(label)
	hovered := b.Hovered()
	pressed := b.Pressed()
	bg := ui.Transparent
	fg := iconColor
	if hovered {
		fg = iconHoverColor
		bg = controlHoverBg
		if pressed {
			bg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut}
	b.Background(b.AnimateColor("bg", bg, anim))
	fg = b.AnimateColor("fg", fg, anim)
	b.Border(1, pillBorder)
	b.OnClick(onClick)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		s := float32(18)
		p.Icon(icon, ui.Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}, fg)
	})
}
