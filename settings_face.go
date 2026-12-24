package main

import (
	"global-clock/clock"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	settingsFacePreviewH      = 208
	settingsFacePreviewMinH   = 140
	settingsFacePreviewAspect = 2.0
	settingsFaceSubtabsH      = 40
	settingsFaceSubtabH       = 32
	settingsFaceSubtabPad     = 4
	settingsFaceSubtabGap     = 4
	settingsFaceBodyGap       = 12
	settingsFaceCardMinW      = 140
	settingsFaceCardGap       = 12
	settingsFaceCardAspect    = 1.47
	settingsFaceMiniInset     = 8
	settingsFaceNameOffset    = 20
	settingsFaceLabelH        = 40
	settingsFontMinW          = 150
	settingsFontGap           = 10
	settingsFontAspect        = 2.95
	settingsFontNameOffset    = 16
	settingsFontSampleSize    = 21
	settingsCardBorderWidth   = 1.6
	settingsFaceSubTabStyle   = 0
	settingsFaceSubTabBG      = 1
	settingsFaceSubTabCount   = 2
)

type facePreviewBackground struct {
	spec    string
	dynamic bool
	bitmap  *ui.Bitmap
	hour    float32
	elapsed float32
	epoch   time.Time
}

func (b facePreviewBackground) present() bool {
	return b.dynamic || b.bitmap != nil
}

type facePreviewState struct {
	face             int
	now              time.Time
	hands            clock.Hands
	dark             bool
	hour12           bool
	lang             Lang
	handFamily       string
	scriptColor      string
	risoColor        string
	bg               facePreviewBackground
	fill             scriptInkFill
	placement        string
	ensureFillCanvas func(wPx, hPx int, key canvasFillKey) (*ui.Canvas, bool)
	animate          bool
	pixel            *pixelFaceState
}

func facePreviewInkLuminance(c ui.Color) float32 {
	r := float32(c.R) / 255
	g := float32(c.G) / 255
	b := float32(c.B) / 255
	return (0.2126*r + 0.7152*g + 0.0722*b) * (float32(c.A) / 255)
}

func previewBackdropColors(dark bool, face int, scriptColor string) (top, bottom ui.Color, colorful bool) {
	if face == faceScript {
		switch scriptInkKind(scriptColor) {
		case scriptInkKindGlass:
			return ui.Hex("#3a4a68"), ui.Hex("#161822"), true
		case scriptInkKindGradient:
			return ui.Hex("#333a4a"), ui.Hex("#111218"), false
		default:
			if facePreviewInkLuminance(resolveScriptInk(scriptColor, dark)) < 0.45 {
				return ui.Hex("#eee9df"), ui.Hex("#c9c1b2"), false
			}
			return ui.Hex("#3c4252"), ui.Hex("#17191f"), false
		}
	}
	if dark {
		return ui.Hex("#403e48"), ui.Hex("#17161b"), false
	}
	return ui.Hex("#8a97ab"), ui.Hex("#3d4656"), false
}

func drawPreviewBlob(p *ui.Painter, cx, cy, radius float32, color ui.Color) {
	var shape ui.Path
	shape.Circle(cx, cy, radius)
	p.FillPath(&shape, color)
}

func drawFacePreviewBackdrop(p *ui.Painter, r ui.Rect, dark bool, face int, scriptColor string, radius float32) {
	top, bottom, colorful := previewBackdropColors(dark, face, scriptColor)
	p.FillGradient(r, ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
		{Color: top, At: 0},
		{Color: bottom, At: 1},
	}}, radius)
	if colorful {
		p.Clip(r, radius, func() {
			p.FillGradient(r, ui.LinearGradient{Angle: 118, Stops: []ui.GradientStop{
				{Color: ui.RGBA(255, 184, 104, 0.84), At: 0},
				{Color: ui.RGBA(255, 120, 178, 0.80), At: 0.36},
				{Color: ui.RGBA(134, 108, 255, 0.82), At: 0.68},
				{Color: ui.RGBA(72, 198, 255, 0.84), At: 1},
			}}, 0)
			drawPreviewBlob(p, r.X+r.W*0.14, r.Y+r.H*0.18, r.H*0.34, ui.RGBA(255, 226, 170, 0.30))
			drawPreviewBlob(p, r.X+r.W*0.86, r.Y+r.H*0.82, r.H*0.36, ui.RGBA(180, 236, 255, 0.26))
		})
	}
	p.Stroke(r, ui.RGBA(255, 255, 255, 0.10), radius, 1)
}

