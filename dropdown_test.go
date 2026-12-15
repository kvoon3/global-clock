package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type dropdownOpenRecord struct {
	kind   dropdownKind
	anchor ui.Rect
}

type fakeDropdownHost struct {
	opens     []dropdownOpenRecord
	closes    int
	refreshes int
}

func (f *fakeDropdownHost) Open(kind dropdownKind, anchor ui.Rect) {
	f.opens = append(f.opens, dropdownOpenRecord{kind: kind, anchor: anchor})
}

func (f *fakeDropdownHost) Close() {
	f.closes++
}

func (f *fakeDropdownHost) Refresh() {
	f.refreshes++
}

func dropdownPanelTester(t *testing.T, w *widget, kind dropdownKind, now time.Time) *ui.Tester {
	t.Helper()
	width, height := w.dropdownPanelSize(kind)
	tt := ui.NewTesterWith(w.dropdownView(kind), width, height, ui.TesterOptions{Now: now})
	tt.Frame()
	return tt
}

func openDropdownPanel(t *testing.T, main *ui.Tester, w *widget, label string, kind dropdownKind) *ui.Tester {
	t.Helper()
	if err := main.Click(label); err != nil {
		t.Fatalf("opening %s: %v", label, err)
	}
	main.Frame()
	if w.menu != kind {
		t.Fatalf("menu = %d after clicking %q, want %d", w.menu, label, kind)
	}
	return dropdownPanelTester(t, w, kind, main.Now())
}

func TestToolbarTriggersOpenDropdownWithAnchor(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		label  string
		kind   dropdownKind
		anchor func(*widget) ui.Rect
	}{
		{"place", "Choose time zone", dropdownPlace, func(w *widget) ui.Rect { return w.placeAnchor }},
		{"face", "Choose face", dropdownFace, func(w *widget) ui.Rect { return w.faceAnchor }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := &fakeDropdownHost{}
			w := &widget{pinned: defaultPinned, menuHost: host}
			tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
			tt.Frame()
			tt.Move(160, 200)
			tt.Frame()
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("clicking %s: %v", tc.label, err)
			}
			tt.Frame()
			if w.menu != tc.kind {
				t.Fatalf("menu = %d, want %d", w.menu, tc.kind)
			}
			if len(host.opens) != 1 {
				t.Fatalf("host opens = %+v, want one open", host.opens)
			}
			opened := host.opens[0]
			if opened.kind != tc.kind {
				t.Errorf("host open kind = %d, want %d", opened.kind, tc.kind)
			}
			if opened.anchor.W <= 0 || opened.anchor.H <= 0 {
				t.Errorf("host open anchor = %+v, want a nonzero toolbar anchor", opened.anchor)
			}
			if opened.anchor != tc.anchor(w) {
				t.Errorf("host open anchor = %+v, want trigger anchor %+v", opened.anchor, tc.anchor(w))
			}
		})
	}
}

func TestToolbarTriggerClickAgainClosesDropdown(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		label string
		kind  dropdownKind
	}{
		{"place", "Choose time zone", dropdownPlace},
		{"face", "Choose face", dropdownFace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := &fakeDropdownHost{}
			w := &widget{pinned: defaultPinned, menuHost: host}
			tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
			tt.Frame()
			tt.Move(160, 200)
			tt.Frame()
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("first click on %s: %v", tc.label, err)
			}
			tt.Frame()
			if w.menu != tc.kind || len(host.opens) != 1 {
				t.Fatalf("after first click: menu = %d opens = %d, want menu %d and one open", w.menu, len(host.opens), tc.kind)
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("second click on %s: %v", tc.label, err)
			}
			tt.Frame()
			if w.menu != dropdownNone {
				t.Errorf("menu = %d after second click, want none", w.menu)
			}
			if host.closes != 1 {
				t.Errorf("host closes = %d after second click, want 1", host.closes)
			}
			if len(host.opens) != 1 {
				t.Errorf("host opens = %d after second click, want still 1", len(host.opens))
			}
		})
	}
}

func TestCloseDropdown(t *testing.T) {
	host := &fakeDropdownHost{}
	refreshed := 0
	w := &widget{menu: dropdownFace, menuHost: host, refresh: func() { refreshed++ }}
	w.closeDropdown()
	if w.menu != dropdownNone {
		t.Errorf("menu = %d after closeDropdown, want none", w.menu)
	}
	if host.closes != 1 {
		t.Errorf("host closes = %d after closeDropdown, want 1", host.closes)
	}
	if refreshed != 1 {
		t.Errorf("refreshes = %d after closeDropdown, want 1", refreshed)
	}
	w.closeDropdown()
	if host.closes != 1 || refreshed != 1 {
		t.Errorf("closing already closed menu changed closes=%d refreshes=%d, want 1 and 1", host.closes, refreshed)
	}
}

func TestDropdownDismissedOnlyClearsMatchingKind(t *testing.T) {
	host := &fakeDropdownHost{}
	refreshed := 0
	w := &widget{menu: dropdownPlace, menuHost: host, refresh: func() { refreshed++ }}
	w.dropdownDismissed(dropdownFace)
	if w.menu != dropdownPlace {
		t.Errorf("menu = %d after dismissing another kind, want place", w.menu)
	}
	if refreshed != 0 {
		t.Errorf("refreshes = %d after dismissing another kind, want 0", refreshed)
	}
	w.dropdownDismissed(dropdownPlace)
	if w.menu != dropdownNone {
		t.Errorf("menu = %d after dismissing matching kind, want none", w.menu)
	}
	if refreshed != 1 {
		t.Errorf("refreshes = %d after dismissing matching kind, want 1", refreshed)
	}
	if host.closes != 0 {
		t.Errorf("host closes = %d after dismissal, want 0", host.closes)
	}
}

