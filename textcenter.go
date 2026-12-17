package main

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

const opticalBaselineRatio = 0.36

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
		if layout, ok := v.(*ui.TextLayout); ok {
			return layout
		}
	}
	shape := span
	shape.Color = ui.Color{}
	font := ui.Font{Family: span.Font, Size: span.Size, Weight: span.Weight, Italic: span.Italic}
	layout := ui.ShapeRichTextWith([]ui.Span{shape}, font, ui.TextShape{})
	shapedCache.Store(key, layout)
	return layout
}

func centeredSpanSize(span ui.Span) (w, h float32) {
	return shapedSpan(span).Size()
}

type inkOffsetKey struct {
	text, font string
	weight     int
}

const (
	inkProbeSize    = 100
	inkProbeMarginX = 100
	inkProbeMarginY = 80
	inkProbeHeight  = 360
)

var inkOffsetCache sync.Map

func scriptInkOffsetRatio(text, family string, weight int) float32 {
	if text == "" {
		return 0
	}
	key := inkOffsetKey{text, family, weight}
	if v, ok := inkOffsetCache.Load(key); ok {
		if ratio, ok := v.(float32); ok {
			return ratio
		}
	}
	ratio := measureInkOffsetRatio(text, family, weight)
	inkOffsetCache.Store(key, ratio)
	return ratio
}

func measureInkOffsetRatio(text, family string, weight int) float32 {
	span := ui.Span{Text: text, Font: family, Size: inkProbeSize, Weight: weight}
	layout := shapedSpan(span)
	layoutW, _ := layout.Size()
	w := int(math.Ceil(float64(layoutW))) + 2*inkProbeMarginX + 64
	if w < 2*inkProbeMarginX+64 {
		w = 2*inkProbeMarginX + 64
	}
	img := ui.Render(func(c *ui.Context) {
		root := c.Root()
		root.Background(ui.Transparent)
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, ui.RGBA(255, 255, 255, 1), 0)
			p.TextLayout(layout, inkProbeMarginX, inkProbeMarginY, ui.RGBA(0, 0, 0, 1))
		})
	}, w, inkProbeHeight, 1)
	minX, maxX := w, -1
	for y := 0; y < inkProbeHeight; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y).R < 245 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < minX {
		return 0
	}
	inkCenter := (float32(minX+maxX)+1)/2 - inkProbeMarginX
	return (inkCenter - layoutW/2) / inkProbeSize
}

func drawCenteredSpan(p *ui.Painter, cx, cy float32, span ui.Span) (w, h float32) {
	layout := shapedSpan(span)
	w, h = layout.Size()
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
	y := cy + span.Size*ratio - baseline
	p.TextLayout(layout, cx-w/2, y, span.Color)
	return w, h
}
