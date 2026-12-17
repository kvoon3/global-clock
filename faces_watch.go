package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const (
	watchDigitAspect    = 0.844
	watchGlyphUnitWidth = 0.72
)

var numeralsDuoDigit = ui.Hex("#8f94ea")

type watchPt struct {
	x, y, r float32
}

const (
	watchCornerBig  = 0.19
	watchCornerStep = 0.06
	watchCornerTip  = 0.08
)

var watchDigits = map[rune][]watchPt{
	'1': {{0.265, 0, 0.095}, {0.455, 0, 0.095}, {0.455, 1, 0.095}, {0.265, 1, 0.095}},
	'2': {{0, 0.19, 0}, {0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 0.595, watchCornerStep}, {0.19, 0.595, 0}, {0.19, 0.81, 0}, {0.72, 0.81, watchCornerBig}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}, {0, 0.405, watchCornerBig}, {0.53, 0.405, 0}, {0.53, 0.19, 0}},
	'3': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}, {0, 0.81, 0}, {0.53, 0.81, 0}, {0.53, 0.595, 0}, {0.10, 0.595, watchCornerTip}, {0.10, 0.405, watchCornerTip}, {0.53, 0.405, 0}, {0.53, 0.19, 0}, {0, 0.19, 0}},
	'4': {{0, 0, watchCornerBig}, {0.19, 0, 0}, {0.19, 0.405, 0}, {0.53, 0.405, 0}, {0.53, 0, 0}, {0.72, 0, watchCornerBig}, {0.72, 1, watchCornerBig}, {0.53, 1, 0}, {0.53, 0.595, 0}, {0, 0.595, watchCornerBig}},
	'5': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 0.19, 0}, {0.19, 0.19, 0}, {0.19, 0.405, 0}, {0.72, 0.405, watchCornerStep}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}, {0, 0.81, 0}, {0.53, 0.81, 0}, {0.53, 0.595, 0}, {0, 0.595, watchCornerStep}},
	'6': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 0.19, 0}, {0.19, 0.19, 0}, {0.19, 0.405, 0}, {0.72, 0.405, watchCornerStep}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}},
	'7': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 1, watchCornerBig}, {0.53, 1, 0}, {0.53, 0.19, 0}, {0, 0.19, 0}},
	'9': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}, {0, 0.79, 0}, {0.055, 0.79, 0}, {0.055, 0.595, 0}, {0, 0.595, watchCornerStep}},
}

func watchTile(r ui.Rect) (ui.Rect, float32) {
	const inset = 6
	side := max(min(r.W, r.H)-2*inset, 2)
	tile := ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
	return tile, side * 0.16
}

func appendRoundedRect(path *ui.Path, x, y, w, h, r float32) {
	r = min(r, w/2, h/2)
	const k = 0.5523
	path.MoveTo(x+r, y)
	path.LineTo(x+w-r, y)
	path.CubeTo(x+w-r*(1-k), y, x+w, y+r*(1-k), x+w, y+r)
	path.LineTo(x+w, y+h-r)
	path.CubeTo(x+w, y+h-r*(1-k), x+w-r*(1-k), y+h, x+w-r, y+h)
	path.LineTo(x+r, y+h)
	path.CubeTo(x+r*(1-k), y+h, x, y+h-r*(1-k), x, y+h-r)
	path.LineTo(x, y+r)
	path.CubeTo(x, y+r*(1-k), x+r*(1-k), y, x+r, y)
	path.Close()
}

