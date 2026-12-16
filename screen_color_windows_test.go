//go:build windows

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestEyedropperCursorPNGDecodes(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(eyedropperPNG))
	if err != nil {
		t.Fatalf("decoding embedded cursor PNG: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 32 || bounds.Dy() != 32 {
		t.Fatalf("cursor PNG size = %dx%d, want 32x32", bounds.Dx(), bounds.Dy())
	}
	opaque, opaqueOffCenter := 0, 0
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			_, _, _, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			if a == 0xffff {
				opaque++
				if x != 16 || y != 16 {
					opaqueOffCenter++
				}
			}
		}
	}
	if opaque == 0 {
		t.Error("cursor PNG has no opaque pixels")
	}
	if opaqueOffCenter == 0 {
		t.Error("cursor PNG has no opaque pixels away from the center")
	}
	w, h, pixels := cursorDIBPixels(img)
	if w != 32 || h != 32 || len(pixels) != 32*32*4 {
		t.Errorf("cursor DIB = %dx%d with %d bytes, want 32x32 with %d bytes", w, h, len(pixels), 32*32*4)
	}
}

func TestCursorDIBPixelsBGRA(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	src.SetNRGBA(0, 1, color.NRGBA{R: 255, G: 0, B: 0, A: 0})
	src.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 20, B: 30, A: 64})
	_, _, pixels := cursorDIBPixels(src)
	if len(pixels) != 16 {
		t.Fatalf("conversion has %d bytes, want 16 bytes", len(pixels))
	}
	want := []byte{
		50, 100, 200, 255,
		50, 100, 200, 128,
		0, 0, 255, 0,
		30, 20, 10, 64,
	}
	for i := range want {
		if pixels[i] != want[i] {
			t.Errorf("BGRA byte %d = %d, want %d (pixels = %v)", i, pixels[i], want[i], pixels)
			break
		}
	}
}
