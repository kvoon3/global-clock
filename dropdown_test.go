package main

import (
	"bytes"
	"global-clock/clock"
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

func dropdownPanelTesterWithState(t *testing.T, w *widget, kind dropdownKind, now time.Time, st *dropdownPanelState) *ui.Tester {
	t.Helper()
	width, height := w.dropdownPanelSize(kind)
	return ui.NewTesterWith(w.dropdownPanelView(kind, st), width, height, ui.TesterOptions{Now: now})
}

func settleDropdownPanel(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 10 && tt.FramePending(); i++ {
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
	}
	if tt.FramePending() {
		t.Fatal("dropdown panel animation did not settle")
	}
}

func dropdownPanelTester(t *testing.T, w *widget, kind dropdownKind, now time.Time) *ui.Tester {
	t.Helper()
	tt := dropdownPanelTesterWithState(t, w, kind, now, &dropdownPanelState{})
	settleDropdownPanel(t, tt)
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

func TestPlaceMenuOffersChristmasCountdown(t *testing.T) {
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)
	var saved []prefs
	w := &widget{
		face:          faceClassic,
		zone:          0,
		pinned:        defaultPinned,
		lang:          langEN,
		pinnedPlaces:  defaultPinnedPlaces(),
		menu:          dropdownPlace,
		menuHost:      &fakeDropdownHost{},
		saveLook:      func(p prefs) { saved = append(saved, p) },
		settingsTab:   0,
		windowSize:    testSize,
		zoneReady:     true,
		prevZone:      0,
		faceReady:     true,
		prevFace:      faceClassic,
		switchFrom:    faceClassic,
		placeFromZone: 0,
	}
	tt := dropdownPanelTester(t, w, dropdownPlace, now)
	if !tt.HasText("Christmas countdown") {
		t.Fatal("place menu is missing the Christmas countdown option")
	}
	if err := tt.Click("Christmas countdown"); err != nil {
		t.Fatalf("clicking Christmas countdown: %v", err)
	}
	tt.Frame()
	if w.face != faceRiso {
		t.Errorf("face after choosing countdown = %d, want %d", w.face, faceRiso)
	}
	shanghaiIdx, ok := clock.FindPlace("shanghai")
	if !ok {
		t.Fatal("shanghai missing from clock places")
	}
	if w.zone != shanghaiIdx {
		t.Errorf("zone after choosing countdown = %d, want shanghai %d", w.zone, shanghaiIdx)
	}
	if w.menu != dropdownNone {
		t.Errorf("menu after choosing countdown = %d, want none", w.menu)
	}
	if len(saved) == 0 || saved[len(saved)-1].Face != faceRiso || saved[len(saved)-1].Zone != "shanghai" {
		t.Errorf("saved prefs after countdown choice = %+v, want face riso and zone shanghai", saved)
	}
}

func TestFaceMenuShowsRisoOption(t *testing.T) {
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)
	var saved []prefs
	w := &widget{
		face:     faceClassic,
		pinned:   defaultPinned,
		lang:     langEN,
		menuHost: &fakeDropdownHost{},
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	w.openDropdown(dropdownFace, ui.Rect{X: 10, Y: 10, W: 22, H: 22})
	_, height := w.dropdownPanelSize(dropdownFace)
	panel := dropdownPanelTester(t, w, dropdownFace, now)
	row, ok := panel.Find("Riso Christmas")
	if !ok {
		t.Fatal("face menu is missing Riso Christmas")
	}
	if row.Y < 0 || row.Y+row.H > float32(height) {
		t.Errorf("Riso Christmas row %+v is clipped in face menu of height %d", row, height)
	}
	if err := panel.Click("Riso Christmas"); err != nil {
		t.Fatalf("clicking Riso Christmas: %v", err)
	}
	panel.Frame()
	if w.face != faceRiso {
		t.Errorf("face after clicking Riso Christmas = %d, want %d", w.face, faceRiso)
	}
	if len(saved) == 0 || saved[len(saved)-1].Face != faceRiso {
		t.Errorf("saved prefs after clicking Riso Christmas = %+v", saved)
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
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, settingsTab: settingsTabClock}
	st := newSettingsTester(t, w, now)
	if _, ok := st.tt.Find("Face"); !ok {
		t.Fatal("settings sidebar missing Face tab")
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
	st.frame()
	st.switchTab("Face")
	if _, ok := st.tt.Find("Caveat"); !ok {
		t.Error("Face tab did not show handwriting font choices after choosing a handwritten face")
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

func TestDropdownPanelOpenAnimatesAndSettles(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		kind     dropdownKind
		label    string
		selected func(*widget) bool
	}{
		{"place", dropdownPlace, "China · Shanghai", func(w *widget) bool { return w.zone == 1 }},
		{"face", dropdownFace, "Flip clock", func(w *widget) bool { return w.face == faceFlip }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), lang: langEN, face: faceClassic}
			tt := dropdownPanelTesterWithState(t, w, tc.kind, now, &dropdownPanelState{})
			first := snapshotRGBA(tt.Image())
			if !tt.FramePending() {
				t.Fatal("open animation not pending after first frame")
			}
			tt.Advance(100 * time.Millisecond)
			tt.Frame()
			mid := snapshotRGBA(tt.Image())
			if bytes.Equal(first.Pix, mid.Pix) {
				t.Error("mid open frame equals first frame; pose did not animate")
			}
			tt.Advance(120 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Error("open animation still pending after 220ms")
			}
			settled := snapshotRGBA(tt.Image())
			if bytes.Equal(first.Pix, settled.Pix) {
				t.Error("first open frame equals settled frame")
			}
			if bytes.Equal(mid.Pix, settled.Pix) {
				t.Error("mid open frame equals settled frame; pose jumped")
			}
			if _, ok := tt.Find(tc.label); !ok {
				t.Fatalf("%q not found in settled panel", tc.label)
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("clicking %q: %v", tc.label, err)
			}
			tt.Frame()
			if !tc.selected(w) {
				t.Errorf("clicking %q did not update widget state", tc.label)
			}
		})
	}
}

