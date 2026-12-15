package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const flipFont = "SF Pro Display, Helvetica Neue, Segoe UI, Arial"

const (
	flipDateFontSize = 13
	flipDateSpacing  = 1.4
	flipBadgeHeight  = 26
	flipDateGap      = 12
)

var (
	flipTextColor = ui.Hex("#f7f2e8")
	flipDateColor = ui.Hex("#efe8d8")
)

type flipTheme struct {
	topGrad        ui.LinearGradient
	bottomGrad     ui.LinearGradient
	digit          ui.Color
	digitShadow    ui.Color
	digitHighlight ui.Color
	cardShadow     ui.Color
	seamDark       ui.Color
	seamLight      ui.Color
	pinFill        ui.Color
	pinEdge        ui.Color
	colonRim       ui.Color
	colonHalo      ui.Color
	colonDot       ui.Color
	badgeBg        ui.Color
	badgeBorder    ui.Color
	badgeText      ui.Color
	cardBorder     ui.Color
	leafTopEdge    ui.Color
	leafBottomEdge ui.Color
}

func flipPalette(dark bool) flipTheme {
	if dark {
		return flipTheme{
			topGrad: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.Hex("#35353c"), At: 0},
				{Color: ui.Hex("#26262b"), At: 0.5},
				{Color: ui.Hex("#1d1d21"), At: 1},
			}},
			bottomGrad: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.Hex("#18181b"), At: 0},
				{Color: ui.Hex("#202024"), At: 0.55},
				{Color: ui.Hex("#2a2a2f"), At: 1},
			}},
			digit:          flipTextColor,
			digitShadow:    ui.RGBA(0, 0, 0, 0.38),
			digitHighlight: ui.Transparent,
			cardShadow:     ui.RGBA(0, 0, 0, 0.45),
			seamDark:       ui.RGBA(0, 0, 0, 0.82),
			seamLight:      ui.RGBA(255, 255, 255, 0.07),
			pinFill:        ui.RGBA(8, 8, 10, 0.9),
			pinEdge:        ui.RGBA(255, 255, 255, 0.16),
			colonRim:       ui.RGBA(12, 12, 14, 0.82),
			colonHalo:      ui.RGBA(255, 255, 255, 0.10),
			colonDot:       flipTextColor,
			badgeBg:        ui.RGBA(20, 20, 22, 0.78),
			badgeBorder:    ui.RGBA(255, 255, 255, 0.10),
			badgeText:      flipDateColor,
			cardBorder:     ui.RGBA(255, 255, 255, 0.09),
			leafTopEdge:    ui.RGBA(255, 255, 255, 0.12),
			leafBottomEdge: ui.RGBA(255, 255, 255, 0.09),
		}
	}
	return flipTheme{
		topGrad: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: ui.Hex("#fffdf8"), At: 0},
			{Color: ui.Hex("#f7f2e8"), At: 0.5},
			{Color: ui.Hex("#ece4d4"), At: 1},
		}},
		bottomGrad: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: ui.Hex("#e6ddcb"), At: 0},
			{Color: ui.Hex("#f2ecdf"), At: 0.55},
			{Color: ui.Hex("#fbf7ee"), At: 1},
		}},
		digit:          ui.Hex("#26241f"),
		digitShadow:    ui.Transparent,
		digitHighlight: ui.RGBA(255, 255, 255, 0.65),
		cardShadow:     ui.RGBA(38, 36, 31, 0.20),
		seamDark:       ui.RGBA(38, 36, 31, 0.32),
		seamLight:      ui.RGBA(255, 255, 255, 0.55),
		pinFill:        ui.RGBA(38, 36, 31, 0.85),
		pinEdge:        ui.RGBA(255, 255, 255, 0.55),
		colonRim:       ui.RGBA(247, 242, 232, 0.82),
		colonHalo:      ui.RGBA(38, 36, 31, 0.14),
		colonDot:       ui.Hex("#26241f"),
		badgeBg:        ui.RGBA(247, 242, 232, 0.90),
		badgeBorder:    ui.RGBA(38, 36, 31, 0.18),
		badgeText:      ui.Hex("#26241f"),
		cardBorder:     ui.RGBA(38, 36, 31, 0.14),
		leafTopEdge:    ui.RGBA(255, 255, 255, 0.60),
		leafBottomEdge: ui.RGBA(255, 255, 255, 0.45),
	}
}

