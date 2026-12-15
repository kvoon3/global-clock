package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const (
	faceClassic = iota
	faceHandwritten
	faceFlip
	faceScript
	faceCount
)

var faceNames = [faceCount]string{"classic", "handwritten", "flip", "script"}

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

func drawFace(p *ui.Painter, r ui.Rect, face int, dark, hour12 bool, now time.Time, hands clock.Hands, anim faceAnim, lang Lang, trans faceTransition, handFamily string, topInset float32) {
	switch face {
	case faceHandwritten:
		drawHandwrittenFace(p, r, hands, dark, hour12, handFamily)
	case faceFlip:
		drawFlipFace(p, r, now, anim, hour12, lang, dark)
	case faceScript:
		drawScriptFace(p, r, now, trans, dark, hour12, lang, handFamily, topInset)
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
	zhStart := "上午"
	if h >= 12 {
		start = "PM"
		zhStart = "下午"
	}
	h %= 12
	if h == 0 {
		h = 12
	}
	if lang.code() == langZH {
		return fmt.Sprintf("%s%d:%02d", zhStart, h, t.Minute())
	}
	return fmt.Sprintf("%d:%02d %s", h, t.Minute(), start)
}

func drawScriptFace(p *ui.Painter, r ui.Rect, now time.Time, trans faceTransition, dark, hour12 bool, lang Lang, handFamily string, topInset float32) {
	pal := handwrittenPalette(dark)
	_, _, faceR, _ := faceMetrics(r)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2 - topInset/2
	text := scriptTimeText(now, hour12, lang)
	spanFor := func(s string, size float32, color ui.Color) ui.Span {
		return ui.Span{Text: s, Font: handFamily, Size: size, Weight: 600, Color: color}
	}
	const probeSize = 100
	pw, ph := centeredSpanSize(spanFor(text, probeSize, pal.hand))
	size := float32(probeSize)
	maxW := r.W * 0.94
	maxH := r.H * 0.80
	if pw > maxW {
		size *= maxW / pw
	}
	if ph > maxH {
		size *= maxH / ph
	}
	drawAt := func(s string, alpha, dy float32) {
		if alpha <= 0.001 || s == "" {
			return
		}
		span := spanFor(s, size, pal.hand.Alpha(alpha))
		drawCenteredSpan(p, cx, cy+dy, span)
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
	p.StrokePath(&face, 2*u, pal.ring)

	tickOuter := faceR - tickOuterInset*u
	for _, tick := range clock.Ticks() {
		length, width, color := minorTickLength*u, minorTickWidth*u, pal.tickMinor
		if tick.Major {
			length, width, color = majorTickLength*u, majorTickWidth*u, pal.tickMajor
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, color)
	}

	numeralRadius := faceR * numeralRadiusFraction
	numeralCount := 12
	numeralStep := math.Pi / 6
	numeralLabelSize := float32(numeralSize) * u
	if !hour12 {
		numeralRadius = faceR * 0.74
		numeralCount = 24
		numeralStep = math.Pi / 12
		numeralLabelSize = 13 * u
	}
	for n := 1; n <= numeralCount; n++ {
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*numeralStep, float64(numeralRadius))
		w, h := p.MeasureText(0, ui.Span{Text: label, Size: numeralLabelSize})
		p.Text(float32(x)-w/2, float32(y)-h/2, label, numeralLabelSize, pal.numeral)
	}

	drawHand(p, cx, cy, hands.Hour, faceR*hourLengthFraction, hourWidth*u, pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Minute, faceR*minuteLengthFraction, minuteWidth*u, pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Second, faceR*secondLengthFraction, secondWidth*u, pal.second, secondTailFraction)

	var hub ui.Path
	hub.Circle(cx, cy, hubRadius*u)
	p.FillPath(&hub, pal.hand)

	var pin ui.Path
	pin.Circle(cx, cy, secondPinRadius*u)
	p.StrokePath(&pin, secondPinWidth*u, pal.second)
}

func drawHand(p *ui.Painter, cx, cy float32, angle float64, length, width float32, color ui.Color, tailFraction float64) {
	x0, y0 := clock.Endpoint(float64(cx), float64(cy), angle, -float64(length)*tailFraction)
	x1, y1 := clock.Endpoint(float64(cx), float64(cy), angle, float64(length))
	p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, color)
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
	for i := 0; i <= ringSteps; i++ {
		a := 2 * math.Pi * float64(i) / ringSteps
		wobble := faceR * 0.004 * float32(math.Sin(3*a+0.7)+0.6*math.Sin(7*a+1.3))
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
	p.StrokePath(&ring, 2.1*u, pal.ring)

	tickOuter := faceR - (tickOuterInset+1)*u
	for i, tick := range clock.Ticks() {
		angle := tick.Angle + 0.008*math.Sin(float64(i)*1.7)
		length := minorTickLength * u
		width := 1.35 * u
		color := pal.tickMinor
		if tick.Major {
			length, width, color = (majorTickLength+0.5)*u, 2.5*u, pal.tickMajor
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
	numeralLabelSize := 24 * u
	if !hour12 {
		numeralRadius = faceR * 0.74
		numeralCount = 24
		numeralStep = math.Pi / 12
		numeralLabelSize = 15 * u
	}
	for n := 1; n <= numeralCount; n++ {
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*numeralStep, float64(numeralRadius))
		span := ui.Span{Text: label, Font: handFamily, Size: numeralLabelSize, Weight: 600, Color: pal.numeral}
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}

	drawHand(p, cx, cy, hands.Hour, faceR*hourLengthFraction, hourWidth*1.1*u, pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Minute, faceR*minuteLengthFraction, minuteWidth*1.15*u, pal.hand, handTailFraction)
	drawHand(p, cx, cy, hands.Second, faceR*secondLengthFraction, secondWidth*1.1*u, pal.second, secondTailFraction)

	var hub ui.Path
	hub.Circle(cx, cy, hubRadius*0.95*u)
	p.FillPath(&hub, pal.hand)

	var pin ui.Path
	pin.Circle(cx, cy, secondPinRadius*u)
	p.StrokePath(&pin, secondPinWidth*u, pal.second)
}