func TestDropdownPanelClosingAnimatesOut(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), lang: langEN}
	st := &dropdownPanelState{}
	tt := dropdownPanelTesterWithState(t, w, dropdownPlace, now, st)
	settleDropdownPanel(t, tt)
	opened := snapshotRGBA(tt.Image())
	if _, ok := tt.Find("China · Shanghai"); !ok {
		t.Fatal("China · Shanghai not found in open place panel")
	}
	st.closing = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("closing panel did not request animation frames")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := snapshotRGBA(tt.Image())
	if bytes.Equal(mid.Pix, opened.Pix) {
		t.Error("mid close frame equals settled open frame")
	}
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Error("close animation still pending after 220ms")
	}
	hidden := snapshotRGBA(tt.Image())
	if bytes.Equal(mid.Pix, hidden.Pix) {
		t.Error("mid close frame equals hidden frame; close snapped")
	}
	if bytes.Equal(opened.Pix, hidden.Pix) {
		t.Error("closed panel still shows open frame")
	}
}

func TestDropdownPlacePinTransitionKeepsRowClickable(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), lang: langEN}
	tt := dropdownPanelTester(t, w, dropdownPlace, now)
	before, ok := tt.Find("Argentina · Buenos Aires")
	if !ok {
		t.Fatal("Argentina · Buenos Aires not found before pin")
	}
	if err := tt.Click("Pin Argentina · Buenos Aires"); err != nil {
		t.Fatalf("pinning Buenos Aires: %v", err)
	}
	tt.Frame()
	if !w.isPinned("buenos-aires") {
		t.Fatalf("pinned places = %v, want buenos-aires pinned", w.pinnedPlaces)
	}
	if !tt.FramePending() {
		t.Error("pin reorder did not request transition frames")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid, ok := tt.Find("Argentina · Buenos Aires")
	if !ok {
		t.Fatal("pinned row disappeared mid transition")
	}
	tt.Advance(140 * time.Millisecond)
	tt.Frame()
	settleDropdownPanel(t, tt)
	after, ok := tt.Find("Argentina · Buenos Aires")
	if !ok {
		t.Fatal("pinned row disappeared after transition")
	}
	if after.Y >= before.Y {
		t.Errorf("pinned row y = %.1f, want above before y = %.1f", after.Y, before.Y)
	}
	if !(mid.Y < before.Y && mid.Y > after.Y) {
		t.Errorf("pinned row jumped instead of sliding: before y=%.1f mid y=%.1f after y=%.1f", before.Y, mid.Y, after.Y)
	}
	if err := tt.Click("Argentina · Buenos Aires"); err != nil {
		t.Fatalf("clicking pinned row: %v", err)
	}
	tt.Frame()
	if w.place().ID != "buenos-aires" {
		t.Errorf("selected place = %q, want buenos-aires", w.place().ID)
	}
}