func appendWatchRing(path *ui.Path, ox, oy, s, sx float32, pts []watchPt) {
	const k = 0.5523
	n := len(pts)
	for i := range pts {
		cur := pts[i]
		prev := pts[(i+n-1)%n]
		next := pts[(i+1)%n]
		cx := ox + cur.x*sx
		cy := oy + cur.y*s
		inX, inY := cx-(ox+prev.x*sx), cy-(oy+prev.y*s)
		outX, outY := (ox+next.x*sx)-cx, (oy+next.y*s)-cy
		inLen := float32(math.Hypot(float64(inX), float64(inY)))
		outLen := float32(math.Hypot(float64(outX), float64(outY)))
		if inLen < 0.0001 || outLen < 0.0001 {
			continue
		}
		r := min(cur.r*s, inLen/2, outLen/2)
		ax, ay := cx-inX/inLen*r, cy-inY/inLen*r
		bx, by := cx+outX/outLen*r, cy+outY/outLen*r
		if i == 0 {
			path.MoveTo(ax, ay)
		} else {
			path.LineTo(ax, ay)
		}
		if r > 0.01 {
			path.CubeTo(cx-inX/inLen*r*(1-k), cy-inY/inLen*r*(1-k), cx+outX/outLen*r*(1-k), cy+outY/outLen*r*(1-k), bx, by)
		} else {
			path.LineTo(cx, cy)
		}
	}
	path.Close()
}

func drawWatchDigit(p *ui.Painter, d rune, cx, cy, cw, ch, aspect float32, slit bool, color ui.Color) {
	gh := ch
	gw := aspect * gh
	if gw > cw {
		gw = cw
		gh = gw / aspect
	}
	gx := cx + (cw-gw)/2
	gy := cy + (ch-gh)/2
	if d == '0' || d == '6' || d == '8' || d == '9' {
		var path ui.Path
		path.FillRule(ui.EvenOdd)
		if d == '6' || d == '9' {
			appendWatchRing(&path, gx, gy, gh, gw/watchGlyphUnitWidth, watchDigits[d])
		} else {
			appendRoundedRect(&path, gx, gy, gw, gh, gh*watchCornerBig)
		}
		if slit {
			appendSlitCounter(&path, d, gx, gy, gw, gh)
		} else {
			appendCounters(&path, d, gx, gy, gw, gh)
		}
		p.FillPath(&path, color)
		return
	}
	pts, ok := watchDigits[d]
	if !ok {
		return
	}
	var path ui.Path
	appendWatchRing(&path, gx, gy, gh, gw/watchGlyphUnitWidth, pts)
	p.FillPath(&path, color)
}

func appendCounters(path *ui.Path, d rune, gx, gy, gw, gh float32) {
	switch d {
	case '0':
		appendRoundedRect(path, gx+gw*0.297, gy+gh*0.255, gw*0.406, gh*0.49, gh*0.03)
	case '8':
		appendRoundedRect(path, gx+gw*0.297, gy+gh*0.255, gw*0.406, gh*0.215, gh*0.05)
		appendRoundedRect(path, gx+gw*0.297, gy+gh*0.53, gw*0.406, gh*0.215, gh*0.05)
	case '6':
		appendRoundedRect(path, gx+gw*0.297, gy+gh*0.595, gw*0.406, gh*0.215, gh*0.03)
	case '9':
		appendRoundedRect(path, gx+gw*0.29, gy+gh*0.23, gw*0.43, gh*0.15, gh*0.03)
		appendRoundedRect(path, gx-gw*0.02, gy+gh*0.585, gw*0.74, gh*0.145, gh*0.035)
	}
}

func appendSlitCounter(path *ui.Path, d rune, gx, gy, gw, gh float32) {
	slit := func(top, bottom float32) {
		appendRoundedRect(path, gx+gw*0.35, gy+gh*top, gw*0.15, gh*(bottom-top), gh*0.025)
	}
	switch d {
	case '0':
		slit(0.18, 0.77)
	case '8':
		slit(0.16, 0.44)
		slit(0.54, 0.82)
	case '6':
		slit(0.54, 0.82)
	case '9':
		slit(0.16, 0.44)
	}
}

var numeralsDuoTop = ui.Hex("#afb0ff")
var numeralsDuoBottom = ui.Hex("#7a7bff")

