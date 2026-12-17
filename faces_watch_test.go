package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"global-clock/clock"
)

func isDuoPeriwinkle(c color.RGBA) bool {
	return c.A > 200 && c.R > 110 && c.R < 180 && c.G > 115 && c.G < 185 && c.B > 195
}

func isNearBlack(c color.RGBA) bool {
	return c.A > 200 && c.R < 40 && c.G < 40 && c.B < 40
}

type duoGrid struct {
	tileX, tileY, side, pad, gap, h float32
}

func duoGridAt(size int) duoGrid {
	inset := faceInsetFor(float32(size))
	faceH := float32(size) - inset
	side := min(float32(size), faceH) - 12
	g := duoGrid{side: side, pad: side * duoPadFraction, gap: side * duoGapFraction}
	g.tileX = (float32(size) - side) / 2
	g.tileY = inset + (faceH-side)/2
	g.h = (side - 2*g.pad - g.gap) / 2
	return g
}

func (g duoGrid) rowWidth(digits string) float32 {
	w := -g.gap
	for _, ch := range digits {
		w += duoAdvance(ch) * g.h + g.gap
	}
	return w
}

func sampleRect(img image.Image, x0, y0, w, h int, keep func(color.RGBA) bool) int {
	n := 0
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if keep(pixelAt(img, x, y)) {
				n++
			}
		}
	}
	return n
}

func TestNumeralsDuoFaceLayout(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceNumeralsDuo, false, testSize, now)
	img := tt.Image()
	if a := pixelAt(img, 1, 1).A; a != 0 {
		t.Errorf("numerals duo corner alpha = %d, want transparent", a)
	}
	g := duoGridAt(testSize)
	row0Y := g.tileY + g.pad
	x0 := g.tileX + (g.side-g.rowWidth("10"))/2
	barCenter := int(x0 + 0.36*g.h/2)
	if n := sampleRect(img, barCenter-2, int(row0Y+g.pad), 5, int(g.h-2*g.pad), isDuoPeriwinkle); n < 30 {
		t.Errorf("numerals duo hour 1 bar has %d periwinkle px, want a solid bar", n)
	}
	zeroX := x0 + 0.36*g.h + g.gap
	if n := sampleRect(img, int(zeroX+watchDigitAspect*g.h/2)-2, int(row0Y+g.h*0.45), 5, 8, isNearBlack); n < 5 {
		t.Errorf("numerals duo hour 0 counter has %d black px, want an open counter", n)
	}
	gapY := int(row0Y + g.h + g.gap/2)
	if n := sampleRect(img, int(g.tileX+g.side/2)-8, gapY-2, 16, 5, isDuoPeriwinkle); n > 0 {
		t.Errorf("numerals duo row gap has %d periwinkle px, want black", n)
	}
}

func isMonoHandInk(c color.RGBA) bool {
	return c.A > 200 && c.R > 225 && c.G > 205 && c.B > 220
}

func isMonoMagenta(c color.RGBA) bool {
	return c.A > 200 && c.R > 150 && int(c.R) > int(c.G)+60 && c.B > 120 && c.B < 215
}

func isStripeNear(want color.RGBA) func(color.RGBA) bool {
	return func(c color.RGBA) bool {
		dr := abs8(int(c.R), int(want.R))
		dg := abs8(int(c.G), int(want.G))
		db := abs8(int(c.B), int(want.B))
		return c.A > 200 && dr < 20 && dg < 20 && db < 20
	}
}

func abs8(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func isWhiteInk(c color.RGBA) bool {
	return c.A > 200 && c.R > 235 && c.G > 235 && c.B > 235
}

func TestStripesFaceBandsAndHands(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceStripes, false, testSize, now)
	img := tt.Image()
	if a := pixelAt(img, 1, 1).A; a != 0 {
		t.Errorf("stripes corner alpha = %d, want transparent", a)
	}
	side := float32(testSize - toolbarHeight - 12)
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	bandH := side / 3
	for i, want := range []color.RGBA{
		{R: 0x4d, G: 0xb8, B: 0xe8, A: 255},
		{R: 0x15, G: 0x3a, B: 0x6b, A: 255},
		{R: 0x7a, G: 0x52, B: 0xd6, A: 255},
	} {
		y := int(tileY + bandH*float32(i) + bandH/2)
		if n := sampleRect(img, 90, y, 12, 10, isStripeNear(want)); n < 60 {
			t.Errorf("stripes band %d has %d matching px, want the solid band color", i, n)
		}
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, img, "stripes hour hand", 1, hour, tileH*0.16, 2, 5, isWhiteInk)
	assertRay(t, img, "stripes minute hand", 1, minute, tileH*0.30, 2, 5, isWhiteInk)
}