func TestDropdownRowHoverAnimatesAndSelects(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		kind     dropdownKind
		label    string
		make     func() *widget
		selected func(*widget) bool
	}{
		{
			"place",
			dropdownPlace,
			"China · Shanghai",
			func() *widget {
				return &widget{pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces(), lang: langEN}
			},
			func(w *widget) bool { return w.zone == 1 },
		},
		{
			"face",
			dropdownFace,
			"Flip clock",
			func() *widget {
				return &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
			},
			func(w *widget) bool { return w.face == faceFlip },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tc.make()
			tt := dropdownPanelTester(t, w, tc.kind, now)
			row, ok := tt.Find(tc.label)
			if !ok {
				t.Fatalf("%q not found", tc.label)
			}
			before := snapshotRGBA(tt.Image())
			tt.Move(row.X+row.W/2, row.Y+row.H/2)
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("row hover did not request animation frames")
			}
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			mid := snapshotRGBA(tt.Image())
			tt.Advance(170 * time.Millisecond)
			tt.Frame()
			settleDropdownPanel(t, tt)
			settled := snapshotRGBA(tt.Image())
			if rectPixelsEqual(before, settled, row) {
				t.Error("hover settled row pixels match idle row")
			}
			if rectPixelsEqual(mid, settled, row) {
				t.Error("mid hover row pixels match settled frame; hover color snapped")
			}
			if err := tt.Click(tc.label); err != nil {
				t.Fatalf("clicking hovered row %q: %v", tc.label, err)
			}
			tt.Frame()
			if !tc.selected(w) {
				t.Errorf("clicking hovered row %q did not update widget state", tc.label)
			}
		})
	}
}

func TestOpenDropdownSwitchesKindThroughHost(t *testing.T) {
	host := &fakeDropdownHost{}
	w := &widget{pinned: defaultPinned, menuHost: host}
	w.openDropdown(dropdownPlace, ui.Rect{X: 1, Y: 2, W: 3, H: 4})
	w.openDropdown(dropdownFace, ui.Rect{X: 5, Y: 6, W: 7, H: 8})
	if w.menu != dropdownFace {
		t.Fatalf("menu = %d after switching, want face", w.menu)
	}
	if len(host.opens) != 2 || host.opens[0].kind != dropdownPlace || host.opens[1].kind != dropdownFace {
		t.Fatalf("host opens = %+v, want place then face", host.opens)
	}
	if host.closes != 0 {
		t.Errorf("host closes = %d after switching kind, want 0", host.closes)
	}
	w.closeDropdown()
	if w.menu != dropdownNone || host.closes != 1 {
		t.Errorf("after close: menu = %d closes = %d, want none and 1", w.menu, host.closes)
	}
}
