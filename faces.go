package main

import (
	"fmt"
	"global-clock/clock"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	faceClassic = iota
	faceHandwritten
	faceFlip
	faceScript
	faceIOS
	faceIOS26
	faceRiso
	facePixel
	faceCount
)

var faceNames = [faceCount]string{"classic", "handwritten", "flip", "script", "ios", "ios26", "riso", "pixel"}

type faceAnim struct {
	Active   bool
	Progress float32
	From     string
}

func faceByName(name string) (int, bool) {
	for i, n := range faceNames {
		if strings.EqualFold(name, n) {
			return i, true
		}
	}
	return faceClassic, false
}

const handFont = "Segoe Script, Ink Free, Bradley Hand, Marker Felt, Noteworthy, Snell Roundhand"

const scriptProbeSize = 100

const (
	faceMargin = 10

	tickOuterInset  = 9
	minorTickLength = 6
	minorTickWidth  = 1.5
	majorTickLength = 11
	majorTickWidth  = 3

	numeralRadiusFraction = 0.72
	numeralSize           = 22

	hourLengthFraction   = 0.48
	hourWidth            = 7
	minuteLengthFraction = 0.68
	minuteWidth          = 5
	secondLengthFraction = 0.76
	secondWidth          = 2
	handTailFraction     = 0.12
	secondTailFraction   = 0.18

	hubRadius       = 5
	secondPinRadius = 2.5
	secondPinWidth  = 1.5
)

var (
	faceColor      = ui.Hex("#f7f2e8")
	ringColor      = ui.Hex("#26241f")
	tickMajorColor = ui.Hex("#3a372f")
	tickMinorColor = ui.Hex("#8a8374")
	numeralColor   = ui.Hex("#26241f")
	handColor      = ui.Hex("#26241f")
	secondColor    = ui.Hex("#c73e3a")
	shadowColor    = ui.RGBA(0, 0, 0, 0.18)
)

type facePalette struct {
	face, ring, tickMajor, tickMinor, numeral, hand, second, shadow ui.Color
}

func classicPalette(dark bool) facePalette {
	if dark {
		return facePalette{
			face:      ui.Hex("#23211c"),
			ring:      ui.Hex("#e8e1d1"),
			tickMajor: ui.Hex("#cfc7b6"),
			tickMinor: ui.Hex("#7f7768"),
			numeral:   ui.Hex("#efe8d8"),
			hand:      ui.Hex("#efe8d8"),
			second:    ui.Hex("#e0645f"),
			shadow:    ui.RGBA(0, 0, 0, 0.42),
		}
	}
	return facePalette{
		faceColor,
		ringColor,
		tickMajorColor,
		tickMinorColor,
		numeralColor,
		handColor,
		secondColor,
		shadowColor,
	}
}

func handwrittenPalette(dark bool) facePalette {
	if dark {
		return facePalette{
			face:      ui.Hex("#262520"),
			ring:      ui.Hex("#e9e2d2"),
			tickMajor: ui.Hex("#d5cebd"),
			tickMinor: ui.Hex("#8a8374"),
			numeral:   ui.Hex("#f0eadc"),
			hand:      ui.Hex("#f0eadc"),
			second:    ui.Hex("#e0645f"),
			shadow:    ui.RGBA(0, 0, 0, 0.42),
		}
	}
	return facePalette{
		face:      ui.Hex("#fbf5e6"),
		ring:      ui.Hex("#2f2b25"),
		tickMajor: ui.Hex("#3a352e"),
		tickMinor: ui.Hex("#8a8171"),
		numeral:   ui.Hex("#2f2b25"),
		hand:      ui.Hex("#2f2b25"),
		second:    ui.Hex("#c8403a"),
		shadow:    ui.RGBA(0, 0, 0, 0.18),
	}
}

func smoothstep(edge0, edge1, x float32) float32 {
	if edge1 <= edge0 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := min(max((x-edge0)/(edge1-edge0), 0), 1)
	return t * t * (3 - 2*t)
}

func faceMinorTickFade(faceR float32) float32 {
	return smoothstep(66, 92, faceR)
}

func fadedColor(c ui.Color, alpha float32) ui.Color {
	if alpha >= 1 {
		return c
	}
	return c.Alpha(alpha)
}

