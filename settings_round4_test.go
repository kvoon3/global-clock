package main

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSmoothWheelSmallerStep(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Face")
	selectFaceSubtab(t, st, "Background")
	state := st.s.scrollState("face-background")
	if state.Y != 0 || state.MaxY < 200 {
		t.Fatalf("initial background scroll Y=%.1f MaxY=%.1f, want 0 and >200", state.Y, state.MaxY)
	}
	x := faceScrollX
	y := (faceSubcontentTop(st) + faceContentBottom(st)) / 2
	st.tt.Move(x, y)
	st.tt.Wheel(x, y, 0, 240)
	if state.Y != 0 {
		t.Errorf("wheel jumped immediately to Y=%.1f, want smooth glide from 0", state.Y)
	}
	if !st.tt.FramePending() {
		t.Error("wheel did not request animation frames")
	}
	st.tt.Advance(30 * time.Millisecond)
	early := state.Y
	wantEnd := float32(240 * settingsWheelStep)
	if early <= 0 || early >= wantEnd {
		t.Fatalf("wheel early Y=%.1f, want between 0 and reduced target %.1f", early, wantEnd)
	}
	st.s.w.refreshSettings()
	st.tt.Advance(30 * time.Millisecond)
	later := state.Y
	if later <= early || later >= wantEnd {
		t.Fatalf("wheel after rebuild Y=%.1f, want advancing past %.1f below %.1f", later, early, wantEnd)
	}
	st.tt.Advance(500 * time.Millisecond)
	if math.Abs(float64(state.Y-wantEnd)) > 1 {
		t.Fatalf("wheel settled Y=%.1f, want reduced step %.1f", state.Y, wantEnd)
	}
	if state.Y >= 200 {
		t.Errorf("wheel step %.1f not smaller than old 240 raw wheel delta", state.Y)
	}
	st.s.smoothScrollTo("face-background", 0)
	if !state.Scrolling() {
		t.Error("smoothScrollTo did not start glide")
	}
	st.tt.Frame()
	st.tt.Advance(25 * time.Millisecond)
	st.tt.Frame()
	mid := state.Y
	if mid <= 0 || mid >= wantEnd {
		t.Fatalf("smoothScrollTo early Y=%.1f, want intermediate between 0 and %.1f", mid, wantEnd)
	}
	st.s.w.refreshSettings()
	st.tt.Frame()
	if math.Abs(float64(state.Y-mid)) > 0.5 {
		t.Errorf("rebuild during smoothScrollTo changed Y from %.1f to %.1f", mid, state.Y)
	}
	st.tt.Advance(500 * time.Millisecond)
	if math.Abs(float64(state.Y)) > 1 {
		t.Errorf("smoothScrollTo settled Y=%.1f, want 0", state.Y)
	}
}