func drawFacePreviewSurface(p *ui.Painter, r ui.Rect, radius float32, st facePreviewState) scriptInkFill {
	if bg := st.bg; bg.present() {
		if bg.dynamic {
			hour, elapsed, live := bg.hour, bg.elapsed, false
			if st.animate && !bg.epoch.IsZero() {
				d := p.Now().Sub(bg.epoch)
				if d < 0 {
					d = 0
				}
				elapsed = float32(d.Seconds())
				hour = bg.hour + elapsed/3600
				for hour >= 24 {
					hour -= 24
				}
				live = true
			}
			if st.placement == wallpaperPlacementText && st.ensureFillCanvas != nil {
				wPx := int(math.Ceil(float64(r.W) * float64(p.Scale())))
				hPx := int(math.Ceil(float64(r.H) * float64(p.Scale())))
				cv, redraw := st.ensureFillCanvas(wPx, hPx, canvasFillKey{spec: bg.spec, hour: hour, elapsed: elapsed})
				if redraw {
					cv.Draw(p, func(cp *ui.Painter) {
						drawDynamicWallpaper(cp, ui.Rect{X: 0, Y: 0, W: r.W, H: r.H}, bg.spec, hour, elapsed, 0)
					})
				}
				drawFacePreviewBackdrop(p, r, st.dark, st.face, st.scriptColor, radius)
				if live {
					p.AnimationFrame()
				}
				return scriptInkFill{bitmap: cv.Bitmap(), origin: [2]float32{r.X, r.Y}, full: [2]float32{r.W, r.H}}
			}
			drawn := false
			p.Clip(r, radius, func() {
				drawn = drawDynamicWallpaper(p, r, bg.spec, hour, elapsed, 0)
			})
			if drawn {
				if live {
					p.AnimationFrame()
				}
				p.Stroke(r, ui.RGBA(255, 255, 255, 0.10), radius, 1)
				return scriptInkFill{}
			}
		} else if !st.fill.present() {
			p.Clip(r, radius, func() {
				p.Image(bg.bitmap, r, ui.Cover)
			})
			p.Stroke(r, ui.RGBA(255, 255, 255, 0.10), radius, 1)
			return scriptInkFill{}
		}
	}
	drawFacePreviewBackdrop(p, r, st.dark, st.face, st.scriptColor, radius)
	return st.fill
}

func previewFrameNow(w *widget, c *ui.Context) time.Time {
	raw := c.Now()
	if w.now != nil {
		return w.now(raw)
	}
	if w.zone >= 0 && w.zone < len(clock.Places) {
		return raw.In(clock.Places[w.zone].Zone)
	}
	return raw
}

func (w *widget) facePreviewBackgroundAt(now time.Time) facePreviewBackground {
	if !faceSupportsBackground(w.face) {
		return facePreviewBackground{}
	}
	spec := w.activeWallpaperSpec(now)
	if spec == "" {
		return facePreviewBackground{}
	}
	if isDynamicWallpaperSpec(spec) {
		if w.previewEpoch.IsZero() || now.Before(w.previewEpoch) {
			w.previewEpoch = now
		}
		elapsed := now.Sub(w.previewEpoch)
		if elapsed < 0 {
			elapsed = 0
		}
		return facePreviewBackground{
			spec:    spec,
			dynamic: true,
			hour:    dayCycleHour(w.previewEpoch),
			elapsed: float32(elapsed.Seconds()),
			epoch:   w.previewEpoch,
		}
	}
	bmp := w.bitmapForWallpaper(spec)
	if bmp == nil {
		return facePreviewBackground{}
	}
	return facePreviewBackground{spec: spec, bitmap: bmp}
}

