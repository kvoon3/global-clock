//go:build !devbadge

package main

import (
	"global-clock/clock"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDevSeamsInertWithoutTag(t *testing.T) {
	if got := devTraySuffix(); got != "" {
		t.Errorf("devTraySuffix() = %q, want empty in a production build", got)
	}
	if got := devMenuTitle(); got != nil {
		t.Errorf("devMenuTitle() = %v, want nil in a production build", got)
	}
}

func TestDevBadgeStubFramesCleanly(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(func(c *ui.Context) { w.devBadge(c) }, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	if tt.Image() == nil {
		t.Errorf("framing a widget through the stub devBadge produced no image, want a clean frame")
	}
}