func faceMetrics(r ui.Rect) (cx, cy, faceR, unit float32) {
	cx = r.X + r.W/2
	cy = r.Y + r.H/2
	faceR = min(r.W, r.H)/2 - faceMargin
	if faceR < 1 {
		faceR = 1
	}
	unit = faceR / 130
	return
}

type faceTransition struct {
	Active    bool
	Progress  float32
	HandsFrom clock.Hands
	TextFrom  string
	FromZone  int
}

func handsFor(t time.Time, hour12 bool) clock.Hands {
	if hour12 {
		return clock.HandsOf(t)
	}
	return clock.HandsOf24(t)
}

func drawFace(p *ui.Painter, r ui.Rect, face int, dark, hour12 bool, now time.Time, hands clock.Hands, anim faceAnim, lang Lang, trans faceTransition, handFamily string, scriptColor string, risoColor string, topInset float32, fill scriptInkFill, pointer risoPointer, pixel *pixelFaceState) {
	switch face {
	case faceHandwritten:
		drawHandwrittenFace(p, r, hands, dark, hour12, handFamily)
	case faceFlip:
		drawFlipFace(p, r, now, anim, hour12, lang, dark)
	case faceScript:
		drawScriptFace(p, r, now, trans, dark, hour12, lang, handFamily, scriptColor, topInset, fill)
	case faceIOS:
		drawIOSFace(p, r, now, dark)
	case faceIOS26:
		drawIOS26Face(p, r, now, dark)
	case faceRiso:
		drawRisoFace(p, r, now, dark, risoColor, pointer)
	case facePixel:
		drawPixelFace(p, r, now, hour12, lang, pixel)
	default:
		drawClassicFace(p, r, hands, dark, hour12)
	}
}

func scriptTimeText(t time.Time, hour12 bool, lang Lang) string {
	if !hour12 {
		return t.Format("15:04")
	}
	h := t.Hour()
	start := "AM"
	if h >= 12 {
		start = "PM"
	}
	h %= 12
	if h == 0 {
		h = 12
	}
	if lang.code() == langZH {
		return fmt.Sprintf("%d:%02d", h, t.Minute())
	}
	return fmt.Sprintf("%d:%02d %s", h, t.Minute(), start)
}

func fitScriptSize(pw, ph, maxW, maxH float32) float32 {
	if pw <= 0 || ph <= 0 {
		return scriptProbeSize
	}
	return scriptProbeSize * min(maxW/pw, maxH/ph)
}

func drawScriptFace(p *ui.Painter, r ui.Rect, now time.Time, trans faceTransition, dark, hour12 bool, lang Lang, handFamily string, scriptColor string, topInset float32, fill scriptInkFill) {
	kind := scriptInkKind(scriptColor)
	preset, _ := scriptInkPresetFor(scriptColor)
	ink := resolveScriptInk(scriptColor, dark)
	_, _, faceR, _ := faceMetrics(r)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2 - topInset/2
	text := scriptTimeText(now, hour12, lang)
	spanFor := func(s string, size float32, color ui.Color) ui.Span {
		return ui.Span{Text: s, Font: handFamily, Size: size, Weight: 600, Color: color}
	}
	pw, ph := centeredSpanSize(spanFor(text, scriptProbeSize, ink))
	size := fitScriptSize(pw, ph, r.W*0.94, r.H*0.80)
	drawAt := func(s string, alpha, dy float32) {
		if alpha <= 0.001 || s == "" {
			return
		}
		offset := scriptInkOffsetRatio(s, handFamily, 600) * size
		if fill.present() {
			drawImageScriptSpan(p, cx-offset, cy+dy, spanFor(s, size, ui.RGB(255, 255, 255)), fill, alpha)
			return
		}
		switch kind {
		case scriptInkKindGradient:
			span := spanFor(s, size, ui.RGB(255, 255, 255))
			drawGradientScriptSpan(p, cx-offset, cy+dy, span, preset, alpha)
		case scriptInkKindGlass:
			span := spanFor(s, size, ui.RGBA(255, 255, 255, alpha))
			drawCenteredSpan(p, cx-offset, cy+dy, span)
		default:
			span := spanFor(s, size, ink.Alpha(alpha))
			drawCenteredSpan(p, cx-offset, cy+dy, span)
		}
	}
	if trans.Active && trans.TextFrom != "" && trans.TextFrom != text {
		prog := trans.Progress
		if prog < 0 {
			prog = 0
		}
		if prog > 1 {
			prog = 1
		}
		shift := faceR * 0.30
		drawAt(trans.TextFrom, 1-prog, -shift*prog)
		drawAt(text, prog, shift*(1-prog))
		return
	}
	drawAt(text, 1, 0)
}

