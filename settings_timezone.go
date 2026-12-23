package main

import (
	"global-clock/clock"
	"time"

	"github.com/egoist/mygo/ui"
)

type zoneRow struct {
	idx    int
	id     string
	pinned bool
}

func (w *widget) zonePickerRows() (pinned, others []zoneRow) {
	seen := make(map[string]bool, len(w.pinnedPlaces))
	for _, id := range w.pinnedPlaces {
		i, ok := clock.FindPlace(id)
		if !ok {
			continue
		}
		canon := clock.Places[i].ID
		if seen[canon] {
			continue
		}
		seen[canon] = true
		pinned = append(pinned, zoneRow{idx: i, id: canon, pinned: true})
	}
	for _, idx := range clock.MenuOrder() {
		id := clock.Places[idx].ID
		if seen[id] {
			continue
		}
		others = append(others, zoneRow{idx: idx, id: id})
	}
	return pinned, others
}

func (w *widget) settingsTimezonePanel(c *ui.Context, contentW float32) {
	pinned, others := w.zonePickerRows()
	now := w.wallpaperNow()
	backLabel := w.lang.tr("color_back")
	ui.Column(c).Fill().Width(contentW).Gap(10).Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(8).Children(func() {
			back := ui.ButtonBase(c.Key("settings-zone-back")).Height(28).Padding(0, 10).Radius(radiusButton).Label(backLabel)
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
			back.OnClick(func() {
				w.zonePickerOpen = false
				w.refreshSettings()
			})
			ui.Text(c, w.lang.tr("settings_time_zone_picker")).FontSize(15).FontWeight(700).TextColor(uiTextColor).SingleLine()
		})
		zoneKey := "clock-zone"
		zoneState := w.settingsScroll(zoneKey)
		zoneScroll := ui.Scroll(c).Key("settings-scroll-clock-zone").Grow(1).Width(contentW).Gap(4).TrackScroll(zoneState)
		if s := w.settingsWin; s != nil {
			zoneScroll = zoneScroll.HandleInput(s.smoothScrollInput(zoneKey, zoneState))
		}
		zoneScroll.Children(func() {
			w.settingsCountdownRow(c)
			w.devRisoPreviewRow(c)
			ui.Box(c).Height(1).Margin(6, 0, 6, 0).Background(pillBorder)
			if len(pinned) > 0 {
				ui.Text(c, w.lang.tr("pinned")).FontSize(10).FontWeight(700).TextColor(idleLabelColor.Alpha(0.62)).Padding(6, 4)
				for _, row := range pinned {
					w.settingsZoneRow(c, row, now)
				}
				if len(others) > 0 {
					ui.Box(c).Height(1).Margin(6, 0, 6, 0).Background(pillBorder)
				}
			}
			if len(others) > 0 {
				ui.Text(c, w.lang.tr("all_places")).FontSize(10).FontWeight(700).TextColor(idleLabelColor.Alpha(0.62)).Padding(6, 4)
				for _, row := range others {
					w.settingsZoneRow(c, row, now)
				}
			}
		})
	})
}

func (w *widget) settingsCountdownRow(c *ui.Context) {
	label := w.lang.tr("christmas_countdown")
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	ui.Row(c).Key("settings-zone-row-christmas-countdown").FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
		b := ui.ButtonBase(c.Key("settings-zone-place-christmas-countdown")).Grow(1).Height(44).Radius(radiusButton).Label(label).Justify(ui.Start)
		selected := w.face == faceRiso
		targetBg := ui.Transparent
		targetBorder := ui.RGBA(255, 255, 255, 0.08)
		if selected {
			targetBg = controlHoverBg
			targetBorder = uiTextColor.Alpha(0.55)
		} else if b.Hovered() {
			targetBg = controlHoverBg
			if b.Pressed() {
				targetBg = controlPressBg
			}
		}
		targetFg := idleLabelColor
		if selected || b.Hovered() {
			targetFg = uiTextColor
		}
		bg := b.AnimateColor("bg", targetBg, anim)
		border := b.AnimateColor("border", targetBorder, anim)
		fg := b.AnimateColor("fg", targetFg, anim)
		b.Background(bg).Border(1, border)
		b.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Padding(0, 12).Children(func() {
				centeredUI(c, label, 12.5, 600, fg)
				ui.Box(c).Grow(1)
				ui.Text(c, w.lang.placeCity("shanghai")+" · DEC 25").FontSize(11).FontWeight(600).TextColor(idleLabelColor.Alpha(0.8)).SingleLine()
			})
		})
		b.OnClick(func() {
			if idx, ok := clock.FindPlace("shanghai"); ok {
				w.setZonePreference(idx)
			}
			w.setFaceDraft(faceRiso)
			w.zonePickerOpen = false
			w.refreshSettings()
		})
	})
}

func (w *widget) settingsZoneRow(c *ui.Context, row zoneRow, now time.Time) {
	place := clock.Places[row.idx]
	label := w.lang.placeLabel(row.id)
	local := scriptTimeText(now.In(place.Zone), w.hour12, w.lang)
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	ui.Row(c).Key("settings-zone-row-" + row.id).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
		b := ui.ButtonBase(c.Key("settings-zone-place-" + row.id)).Grow(1).Height(44).Radius(radiusButton).Label(label).Justify(ui.Start)
		selected := row.idx == w.zone
		targetBg := ui.Transparent
		targetBorder := ui.RGBA(255, 255, 255, 0.08)
		if selected {
			targetBg = controlHoverBg
			targetBorder = uiTextColor.Alpha(0.55)
		} else if b.Hovered() {
			targetBg = controlHoverBg
			if b.Pressed() {
				targetBg = controlPressBg
			}
		}
		targetFg := idleLabelColor
		if selected || b.Hovered() {
			targetFg = uiTextColor
		}
		bg := b.AnimateColor("bg", targetBg, anim)
		border := b.AnimateColor("border", targetBorder, anim)
		fg := b.AnimateColor("fg", targetFg, anim)
		b.Background(bg).Border(1, border)
		b.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Padding(0, 12).Children(func() {
				centeredUI(c, label, 12.5, 600, fg)
				ui.Box(c).Grow(1)
				ui.Text(c, local).FontSize(11).FontWeight(600).TextColor(idleLabelColor.Alpha(0.8)).SingleLine()
			})
		})
		b.OnClick(func() {
			w.setZonePreference(row.idx)
			w.zonePickerOpen = false
			w.refreshSettings()
		})
		pinText := w.lang.trf("pin_place_fmt", label)
		if row.pinned {
			pinText = w.lang.trf("unpin_place_fmt", label)
		}
		pb := ui.ButtonBase(c.Key("settings-zone-pin-" + row.id)).Width(30).Height(44).Radius(radiusButton).Label(pinText)
		pinTargetBg := ui.Transparent
		if pb.Hovered() {
			pinTargetBg = controlHoverBg
			if pb.Pressed() {
				pinTargetBg = controlPressBg
			}
		}
		pb.Background(pb.AnimateColor("pinbg", pinTargetBg, anim))
		pinFg := idleLabelColor.Alpha(0.55)
		if row.pinned {
			pinFg = pinActiveColor
		} else if pb.Hovered() {
			pinFg = iconHoverColor
		}
		pinColor := pb.AnimateColor("pinfg", pinFg, anim)
		pb.Draw(func(p *ui.Painter, r ui.Rect) {
			drawToolbarIcon(p, iconPin, r.X+r.W/2, r.Y+r.H/2, 22, pinColor, row.pinned)
		})
		pb.OnClick(func() {
			w.togglePinned(row.id)
			w.refreshSettings()
		})
	})
}