var numeralsDuoCells = [2][2]float32{{0.074, 0.444}, {0.497, 0.867}}
var numeralsDuoRows = [2][2]float32{{0.111, 0.473}, {0.521, 0.882}}

func drawNumeralsDuoFace(p *ui.Painter, r ui.Rect, now time.Time) {
	p.Fill(r, ui.Hex("#000000"), min(r.W, r.H)*0.097)
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	hourStr := strconv.Itoa(hour)
	type item struct {
		ch  rune
		col int
		row int
		ink ui.Color
	}
	var items []item
	offset := 2 - len(hourStr)
	for i, ch := range hourStr {
		items = append(items, item{ch, offset + i, 0, numeralsDuoTop})
	}
	for i, ch := range fmt.Sprintf("%02d", now.Minute()) {
		items = append(items, item{ch, i, 1, numeralsDuoBottom})
	}
	for _, it := range items {
		cell := numeralsDuoCells[it.col]
		band := numeralsDuoRows[it.row]
		cx0, cx1 := r.X+r.W*cell[0], r.X+r.W*cell[1]
		cy0, cy1 := r.Y+r.H*band[0], r.Y+r.H*band[1]
		cw, ch := cx1-cx0, cy1-cy0
		gh := ch
		gw := watchDigitAspect * gh
		if gw > cw {
			gw = cw
			gh = gw / watchDigitAspect
		}
		gx, gy := cx0+(cw-gw)/2, cy0+(ch-gh)/2
		if it.ch == '1' {
			gx = cx1 - gw*0.632
		}
		drawWatchDigit(p, it.ch, gx, gy, gw, gh, watchDigitAspect, false, it.ink)
		if it.ch == '1' {
			flagW := gw * 0.264
			pivotX, pivotY := gx+gw*0.368, gy+gh*0.02
			p.Transform(ui.Rotation(38), pivotX, pivotY, func() {
				p.Fill(ui.Rect{X: pivotX - flagW/2, Y: pivotY, W: flagW, H: gh*0.40}, it.ink, flagW/2)
			})
		}
	}
}

func gw1(h float32) float32 {
	return watchDigitAspect * h * 0.367
}

func duoAdvance(ch rune) float32 {
	if ch == '1' {
		return watchDigitAspect / 2
	}
	return watchDigitAspect
}

const monoAspect = 0.47

var numeralsMonoCells = [2][2]float32{{0.077, 0.390}, {0.426, 0.865}}

var (
	numeralsMonoInk    = ui.Hex("#c5389e")
	numeralsMonoHand   = ui.Hex("#f2ddec")
	numeralsMonoSecond = ui.Hex("#ff9500")
)

func drawPillHand(p *ui.Painter, cx, cy, angle, length, width, tail float32, color ui.Color) {
	p.Transform(ui.Rotation(float32(angle)*180/math.Pi), cx, cy, func() {
		hr := ui.Rect{X: cx - width/2, Y: cy - length, W: width, H: length + tail}
		p.Fill(hr, color, width/2)
	})
}

func drawMonoDigit(p *ui.Painter, d rune, x, y, w, h float32) {
	drawWatchDigit(p, d, x, y, w, h, monoAspect, true, numeralsMonoInk)
	if d != '1' {
		return
	}
	barLeft := x + w*0.368
	flagW := w * 0.264
	pivotX, pivotY := barLeft, y+h*0.02
	p.Transform(ui.Rotation(38), pivotX, pivotY, func() {
		p.Fill(ui.Rect{X: pivotX - flagW/2, Y: pivotY, W: flagW, H: h*0.34}, numeralsMonoInk, flagW/2)
	})
}

