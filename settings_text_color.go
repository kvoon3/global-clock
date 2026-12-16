package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	settingsGradientTileH = 64
	settingsGradientSwH   = 28
	settingsGlassTileH    = 76
	settingsGlassSwH      = 38
	settingsInkTileR      = 10
	settingsInkGap        = 10
	settingsColorDotCols  = 7
	settingsColorDotGap   = 8
	settingsColorDotH     = 54
	settingsColorDotR     = 13
	settingsColorCellR    = 12
	settingsPickerGap     = 14
	settingsPickerBtnH    = 38
	settingsPickerPreH    = 112
)

func (w *widget) settingsTextColorSection(c *ui.Context, cardW float32) {
	kind := scriptInkKind(w.scriptColor)
	settingsSection(c, w.lang.tr("settings_text_color"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(settingsInkGap).Children(func() {
			ui.Text(c, w.lang.tr("settings_text_style")).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
			for _, k := range []string{scriptInkKindSolid, scriptInkKindGradient, scriptInkKindGlass} {
				kindID := k
				settingsChoice(c, "settings-ink-kind-"+kindID, w.lang.tr(scriptInkKindLabelKey(kindID)), kind == kindID, func() { w.setInkKind(kindID) })
			}
		})
		switch kind {
		case scriptInkKindGradient:
			w.settingsGradientGrid(c, innerW)
			ui.Text(c, w.lang.tr("ink_gradient_hint")).FontSize(11).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		case scriptInkKindGlass:
			w.settingsGlassRow(c, innerW)
			ui.Text(c, w.lang.tr("ink_glass_hint")).FontSize(11).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		default:
			w.settingsSolidPalette(c, innerW)
		}
	})
}

func (w *widget) setInkKind(kind string) {
	if scriptInkKind(w.scriptColor) == kind {
		return
	}
	w.pickerOpen = false
	w.setScriptColor(defaultScriptInkSpec(kind))
}

func (w *widget) settingsGradientGrid(c *ui.Context, innerW float32) {
	presets := scriptInkPresetsFor(scriptInkKindGradient)
	const cols = 4
	gap := float32(settingsInkGap)
	tileW := (innerW - float32(cols-1)*gap) / cols
	for i := 0; i < len(presets); i += cols {
		ui.Row(c).Width(innerW).Gap(gap).Children(func() {
			for j := i; j < i+cols; j++ {
				if j >= len(presets) {
					ui.Box(c).Width(tileW).Height(settingsGradientTileH)
					continue
				}
				w.settingsGradientTile(c, presets[j], tileW)
			}
		})
	}
}

func (w *widget) settingsGradientTile(c *ui.Context, preset scriptInkPreset, tileW float32) {
	label := w.lang.tr(preset.LabelKey)
	selected := w.scriptColor == preset.Kind+":"+preset.ID
	b := ui.ButtonBase(c.Key("settings-ink-gradient-" + preset.ID)).Label(label).Width(tileW).Height(settingsGradientTileH).Radius(settingsInkTileR)
	hovered := b.Hovered()
	pressed := b.Pressed()
	anim, targetBg, targetBorder := settingsInkTileColors(selected, hovered, pressed)
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := float32(settingsInkTileR)
		p.Fill(r, bg, radius)
		sw := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: settingsGradientSwH}
		p.FillGradient(sw, ui.LinearGradient{Angle: preset.Angle, Stops: preset.Stops}, 7)
		drawCenteredSpan(p, r.X+r.W/2, r.Y+float32(50), ui.Span{Text: label, Size: 11, Weight: 600, Color: uiTextColor})
		if selected {
			p.Stroke(r, border, radius, settingsCardBorderWidth)
		}
	})
	b.OnClick(func() { w.setScriptColor(preset.Kind + ":" + preset.ID) })
}

