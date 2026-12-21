package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func tileHasWhiteBadge(img image.Image, r ui.Rect) bool {
	x0 := int(r.X + r.W - 21)
	y0 := int(r.Y + r.H - 21)
	x1 := int(r.X + r.W - 8)
	y1 := int(r.Y + r.H - 8)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			if c.A >= 220 && c.R >= 220 && c.G >= 220 && c.B >= 220 {
				return true
			}
		}
	}
	return false
}

func tileTopEdgeWhiteFraction(img image.Image, r ui.Rect) float32 {
	y := int(r.Y) + 1
	x0 := int(r.X + r.W*0.25)
	x1 := int(r.X + r.W*0.75)
	white, total := 0, 0
	for x := x0; x < x1; x++ {
		total++
		c := pixelAt(img, x, y)
		if c.A >= 240 && c.R >= 230 && c.G >= 230 && c.B >= 230 {
			white++
		}
	}
	if total == 0 {
		return 0
	}
	return float32(white) / float32(total)
}

func tileAverageBrightness(img image.Image, r ui.Rect, inset int) float32 {
	sum, n := 0, 0
	x0 := int(r.X) + inset
	y0 := int(r.Y) + inset
	x1 := int(r.X+r.W) - inset
	y1 := int(r.Y+r.H) - inset
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			sum += int(c.R) + int(c.G) + int(c.B)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return float32(sum) / float32(n)
}

func (r *galleryRig) draft() *widget {
	return r.st.s.w
}

func activeFaceScrollKey(st *settingsTester) string {
	if st.s.w.effectiveFaceSubTab() == settingsFaceSubTabBG {
		return "face-background"
	}
	return "face-style"
}

func activeSettingsScrollKey(st *settingsTester) string {
	if st.s.w.settingsTab == settingsTabFace {
		return activeFaceScrollKey(st)
	}
	return fmt.Sprintf("page-%d", st.s.w.settingsTab)
}

func openFaceSubtabForTest(st *settingsTester, subtab int) {
	st.t.Helper()
	st.s.w.settingsTab = settingsTabFace
	st.s.w.faceSubTab = subtab
	st.s.w.pickerOpen = false
	st.s.w.refreshSettings()
	st.frame()
	st.tt.Advance(260 * time.Millisecond)
	st.frame()
}

func openBackgroundPage(st *settingsTester) {
	openFaceSubtabForTest(st, settingsFaceSubTabBG)
}

func openBackgroundSection(st *settingsTester) {
	openFaceSubtabForTest(st, settingsFaceSubTabBG)
}

func openAboutTabForTest(st *settingsTester) {
	st.t.Helper()
	st.switchTab(st.w.lang.tr("settings_tab_about"))
	st.frame()
}

func settingsViewport(st *settingsTester) (float32, float32) {
	if st.s.w.settingsTab == settingsTabFace {
		return faceSubcontentTop(st), faceContentBottom(st)
	}
	return faceContentTop(), faceContentBottom(st)
}

func settingsScrollPoint(st *settingsTester) (float32, float32) {
	top, bottom := settingsViewport(st)
	return faceScrollX, (top + bottom) / 2
}

func scrollSettingsBy(st *settingsTester, dy float32) {
	_, y := settingsScrollPoint(st)
	st.tt.Scroll(faceScrollX, y, 0, dy)
	st.tt.Frame()
}

func scrollSettingsToTop(st *settingsTester, label string) {
	st.t.Helper()
	key := activeSettingsScrollKey(st)
	state := st.s.scrollState(key)
	for i := 0; i < 8 && state.Y > 0; i++ {
		scrollSettingsBy(st, -state.Y-100)
	}
	top, bottom := settingsViewport(st)
	for i := 0; i < 16; i++ {
		r, ok := st.tt.Find(label)
		if !ok {
			return
		}
		if r.H > 0 && r.W > 0 && r.Y >= top-1 && r.Y+r.H <= bottom+1 {
			return
		}
		dy := float32(160)
		if r.H > 0 && r.Y < top {
			dy = -160
		} else if r.H == 0 && r.Y <= top+1 {
			dy = -160
		}
		scrollSettingsBy(st, dy)
	}
}

func advanceReveal(st *settingsTester, d time.Duration) {
	st.tt.Advance(d)
	st.frame()
}

func scrollSubLabelFully(st *settingsTester, label string) ui.Rect {
	st.t.Helper()
	top, bottom := settingsViewport(st)
	visible := bottom - top
	coarse := min(float32(140), max(float32(24), visible*0.35))
	fine := min(float32(16), max(float32(6), visible*0.12))
	for i := 0; i < 120; i++ {
		r, ok := st.tt.Find(label)
		if !ok {
			st.t.Fatalf("label %q not found in active subtab", label)
		}
		if r.H > 0 && r.W > 0 && r.Y > top+0.5 && r.Y+r.H < bottom-0.5 {
			return r
		}
		var dy float32
		switch {
		case r.H == 0 && r.Y <= top+1:
			dy = -coarse
		case r.H == 0:
			dy = coarse
		case r.Y <= top+0.5:
			dy = -fine
		case r.Y+r.H >= bottom-0.5:
			dy = fine
		default:
			dy = fine
		}
		scrollSettingsBy(st, dy)
	}
	r, ok := st.tt.Find(label)
	if !ok {
		st.t.Fatalf("label %q not found", label)
	}
	return r
}