func TestRefreshDropdown(t *testing.T) {
	host := &fakeDropdownHost{}
	w := &widget{menuHost: host}
	w.refreshDropdown()
	if host.refreshes != 1 {
		t.Errorf("host refreshes = %d after refreshDropdown, want 1", host.refreshes)
	}
	w.menuHost = nil
	w.refreshDropdown()
}

func TestDropdownSelectionClosesAndSavesOnce(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	t.Run("place", func(t *testing.T) {
		host := &fakeDropdownHost{}
		var saved []prefs
		w := &widget{
			pinned:       defaultPinned,
			pinnedPlaces: defaultPinnedPlaces(),
			lang:         langEN,
			menuHost:     host,
			saveLook:     func(p prefs) { saved = append(saved, p) },
		}
		w.openDropdown(dropdownPlace, ui.Rect{X: 10, Y: 10, W: 90, H: 22})
		panel := dropdownPanelTester(t, w, dropdownPlace, now)
		if err := panel.Click("China · Shanghai"); err != nil {
			t.Fatalf("choosing China · Shanghai: %v", err)
		}
		panel.Frame()
		if w.zone != 1 {
			t.Errorf("zone = %d, want 1", w.zone)
		}
		if w.menu != dropdownNone {
			t.Errorf("menu = %d after selecting place, want none", w.menu)
		}
		if host.closes != 1 {
			t.Errorf("host closes = %d after selecting place, want 1", host.closes)
		}
		if len(saved) != 1 || saved[0].Zone != "shanghai" {
			t.Errorf("saved = %+v, want one record with zone shanghai", saved)
		}
	})
	t.Run("face", func(t *testing.T) {
		host := &fakeDropdownHost{}
		var saved []prefs
		w := &widget{
			lang:     langEN,
			menuHost: host,
			saveLook: func(p prefs) { saved = append(saved, p) },
		}
		w.openDropdown(dropdownFace, ui.Rect{X: 10, Y: 10, W: 22, H: 22})
		panel := dropdownPanelTester(t, w, dropdownFace, now)
		if err := panel.Click("Flip clock"); err != nil {
			t.Fatalf("choosing Flip clock: %v", err)
		}
		panel.Frame()
		if w.face != faceFlip {
			t.Errorf("face = %d, want flip %d", w.face, faceFlip)
		}
		if w.menu != dropdownNone {
			t.Errorf("menu = %d after selecting face, want none", w.menu)
		}
		if host.closes != 1 {
			t.Errorf("host closes = %d after selecting face, want 1", host.closes)
		}
		if len(saved) != 1 || saved[0].Face != faceFlip {
			t.Errorf("saved = %+v, want one record with face flip", saved)
		}
	})
}

func TestPinToggleKeepsMenuOpenAndRefreshes(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	host := &fakeDropdownHost{}
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		lang:         langEN,
		menuHost:     host,
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	w.openDropdown(dropdownPlace, ui.Rect{X: 10, Y: 10, W: 90, H: 22})
	panel := dropdownPanelTester(t, w, dropdownPlace, now)
	if err := panel.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("pinning Buenos Aires: %v", err)
	}
	panel.Frame()
	if w.menu != dropdownPlace {
		t.Errorf("menu = %d after pin toggle, want place open", w.menu)
	}
	if host.closes != 0 {
		t.Errorf("host closes = %d after pin toggle, want 0", host.closes)
	}
	if host.refreshes != 1 {
		t.Errorf("host refreshes = %d after pin toggle, want 1", host.refreshes)
	}
	if w.zone != 0 {
		t.Errorf("zone = %d after pin toggle, want unchanged 0", w.zone)
	}
	if !w.isPinned("buenos-aires") {
		t.Errorf("pinned places = %v, want buenos-aires pinned", w.pinnedPlaces)
	}
	if len(saved) != 1 || len(saved[0].Pinned) != 3 || saved[0].Pinned[2] != "buenos-aires" {
		t.Errorf("saved = %+v, want one record with buenos-aires appended", saved)
	}
	if _, ok := panel.Find("Unpin Argentina · Buenos Aires"); !ok {
		t.Error("pinned row did not update to Unpin Argentina · Buenos Aires")
	}
}

func TestFaceSelectionRefreshesSettings(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, settingsTab: 1}
	st := newSettingsTester(t, w, now)
	if _, ok := st.tt.Find("Handwriting"); ok {
		t.Fatal("classic Face tab already shows Handwriting")
	}
	w.openDropdown(dropdownFace, ui.Rect{X: 10, Y: 10, W: 22, H: 22})
	panel := dropdownPanelTester(t, w, dropdownFace, now)
	if err := panel.Click("Handwritten face"); err != nil {
		t.Fatalf("choosing Handwritten face: %v", err)
	}
	panel.Frame()
	if w.face != faceHandwritten {
		t.Fatalf("face = %d after choosing Handwritten face, want %d", w.face, faceHandwritten)
	}
	st.tt.Frame()
	if _, ok := st.tt.Find("Handwriting"); !ok {
		t.Error("settings Face tab did not update after choosing a handwritten face")
	}
}

func TestToolbarStaysVisibleWhileMenuOpen(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	for _, kind := range []dropdownKind{dropdownPlace, dropdownFace} {
		w := &widget{pinned: defaultPinned, menu: kind}
		tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
		tt.Frame()
		if n := countDarkInStrip(tt.Image()); n < 1000 {
			t.Errorf("menu %d open: toolbar strip has %d dark pixels, want visible toolbar", kind, n)
		}
	}
}