func drawNumeralsMonoFace(p *ui.Painter, r ui.Rect, now time.Time) {
	p.Fill(r, ui.Hex("#050505"), min(r.W, r.H)*0.097)
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	digits := strconv.Itoa(hour)
	h := r.H * 0.773
	gy := r.Y + r.H*0.109
	place := func(digits string, col int) {
		cell := numeralsMonoCells[col]
		cx0, cx1 := r.X+r.W*cell[0], r.X+r.W*cell[1]
		cw := cx1 - cx0
		gw := min(cw, monoAspect*h)
		gh := gw / monoAspect
		if gh > h {
			gh = h
			gw = gh * monoAspect
		}
		gx := cx0 + (cw-gw)/2
		gyy := gy + (h-gh)/2
		for _, ch := range digits {
			drawMonoDigit(p, ch, gx, gyy, gw, gh)
			gx += gw
		}
	}
	if len(digits) == 2 {
		place(digits[:1], 0)
		place(digits[1:], 1)
	} else {
		place(digits, 1)
	}
	hands := clock.HandsOf(now)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	handW := r.H * 0.062
	drawPillHand(p, cx, cy, float32(hands.Hour), r.H*0.25, handW, r.H*0.04, numeralsMonoHand)
	drawPillHand(p, cx, cy, float32(hands.Minute), r.H*0.38, handW, r.H*0.04, numeralsMonoHand)
	drawPillHand(p, cx, cy, float32(hands.Second), r.H*0.44, r.H*0.016, r.H*0.06, numeralsMonoSecond)
	var dot ui.Path
	dot.Circle(cx, cy, r.H*0.017)
	p.FillPath(&dot, numeralsMonoSecond)
}

var stripesBands = [5]ui.Color{ui.Hex("#050505"), ui.Hex("#5bc7fa"), ui.Hex("#014887"), ui.Hex("#6049e0"), ui.Hex("#050505")}

var stripeBandBounds = [6]float32{0, 0.067, 0.355, 0.649, 0.9266, 1}

func stripeBand(i int, h float32) (float32, float32) {
	return stripeBandBounds[i] * h, stripeBandBounds[i+1] * h
}

func drawStripesFace(p *ui.Painter, r ui.Rect, now time.Time) {
	hands := clock.HandsOf(now)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	for i, c := range stripesBands {
		top, bottom := stripeBand(i, r.H)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + top, W: r.W, H: bottom - top + 0.6}, c, 0)
	}
	drawPillHand(p, cx, cy, float32(hands.Hour), r.H*0.24, r.H*0.036, r.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), r.H*0.42, r.H*0.036, r.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), r.H*0.46, r.H*0.009, r.H*0.18, ui.RGBA(212, 216, 222, 255))
	var hub ui.Path
	hub.Circle(cx, cy, r.H*0.020)
	p.FillPath(&hub, watchWhite)
	var pin ui.Path
	pin.Circle(cx, cy, r.H*0.008)
	p.FillPath(&pin, ui.Hex("#8e8e93"))
}

const typographFont = "GFS Didot"

func drawTypographFace(p *ui.Painter, r ui.Rect, now time.Time) {
	_, corner := watchTile(r)
	u := r.H / 240
	p.Fill(r, ui.Hex("#f4dedd"), corner)
	ink := ui.Hex("#2b3242")
	size := r.H * 0.46
	place := func(label string, x, y float32) {
		span := ui.Span{Text: label, Font: typographFont, Size: size, Color: ink}
		w, h := p.MeasureText(0, span)
		for _, off := range [4][2]float32{{0, 0}, {u, 0}, {0, u}, {u, u}} {
			p.RichText(x-w/2+off[0], y-h/2+off[1], 0, span)
		}
	}
	place("12", r.X+r.W*0.50, r.Y+r.H*0.21)
	place("9", r.X+r.W*0.25, r.Y+r.H*0.53)
	place("3", r.X+r.W*0.75, r.Y+r.H*0.53)
	place("6", r.X+r.W*0.54, r.Y+r.H*0.80)
	hands := clock.HandsOf(now)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	outline := ui.Hex("#b5a09c")
	drawPillHand(p, cx, cy, float32(hands.Hour), r.H*0.17, r.H*0.032+2*u, r.H*0.03, outline)
	drawPillHand(p, cx, cy, float32(hands.Minute), r.H*0.30, r.H*0.032+2*u, r.H*0.03, outline)
	drawPillHand(p, cx, cy, float32(hands.Hour), r.H*0.17, r.H*0.032, r.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), r.H*0.30, r.H*0.032, r.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), r.H*0.30, r.H*0.010, r.H*0.05, ui.Hex("#d8453e"))
	var hub ui.Path
	hub.Circle(cx, cy, r.H*0.016)
	p.FillPath(&hub, ui.Hex("#d8453e"))
}