type pageRecorder struct {
	mu    sync.Mutex
	pages []int
}

func (p *pageRecorder) record(page int) {
	p.mu.Lock()
	p.pages = append(p.pages, page)
	p.mu.Unlock()
}

func (p *pageRecorder) all() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int(nil), p.pages...)
}

func galleryPagePhotos(page, n int) []onlinePhoto {
	base := (page - 1) * 100
	photos := make([]onlinePhoto, n)
	for i := range photos {
		photos[i] = onlinePhoto{ID: strconv.Itoa(base + 10 + i), Author: fmt.Sprintf("P%d %d", page, i+1)}
	}
	return photos
}

func galleryPhotoLabel(w *widget, author string) string {
	return w.lang.trf("settings_background_online_by_fmt", author)
}

func reflectDeepEqualInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func newBackgroundRig(t *testing.T, g *onlineGallery, lang Lang, now time.Time, setup func(*widget)) *galleryRig {
	t.Helper()
	rig := &galleryRig{t: t, now: now, pump: &testMainPump{}}
	rig.w = &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         lang,
		systemLang:   lang,
		wallpapers:   defaultFaceWallpapers(),
		gallery:      g,
		now:          func(time.Time) time.Time { return now },
		onMain:       rig.pump.post,
		saveLook:     func(prefs) {},
		refresh:      func() {},
	}
	if setup != nil {
		setup(rig.w)
	}
	rig.st = newSettingsTester(t, rig.w, now)
	return rig
}

func TestBackgroundRotationSelectionVisuals(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	open := func(rotate bool, spec string, pool []string) *settingsTester {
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
		if rotate {
			w.wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeRotation, Pool: pool, IntervalMinutes: 15}
		} else {
			w.wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: spec}
		}
		w.wallpaper = w.wallpapers[faceBackgroundFlip]
		st := newSettingsTester(t, w, now)
		openBackgroundSection(st)
		st.settle()
		return st
	}
	rot := open(true, "", []string{builtinBackgroundPrefix + "beach"})
	beach := scrollSubLabelFully(rot, "Beach sunset")
	mountain := scrollSubLabelFully(rot, "Mountain dusk")
	if math.Abs(float64(beach.Y-mountain.Y)) > 0.5 {
		t.Fatalf("rotation test tiles not on one row: beach=%+v mountain=%+v", beach, mountain)
	}
	img := snapshotRGBA(rot.tt.Image())
	if !tileHasWhiteBadge(img, beach) {
		t.Error("selected rotation tile missing check badge")
	}
	if tileHasWhiteBadge(img, mountain) {
		t.Error("unselected rotation tile shows check badge")
	}
	if f := tileTopEdgeWhiteFraction(img, beach); f > 0.2 {
		t.Errorf("selected rotation tile top edge white fraction = %.2f, want no border highlight", f)
	}
	if b, bf := tileAverageBrightness(img, beach, 6), tileAverageBrightness(img, mountain, 6); b < bf-5 {
		t.Errorf("selected rotation tile brightness %.1f below unselected %.1f, want selected brighter", b, bf)
	}
	single := open(false, "", []string{""})
	snone := scrollSubLabelFully(single, "No background")
	smountain := scrollSubLabelFully(single, "Mountain dusk")
	if math.Abs(float64(snone.Y-smountain.Y)) > 0.5 {
		t.Fatalf("single test tiles not on one row: none=%+v mountain=%+v", snone, smountain)
	}
	simg := snapshotRGBA(single.tt.Image())
	if f := tileTopEdgeWhiteFraction(simg, snone); f < 0.3 {
		t.Errorf("selected single tile top edge white fraction = %.2f, want visible border highlight", f)
	}
	if f := tileTopEdgeWhiteFraction(simg, smountain); f > 0.15 {
		t.Errorf("unselected single tile top edge white fraction = %.2f, want no border", f)
	}
	if tileHasWhiteBadge(simg, snone) {
		t.Error("single mode selected tile shows rotation check badge")
	}
}

func TestBackgroundNoneTileAndDraftIsolation(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	openBackgroundSection(st)
	st.settle()
	st.click("Beach sunset")
	st.settle()
	if draft.wallpaper.Spec != builtinBackgroundPrefix+"beach" || w.wallpaper.Spec != "" {
		t.Fatalf("after Beach sunset: draft=%+v base=%+v", draft.wallpaper, w.wallpaper)
	}
	scrollSettingsToTop(st, "No background")
	st.click("No background")
	st.settle()
	if draft.wallpaper.Spec != "" || draft.wallpaper.Mode != wallpaperModeSingle {
		t.Errorf("after No background: draft wallpaper=%+v, want single empty", draft.wallpaper)
	}
	if len(saved) != 0 {
		t.Errorf("draft background selection persisted before Save: %+v", saved)
	}
	scrollSettingsToTop(st, "Beach sunset")
	st.click("Beach sunset")
	st.settle()
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != builtinBackgroundPrefix+"beach" {
		t.Fatalf("Save persisted %+v, want flip beach", saved)
	}
	if w.wallpaper.Spec != builtinBackgroundPrefix+"beach" {
		t.Errorf("base wallpaper after Save = %+v", w.wallpaper)
	}
	scrollSettingsToTop(st, "Rotate")
	st.click("Rotate")
	st.frame()
	if draft.wallpaper.Mode != wallpaperModeRotation {
		t.Errorf("Rotate did not switch draft mode: %+v", draft.wallpaper)
	}
	if !hasLabel(st.tt, "Every") {
		t.Error("rotation interval row missing after switching to Rotate")
	}
	st.click("15 min")
	st.frame()
	if draft.wallpaper.IntervalMinutes != 15 {
		t.Errorf("interval draft = %d, want 15", draft.wallpaper.IntervalMinutes)
	}
	st.click("Single")
	st.frame()
	if draft.wallpaper.Mode != wallpaperModeSingle {
		t.Errorf("Single did not restore mode: %+v", draft.wallpaper)
	}
	if len(saved) != 1 {
		t.Errorf("mode changes persisted before Save: %+v", saved)
	}
}