func settingsInkTileColors(selected, hovered, pressed bool) (ui.Animation, ui.Color, ui.Color) {
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	targetBg := ui.RGBA(255, 255, 255, 0.05)
	targetBorder := ui.Transparent
	if selected {
		targetBg = ui.RGBA(255, 255, 255, 0.14)
		targetBorder = uiTextColor
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	return anim, targetBg, targetBorder
}

func (w *widget) settingsGlassRow(c *ui.Context, innerW float32) {
	presets := scriptInkPresetsFor(scriptInkKindGlass)
	gap := float32(settingsInkGap)
	tileW := (innerW - float32(len(presets)-1)*gap) / float32(len(presets))
	ui.Row(c).Width(innerW).Gap(gap).Children(func() {
		for _, preset := range presets {
			w.settingsGlassTile(c, preset, tileW)
		}
	})
}

func (w *widget) settingsGlassTile(c *ui.Context, preset scriptInkPreset, tileW float32) {
	label := w.lang.tr(preset.LabelKey)
	selected := w.scriptColor == preset.Kind+":"+preset.ID
	b := ui.ButtonBase(c.Key("settings-ink-glass-" + preset.ID)).Label(label).Width(tileW).Height(settingsGlassTileH).Radius(settingsInkTileR)
	hovered := b.Hovered()
	pressed := b.Pressed()
	anim, targetBg, targetBorder := settingsInkTileColors(selected, hovered, pressed)
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := float32(settingsInkTileR)
		p.Fill(r, bg, radius)
		pv := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: settingsGlassSwH}
		drawGlassSwatch(p, pv, preset)
		drawCenteredSpan(p, r.X+r.W/2, r.Y+float32(60), ui.Span{Text: label, Size: 11, Weight: 600, Color: uiTextColor})
		if selected {
			p.Stroke(r, border, radius, settingsCardBorderWidth)
		}
	})
	b.OnClick(func() { w.setScriptColor(preset.Kind + ":" + preset.ID) })
}

func drawGlassSwatch(p *ui.Painter, r ui.Rect, preset scriptInkPreset) {
	p.FillGradient(r, ui.LinearGradient{Angle: 115, Stops: []ui.GradientStop{
		{Color: ui.Hex("#1d2b64"), At: 0},
		{Color: ui.Hex("#0f8aa6"), At: 0.5},
		{Color: ui.Hex("#f8cdda"), At: 1},
	}}, 7)
	var sun ui.Path
	sun.Circle(r.X+r.W*0.26, r.Y+r.H*0.42, r.H*0.25)
	p.FillPath(&sun, ui.RGBA(255, 214, 120, 0.88))
	pane := ui.Rect{X: r.X + r.W/2 - 26, Y: r.Y + 4, W: 52, H: r.H - 8}
	switch preset.ID {
	case "frosted":
		p.Fill(pane, ui.RGBA(248, 250, 252, 0.46), 6)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.68), 6, 1)
	case "prism":
		p.Fill(pane, ui.RGBA(255, 255, 255, 0.14), 6)
		p.FillGradient(pane, ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{
			{Color: ui.RGBA(255, 90, 180, 0.42), At: 0},
			{Color: ui.RGBA(255, 220, 90, 0.30), At: 0.35},
			{Color: ui.RGBA(90, 220, 255, 0.36), At: 0.65},
			{Color: ui.RGBA(150, 110, 255, 0.44), At: 1},
		}}, 6)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.78), 6, 1)
	default:
		p.Fill(pane, ui.RGBA(255, 255, 255, 0.16), 6)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.92), 6, 1.1)
		p.Line(pane.X+7, pane.Y+5, pane.X+pane.W-7, pane.Y+pane.H-5, 0.8, ui.RGBA(255, 255, 255, 0.35))
	}
	span := ui.Span{Text: "Aa", Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: 16, Weight: 700, Color: ui.RGBA(255, 255, 255, 0.94)}
	drawCenteredSpan(p, pane.X+pane.W/2, pane.Y+pane.H/2, span)
}

func (w *widget) settingsSolidPalette(c *ui.Context, innerW float32) {
	selected := scriptColorOptionKey(w.scriptColor)
	gap := float32(settingsColorDotGap)
	cellW := (innerW - float32(settingsColorDotCols-1)*gap) / settingsColorDotCols
	for i := 0; i < len(scriptColorOptions); i += settingsColorDotCols {
		ui.Row(c).Width(innerW).Gap(gap).Children(func() {
			for j := i; j < i+settingsColorDotCols; j++ {
				if j >= len(scriptColorOptions) {
					ui.Box(c).Width(cellW).Height(settingsColorDotH)
					continue
				}
				opt := scriptColorOptions[j]
				w.settingsColorDot(c, opt, selected == opt.Key, cellW)
			}
		})
	}
}

func (w *widget) settingsColorDot(c *ui.Context, opt scriptColorOption, selected bool, cellW float32) {
	label := w.lang.tr(opt.LabelKey)
	b := ui.ButtonBase(c.Key("script-color-" + opt.Key)).Label(label).Width(cellW).Height(settingsColorDotH).Radius(settingsColorCellR)
	hovered := b.Hovered()
	pressed := b.Pressed()
	targetBg := ui.Transparent
	if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, bg, settingsColorCellR)
		drawScriptColorDot(p, opt, r.X+r.W/2, r.Y+r.H/2, settingsColorDotR, selected, hovered)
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

