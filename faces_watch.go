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
	watchCornerBig  = 0.16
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
	'9': {{0, 0, watchCornerBig}, {0.72, 0, watchCornerBig}, {0.72, 1, watchCornerBig}, {0, 1, watchCornerBig}, {0, 0.81, 0}, {0.53, 0.81, 0}, {0.53, 0.595, 0}, {0, 0.595, watchCornerStep}},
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
		appendRoundedRect(path, gx+gw*0.265, gy+gh*0.19, gw*0.47, gh*0.62, gh*0.03)
	case '8':
		appendRoundedRect(path, gx+gw*0.265, gy+gh*0.19, gw*0.47, gh*0.215, gh*0.05)
		appendRoundedRect(path, gx+gw*0.265, gy+gh*0.595, gw*0.47, gh*0.215, gh*0.05)
	case '6':
		appendRoundedRect(path, gx+gw*0.265, gy+gh*0.595, gw*0.47, gh*0.215, gh*0.03)
	case '9':
		appendRoundedRect(path, gx+gw*0.265, gy+gh*0.19, gw*0.47, gh*0.215, gh*0.03)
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

func drawNumeralsDuoFace(p *ui.Painter, r ui.Rect, now time.Time) {
	tile, corner := watchTile(r)
	u := tile.W / 240
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, ui.Hex("#050505"), corner)
	pad, gap := tile.W*0.033, tile.W*0.052
	availW, availH := tile.W-2*pad, tile.W-2*pad
	h := (availH - gap) / 2
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	rows := [2]string{strconv.Itoa(hour), fmt.Sprintf("%02d", now.Minute())}
	for row, digits := range rows {
		width := -gap
		for _, ch := range digits {
			width += duoAdvance(ch) * h + gap
		}
		if width > availW {
			h *= availW / width
		}
		x := tile.X + (tile.W-width)/2
		y := tile.Y + pad + (h+gap)*float32(row)
		for _, ch := range digits {
			adv := duoAdvance(ch) * h
			if ch == '1' {
				drawWatchDigit(p, ch, x+adv/2-watchDigitAspect*h/2, y, watchDigitAspect*h, h, watchDigitAspect, false, numeralsDuoDigit)
			} else {
				drawWatchDigit(p, ch, x, y, adv, h, watchDigitAspect, false, numeralsDuoDigit)
			}
			x += adv + gap
		}
	}
}

func duoAdvance(ch rune) float32 {
	if ch == '1' {
		return watchDigitAspect / 2
	}
	return watchDigitAspect
}

const monoAspect = 0.39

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
	tile, corner := watchTile(r)
	u := tile.W / 240
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, ui.Hex("#050505"), corner)
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	digits := strconv.Itoa(hour)
	gap := tile.W * 0.068
	target := tile.W * 0.72
	h := min((target-gap)/(monoAspect*float32(len(digits))), tile.H*0.88)
	width := float32(len(digits))*monoAspect*h + (float32(len(digits))-1)*gap
	if width > tile.W*0.94 {
		h *= tile.W * 0.94 / width
		width = tile.W * 0.94
	}
	x := tile.X + (tile.W-width)/2
	y := tile.Y + (tile.H-h)/2
	for _, ch := range digits {
		drawMonoDigit(p, ch, x, y, monoAspect*h, h)
		x += monoAspect*h + gap
	}
	hands := clock.HandsOf(now)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	handW := tile.H * 0.062
	drawPillHand(p, cx, cy, float32(hands.Hour), tile.H*0.25, handW, tile.H*0.04, numeralsMonoHand)
	drawPillHand(p, cx, cy, float32(hands.Minute), tile.H*0.38, handW, tile.H*0.04, numeralsMonoHand)
	drawPillHand(p, cx, cy, float32(hands.Second), tile.H*0.44, tile.H*0.016, tile.H*0.06, numeralsMonoSecond)
	var dot ui.Path
	dot.Circle(cx, cy, tile.H*0.017)
	p.FillPath(&dot, numeralsMonoSecond)
}

var stripesBands = [3]ui.Color{ui.Hex("#4db8e8"), ui.Hex("#153a6b"), ui.Hex("#7a52d6")}

var stripeBandBounds = [4]float32{0, 0.348, 0.615, 1}

func stripeBand(i int, h float32) (float32, float32) {
	return stripeBandBounds[i] * h, stripeBandBounds[i+1] * h
}

func drawStripesFace(p *ui.Painter, r ui.Rect, now time.Time) {
	tile, corner := watchTile(r)
	u := tile.H / 240
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Clip(tile, corner, func() {
		for i, c := range stripesBands {
			top, bottom := stripeBand(i, tile.H)
			p.Fill(ui.Rect{X: tile.X, Y: tile.Y + top, W: tile.W, H: bottom - top + 0.6}, c, 0)
		}
	})
	hands := clock.HandsOf(now)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	drawPillHand(p, cx, cy, float32(hands.Hour), tile.H*0.24, tile.H*0.036, tile.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), tile.H*0.42, tile.H*0.036, tile.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), tile.H*0.46, tile.H*0.009, tile.H*0.18, ui.RGBA(212, 216, 222, 255))
	var hub ui.Path
	hub.Circle(cx, cy, tile.H*0.020)
	p.FillPath(&hub, watchWhite)
	var pin ui.Path
	pin.Circle(cx, cy, tile.H*0.008)
	p.FillPath(&pin, ui.Hex("#8e8e93"))
}