func TestBackgroundPlacementRowOnScriptFace(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceScript,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	openBackgroundSection(st)
	st.settle()
	for _, label := range []string{"Placement", "Full window", "Inside text"} {
		scrollSubLabelFully(st, label)
	}
	st.click("Inside text")
	st.settle()
	if draft.wallpaper.Placement != wallpaperPlacementText {
		t.Fatalf("draft placement after Inside text = %q, want text", draft.wallpaper.Placement)
	}
	if w.wallpaper.Placement != "" || len(saved) != 0 {
		t.Errorf("base placement = %q saved=%+v, want untouched before Save", w.wallpaper.Placement, saved)
	}
	if hasLabel(st.tt, "Live wallpapers stay full window.") {
		t.Error("dynamic wallpaper hint shown without a dynamic spec selected")
	}
	scrollSubLabelFully(st, "Aurora Flow")
	st.click("Aurora Flow")
	st.settle()
	if draft.wallpaper.Spec != "live:aurora" {
		t.Fatalf("draft spec after Aurora Flow = %q, want live:aurora", draft.wallpaper.Spec)
	}
	if !hasLabel(st.tt, "Live wallpapers stay full window.") {
		t.Error("dynamic wallpaper hint missing with live:aurora selected")
	}
	scrollSubLabelFully(st, "Full window")
	st.click("Full window")
	st.settle()
	if draft.wallpaper.Placement != "" {
		t.Errorf("draft placement after Full window = %q, want empty", draft.wallpaper.Placement)
	}
	st.click("Inside text")
	st.settle()
	if draft.wallpaper.Placement != wallpaperPlacementText || draft.wallpaper.Spec != "live:aurora" {
		t.Fatalf("draft before Save = %+v, want live:aurora with text placement", draft.wallpaper)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 {
		t.Fatalf("saved records = %d, want 1 after Save", len(saved))
	}
	if got := saved[0].Wallpapers[faceBackgroundScript]; got.Spec != "live:aurora" || got.Placement != wallpaperPlacementText {
		t.Errorf("saved script wallpaper = %+v, want live:aurora with text placement", got)
	}
	if w.wallpaper.Placement != wallpaperPlacementText || w.wallpaper.Spec != "live:aurora" {
		t.Errorf("base wallpaper after Save = %+v, want live:aurora with text placement", w.wallpaper)
	}
}

func TestBackgroundPlacementRowHiddenOnFlipFace(t *testing.T) {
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
	openBackgroundSection(st)
	st.settle()
	scrollSubLabelFully(st, "Mode")
	for _, label := range []string{"Placement", "Full window", "Inside text"} {
		if hasLabel(st.tt, label) {
			t.Errorf("flip background tab shows placement label %q", label)
		}
	}
}

func TestDynamicTabSelectsAnimatedWallpaperDraft(t *testing.T) {
	now := defaultSettingsNow()
	fixed := func(time.Time) time.Time { return now }
	var saved []prefs
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		wallpapers:   defaultFaceWallpapers(),
		now:          fixed,
		saveLook:     func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	draft := faceDraftForTest(st)
	openFaceSubtabForTest(st, settingsFaceSubTabStyle)
	preview, before := facePreviewAtTop(t, st)
	selectFaceSubtab(t, st, "Background")
	for _, label := range []string{"Aurora Flow", "Night Drift", "Water Light", "Day Cycle"} {
		scrollSubLabelFully(st, label)
		if !hasLabel(st.tt, label) {
			t.Errorf("Background tab missing dynamic %q", label)
		}
	}
	scrollSubLabelFully(st, "Aurora Flow")
	st.click("Aurora Flow")
	st.settle()
	if draft.wallpaper.Spec != "live:aurora" || w.wallpaper.Spec != "" {
		t.Fatalf("after Aurora Flow: draft=%+v base=%+v", draft.wallpaper, w.wallpaper)
	}
	if len(saved) != 0 {
		t.Errorf("dynamic draft persisted before Save: %+v", saved)
	}
	stState := draft.facePreviewStateAt(now, false)
	if !stState.bg.dynamic || stState.bg.spec != "live:aurora" {
		t.Errorf("draft preview background = %+v, want dynamic live:aurora", stState.bg)
	}
	r, after := facePreviewAtTop(t, st)
	if n := faceRectDiffCount(before, after, preview); n < 500 {
		t.Errorf("preview diff after selecting Aurora Flow = %d, want visible live background", n)
	}
	if r.Y != preview.Y {
		t.Errorf("preview moved while selecting dynamic wallpaper: %.1f -> %.1f", preview.Y, r.Y)
	}
	st.click("Save")
	st.settle()
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "live:aurora" || w.wallpaper.Spec != "live:aurora" {
		t.Errorf("after Save: saved=%+v base=%+v", saved, w.wallpaper)
	}
}

func TestOnlineInfiniteScrollAppendsPagesWithoutJumping(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			switch page {
			case 11:
				return galleryPagePhotos(11, 12), nil
			case 12:
				return galleryPagePhotos(12, 12), nil
			default:
				return nil, nil
			}
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "page 11 loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 11 && len(snap.photos) == 12
	})
	rig.st.frame()
	rig.pump.wait(t, "page 11 thumbs", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	for _, label := range []string{"Previous", "Next", "Page 11"} {
		if hasLabel(rig.st.tt, label) {
			t.Errorf("online tab still shows manual pager label %q", label)
		}
	}
	if _, ok := rig.st.tt.Find("Online gallery"); !ok {
		t.Fatal("Online gallery heading missing")
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 1")); !ok {
		t.Fatal("first page 11 tile missing")
	}
	if !reflectDeepEqualInts(rec.all(), []int{11}) {
		t.Fatalf("requested pages after initial load = %v, want [11]", rec.all())
	}
	onlineState := rig.st.s.scrollState("face-background")
	if onlineState.MaxY < 100 {
		t.Fatalf("online scroll MaxY = %.1f, want scrollable grid", onlineState.MaxY)
	}
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if onlineState.Y <= 0 {
		t.Fatalf("online scroll Y = %.1f after scrolling to bottom, want > 0", onlineState.Y)
	}
	rig.pump.wait(t, "page 12 requested and loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 12 && len(snap.photos) == 24 && !snap.loadingMore
	})
	rig.st.frame()
	if !reflectDeepEqualInts(rec.all(), []int{11, 12}) {
		t.Fatalf("requested pages after auto load = %v, want [11 12]", rec.all())
	}
	if onlineState.Y <= 0 {
		t.Error("scroll jumped to top after appending page 12")
	}
	if onlineState.MaxY <= 0 {
		t.Fatal("online content did not grow after appending")
	}
	beforeY := onlineState.Y
	rig.pump.wait(t, "page 12 thumbs", func() bool { return len(g.snapshot().thumbs) == 24 })
	rig.st.frame()
	if math.Abs(float64(onlineState.Y-beforeY)) > 0.5 {
		t.Errorf("scroll Y changed from %.1f to %.1f after page 12 append/thumbs", beforeY, onlineState.Y)
	}
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 12")); !ok {
		t.Fatal("last appended page 12 tile missing after scrolling")
	}
	rig.pump.wait(t, "page 13 empty", func() bool {
		snap := g.snapshot()
		return snap.atEnd && len(snap.photos) == 24
	})
	if !reflectDeepEqualInts(rec.all(), []int{11, 12, 13}) {
		t.Fatalf("requested pages after reaching end = %v, want [11 12 13]", rec.all())
	}
	rig.st.frame()
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find("No more photos."); !ok {
		t.Error("end-of-gallery footer not shown")
	}
	rig.st.frame()
	rig.st.frame()
	if !reflectDeepEqualInts(rec.all(), []int{11, 12, 13}) {
		t.Errorf("end of gallery requested more pages: %v", rec.all())
	}
}