func (w *widget) facePreviewStateAt(now time.Time, animate bool) facePreviewState {
	face := w.face
	if face < 0 || face >= faceCount {
		face = faceClassic
	}
	bg := w.facePreviewBackgroundAt(now)
	st := facePreviewState{
		face:        face,
		now:         now,
		hands:       handsFor(now, w.hour12),
		dark:        w.isDark(),
		hour12:      w.hour12,
		lang:        w.lang,
		handFamily:  w.handFontFamily(),
		scriptColor: w.scriptColor,
		risoColor:   w.risoColor,
		bg:          bg,
		placement:   w.wallpaper.Placement,
		ensureFillCanvas: func(wPx, hPx int, key canvasFillKey) (*ui.Canvas, bool) {
			cv, size := ensureCanvas(w.previewFillCanvas, w.previewFillCanvasSize, wPx, hPx)
			redraw := cv != w.previewFillCanvas || w.previewFillKey != key
			w.previewFillCanvas, w.previewFillCanvasSize = cv, size
			if redraw {
				w.previewFillKey = key
			}
			return cv, redraw
		},
		animate: animate && bg.dynamic,
		pixel:   w.pixelState(),
	}
	st.pixel.zoneIdx = w.zone
	st.pixel.unitF = w.tempUnit == "F"
	st.pixel.reduced = w.reduceMotion
	if face == faceScript && w.wallpaper.Placement == wallpaperPlacementText && !bg.dynamic {
		st.fill = scriptInkFill{bitmap: bg.bitmap}
	}
	return st
}

func facePreviewAnimate(w *widget) bool {
	return w != nil && w.now == nil
}

func (st facePreviewState) paintFace(p *ui.Painter, r ui.Rect, face int, inset float32, fill scriptInkFill) {
	if fill.present() {
		fill.origin = [2]float32{r.X, r.Y}
		fill.full = [2]float32{r.W, r.H}
	}
	drawFace(p, r, face, st.dark, st.hour12, st.now, st.hands, faceAnim{}, st.lang, faceTransition{}, st.handFamily, st.scriptColor, st.risoColor, inset, fill, risoPointer{}, st.pixel)
}

func (w *widget) setFaceDraft(face int) {
	if face < 0 || face >= faceCount || w.face == face {
		return
	}
	w.switchFace(face)
	if !faceSupportsBackground(face) {
		w.faceSubTab = settingsFaceSubTabStyle
	}
	if face != faceScript {
		w.pickerOpen = false
	}
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) effectiveFaceSubTab() int {
	if !faceSupportsBackground(w.face) {
		return settingsFaceSubTabStyle
	}
	if w.faceSubTab < 0 || w.faceSubTab >= settingsFaceSubTabCount {
		return settingsFaceSubTabStyle
	}
	if w.pickerOpen {
		return settingsFaceSubTabStyle
	}
	return w.faceSubTab
}

func facePreviewSizeForWindow(winH, cardW float32) (float32, float32) {
	if winH <= 0 {
		winH = settingsWindowH
	}
	bodyH := winH - 2*settingsPad - settingsHeaderH - settingsRootGap - settingsFooterH
	h := bodyH * 0.36
	if h < settingsFacePreviewMinH {
		h = settingsFacePreviewMinH
	}
	if h > settingsFacePreviewH {
		h = settingsFacePreviewH
	}
	w := h * settingsFacePreviewAspect
	if cardW > 0 && w > cardW {
		w = cardW
		h = w / settingsFacePreviewAspect
	}
	return w, h
}

func facePreviewSizeFor(c *ui.Context, cardW float32) (float32, float32) {
	_, winH := c.Size()
	return facePreviewSizeForWindow(winH, cardW)
}

func faceSubTabKey(id int) string {
	if id == settingsFaceSubTabBG {
		return "settings_face_tab_background"
	}
	return "settings_face_tab_style"
}

func faceSubTabSlug(id int) string {
	if id == settingsFaceSubTabBG {
		return "background"
	}
	return "style"
}

