package main

import (
	"bytes"
	"global-clock/clock"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var scriptInkTestNow = time.Date(2026, 6, 15, 16, 42, 0, 0, time.UTC)

func TestScriptInkSpecNormalization(t *testing.T) {
	gradients := []string{"sunset", "ocean", "aurora", "candy", "gold", "neon", "galaxy", "mint"}
	glass := []string{"clear", "frosted", "prism"}
	for _, kind := range []string{scriptInkKindGradient, scriptInkKindGlass} {
		ids := gradients
		prefix := "ink_gradient_"
		if kind == scriptInkKindGlass {
			ids = glass
			prefix = "ink_glass_"
		}
		got := scriptInkPresetsFor(kind)
		if len(got) != len(ids) {
			t.Fatalf("%s presets = %d, want %d", kind, len(got), len(ids))
		}
		for i, id := range ids {
			p := got[i]
			if p.ID != id || p.Kind != kind || p.LabelKey != prefix+id {
				t.Errorf("preset %d = %+v, want %s %s with key %s%s", i, p, kind, id, prefix, id)
			}
			if got := langEN.tr(p.LabelKey); got == p.LabelKey || got == "" {
				t.Errorf("English label missing for %s", p.LabelKey)
			}
			if got := langZH.tr(p.LabelKey); got == p.LabelKey || got == "" {
				t.Errorf("Chinese label missing for %s", p.LabelKey)
			}
		}
	}
	for _, p := range scriptInkPresetsFor(scriptInkKindGradient) {
		if len(p.Stops) < 2 || len(p.Stops) > 4 {
			t.Errorf("%s has %d stops, want 2 to 4", p.ID, len(p.Stops))
		}
		if p.Stops[0].At != 0 || p.Stops[len(p.Stops)-1].At != 1 {
			t.Errorf("%s stops = %+v, want 0..1 span", p.ID, p.Stops)
		}
		for i := 1; i < len(p.Stops); i++ {
			if p.Stops[i].At <= p.Stops[i-1].At {
				t.Errorf("%s stop positions not increasing: %+v", p.ID, p.Stops)
			}
		}
	}
	for _, kind := range []string{scriptInkKindSolid, scriptInkKindGradient, scriptInkKindGlass} {
		if key := scriptInkKindLabelKey(kind); langEN.tr(key) == key || langZH.tr(key) == key {
			t.Errorf("label key %q missing a translation", key)
		}
	}
	cases := map[string]string{
		"":                      "",
		"#ef4444":               "#ef4444",
		"gradient:sunset":       "gradient:sunset",
		" Gradient : Ocean ":    "gradient:ocean",
		"gradient:galaxy":       "gradient:galaxy",
		"GRADIENT:MINT":         "gradient:mint",
		"glass:clear":           "glass:clear",
		" GLASS : Prism ":       "glass:prism",
		"glass:":                "",
		"gradient:":             "",
		"gradient:nope":         "",
		"glass:nope":            "",
		"glass":                 "",
		"gradient:sunset:extra": "",
		"red":                   "",
		"solid:red":             "",
		"glass:frosted:clear":   "",
		"#123456":               "#123456",
		"  #3B82F680  ":         "#3b82f680",
	}
	for in, want := range cases {
		if got := normalizeScriptColor(in); got != want {
			t.Errorf("normalizeScriptColor(%q) = %q, want %q", in, got, want)
		}
	}
	kindCases := map[string]string{
		"":               scriptInkKindSolid,
		"auto":           scriptInkKindSolid,
		"#f00":           scriptInkKindSolid,
		"bogus":          scriptInkKindSolid,
		"gradient:ocean": scriptInkKindGradient,
		"glass:frosted":  scriptInkKindGlass,
	}
	for in, want := range kindCases {
		if got := scriptInkKind(in); got != want {
			t.Errorf("scriptInkKind(%q) = %q, want %q", in, got, want)
		}
	}
	if scriptColorOptionKey("gradient:ocean") != "" || scriptColorOptionKey("glass:clear") != "" {
		t.Error("gradient or glass spec selects a solid palette dot")
	}
	if got := defaultScriptInkSpec(scriptInkKindGradient); got != "gradient:sunset" {
		t.Errorf("default gradient spec = %q, want gradient:sunset", got)
	}
	if got := defaultScriptInkSpec(scriptInkKindGlass); got != "glass:clear" {
		t.Errorf("default glass spec = %q, want glass:clear", got)
	}
	if got := defaultScriptInkSpec(scriptInkKindSolid); got != "" {
		t.Errorf("default solid spec = %q, want empty auto", got)
	}
	if _, ok := scriptInkPresetFor("gradient:ocean"); !ok {
		t.Error("scriptInkPresetFor gradient:ocean failed")
	}
	if _, ok := scriptInkPresetFor("glass:prism"); !ok {
		t.Error("scriptInkPresetFor glass:prism failed")
	}
	if _, ok := scriptInkPresetFor("#ffffff"); ok {
		t.Error("scriptInkPresetFor accepted a solid color")
	}
}

func TestScriptInkPrefsRoundtrip(t *testing.T) {
	dir := t.TempDir()
	for _, spec := range []string{"gradient:sunset", "gradient:ocean", "glass:clear", "glass:prism", "#ef4444", ""} {
		path := filepath.Join(dir, "settings.json")
		if err := savePrefs(path, prefs{Face: faceScript, ScriptColor: spec}); err != nil {
			t.Fatalf("savePrefs(%q): %v", spec, err)
		}
		if got := loadPrefs(path).ScriptColor; got != spec {
			t.Errorf("script color roundtrip = %q, want %q", got, spec)
		}
	}
	bad := writePrefsFile(t, dir, "bad.json", `{"scriptColor": "gradient:unknown"}`)
	if got := loadPrefs(bad).ScriptColor; got != "" {
		t.Errorf("invalid gradient spec loaded as %q, want empty", got)
	}
	mixed := writePrefsFile(t, dir, "mixed.json", `{"scriptColor": " Glass : Frosted "}`)
	if got := loadPrefs(mixed).ScriptColor; got != "glass:frosted" {
		t.Errorf("mixed-case glass spec loaded as %q, want glass:frosted", got)
	}
}

func renderScriptInk(t *testing.T, spec string, dark, hour12 bool, lang Lang, size int, wallpaper string) *image.RGBA {
	t.Helper()
	w := &widget{face: faceScript, scriptColor: spec, systemDark: dark, hour12: hour12, lang: lang, pinned: defaultPinned}
	w.now = func(time.Time) time.Time { return scriptInkTestNow }
	if wallpaper != "" {
		if !w.setWallpaperSpec(wallpaper) {
			t.Fatalf("setWallpaperSpec(%q) failed", wallpaper)
		}
	}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: scriptInkTestNow})
	tt.Frame()
	return tt.Image()
}

