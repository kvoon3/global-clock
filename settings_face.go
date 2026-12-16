package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *widget) settingsFacePage(c *ui.Context, cardW float32) {
	if faceUsesHandFont(w.face) {
		w.settingsHandwritingSection(c, cardW)
	}
	if w.face == faceScript {
		w.settingsTextColorSection(c, cardW)
	}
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
