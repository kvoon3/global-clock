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
	g := duoGrid{side: side, pad: side * 0.05, gap: side * 0.03}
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