func renderScriptPlacement(t *testing.T, spec, wallpaper, placement string, size int) *image.RGBA {
	t.Helper()
	w := &widget{face: faceScript, scriptColor: spec, lang: langEN, pinned: defaultPinned}
	w.now = func(time.Time) time.Time { return scriptInkTestNow }
	if wallpaper != "" {
		if !w.setWallpaperSpec(wallpaper) {
			t.Fatalf("setWallpaperSpec(%q) failed", wallpaper)
		}
	}
	w.setWallpaperPlacement(placement)
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: scriptInkTestNow})
	tt.Frame()
	return tt.Image()
}

func alphaBounds(img image.Image, minAlpha uint8) (minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if pixelAt(img, x, y).A > minAlpha {
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	return
}

func avgRegionColor(img image.Image, x0, x1, y0, y1 int, minAlpha uint8) (r, g, b, n float64) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := pixelAt(img, x, y)
			if c.A < minAlpha {
				continue
			}
			r += float64(c.R)
			g += float64(c.G)
			b += float64(c.B)
			n++
		}
	}
	if n == 0 {
		return 0, 0, 0, 0
	}
	return r / n, g / n, b / n, n
}

func countOpaque(img image.Image, minAlpha uint8) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if pixelAt(img, x, y).A >= minAlpha {
				n++
			}
		}
	}
	return n
}

