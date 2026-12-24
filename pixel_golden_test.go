package main

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestPixelSceneGolden(t *testing.T) {
	day := createPixelDay(pixelTestHours(), "6:12", "19:48", false)
	cases := []struct {
		name  string
		h     float64
		step  float64
		rainT float64
		want  string
	}{
		{"rain1430", 14.25, 3.5, 3.5, "68dd50b018d8a53fb64f29099fbfe99d8d8177ff5e3b9781f9651a561988f3c8"},
		{"night2380", 23.8, 7.25, 0, "da95f3d75aa7e099d5104ba7a39dacbcc4b807b08f9d9c61fda837644e468e24"},
		{"dawn0633", 6.33, 1.5, 0, "f5d087e5faec9c40921e71d832df483296c6c457fd6d3b561c6e6077c468c19c"},
		{"snow0400", 4.0, 2.75, 0, "9e4a79574cf9c02836e07927c1573a0f683ecc5732ceccb1ed649b650c44553c"},
	}
	for _, c := range cases {
		sc := newPixelScene()
		P := pixelPaletteAt(day, c.h)
		sc.render(day, P, pixelSceneState{Hour: c.h, T: c.step, RainT: c.rainT})
		sum := sha256.Sum256(sc.idx)
		got := hex.EncodeToString(sum[:])
		if got != c.want {
			t.Errorf("%s: sha256 = %s, want %s (TS golden)", c.name, got, c.want)
		}
	}
	overlays := []struct {
		name  string
		h     float64
		step  float64
		rainT float64
		temp  float64
		press float64
		want  string
	}{
		{"nighttemp", 23.8, 7.25, 0, 5.37, 0, "81f288e411ffedc9ee5fa8d9211aff6043f069f7ede909fc3b4a99097a54f9fb"},
		{"raintemp", 14.25, 3.5, 3.5, 19.4, 0.5, "d363487b97daa7eaa83471adc2d747aee56c9c7f9420fdbc58c49d3a94966d29"},
		{"snowtemp", 4.0, 2.75, 0, -3.25, 0, "0fcc21365a6f2228081a9456e6ddd051a6e20c0ae1986566fafb23eec1c3ff63"},
	}
	for _, c := range overlays {
		sc := newPixelScene()
		P := pixelPaletteAt(day, c.h)
		sc.render(day, P, pixelSceneState{Hour: c.h, T: c.step, RainT: c.rainT})
		drawPixelTemperature(sc.idx, c.temp)
		drawPixelStrip(sc.idx, day, c.h, c.press, 1.1, false)
		sum := sha256.Sum256(sc.idx)
		got := hex.EncodeToString(sum[:])
		if got != c.want {
			t.Errorf("%s: sha256 = %s, want %s (TS golden)", c.name, got, c.want)
		}
	}
}