func drawClassicFace(p *ui.Painter, r ui.Rect, hands clock.Hands, dark, hour12 bool) {
	pal := classicPalette(dark)
	cx, cy, faceR, u := faceMetrics(r)

	p.Shadow(ui.Rect{X: cx - faceR, Y: cy - faceR, W: 2 * faceR, H: 2 * faceR},
		faceR, 0, 3*u, 12*u, 0, pal.shadow)
	var face ui.Path
	face.Circle(cx, cy, faceR)
	p.FillPath(&face, pal.face)
	p.StrokePath(&face, max(2*u, 1.3), pal.ring)

	minorFade := faceMinorTickFade(faceR)
	tickOuter := faceR - tickOuterInset*u
	for _, tick := range clock.Ticks() {
		length, width, color := minorTickLength*u, max(minorTickWidth*u, 1.0), pal.tickMinor
		if tick.Major {
			length, width, color = max(majorTickLength*u, 3), max(majorTickWidth*u, 1.8), pal.tickMajor
		} else {
			if minorFade <= 0.01 {
				continue
			}
			length *= minorFade
			color = fadedColor(color, minorFade)
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, color)
	}

	numeralRadius := faceR * numeralRadiusFraction
	numeralCount := 12
	numeralStep := math.Pi / 6
	numeralLabelSize := max(numeralSize*u, 9)
	oddFade := float32(1)
	thirdFade := float32(1)
	if !hour12 {
		numeralRadius = faceR * 0.74
		numeralCount = 24
		numeralStep = math.Pi / 12
		numeralLabelSize = max(13*u, 9)
		oddFade = smoothstep(78, 96, faceR)
		thirdFade = smoothstep(58, 74, faceR)
	}
	for n := 1; n <= numeralCount; n++ {
		alpha := float32(1)
		if n%2 == 1 {
			alpha *= oddFade
		}
		if n%3 != 0 {
			alpha *= thirdFade
		}
		if alpha <= 0.01 {
			continue
		}
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*numeralStep, float64(numeralRadius))
		w, h := p.MeasureText(0, ui.Span{Text: label, Size: numeralLabelSize})
		p.Text(float32(x)-w/2, float32(y)-h/2, label, numeralLabelSize, fadedColor(pal.numeral, alpha))
	}

	drawHand(p, cx, cy, hands.Hour, faceR*hourLengthFraction, max(hourWidth*u, 2.6), pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Minute, faceR*minuteLengthFraction, max(minuteWidth*u, 1.9), pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Second, faceR*secondLengthFraction, max(secondWidth*u, 1.1), pal.second, secondTailFraction)

	var hub ui.Path
	hub.Circle(cx, cy, max(hubRadius*u, 2.0))
	p.FillPath(&hub, pal.hand)

	var pin ui.Path
	pin.Circle(cx, cy, max(secondPinRadius*u, 1.3))
	p.StrokePath(&pin, max(secondPinWidth*u, 1.0), pal.second)
}

func drawHand(p *ui.Painter, cx, cy float32, angle float64, length, width float32, color ui.Color, tailFraction float64) {
	x0, y0 := clock.Endpoint(float64(cx), float64(cy), angle, -float64(length)*tailFraction)
	x1, y1 := clock.Endpoint(float64(cx), float64(cy), angle, float64(length))
	p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, color)
}

func iosPalette(dark bool) facePalette {
	if dark {
		return facePalette{
			face:    ui.Hex("#3a3a3c"),
			ring:    ui.Hex("#2c2c2e"),
			numeral: ui.Hex("#f5f5f7"),
			hand:    ui.Hex("#f5f5f7"),
			second:  ui.Hex("#ffcc51"),
			shadow:  ui.RGBA(0, 0, 0, 0.5),
		}
	}
	return facePalette{
		face:    ui.Hex("#f5f5f8"),
		ring:    ui.Hex("#1c1c1e"),
		numeral: ui.Hex("#1c1c1e"),
		hand:    ui.Hex("#1c1c1e"),
		second:  ui.Hex("#ff9500"),
		shadow:  ui.RGBA(0, 0, 0, 0.35),
	}
}