func TestGradientScriptInkRendering(t *testing.T) {
	const size = 200
	ocean := renderScriptInk(t, "gradient:ocean", false, false, langEN, size, "")
	minX, minY, maxX, maxY := alphaBounds(ocean, 200)
	if maxX < minX || maxY < minY {
		t.Fatal("gradient ocean drew no ink")
	}
	if maxX-minX < size*70/100 {
		t.Errorf("gradient ink width = %d, want large fitted text", maxX-minX)
	}
	width := maxX - minX
	leftR, leftG, _, leftN := avgRegionColor(ocean, minX, minX+width*3/10, minY, maxY, 200)
	_, rightG, rightB, rightN := avgRegionColor(ocean, maxX-width*3/10, maxX, minY, maxY, 200)
	if leftN < 20 || rightN < 20 {
		t.Fatalf("gradient ink samples left=%v right=%v, want enough pixels", leftN, rightN)
	}
	if leftG-rightG < 40 {
		t.Errorf("ocean gradient left G %.1f vs right G %.1f, want cyan on the left and indigo on the right", leftG, rightG)
	}
	if rightB-leftR < 20 {
		t.Errorf("ocean gradient right B %.1f vs left R %.1f, want blue-dominant ink", rightB, leftR)
	}
	sunset := renderScriptInk(t, "gradient:sunset", false, false, langEN, size, "")
	if bytes.Equal(ocean.Pix, sunset.Pix) {
		t.Fatal("sunset gradient renders identically to ocean")
	}
	sMinX, sMinY, sMaxX, sMaxY := alphaBounds(sunset, 200)
	if sMaxX < sMinX {
		t.Fatal("gradient sunset drew no ink")
	}
	sLeftR, _, sLeftB, sLeftN := avgRegionColor(sunset, sMinX, sMinX+(sMaxX-sMinX)*3/10, sMinY, sMaxY, 200)
	if sLeftN < 20 {
		t.Fatalf("sunset left sample pixels = %v, want enough", sLeftN)
	}
	if sLeftR-sLeftB < 40 {
		t.Errorf("sunset left R %.1f B %.1f, want warm orange ink", sLeftR, sLeftB)
	}
	if sLeftR-leftR < 30 {
		t.Errorf("sunset left R %.1f vs ocean left R %.1f, want distinct preset colors", sLeftR, leftR)
	}
	deep := renderScriptInk(t, "gradient:galaxy", false, false, langEN, size, "")
	if bytes.Equal(deep.Pix, sunset.Pix) || bytes.Equal(deep.Pix, ocean.Pix) {
		t.Error("galaxy gradient renders identically to another preset")
	}
	if n := countOpaque(deep, 250); n < 300 {
		t.Errorf("galaxy gradient opaque pixels = %d, want visible ink", n)
	}
}

func TestGradientScriptInkCenteringAnd12Hour(t *testing.T) {
	const size = 200
	h24 := renderScriptInk(t, "gradient:aurora", false, false, langEN, size, "")
	h12 := renderScriptInk(t, "gradient:aurora", false, true, langEN, size, "")
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("gradient 12-hour face renders identically to 24-hour")
	}
	for name, img := range map[string]*image.RGBA{"24h": h24, "12h": h12} {
		minX, minY, maxX, maxY := alphaBounds(img, 200)
		if maxX < minX || maxY < minY {
			t.Fatalf("gradient %s drew no ink", name)
		}
		centerX := (float64(minX+maxX) + 1) / 2
		if diff := math.Abs(centerX - float64(size)/2); diff > 3 {
			t.Errorf("gradient %s ink center x = %.1f, want near %.1f (diff %.1f)", name, centerX, float64(size)/2, diff)
		}
		centerY := (float64(minY+maxY) + 1) / 2
		if diff := math.Abs(centerY - float64(size)/2); diff > 4 {
			t.Errorf("gradient %s ink center y = %.1f, want near %.1f (diff %.1f)", name, centerY, float64(size)/2, diff)
		}
	}
}

func inkMask(img image.Image) []bool {
	b := img.Bounds()
	mask := make([]bool, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if pixelAt(img, x, y).A >= 140 {
				mask[(y-b.Min.Y)*b.Dx()+(x-b.Min.X)] = true
			}
		}
	}
	return mask
}

func maskAverages(img image.Image, mask []bool) (r, g, b, n float64) {
	rect := img.Bounds()
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if !mask[(y-rect.Min.Y)*rect.Dx()+(x-rect.Min.X)] {
				continue
			}
			c := pixelAt(img, x, y)
			r += float64(c.R)
			g += float64(c.G)
			b += float64(c.B)
			n++
		}
	}
	if n == 0 {
		return 0, 0, 0, 0
	}
	return r / n, g / n, b / n, n
}