func TestOnlineInfiniteScrollShowsLoadingMoreAndHandlesErrorRetry(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	started12, release12 := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	page12Calls := 0
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			switch page {
			case 11:
				return galleryPagePhotos(11, 12), nil
			case 12:
				mu.Lock()
				page12Calls++
				n := page12Calls
				mu.Unlock()
				if n == 1 {
					close(started12)
					<-release12
					return nil, errors.New("offline")
				}
				return galleryPagePhotos(12, 12), nil
			default:
				return nil, nil
			}
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "page 11 loaded", func() bool { return g.snapshot().page == 11 && g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	waitGallerySignal(t, started12, "page 12 fetch start")
	rig.st.frame()
	if _, ok := rig.st.tt.Find("Loading more…"); !ok {
		t.Error("Loading more footer not shown while appending")
	}
	if snap := g.snapshot(); !snap.loadingMore || snap.state != galleryLoaded || len(snap.photos) != 12 {
		t.Errorf("while loading more: %+v", snap)
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 12")); !ok {
		t.Error("existing photo removed while loading more")
	}
	release12 <- struct{}{}
	rig.pump.wait(t, "page 12 failure", func() bool { return g.snapshot().loadMoreErr })
	rig.st.frame()
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); !ok {
		t.Error("load-more error text missing")
	}
	if _, ok := rig.st.tt.Find("Retry"); !ok {
		t.Error("load-more Retry button missing")
	}
	if snap := g.snapshot(); snap.state != galleryLoaded || len(snap.photos) != 12 || snap.loadingMore || !snap.loadMoreErr {
		t.Errorf("after load-more failure: %+v", snap)
	}
	rig.st.frame()
	rig.st.frame()
	if got := rec.all(); !reflectDeepEqualInts(got, []int{11, 12}) {
		t.Errorf("failed load-more retried automatically: %v", got)
	}
	rig.st.click("Retry")
	rig.pump.wait(t, "page 12 retry loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 12 && len(snap.photos) == 24 && !snap.loadMoreErr && !snap.loadingMore
	})
	rig.st.frame()
	if !reflectDeepEqualInts(rec.all(), []int{11, 12, 12}) {
		t.Errorf("requested pages after retry = %v, want [11 12 12]", rec.all())
	}
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); ok {
		t.Error("load-more error still shown after retry succeeded")
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 12")); !ok {
		t.Error("retried page 12 tiles missing")
	}
}