var watchWhite = ui.Hex("#ffffff")

func fillRingSector(p *ui.Painter, cx, cy, r0, r1 float32, a0, a1 float64, color ui.Color) {
	var path ui.Path
	const steps = 72
	for i := 0; i <= steps; i++ {
		a := a0 + (a1-a0)*float64(i)/steps
		x := float64(cx) + math.Sin(a)*float64(r1)
		y := float64(cy) - math.Cos(a)*float64(r1)
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
		} else {
			path.LineTo(float32(x), float32(y))
		}
	}
	for i := steps; i >= 0; i-- {
		a := a0 + (a1-a0)*float64(i)/steps
		x := float64(cx) + math.Sin(a)*float64(r0)
		y := float64(cy) - math.Cos(a)*float64(r0)
		path.LineTo(float32(x), float32(y))
	}
	path.Close()
	p.FillPath(&path, color)
}

type californiaPalette struct {
	dial, ink, hand, outline, second, tick ui.Color
}

func californiaColors(dark bool) californiaPalette {
	if dark {
		return californiaPalette{
			dial:    ui.Hex("#0a0a0c"),
			ink:     ui.Hex("#f2ecdd"),
			hand:    watchWhite,
			outline: ui.Hex("#101012"),
			second:  ui.Hex("#e0342b"),
			tick:    ui.RGBA(242, 236, 221, 0.85),
		}
	}
	return californiaPalette{
		dial:    ui.Hex("#f2ecdd"),
		ink:     ui.Hex("#3b4254"),
		hand:    watchWhite,
		outline: ui.Hex("#3b4254"),
		second:  ui.Hex("#e0342b"),
		tick:    ui.RGBA(59, 66, 84, 0.85),
	}
}

func drawCaliforniaFace(p *ui.Painter, r ui.Rect, now time.Time, dark bool) {
	_, corner := watchTile(r)
	u := r.H / 240
	pal := californiaColors(dark)
	side := r.H
	p.Fill(r, pal.dial, corner)
	hands := clock.HandsOf(now)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tickOuter := side * 0.482
	for _, tick := range clock.Ticks() {
		length := side * 0.018
		if tick.Major {
			length = side * 0.030
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(tickOuter))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, max(1.4*u, 1), pal.tick)
	}
	numeralR := side * 0.375
	romanSpan := func(label string, angle float64) {
		span := ui.Span{Text: label, Size: side * 0.115, Weight: 700, Color: pal.ink}
		x, y := clock.Endpoint(float64(cx), float64(cy), angle, float64(numeralR))
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}
	romanSpan("I", math.Pi/6)
	romanSpan("II", math.Pi/3)
	romanSpan("X", math.Pi*5/3)
	romanSpan("XI", math.Pi*11/6)
	arabicSpan := func(label string, angle float64) {
		span := ui.Span{Text: label, Size: side * 0.125, Weight: 700, Color: pal.ink}
		x, y := clock.Endpoint(float64(cx), float64(cy), angle, float64(numeralR))
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}
	arabicSpan("4", math.Pi*2/3)
	arabicSpan("5", math.Pi*5/6)
	arabicSpan("7", math.Pi*7/6)
	arabicSpan("8", math.Pi*4/3)
	for _, angle := range []float64{math.Pi / 2, math.Pi, math.Pi * 3 / 2} {
		p.Transform(ui.Rotation(float32(angle)*180/math.Pi), cx, cy, func() {
			pillW, pillH := side*0.105, side*0.030
			p.Fill(ui.Rect{X: cx - pillW/2, Y: cy - numeralR - pillH/2, W: pillW, H: pillH}, pal.ink, pillH/2)
		})
	}
	triW, triH := side*0.095, side*0.072
	triY := cy - side*0.315
	var tri ui.Path
	tri.MoveTo(cx-triW/2, triY)
	tri.LineTo(cx+triW/2, triY)
	tri.LineTo(cx, triY+triH)
	tri.Close()
	p.FillPath(&tri, pal.ink)
	outlineW, handW := side*0.050, side*0.050
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.22, outlineW+2*u, side*0.03, pal.outline)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.34, outlineW+2*u, side*0.03, pal.outline)
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.22, handW, side*0.03, pal.hand)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.34, handW, side*0.03, pal.hand)
	drawPillHand(p, cx, cy, float32(hands.Second), side*0.42, side*0.012, side*0.07, pal.second)
	var hub ui.Path
	hub.Circle(cx, cy, side*0.017)
	p.FillPath(&hub, pal.second)
}