func ios26Palette(dark bool) facePalette {
	if dark {
		return facePalette{
			face:    ui.Hex("#1c1c1e"),
			ring:    ui.Hex("#98989d"),
			numeral: ui.Hex("#f5f5f7"),
			hand:    ui.Hex("#f5f5f7"),
			second:  ui.Hex("#ff9500"),
			shadow:  ui.RGBA(0, 0, 0, 0.5),
		}
	}
	return facePalette{
		face:    ui.Hex("#f5f5f7"),
		ring:    ui.Hex("#6d6d70"),
		numeral: ui.Hex("#2c2c2e"),
		hand:    ui.Hex("#0a0a0a"),
		second:  ui.Hex("#ff9500"),
		shadow:  ui.RGBA(0, 0, 0, 0.30),
	}
}

func iosIconSquare(r ui.Rect) (ui.Rect, float32) {
	side := max(min(r.W, r.H)-8, 2)
	sq := ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
	return sq, max(side*0.2237, 2)
}

func iosDialRadius(side float32) float32 {
	return side * 0.412
}

func drawIOSFace(p *ui.Painter, r ui.Rect, now time.Time, dark bool) {
	pal := iosPalette(dark)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	sq, corner := iosIconSquare(r)
	dialR := iosDialRadius(sq.W)
	u := dialR / 130
	shadowFade := smoothstep(70, 90, dialR)

	p.Shadow(sq, corner, 0, 3*u, 14*u, 0, pal.shadow)
	p.Fill(sq, ui.Hex("#050505"), corner)

	var dial ui.Path
	dial.Circle(cx, cy, dialR)
	p.FillPath(&dial, pal.face)
	var edge ui.Path
	edge.Circle(cx, cy, dialR-max(2.5*u, 1.2))
	edgeColor := ui.Hex("#e3e3e6")
	if dark {
		edgeColor = ui.Hex("#47474a")
	}
	p.StrokePath(&edge, max(4.5*u, 1.6), edgeColor)

	numeralRadius := dialR * 0.848
	numeralLabelSize := max(37.5*u, 10)
	for n := 1; n <= 12; n++ {
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*(math.Pi/6), float64(numeralRadius))
		span := ui.Span{Text: label, Size: numeralLabelSize, Weight: 500, Color: pal.numeral}
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}

	hands := clock.HandsOfSmooth(now)
	hourLength, hourWidth := dialR*0.54, max(10.4*u, 2.8)
	minuteLength, minuteWidth := dialR*0.90, max(10.4*u, 2.8)
	secondLength, secondWidth := dialR*0.93, max(3.4*u, 1.2)
	shadow := ui.RGBA(28, 28, 30, 0.40*shadowFade)
	if shadowFade > 0.02 {
		drawIOSHandShadow(p, cx, cy, hands.Hour, hourLength, hourWidth, 0.10, 1.2*u, 2.2*u, 3*u, shadow)
		drawIOSHandShadow(p, cx, cy, hands.Minute, minuteLength, minuteWidth, 0.07, 1.2*u, 2.2*u, 3*u, shadow)
		drawIOSHandShadow(p, cx, cy, hands.Second, secondLength, secondWidth, 0.145, 1*u, 1.8*u, 2*u, ui.RGBA(28, 28, 30, 0.30*shadowFade))
	}
	drawHand(p, cx, cy, hands.Hour, hourLength, hourWidth, pal.hand, 0.10)
	drawHand(p, cx, cy, hands.Minute, minuteLength, minuteWidth, pal.hand, 0.07)

	var hub ui.Path
	hub.Circle(cx, cy, max(5.5*u, 2.4))
	p.FillPath(&hub, pal.ring)

	drawHand(p, cx, cy, hands.Second, secondLength, secondWidth, pal.second, 0.145)

	var dot ui.Path
	dot.Circle(cx, cy, max(3.4*u, 1.6))
	p.FillPath(&dot, pal.second)
	var pin ui.Path
	pin.Circle(cx, cy, max(1.7*u, 0.9))
	pinColor := ui.Hex("#868688")
	if dark {
		pinColor = ui.Hex("#1c1c1e")
	}
	p.FillPath(&pin, pinColor)
}