func TestOnlineInitialFailureRetryAndEmptyState(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	var mu sync.Mutex
	fail := true
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			mu.Lock()
			f := fail
			mu.Unlock()
			if f {
				return nil, errors.New("offline")
			}
			return galleryPagePhotos(11, 12), nil
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "initial failure", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	for _, label := range []string{"Couldn't load the online gallery.", "Retry"} {
		scrollSettingsToTop(rig.st, label)
		if _, ok := rig.st.tt.Find(label); !ok {
			t.Errorf("initial failure missing %q", label)
		}
	}
	if _, ok := rig.st.tt.Find("No more photos."); ok {
		t.Error("failed initial load showed end state")
	}
	mu.Lock()
	fail = false
	mu.Unlock()
	scrollSettingsToTop(rig.st, "Retry")
	rig.st.click("Retry")
	rig.pump.wait(t, "retry loaded", func() bool { return g.snapshot().state == galleryLoaded && len(g.snapshot().photos) == 12 })
	rig.st.frame()
	if !reflectDeepEqualInts(rec.all(), []int{11, 11}) {
		t.Errorf("requested pages = %v, want [11 11]", rec.all())
	}
	scrollSettingsToTop(rig.st, galleryPhotoLabel(rig.draft(), "P11 1"))
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 1")); !ok {
		t.Error("retried initial gallery tiles missing")
	}

	rec2 := &pageRecorder{}
	g2 := &onlineGallery{
		list:     func(page int) ([]onlinePhoto, error) { rec2.record(page); return nil, nil },
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig2 := newGalleryRig(t, g2, langEN, now)
	openBackgroundPage(rig2.st)
	rig2.pump.wait(t, "empty gallery", func() bool { return g2.snapshot().state == galleryLoaded && g2.snapshot().atEnd })
	rig2.st.frame()
	scrollSettingsToTop(rig2.st, "No more photos.")
	if _, ok := rig2.st.tt.Find("No more photos."); !ok {
		t.Error("empty gallery missing end message")
	}
	if _, ok := rig2.st.tt.Find("Retry"); ok {
		t.Error("empty gallery showed Retry")
	}
	if _, ok := rig2.st.tt.Find("Previous"); ok {
		t.Error("empty gallery showed manual pager")
	}
}

func TestOnlineSkeletonAndStaleAppendResult(t *testing.T) {
	now := defaultSettingsNow()
	started, release := make(chan struct{}), make(chan struct{})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			if page == 11 {
				close(started)
				<-release
				return galleryPagePhotos(11, 12), nil
			}
			return nil, nil
		},
		fetch:    func(url string) ([]byte, error) { return nil, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	waitGallerySignal(t, started, "page 11 start")
	scrollSettingsToTop(rig.st, "Loading gallery…")
	rig.st.frame()
	if !hasLabel(rig.st.tt, "Loading gallery…") {
		t.Error("loading status missing while initial gallery loads")
	}
	if !rig.st.tt.FramePending() {
		t.Error("loading skeleton did not request animation frames")
	}
	release <- struct{}{}
	rig.pump.wait(t, "page 11 loaded", func() bool { return g.snapshot().state == galleryLoaded })

	g2 := &onlineGallery{
		list:     func(int) ([]onlinePhoto, error) { return nil, nil },
		fetch:    func(string) ([]byte, error) { return nil, nil },
		cacheDir: t.TempDir(),
	}
	epoch, page, ok := g2.beginCatalog(false)
	if !ok || page != 11 {
		t.Fatalf("beginCatalog = (%d,%d,%v), want 11", epoch, page, ok)
	}
	if !g2.finishCatalog(epoch, galleryPagePhotos(11, 12), nil) {
		t.Fatal("initial catalog not accepted")
	}
	nextEpoch, nextPage, ok := g2.beginNextPage()
	if !ok || nextPage != 12 {
		t.Fatalf("beginNextPage = (%d,%d,%v), want 12", nextEpoch, nextPage, ok)
	}
	if _, _, ok := g2.beginNextPage(); ok {
		t.Error("beginNextPage started duplicate load while loading more")
	}
	if g2.finishCatalog(epoch, galleryPagePhotos(11, 12), nil) {
		t.Error("stale initial epoch accepted during append")
	}
	if snap := g2.snapshot(); snap.state != galleryLoaded || !snap.loadingMore || len(snap.photos) != 12 {
		t.Errorf("after stale result: %+v, want loaded with 12 while loading more", snap)
	}
	if !g2.finishCatalog(nextEpoch, galleryPagePhotos(12, 5), nil) {
		t.Fatal("append result not accepted")
	}
	if snap := g2.snapshot(); snap.loadingMore || snap.page != 12 || len(snap.photos) != 17 {
		t.Errorf("after append: loadingMore=%v page=%d photos=%d, want false/12/17", snap.loadingMore, snap.page, len(snap.photos))
	}
}

