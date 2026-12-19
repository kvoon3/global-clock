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
	if n := countOpaque(plain, 150); n < 200 {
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
	if n := countOpaque(frosted, 150); n < 200 {
		t.Errorf("frosted glass no-background visible pixels = %d, want >= 200", n)
	}
	if n := countOpaque(prism, 150); n < 200 {
		t.Errorf("prism glass no-background visible pixels = %d, want >= 200", n)
	}
	darkPlain := renderScriptInk(t, "glass:clear", true, false, langEN, size, "")
	if bytes.Equal(plain.Pix, darkPlain.Pix) {
		t.Error("dark theme glass renders identically to light theme without a background")
	}
	if n := countOpaque(darkPlain, 150); n < 200 {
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

func flatDesktop(v uint8) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 240, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 240; x++ {
			img.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: 255})
		}
	}
	return img
}

func compositeOverDesktop(desk *image.RGBA, img image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, 240, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 240; x++ {
			out.SetRGBA(x, y, desk.RGBAAt(x, y))
		}
	}
	for y := 0; y < 240; y++ {
		for x := 0; x < 240; x++ {
			c := pixelAt(img, x, y)
			a := float32(c.A) / 255
			if a <= 0 {
				continue
			}
			d := out.RGBAAt(x, y)
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(float32(c.R) + float32(d.R)*(1-a)),
				G: uint8(float32(c.G) + float32(d.G)*(1-a)),
				B: uint8(float32(c.B) + float32(d.B)*(1-a)),
				A: 255,
			})
		}
	}
	return out
}

func glassMask(img image.Image) (n int, minX, minY, maxX, maxY int) {
	minX, minY, maxX, maxY = 1<<30, 1<<30, -1, -1
	for y := 0; y < 240; y++ {
		for x := 0; x < 240; x++ {
			if pixelAt(img, x, y).A >= 100 {
				n++
				minX = min(minX, x)
				minY = min(minY, y)
				maxX = max(maxX, x)
				maxY = max(maxY, y)
			}
		}
	}
	return
}

func maskDesktopDelta(a, b, raw image.Image, minX, minY, maxX, maxY int) float64 {
	sum, n := 0.0, 0.0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if pixelAt(raw, x, y).A < 100 {
				continue
			}
			ca, cb := pixelAt(a, x, y), pixelAt(b, x, y)
			d := (int(ca.R) - int(cb.R) + int(ca.G) - int(cb.G) + int(ca.B) - int(cb.B)) / 3
			if d < 0 {
				d = -d
			}
			sum += float64(d)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / n
}

func TestGlassScriptInkNoBackgroundAppearance(t *testing.T) {
	const size = 240
	lightDesk := flatDesktop(238)
	darkDesk := flatDesktop(25)

	clearInk := renderScriptInk(t, "glass:clear", false, false, langEN, size, "")
	cn, cMinX, cMinY, cMaxX, cMaxY := glassMask(clearInk)
	if cn < 200 {
		t.Fatalf("glass clear ink pixels = %d, want visible ink", cn)
	}
	overLight := compositeOverDesktop(lightDesk, clearInk)
	overDark := compositeOverDesktop(darkDesk, clearInk)
	clearDelta := maskDesktopDelta(overLight, overDark, clearInk, cMinX, cMinY, cMaxX, cMaxY)
	t.Logf("clear glass desktop show-through delta %.1f", clearDelta)
	if clearDelta < 20 {
		t.Errorf("clear glass ink shows %.1f mean level difference between light and dark desktops, want the desktop to show through the glass", clearDelta)
	}

	frosted := renderScriptInk(t, "glass:frosted", false, false, langEN, size, "")
	fn, fMinX, fMinY, fMaxX, fMaxY := glassMask(frosted)
	if fn < 200 {
		t.Fatalf("glass frosted ink pixels = %d, want visible ink", fn)
	}
	frostedDelta := maskDesktopDelta(compositeOverDesktop(lightDesk, frosted), compositeOverDesktop(darkDesk, frosted), frosted, fMinX, fMinY, fMaxX, fMaxY)
	t.Logf("frosted glass desktop show-through delta %.1f", frostedDelta)
	if frostedDelta < 8 {
		t.Errorf("frosted glass shows %.1f mean desktop difference, want some translucency", frostedDelta)
	}
	if frostedDelta >= clearDelta {
		t.Errorf("frosted desktop difference %.1f >= clear %.1f, want frost more opaque than clear", frostedDelta, clearDelta)
	}

	shadow := compositeOverDesktop(lightDesk, clearInk)
	dark := 0
	for y := cMaxY + 2; y <= cMaxY+7; y++ {
		for x := cMinX; x <= cMaxX; x++ {
			c := pixelAt(shadow, x, y)
			drop := 238 - int(c.R)
			if drop >= 15 && int(c.B)-int(c.R) <= 6 {
				dark++
			}
		}
	}
	t.Logf("neutral shadow pixels below the ink: %d", dark)
	if dark < 20 {
		t.Errorf("found %d neutral pixels below the ink darkened by 15+ levels over a 238 desktop, want a drop shadow under no-background glass text", dark)
	}
}