func TestGlassScriptInkRendering(t *testing.T) {
	const size = 160
	dir := t.TempDir()
	greenPath := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	bluePath := writeTestPNG(t, dir, "blue.png", color.RGBA{R: 0, G: 0, B: 220, A: 255})
	plain := renderScriptInk(t, "glass:clear", false, false, langEN, size, "")
	mask := inkMask(plain)
	masked := 0
	for _, in := range mask {
		if in {
			masked++
		}
	}
	if masked < 200 {
		t.Fatalf("glass ink mask has %d pixels, want visible glass text with no background", masked)
	}
	if n := countOpaque(plain, 180); n < 200 {
		t.Errorf("glass clear no-background has %d visible pixels, want >= 200", n)
	}
	green := renderScriptInk(t, "glass:clear", false, false, langEN, size, greenPath)
	blue := renderScriptInk(t, "glass:clear", false, false, langEN, size, bluePath)
	if bytes.Equal(green.Pix, blue.Pix) {
		t.Fatal("glass clear renders identically over green and blue backgrounds")
	}
	gr, gg, gb, gn := maskAverages(green, mask)
	br, bg, bb, bn := maskAverages(blue, mask)
	if gn < 100 || bn < 100 {
		t.Fatalf("glass mask samples green=%v blue=%v, want glyph pixels over background", gn, bn)
	}
	if (gg-gr)-(bg-br) < 60 {
		t.Errorf("glass greenness over green background %.1f vs blue background %.1f, want glass to refract the backdrop", gg-gr, bg-br)
	}
	if (bb-br)-(gb-gr) < 60 {
		t.Errorf("glass blueness over blue background %.1f vs green background %.1f, want glass to refract the backdrop", bb-br, gb-gr)
	}
	if math.Abs(gg-gb) < 40 && math.Abs(bg-bb) < 40 {
		t.Errorf("glass over green = (%.0f,%.0f,%.0f) and blue = (%.0f,%.0f,%.0f), want clearly different backdrop colors", gr, gg, gb, br, bg, bb)
	}
	frosted := renderScriptInk(t, "glass:frosted", false, false, langEN, size, "")
	prism := renderScriptInk(t, "glass:prism", false, false, langEN, size, "")
	if bytes.Equal(plain.Pix, frosted.Pix) || bytes.Equal(plain.Pix, prism.Pix) || bytes.Equal(frosted.Pix, prism.Pix) {
		t.Error("glass presets clear, frosted and prism do not render distinctly")
	}
	if n := countOpaque(frosted, 180); n < 200 {
		t.Errorf("frosted glass no-background visible pixels = %d, want >= 200", n)
	}
	if n := countOpaque(prism, 180); n < 200 {
		t.Errorf("prism glass no-background visible pixels = %d, want >= 200", n)
	}
	darkPlain := renderScriptInk(t, "glass:clear", true, false, langEN, size, "")
	if bytes.Equal(plain.Pix, darkPlain.Pix) {
		t.Error("dark theme glass renders identically to light theme without a background")
	}
	if n := countOpaque(darkPlain, 180); n < 200 {
		t.Errorf("dark theme glass no-background visible pixels = %d, want >= 200", n)
	}
	pr, pg, pb, pn := maskAverages(plain, mask)
	dr, dg, db, dn := maskAverages(darkPlain, mask)
	if pn < 100 || dn < 100 {
		t.Fatalf("glass fallback samples light=%v dark=%v", pn, dn)
	}
	lightLum := 0.2126*pr + 0.7152*pg + 0.0722*pb
	darkLum := 0.2126*dr + 0.7152*dg + 0.0722*db
	if darkLum <= lightLum {
		t.Errorf("dark theme glass fallback luminance %.1f, want brighter than light theme %.1f", darkLum, lightLum)
	}
}