func TestOnlineChineseInfiniteScroll(t *testing.T) {
	now := defaultSettingsNow()
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	started, release := make(chan struct{}), make(chan struct{})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			switch page {
			case 11:
				return galleryPagePhotos(11, 12), nil
			case 12:
				close(started)
				<-release
				return nil, nil
			default:
				return nil, nil
			}
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langZH, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "page 11 loaded", func() bool { return g.snapshot().page == 11 && g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	if _, ok := rig.st.tt.Find("在线图库"); !ok {
		t.Fatal("Chinese online heading missing")
	}
	if _, ok := rig.st.tt.Find("摄影：P11 1"); !ok {
		t.Fatal("Chinese page 11 tile missing")
	}
	for _, label := range []string{"上一页", "下一页", "第 11 页"} {
		if hasLabel(rig.st.tt, label) {
			t.Errorf("Chinese online tab shows manual pager %q", label)
		}
	}
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	waitGallerySignal(t, started, "Chinese page 12 fetch start")
	rig.st.frame()
	if _, ok := rig.st.tt.Find("正在加载更多…"); !ok {
		t.Error("Chinese loading-more footer missing")
	}
	release <- struct{}{}
	rig.pump.wait(t, "Chinese end", func() bool { return g.snapshot().atEnd })
	rig.st.frame()
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find("没有更多图片。"); !ok {
		t.Error("Chinese end-of-gallery message missing")
	}
	if _, ok := rig.st.tt.Find("摄影：P11 12"); !ok {
		t.Error("Chinese existing tiles missing after end")
	}
}

func TestOnlineTileLoadingSweepAndReveal(t *testing.T) {
	now := defaultSettingsNow()
	yellow := testGalleryPNG(t, 20, 14, color.RGBA{R: 244, G: 208, B: 38, A: 255})
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			if page != 11 {
				return nil, nil
			}
			return galleryPagePhotos(11, 2), nil
		},
		fetch: func(url string) ([]byte, error) {
			once.Do(func() { close(started) })
			<-release
			return yellow, nil
		},
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "page loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	waitGallerySignal(t, started, "thumbnail fetch start")
	rig.st.frame()
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 1")); !ok {
		t.Fatal("photo tile label not found while thumbnail loads")
	}
	close(release)
	rig.pump.wait(t, "thumbs loaded", func() bool { return len(g.snapshot().thumbs) == 2 })
	rig.st.frame()
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 1")); !ok {
		t.Fatal("photo tile disappeared after thumbnail load")
	}
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	tile := scrollSubLabelFully(rig.st, galleryPhotoLabel(rig.draft(), "P11 1"))
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	img := snapshotRGBA(rig.st.tt.Image())
	cx, cy := int(tile.X+tile.W/2), int(tile.Y+tile.H-18)
	c := pixelAt(img, cx, cy)
	if c.R < 200 || c.G < 160 || c.B > 100 {
		t.Errorf("revealed thumbnail pixel = %v, want yellow image at (%d,%d) tile=%+v", c, cx, cy, tile)
	}
}

func cacheTestPhotos(t *testing.T, dir string, ids ...string) {
	t.Helper()
	colors := []color.RGBA{
		{R: 210, G: 80, B: 70, A: 255},
		{R: 70, G: 160, B: 210, A: 255},
		{R: 80, G: 190, B: 110, A: 255},
		{R: 220, G: 180, B: 60, A: 255},
	}
	for i, id := range ids {
		png := testGalleryPNG(t, 24, 16, colors[i%len(colors)])
		if err := writeGalleryCache(dir, id, png); err != nil {
			t.Fatalf("writeGalleryCache %s: %v", id, err)
		}
	}
}

func openCacheTabForRig(t *testing.T, rig *galleryRig) {
	t.Helper()
	openAboutTabForTest(rig.st)
	rig.st.frame()
}