func drawGMTFace(p *ui.Painter, r ui.Rect, now time.Time) {
	p.Fill(r, ui.Hex("#050505"), 0)
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	w := float64(r.W)
	h := float64(r.H)
	u := float32(h / 476)
	hands := clock.HandsOf(now)
	ringOuter, ringInner := w*0.408, w*0.237
	night0, night1 := 2*math.Pi/3, 4*math.Pi/3
	fillRingSector(p, float32(cx), float32(cy), float32(ringInner), float32(ringOuter), night0, night1, ui.Hex("#c8394a"))
	fillRingSector(p, float32(cx), float32(cy), float32(ringInner), float32(ringOuter), night1, night0+2*math.Pi, ui.Hex("#275b80"))
	for i := 0; i < 24; i++ {
		a := float64(i) * (math.Pi / 12)
		x0, y0 := clock.Endpoint(cx, cy, a, ringOuter-w*0.048)
		x1, y1 := clock.Endpoint(cx, cy, a, ringOuter-w*0.010)
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, max(1.6*u, 1), watchWhite)
	}
	triW, triH := w*0.055, w*0.040
	triY := cy - ringInner + float64(u)
	var tri ui.Path
	tri.MoveTo(float32(cx-triW/2), float32(triY))
	tri.LineTo(float32(cx+triW/2), float32(triY))
	tri.LineTo(float32(cx), float32(triY+triH))
	tri.Close()
	p.FillPath(&tri, ui.Hex("#9a9aa0"))
	for _, tick := range clock.Ticks() {
		length := w * 0.014
		if tick.Major {
			length = w * 0.024
		}
		x0, y0 := clock.Endpoint(cx, cy, tick.Angle, w*0.330-length)
		x1, y1 := clock.Endpoint(cx, cy, tick.Angle, w*0.330)
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, max(1.3*u, 1), ui.RGBA(255, 255, 255, 0.72))
	}
	numeralR := w * 0.232
	for n := 1; n <= 12; n++ {
		span := ui.Span{Text: strconv.Itoa(n), Size: float32(w) * 0.085, Weight: 500, Color: watchWhite}
		angle := float64(n) * (math.Pi / 6)
		x, y := clock.Endpoint(cx, cy, angle, numeralR)
		wm, hm := p.MeasureText(0, span)
		rotation := float32(angle * 180 / math.Pi)
		p.Transform(ui.Rotation(rotation), float32(x), float32(y), func() {
			p.RichText(float32(x)-wm/2, float32(y)-hm/2, 0, span)
		})
	}
	drawPillHand(p, float32(cx), float32(cy), float32(hands.Hour), float32(w*0.155), float32(w*0.030), float32(w*0.026), watchWhite)
	drawPillHand(p, float32(cx), float32(cy), float32(hands.Minute), float32(w*0.235), float32(w*0.026), float32(w*0.026), watchWhite)
	drawPillHand(p, float32(cx), float32(cy), float32(hands.Hour), float32(w*0.155), float32(w*0.012), float32(w*0.012), ui.Hex("#050505"))
	drawPillHand(p, float32(cx), float32(cy), float32(hands.Minute), float32(w*0.235), float32(w*0.010), float32(w*0.012), ui.Hex("#050505"))
	drawPillHand(p, float32(cx), float32(cy), float32(hands.Second), float32(w*0.305), float32(w*0.011), float32(w*0.07), ui.Hex("#e0342b"))
	var tip ui.Path
	tipX := cx + math.Sin(hands.Second)*w*0.305
	tipY := cy - math.Cos(hands.Second)*w*0.305
	tip.Circle(float32(tipX), float32(tipY), float32(w*0.028))
	p.FillPath(&tip, watchWhite)
	var tipDot ui.Path
	tipDot.Circle(float32(tipX), float32(tipY), float32(w*0.011))
	p.FillPath(&tipDot, ui.Hex("#e0342b"))
	var hub ui.Path
	hub.Circle(float32(cx), float32(cy), float32(w*0.014))
	p.FillPath(&hub, watchWhite)
}

