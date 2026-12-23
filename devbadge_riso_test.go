//go:build devbadge

package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDevRisoPreviewVisibleInFaceMenu(t *testing.T) {
	devRisoState = 0
	defer func() { devRisoState = 0 }()
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)
	w := &widget{face: faceRiso, pinned: defaultPinned, lang: langEN, menuHost: &fakeDropdownHost{}}
	w.openDropdown(dropdownFace, ui.Rect{X: 10, Y: 10, W: 22, H: 22})
	_, height := w.dropdownPanelSize(dropdownFace)
	panel := dropdownPanelTester(t, w, dropdownFace, now)
	row, ok := panel.Find("Preview: Auto")
	if !ok {
		t.Fatal("dev face menu is missing the Riso preview row")
	}
	if row.Y+row.H > float32(height) {
		t.Errorf("dev Riso preview row %+v is clipped in face menu of height %d", row, height)
	}
}

func TestDevRisoPreviewCyclesStates(t *testing.T) {
	devRisoState = 0
	defer func() { devRisoState = 0 }()
	w := &widget{lang: langZH, face: faceRiso, pinned: defaultPinned}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			w.devRisoPreviewRow(c)
		})
	}, 248, 60, ui.TesterOptions{Now: time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)})
	tt.Frame()
	labels := []string{"预览：自动", "预览：午夜套印", "预览：余温卡片", "预览：自动"}
	phases := []risoPhase{risoPhaseChristmasDay, risoPhaseAfterglow, 0}
	oks := []bool{true, true, false}
	for i := range phases {
		if !tt.HasText(labels[i]) {
			t.Fatalf("preview row missing label %q", labels[i])
		}
		if err := tt.Click(labels[i]); err != nil {
			t.Fatalf("clicking %q: %v", labels[i], err)
		}
		tt.Frame()
		if !tt.HasText(labels[i+1]) {
			t.Errorf("after clicking %q preview row did not show %q", labels[i], labels[i+1])
		}
		phase, ok := devRisoPhaseOverride()
		if ok != oks[i] || (ok && phase != phases[i]) {
			t.Errorf("after clicking %q override = %v, %v; want %v, %v", labels[i], phase, ok, phases[i], oks[i])
		}
	}
}
