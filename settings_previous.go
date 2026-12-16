package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	settingsPreviousChipH       = 36
	settingsPreviousChipR       = 10
	settingsPreviousChipPad     = 4
	settingsPreviousChipGap     = 8
	settingsPreviousChipPadR    = 12
	settingsPreviousMiniW       = 46
	settingsPreviousMiniH       = 28
	settingsPreviousMiniR       = 7
	settingsPreviousLabelSize   = 12
	settingsPreviousPageGap     = 12
	settingsPreviousSummaryR    = 12
	settingsPreviousSummaryPadV = 12
	settingsPreviousSummaryPadH = 16
	settingsPreviousSummaryGap  = 7
)

func (s *settingsWindow) previewWidgetFor(look prefs) *widget {
	if s.base == nil {
		return nil
	}
	pv := s.base.cloneForDraft()
	pv.tray = nil
	pv.applyLook(look)
	return pv
}

func previousPreviewSnapshotSet(p prefs) bool {
	return p.Face != 0 || p.Theme != "" || p.Hour12 || p.Zone != "" || len(p.Pinned) > 0 ||
		p.Language != "" || p.Font != "" || p.ScriptColor != "" || len(p.Wallpapers) > 0
}

func (s *settingsWindow) activePreviousPreview() (prefs, bool) {
	if !s.previousPreviewOpen {
		return prefs{}, false
	}
	if previousPreviewSnapshotSet(s.previousPreviewLook) {
		return s.previousPreviewLook, true
	}
	if target, ok := s.previousTarget(); ok {
		return target, true
	}
	return prefs{}, false
}

func (s *settingsWindow) openPreviousPreviewPage() {
	if s.w == nil {
		return
	}
	if _, ok := s.previousTarget(); !ok {
		return
	}
	s.w.settingsTab = settingsTabFace
	s.openPreviousPreview()
}

func (s *settingsWindow) restorePreviousFromPreview() {
	if s.w != nil {
		s.w.settingsTab = settingsTabFace
	}
	s.restorePreviousPreview()
}

func drawLeftSpan(p *ui.Painter, x, cy float32, span ui.Span) float32 {
	layout := shapedSpan(span)
	w, _ := layout.Size()
	baseline := float32(0)
	ratio := float32(opticalBaselineRatio)
	if lines := layout.Lines(); len(lines) > 0 {
		baseline = lines[0].Baseline
		if span.Size > 0 {
			descent := lines[0].Descent / span.Size
			ratio -= 0.184 * (descent - 0.25)
			ratio = min(max(ratio, 0.28), 0.40)
		}
	}
	p.TextLayout(layout, x, cy+span.Size*ratio-baseline, span.Color)
	return w
}

func drawPreviousPlaceholder(p *ui.Painter, r ui.Rect, ink ui.Color) {
	p.Fill(r, ui.RGBA(255, 255, 255, 0.06), settingsPreviousMiniR)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H) * 0.30
	var ring ui.Path
	ring.Circle(cx, cy, rad)
	p.StrokePath(&ring, 1.4, ink)
	p.StrokePolyline([][2]float32{{cx, cy}, {cx, cy - rad*0.55}}, 1.4, ink)
	p.StrokePolyline([][2]float32{{cx, cy}, {cx + rad*0.42, cy + rad*0.2}}, 1.4, ink)
}

func paintFaceThumb(p *ui.Painter, r ui.Rect, radius float32, st facePreviewState) {
	p.Clip(r, radius, func() {
		if st.face != faceFlip {
			st.paintFace(p, r, st.face, 0)
			return
		}
		const virtualH = float32(88)
		fitW := float32(2.974) * (virtualH - float32(flipDateGap+flipBadgeHeight) - 8)
		scale := min(r.W/fitW, r.H/virtualH)
		dx := r.X + (r.W-fitW*scale)/2
		dy := r.Y + (r.H-virtualH*scale)/2
		p.Transform(ui.Scaling(scale, scale).Then(ui.Translation(dx, dy)), 0, 0, func() {
			st.paintFace(p, ui.Rect{W: fitW, H: virtualH}, st.face, 0)
		})
	})
}