type contourSlot struct {
	n    int
	edge int
	f    float32
}

var contourSlots = [12]contourSlot{
	{12, 0, 0.50}, {1, 0, 0.78}, {2, 1, 0.22}, {3, 1, 0.50}, {4, 1, 0.78},
	{5, 2, 0.78}, {6, 2, 0.50}, {7, 2, 0.22}, {8, 3, 0.78}, {9, 3, 0.50},
	{10, 3, 0.22}, {11, 0, 0.22},
}

func drawContourFace(p *ui.Painter, r ui.Rect, now time.Time) {
	_, corner := watchTile(r)
	side := r.H
	p.Fill(r, ui.Hex("#050505"), corner)
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	cream := ui.Hex("#f5ecd7")
	giantEdge, giantFrom, giantTo := -1, float32(0.16), float32(0.76)
	for _, s := range contourSlots {
		if s.n == hour {
			giantEdge = s.edge
		}
	}
	for _, s := range contourSlots {
		size := side * 0.125
		f := s.f
		if s.edge == giantEdge && s.n != hour {
			if s.f < 0.5 {
				f = giantFrom - 0.08
			} else {
				f = giantTo + 0.10
			}
		}
		var rotation float32
		var x, y float32
		switch s.edge {
		case 0:
			x, y = r.X+r.W*f, r.Y+side*0.075
		case 2:
			x, y = r.X+r.W*f, r.Y+side*0.925
		case 1:
			rotation = 90
			x, y = r.X+r.W-side*0.075, r.Y+r.H*f
		case 3:
			rotation = -90
			x, y = r.X+side*0.075, r.Y+r.H*f
		}
		if s.n == hour && s.edge == giantEdge {
			size = side * 0.30
			switch s.edge {
			case 0:
				x, y = r.X+r.W*0.50, r.Y+side*0.075
			case 2:
				x, y = r.X+r.W*0.50, r.Y+side*0.925
			case 1:
				x, y = r.X+r.W-side*0.075, r.Y+r.H*(giantFrom+giantTo)/2
			case 3:
				x, y = r.X+side*0.075, r.Y+r.H*(giantFrom+giantTo)/2
			}
		}
		span := ui.Span{Text: strconv.Itoa(s.n), Size: size, Weight: 600, Color: cream}
		w, h := p.MeasureText(0, span)
		p.Transform(ui.Rotation(rotation), x, y, func() {
			p.RichText(x-w/2, y-h/2, 0, span)
		})
	}
	hands := clock.HandsOf(now)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.17, side*0.036, side*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.31, side*0.036, side*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), side*0.31, side*0.010, side*0.05, ui.Hex("#e0342b"))
	tipX := cx + float32(math.Sin(hands.Second))*side*0.31
	tipY := cy - float32(math.Cos(hands.Second))*side*0.31
	var tip ui.Path
	tip.Circle(tipX, tipY, side*0.022)
	p.FillPath(&tip, ui.Hex("#e0342b"))
	var hub ui.Path
	hub.Circle(cx, cy, side*0.016)
	p.FillPath(&hub, ui.Hex("#e0342b"))
}

