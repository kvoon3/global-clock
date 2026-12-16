package main

import (
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const (
	settingsFacePreviewH    = 208
	settingsFacePreviewR    = 18
	settingsFaceCardH       = 136
	settingsFaceCardR       = 12
	settingsFaceCardGap     = 12
	settingsFaceMiniInset   = 8
	settingsFaceMiniH       = 88
	settingsFaceMiniR       = 10
	settingsFaceNameOffset  = 20
	settingsFontCellH       = 68
	settingsFontCellR       = 12
	settingsFontGap         = 10
	settingsFontSampleY     = 26
	settingsFontNameOffset  = 16
	settingsFontSampleSize  = 21
	settingsCardBorderWidth = 1.6
)

type facePreviewBackground struct {
	spec    string
	dynamic bool
	bitmap  *ui.Bitmap
	hour    float32
	elapsed float32
}

func (b facePreviewBackground) present() bool {
	return b.dynamic || b.bitmap != nil
}

type facePreviewState struct {
	face        int
	now         time.Time
	hands       clock.Hands
	dark        bool
	hour12      bool
	lang        Lang
	handFamily  string
	scriptColor string
	bg          facePreviewBackground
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

func drawFacePreviewSurface(p *ui.Painter, r ui.Rect, radius float32, st facePreviewState) {
	if bg := st.bg; bg.present() {
		if bg.dynamic {
			drawn := false
			p.Clip(r, radius, func() {
				drawn = drawDynamicWallpaper(p, r, bg.spec, bg.hour, bg.elapsed, 0)
			})
			if drawn {
				p.Stroke(r, ui.RGBA(255, 255, 255, 0.10), radius, 1)
				return
			}
		} else {
			p.Clip(r, radius, func() {
				p.Image(bg.bitmap, r, ui.Cover)
			})
			p.Stroke(r, ui.RGBA(255, 255, 255, 0.10), radius, 1)
			return
		}
	}
	drawFacePreviewBackdrop(p, r, st.dark, st.face, st.scriptColor, radius)
}

func (w *widget) previewNow() time.Time {
	raw := w.wallpaperNow()
	if w.now == nil && w.zone >= 0 && w.zone < len(clock.Places) {
		return raw.In(clock.Places[w.zone].Zone)
	}
	return raw
}

func (w *widget) facePreviewBackground() facePreviewBackground {
	if !faceSupportsBackground(w.face) {
		return facePreviewBackground{}
	}
	now := w.wallpaperNow()
	spec := w.activeWallpaperSpec(now)
	if spec == "" {
		return facePreviewBackground{}
	}
	if isDynamicWallpaperSpec(spec) {
		return facePreviewBackground{
			spec:    spec,
			dynamic: true,
			hour:    dayCycleHour(now),
			elapsed: liveWallpaperElapsed(now, &w.wallpaperEpoch),
		}
	}
	bmp := w.bitmapForWallpaper(spec)
	if bmp == nil {
		return facePreviewBackground{}
	}
	return facePreviewBackground{spec: spec, bitmap: bmp}
}

func (w *widget) facePreviewState() facePreviewState {
	face := w.face
	if face < 0 || face >= faceCount {
		face = faceClassic
	}
	now := w.previewNow()
	return facePreviewState{
		face:        face,
		now:         now,
		hands:       handsFor(now, w.hour12),
		dark:        w.isDark(),
		hour12:      w.hour12,
		lang:        w.lang,
		handFamily:  w.handFontFamily(),
		scriptColor: w.scriptColor,
		bg:          w.facePreviewBackground(),
	}
}

func (st facePreviewState) paintFace(p *ui.Painter, r ui.Rect, face int, inset float32) {
	drawFace(p, r, face, st.dark, st.hour12, st.now, st.hands, faceAnim{}, st.lang, faceTransition{}, st.handFamily, st.scriptColor, inset)
}

func (w *widget) setFaceDraft(face int) {
	if face < 0 || face >= faceCount || w.face == face {
		return
	}
	w.switchFace(face)
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) settingsFacePage(c *ui.Context, cardW float32) {
	st := w.facePreviewState()
	w.settingsFacePreview(c, cardW, st)
	w.settingsFaceSelector(c, cardW, st)
	if faceUsesHandFont(st.face) {
		w.settingsHandwritingSection(c, cardW)
	}
	if st.face == faceScript {
		w.settingsTextColorSection(c, cardW)
	}
	if faceSupportsBackground(st.face) {
		ui.Text(c, st.lang.tr("settings_face_background_hint")).Width(cardW).Padding(2, 0).FontSize(11.5).FontWeight(600).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		w.settingsBackgroundPage(c, cardW)
	}
}

func facePreviewView(c *ui.Context, key, label string, cardW, h, radius float32, st facePreviewState) ui.Element {
	box := ui.Box(c).Key(key).Label(label).Width(cardW).Height(h)
	if st.face == faceScript {
		if fx, ok := scriptGlassEffect(st.scriptColor, st.dark, h); ok {
			return box.Draw(func(p *ui.Painter, r ui.Rect) {
				drawFacePreviewSurface(p, r, radius, st)
			}).Children(func() {
				outer := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
				outer.Children(func() {
					ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Draw(func(p *ui.Painter, r ui.Rect) {
						st.paintFace(p, r, st.face, 0)
					}).Effect(fx)
				})
			})
		}
	}
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		drawFacePreviewSurface(p, r, radius, st)
		p.Clip(r, radius, func() {
			st.paintFace(p, r, st.face, 0)
		})
	})
}

