package main

import (
	"global-clock/clock"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	dropdownPanelDuration   = 160 * time.Millisecond
	dropdownPanelCloseDelay = 170 * time.Millisecond
	dropdownRowColorAnim    = 140 * time.Millisecond
)

type dropdownKind int

const (
	dropdownNone dropdownKind = iota
	dropdownPlace
	dropdownFace
)

type dropdownHost interface {
	Open(kind dropdownKind, anchor ui.Rect)
	Close()
	Refresh()
}

type dropdownPanelState struct {
	closing bool
}

func (w *widget) dropdownPanelSize(kind dropdownKind) (int, int) {
	switch kind {
	case dropdownPlace:
		return 248, 340
	case dropdownFace:
		return 176, 8 + faceCount*28 + int(devFaceMenuExtraHeight())
	default:
		return 0, 0
	}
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

func (w *widget) dropdownPanelView(kind dropdownKind, st *dropdownPanelState) func(*ui.Context) {
	return func(c *ui.Context) {
		c.Root().Background(ui.Transparent)
		var root ui.Element
		switch kind {
		case dropdownPlace:
			root = w.placeMenuView(c)
		case dropdownFace:
			root = w.faceMenuView(c)
		default:
			return
		}
		entered := ui.Local(root, "entered", func() bool { return false })
		pose := ui.Pose{}
		if !*entered {
			pose = ui.Pose{Y: -5, Scale: 0.97, Fade: 1}
			if st.closing {
				pose = ui.Pose{Y: -4, Scale: 0.97, Fade: 1}
			}
			*entered = true
			c.Invalidate()
		} else if st.closing {
			pose = ui.Pose{Y: -4, Scale: 0.97, Fade: 1}
		}
		root.AnimatePose(pose, ui.Animation{Duration: dropdownPanelDuration, Ease: ui.EaseOut})
	}
}

func (w *widget) placeMenuView(c *ui.Context) ui.Element {
	root := ui.Column(c).Fill().Background(pillColor).Radius(radiusCard).Padding(4)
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
			anim := ui.Animation{Duration: dropdownRowColorAnim, Ease: ui.EaseOut}
			ui.Row(c).Key("place-row-" + id).Transition(ui.ElementTransition{Duration: dropdownPanelDuration, Position: true}).AlignItems(ui.Center).Gap(2).Children(func() {
				b := ui.ButtonBase(c.Key("place-item-"+id)).Grow(1).Height(24).Padding(0, 8).Radius(radiusButton).Label(label).Justify(ui.Start)
				hovered := b.Hovered()
				targetBg := ui.Transparent
				if hovered {
					targetBg = controlHoverBg
					if b.Pressed() {
						targetBg = controlPressBg
					}
				}
				b.Background(b.AnimateColor("bg", targetBg, anim))
				textColor := idleLabelColor
				if idx == w.zone {
					textColor = uiTextColor
				}
				fg := b.AnimateColor("fg", textColor, anim)
				b.Children(func() {
					centeredUI(c, label, 11, 0, fg)
				})
				b.OnClick(func() {
					w.quickSelectZone(idx)
					w.closeDropdown()
				})
				pinText := w.lang.trf("pin_place_fmt", label)
				if isPinned {
					pinText = w.lang.trf("unpin_place_fmt", label)
				}
				pb := ui.ButtonBase(c.Key("place-pin-" + id)).Width(22).Height(22).Radius(radiusPill).Label(pinText)
				pinHovered := pb.Hovered()
				pinTargetBg := ui.Transparent
				if pinHovered {
					pinTargetBg = controlHoverBg
					if pb.Pressed() {
						pinTargetBg = controlPressBg
					}
				}
				pb.Background(pb.AnimateColor("bg", pinTargetBg, anim))
				pinFg := idleLabelColor.Alpha(0.55)
				if isPinned {
					pinFg = pinActiveColor
				} else if pinHovered {
					pinFg = iconHoverColor
				}
				pinColor := pb.AnimateColor("fg", pinFg, anim)
				pb.Draw(func(p *ui.Painter, r ui.Rect) {
					drawToolbarIcon(p, iconPin, r.X+r.W/2, r.Y+r.H/2, 22, pinColor, isPinned)
				})
				pb.OnClick(func() {
					w.quickTogglePinnedPlace(id)
				})
			})
		}
		ui.Scroll(c).Grow(1).Padding(0, 12, 0, 0).Children(func() {
			countdownLabel := w.lang.tr("christmas_countdown")
			countdownAnim := ui.Animation{Duration: dropdownRowColorAnim, Ease: ui.EaseOut}
			ui.Row(c).Key("place-row-christmas-countdown").Transition(ui.ElementTransition{Duration: dropdownPanelDuration, Position: true}).AlignItems(ui.Center).Gap(2).Children(func() {
				b := ui.ButtonBase(c.Key("place-item-christmas-countdown")).Grow(1).Height(24).Padding(0, 8).Radius(radiusButton).Label(countdownLabel).Justify(ui.Start)
				hovered := b.Hovered()
				targetBg := ui.Transparent
				if hovered {
					targetBg = controlHoverBg
					if b.Pressed() {
						targetBg = controlPressBg
					}
				}
				b.Background(b.AnimateColor("bg", targetBg, countdownAnim))
				textColor := idleLabelColor
				if w.face == faceRiso {
					textColor = uiTextColor
				}
				fg := b.AnimateColor("fg", textColor, countdownAnim)
				b.Children(func() {
					ui.Row(c).Fill().AlignItems(ui.Center).Padding(0, 2).Children(func() {
						centeredUI(c, countdownLabel, 11, 0, fg)
						ui.Box(c).Grow(1)
						ui.Text(c, w.lang.placeCity("shanghai")).FontSize(9).FontWeight(600).TextColor(idleLabelColor.Alpha(0.62)).SingleLine()
					})
				})
				b.OnClick(func() {
					if idx, ok := clock.FindPlace("shanghai"); ok {
						w.quickSelectZone(idx)
					}
					w.quickSwitchFace(faceRiso)
					w.closeDropdown()
				})
			})
			w.devRisoPreviewRow(c)
			ui.Box(c).Height(1).Margin(4, 4, 4, 4).Background(pillBorder)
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
	return root
}

func (w *widget) faceMenuView(c *ui.Context) ui.Element {
	root := ui.Column(c).Fill().Background(pillColor).Radius(radiusCard).Padding(4)
	root.Children(func() {
		for i := 0; i < faceCount; i++ {
			label := w.lang.faceLabel(i)
			b := ui.ButtonBase(c.Key("face-item-"+strconv.Itoa(i))).Padding(5, 8).Radius(radiusButton).Label(label).Justify(ui.Start)
			hovered := b.Hovered()
			targetBg := ui.Transparent
			if hovered {
				targetBg = controlHoverBg
				if b.Pressed() {
					targetBg = controlPressBg
				}
			}
			anim := ui.Animation{Duration: dropdownRowColorAnim, Ease: ui.EaseOut}
			b.Background(b.AnimateColor("bg", targetBg, anim))
			textColor := idleLabelColor
			if i == w.face {
				textColor = uiTextColor
			}
			fg := b.AnimateColor("fg", textColor, anim)
			b.Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(18).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
						drawFaceIcon(p, i, r.X+r.W/2, r.Y+r.H/2, 20, fg, w.handFontFamily())
					})
					centeredUI(c, label, 11, 0, fg)
				})
			})
			b.OnClick(func() {
				w.quickSwitchFace(i)
				w.refreshSettings()
				w.closeDropdown()
			})
		}
		w.devRisoPreviewRow(c)
	})
	return root
}