func (s *settingsWindow) footerPreviousControl(c *ui.Context, enabled bool) {
	w := s.w
	label := w.lang.tr("btn_previous_settings")
	var pv *widget
	if enabled {
		if target, ok := s.previousTarget(); ok {
			pv = s.previewWidgetFor(target)
		}
		if pv == nil {
			enabled = false
		}
	}
	labelW, _ := centeredSpanSize(ui.Span{Text: label, Size: settingsPreviousLabelSize, Weight: 600})
	width := float32(settingsPreviousChipPad) + settingsPreviousMiniW + settingsPreviousChipGap + labelW + float32(settingsPreviousChipPadR)
	b := ui.ButtonBase(c.Key("settings-previous")).Label(label).Width(width).Height(settingsPreviousChipH).Radius(settingsPreviousChipR).Disabled(!enabled).DimDisabled(false)
	hovered := b.Hovered() && enabled
	pressed := b.Pressed() && enabled
	targetBg := ui.RGBA(255, 255, 255, 0.06)
	targetBorder := ui.RGBA(255, 255, 255, 0.12)
	targetFg := uiTextColor
	if !enabled {
		targetBg = ui.RGBA(255, 255, 255, 0.025)
		targetBorder = ui.RGBA(255, 255, 255, 0.06)
		targetFg = ui.RGBA(255, 255, 255, 0.36)
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	border := b.AnimateColor("border", targetBorder, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	b.Background(ui.Transparent)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, bg, settingsPreviousChipR)
		mini := ui.Rect{
			X: r.X + settingsPreviousChipPad,
			Y: r.Y + (r.H-settingsPreviousMiniH)/2,
			W: settingsPreviousMiniW,
			H: settingsPreviousMiniH,
		}
		if pv != nil {
			st := pv.facePreviewState()
			drawFacePreviewSurface(p, mini, settingsPreviousMiniR, st)
			paintFaceThumb(p, mini, settingsPreviousMiniR, st)
		} else {
			drawPreviousPlaceholder(p, mini, fg)
		}
		drawLeftSpan(p, mini.X+mini.W+settingsPreviousChipGap, r.Y+r.H/2, ui.Span{Text: label, Size: settingsPreviousLabelSize, Weight: 600, Color: fg})
		p.Stroke(r, border, settingsPreviousChipR, 1)
	})
	if enabled && pv != nil {
		b.OnClick(s.openPreviousPreviewPage)
	}
}

func previousThemeKey(theme string) string {
	switch theme {
	case "light":
		return "theme_light"
	case "dark":
		return "theme_dark"
	default:
		return "theme_system"
	}
}

func scriptColorSummary(lang Lang, spec string) string {
	if scriptInkKind(spec) != scriptInkKindSolid {
		return ""
	}
	key := scriptColorOptionKey(spec)
	if key == "auto" {
		return lang.tr("color_auto")
	}
	for _, opt := range scriptColorOptions {
		if !opt.Custom && opt.Key == key {
			return lang.tr(opt.LabelKey)
		}
	}
	if c, ok := parseScriptColor(spec); ok {
		return formatScriptColor(c)
	}
	return lang.tr("color_auto")
}

func scriptInkSummary(lang Lang, spec string) string {
	kind := scriptInkKind(spec)
	label := lang.tr(scriptInkKindLabelKey(kind))
	switch kind {
	case scriptInkKindGradient, scriptInkKindGlass:
		if preset, ok := scriptInkPresetFor(spec); ok {
			label += " · " + lang.tr(preset.LabelKey)
		}
	default:
		if color := scriptColorSummary(lang, spec); color != "" {
			label += " · " + color
		}
	}
	return label
}