func TestGlassScriptInkCenteringAnd12Hour(t *testing.T) {
	const size = 160
	h24 := renderScriptInk(t, "glass:clear", false, false, langEN, size, "")
	h12 := renderScriptInk(t, "glass:clear", false, true, langEN, size, "")
	if bytes.Equal(h24.Pix, h12.Pix) {
		t.Error("glass 12-hour face renders identically to 24-hour")
	}
	for name, img := range map[string]*image.RGBA{"24h": h24, "12h": h12} {
		minX, minY, maxX, maxY := alphaBounds(img, 140)
		if maxX < minX || maxY < minY {
			t.Fatalf("glass %s drew no ink", name)
		}
		centerX := (float64(minX+maxX) + 1) / 2
		if diff := math.Abs(centerX - float64(size)/2); diff > 3 {
			t.Errorf("glass %s ink center x = %.1f, want near %.1f (diff %.1f)", name, centerX, float64(size)/2, diff)
		}
		centerY := (float64(minY+maxY) + 1) / 2
		if diff := math.Abs(centerY - float64(size)/2); diff > 4 {
			t.Errorf("glass %s ink center y = %.1f, want near %.1f (diff %.1f)", name, centerY, float64(size)/2, diff)
		}
	}
}

func TestScriptInkPlaceTransition(t *testing.T) {
	for _, tc := range []struct {
		name string
		spec string
		size int
	}{
		{"gradient", "gradient:ocean", 200},
		{"glass", "glass:clear", 140},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{face: faceScript, scriptColor: tc.spec, pinned: defaultPinned}
			now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
			tt := ui.NewTesterWith(w.view, tc.size, tc.size, ui.TesterOptions{Now: now})
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			idx, ok := clock.FindPlace("shanghai")
			if !ok {
				t.Fatal("missing shanghai place")
			}
			w.zone = idx
			tt.Frame()
			if !w.placeAnimating {
				t.Fatal("script ink place transition did not start")
			}
			w.placeAnimStart = w.placeAnimStart.Add(-placeAnimDuration * 45 / 100)
			tt.Advance(20 * time.Millisecond)
			mid := append([]byte(nil), tt.Image().Pix...)
			if bytes.Equal(before, mid) {
				t.Errorf("%s script text transition did not move mid-flight", tc.name)
			}
			w.placeAnimStart = w.placeAnimStart.Add(-placeAnimDuration * 60 / 100)
			tt.Advance(20 * time.Millisecond)
			settled := tt.Image()
			if w.placeAnimating {
				t.Fatal("place transition still active after settling")
			}
			fresh := &widget{face: faceScript, scriptColor: tc.spec, zone: idx, pinned: defaultPinned}
			ftt := ui.NewTesterWith(fresh.view, tc.size, tc.size, ui.TesterOptions{Now: tt.Now()})
			ftt.Frame()
			top := toolbarHeight + 30
			h := tc.size - top - resizeZone
			if !bytes.Equal(
				litRegion(settled, 0, top, tc.size, h),
				litRegion(ftt.Image(), 0, top, tc.size, h),
			) {
				t.Errorf("settled %s transition differs from a fresh Shanghai render", tc.name)
			}
		})
	}
}

func TestScriptTextPlacementFillsGlyphs(t *testing.T) {
	const size = 200
	dir := t.TempDir()
	greenPath := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	bluePath := writeTestPNG(t, dir, "blue.png", color.RGBA{R: 0, G: 0, B: 220, A: 255})
	text := renderScriptPlacement(t, "", greenPath, wallpaperPlacementText, size)
	for _, pt := range [][2]int{{20, 20}, {size - 30, 20}, {size / 2, 8}} {
		if c := pixelAt(text, pt[0], pt[1]); c.A != 0 {
			t.Errorf("text placement pixel at %v = %v, want transparent window outside the glyphs", pt, c)
		}
	}
	cover := renderScriptPlacement(t, "", greenPath, "", size)
	if c := pixelAt(cover, 20, 20); !isBackgroundGreen(c) {
		t.Errorf("cover placement corner pixel = %v, want green window", c)
	}
	if bytes.Equal(text.Pix, cover.Pix) {
		t.Fatal("text placement renders identically to cover")
	}
	blue := renderScriptPlacement(t, "", bluePath, wallpaperPlacementText, size)
	if bytes.Equal(text.Pix, blue.Pix) {
		t.Fatal("text placement renders identically over green and blue wallpapers")
	}
	mask := inkMask(renderScriptInk(t, "", false, false, langEN, size, ""))
	gr, gg, _, gn := maskAverages(text, mask)
	_, bgr, bb, bn := maskAverages(blue, mask)
	if gn < 100 || bn < 100 {
		t.Fatalf("glyph mask samples green=%v blue=%v, want enough glyph pixels", gn, bn)
	}
	if gg-gr < 60 {
		t.Errorf("green wallpaper glyph g-r = %.1f, want green-dominant ink in the glyphs", gg-gr)
	}
	if bb-bgr < 60 {
		t.Errorf("blue wallpaper glyph b-g = %.1f, want blue-dominant ink in the glyphs", bb-bgr)
	}
}