func (w *widget) settingsFacePage(c *ui.Context, cardW float32) {
	animate := facePreviewAnimate(w)
	st := w.facePreviewStateAt(previewFrameNow(w, c), animate)
	previewW, previewH := facePreviewSizeFor(c, cardW)
	ui.Column(c).Key("settings-face-page").Fill().Width(cardW).Gap(settingsFaceBodyGap).Children(func() {
		ui.Row(c).Key("settings-face-preview-row").Width(cardW).Justify(ui.Center).Children(func() {
			facePreviewView(c, "settings-face-preview", st.lang.tr("settings_face_preview"), previewW, previewH, radiusOverlay, st)
		})
		if !faceSupportsBackground(st.face) {
			w.settingsFaceScroll(c, "face-style", settingsPageGap, st, func() {
				w.settingsFaceSelector(c, cardW, st)
				if st.face == faceRiso {
					w.settingsRisoColorSection(c, cardW)
				}
				if faceUsesHandFont(st.face) {
					w.settingsHandwritingSection(c, cardW)
				}
				if st.face == faceScript {
					w.settingsTextColorSection(c, cardW)
				}
			})
			return
		}
		w.settingsFaceTabs(c, cardW)
		ui.Box(c).Key("settings-face-subcontent").FillWidth().Grow(1).Clip().Children(func() {
			switch w.effectiveFaceSubTab() {
			case settingsFaceSubTabBG:
				w.startGalleryCatalog(false)
				w.settingsFaceScroll(c, "face-background", settingsPageGap, st, func() {
					w.settingsBackgroundSection(c, cardW)
					w.settingsDynamicSection(c, cardW)
					w.settingsOnlineSection(c, cardW)
				})
			default:
				if w.pickerOpen {
					w.settingsColorPickerPanel(c, cardW)
					return
				}
				w.settingsFaceScroll(c, "face-style", settingsPageGap, st, func() {
					w.settingsFaceSelector(c, cardW, st)
					if faceUsesHandFont(st.face) {
						w.settingsHandwritingSection(c, cardW)
					}
					if st.face == faceScript {
						w.settingsTextColorSection(c, cardW)
					}
				})
			}
		})
	})
}

func (w *widget) settingsFaceScroll(c *ui.Context, key string, gap float32, st facePreviewState, children func()) {
	s := w.settingsWin
	if s == nil {
		ui.Scroll(c).Key("settings-scroll-" + key).Grow(1).FillWidth().Gap(gap).Children(children)
		return
	}
	state := s.scrollState(key)
	ui.Scroll(c).Key("settings-scroll-" + key).Grow(1).FillWidth().Gap(gap).TrackScroll(state).HandleInput(s.smoothScrollInput(key, state)).Children(children)
}

func (w *widget) settingsFaceTabs(c *ui.Context, cardW float32) {
	active := w.effectiveFaceSubTab()
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	ui.Row(c).Key("settings-face-tabs").Width(cardW).Height(settingsFaceSubtabsH).Padding(settingsFaceSubtabPad).Gap(settingsFaceSubtabGap).Background(ui.RGBA(255, 255, 255, 0.055)).Radius(radiusPill).AlignItems(ui.Center).Children(func() {
		for _, id := range []int{settingsFaceSubTabStyle, settingsFaceSubTabBG} {
			tab := id
			label := w.lang.tr(faceSubTabKey(tab))
			b := ui.ButtonBase(c.Key("settings-face-tab-" + faceSubTabSlug(tab))).Label(label).Grow(1).Height(settingsFaceSubtabH).Radius(radiusPill)
			selected := active == tab
			hovered := b.Hovered()
			pressed := b.Pressed()
			targetBg := ui.Transparent
			targetFg := idleLabelColor
			if selected {
				targetBg = uiTextColor
				targetFg = ui.Hex("#0a0a0a")
			} else if hovered {
				targetBg = controlHoverBg
				targetFg = uiTextColor
				if pressed {
					targetBg = controlPressBg
				}
			}
			bg := b.AnimateColor("bg", targetBg, anim)
			fg := b.AnimateColor("fg", targetFg, anim)
			b.Background(bg)
			b.Children(func() {
				centeredUI(c, label, 11.5, 600, fg)
			})
			b.OnClick(func() {
				if w.faceSubTab != tab {
					w.pickerOpen = false
				}
				w.faceSubTab = tab
				w.refreshSettings()
			})
		}
	})
}

