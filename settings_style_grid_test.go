package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFaceStyleGridsChangeColumnsKeepAspect(t *testing.T) {
	now := defaultSettingsNow()
	colsByGrid := map[string]map[string]int{}
	for _, size := range []struct {
		name string
		w, h int
	}{
		{"minimum", settingsWindowMinW, settingsMinH},
		{"default", settingsWindowW, settingsWindowH},
		{"wide", 900, 760},
	} {
		t.Run(size.name, func(t *testing.T) {
			w := &widget{
				pinned:       defaultPinned,
				pinnedPlaces: defaultPinnedPlaces(),
				face:         faceScript,
				lang:         langEN,
				systemLang:   langEN,
				wallpapers:   defaultFaceWallpapers(),
				now:          func(time.Time) time.Time { return now },
				saveLook:     func(prefs) {},
			}
			st := newSettingsTesterAt(t, w, size.w, size.h, now)
			st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			st.switchTab("Face")
			cardW := float32(max(240, size.w-2*settingsPad-settingsSidebarW-settingsBodyGap))
			innerW := cardW - 2*settingsSectionPadH
			key := activeSettingsScrollKey(st)
			contentY := func(label string) (ui.Rect, float32) {
				t.Helper()
				r := scrollSubLabelFully(st, label)
				return r, r.Y + st.s.scrollState(key).Y
			}
			checkGrid := func(grid string, labels []string, gap, minW, aspect float32) {
				t.Helper()
				cols := responsiveGridCols(innerW, gap, minW)
				tileW, tileH := responsiveGridTile(innerW, gap, cols, aspect)
				if colsByGrid[grid] == nil {
					colsByGrid[grid] = map[string]int{}
				}
				colsByGrid[grid][size.name] = cols
				if cols < 2 {
					t.Errorf("%s columns = %d, want at least 2", grid, cols)
				}
				row0 := labels[:min(len(labels), cols)]
				var row0Y float32 = -1
				for _, label := range row0 {
					r, cy := contentY(label)
					if math.Abs(float64(r.W-tileW)) > 0.5 || math.Abs(float64(r.H-tileH)) > 0.5 {
						t.Errorf("%s tile %q size = %.1fx%.1f, want %.1fx%.1f (cols=%d)", grid, label, r.W, r.H, tileW, tileH, cols)
					}
					if math.Abs(float64(r.W/r.H-aspect)) > 0.01 {
						t.Errorf("%s tile %q aspect = %.3f, want %.2f", grid, label, r.W/r.H, aspect)
					}
					if row0Y < 0 {
						row0Y = cy
					} else if math.Abs(float64(cy-row0Y)) > 0.5 {
						t.Errorf("%s tile %q content y = %.1f, want same row %.1f (cols=%d)", grid, label, cy, row0Y, cols)
					}
				}
				if cols < len(labels) {
					_, nextY := contentY(labels[cols])
					if nextY <= row0Y+0.5 {
						t.Errorf("%s tile %q content y = %.1f, want row below %.1f (cols=%d)", grid, labels[cols], nextY, row0Y, cols)
					}
					if cols+1 < len(labels) {
						_, sameRowY := contentY(labels[cols+1])
						if math.Abs(float64(sameRowY-nextY)) > 0.5 {
							t.Errorf("%s tile %q content y = %.1f, want same second row %.1f", grid, labels[cols+1], sameRowY, nextY)
						}
					}
				}
			}
			faceLabels := make([]string, faceCount)
			for i := range faceLabels {
				faceLabels[i] = w.lang.faceLabel(i)
			}
			checkGrid("face-cards", faceLabels, settingsFaceCardGap, settingsFaceCardMinW, settingsFaceCardAspect)
			fontLabels := make([]string, len(handFontOptions))
			for i, opt := range handFontOptions {
				if opt.ID == "" {
					fontLabels[i] = w.lang.tr("font_system")
				} else {
					fontLabels[i] = opt.Name
				}
			}
			checkGrid("fonts", fontLabels, settingsFontGap, settingsFontMinW, settingsFontAspect)
			solidLabels := make([]string, len(scriptColorOptions))
			for i, opt := range scriptColorOptions {
				solidLabels[i] = w.lang.tr(opt.LabelKey)
			}
			checkGrid("solid", solidLabels, settingsColorDotGap, settingsColorDotMinW, settingsColorDotAspect)
			gradientChoice := w.lang.tr(scriptInkKindLabelKey(scriptInkKindGradient))
			scrollSubLabelFully(st, gradientChoice)
			st.click(gradientChoice)
			st.settle()
			gradientPresets := scriptInkPresetsFor(scriptInkKindGradient)
			gradientLabels := make([]string, len(gradientPresets))
			for i, p := range gradientPresets {
				gradientLabels[i] = w.lang.tr(p.LabelKey)
			}
			checkGrid("gradient", gradientLabels, settingsInkGap, settingsGradientMinW, settingsGradientAspect)
			glassChoice := w.lang.tr(scriptInkKindLabelKey(scriptInkKindGlass))
			scrollSubLabelFully(st, glassChoice)
			st.click(glassChoice)
			st.settle()
			glassPresets := scriptInkPresetsFor(scriptInkKindGlass)
			glassLabels := make([]string, len(glassPresets))
			for i, p := range glassPresets {
				glassLabels[i] = w.lang.tr(p.LabelKey)
			}
			checkGrid("glass", glassLabels, settingsInkGap, settingsGlassMinW, settingsGlassAspect)
		})
	}
	wantCols := map[string]map[string]int{
		"face-cards": {"minimum": 2, "default": 2, "wide": 4},
		"fonts":      {"minimum": 2, "default": 2, "wide": 4},
		"solid":      {"minimum": 6, "default": 7, "wide": 12},
		"gradient":   {"minimum": 3, "default": 4, "wide": 6},
		"glass":      {"minimum": 2, "default": 3, "wide": 5},
	}
	for grid, want := range wantCols {
		got := colsByGrid[grid]
		for sizeName, wantN := range want {
			if got[sizeName] != wantN {
				t.Errorf("%s %s columns = %d, want %d", grid, sizeName, got[sizeName], wantN)
			}
		}
		if got["minimum"] < 2 {
			t.Errorf("%s minimum columns = %d, want at least 2", grid, got["minimum"])
		}
		if got["wide"] <= got["default"] {
			t.Errorf("%s wide columns = %d, want more than default %d", grid, got["wide"], got["default"])
		}
	}
}
