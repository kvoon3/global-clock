package main

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// Vertically centering text in MyGo needs one systematic rule rather than
// per-widget fudge factors:
//
//   - ui.Text sits in a line box whose glyphs render about 1px below the box
//     center at the small sizes this app uses, so centeredUI raises it.
//   - Custom-painted text used to measure the line box height and subtract
//     half, but MyGo's RichText keeps a strut at the theme size for spans
//     smaller than it, making short labels look low. drawCenteredSpan shapes
//     the span with its own font instead and places its baseline a fixed
//     fraction of the font size below the target visual center, which centers
//     Latin capitals/digits and CJK glyphs to within about half a pixel.
const opticalBaselineRatio = 0.36

// centeredUI returns a single-line ui.Text whose glyphs are visually centered
// in their line box for flex/button layouts.
func centeredUI(c *ui.Context, text string, size float32, weight int, color ui.Color) ui.Element {
	el := ui.Text(c, text).FontSize(size).TextColor(color).SingleLine()
	if weight != 0 {
		el.FontWeight(weight)
	}
	return el.Translate(0, -max(float32(1), size*0.08))
}

type shapedKey struct {
	text, font string
	size       float32
	weight     int
	spacing    float32
	italic     bool
}

var shapedCache sync.Map

func shapedSpan(span ui.Span) *ui.TextLayout {
	key := shapedKey{span.Text, span.Font, span.Size, span.Weight, span.LetterSpacing, span.Italic}
	if v, ok := shapedCache.Load(key); ok {
		return v.(*ui.TextLayout)
	}
	shape := span
	shape.Color = ui.Color{}
	font := ui.Font{Family: span.Font, Size: span.Size, Weight: span.Weight, Italic: span.Italic}
	layout := ui.ShapeRichTextWith([]ui.Span{shape}, font, ui.TextShape{})
	shapedCache.Store(key, layout)
	return layout
}

// centeredSpanSize returns the shaped size of a single-line span, sharing the
// same layout that drawCenteredSpan paints.
func centeredSpanSize(span ui.Span) (w, h float32) {
	return shapedSpan(span).Size()
}

// drawCenteredSpan paints a single-line span centered on (cx, cy) using its
// optical baseline.
func drawCenteredSpan(p *ui.Painter, cx, cy float32, span ui.Span) (w, h float32) {
	layout := shapedSpan(span)
	w, h = layout.Size()
	baseline := float32(0)
	ratio := float32(opticalBaselineRatio)
	if lines := layout.Lines(); len(lines) > 0 {
		baseline = lines[0].Baseline
		// Fonts with deep descender metrics (the handwritten script face)
		// carry their glyphs at a different height above the baseline;
		// compensate proportionally to the measured descent.
		if span.Size > 0 {
			descent := lines[0].Descent / span.Size
			ratio -= 0.184 * (descent - 0.25)
			ratio = min(max(ratio, 0.28), 0.40)
		}
	}
	y := cy + span.Size*ratio - baseline
	p.TextLayout(layout, cx-w/2, y, span.Color)
	return w, h
}