func formatClockDigits(t time.Time, hour12 bool) string {
	h := t.Hour()
	if hour12 {
		h %= 12
		if h == 0 {
			h = 12
		}
	}
	return fmt.Sprintf("%02d%02d", h, t.Minute())
}

func flipBadgeText(t time.Time, hour12 bool) string {
	return flipBadgeTextLang(t, hour12, langEN)
}

func drawFlipFace(p *ui.Painter, r ui.Rect, now time.Time, anim faceAnim, hour12 bool, lang Lang, dark bool) {
	pal := flipPalette(dark)
	_, _, _, u := faceMetrics(r)
	contentW := r.W * 0.90
	g := contentW * 0.018
	colonGap := contentW * 0.085
	tileW := (contentW - 2*g - colonGap) / 4
	tileH := tileW * 1.70
	radius := tileW * 0.18
	blockH := tileH + flipDateGap + flipBadgeHeight
	top := r.Y + (r.H-blockH)/2
	x0 := r.X + (r.W-contentW)/2
	xs := [4]float32{
		x0,
		x0 + tileW + g,
		x0 + 2*tileW + g + colonGap,
		x0 + 3*tileW + 2*g + colonGap,
	}
	digits := formatClockDigits(now, hour12)
	from := digits
	if anim.Active && len(anim.From) == 4 {
		from = anim.From
	}

	topGrad := pal.topGrad
	bottomGrad := pal.bottomGrad
	fontSize := tileH * 0.78

	textSpan := func(d byte, color ui.Color) ui.Span {
		return ui.Span{Text: string(d), Font: flipFont, Size: fontSize, Weight: 800, Color: color}
	}
	drawDigitHalf := func(card ui.Rect, d byte, topHalf bool) {
		span := textSpan(d, pal.digit)
		w, h := p.MeasureText(0, span)
		x := card.X + (card.W-w)/2
		y := card.Y + (card.H-h)/2
		clip := ui.Rect{X: card.X, Y: card.Y, W: card.W, H: card.H / 2}
		if !topHalf {
			clip.Y = card.Y + card.H/2
		}
		p.Clip(clip, 0, func() {
			if pal.digitShadow.A > 0 {
				p.RichText(x, y+1.2*u, 0, textSpan(d, pal.digitShadow))
			}
			if pal.digitHighlight.A > 0 {
				p.RichText(x, y+1.2*u, 0, textSpan(d, pal.digitHighlight))
			}
			p.RichText(x, y, 0, span)
		})
	}

	for i, x := range xs {
		card := ui.Rect{X: x, Y: top, W: tileW, H: tileH}
		seam := card.Y + card.H/2
		newD := digits[i]
		oldD := from[i]
		changing := anim.Active && oldD != newD

		p.Shadow(card, radius, 0, 5*u, 13*u, 0, pal.cardShadow)
		p.Clip(card, radius, func() {
			topRect := ui.Rect{X: card.X, Y: card.Y, W: card.W, H: card.H / 2}
			bottomRect := ui.Rect{X: card.X, Y: seam, W: card.W, H: card.H / 2}
			p.FillGradient(topRect, topGrad, 0)
			drawDigitHalf(card, newD, true)
			staticBottom := newD
			if changing {
				staticBottom = oldD
			}
			p.FillGradient(bottomRect, bottomGrad, 0)
			drawDigitHalf(card, staticBottom, false)

			if changing {
				progress := anim.Progress
				if progress < 0 {
					progress = 0
				}
				if progress > 1 {
					progress = 1
				}
				shade := 0.32 * float32(math.Sin(math.Pi*float64(progress)))
				edgeH := max(1*u, 1.0)
				if progress < 0.5 {
					sy := 1 - 2*progress
					leaf := ui.Rect{X: card.X, Y: seam - card.H/2*sy, W: card.W, H: card.H / 2 * sy}
					if sy > 0.01 {
						p.Clip(leaf, 0, func() {
							p.Transform(ui.Scaling(1, sy), card.X+card.W/2, seam, func() {
								p.FillGradient(topRect, topGrad, 0)
								drawDigitHalf(card, oldD, true)
							})
							p.FillGradient(leaf, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
								{Color: ui.RGBA(0, 0, 0, 0), At: 0},
								{Color: ui.RGBA(0, 0, 0, shade), At: 1},
							}}, 0)
							p.Fill(ui.Rect{X: leaf.X + 1.5*u, Y: leaf.Y, W: leaf.W - 3*u, H: edgeH}, pal.leafTopEdge, 0)
						})
					}
				} else {
					sy := 2*progress - 1
					leaf := ui.Rect{X: card.X, Y: seam, W: card.W, H: card.H / 2 * sy}
					if sy > 0.01 {
						p.Clip(leaf, 0, func() {
							p.Transform(ui.Scaling(1, sy), card.X+card.W/2, seam, func() {
								p.FillGradient(bottomRect, bottomGrad, 0)
								drawDigitHalf(card, newD, false)
							})
							p.FillGradient(leaf, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
								{Color: ui.RGBA(0, 0, 0, shade), At: 0},
								{Color: ui.RGBA(0, 0, 0, 0), At: 1},
							}}, 0)
							p.Fill(ui.Rect{X: leaf.X + 1.5*u, Y: leaf.Y + leaf.H - edgeH, W: leaf.W - 3*u, H: edgeH}, pal.leafBottomEdge, 0)
						})
					}
				}
			}

			p.Fill(ui.Rect{X: card.X, Y: seam - 0.9*u, W: card.W, H: 1.8 * u}, pal.seamDark, 0)
			p.Fill(ui.Rect{X: card.X, Y: seam + 0.9*u, W: card.W, H: 0.8 * u}, pal.seamLight, 0)
			p.Stroke(card, pal.cardBorder, radius, 1*u)
		})

		pinR := tileW * 0.042
		for _, px := range []float32{card.X + pinR + 0.8*u, card.X + card.W - pinR - 0.8*u} {
			var pin ui.Path
			pin.Circle(px, seam, pinR)
			p.FillPath(&pin, pal.pinFill)
			var edge ui.Path
			edge.Circle(px, seam, pinR)
			p.StrokePath(&edge, 0.8*u, pal.pinEdge)
		}
	}

	colonX := xs[1] + tileW + colonGap/2
	dotR := tileW * 0.085
	for _, cy := range []float32{top + tileH*0.34, top + tileH*0.66} {
		var rim ui.Path
		rim.Circle(colonX, cy, dotR*1.45)
		p.FillPath(&rim, pal.colonRim)
		var halo ui.Path
		halo.Circle(colonX, cy, dotR*1.9)
		p.StrokePath(&halo, 1.0*u, pal.colonHalo)
		var dot ui.Path
		dot.Circle(colonX, cy, dotR)
		p.FillPath(&dot, pal.colonDot)
	}

	badgeRect, dateSpan := flipBadgeLayout(r, now, hour12, lang, pal)
	p.Fill(badgeRect, pal.badgeBg, badgeRect.H/2)
	p.Stroke(badgeRect, pal.badgeBorder, badgeRect.H/2, max(1*u, 0.8))
	drawCenteredSpan(p, badgeRect.X+badgeRect.W/2, badgeRect.Y+badgeRect.H/2, dateSpan)
}

func flipBadgeLayout(r ui.Rect, now time.Time, hour12 bool, lang Lang, pal flipTheme) (ui.Rect, ui.Span) {
	contentW := r.W * 0.90
	g := contentW * 0.018
	colonGap := contentW * 0.085
	tileW := (contentW - 2*g - colonGap) / 4
	tileH := tileW * 1.70
	blockH := tileH + flipDateGap + flipBadgeHeight
	top := r.Y + (r.H-blockH)/2
	dateSpan := ui.Span{
		Text:          flipBadgeTextLang(now, hour12, lang),
		Font:          "SF Pro Text, Segoe UI, Helvetica Neue, Arial",
		Size:          flipDateFontSize,
		Weight:        600,
		LetterSpacing: flipDateSpacing,
		Color:         pal.badgeText,
	}
	dw, _ := centeredSpanSize(dateSpan)
	badgeW := dw + 18
	return ui.Rect{X: r.X + (r.W-badgeW)/2, Y: top + tileH + flipDateGap, W: badgeW, H: flipBadgeHeight}, dateSpan
}