func (w *widget) settingsFacePreview(c *ui.Context, cardW float32, st facePreviewState) {
	facePreviewView(c, "settings-face-preview", st.lang.tr("settings_face_preview"), cardW, settingsFacePreviewH, settingsFacePreviewR, st)
}

func (w *widget) settingsFaceSelector(c *ui.Context, cardW float32, st facePreviewState) {
	settingsSection(c, st.lang.tr("settings_face_style"), cardW, func(innerW float32) {
		cellW := (innerW - float32(settingsFaceCardGap)) / 2
		ui.Column(c).Width(innerW).Gap(settingsFaceCardGap).Children(func() {
			for i := 0; i < faceCount; i += 2 {
				ui.Row(c).Width(innerW).Gap(settingsFaceCardGap).Children(func() {
					for j := i; j < i+2 && j < faceCount; j++ {
						w.settingsFaceCard(c, j, cellW, st)
					}
				})
			}
		})
	})
}

func (w *widget) settingsFaceCard(c *ui.Context, idx int, cellW float32, st facePreviewState) {
	label := st.lang.faceLabel(idx)
	selected := st.face == idx
	b := ui.ButtonBase(c.Key("settings-face-" + faceNames[idx])).Label(label).Width(cellW).Height(settingsFaceCardH).Radius(settingsFaceCardR)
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
		radius := float32(settingsFaceCardR)
		p.Fill(r, bg, radius)
		mini := ui.Rect{
			X: r.X + settingsFaceMiniInset,
			Y: r.Y + settingsFaceMiniInset,
			W: r.W - 2*settingsFaceMiniInset,
			H: settingsFaceMiniH,
		}
		drawFacePreviewBackdrop(p, mini, st.dark, idx, st.scriptColor, settingsFaceMiniR)
		fr := mini
		if idx == faceFlip {
			fitW := float32(2.974) * (mini.H - float32(flipDateGap+flipBadgeHeight) - 8)
			if fr.W > fitW {
				fr.W = fitW
				fr.X = mini.X + (mini.W-fr.W)/2
			}
		}
		p.Clip(mini, settingsFaceMiniR, func() {
			st.paintFace(p, fr, idx, 0)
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

func (w *widget) settingsHandwritingSection(c *ui.Context, cardW float32) {
	settingsSection(c, w.lang.tr("settings_handwriting"), cardW, func(innerW float32) {
		ui.Text(c, w.lang.tr("settings_font_hint")).FontSize(11).TextColor(idleLabelColor.Alpha(0.72)).SingleLine()
		cellW := (innerW - float32(settingsFontGap)) / 2
		ui.Column(c).Width(innerW).Gap(settingsFontGap).Children(func() {
			for i := 0; i < len(handFontOptions); i += 2 {
				ui.Row(c).Width(innerW).Gap(settingsFontGap).Children(func() {
					for j := i; j < i+2; j++ {
						if j >= len(handFontOptions) {
							ui.Box(c).Width(cellW).Height(settingsFontCellH)
							continue
						}
						w.settingsFontCell(c, handFontOptions[j], cellW)
					}
				})
			}
		})
	})
}

func (w *widget) settingsFontCell(c *ui.Context, opt handFontOption, cellW float32) {
	key := opt.ID
	displayName := opt.Name
	if opt.ID == "" {
		key = "system"
		displayName = w.lang.tr("font_system")
	}
	selected := w.handFont == opt.ID
	b := ui.ButtonBase(c.Key("settings-font-" + key)).Label(displayName).Width(cellW).Height(settingsFontCellH).Radius(settingsFontCellR)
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
		radius := float32(settingsFontCellR)
		p.Fill(r, bg, radius)
		drawCenteredSpan(p, r.X+r.W/2, r.Y+settingsFontSampleY, ui.Span{Text: "12:34", Font: opt.Family, Size: settingsFontSampleSize, Weight: 600, Color: uiTextColor})
		drawCenteredSpan(p, r.X+r.W/2, r.Y+r.H-settingsFontNameOffset, ui.Span{Text: displayName, Size: 11, Weight: 600, Color: nameColor})
		width := float32(1)
		if selected {
			width = settingsCardBorderWidth
		}
		p.Stroke(r, border, radius, width)
	})
	b.OnClick(func() { w.setHandFont(opt.ID) })
}