func drawIOS26Face(p *ui.Painter, r ui.Rect, now time.Time, dark bool) {
	pal := ios26Palette(dark)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	sq, corner := iosIconSquare(r)
	side := sq.W
	u := side / 290
	shadowFade := smoothstep(100, 160, side)

	p.Shadow(sq, corner, 0, 3*u, 14*u, 0, pal.shadow)
	p.Fill(sq, pal.face, corner)
	inset := max(2.5*u, 1.2)
	edgeColor := ui.Hex("#e3e3e6")
	if dark {
		edgeColor = ui.Hex("#2e2e30")
	}
	p.Stroke(ui.Rect{X: sq.X + inset, Y: sq.Y + inset, W: sq.W - 2*inset, H: sq.H - 2*inset}, edgeColor, corner-inset, max(2.5*u, 1.2))

	half := float64(side)/2 - 0.025*float64(side)
	tickR := max(float64(corner)-0.025*float64(side), 2)
	fcx, fcy := float64(cx), float64(cy)
	for i := 0; i < 60; i++ {
		angle := float64(i) * (math.Pi / 30)
		reach := rayHitBorder(half, tickR, angle)
		length, width := 0.04*float64(side), max(0.009*float64(side), 1.0)
		if i%5 == 0 {
			length, width = 0.078*float64(side), max(0.014*float64(side), 1.8)
		}
		x0, y0 := clock.Endpoint(fcx, fcy, angle, reach)
		x1, y1 := clock.Endpoint(fcx, fcy, angle, reach-length)
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, float32(width), pal.ring)
	}

	numeralRadius := float64(side) * 0.2825
	numeralLabelSize := max(31*u, 9)
	for _, n := range []int{12, 3, 6, 9} {
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*(math.Pi/6), numeralRadius)
		span := ui.Span{Text: label, Size: numeralLabelSize, Weight: 500, Color: pal.numeral}
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}

	hands := clock.HandsOfSmooth(now)
	hourLength, hourWidth := side*0.25, max(0.032*side, 2.8)
	minuteLength, minuteWidth := side*0.39, max(0.032*side, 2.8)
	secondLength, secondWidth := side*0.425, max(0.012*side, 1.2)
	shadow := ui.RGBA(28, 28, 30, 0.40*shadowFade)
	if shadowFade > 0.02 {
		drawIOSHandShadow(p, cx, cy, hands.Hour, hourLength, hourWidth, 0.06, 0.004*side, 0.008*side, 0.011*side, shadow)
		drawIOSHandShadow(p, cx, cy, hands.Minute, minuteLength, minuteWidth, 0.05, 0.004*side, 0.008*side, 0.011*side, shadow)
		drawIOSHandShadow(p, cx, cy, hands.Second, secondLength, secondWidth, 0.17, 0.003*side, 0.006*side, 0.007*side, ui.RGBA(28, 28, 30, 0.30*shadowFade))
	}
	drawHand(p, cx, cy, hands.Hour, hourLength, hourWidth, pal.hand, 0.06)
	drawHand(p, cx, cy, hands.Minute, minuteLength, minuteWidth, pal.hand, 0.05)

	var hub ui.Path
	hub.Circle(cx, cy, max(0.016*side, 1.6))
	p.FillPath(&hub, pal.second)

	drawHand(p, cx, cy, hands.Second, secondLength, secondWidth, pal.second, 0.17)

	var hole ui.Path
	hole.Circle(cx, cy, max(0.008*side, 0.9))
	p.FillPath(&hole, pal.face)
	var pin ui.Path
	pin.Circle(cx, cy, max(0.005*side, 0.7))
	p.FillPath(&pin, pal.hand)
}

func drawIOSHandShadow(p *ui.Painter, cx, cy float32, angle float64, length, width float32, tailFraction float64, dx, dy, blur float32, color ui.Color) {
	if length <= 0 {
		return
	}
	c, s := float32(math.Cos(angle)), float32(math.Sin(angle))
	p.Transform(ui.Rotation(float32(angle*180/math.Pi)), cx, cy, func() {
		hr := ui.Rect{X: cx - width/2, Y: cy - length, W: width, H: length + float32(tailFraction)*length}
		p.Shadow(hr, width/2, dx*c+dy*s, -dx*s+dy*c, blur, 0, color)
	})
}