type dropdownFlyout struct {
	win    *mygo.Window
	kind   dropdownKind
	state  *dropdownPanelState
	finish atomic.Bool
}

type flyoutDropdowns struct {
	w   *widget
	win *mygo.Window
	cur *dropdownFlyout
}

func flyoutRect(r ui.Rect) mygo.Rectangle {
	return mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)}
}

func (f *flyoutDropdowns) Open(kind dropdownKind, anchor ui.Rect) {
	if f.cur != nil && f.cur.kind == kind {
		f.cur.win.SetAnchor(flyoutRect(anchor))
		f.cur.win.Invalidate()
		f.cur.win.Show()
		f.cur.win.Focus()
		return
	}
	if f.cur != nil {
		f.closeFlyout(f.cur, false)
	}
	width, height := f.w.dropdownPanelSize(kind)
	state := &dropdownPanelState{}
	fl := mygo.NewFlyout(mygo.FlyoutOptions{
		Parent:    f.win,
		Anchor:    flyoutRect(anchor),
		Placement: mygo.PlacementBottomStart,
		Gap:       4,
		Width:     width,
		Height:    height,
		Focusable: true,
		Shadow:    false,
		Content:   ui.View(f.w.dropdownPanelView(kind, state)),
	})
	inst := &dropdownFlyout{win: fl, kind: kind, state: state}
	f.cur = inst
	fl.OnClose(func(e *mygo.CloseEvent) {
		if inst.finish.Load() {
			if f.cur == inst {
				f.cur = nil
			}
			return
		}
		e.PreventDefault()
		if !inst.state.closing {
			f.closeFlyout(inst, true)
		}
	})
	fl.Show()
	fl.Focus()
}

func (f *flyoutDropdowns) closeFlyout(inst *dropdownFlyout, dismissed bool) {
	if inst.state.closing {
		return
	}
	inst.state.closing = true
	if f.cur == inst {
		f.cur = nil
	}
	if dismissed {
		f.w.dropdownDismissed(inst.kind)
	}
	inst.win.Invalidate()
	time.AfterFunc(dropdownPanelCloseDelay, func() {
		inst.finish.Store(true)
		inst.win.Close()
	})
}

func (f *flyoutDropdowns) Close() {
	if f.cur == nil {
		return
	}
	f.closeFlyout(f.cur, false)
}

func (f *flyoutDropdowns) Refresh() {
	if f.cur == nil || f.cur.state.closing {
		return
	}
	fl := f.cur.win
	if !fl.IsVisible() {
		fl.Show()
		fl.Focus()
	}
	fl.Invalidate()
}