const typographFont = "GFS Didot"

func drawTypographFace(p *ui.Painter, r ui.Rect, now time.Time) {
	tile, corner := watchTile(r)
	u := tile.H / 240
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, ui.Hex("#f4dedd"), corner)
	ink := ui.Hex("#2b3242")
	size := tile.H * 0.46
	place := func(label string, x, y float32) {
		span := ui.Span{Text: label, Font: typographFont, Size: size, Color: ink}
		w, h := p.MeasureText(0, span)
		for _, off := range [4][2]float32{{0, 0}, {u, 0}, {0, u}, {u, u}} {
			p.RichText(x-w/2+off[0], y-h/2+off[1], 0, span)
		}
	}
	place("12", tile.X+tile.W*0.50, tile.Y+tile.H*0.21)
	place("9", tile.X+tile.W*0.25, tile.Y+tile.H*0.53)
	place("3", tile.X+tile.W*0.75, tile.Y+tile.H*0.53)
	place("6", tile.X+tile.W*0.54, tile.Y+tile.H*0.80)
	hands := clock.HandsOf(now)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	outline := ui.Hex("#b5a09c")
	drawPillHand(p, cx, cy, float32(hands.Hour), tile.H*0.17, tile.H*0.032+2*u, tile.H*0.03, outline)
	drawPillHand(p, cx, cy, float32(hands.Minute), tile.H*0.30, tile.H*0.032+2*u, tile.H*0.03, outline)
	drawPillHand(p, cx, cy, float32(hands.Hour), tile.H*0.17, tile.H*0.032, tile.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), tile.H*0.30, tile.H*0.032, tile.H*0.03, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), tile.H*0.30, tile.H*0.010, tile.H*0.05, ui.Hex("#d8453e"))
	var hub ui.Path
	hub.Circle(cx, cy, tile.H*0.016)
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

func californiaTickAngles() [60]float64 {
	var angles [60]float64
	for i := range angles {
		angles[i] = float64(i) * (math.Pi / 30)
	}
	return angles
}