func TestDynamicWallpaperFillsScriptGlyphs(t *testing.T) {
	const size = 200
	for _, spec := range []string{"live:aurora", dayCycleSpec} {
		t.Run(spec, func(t *testing.T) {
			w := &widget{face: faceScript, lang: langEN, pinned: defaultPinned}
			w.now = func(time.Time) time.Time { return scriptInkTestNow }
			if !w.setWallpaperSpec(spec) {
				t.Fatalf("setWallpaperSpec(%q) failed", spec)
			}
			w.setWallpaperPlacement(wallpaperPlacementText)
			tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: scriptInkTestNow})
			tt.Frame()
			first := tt.Image()
			for _, pt := range [][2]int{{20, 20}, {size - 30, 20}, {size / 2, 8}} {
				if c := pixelAt(first, pt[0], pt[1]); c.A != 0 {
					t.Errorf("text placement corner pixel at %v = %v, want transparent window outside the glyphs", pt, c)
				}
			}
			tt.Advance(2 * time.Second)
			tt.Frame()
			second := tt.Image()
			for _, pt := range [][2]int{{20, 20}, {size - 30, 20}, {size / 2, 8}} {
				if c := pixelAt(second, pt[0], pt[1]); c.A != 0 {
					t.Errorf("text placement corner pixel at %v after two seconds = %v, want transparent window outside the glyphs", pt, c)
				}
			}
			if bytes.Equal(first.Pix, second.Pix) {
				t.Error("text placement renders identical frames two seconds apart, want the animated wallpaper inside the glyphs")
			}
			cover := renderScriptPlacement(t, "", spec, "", size)
			if bytes.Equal(first.Pix, cover.Pix) {
				t.Fatal("text placement renders identically to cover")
			}
			for _, pt := range [][2]int{{20, 20}, {size - 30, 20}} {
				if c := pixelAt(cover, pt[0], pt[1]); c.A == 0 {
					t.Errorf("cover corner pixel at %v = %v, want opaque wallpaper", pt, c)
				}
			}
			mask := inkMask(renderScriptInk(t, "", false, false, langEN, size, ""))
			_, _, _, n := maskAverages(first, mask)
			if n < 100 {
				t.Errorf("glyph mask samples = %v, want enough glyph pixels carrying the wallpaper", n)
			}
		})
	}
}

func TestFlipFaceIgnoresTextPlacement(t *testing.T) {
	dir := t.TempDir()
	path := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	now := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	render := func(placement string) []byte {
		cfg := wallpaperConfig{Mode: wallpaperModeSingle, Spec: path, Placement: placement}
		w := &widget{
			face:       faceFlip,
			hour12:     true,
			pinned:     defaultPinned,
			wallpaper:  cfg,
			wallpapers: faceWallpapers{faceBackgroundFlip: cfg, faceBackgroundScript: defaultWallpaperConfig()},
		}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		top := toolbarHeight + 30
		h := testSize - top - resizeZone
		return litRegion(tt.Image(), 0, top, testSize, h)
	}
	if !bytes.Equal(render(wallpaperPlacementText), render("")) {
		t.Error("flip face pixels changed by wallpaper placement text")
	}
}

