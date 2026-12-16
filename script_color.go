package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

type scriptColorOption struct {
	Key      string
	LabelKey string
	Hex      string
	Auto     bool
	Custom   bool
}

var scriptColorOptions = []scriptColorOption{
	{Key: "auto", LabelKey: "color_auto", Auto: true},
	{Key: "white", LabelKey: "color_white", Hex: "#ffffff"},
	{Key: "black", LabelKey: "color_black", Hex: "#000000"},
	{Key: "gray", LabelKey: "color_gray", Hex: "#9ca3af"},
	{Key: "red", LabelKey: "color_red", Hex: "#ef4444"},
	{Key: "orange", LabelKey: "color_orange", Hex: "#f97316"},
	{Key: "yellow", LabelKey: "color_yellow", Hex: "#eab308"},
	{Key: "green", LabelKey: "color_green", Hex: "#22c55e"},
	{Key: "teal", LabelKey: "color_teal", Hex: "#14b8a6"},
	{Key: "blue", LabelKey: "color_blue", Hex: "#3b82f6"},
	{Key: "purple", LabelKey: "color_purple", Hex: "#a855f7"},
	{Key: "pink", LabelKey: "color_pink", Hex: "#ec4899"},
	{Key: "custom", LabelKey: "color_custom", Custom: true},
}

func scriptHexDigit(c byte) (uint8, bool) {
	switch {
	case '0' <= c && c <= '9':
		return c - '0', true
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10, true
	case 'A' <= c && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func parseScriptColor(s string) (ui.Color, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 4 || s[0] != '#' {
		return ui.Color{}, false
	}
	h := s[1:]
	if len(h) != 3 && len(h) != 4 && len(h) != 6 && len(h) != 8 {
		return ui.Color{}, false
	}
	digits := make([]uint8, len(h))
	for i := 0; i < len(h); i++ {
		d, ok := scriptHexDigit(h[i])
		if !ok {
			return ui.Color{}, false
		}
		digits[i] = d
	}
	switch len(digits) {
	case 3, 4:
		a := uint8(15)
		if len(digits) == 4 {
			a = digits[3]
		}
		return ui.Color{R: digits[0] * 17, G: digits[1] * 17, B: digits[2] * 17, A: a * 17}, true
	default:
		a := uint8(255)
		if len(digits) == 8 {
			a = digits[6]<<4 | digits[7]
		}
		return ui.Color{R: digits[0]<<4 | digits[1], G: digits[2]<<4 | digits[3], B: digits[4]<<4 | digits[5], A: a}, true
	}
}

func formatScriptColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

func normalizeScriptColor(s string) string {
	if c, ok := parseScriptColor(s); ok {
		return formatScriptColor(c)
	}
	return normalizeScriptInkSpec(s)
}

func scriptColorOptionKey(spec string) string {
	if scriptInkKind(spec) != scriptInkKindSolid {
		return ""
	}
	canon := normalizeScriptColor(spec)
	if canon == "" {
		return "auto"
	}
	for _, opt := range scriptColorOptions {
		if opt.Hex != "" && opt.Hex == canon {
			return opt.Key
		}
	}
	return "custom"
}

func resolveScriptInk(spec string, dark bool) ui.Color {
	if c, ok := parseScriptColor(spec); ok {
		return c
	}
	return handwrittenPalette(dark).hand
}

func drawScriptColorDot(p *ui.Painter, opt scriptColorOption, cx, cy, r float32, selected, hovered bool) {
	if !selected && hovered {
		var halo ui.Path
		halo.Circle(cx, cy, r+3)
		p.FillPath(&halo, ui.RGBA(255, 255, 255, 0.12))
	}
	var dot ui.Path
	dot.Circle(cx, cy, r)
	switch {
	case opt.Auto:
		p.FillPath(&dot, ui.Hex("#ffffff"))
		p.Clip(ui.Rect{X: cx - r, Y: cy - r, W: r, H: 2 * r}, 0, func() {
			p.FillPath(&dot, ui.Hex("#111111"))
		})
		p.StrokePath(&dot, 1, ui.RGBA(255, 255, 255, 0.28))
	case opt.Custom:
		p.FillPathConicGradient(&dot, ui.ConicGradient{Stops: []ui.GradientStop{
			{Color: ui.Hex("#ef4444"), At: 0},
			{Color: ui.Hex("#eab308"), At: 0.17},
			{Color: ui.Hex("#22c55e"), At: 0.34},
			{Color: ui.Hex("#14b8a6"), At: 0.5},
			{Color: ui.Hex("#3b82f6"), At: 0.67},
			{Color: ui.Hex("#a855f7"), At: 0.84},
			{Color: ui.Hex("#ef4444"), At: 1},
		}})
		p.StrokePath(&dot, 1, ui.RGBA(255, 255, 255, 0.28))
	default:
		col, _ := parseScriptColor(opt.Hex)
		p.FillPath(&dot, col)
		p.StrokePath(&dot, 1, ui.RGBA(255, 255, 255, 0.22))
	}
	if selected {
		var ring ui.Path
		ring.Circle(cx, cy, r+4)
		p.StrokePath(&ring, 1.6, uiTextColor)
	}
}

func (w *widget) runOnMain(fn func()) {
	if w.onMain != nil {
		w.onMain(fn)
		return
	}
	fn()
}

func (w *widget) setScriptColor(spec string) {
	spec = normalizeScriptColor(spec)
	if w.scriptColor == spec {
		return
	}
	w.scriptColor = spec
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) scriptInk(dark bool) ui.Color {
	return resolveScriptInk(w.scriptColor, dark)
}

func (w *widget) openColorPicker() {
	w.pickerColor = w.scriptInk(w.isDark())
	w.pickerOpen = true
	w.settingsTab = settingsTabTextColor
	w.refreshSettings()
}

func (w *widget) closeColorPicker() {
	w.pickerOpen = false
	w.refreshSettings()
}

func (w *widget) startEyedropper() {
	sample := w.sampleColor
	if sample == nil {
		return
	}
	var preview eyedropPreview
	if w.makeEyedropPreview != nil {
		preview = w.makeEyedropPreview()
	}
	if w.settingsWin != nil {
		w.settingsWin.hide()
	}
	go func() {
		col, ok := sample(func(frame eyedropPreviewFrame) {
			if preview != nil {
				preview.update(frame)
			}
		})
		w.runOnMain(func() {
			if preview != nil {
				preview.close()
			}
			w.pickerOpen = true
			w.settingsTab = settingsTabTextColor
			if ok {
				w.pickerColor = col
				w.scriptColor = formatScriptColor(col)
				w.rememberLook()
				if w.refresh != nil {
					w.refresh()
				}
			}
			if w.settingsWin != nil {
				w.settingsWin.show()
			} else if w.openSettings != nil {
				w.openSettings()
			}
		})
	}()
}
