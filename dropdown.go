package main

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

type dropdownKind int

const (
	dropdownNone dropdownKind = iota
	dropdownPlace
	dropdownFace
	dropdownSettings
)

type dropdownHost interface {
	Open(kind dropdownKind, anchor ui.Rect)
	Close()
	Refresh()
}

func (w *widget) dropdownPanelSize(kind dropdownKind) (int, int) {
	switch kind {
	case dropdownPlace:
		return 248, 340
	case dropdownFace:
		return 176, 122
	case dropdownSettings:
		if w.face == faceScript {
			if w.pickerOpen {
				return 344, 560
			}
			return 344, 710
		}
		if faceUsesHandFont(w.face) {
			return 344, 600
		}
		return 344, 380
	}
	return 0, 0
}

func faceUsesHandFont(face int) bool {
	return face == faceHandwritten || face == faceScript
}

func (w *widget) toggleDropdown(kind dropdownKind, anchor ui.Rect) {
	if w.menu == kind {
		w.closeDropdown()
		return
	}
	w.openDropdown(kind, anchor)
}

func (w *widget) openDropdown(kind dropdownKind, anchor ui.Rect) {
	w.menu = kind
	if w.menuHost != nil {
		w.menuHost.Open(kind, anchor)
	}
	if w.refresh != nil {
		w.refresh()
	}
}

func (w *widget) closeDropdown() {
	if w.menu == dropdownNone {
		return
	}
	if w.menu == dropdownSettings {
		w.pickerOpen = false
	}
	w.menu = dropdownNone
	if w.menuHost != nil {
		w.menuHost.Close()
	}
	if w.refresh != nil {
		w.refresh()
	}
}

func (w *widget) dropdownDismissed(kind dropdownKind) {
	if w.menu != kind {
		return
	}
	if kind == dropdownSettings {
		w.pickerOpen = false
	}
	w.menu = dropdownNone
	if w.refresh != nil {
		w.refresh()
	}
}

func (w *widget) refreshDropdown() {
	if w.menuHost != nil {
		w.menuHost.Refresh()
	}
}

func (w *widget) dropdownView(kind dropdownKind) func(*ui.Context) {
	return func(c *ui.Context) {
		c.Root().Background(ui.Transparent)
		switch kind {
		case dropdownPlace:
			w.placeMenuView(c)
		case dropdownFace:
			w.faceMenuView(c)
		case dropdownSettings:
			w.settingsMenuView(c)
		}
	}
}

func (w *widget) placeMenuView(c *ui.Context) {
	root := ui.Column(c).Fill().Background(pillColor).Border(1, pillBorder).Radius(12).Padding(4)
	root.Children(func() {
		pinnedSet := map[string]bool{}
		var pinned, others []int
		for _, id := range w.pinnedPlaces {
			i, ok := clock.FindPlace(id)
			if !ok {
				continue
			}
			canon := clock.Places[i].ID
			if pinnedSet[canon] {
				continue
			}
			pinnedSet[canon] = true
			pinned = append(pinned, i)
		}
		for _, idx := range clock.MenuOrder() {
			if !pinnedSet[clock.Places[idx].ID] {
				others = append(others, idx)
			}
		}
		item := func(idx int, isPinned bool) {
			id := clock.Places[idx].ID
			label := w.lang.placeLabel(id)
			ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
				b := ui.ButtonBase(c.Key("place-item-"+id)).Grow(1).Height(24).Padding(0, 8).Radius(7).Label(label).Justify(ui.Start)
				hovered := b.Hovered()
				bg := ui.Transparent
				if hovered {
					bg = controlHoverBg
					if b.Pressed() {
						bg = controlPressBg
					}
				}
				b.Background(bg)
				textColor := idleLabelColor
				if idx == w.zone {
					textColor = uiTextColor
				}
				b.Children(func() {
					centeredUI(c, label, 11, 0, textColor)
				})
				b.OnClick(func() {
					w.zone = idx
					w.rememberLook()
					w.closeDropdown()
				})
				pinText := w.lang.trf("pin_place_fmt", label)
				if isPinned {
					pinText = w.lang.trf("unpin_place_fmt", label)
				}
				pb := ui.ButtonBase(c.Key("place-pin-" + id)).Width(22).Height(22).Radius(999).Label(pinText)
				pinHovered := pb.Hovered()
				pinBg := ui.Transparent
				if pinHovered {
					pinBg = controlHoverBg
					if pb.Pressed() {
						pinBg = controlPressBg
					}
				}
				pb.Background(pinBg)
				pb.Draw(func(p *ui.Painter, r ui.Rect) {
					fg := idleLabelColor.Alpha(0.55)
					if isPinned {
						fg = pinActiveColor
					} else if pinHovered {
						fg = iconHoverColor
					}
					drawToolbarIcon(p, iconPin, r.X+r.W/2, r.Y+r.H/2, 22, fg, isPinned)
				})
				pb.OnClick(func() {
					w.togglePinned(id)
				})
			})
		}
		ui.Scroll(c).Grow(1).Padding(0, 12, 0, 0).Children(func() {
			if len(pinned) > 0 {
				ui.Text(c, w.lang.tr("pinned")).FontSize(9).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).Padding(4, 8)
				for _, idx := range pinned {
					item(idx, true)
				}
				if len(others) > 0 {
					ui.Box(c).Height(1).Margin(4, 4, 4, 4).Background(pillBorder)
				}
			}
			if len(others) > 0 {
				ui.Text(c, w.lang.tr("all_places")).FontSize(9).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).Padding(4, 8)
				for _, idx := range others {
					item(idx, false)
				}
			}
		})
	})
}