func TestCacheTabListsDeletesKeepsInUseAndClears(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	cacheTestPhotos(t, dir, "10", "11", "12", "13")
	g := &onlineGallery{cacheDir: dir, list: func(int) ([]onlinePhoto, error) { return nil, nil }, fetch: func(string) ([]byte, error) { return nil, nil }}
	rig := newBackgroundRig(t, g, langEN, now, func(w *widget) {
		w.wallpapers[faceBackgroundFlip] = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:11"}
		w.wallpaper = w.wallpapers[faceBackgroundFlip]
	})
	openCacheTabForRig(t, rig)
	for _, label := range []string{"Online image cache", "4 cached online images", "1 in use, kept when clearing", "Images in use can't be removed.", "Clear Image Cache"} {
		scrollSettingsToTop(rig.st, label)
		if _, ok := rig.st.tt.Find(label); !ok {
			t.Errorf("cache tab missing %q", label)
		}
	}
	if hasLabel(rig.st.tt, "View Cache") || hasLabel(rig.st.tt, "Back") {
		t.Error("cache tab shows subpage navigation")
	}
	if _, ok := rig.st.tt.Find("Photo #10"); !ok {
		scrollSettingsToTop(rig.st, "Photo #10")
		if _, ok := rig.st.tt.Find("Photo #10"); !ok {
			t.Fatal("cached image 10 not shown")
		}
	}
	scrollSettingsToTop(rig.st, "In use")
	if _, ok := rig.st.tt.Find("In use"); !ok {
		t.Error("in-use badge missing for online:11")
	}
	if hasLabel(rig.st.tt, "Remove cached photo 11") {
		t.Error("in-use photo has delete button")
	}
	scrollSettingsToTop(rig.st, "Remove cached photo 10")
	rig.st.click("Remove cached photo 10")
	rig.st.frame()
	if _, err := os.Stat(galleryCachePath(dir, "10")); !os.IsNotExist(err) {
		t.Errorf("cached file 10 still exists after delete: %v", err)
	}
	scrollSettingsToTop(rig.st, "Removed cached photo #10.")
	if _, ok := rig.st.tt.Find("Removed cached photo #10."); !ok {
		t.Error("removed notice missing after delete")
	}
	if _, ok := rig.st.tt.Find("Photo #10"); ok {
		t.Error("deleted photo card still shown")
	}
	scrollSettingsToTop(rig.st, "3 cached online images")
	if _, ok := rig.st.tt.Find("3 cached online images"); !ok {
		t.Error("cache count not updated after delete")
	}
	if _, err := os.Stat(galleryCachePath(dir, "11")); err != nil {
		t.Errorf("in-use file 11 removed: %v", err)
	}
	scrollSettingsToTop(rig.st, "Clear Image Cache")
	rig.st.click("Clear Image Cache")
	rig.st.frame()
	if _, err := os.Stat(galleryCachePath(dir, "11")); err != nil {
		t.Errorf("in-use file 11 removed by clear: %v", err)
	}
	for _, id := range []string{"12", "13"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); !os.IsNotExist(err) {
			t.Errorf("non-in-use file %s still exists after clear: %v", id, err)
		}
	}
	scrollSettingsToTop(rig.st, "Cleared 2 cached images.")
	if _, ok := rig.st.tt.Find("Cleared 2 cached images."); !ok {
		t.Error("cleared notice not shown")
	}
	scrollSettingsToTop(rig.st, "1 cached online image")
	if _, ok := rig.st.tt.Find("1 cached online image"); !ok {
		t.Error("cache count not updated after clear")
	}
	if _, ok := rig.st.tt.Find("Photo #11"); !ok {
		t.Error("in-use cached photo 11 missing after clear")
	}
}

func TestCacheTabScrollStableAcrossDeleteAndEmptyStates(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	ids := []string{"21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31", "32"}
	cacheTestPhotos(t, dir, ids...)
	g := &onlineGallery{cacheDir: dir, list: func(int) ([]onlinePhoto, error) { return nil, nil }, fetch: func(string) ([]byte, error) { return nil, nil }}
	rig := newBackgroundRig(t, g, langEN, now, nil)
	openCacheTabForRig(t, rig)
	state := rig.st.s.scrollState(fmt.Sprintf("page-%d", settingsTabAbout))
	if state.MaxY < 120 {
		t.Fatalf("cache scroll MaxY = %.1f, want scrollable cache gallery", state.MaxY)
	}
	scrollSettingsBy(rig.st, 140)
	rig.st.frame()
	scrollY := state.Y
	if scrollY <= 0 {
		t.Fatalf("cache scroll Y = %.1f, want > 0", scrollY)
	}
	target := ""
	for _, id := range ids {
		r, ok := rig.st.tt.Find("Remove cached photo " + id)
		top, bottom := settingsViewport(rig.st)
		if ok && r.H > 0 && r.Y >= top && r.Y+r.H <= bottom {
			target = id
			break
		}
	}
	if target == "" {
		t.Fatal("no visible cache delete button after scroll")
	}
	rig.st.click("Remove cached photo " + target)
	rig.st.frame()
	if math.Abs(float64(state.Y-scrollY)) > 0.5 {
		t.Errorf("cache scroll Y moved from %.1f to %.1f after delete", scrollY, state.Y)
	}
	if _, err := os.Stat(galleryCachePath(dir, target)); !os.IsNotExist(err) {
		t.Errorf("deleted cache %s still exists", target)
	}

	emptyDir := t.TempDir()
	g2 := &onlineGallery{cacheDir: emptyDir}
	rig2 := newBackgroundRig(t, g2, langEN, now, nil)
	openCacheTabForRig(t, rig2)
	if _, ok := rig2.st.tt.Find("No cached online images."); !ok {
		t.Error("empty cache message missing")
	}
	if _, ok := rig2.st.tt.Find("Clear Image Cache"); !ok {
		t.Error("Clear Image Cache button missing when empty")
	}
	if hasLabel(rig2.st.tt, "Photo #10") {
		t.Error("empty cache shows photo cards")
	}

	singleDir := t.TempDir()
	cacheTestPhotos(t, singleDir, "41")
	g3 := &onlineGallery{cacheDir: singleDir}
	rig3 := newBackgroundRig(t, g3, langZH, now, nil)
	openCacheTabForRig(t, rig3)
	rig3.st.frame()
	for _, label := range []string{"在线图片缓存", "已缓存 1 张在线图片", "清除图片缓存", "图片 #41", "移除缓存的图片 41"} {
		scrollSettingsToTop(rig3.st, label)
		if _, ok := rig3.st.tt.Find(label); !ok {
			t.Errorf("Chinese cache tab missing %q", label)
		}
	}
	if hasLabel(rig3.st.tt, "查看缓存") || hasLabel(rig3.st.tt, "返回") {
		t.Error("Chinese cache tab shows subpage navigation")
	}
	scrollSettingsToTop(rig3.st, "移除缓存的图片 41")
	rig3.st.click("移除缓存的图片 41")
	rig3.st.frame()
	scrollSettingsToTop(rig3.st, "已移除缓存的图片 #41。")
	if _, ok := rig3.st.tt.Find("已移除缓存的图片 #41。"); !ok {
		t.Error("Chinese removed notice missing")
	}
	scrollSettingsToTop(rig3.st, "暂无在线图片缓存。")
	if _, ok := rig3.st.tt.Find("暂无在线图片缓存。"); !ok {
		t.Error("Chinese empty cache message missing after delete")
	}
}