func drawHandwrittenFace(p *ui.Painter, r ui.Rect, hands clock.Hands, dark, hour12 bool, handFamily string) {
	pal := handwrittenPalette(dark)
	cx, cy, faceR, u := faceMetrics(r)

	p.Shadow(ui.Rect{X: cx - faceR, Y: cy - faceR, W: 2 * faceR, H: 2 * faceR},
		faceR, 0, 3*u, 12*u, 0, pal.shadow)
	var face ui.Path
	face.Circle(cx, cy, faceR)
	p.FillPath(&face, pal.face)

	var ring ui.Path
	const ringSteps = 72
	wobbleScale := smoothstep(60, 110, faceR)
	for i := 0; i <= ringSteps; i++ {
		a := 2 * math.Pi * float64(i) / ringSteps
		wobble := faceR * 0.004 * wobbleScale * float32(math.Sin(3*a+0.7)+0.6*math.Sin(7*a+1.3))
		rr := faceR + wobble - 1.5*u
		x := cx + float32(math.Sin(a))*rr
		y := cy - float32(math.Cos(a))*rr
		if i == 0 {
			ring.MoveTo(x, y)
		} else {
			ring.LineTo(x, y)
		}
	}
	ring.Close()
	p.StrokePath(&ring, max(2.1*u, 1.4), pal.ring)

	minorFade := faceMinorTickFade(faceR)
	tickOuter := faceR - (tickOuterInset+1)*u
	for i, tick := range clock.Ticks() {
		angle := tick.Angle + 0.008*math.Sin(float64(i)*1.7)
		length := minorTickLength * u
		width := max(1.35*u, 1.0)
		color := pal.tickMinor
		if tick.Major {
			length, width, color = max((majorTickLength+0.5)*u, 3), max(2.5*u, 1.8), pal.tickMajor
		} else {
			if minorFade <= 0.01 {
				continue
			}
			length *= minorFade
			color = fadedColor(color, minorFade)
		}
		if i%2 == 0 {
			length *= 0.94
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), angle, float64(tickOuter-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), angle, float64(tickOuter))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, color)
	}

	numeralRadius := faceR * 0.72
	numeralCount := 12
	numeralStep := math.Pi / 6
	numeralLabelSize := max(24*u, 10)
	oddFade := float32(1)
	thirdFade := float32(1)
	if !hour12 {
		numeralRadius = faceR * 0.74
		numeralCount = 24
		numeralStep = math.Pi / 12
		numeralLabelSize = max(15*u, 9)
		oddFade = smoothstep(78, 96, faceR)
		thirdFade = smoothstep(58, 74, faceR)
	}
	for n := 1; n <= numeralCount; n++ {
		alpha := float32(1)
		if n%2 == 1 {
			alpha *= oddFade
		}
		if n%3 != 0 {
			alpha *= thirdFade
		}
		if alpha <= 0.01 {
			continue
		}
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*numeralStep, float64(numeralRadius))
		span := ui.Span{Text: label, Font: handFamily, Size: numeralLabelSize, Weight: 600, Color: fadedColor(pal.numeral, alpha)}
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}

	drawHand(p, cx, cy, hands.Hour, faceR*hourLengthFraction, max(hourWidth*1.1*u, 2.8), pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Minute, faceR*minuteLengthFraction, max(minuteWidth*1.15*u, 2.0), pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Second, faceR*secondLengthFraction, max(secondWidth*1.1*u, 1.1), pal.second, secondTailFraction)

	var hub ui.Path
	hub.Circle(cx, cy, max(hubRadius*0.95*u, 2.0))
	p.FillPath(&hub, pal.hand)

	var pin ui.Path
	pin.Circle(cx, cy, max(secondPinRadius*u, 1.3))
	p.StrokePath(&pin, max(secondPinWidth*u, 1.0), pal.second)
}

func rayHitBorder(h, r, theta float64) float64 {
	sn, cs := math.Sin(theta), math.Cos(theta)
	if math.Abs(sn) > math.Abs(cs) {
		rho := h / math.Abs(sn)
		if math.Abs(-cs*rho) <= h-r+0.001 {
			return rho
		}
	} else {
		rho := h / math.Abs(cs)
		if math.Abs(sn*rho) <= h-r+0.001 {
			return rho
		}
	}
	ccx := math.Copysign(h-r, sn)
	ccy := math.Copysign(h-r, -cs)
	dot := sn*ccx + (-cs)*ccy
	disc := dot*dot - (ccx*ccx + ccy*ccy - r*r)
	if disc < 0 {
		return h
	}
	return dot + math.Sqrt(disc)
}