func (w *widget) faceMenuView(c *ui.Context) {
	root := ui.Column(c).Fill().Background(pillColor).Border(1, pillBorder).Radius(12).Padding(4)
	root.Children(func() {
		for i := 0; i < faceCount; i++ {
			label := w.lang.faceLabel(i)
			b := ui.ButtonBase(c.Key("face-item-"+strconv.Itoa(i))).Padding(5, 8).Radius(8).Label(label).Justify(ui.Start)
			hovered := b.Hovered()
			bg := ui.Transparent
			if hovered {
				bg = controlHoverBg
			}
			b.Background(bg)
			textColor := idleLabelColor
			if i == w.face {
				textColor = uiTextColor
			}
			b.Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(18).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
						drawFaceIcon(p, i, r.X+r.W/2, r.Y+r.H/2, 20, textColor, w.handFontFamily())
					})
					centeredUI(c, label, 11, 0, textColor)
				})
			})
			b.OnClick(func() {
				w.face = i
				w.rememberLook()
				w.closeDropdown()
			})
		}
	})
}

type flyoutDropdowns struct {
	w    *widget
	win  *mygo.Window
	fly  *mygo.Window
	kind dropdownKind
}

func flyoutRect(r ui.Rect) mygo.Rectangle {
	return mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)}
}

func (f *flyoutDropdowns) Open(kind dropdownKind, anchor ui.Rect) {
	if f.fly != nil && f.kind == kind {
		f.fly.SetAnchor(flyoutRect(anchor))
		f.fly.Invalidate()
		f.fly.Show()
		f.fly.Focus()
		return
	}
	if f.fly != nil {
		old := f.fly
		f.fly = nil
		go old.Close()
	}
	width, height := f.w.dropdownPanelSize(kind)
	fl := mygo.NewFlyout(mygo.FlyoutOptions{
		Parent:    f.win,
		Anchor:    flyoutRect(anchor),
		Placement: mygo.PlacementBottomStart,
		Gap:       4,
		Width:     width,
		Height:    height,
		Focusable: true,
		Shadow:    true,
		Content:   ui.View(f.w.dropdownView(kind)),
	})
	f.fly = fl
	f.kind = kind
	fl.OnClose(func(*mygo.CloseEvent) {
		if f.fly == fl {
			f.fly = nil
			f.kind = dropdownNone
			f.w.dropdownDismissed(kind)
		}
	})
	fl.Show()
	fl.Focus()
}

func (f *flyoutDropdowns) Close() {
	fl := f.fly
	f.fly = nil
	f.kind = dropdownNone
	if fl != nil {
		go fl.Close()
	}
}

func (f *flyoutDropdowns) Refresh() {
	if f.fly == nil {
		return
	}
	width, height := f.w.dropdownPanelSize(f.kind)
	if b := f.fly.Bounds(); b.Width != width || b.Height != height {
		f.fly.SetSize(width, height)
	}
	if !f.fly.IsVisible() {
		f.fly.Show()
		f.fly.Focus()
	}
	f.fly.Invalidate()
}
