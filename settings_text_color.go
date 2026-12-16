package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *widget) settingsTextColorSection(c *ui.Context, cardW float32) {
	kind := scriptInkKind(w.scriptColor)
	settingsSection(c, w.lang.tr("settings_text_color"), cardW, func(innerW float32) {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, w.lang.tr("settings_text_style")).Width(58).FontSize(11).FontWeight(600).TextColor(uiTextColor).SingleLine()
			for _, k := range []string{scriptInkKindSolid, scriptInkKindGradient, scriptInkKindGlass} {
				w.settingsInkKindChoice(c, k, kind == k)
			}
		})
		switch kind {
		case scriptInkKindGradient:
			w.settingsGradientGrid(c, innerW)
			ui.Text(c, w.lang.tr("ink_gradient_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		case scriptInkKindGlass:
			w.settingsGlassRow(c, innerW)
			ui.Text(c, w.lang.tr("ink_glass_hint")).FontSize(10).TextColor(idleLabelColor.Alpha(0.7)).SingleLine()
		default:
			selected := scriptColorOptionKey(w.scriptColor)
			ui.Row(c).Width(innerW).Justify(ui.Center).Gap(2).Children(func() {
				for _, opt := range scriptColorOptions {
					w.settingsColorDot(c, opt, selected == opt.Key)
				}
			})
		}
	})
}

func (w *widget) settingsInkKindChoice(c *ui.Context, kind string, selected bool) {
	label := w.lang.tr(scriptInkKindLabelKey(kind))
	b := ui.ButtonBase(c.Key("settings-ink-kind-"+kind)).Height(24).Padding(0, 10).Radius(999).Label(label)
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
	b.OnClick(func() {
		if scriptInkKind(w.scriptColor) == kind {
			return
		}
		w.pickerOpen = false
		w.setScriptColor(defaultScriptInkSpec(kind))
	})
}

func (w *widget) settingsGradientGrid(c *ui.Context, innerW float32) {
	presets := scriptInkPresetsFor(scriptInkKindGradient)
	const cols = 4
	for i := 0; i < len(presets); i += cols {
		ui.Row(c).Width(innerW).Gap(6).Children(func() {
			for j := i; j < i+cols; j++ {
				if j >= len(presets) {
					ui.Box(c).Grow(1).Height(50)
					continue
				}
				w.settingsGradientTile(c, presets[j])
			}
		})
	}
}

func (w *widget) settingsGradientTile(c *ui.Context, preset scriptInkPreset) {
	label := w.lang.tr(preset.LabelKey)
	selected := w.scriptColor == preset.Kind+":"+preset.ID
	b := ui.ButtonBase(c.Key("settings-ink-gradient-" + preset.ID)).Label(label).Grow(1).Height(50).Radius(9)
	hovered := b.Hovered()
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := ui.RGBA(255, 255, 255, 0.05)
		if selected {
			bg = ui.RGBA(255, 255, 255, 0.14)
		} else if hovered {
			bg = controlHoverBg
		}
		p.Fill(r, bg, 9)
		sw := ui.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W - 12, H: 22}
		p.FillGradient(sw, ui.LinearGradient{Angle: preset.Angle, Stops: preset.Stops}, 6)
		span := ui.Span{Text: label, Size: 10, Weight: 600, Color: uiTextColor}
		drawCenteredSpan(p, r.X+r.W/2, r.Y+37, span)
		if selected {
			p.Stroke(r, uiTextColor, 9, 1.6)
		}
	})
	b.OnClick(func() { w.setScriptColor(preset.Kind + ":" + preset.ID) })
}

func (w *widget) settingsGlassRow(c *ui.Context, innerW float32) {
	presets := scriptInkPresetsFor(scriptInkKindGlass)
	ui.Row(c).Width(innerW).Gap(6).Children(func() {
		for _, preset := range presets {
			w.settingsGlassTile(c, preset)
		}
	})
}

func (w *widget) settingsGlassTile(c *ui.Context, preset scriptInkPreset) {
	label := w.lang.tr(preset.LabelKey)
	selected := w.scriptColor == preset.Kind+":"+preset.ID
	b := ui.ButtonBase(c.Key("settings-ink-glass-" + preset.ID)).Label(label).Grow(1).Height(62).Radius(9)
	hovered := b.Hovered()
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := ui.RGBA(255, 255, 255, 0.05)
		if selected {
			bg = ui.RGBA(255, 255, 255, 0.14)
		} else if hovered {
			bg = controlHoverBg
		}
		p.Fill(r, bg, 9)
		pv := ui.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W - 12, H: 32}
		drawGlassSwatch(p, pv, preset)
		span := ui.Span{Text: label, Size: 10, Weight: 600, Color: uiTextColor}
		drawCenteredSpan(p, r.X+r.W/2, r.Y+50, span)
		if selected {
			p.Stroke(r, uiTextColor, 9, 1.6)
		}
	})
	b.OnClick(func() { w.setScriptColor(preset.Kind + ":" + preset.ID) })
}

func drawGlassSwatch(p *ui.Painter, r ui.Rect, preset scriptInkPreset) {
	p.FillGradient(r, ui.LinearGradient{Angle: 115, Stops: []ui.GradientStop{
		{Color: ui.Hex("#1d2b64"), At: 0},
		{Color: ui.Hex("#0f8aa6"), At: 0.5},
		{Color: ui.Hex("#f8cdda"), At: 1},
	}}, 6)
	var sun ui.Path
	sun.Circle(r.X+r.W*0.26, r.Y+r.H*0.42, r.H*0.25)
	p.FillPath(&sun, ui.RGBA(255, 214, 120, 0.88))
	pane := ui.Rect{X: r.X + r.W/2 - 22, Y: r.Y + 4, W: 44, H: r.H - 8}
	switch preset.ID {
	case "frosted":
		p.Fill(pane, ui.RGBA(248, 250, 252, 0.46), 5)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.68), 5, 1)
	case "prism":
		p.Fill(pane, ui.RGBA(255, 255, 255, 0.14), 5)
		p.FillGradient(pane, ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{
			{Color: ui.RGBA(255, 90, 180, 0.42), At: 0},
			{Color: ui.RGBA(255, 220, 90, 0.30), At: 0.35},
			{Color: ui.RGBA(90, 220, 255, 0.36), At: 0.65},
			{Color: ui.RGBA(150, 110, 255, 0.44), At: 1},
		}}, 5)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.78), 5, 1)
	default:
		p.Fill(pane, ui.RGBA(255, 255, 255, 0.16), 5)
		p.Stroke(pane, ui.RGBA(255, 255, 255, 0.92), 5, 1.1)
		p.Line(pane.X+6, pane.Y+5, pane.X+pane.W-6, pane.Y+pane.H-5, 0.8, ui.RGBA(255, 255, 255, 0.35))
	}
	span := ui.Span{Text: "Aa", Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: 15, Weight: 700, Color: ui.RGBA(255, 255, 255, 0.94)}
	drawCenteredSpan(p, pane.X+pane.W/2, pane.Y+pane.H/2, span)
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
