//go:build !devbadge

package main

import (
	"testing"
	"time"
)

func TestProductionHidesDevRisoPreview(t *testing.T) {
	if _, ok := devRisoPhaseOverride(); ok {
		t.Fatal("production build exposes a Riso phase override")
	}
	now := time.Date(2026, 12, 22, 16, 42, 10, 0, time.UTC)
	w := &widget{
		face:         faceRiso,
		zone:         0,
		pinned:       defaultPinned,
		lang:         langEN,
		pinnedPlaces: defaultPinnedPlaces(),
		menu:         dropdownPlace,
		menuHost:     &fakeDropdownHost{},
		windowSize:   testSize,
	}
	tt := dropdownPanelTester(t, w, dropdownPlace, now)
	if tt.HasText("Preview:") {
		t.Error("production place menu shows a dev preview row")
	}
	if !tt.HasText("Christmas countdown") {
		t.Error("production place menu is missing the Christmas countdown option")
	}
}