func previousSettingsSummary(lang Lang, pv *widget) []string {
	formatKey := "format_24"
	if pv.hour12 {
		formatKey = "format_12"
	}
	lines := []string{
		lang.trf("settings_previous_face_fmt", lang.faceLabel(pv.face)),
		lang.trf("settings_previous_theme_fmt", lang.tr(previousThemeKey(pv.theme))),
		lang.trf("settings_previous_zone_fmt", lang.placeLabel(pv.place().ID)),
		lang.trf("settings_previous_format_fmt", lang.tr(formatKey)),
	}
	if faceSupportsBackground(pv.face) {
		spec := pv.activeWallpaperSpec(pv.wallpaperNow())
		namer := *pv
		namer.lang = lang
		lines = append(lines, lang.trf("settings_previous_background_fmt", namer.wallpaperName(spec)))
	}
	if faceUsesHandFont(pv.face) {
		opt := handFontOptionByID(pv.handFont)
		name := opt.Name
		if opt.ID == "" {
			name = lang.tr("font_system")
		}
		lines = append(lines, lang.trf("settings_previous_font_fmt", name))
	}
	if pv.face == faceScript {
		lines = append(lines, lang.trf("settings_previous_ink_fmt", scriptInkSummary(lang, pv.scriptColor)))
	}
	return lines
}

func (s *settingsWindow) previousSummaryCard(c *ui.Context, contentW float32, lines []string) {
	innerW := contentW - 2*settingsPreviousSummaryPadH
	ui.Column(c).Width(contentW).Background(ui.RGBA(255, 255, 255, 0.055)).Radius(14).Padding(settingsPreviousSummaryPadV, settingsPreviousSummaryPadH).Gap(settingsPreviousSummaryGap).Children(func() {
		for _, line := range lines {
			ui.Text(c, line).Width(innerW).FontSize(12).FontWeight(600).TextColor(uiTextColor).SingleLine()
		}
	})
}

func (s *settingsWindow) previousRestoreButton(c *ui.Context, width float32, label string, onClick func()) {
	b := ui.ButtonBase(c.Key("settings-previous-restore")).Label(label).Width(width).Height(settingsButtonH).Radius(settingsPreviousSummaryR)
	hovered := b.Hovered()
	pressed := b.Pressed()
	targetBg := uiTextColor
	if hovered {
		targetBg = ui.Hex("#ebebeb")
		if pressed {
			targetBg = ui.Hex("#d6d6d6")
		}
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	b.Background(bg).Border(1, uiTextColor)
	b.Children(func() {
		centeredUI(c, label, 12.5, 600, ui.Hex("#0a0a0a"))
	})
	b.OnClick(onClick)
}

func (s *settingsWindow) settingsPreviousPage(c *ui.Context, contentW float32) {
	w := s.w
	lang := w.lang
	st := s.scrollState("previous-preview")
	ui.Scroll(c).Key("settings-scroll-previous-preview").Fill().Gap(settingsPreviousPageGap).TrackScroll(st).Children(func() {
		ui.Row(c).Width(contentW).AlignItems(ui.Center).Gap(10).Children(func() {
			settingsButton(c, "settings-previous-back", lang.tr("color_back"), false, s.closePreviousPreview)
			ui.Text(c, lang.tr("settings_previous_title")).FontSize(16).FontWeight(700).TextColor(uiTextColor).SingleLine()
		})
		target, ok := s.activePreviousPreview()
		var pv *widget
		if ok {
			pv = s.previewWidgetFor(target)
		}
		if pv == nil {
			ui.Text(c, lang.tr("settings_previous_empty")).Width(contentW).FontSize(12.5).FontWeight(600).TextColor(idleLabelColor).SingleLine()
			return
		}
		ui.Text(c, lang.tr("settings_previous_hint")).Width(contentW).FontSize(12).TextColor(idleLabelColor)
		pst := pv.facePreviewState()
		facePreviewView(c, "settings-previous-preview", lang.tr("settings_face_preview"), contentW, settingsFacePreviewH, settingsFacePreviewR, pst)
		s.previousSummaryCard(c, contentW, previousSettingsSummary(lang, pv))
		s.previousRestoreButton(c, contentW, lang.tr("btn_restore_previous"), s.restorePreviousFromPreview)
	})
}