func drawCaliforniaFace(p *ui.Painter, r ui.Rect, now time.Time, dark bool) {
	tile, corner := watchTile(r)
	u := tile.H / 240
	pal := californiaColors(dark)
	side := tile.H
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, pal.dial, corner)
	hands := clock.HandsOf(now)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	tickOuter := side * 0.482
	for i, angle := range californiaTickAngles() {
		major := i%5 == 0
		length := side * 0.018
		if major {
			length = side * 0.030
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), angle, float64(tickOuter-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), angle, float64(tickOuter))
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
	tile, corner := watchTile(r)
	u := tile.H / 240
	side := tile.H
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, ui.Hex("#050505"), corner)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	hands := clock.HandsOf(now)
	ringOuter, ringInner := side*0.472, side*0.372
	night0, night1 := 2*math.Pi/3, 4*math.Pi/3
	fillRingSector(p, cx, cy, ringInner, ringOuter, night0, night1, ui.Hex("#c8394a"))
	fillRingSector(p, cx, cy, ringInner, ringOuter, night1, night0+2*math.Pi, ui.Hex("#275b80"))
	for i := 0; i < 24; i++ {
		a := float64(i) * (math.Pi / 12)
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), a, float64(ringOuter-side*0.052))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), a, float64(ringOuter-side*0.012))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, max(1.6*u, 1), watchWhite)
	}
	triW, triH := side*0.055, side*0.040
	triY := cy - ringInner + u
	var tri ui.Path
	tri.MoveTo(cx-triW/2, triY)
	tri.LineTo(cx+triW/2, triY)
	tri.LineTo(cx, triY+triH)
	tri.Close()
	p.FillPath(&tri, ui.Hex("#9a9aa0"))
	for _, tick := range clock.Ticks() {
		length := side * 0.014
		if tick.Major {
			length = side * 0.024
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(side*0.330-length))
		x1, y1 := clock.Endpoint(float64(cx), float64(cy), tick.Angle, float64(side*0.330))
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, max(1.3*u, 1), ui.RGBA(255, 255, 255, 0.72))
	}
	numeralR := side * 0.245
	for n := 1; n <= 12; n++ {
		span := ui.Span{Text: strconv.Itoa(n), Size: side * 0.098, Weight: 500, Color: watchWhite}
		x, y := clock.Endpoint(float64(cx), float64(cy), float64(n)*(math.Pi/6), float64(numeralR))
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.155, side*0.030, side*0.026, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.235, side*0.026, side*0.026, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.155, side*0.012, side*0.012, ui.Hex("#050505"))
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.235, side*0.010, side*0.012, ui.Hex("#050505"))
	drawPillHand(p, cx, cy, float32(hands.Second), side*0.305, side*0.011, side*0.07, ui.Hex("#e0342b"))
	var tip ui.Path
	tipX := cx + float32(math.Sin(hands.Second))*side*0.305
	tipY := cy - float32(math.Cos(hands.Second))*side*0.305
	tip.Circle(tipX, tipY, side*0.028)
	p.FillPath(&tip, watchWhite)
	var tipDot ui.Path
	tipDot.Circle(tipX, tipY, side*0.011)
	p.FillPath(&tipDot, ui.Hex("#e0342b"))
	var hub ui.Path
	hub.Circle(cx, cy, side*0.014)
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
	tile, corner := watchTile(r)
	u := tile.H / 240
	side := tile.H
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, ui.Hex("#050505"), corner)
	hour := now.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	cream := ui.Hex("#f5ecd7")
	var giantEdge int
	var giantFrom, giantTo float32
	giantEdge = -1
	for _, s := range contourSlots {
		if s.n == hour {
			giantEdge, giantFrom, giantTo = s.edge, 0.16, 0.76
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
		rotation := float32(0)
		var x, y float32
		switch s.edge {
		case 0:
			x, y = tile.X+tile.W*f, tile.Y+side*0.075
		case 2:
			x, y = tile.X+tile.W*f, tile.Y+side*0.925
		case 1:
			rotation = 90
			x, y = tile.X+tile.W-side*0.075, tile.Y+tile.H*f
		case 3:
			rotation = -90
			x, y = tile.X+side*0.075, tile.Y+tile.H*f
		}
		if s.n == hour && s.edge == giantEdge {
			size = side * 0.30
			switch s.edge {
			case 0:
				x, y = tile.X+tile.W*0.50, tile.Y+side*0.075
			case 2:
				x, y = tile.X+tile.W*0.50, tile.Y+side*0.925
			case 1:
				x, y = tile.X+tile.W-side*0.075, tile.Y+tile.H*(giantFrom+giantTo)/2
			case 3:
				x, y = tile.X+side*0.075, tile.Y+tile.H*(giantFrom+giantTo)/2
			}
		}
		span := ui.Span{Text: strconv.Itoa(s.n), Size: size, Weight: 600, Color: cream}
		w, h := p.MeasureText(0, span)
		p.Transform(ui.Rotation(rotation), x, y, func() {
			p.RichText(x-w/2, y-h/2, 0, span)
		})
	}
	hands := clock.HandsOf(now)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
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
		length := r1 - r0
		width := max(1.2*u, 0.8)
		if i%5 == 0 {
			width = max(1.8*u, 1.1)
		}
		x0, y0 := clock.Endpoint(float64(cx), float64(cy), a, float64(r1-length))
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
	tile, corner := watchTile(r)
	u := tile.H / 240
	side := tile.H
	p.Shadow(tile, corner, 0, 2*u, 10*u, 0, ui.RGBA(0, 0, 0, 0.35))
	p.Fill(tile, watchWhite, corner)
	cx, cy := tile.X+tile.W/2, tile.Y+tile.H/2
	hands := clock.HandsOfSmooth(now)
	ink := ui.Hex("#1a1a1c")
	var red ui.Path
	red.Circle(cx, cy, side*0.205)
	p.FillPath(&red, ui.Hex("#f55b4e"))
	fillRingSector(p, cx, cy, side*0.205, side*0.305, 0, 2*math.Pi, ui.Hex("#f5a0c0"))
	fillRingSector(p, cx, cy, side*0.305, side*0.425, 0, 2*math.Pi, ui.Hex("#d6d6da"))
	drawExactographTrack(p, cx, cy, side*0.210, side*0.236, side*0.270, side*0.048, u, ink)
	drawExactographTrack(p, cx, cy, side*0.312, side*0.338, side*0.380, side*0.052, u, ink)
	for _, hr := range []struct {
		label string
		a     float64
	}{{"12", 0}, {"3", math.Pi / 2}, {"6", math.Pi}, {"9", math.Pi * 3 / 2}} {
		span := ui.Span{Text: hr.label, Size: side * 0.075, Weight: 600, Color: ink}
		x, y := clock.Endpoint(float64(cx), float64(cy), hr.a, float64(side*0.135))
		w, h := p.MeasureText(0, span)
		p.RichText(float32(x)-w/2, float32(y)-h/2, 0, span)
	}
	outline := ui.Hex("#c9c9ce")
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.135, side*0.026+1.6*u, side*0.024, outline)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.248, side*0.026+1.6*u, side*0.024, outline)
	drawPillHand(p, cx, cy, float32(hands.Hour), side*0.135, side*0.026, side*0.024, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Minute), side*0.248, side*0.026, side*0.024, watchWhite)
	drawPillHand(p, cx, cy, float32(hands.Second), side*0.418, side*0.009, side*0.05, ui.Hex("#b0b0b6"))
	var hub ui.Path
	hub.Circle(cx, cy, side*0.013)
	p.FillPath(&hub, ink)
}
