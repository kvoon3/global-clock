package main

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseScriptColor(t *testing.T) {
	cases := []struct {
		in   string
		want ui.Color
		ok   bool
	}{
		{"#f00", ui.RGB(255, 0, 0), true},
		{"#0f08", ui.Color{R: 0, G: 255, B: 0, A: 136}, true},
		{"#EF4444", ui.RGB(239, 68, 68), true},
		{"  #3b82f680 ", ui.Color{R: 59, G: 130, B: 246, A: 128}, true},
		{"", ui.Color{}, false},
		{"#", ui.Color{}, false},
		{"#12", ui.Color{}, false},
		{"#12345", ui.Color{}, false},
		{"#1234567", ui.Color{}, false},
		{"#123456789", ui.Color{}, false},
		{"#gggggg", ui.Color{}, false},
		{"ef4444", ui.Color{}, false},
		{"red", ui.Color{}, false},
	}
	for _, tc := range cases {
		got, ok := parseScriptColor(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseScriptColor(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestFormatAndNormalizeScriptColor(t *testing.T) {
	if got := formatScriptColor(ui.Hex("#EF4444")); got != "#ef4444" {
		t.Errorf("format opaque = %q, want #ef4444", got)
	}
	if got := formatScriptColor(ui.Color{R: 1, G: 2, B: 3, A: 128}); got != "#01020380" {
		t.Errorf("format alpha = %q, want #01020380", got)
	}
	normalizeCases := map[string]string{
		"":              "",
		"   ":           "",
		"red":           "",
		"auto":          "",
		"system":        "",
		"default":       "",
		"ef4444":        "",
		" #F00 ":        "#ff0000",
		"#0f08":         "#00ff0088",
		"#3B82F6":       "#3b82f6",
		"#3b82f6ff":     "#3b82f6",
		"  #3B82F680  ": "#3b82f680",
	}
	for in, want := range normalizeCases {
		if got := normalizeScriptColor(in); got != want {
			t.Errorf("normalizeScriptColor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScriptColorOptionSelection(t *testing.T) {
	if len(scriptColorOptions) != 13 {
		t.Fatalf("scriptColorOptions has %d entries, want 13", len(scriptColorOptions))
	}
	if scriptColorOptions[0].Key != "auto" || !scriptColorOptions[0].Auto {
		t.Errorf("first option = %+v, want auto", scriptColorOptions[0])
	}
	last := scriptColorOptions[len(scriptColorOptions)-1]
	if last.Key != "custom" || !last.Custom {
		t.Errorf("last option = %+v, want custom", last)
	}
	cases := map[string]string{
		"":            "auto",
		"auto":        "auto",
		"invalid":     "auto",
		"#ffffff":     "white",
		"#000000":     "black",
		"#EF4444":     "red",
		"#3b82f6ff":   "blue",
		"#ec4899":     "pink",
		"#123456":     "custom",
		"#ef444480":   "custom",
		"#00ff0088":   "custom",
		"#9ca3af":     "gray",
		"#14b8a6":     "teal",
		"#a855f7":     "purple",
		"#f97316":     "orange",
		"#eab308":     "yellow",
		"#22c55e":     "green",
	}
	for in, want := range cases {
		if got := scriptColorOptionKey(in); got != want {
			t.Errorf("scriptColorOptionKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveScriptInk(t *testing.T) {
	if got := resolveScriptInk("", false); got != handwrittenPalette(false).hand {
		t.Errorf("default light ink = %v, want palette hand", got)
	}
	if got := resolveScriptInk("", true); got != handwrittenPalette(true).hand {
		t.Errorf("default dark ink = %v, want palette hand", got)
	}
	if got := resolveScriptInk("#ef4444", false); got != ui.Hex("#ef4444") {
		t.Errorf("custom ink = %v, want #ef4444", got)
	}
	if got := resolveScriptInk("#3b82f680", true); got != ui.Hex("#3b82f680") {
		t.Errorf("custom alpha ink = %v, want #3b82f680", got)
	}
}

func TestScriptColorDotRendering(t *testing.T) {
	render := func(opt scriptColorOption, selected, hovered bool) *ui.Tester {
		view := func(c *ui.Context) {
			c.Root().Background(ui.Transparent)
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				drawScriptColorDot(p, opt, 20, 20, 8.5, selected, hovered)
			})
		}
		tt := ui.NewTesterWith(view, 40, 40, ui.TesterOptions{})
		tt.Frame()
		return tt
	}
	find := func(key string) scriptColorOption {
		for _, opt := range scriptColorOptions {
			if opt.Key == key {
				return opt
			}
		}
		t.Fatalf("missing script color option %q", key)
		return scriptColorOption{}
	}
	auto := render(find("auto"), false, false).Image()
	if c := pixelAt(auto, 16, 20); c.A < 200 || c.R > 60 || c.G > 60 || c.B > 60 {
		t.Errorf("auto dot left pixel = %v, want dark", c)
	}
	if c := pixelAt(auto, 24, 20); c.A < 200 || c.R < 200 || c.G < 200 || c.B < 200 {
		t.Errorf("auto dot right pixel = %v, want white", c)
	}
	red := render(find("red"), false, false).Image()
	if c := pixelAt(red, 20, 20); c.A < 200 || c.R < 200 || c.G > 100 || c.B > 100 {
		t.Errorf("red dot center = %v, want red", c)
	}
	black := render(find("black"), false, false).Image()
	if c := pixelAt(black, 20, 20); c.A < 200 || c.R > 30 || c.G > 30 || c.B > 30 {
		t.Errorf("black dot center = %v, want black", c)
	}
	white := render(find("white"), false, false).Image()
	if c := pixelAt(white, 20, 20); c.A < 200 || c.R < 230 || c.G < 230 || c.B < 230 {
		t.Errorf("white dot center = %v, want white", c)
	}
	custom := render(find("custom"), false, false).Image()
	distinct := map[[3]uint8]bool{}
	for i := 0; i < 16; i++ {
		a := float64(i) * 2 * math.Pi / 16
		x := int(20 + 5*math.Cos(a))
		y := int(20 + 5*math.Sin(a))
		c := pixelAt(custom, x, y)
		if c.A > 200 && max(c.R, max(c.G, c.B)) > 100 {
			distinct[[3]uint8{c.R / 32, c.G / 32, c.B / 32}] = true
		}
	}
	if len(distinct) < 4 {
		t.Errorf("custom dot has %d distinct hue buckets, want a rainbow gradient", len(distinct))
	}
	ringCount := func(img image.Image) int {
		n := 0
		for y := 0; y < 40; y++ {
			for x := 0; x < 40; x++ {
				dx, dy := float64(x-20), float64(y-20)
				d := dx*dx + dy*dy
				if d < 11*11 || d > 14*14 {
					continue
				}
				c := pixelAt(img, x, y)
				if c.A > 150 && c.R > 180 && c.G > 180 && c.B > 180 {
					n++
				}
			}
		}
		return n
	}
	if n := ringCount(red); n != 0 {
		t.Errorf("unselected dot has %d bright ring pixels, want none", n)
	}
	selected := render(find("red"), true, false).Image()
	if n := ringCount(selected); n < 8 {
		t.Errorf("selected dot has %d ring pixels, want a visible selection ring", n)
	}
	hovered := render(find("red"), false, true).Image()
	if c := pixelAt(hovered, 20, 10); c.A == 0 {
		t.Error("hovered dot has no halo around it")
	}
	if c := pixelAt(red, 20, 10); c.A != 0 {
		t.Errorf("idle dot halo alpha = %d, want transparent", c.A)
	}
}
