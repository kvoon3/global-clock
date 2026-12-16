package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	settingsPreviousPageGap       = 12
	settingsPreviousSummaryR      = 12
	settingsPreviousSummaryPadV   = 12
	settingsPreviousSummaryPadH   = 16
	settingsPreviousSummaryGap    = 7
	settingsPreviousHoverW        = 260
	settingsPreviousHoverPad      = 10
	settingsPreviousHoverGap      = 10
	settingsPreviousHoverR        = 16
	settingsPreviousHoverPreviewH = 140
	settingsPreviousHoverLabelH   = 18
	settingsPreviousHoverLabelGap = 6
	settingsPreviousHoverCardH    = settingsPreviousHoverPad*2 + settingsPreviousHoverLabelH + settingsPreviousHoverLabelGap + settingsPreviousHoverPreviewH
	settingsPreviousPreviewR      = 10
)

func (s *settingsWindow) previewWidgetFor(look prefs) *widget {
	if s.base == nil {
		return nil
	}
	pv := s.base.cloneForDraft()
	pv.tray = nil
	pv.applyFaceLook(faceLookFromPrefs(look))
	pv.previousPreviewOpen = false
	pv.pickerOpen = false
	if !s.previousPreviewEpoch.IsZero() {
		pv.previewEpoch = s.previousPreviewEpoch
	}
	return pv
}

func (s *settingsWindow) previousPreviewState(pv *widget, c *ui.Context) facePreviewState {
	now := previewFrameNow(pv, c)
	if s.previousPreviewEpoch.IsZero() || now.Before(s.previousPreviewEpoch) {
		s.previousPreviewEpoch = now
	}
	pv.previewEpoch = s.previousPreviewEpoch
	return pv.facePreviewStateAt(now, facePreviewAnimate(pv))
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

func (s *settingsWindow) previousHoverCard(c *ui.Context, btn ui.Element, st facePreviewState, label string) {
	card := ui.Column(c).Key("settings-previous-hover-card").
		Width(settingsPreviousHoverW).Height(settingsPreviousHoverCardH).
		Background(ui.Hex("#151519")).
		Radius(settingsPreviousHoverR).
		Border(1, ui.RGBA(255, 255, 255, 0.14)).
		Shadow(0, 5, 0, 0, ui.RGBA(0, 0, 0, 0.35)).
		Padding(settingsPreviousHoverPad).
		Gap(settingsPreviousHoverLabelGap).
		Absolute().AttachTo(btn, ui.AnchorTop, ui.AnchorBottom).
		Margin(0, 0, settingsPreviousHoverGap, 0).
		IgnoreInput(true)
	card.Transition(ui.ElementTransition{
		Duration:     160 * time.Millisecond,
		ExitDuration: 120 * time.Millisecond,
		Enter:        &ui.Motion{Opacity: 0, Y: 8, Scale: 0.97},
		Exit:         &ui.Motion{Opacity: 0, Y: 6, Scale: 0.98},
	})
	card.Children(func() {
		ui.Box(c).Height(settingsPreviousHoverLabelH).Draw(func(p *ui.Painter, r ui.Rect) {
			drawLeftSpan(p, r.X+2, r.Y+r.H/2, ui.Span{Text: label, Size: 11, Weight: 700, Color: idleLabelColor})
		})
		ui.Box(c).Height(settingsPreviousHoverPreviewH).Draw(func(p *ui.Painter, r ui.Rect) {
			drawFacePreviewSurface(p, r, settingsPreviousPreviewR, st)
			p.Clip(r, settingsPreviousPreviewR, func() {
				st.paintFace(p, r, st.face, 0)
			})
		})
	})
}

func (s *settingsWindow) footerPreviousControl(c *ui.Context, enabled bool) {
	w := s.w
	label := w.lang.tr("btn_previous_settings")
	var pv *widget
	var st facePreviewState
	if enabled {
		if target, ok := s.previousTarget(); ok {
			pv = s.previewWidgetFor(target)
			if pv != nil {
				st = s.previousPreviewState(pv, c)
			}
		}
		if pv == nil {
			enabled = false
		}
	}
	b := ui.ButtonBase(c.Key("settings-previous")).Label(label).Height(settingsButtonH).Padding(0, 18).Radius(10).Disabled(!enabled).DimDisabled(false)
	hovered := b.Hovered() && enabled
	pressed := b.Pressed() && enabled
	targetBg := ui.Transparent
	targetFg := uiTextColor
	borderColor := pillBorder
	if !enabled {
		targetFg = ui.RGBA(255, 255, 255, 0.38)
		borderColor = ui.RGBA(255, 255, 255, 0.07)
	} else if hovered {
		targetBg = controlHoverBg
		if pressed {
			targetBg = controlPressBg
		}
	}
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	bg := b.AnimateColor("bg", targetBg, anim)
	fg := b.AnimateColor("fg", targetFg, anim)
	bc := b.AnimateColor("border", borderColor, anim)
	b.Background(bg).Border(1, bc)
	b.Children(func() {
		centeredUI(c, label, 12, 600, fg)
	})
	if enabled && pv != nil {
		b.OnClick(s.openPreviousPreviewPage)
		if hovered && !pressed && !s.previousPreviewOpen {
			s.previousHoverCard(c, b, st, label)
		}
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
	lines := []string{
		lang.trf("settings_previous_face_fmt", lang.faceLabel(pv.face)),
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
	s.settingsScrollView(c, "previous-preview", settingsPreviousPageGap, func() {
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
		pst := s.previousPreviewState(pv, c)
		pw, ph := facePreviewSizeFor(c, contentW)
		ui.Row(c).Width(contentW).Justify(ui.Center).Children(func() {
			facePreviewView(c, "settings-previous-preview", lang.tr("settings_face_preview"), pw, ph, settingsFacePreviewR, pst)
		})
		s.previousSummaryCard(c, contentW, previousSettingsSummary(lang, pv))
		s.previousRestoreButton(c, contentW, lang.tr("btn_restore_previous"), s.restorePreviousFromPreview)
	})
}
