package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWhatsNewWindowDarkTheme(t *testing.T) {
	entry, ok := changelogFor(changelogEntries, "0.5.0")
	if !ok {
		t.Fatal("CHANGELOG.md has no 0.5.0 entry")
	}
	w := &whatsNewWindow{lang: langEN, version: entry.Version, lines: formatNotes(entry.Body)}
	tt := ui.NewTesterWith(w.view, updWindowW, updWindowH, ui.TesterOptions{})
	tt.Frame()
	cream, dark, light := scanDialogPalette(t, tt)
	if cream != 0 {
		t.Errorf("warm cream pixels = %d, want the black chrome palette", cream)
	}
	if dark < updWindowW*updWindowH/2 {
		t.Errorf("dark pixels = %d, want a mostly dark window", dark)
	}
	if light < 50 {
		t.Errorf("light ink pixels = %d, want visible white text", light)
	}
	img := tt.Image()
	for _, pt := range [][2]int{{updPadX / 2, updWindowH / 2}, {updWindowW - updPadX/2, updWindowH / 2}} {
		c := pixelAt(img, pt[0], pt[1])
		if c.A != 255 || c.R > 20 || c.G > 20 || c.B > 20 {
			t.Errorf("background pixel at %v = %+v, want opaque near-black", pt, c)
		}
	}
}

func TestWhatsNewWindowView(t *testing.T) {
	entry, ok := changelogFor(changelogEntries, "0.5.0")
	if !ok {
		t.Fatal("CHANGELOG.md has no 0.5.0 entry")
	}
	firstNote := "• Classic and handwritten dials stay legible at small sizes with fading ticks and reduced numerals, minimum stroke widths, and a continuous face area that removes the 260 px resize jump. Wheel zoom stays anchored at the top center."
	lastNote := "• Require the MYGO_UPDATER_PRIVATE_KEY repository secret for signed update archives in CI."

	cases := []struct {
		name   string
		lang   Lang
		labels []string
	}{
		{
			name:   "english",
			lang:   langEN,
			labels: []string{"GLOBAL CLOCK  ·  VERSION 0.5.0", "What's New", firstNote, "Open Releases", "Close"},
		},
		{
			name:   "chinese",
			lang:   langZH,
			labels: []string{"GLOBAL CLOCK  ·  版本 0.5.0", "更新内容", firstNote, "打开发布页", "关闭"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &whatsNewWindow{lang: tc.lang, version: entry.Version, lines: formatNotes(entry.Body)}
			tt := ui.NewTesterWith(w.view, updWindowW, updWindowH, ui.TesterOptions{})
			tt.Frame()
			for _, label := range tc.labels {
				r, ok := tt.Find(label)
				if !ok {
					t.Errorf("%q not found", label)
					continue
				}
				if r.X < 0 || r.Y < 0 || r.X+r.W > updWindowW || r.Y+r.H > updWindowH {
					t.Errorf("%q spans %.1f..%.1f x %.1f..%.1f, outside the 480x420 window", label, r.X, r.X+r.W, r.Y, r.Y+r.H)
				}
			}
			heading, ok := tt.Find(tc.lang.tr("whatsnew_title"))
			if !ok {
				t.Fatal("heading not found")
			}
			notes, _ := tt.Find(firstNote)
			if notes.Y < heading.Y+heading.H {
				t.Errorf("notes panel (%.1f) does not sit below the heading (%.1f)", notes.Y, heading.Y+heading.H)
			}
			notesX, notesY := float32(updPadX+updContentW/2), float32(updWindowH/2)
			var last ui.Rect
			revealed := false
			for i := 0; i < 40 && !revealed; i++ {
				last, _ = tt.Find(lastNote)
				if last.Y+last.H <= updWindowH && last.H > 0 {
					revealed = true
					break
				}
				tt.Scroll(notesX, notesY, 0, 220)
				tt.Frame()
			}
			if !revealed {
				t.Fatalf("last note %q never revealed by scrolling", lastNote)
			}
			if last.X < 0 || last.Y < 0 || last.X+last.W > updWindowW || last.Y+last.H > updWindowH {
				t.Errorf("last note spans %.1f..%.1f x %.1f..%.1f, outside the 480x420 window", last.X, last.X+last.W, last.Y, last.Y+last.H)
			}
		})
	}
}