func TestScriptTextPlacementPlaceTransition(t *testing.T) {
	const size = 200
	dir := t.TempDir()
	greenPath := writeTestPNG(t, dir, "green.png", color.RGBA{R: 0, G: 200, B: 0, A: 255})
	w := &widget{face: faceScript, pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	if !w.setWallpaperSpec(greenPath) {
		t.Fatal("setWallpaperSpec failed")
	}
	w.setWallpaperPlacement(wallpaperPlacementText)
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	idx, ok := clock.FindPlace("shanghai")
	if !ok {
		t.Fatal("missing shanghai place")
	}
	w.zone = idx
	tt.Frame()
	if !w.placeAnimating {
		t.Fatal("text placement place transition did not start")
	}
	w.placeAnimStart = w.placeAnimStart.Add(-placeAnimDuration * 45 / 100)
	tt.Advance(20 * time.Millisecond)
	mid := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(before, mid) {
		t.Error("text placement transition did not move mid-flight")
	}
	w.placeAnimStart = w.placeAnimStart.Add(-placeAnimDuration * 60 / 100)
	tt.Advance(20 * time.Millisecond)
	settled := tt.Image()
	if w.placeAnimating {
		t.Fatal("place transition still active after settling")
	}
	fresh := &widget{face: faceScript, zone: idx, pinned: defaultPinned}
	if !fresh.setWallpaperSpec(greenPath) {
		t.Fatal("fresh setWallpaperSpec failed")
	}
	fresh.setWallpaperPlacement(wallpaperPlacementText)
	ftt := ui.NewTesterWith(fresh.view, size, size, ui.TesterOptions{Now: tt.Now()})
	ftt.Frame()
	top := toolbarHeight + 30
	h := size - top - resizeZone
	if !bytes.Equal(litRegion(settled, 0, top, size, h), litRegion(ftt.Image(), 0, top, size, h)) {
		t.Error("settled text placement transition differs from a fresh render")
	}
}

func TestGlassScriptInkFaceSwitch(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, time.UTC)
	const size = 160
	w := &widget{face: faceClassic, scriptColor: "glass:clear", pinned: defaultPinned}
	tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
	tt.Frame()
	top := toolbarHeight + 30
	h := size - top - resizeZone
	before := append([]byte(nil), litRegion(tt.Image(), 0, top, size, h)...)
	w.face = faceScript
	tt.Frame()
	if !w.switchAnimating || w.switchFrom != faceClassic {
		t.Fatal("face transition to glass script did not start")
	}
	w.switchStart = w.switchStart.Add(-faceAnimDuration / 2)
	tt.Advance(20 * time.Millisecond)
	mid := append([]byte(nil), litRegion(tt.Image(), 0, top, size, h)...)
	if bytes.Equal(before, mid) {
		t.Error("glass face transition did not move mid-flight")
	}
	tt.Advance(20 * time.Millisecond)
	mid2 := tt.Image()
	visible := 0
	for y := top; y < size-resizeZone; y++ {
		for x := 0; x < size; x++ {
			if pixelAt(mid2, x, y).A > 50 {
				visible++
			}
		}
	}
	if visible < 100 {
		t.Errorf("mid glass face transition has %d visible pixels, want visible glass text", visible)
	}
	w.switchStart = w.switchStart.Add(-faceAnimDuration * 60 / 100)
	tt.Advance(20 * time.Millisecond)
	if w.switchAnimating {
		t.Fatal("glass face transition still active after settling")
	}
	settled := append([]byte(nil), litRegion(tt.Image(), 0, top, size, h)...)
	fresh := &widget{face: faceScript, scriptColor: "glass:clear", pinned: defaultPinned}
	ftt := ui.NewTesterWith(fresh.view, size, size, ui.TesterOptions{Now: now})
	ftt.Frame()
	if !bytes.Equal(settled, litRegion(ftt.Image(), 0, top, size, h)) {
		t.Error("settled glass face transition differs from a fresh glass script render")
	}
}

func TestScriptInkDoesNotAffectOtherFaces(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, time.UTC)
	for _, face := range []int{faceClassic, faceFlip} {
		def := renderFace(t, face, false, 200, now)
		for _, spec := range []string{"gradient:ocean", "glass:clear"} {
			w := &widget{face: face, scriptColor: spec, pinned: defaultPinned}
			w.now = func(time.Time) time.Time { return now }
			tt := ui.NewTesterWith(w.view, 200, 200, ui.TesterOptions{Now: now})
			tt.Frame()
			if !bytes.Equal(def.Image().Pix, tt.Image().Pix) {
				t.Errorf("face %d rendering changed by script ink %s", face, spec)
			}
		}
	}
}
