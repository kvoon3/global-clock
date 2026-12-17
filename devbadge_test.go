//go:build devbadge

package main

import (
	"global-clock/clock"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestDevSuffixFormat(t *testing.T) {
	if got := devSuffix("feat/x"); got != " [feat/x]" {
		t.Errorf("devSuffix(\"feat/x\") = %q, want \" [feat/x]\"", got)
	}
	if got := devSuffix(""); got != "" {
		t.Errorf("devSuffix(\"\") = %q, want empty so the tooltip concat is always safe", got)
	}
}

func TestDevSuffixTruncatesLongBranches(t *testing.T) {
	exact := strings.Repeat("b", devSuffixBranchMax)
	if got := devSuffix(exact); got != " ["+exact+"]" {
		t.Errorf("devSuffix of a %d-rune branch truncated early, want the branch intact at the limit", devSuffixBranchMax)
	}
	long := strings.Repeat("b", devSuffixBranchMax+8)
	want := " [" + strings.Repeat("b", devSuffixBranchMax) + "…]"
	if got := devSuffix(long); got != want {
		t.Errorf("devSuffix of a %d-rune branch = %q, want %q to stay under the Windows tooltip cap", len(long), got, want)
	}
}

func TestDevSuffixCountsRunesNotBytes(t *testing.T) {
	long := strings.Repeat("ä", devSuffixBranchMax+8)
	want := " [" + strings.Repeat("ä", devSuffixBranchMax) + "…]"
	if got := devSuffix(long); got != want {
		t.Errorf("devSuffix of a multibyte branch = %q, want %q (rune-counted truncation)", got, want)
	}
}

func TestDevTitleEmptyBranch(t *testing.T) {
	if got := devTitle(""); got != nil {
		t.Errorf("devTitle(\"\") = %v, want nil so the menu prepend is a no-op without a branch", got)
	}
}

func TestDevTitleShape(t *testing.T) {
	items := devTitle("feat/x")
	if len(items) != 2 {
		t.Fatalf("devTitle(\"feat/x\") has %d items, want the branch row plus one separator", len(items))
	}
	if items[0].ID != "dev-branch" {
		t.Errorf("branch row ID = %q, want dev-branch", items[0].ID)
	}
	if items[0].Label != "feat/x" {
		t.Errorf("branch row Label = %q, want the full branch", items[0].Label)
	}
	if !items[0].Disabled {
		t.Errorf("branch row Disabled = false, want a non-clickable title row")
	}
	if items[1].Type != mygo.MenuItemSeparator {
		t.Errorf("second item type = %v, want a separator after the branch row", items[1].Type)
	}
}

func TestDevBadgeShowsLongBranchUntruncated(t *testing.T) {
	w := &widget{windowSize: testSize}
	long := strings.Repeat("b", 40)
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(func(c *ui.Context) { w.devBadgeBranch(c, long) }, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	r, ok := tt.Find(long)
	if !ok {
		t.Fatalf("long branch not findable by label, want the full branch string on the element")
	}
	if r.W <= 120 {
		t.Errorf("badge rect width r.W = %.1f, want a pill wide enough for the whole 40-rune branch, untruncated", r.W)
	}
}

func TestDevBadgeShowsInjectedBranch(t *testing.T) {
	w := &widget{windowSize: testSize}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(func(c *ui.Context) { w.devBadgeBranch(c, "feat/badge") }, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	r, ok := tt.Find("feat/badge")
	if !ok {
		t.Fatalf("badge not findable by the injected branch label, want the branch string on the element")
	}
	if r.W <= 0 || r.H <= 0 {
		t.Fatalf("badge rect = %v, want a sized pill at the bottom", r)
	}
	if cx := r.X + r.W/2; cx < float32(testSize)/2-1 || cx > float32(testSize)/2+1 {
		t.Errorf("badge center x = %.1f, want %.1f (horizontally centered in the window)", cx, float32(testSize)/2)
	}
	if bottom := r.Y + r.H; bottom < float32(testSize)-devBadgeInset-1 || bottom > float32(testSize)-devBadgeInset+1 {
		t.Errorf("badge bottom = %.1f, want %.1f (fixed inset from the window edge)", bottom, float32(testSize)-devBadgeInset)
	}
	if pixelAt(tt.Image(), int(r.X+r.W/2), int(r.Y+r.H/2)).A == 0 {
		t.Errorf("badge rect center pixel is transparent, want the black pill painted")
	}
	if _, ok := tt.Find("copy branch name"); !ok {
		t.Errorf("copy button not findable by label inside the badge, want a copy icon button on its right")
	}
}

func TestDevBadgeCopyButtonCopiesBranch(t *testing.T) {
	w := &widget{windowSize: testSize}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(func(c *ui.Context) { w.devBadgeBranch(c, "feat/badge") }, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	_, ok := tt.Find("copy branch name")
	if !ok {
		t.Fatalf("copy button not findable by label, want it inside the badge")
	}
	copied := ""
	orig := devCopyBranch
	devCopyBranch = func(b string) { copied = b }
	t.Cleanup(func() {
		devCopyBranch = orig
		devCopiedAt = time.Time{}
	})
	if err := tt.Click("copy branch name"); err != nil {
		t.Fatalf("clicking the copy button: %v", err)
	}
	tt.Frame()
	if copied != "feat/badge" {
		t.Errorf("copy button click copied %q, want the full branch name \"feat/badge\"", copied)
	}
}

func TestDevFaceBandKeepsBadgeBelowDial(t *testing.T) {
	branch := devBranchName()
	if branch == "" {
		t.Fatal("devBranchName() resolved empty in a git checkout, want a branch to reserve the band for")
	}
	live := &widget{}
	if got := live.devFaceBand(); got != devBadgeBand {
		t.Errorf("devFaceBand() = %.1f, want %d so the badge sits below the dial", got, devBadgeBand)
	}
	inset := toolbarHeightFor(float32(testSize))
	fr := ui.Rect{X: 0, Y: inset, W: float32(testSize), H: float32(testSize) - inset - devBadgeBand}
	_, cy, faceR, _ := faceMetrics(fr)
	dialBottom := cy + faceR
	pillTop := float32(testSize) - devBadgeInset - devBadgeHeight
	if pillTop <= dialBottom {
		t.Errorf("badge top %.1f is not below the dial bottom %.1f at size %d, want the face band to keep them apart", pillTop, dialBottom, testSize)
	}
	fixed := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	shot := &widget{}
	shot.now = func(time.Time) time.Time { return fixed }
	if got := shot.devFaceBand(); got != 0 {
		t.Errorf("devFaceBand() in shot mode = %.1f, want 0 to keep rendered screenshots identical", got)
	}
}

func TestDevBadgeEmptyBranchRendersNothing(t *testing.T) {
	w := &widget{windowSize: testSize}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(func(c *ui.Context) { w.devBadgeBranch(c, "") }, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	if texts := tt.Texts(); len(texts) != 0 {
		t.Errorf("empty branch rendered %v, want no badge element at all", texts)
	}
}

func TestDevBadgeSuppressesInShotMode(t *testing.T) {
	branch := devBranchName()
	if branch == "" {
		t.Fatal("devBranchName() resolved empty in a git checkout, want a branch to prove suppression against")
	}
	w := &widget{}
	fixed := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	w.now = func(time.Time) time.Time { return fixed }
	tt := ui.NewTesterWith(w.view, shotSize, shotSize, ui.TesterOptions{Now: fixed})
	tt.Frame()
	if _, ok := tt.Find(branch); ok {
		t.Errorf("badge labeled %q is findable in shot mode, want it suppressed like updateNotice so released screenshots stay clean", branch)
	}
}

func TestDevBadgePressFallsThrough(t *testing.T) {
	w := &widget{pinned: defaultPinned}
	branch := devBranchName()
	if branch == "" {
		t.Fatal("devBranchName() resolved empty in a git checkout, want a badge to press through")
	}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, clock.Belgrade)
	tt := ui.NewTesterWith(w.view, testSize, testSize, ui.TesterOptions{Now: now})
	tt.Frame()
	r, ok := tt.Find(branch)
	if !ok {
		t.Fatalf("badge labeled %q not findable in the live view, want a badge at the bottom-left", branch)
	}
	bx, by := r.X+r.W/2, r.Y+r.H/2
	tt.Move(bx, by)
	tt.Frame()
	tt.Press(bx, by)
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n < 1000 {
		t.Errorf("pressing over the dev badge killed the toolbar (%d dark pixels), want the press to fall through to the root drag handler", n)
	}
	tt.Release(bx, by)
	tt.Frame()
	if n := countDarkInStrip(tt.Image()); n < 1000 {
		t.Errorf("releasing over the dev badge killed the toolbar (%d dark pixels), want the press to fall through to the root drag handler", n)
	}
}

func TestDevBranchIsLinkerInjectedSymbol(t *testing.T) {
	_ = devBranch
}