func isTypoInk(c color.RGBA) bool {
	return c.A > 200 && c.R < 95 && c.G < 95 && c.B < 115
}

func isTypoBlush(c color.RGBA) bool {
	return c.A > 200 && c.R > 232 && c.G > 205 && c.G < 235 && c.B > 200 && c.B < 235
}

func TestTypographFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceTypograph, false, testSize, now)
	img := tt.Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	if n := sampleRect(img, int(tileX)+34, int(tileY)+34, 10, 10, isTypoBlush); n < 60 {
		t.Errorf("typograph corner has %d blush px, want the blush dial ground", n)
	}
	numX := int(tileX + side*0.32)
	if n := sampleRect(img, numX, int(tileY+side*0.10), int(side*0.36), int(side*0.22), isTypoInk); n < 300 {
		t.Errorf("typograph numeral 12 region has %d ink px, want a large serif numeral", n)
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, img, "typograph hour hand", 1, hour, tileH*0.12, 2, 5, isWhiteInk)
	assertRay(t, img, "typograph minute hand", 1, minute, tileH*0.24, 2, 5, isWhiteInk)
	assertRay(t, img, "typograph second hand", 1, deg(180), tileH*0.20, 2, 3, func(c color.RGBA) bool {
		return c.A > 200 && c.R > 180 && int(c.G) < 110 && int(c.B) < 110
	})
}

func TestCaliforniaFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	light := renderFace(t, faceCalifornia, false, testSize, now).Image()
	dark := renderFace(t, faceCalifornia, true, testSize, now).Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	cx := tileX + side/2
	cy := tileY + side/2
	if n := sampleRect(light, int(tileX)+40, int(cy)-6, 10, 12, isCream); n < 60 {
		t.Errorf("california light dial has %d cream px, want the eggshell dial", n)
	}
	if n := sampleRect(dark, int(tileX)+40, int(cy)-6, 10, 12, isNearBlack); n < 60 {
		t.Errorf("california dark dial has %d black px, want the dark variant", n)
	}
	xiX := int(cx - side*0.1875)
	xiY := int(cy - side*0.325)
	if n := sampleRect(light, xiX-6, xiY-8, 13, 16, isTypoInk); n < 18 {
		t.Errorf("california light numeral XI has %d ink px, want a roman numeral", n)
	}
	if n := sampleRect(dark, xiX-6, xiY-8, 13, 16, isCream); n < 18 {
		t.Errorf("california dark numeral XI has %d cream px, want a light numeral", n)
	}
	triY := int(cy - side*0.315)
	if n := sampleRect(light, int(cx)-5, triY, 11, 10, isTypoInk); n < 30 {
		t.Errorf("california triangle has %d ink px, want the solid triangle at 12", n)
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, light, "california hour hand", 1, hour, tileH*0.16, 2, 5, isWhiteInk)
	assertRay(t, light, "california minute hand", 1, minute, tileH*0.26, 2, 5, isWhiteInk)
	assertRay(t, light, "california second hand", 1, deg(180), tileH*0.32, 2, 3, isRed)
}

func TestGMTFaceRingAndHands(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceGMT, false, testSize, now)
	img := tt.Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	cx := int(tileX + side/2)
	cy := int(tileY + side/2)
	dayY := int(float64(cy) - float64(side)*0.42)
	if n := sampleRect(img, cx-6, dayY, 12, 8, isStripeNear(color.RGBA{R: 0x27, G: 0x5b, B: 0x80, A: 255})); n < 40 {
		t.Errorf("gmt day ring has %d steel-blue px, want the blue day arc", n)
	}
	nightY := int(float64(cy) + float64(side)*0.42)
	if n := sampleRect(img, cx-6, nightY, 12, 8, isStripeNear(color.RGBA{R: 0xc8, G: 0x39, B: 0x4a, A: 255})); n < 40 {
		t.Errorf("gmt night ring has %d red px, want the red night arc", n)
	}
	numY := int(float64(cy) - float64(side)*0.245)
	if n := sampleRect(img, cx-6, numY-6, 13, 13, isWhiteInk); n < 12 {
		t.Errorf("gmt numeral 12 has %d white px, want a white numeral", n)
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, img, "gmt hour hand", 1, hour, tileH*0.12, 4, 8, isWhiteInk)
	assertRay(t, img, "gmt minute hand", 1, minute, tileH*0.20, 4, 8, isWhiteInk)
	assertRay(t, img, "gmt second tip halo", 1, deg(180), tileH*0.305, 3, 12, isWhiteInk)
	assertRay(t, img, "gmt second hand", 1, deg(180), tileH*0.22, 2, 3, isRed)
}