func TestSettingsWindowResizableOptionsAndAdaptiveLayout(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		gallery:      &onlineGallery{list: func(int) ([]onlinePhoto, error) { return nil, nil }, cacheDir: t.TempDir()},
		now:          func(time.Time) time.Time { return now },
		saveLook:     func(prefs) {},
	}
	s := newSettingsWindow(w, nil)
	opts := s.windowOptions(120, 80, settingsWindowH)
	if opts.DisableResize {
		t.Error("settings window disabled resize")
	}
	if opts.MinWidth != settingsWindowMinW || opts.MinHeight != settingsMinH {
		t.Errorf("settings window min size = %dx%d, want %dx%d", opts.MinWidth, opts.MinHeight, settingsWindowMinW, settingsMinH)
	}
	if opts.Width != settingsWindowW || opts.Height != settingsWindowH {
		t.Errorf("settings window default size = %dx%d, want %dx%d", opts.Width, opts.Height, settingsWindowW, settingsWindowH)
	}
	if opts.AlwaysOnTop {
		t.Error("settings window should not be always on top")
	}
	if !opts.Frameless || !opts.Transparent {
		t.Error("settings window should remain frameless and transparent")
	}
	w.settingsWin = s
	tt := ui.NewTesterWith(s.view, settingsWindowW, settingsWindowH, ui.TesterOptions{Now: now})
	tt.Frame()
	settleSettings(t, tt)
	if err := tt.Click("Face"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	settleSettings(t, tt)
	check := func(width, height int) {
		t.Helper()
		tt.SetSize(width, height)
		r, ok := tt.Find("Preview")
		if !ok {
			t.Fatalf("%dx%d: Preview label not found", width, height)
		}
		cardW := float32(max(240, width-2*settingsPad-settingsSidebarW-settingsBodyGap))
		wantW, wantH := facePreviewSizeForWindow(float32(height), cardW)
		if math.Abs(float64(r.W-wantW)) > 1 || math.Abs(float64(r.H-wantH)) > 1 {
			t.Errorf("%dx%d: preview size = %.1fx%.1f, want %.1fx%.1f", width, height, r.W, r.H, wantW, wantH)
		}
		if math.Abs(float64(r.W/r.H-settingsFacePreviewAspect)) > 0.02 {
			t.Errorf("%dx%d: preview aspect = %.3f, want %.2f", width, height, r.W/r.H, settingsFacePreviewAspect)
		}
		if r.W > cardW+1 {
			t.Errorf("%dx%d: preview width %.1f exceeds content width %.1f", width, height, r.W, cardW)
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > float32(width) || r.Y+r.H > float32(height) {
			t.Errorf("%dx%d: preview rect %+v outside window", width, height, r)
		}
		for _, label := range []string{"Style", "Background"} {
			tr, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%dx%d: subtab %q not found", width, height, label)
			}
			if tr.X < 0 || tr.X+tr.W > float32(width) || tr.Y < r.Y+r.H || tr.Y+tr.H > float32(height) {
				t.Errorf("%dx%d: subtab %q rect %+v invalid below preview %+v", width, height, label, tr, r)
			}
		}
		for _, label := range []string{"Dynamic", "Online", "Cache"} {
			if _, ok := tt.Find(label); ok {
				t.Errorf("%dx%d: extra subtab %q still shown", width, height, label)
			}
		}
	}
	check(settingsWindowW, settingsWindowH)
	if r, _ := tt.Find("Preview"); math.Abs(float64(r.W-416)) > 1 || math.Abs(float64(r.H-208)) > 1 {
		t.Errorf("default preview = %.1fx%.1f, want 416x208", r.W, r.H)
	}
	check(820, 860)
	check(settingsWindowMinW, settingsMinH)
	if r, _ := tt.Find("Preview"); math.Abs(float64(r.W-280)) > 1 || math.Abs(float64(r.H-140)) > 1 {
		t.Errorf("minimum preview = %.1fx%.1f, want 280x140", r.W, r.H)
	}
	check(760, 600)
	tt.SetSize(settingsWindowW, settingsWindowH)
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	settleSettings(t, tt)
	for _, size := range []struct{ w, h int }{{settingsWindowMinW, settingsMinH}, {760, 860}, {980, 640}} {
		tt.SetSize(size.w, size.h)
		assertSettingsLabelsInside(t, tt, []string{"Settings", "General", "Clock", "Face", "About", "Appearance", "Theme", "System", "Light", "Dark", "Language", "English", "简体中文"}, size.w, size.h)
	}
	tt.SetSize(settingsWindowMinW, settingsMinH)
	tt.Frame()
	contentRight := float32(settingsPad + settingsSidebarW + settingsBodyGap + settingsWindowMinW - 2*settingsPad - settingsSidebarW - settingsBodyGap)
	innerRight := contentRight - settingsSectionPadH
	var prevRight float32 = -1
	for _, label := range []string{"System language", "English", "简体中文", "Light", "Dark"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("min-width appearance label %q missing", label)
		}
		if r.X+r.W > innerRight+1 {
			t.Errorf("min-width label %q right %.1f exceeds content inner right %.1f", label, r.X+r.W, innerRight)
		}
		if label == "English" && r.X <= prevRight {
			t.Errorf("min-width language label %q at %.1f overlaps previous right %.1f", label, r.X, prevRight)
		}
		prevRight = r.X + r.W
	}
}

