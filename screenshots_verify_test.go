package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func screenshotWallTime(stem string) (time.Time, error) {
	rest := stem
	if i := strings.Index(stem, "-"); i >= 0 {
		if _, err := parseClock(stem[:i]); err != nil {
			rest = stem[i+1:]
		}
	}
	shown, err := time.Parse("15-04-05", rest)
	if err != nil {
		return time.Time{}, fmt.Errorf("name must be HH-MM-SS or place-HH-MM-SS: %w", err)
	}
	return shown, nil
}

func parseClock(token string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(token, "%d", &n); err != nil {
		return 0, err
	}
	if len(token) != 2 {
		return 0, fmt.Errorf("%q is not a two-digit field", token)
	}
	for _, r := range token {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("%q is not numeric", token)
		}
	}
	return n, nil
}

func TestCommittedScreenshotsShowRequestedTime(t *testing.T) {
	paths, err := filepath.Glob("screenshots/*.png")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 3 {
		t.Fatalf("found %d screenshots, want at least 3", len(paths))
	}
	for _, p := range paths {
		stem := strings.TrimSuffix(filepath.Base(p), ".png")
		shown, err := screenshotWallTime(stem)
		if err != nil {
			t.Errorf("screenshot %s: %v", p, err)
			continue
		}
		t.Run(stem, func(t *testing.T) {
			f, err := os.Open(p)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				t.Fatalf("decoding %s: %v", p, err)
			}
			b := img.Bounds()
			if b.Dx() != b.Dy() {
				t.Fatalf("%s is %dx%d, want square", p, b.Dx(), b.Dy())
			}
			scale := float64(b.Dx()) / testSize

			h, m, s := shown.Clock()
			hour := deg((float64(h%12) + float64(m)/60 + float64(s)/3600) * 30)
			minute := deg((float64(m) + float64(s)/60) * 6)
			second := deg(float64(s) * 6)

			// At a whole minute the red second hand runs over the hour and
			// minute hands and splits their dark blocks; the thresholds
			// leave room for that overlap and for the other renderer's
			// antialiasing.
			assertRay(t, img, p+" hour hand", scale, hour, hourR, 3, 12, isDark)
			assertRay(t, img, p+" minute hand", scale, minute, minuteR, 3, 12, isDark)
			assertRay(t, img, p+" second hand", scale, second, secondR, 4, 6, isRed)

			cx, cy := faceCenter()
			if c := pixelAt(img, int(float64(cx)*scale), int(float64(cy)*scale)); !isDark(c) {
				t.Errorf("%s center = %v, want the dark hub", p, c)
			}
			// The bare-face sample sits at 195°, between ticks, numerals
			// and hands for every committed time.
			if n := sampleRay(img, scale, deg(195), bareR, 3, isCream); n < 20 {
				t.Errorf("%s face sample has %d cream pixels of 49", p, n)
			}
			// The window is frameless and transparent, so the corners stay
			// empty outside the face's inset circle.
			if a := pixelAt(img, 1, 1).A; a != 0 {
				t.Errorf("%s corner alpha = %d, want 0", p, a)
			}
		})
	}
}