func isContourCream(c color.RGBA) bool {
	return c.A > 200 && c.R > 220 && c.G > 210 && c.B > 190
}

func TestContourFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceContour, false, testSize, now)
	img := tt.Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	if n := sampleRect(img, int(tileX)+40, int(float64(tileY)+float64(side)-45), 10, 10, isNearBlack); n < 60 {
		t.Errorf("contour dial has %d black px, want the black ground", n)
	}
	numY := int(float64(tileY) + float64(side)*0.075)
	if n := sampleRect(img, int(tileX+side*0.40), numY-8, int(side*0.20), 16, isContourCream); n < 30 {
		t.Errorf("contour numeral 12 has %d cream px, want a numeral on the top edge", n)
	}
	giantX := int(tileX + side*0.075)
	if n := sampleRect(img, giantX-10, int(float64(tileY)+float64(side)*0.30), 20, int(side*0.30), isContourCream); n < 200 {
		t.Errorf("contour giant hour has %d cream px, want the expanded numeral on the left edge", n)
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, img, "contour hour hand", 1, hour, tileH*0.12, 2, 5, isWhiteInk)
	assertRay(t, img, "contour minute hand", 1, minute, tileH*0.22, 2, 5, isWhiteInk)
	assertRay(t, img, "contour second tip", 1, deg(180), tileH*0.31, 3, 6, func(c color.RGBA) bool {
		return c.A > 200 && c.R > 180 && int(c.G) < 110 && int(c.B) < 110
	})
}

func isExactoInk(c color.RGBA) bool {
	return c.A > 200 && c.R < 90 && c.G < 90 && c.B < 95
}

func TestExactographFace(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceExactograph, false, testSize, now)
	img := tt.Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	cx := int(tileX + side/2)
	cy := int(tileY + side/2)
	redX := int(float64(cx) + float64(side)*0.09)
	redY := int(float64(cy) + float64(side)*0.09)
	if n := sampleRect(img, redX-4, redY-4, 9, 9, isStripeNear(color.RGBA{R: 0xf5, G: 0x5b, B: 0x4e, A: 255})); n < 40 {
		t.Errorf("exactograph hours disc has %d coral px, want the red disc", n)
	}
	pinkY := int(float64(cy) - float64(side)*0.25)
	if n := sampleRect(img, cx-6, pinkY, 12, 8, isStripeNear(color.RGBA{R: 0xf5, G: 0xa0, B: 0xc0, A: 255})); n < 40 {
		t.Errorf("exactograph minutes ring has %d pink px, want the pink track", n)
	}
	grayY := int(float64(cy) - float64(side)*0.37)
	if n := sampleRect(img, cx-6, grayY, 12, 8, isStripeNear(color.RGBA{R: 0xd6, G: 0xd6, B: 0xda, A: 255})); n < 40 {
		t.Errorf("exactograph seconds ring has %d gray px, want the gray track", n)
	}
	minLabelY := int(float64(cy) + float64(side)*0.27)
	if n := sampleRect(img, cx-8, minLabelY-6, 16, 12, isExactoInk); n < 10 {
		t.Errorf("exactograph minute numeral 30 has %d ink px, want black labels on the pink track", n)
	}
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(side)
	assertRay(t, img, "exactograph hour hand", 1, hour, tileH*0.10, 2, 5, isWhiteInk)
	assertRay(t, img, "exactograph minute hand", 1, minute, tileH*0.20, 2, 5, isWhiteInk)
	assertRay(t, img, "exactograph second needle", 1, deg(180), tileH*0.40, 2, 3, func(c color.RGBA) bool {
		return c.A > 200 && abs8(int(c.R), 176) < 30 && abs8(int(c.G), 176) < 30
	})
}

