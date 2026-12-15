package main

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func handFontSample(t *testing.T, family string) *image.RGBA {
	t.Helper()
	layout := ui.ShapeText("0123456789", ui.Font{Family: family, Size: 44, Weight: 600}, 0)
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.Transparent)
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			p.TextLayout(layout, 4, 4, ui.RGBA(0, 0, 0, 1))
		})
	}, 420, 72)
	tt.Frame()
	return tt.Image()
}

func TestHandFontOptions(t *testing.T) {
	want := []struct {
		id, name, family string
	}{
		{"", "System script", handFont},
		{"caveat", "Caveat", "Caveat"},
		{"shadows", "Shadows Into Light", "Shadows Into Light"},
		{"indie", "Indie Flower", "Indie Flower"},
		{"sacramento", "Sacramento", "Sacramento"},
		{"dancing", "Dancing Script", "Dancing Script"},
		{"pacifico", "Pacifico", "Pacifico"},
	}
	if len(handFontOptions) != len(want) {
		t.Fatalf("handFontOptions has %d entries, want %d", len(handFontOptions), len(want))
	}
	seen := make(map[string]bool, len(want))
	for i, w := range want {
		opt := handFontOptions[i]
		if opt.ID != w.id || opt.Name != w.name || opt.Family != w.family {
			t.Errorf("option %d = {%q %q %q}, want {%q %q %q}", i, opt.ID, opt.Name, opt.Family, w.id, w.name, w.family)
		}
		if seen[opt.ID] {
			t.Errorf("duplicate font ID %q", opt.ID)
		}
		seen[opt.ID] = true
		if i == 0 {
			if opt.Data != nil {
				t.Errorf("system option has %d bytes of data, want nil", len(opt.Data))
			}
		} else if len(opt.Data) == 0 {
			t.Errorf("font %q has no embedded data", opt.ID)
		}
	}
}

func TestHandFontRegistration(t *testing.T) {
	if len(handFontRegisterErrors) != 0 {
		t.Fatalf("font registration errors: %v", handFontRegisterErrors)
	}
}

func TestHandFontLookup(t *testing.T) {
	cases := map[string]string{
		"":           "",
		"   ":        "",
		"system":     "",
		" SYSTEM ":   "",
		"comic-sans": "",
		"caveat":     "caveat",
		" Caveat ":   "caveat",
		"SHADOWS":    "shadows",
		"indie":      "indie",
		"sacramento": "sacramento",
		"Dancing":    "dancing",
		"pacifico":   "pacifico",
	}
	for in, want := range cases {
		if got := normalizeHandFont(in); got != want {
			t.Errorf("normalizeHandFont(%q) = %q, want %q", in, got, want)
		}
	}
	if got := handFontFamily(""); got != handFont {
		t.Errorf("handFontFamily(\"\") = %q, want %q", got, handFont)
	}
	sys := handFontOptionByID("does-not-exist")
	if sys.ID != "" || sys.Family != handFont || sys.Data != nil {
		t.Errorf("unknown font lookup = %+v, want system option", sys)
	}
	for _, opt := range handFontOptions[1:] {
		if got := handFontFamily(opt.ID); got != opt.Family {
			t.Errorf("handFontFamily(%q) = %q, want %q", opt.ID, got, opt.Family)
		}
		got := handFontOptionByID(" " + opt.ID + " ")
		if got.ID != opt.ID || got.Name != opt.Name || got.Family != opt.Family || len(got.Data) == 0 {
			t.Errorf("handFontOptionByID(%q) = {%q %q %q %d bytes}, want %q option", opt.ID, got.ID, got.Name, got.Family, len(got.Data), opt.ID)
		}
	}
}

func TestHandFontShapesDistinctText(t *testing.T) {
	seen := make(map[string]string, len(handFontOptions))
	for _, opt := range handFontOptions {
		for _, digit := range "0123456789" {
			layout := ui.ShapeText(string(digit), ui.Font{Family: opt.Family, Size: 44, Weight: 600}, 0)
			w, h := layout.Size()
			if w <= 0 || h <= 0 {
				t.Errorf("%s digit %q has size %vx%v", opt.Name, digit, w, h)
			}
		}
		img := handFontSample(t, opt.Family)
		ink := 0
		for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
			for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
				if pixelAt(img, x, y).A > 80 {
					ink++
				}
			}
		}
		if ink == 0 {
			t.Errorf("%s drew no visible glyph pixels", opt.Name)
		}
		key := string(img.Pix)
		if prev, ok := seen[key]; ok {
			t.Errorf("%s renders the same glyph pixels as %s", opt.Name, prev)
		} else {
			seen[key] = opt.Name
		}
	}
}

func TestHandFontLicensesEmbedded(t *testing.T) {
	for _, opt := range handFontOptions[1:] {
		data, err := handFontLicenses.ReadFile("resources/fonts/licenses/" + opt.ID + "-OFL.txt")
		if err != nil {
			t.Errorf("%s license not embedded: %v", opt.ID, err)
			continue
		}
		if !bytes.Contains(data, []byte("SIL OPEN FONT LICENSE")) {
			t.Errorf("%s license missing SIL Open Font License text", opt.ID)
		}
	}
}