func (w *widget) settingsColorPickerPanel(c *ui.Context, contentW float32) {
	_, winH := c.Size()
	if winH <= 0 {
		winH = settingsWindowH
	}
	_, previewHCard := facePreviewSizeFor(c, contentW)
	subH := winH - 2*settingsPad - settingsHeaderH - settingsRootGap - settingsFooterH - previewHCard - 2*settingsFaceBodyGap - settingsFaceSubtabsH
	previewH := min(float32(settingsPickerPreH), max(float32(48), subH*0.32))
	pickerKey := "face-picker"
	pickerState := w.settingsScroll(pickerKey)
	ui.Column(c).Fill().Width(contentW).Gap(10).Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(10).Children(func() {
			backLabel := w.lang.tr("color_back")
			back := ui.ButtonBase(c.Key("settings-color-back")).Height(34).Padding(0, 12).Radius(9).Label(backLabel)
			backBg := ui.RGBA(255, 255, 255, 0.08)
			if back.Hovered() {
				backBg = controlHoverBg
				if back.Pressed() {
					backBg = controlPressBg
				}
			}
			back.Background(backBg)
			back.Children(func() {
				centeredUI(c, "‹ "+backLabel, 12, 600, uiTextColor)
			})
			back.OnClick(func() { w.closeColorPicker() })
			ui.Text(c, w.lang.tr("settings_text_color")).FontSize(17).FontWeight(700).TextColor(uiTextColor).SingleLine()
			ui.Box(c).Grow(1)
			ui.Text(c, formatScriptColor(w.pickerColor)).FontSize(12).FontWeight(600).TextColor(idleLabelColor).SingleLine()
		})
		previewBg := ui.Hex("#e9e4da")
		if facePreviewInkLuminance(w.pickerColor) >= 0.45 {
			previewBg = ui.Hex("#1e2027")
		}
		ui.Column(c).Width(contentW).Height(previewH).Center().Background(previewBg).Radius(14).Children(func() {
			centeredUI(c, "12:34", min(54, previewH*0.5), 600, w.pickerColor).Font(w.handFontFamily())
		})
		scroll := ui.Scroll(c).Key("settings-scroll-face-picker").Grow(1).FillWidth().TrackScroll(pickerState)
		if s := w.settingsWin; s != nil {
			scroll = scroll.HandleInput(s.smoothScrollInput(pickerKey, pickerState))
		}
		scroll.Children(func() {
			ui.Row(c).Width(contentW).Justify(ui.Center).Children(func() {
				ui.Themed(c, darkPickerTheme()).Background(ui.Transparent).Children(func() {
					picker := ui.ColorPicker(c.Key("script-color-picker"), &w.pickerColor)
					if picker.Changed() {
						w.setScriptColor(formatScriptColor(w.pickerColor))
					}
				})
			})
		})
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(settingsInkGap).Children(func() {
			eyedropLabel := w.lang.tr("color_eyedrop")
			eb := ui.ButtonBase(c.Key("settings-color-eyedrop")).Height(settingsPickerBtnH).Padding(0, 16).Radius(settingsInkTileR).Label(eyedropLabel).Disabled(!screenColorSupported).DimDisabled(false)
			ebBg := uiTextColor
			ebFg := ui.Hex("#0a0a0a")
			if !screenColorSupported {
				ebBg = ui.RGBA(255, 255, 255, 0.22)
				ebFg = ui.RGBA(255, 255, 255, 0.5)
			}
			eb.Background(ebBg)
			eb.Children(func() {
				centeredUI(c, eyedropLabel, 12.5, 600, ebFg)
			})
			eb.OnClick(func() { w.startEyedropper() })
			ui.Box(c).Grow(1)
			doneLabel := w.lang.tr("color_done")
			done := ui.ButtonBase(c.Key("settings-color-done")).Height(settingsPickerBtnH).Padding(0, 16).Radius(settingsInkTileR).Label(doneLabel)
			doneBg := ui.Transparent
			if done.Hovered() {
				doneBg = controlHoverBg
				if done.Pressed() {
					doneBg = controlPressBg
				}
			}
			done.Background(doneBg).Border(1, pillBorder)
			done.Children(func() {
				centeredUI(c, doneLabel, 12.5, 600, uiTextColor)
			})
			done.OnClick(func() { w.closeColorPicker() })
		})
	})
}
