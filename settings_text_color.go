package main

import (
	"github.com/egoist/mygo/ui"
)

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