func facePreviewView(c *ui.Context, key, label string, cardW, h, radius float32, st facePreviewState) ui.Element {
	box := ui.Box(c).Key(key).Label(label).Width(cardW).Height(h)
	glassBacked := st.bg.present() && st.placement == wallpaperPlacementText
	if st.face == faceScript && !glassBacked {
		if fx, ok := scriptGlassEffect(st.scriptColor, st.dark, h); ok {
			return box.Draw(func(p *ui.Painter, r ui.Rect) {
				drawFacePreviewSurface(p, r, radius, st)
			}).Children(func() {
				outer := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
				outer.Children(func() {
					ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Draw(func(p *ui.Painter, r ui.Rect) {
						st.paintFace(p, r, st.face, 0, scriptInkFill{})
					}).Effect(fx)
				})
			})
		}
	}
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		fill := drawFacePreviewSurface(p, r, radius, st)
		p.Clip(r, radius, func() {
			st.paintFace(p, r, st.face, 0, fill)
		})
	})
}

func settingsStyleGrid(c *ui.Context, innerW, gap float32, cols int, tileW, tileH float32, count int, draw func(i int)) {
	ui.Column(c).Width(innerW).Gap(gap).Children(func() {
		for i := 0; i < count; i += cols {
			ui.Row(c).Width(innerW).Gap(gap).Children(func() {
				for j := i; j < i+cols; j++ {
					if j >= count {
						ui.Box(c).Width(tileW).Height(tileH)
						continue
					}
					draw(j)
				}
			})
		}
	})
}

func (w *widget) settingsFaceSelector(c *ui.Context, cardW float32, st facePreviewState) {
	settingsSection(c, st.lang.tr("settings_face_style"), cardW, func(innerW float32) {
		cols := responsiveGridCols(innerW, settingsFaceCardGap, settingsFaceCardMinW)
		cellW, cellH := responsiveGridTile(innerW, settingsFaceCardGap, cols, settingsFaceCardAspect)
		settingsStyleGrid(c, innerW, settingsFaceCardGap, cols, cellW, cellH, faceCount, func(i int) {
			w.settingsFaceCard(c, i, cellW, cellH, st)
		})
	})
}

func (w *widget) settingsFaceCard(c *ui.Context, idx int, cellW, cellH float32, st facePreviewState) {
	label := st.lang.faceLabel(idx)
	selected := st.face == idx
	b := ui.ButtonBase(c.Key("settings-face-" + faceNames[idx])).Label(label).Width(cellW).Height(cellH).Radius(radiusTile)
	hovered := b.Hovered()
	pressed := b.Pressed()
	targetBg := ui.RGBA(255, 255, 255, 0.05)
	targetBorder := ui.RGBA(255, 255, 255, 0.10)
	if selected {
		targetBg = ui.RGBA(255, 255, 255, 0.14)
		targetBorder = uiTextColor
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	nameColor := idleLabelColor
	if selected {
		nameColor = uiTextColor
	}
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := float32(radiusTile)
		p.Fill(r, bg, radius)
		mini := ui.Rect{
			X: r.X + settingsFaceMiniInset,
			Y: r.Y + settingsFaceMiniInset,
			W: r.W - 2*settingsFaceMiniInset,
			H: r.H - settingsFaceMiniInset - settingsFaceLabelH,
		}
		drawFacePreviewBackdrop(p, mini, st.dark, idx, st.scriptColor, radiusTile)
		fr := mini
		if idx == faceFlip {
			fitW := float32(2.974) * (mini.H - float32(flipDateGap+flipBadgeHeight) - 8)
			if fr.W > fitW {
				fr.W = fitW
				fr.X = mini.X + (mini.W-fr.W)/2
			}
		}
		p.Clip(mini, radiusTile, func() {
			st.paintFace(p, fr, idx, 0, scriptInkFill{})
		})
		drawCenteredSpan(p, r.X+r.W/2, r.Y+r.H-settingsFaceNameOffset, ui.Span{Text: label, Size: 12, Weight: 600, Color: nameColor})
		width := float32(1)
		if selected {
			width = settingsCardBorderWidth
		}
		p.Stroke(r, border, radius, width)
	})
	b.OnClick(func() { w.setFaceDraft(idx) })
}