func TestNumeralsMonoFaceHandsAndDigit(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	tt := renderFace(t, faceNumeralsMono, false, testSize, now)
	img := tt.Image()
	hour := deg((10 + 9.0/60 + 30.0/3600) * 30)
	minute := deg((9 + 30.0/60) * 6)
	tileH := float64(testSize - toolbarHeight - 12)
	assertRay(t, img, "mono hour hand", 1, hour, tileH*0.20, 2, 6, isMonoHandInk)
	assertRay(t, img, "mono minute hand", 1, minute, tileH*0.34, 2, 6, isMonoHandInk)
	assertRay(t, img, "mono second hand", 1, deg(180), tileH*0.35, 2, 3, isOrange)
	if n := sampleRay(img, 1, deg(0), tileH*0.045, 2, isOrange); n == 0 {
		t.Error("mono second tail has no orange pixels above the hub")
	}
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	h := side * 0.78
	digitW := monoAspect * h
	width := 2*digitW + side*0.045
	x0 := tileX + (side-width)/2
	barX := int(x0 + digitW*0.44)
	y0 := int(tileY + (side-h)/2)
	if n := sampleRect(img, barX, y0+40, 8, 30, isMonoMagenta); n < 24 {
		t.Errorf("mono hour 1 bar has %d magenta px, want a solid slab", n)
	}
	zeroX := int(x0 + digitW + side*0.045)
	if n := sampleRect(img, zeroX+6, y0+40, 10, 30, isMonoMagenta); n < 24 {
		t.Errorf("mono hour 0 left wall has %d magenta px, want a solid wall", n)
	}
	slitX := int(x0 + digitW + side*0.045 + digitW*0.42)
	if n := sampleRect(img, slitX, y0+60, 5, 24, isNearBlack); n < 20 {
		t.Errorf("mono hour 0 counter has %d black px, want a narrow open slit", n)
	}
}

func TestNumeralsMonoSingleDigitHour(t *testing.T) {
	dusk := time.Date(2026, 6, 15, 14, 5, 0, 0, clock.Belgrade)
	tt := renderFace(t, faceNumeralsMono, false, testSize, dusk)
	img := tt.Image()
	side := float32(testSize - toolbarHeight - 12)
	tileX := (float32(testSize) - side) / 2
	tileY := toolbarHeight + (float32(testSize-toolbarHeight)-side)/2
	h := side * 0.88
	digitW := monoAspect * h
	x0 := tileX + (side-digitW)/2
	if n := sampleRect(img, int(x0-10), int(tileY+40), 8, 40, isMonoMagenta); n > 0 {
		t.Errorf("mono single-digit hour has %d magenta px left of the digit, want one centered giant digit", n)
	}
	if n := sampleRect(img, int(x0+digitW*0.42), int(tileY+40), 8, 30, isMonoMagenta); n < 20 {
		t.Errorf("mono single-digit hour has only %d magenta px at the digit center, want the giant digit inside the tile", n)
	}
}

func TestNumeralsDuoFaceSingleDigitHourAndTwelveHourDial(t *testing.T) {
	dusk := time.Date(2026, 6, 15, 14, 5, 0, 0, clock.Belgrade)
	tt := renderFace(t, faceNumeralsDuo, false, testSize, dusk)
	img := tt.Image()
	g := duoGridAt(testSize)
	x0 := g.tileX + (g.side-g.rowWidth("2"))/2
	topBarY := int(g.tileY + g.pad + g.h*0.09)
	if n := sampleRect(img, int(x0+watchDigitAspect*g.h/2)-4, topBarY, 9, 6, isDuoPeriwinkle); n < 9 {
		t.Errorf("numerals duo hour 2 top bar at 14:05 has %d periwinkle px, want a single 12-hour digit", n)
	}
	leftGap := int(x0 - 14)
	if n := sampleRect(img, leftGap, topBarY-2, 12, 10, isDuoPeriwinkle); n > 0 {
		t.Errorf("numerals duo single-digit hour has %d periwinkle px left of the digit, want one centered digit", n)
	}
	rightEdge := g.tileX + g.side - g.pad
	if n := sampleRect(img, int(rightEdge)-14, int(g.tileY+g.pad+g.h/2), 12, 12, isDuoPeriwinkle); n > 0 {
		t.Errorf("numerals duo single-digit hour has %d periwinkle px near the right edge, want the digit centered", n)
	}
}