func TestBackgroundCacheKeepsOnlineImagesAcrossFaces(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	cacheTestPhotos(t, dir, "51", "52", "53")
	g := &onlineGallery{cacheDir: dir}
	w := &widget{
		pinned:       defaultPinned,
		pinnedPlaces: defaultPinnedPlaces(),
		face:         faceFlip,
		lang:         langEN,
		systemLang:   langEN,
		gallery:      g,
		wallpapers: faceWallpapers{
			faceBackgroundFlip:   {Mode: wallpaperModeRotation, Pool: []string{"online:51", "builtin:beach"}, IntervalMinutes: 15},
			faceBackgroundScript: {Mode: wallpaperModeSingle, Spec: "online:52"},
		},
		wallpaper:       wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:51", "builtin:beach"}, IntervalMinutes: 15},
		backgroundCache: map[string]*ui.Bitmap{},
		now:             func(time.Time) time.Time { return now },
		saveLook:        func(prefs) {},
	}
	st := newSettingsTester(t, w, now)
	openAboutTabForTest(st)
	draft := st.s.w
	draft.clearGalleryCache()
	for _, id := range []string{"51", "52"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("in-use cache file %s removed: %v", id, err)
		}
	}
	if _, err := os.Stat(galleryCachePath(dir, "53")); !os.IsNotExist(err) {
		t.Errorf("unused cache file 53 still exists: %v", err)
	}
	if snap := g.snapshot(); snap.cacheNotice != 1 {
		t.Errorf("cache notice = %d, want 1", snap.cacheNotice)
	}
}

func TestBackgroundDraftOnlyAndLayoutMetrics(t *testing.T) {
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
	openBackgroundSection(st)
	st.settle()
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	bgCols, tileW, tileH := wallpaperGridSize(innerW, false)
	if bgCols < 2 {
		t.Fatalf("default background grid cols = %d, want at least 2", bgCols)
	}
	noneKit := scrollSubLabelFully(st, "No background")
	mountain := scrollSubLabelFully(st, "Mountain dusk")
	if math.Abs(float64(mountain.H-tileH)) > 0.5 {
		t.Errorf("background tile height = %.1f, want %.2f", mountain.H, tileH)
	}
	if math.Abs(float64(mountain.Y-noneKit.Y)) > 0.5 {
		t.Fatalf("background tiles not on one row: none=%+v mountain=%+v", noneKit, mountain)
	}
	if gap := mountain.X - (noneKit.X + noneKit.W); math.Abs(float64(gap-backgroundTileGap)) > 0.5 {
		t.Errorf("background tile gap = %.1f, want %d", gap, backgroundTileGap)
	}
	if math.Abs(float64(mountain.W-tileW)) > 0.5 {
		t.Errorf("background tile width = %.1f, want %.2f", mountain.W, tileW)
	}
	liveCols, liveW, liveH := wallpaperGridSize(innerW, true)
	if liveCols < 2 {
		t.Fatalf("default dynamic grid cols = %d, want at least 2", liveCols)
	}
	aurora := scrollSubLabelFully(st, "Aurora Flow")
	if math.Abs(float64(aurora.H-liveH)) > 0.5 {
		t.Errorf("dynamic tile height = %.1f, want %.2f", aurora.H, liveH)
	}
	stars := scrollSubLabelFully(st, "Night Drift")
	if gap := stars.X - (aurora.X + aurora.W); math.Abs(float64(gap-backgroundTileGap)) > 0.5 {
		t.Errorf("dynamic tile gap = %.1f, want %d", gap, backgroundTileGap)
	}
	if math.Abs(float64(aurora.W-liveW)) > 0.5 {
		t.Errorf("dynamic tile width = %.1f, want %.2f", aurora.W, liveW)
	}
}

func TestCacheTabEntryClearsStaleNotices(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	cacheTestPhotos(t, dir, "10", "11")
	g := &onlineGallery{cacheDir: dir}
	rig := newBackgroundRig(t, g, langEN, now, nil)
	g.mu.Lock()
	g.cacheRemoved = "99"
	g.cacheNotice = 2
	g.cacheNoticeOn = true
	g.mu.Unlock()
	openBackgroundSection(rig.st)
	if hasLabel(rig.st.tt, "Online image cache") {
		t.Error("Face Background tab still shows cache section")
	}
	rig.st.switchTab("About")
	rig.st.frame()
	if hasLabel(rig.st.tt, "Removed cached photo #99.") {
		t.Error("stale removed notice shown on entering About tab")
	}
	if hasLabel(rig.st.tt, "Cleared 2 cached images.") {
		t.Error("stale cleared notice shown on entering About tab")
	}
	if !hasLabel(rig.st.tt, "2 cached online images") {
		t.Error("About tab missing cached count")
	}
}