func risoColorChoice(c *ui.Context, key, label string, selected bool, width float32, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Width(width).Height(settingsChoiceH).Radius(radiusPill)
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

func (w *widget) settingsRisoColorSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_riso_colorway"), cardW, func(innerW float32) {
		cellW := (innerW - 6) / 2
		ui.Column(c).Width(innerW).Gap(6).Children(func() {
			ui.Row(c).Width(innerW).Gap(6).Children(func() {
				risoColorChoice(c, "settings-riso-color-classic", w.lang.tr("settings_riso_color_classic"), normalizeRisoColor(w.risoColor) == risoColorwayClassic, cellW, func() {
					w.setRisoColor(risoColorwayClassic)
				})
				risoColorChoice(c, "settings-riso-color-christmas", w.lang.tr("settings_riso_color_christmas"), normalizeRisoColor(w.risoColor) == risoColorwayChristmas, cellW, func() {
					w.setRisoColor(risoColorwayChristmas)
				})
			})
			ui.Row(c).Width(innerW).Gap(6).Children(func() {
				risoColorChoice(c, "settings-riso-color-cobalt", w.lang.tr("settings_riso_color_cobalt"), normalizeRisoColor(w.risoColor) == risoColorwayCobalt, cellW, func() {
					w.setRisoColor(risoColorwayCobalt)
				})
				risoColorChoice(c, "settings-riso-color-tomato", w.lang.tr("settings_riso_color_tomato"), normalizeRisoColor(w.risoColor) == risoColorwayTomato, cellW, func() {
					w.setRisoColor(risoColorwayTomato)
				})
			})
		})
		ui.Text(c, w.lang.tr("settings_riso_colorway_hint")).FontSize(11).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
	})
}

func (w *widget) settingsHandwritingSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_handwriting"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.tr("settings_font_hint")).FontSize(11).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		cols := responsiveGridCols(innerW, settingsFontGap, settingsFontMinW)
		cellW, cellH := responsiveGridTile(innerW, settingsFontGap, cols, settingsFontAspect)
		settingsStyleGrid(c, innerW, settingsFontGap, cols, cellW, cellH, len(handFontOptions), func(i int) {
			w.settingsFontCell(c, handFontOptions[i], cellW, cellH)
		})
	})
}

func (w *widget) settingsFontCell(c *ui.Context, opt handFontOption, cellW, cellH float32) {
	key := opt.ID
	displayName := opt.Name
	if opt.ID == "" {
		key = "system"
		displayName = w.lang.tr("font_system")
	}
	selected := w.handFont == opt.ID
	b := ui.ButtonBase(c.Key("settings-font-" + key)).Label(displayName).Width(cellW).Height(cellH).Radius(radiusTile)
	hovered := b.Hovered()
	pressed := b.Pressed()
	targetBg := ui.RGBA(255, 255, 255, 0.05)
	targetBorder := ui.RGBA(255, 255, 255, 0.10)
	if selected {
		targetBg = ui.RGBA(255, 255, 255, 0.14)
		targetBorder = uiTextColor
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	nameColor := idleLabelColor
	if selected {
		nameColor = uiTextColor
	}
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := float32(radiusTile)
		p.Fill(r, bg, radius)
		drawCenteredSpan(p, r.X+r.W/2, r.Y+r.H*0.38, ui.Span{Text: "12:34", Font: opt.Family, Size: settingsFontSampleSize, Weight: 600, Color: uiTextColor})
		drawCenteredSpan(p, r.X+r.W/2, r.Y+r.H-settingsFontNameOffset, ui.Span{Text: displayName, Size: 11, Weight: 600, Color: nameColor})
		width := float32(1)
		if selected {
			width = settingsCardBorderWidth
		}
		p.Stroke(r, border, radius, width)
	})
	b.OnClick(func() { w.setHandFont(opt.ID) })
}