func drawExactographTrack(p *ui.Painter, cx, cy, r0, r1, numeralR, size, u float32, ink ui.Color) {
	for i := 0; i < 60; i++ {
		a := float64(i) * (math.Pi / 30)
		width := max(1.2*u, 0.8)
		if i%5 == 0 {
			width = max(1.8*u, 1.1)
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), a, float64(r0))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), a, float64(r1))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, width, ink)
	}
	for m := 5; m <= 60; m += 5 {
		span := ui.Span{Text: fmt.Sprintf("%02d", m), Size: size, Weight: 500, Color: ink}
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(m)*(math.Pi/30), float64(numeralR))
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}
}

func drawExactographFace(p *ui.Painter, r ui.Rect, now time.Time) {
	u := r.H / 240
	w := r.W
	p.Fill(r, watchWhite, 0)
	cx, cy := float32(r.X+r.W/2), float32(r.Y+r.H/2)
	hands := clock.HandsOfSmooth(now)
	ink := ui.Hex("#1a1a1c")
	var red ui.Path
	red.Circle(cx, cy, float32(w*0.1875))
	p.FillPath(&red, ui.Hex("#f55b4e"))
	fillRingSector(p, cx, cy, float32(w*0.1875), float32(w*0.302), 0, 2*math.Pi, ui.Hex("#f5a0c0"))
	fillRingSector(p, cx, cy, float32(w*0.302), float32(w*0.328), 0, 2*math.Pi, ui.Hex("#d6d6da"))
	drawExactographTrack(p, cx, cy, float32(w*0.215), float32(w*0.262), float32(w*0.245), float32(w*0.048), u, ink)
	drawExactographTrack(p, cx, cy, float32(w*0.307), float32(w*0.323), float32(w*0.315), float32(w*0.052), u, ink)
	for _, hr := range []struct {
		label string
		a     float64
	}{{"12", 0}, {"3", math.Pi / 2}, {"6", math.Pi}, {"9", math.Pi * 3 / 2}} {
		span := ui.Span{Text: hr.label, Size: float32(w) * 0.085, Weight: 600, Color: ink}
		x, y := clock.Endpoint(float64(cx), float64(cy), hr.a, float64(w*0.115))
		wm, hmx := p.MeasureText(0, span)
		p.RichText(float32(x)-wm/2, float32(y)-hmx/2, 0, span)
	}
	outline := ui.Hex("#c9c9ce")
	drawPillHand(p, cx, cy, float32(hands.Hour), float32(w*0.115), float32(w*0.026)+1.6*u, float32(w*0.024), outline)
	drawPillHand(p, cx, cy, float32(hands.Minute), float32(w*0.24), float32(w*0.026)+1.6*u, float32(w*0.024), outline)
	drawPillHand(p, cx, cy, float32(hands.Hour), float32(w*0.115), float32(w*0.026), float32(w*0.024), watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), float32(w*0.24), float32(w*0.026), float32(w*0.024), watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), float32(w*0.33), float32(w*0.009), float32(w*0.05), ui.Hex("#b0b0b6"))
	var hub ui.Path
	hub.Circle(cx, cy, float32(w*0.013))
	p.FillPath(&hub, ink)
}