func TestBackgroundGridsChangeColumnsKeepAspect(t *testing.T) {
	now := defaultSettingsNow()
	presetRow := []string{"No background", "Mountain dusk", "Beach sunset", "Forest light", "Misty ridge", "Starry peak", "Emerald lake"}
	dynamicRow := []string{"Aurora Flow", "Night Drift", "Water Light", "Day Cycle"}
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
				face:         faceFlip,
				lang:         langEN,
				systemLang:   langEN,
				wallpapers:   defaultFaceWallpapers(),
				now:          func(time.Time) time.Time { return now },
				saveLook:     func(prefs) {},
			}
			st := newSettingsTesterAt(t, w, size.w, size.h, now)
			st.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			openBackgroundSection(st)
			cardW := float32(max(240, size.w-2*settingsPad-settingsSidebarW-settingsBodyGap))
			innerW := cardW - 2*settingsSectionPadH
			key := activeSettingsScrollKey(st)
			contentY := func(label string) (ui.Rect, float32) {
				t.Helper()
				r := scrollSubLabelFully(st, label)
				return r, r.Y + st.s.scrollState(key).Y
			}
			pCols, pW, pH := wallpaperGridSize(innerW, false)
			if pCols < 2 {
				t.Fatalf("preset columns = %d, want at least 2", pCols)
			}
			row0 := presetRow[:min(len(presetRow), pCols)]
			var row0Y float32 = -1
			for _, label := range row0 {
				r, cy := contentY(label)
				if math.Abs(float64(r.W-pW)) > 0.5 || math.Abs(float64(r.H-pH)) > 0.5 {
					t.Errorf("preset tile %q size = %.1fx%.1f, want %.1fx%.1f", label, r.W, r.H, pW, pH)
				}
				if math.Abs(float64(r.W/r.H-backgroundTileAspect)) > 0.01 {
					t.Errorf("preset tile %q aspect = %.3f, want %.2f", label, r.W/r.H, backgroundTileAspect)
				}
				if row0Y < 0 {
					row0Y = cy
				} else if math.Abs(float64(cy-row0Y)) > 0.5 {
					t.Errorf("preset tile %q content y = %.1f, want same row %.1f (cols=%d)", label, cy, row0Y, pCols)
				}
			}
			if pCols < len(presetRow) {
				_, nextY := contentY(presetRow[pCols])
				if nextY <= row0Y+0.5 {
					t.Errorf("preset tile %q content y = %.1f, want row below %.1f (cols=%d)", presetRow[pCols], nextY, row0Y, pCols)
				}
			}

			lCols, lW, lH := wallpaperGridSize(innerW, true)
			if lCols < 2 {
				t.Fatalf("dynamic columns = %d, want at least 2", lCols)
			}
			dynRow0 := dynamicRow[:min(len(dynamicRow), lCols)]
			var dynY float32 = -1
			for _, label := range dynRow0 {
				r, cy := contentY(label)
				if math.Abs(float64(r.W-lW)) > 0.5 || math.Abs(float64(r.H-lH)) > 0.5 {
					t.Errorf("dynamic tile %q size = %.1fx%.1f, want %.1fx%.1f", label, r.W, r.H, lW, lH)
				}
				if math.Abs(float64(r.W/r.H-backgroundLiveAspect)) > 0.01 {
					t.Errorf("dynamic tile %q aspect = %.3f, want %.2f", label, r.W/r.H, backgroundLiveAspect)
				}
				if dynY < 0 {
					dynY = cy
				} else if math.Abs(float64(cy-dynY)) > 0.5 {
					t.Errorf("dynamic tile %q content y = %.1f, want same row %.1f (cols=%d)", label, cy, dynY, lCols)
				}
			}
			if lCols < len(dynamicRow) {
				_, nextY := contentY(dynamicRow[lCols])
				if nextY <= dynY+0.5 {
					t.Errorf("dynamic tile %q content y = %.1f, want row below %.1f (cols=%d)", dynamicRow[lCols], nextY, dynY, lCols)
				}
			}
			if size.name == "minimum" && (pCols != 2 || lCols != 2) {
				t.Errorf("minimum window columns: preset=%d dynamic=%d, want 2 and 2", pCols, lCols)
			}
			if size.name == "default" && pCols != 3 {
				t.Errorf("default window preset columns = %d, want 3", pCols)
			}
			if size.name == "wide" && (pCols <= 3 || lCols != 4) {
				t.Errorf("wide window columns: preset=%d dynamic=%d, want preset >3 and dynamic 4", pCols, lCols)
			}
		})
	}
}
