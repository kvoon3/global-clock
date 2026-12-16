package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func tileHasWhiteBadge(img image.Image, r ui.Rect) bool {
	x0 := int(r.X + r.W - 30)
	y0 := int(r.Y + r.H - 30)
	x1 := int(r.X + r.W)
	y1 := int(r.Y + r.H)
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

func tileMaxChannel(img image.Image, r ui.Rect, inset int) uint8 {
	var m uint8
	x0 := int(r.X) + inset
	y0 := int(r.Y) + inset
	x1 := int(r.X+r.W) - inset
	y1 := int(r.Y+r.H) - inset
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := pixelAt(img, x, y)
			for _, v := range []uint8{c.R, c.G, c.B} {
				if v > m {
					m = v
				}
			}
		}
	}
	return m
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

func openBackgroundPage(st *settingsTester) {
	st.t.Helper()
	st.s.w.settingsTab = settingsTabFace
	st.s.w.refreshSettings()
	st.frame()
	st.tt.Advance(300 * time.Millisecond)
	st.frame()
}

func openBackgroundTab(t *testing.T, w *widget, now time.Time) *settingsTester {
	t.Helper()
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, st.s.w.lang.tr("settings_background"))
	return st
}

func TestBackgroundRotationSelectionVisuals(t *testing.T) {
	now := defaultSettingsNow()
	open := func(pool []string) *settingsTester {
		w := &widget{
			pinned:    defaultPinned,
			face:      faceFlip,
			lang:      langEN,
			now:       func(time.Time) time.Time { return now },
			wallpaper: wallpaperConfig{Mode: wallpaperModeRotation, Pool: pool, IntervalMinutes: 15},
		}
		return openBackgroundTab(t, w, now)
	}
	sel := open([]string{"builtin:beach"})
	beachR, ok := sel.tt.Find("Beach sunset")
	if !ok {
		t.Fatal("Beach sunset tile not found")
	}
	if frac := tileTopEdgeWhiteFraction(sel.tt.Image(), beachR); frac > 0.5 {
		t.Errorf("selected rotation preset top edge white fraction = %.2f, want no white outline", frac)
	}
	if !tileHasWhiteBadge(sel.tt.Image(), beachR) {
		t.Error("selected rotation preset has no corner check badge")
	}
	unsel := open([]string{"builtin:mountain-lake"})
	beachUnsel, _ := unsel.tt.Find("Beach sunset")
	if math.Abs(float64(beachUnsel.X-beachR.X)) > 1 || math.Abs(float64(beachUnsel.Y-beachR.Y)) > 1 {
		t.Fatalf("Beach tile moved between rotation states: %+v vs %+v", beachR, beachUnsel)
	}
	if selMax, unselMax := tileMaxChannel(sel.tt.Image(), beachR, 4), tileMaxChannel(unsel.tt.Image(), beachUnsel, 4); unselMax > 125 {
		t.Errorf("unselected rotation preset max channel = %d, want dimmed below 125 (selected %d)", unselMax, selMax)
	}
	if selAvg, unselAvg := tileAverageBrightness(sel.tt.Image(), beachR, 12), tileAverageBrightness(unsel.tt.Image(), beachUnsel, 12); selAvg < unselAvg*1.6 {
		t.Errorf("selected preset brightness = %.1f, unselected = %.1f, want selected clearly brighter", selAvg, unselAvg)
	}
	if tileHasWhiteBadge(unsel.tt.Image(), beachUnsel) {
		t.Error("unselected rotation preset shows a corner check badge")
	}

	auroraSel := open([]string{"live:aurora"})
	scrollSettingsToTop(auroraSel, "Dynamic")
	auroraR, ok := auroraSel.tt.Find("Aurora Flow")
	if !ok {
		t.Fatal("Aurora Flow tile not found")
	}
	if frac := tileTopEdgeWhiteFraction(auroraSel.tt.Image(), auroraR); frac > 0.5 {
		t.Errorf("selected rotation dynamic tile top edge white fraction = %.2f, want no white outline", frac)
	}
	if !tileHasWhiteBadge(auroraSel.tt.Image(), auroraR) {
		t.Error("selected rotation dynamic tile has no corner check badge")
	}
	dayR, ok := auroraSel.tt.Find("Day Cycle")
	if !ok {
		t.Fatal("Day Cycle tile not found")
	}
	if m := tileMaxChannel(auroraSel.tt.Image(), dayR, 4); m > 125 {
		t.Errorf("unselected rotation dynamic tile max channel = %d, want dimmed below 125", m)
	}
	if tileHasWhiteBadge(auroraSel.tt.Image(), dayR) {
		t.Error("unselected rotation dynamic tile shows a corner check badge")
	}
	auroraUnsel := open([]string{dayCycleSpec})
	scrollSettingsToTop(auroraUnsel, "Dynamic")
	auroraR2, _ := auroraUnsel.tt.Find("Aurora Flow")
	if selAvg, unselAvg := tileAverageBrightness(auroraSel.tt.Image(), auroraR, 12), tileAverageBrightness(auroraUnsel.tt.Image(), auroraR2, 12); selAvg < unselAvg*1.6 {
		t.Errorf("selected dynamic brightness = %.1f, unselected = %.1f, want selected clearly brighter", selAvg, unselAvg)
	}
	if r, ok := auroraSel.tt.Find("Aurora Flow"); ok {
		if h := r.H; math.Abs(float64(h-backgroundLiveTileH)) > 0.5 {
			t.Errorf("dynamic tile height = %.1f, want %d", h, backgroundLiveTileH)
		}
	}

	single := &widget{
		pinned: defaultPinned,
		face:   faceFlip,
		lang:   langEN,
		now:    func(time.Time) time.Time { return now },
	}
	st := openBackgroundTab(t, single, now)
	noneR, ok := st.tt.Find("No background")
	if !ok {
		t.Fatal("No background single tile not found")
	}
	if c := pixelAt(st.tt.Image(), int(math.Round(float64(noneR.X+noneR.W/2))), int(noneR.Y)+1); c.R < 230 || c.G < 230 || c.B < 230 || c.A < 230 {
		t.Errorf("selected single-mode No background edge pixel = %v, want white outline", c)
	}
	beachSingleR, ok := st.tt.Find("Beach sunset")
	if !ok {
		t.Fatal("Beach sunset single tile not found")
	}
	st.tt.ClickAt(beachSingleR.X+beachSingleR.W/2, beachSingleR.Y+beachSingleR.H/2)
	st.frame()
	if st.s.w.wallpaper.Spec != "builtin:beach" {
		t.Fatalf("clicking single-mode preset draft spec = %q, want builtin:beach", st.s.w.wallpaper.Spec)
	}
	if single.wallpaper.Spec == "builtin:beach" {
		t.Error("preset click modified the desktop widget before Save")
	}
	if frac := tileTopEdgeWhiteFraction(st.tt.Image(), beachSingleR); frac < 0.9 {
		t.Errorf("selected single-mode preset top edge white fraction = %.2f, want white outline", frac)
	}
	if c := pixelAt(st.tt.Image(), int(math.Round(float64(noneR.X+noneR.W/2))), int(noneR.Y)+1); c.R > 120 || c.G > 120 || c.B > 120 {
		t.Errorf("unselected single-mode No background edge pixel = %v, want no outline", c)
	}
}

func TestBackgroundRotationOnlineTileSelectionVisuals(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(3)
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 220, G: 180, B: 60, A: 255})
	g := &onlineGallery{
		list:     func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	rig.draft().wallpaper = wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:" + photos[0].ID, "builtin:beach"}, IntervalMinutes: 15}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 3 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	labels := make([]string, len(photos))
	for i, p := range photos {
		labels[i] = rig.w.lang.trf("settings_background_online_by_fmt", p.Author)
	}
	selR, ok := rig.st.tt.Find(labels[0])
	if !ok {
		t.Fatalf("online tile %q not found", labels[0])
	}
	if frac := tileTopEdgeWhiteFraction(rig.st.tt.Image(), selR); frac > 0.5 {
		t.Errorf("selected rotation online tile top edge white fraction = %.2f, want no white outline", frac)
	}
	if !tileHasWhiteBadge(rig.st.tt.Image(), selR) {
		t.Error("selected rotation online tile has no corner check badge")
	}
	unselR, ok := rig.st.tt.Find(labels[1])
	if !ok {
		t.Fatalf("online tile %q not found", labels[1])
	}
	if tileHasWhiteBadge(rig.st.tt.Image(), unselR) {
		t.Error("unselected rotation online tile shows a corner check badge")
	}
	selAvg := tileAverageBrightness(rig.st.tt.Image(), selR, 12)
	unselAvg := tileAverageBrightness(rig.st.tt.Image(), unselR, 12)
	if selAvg < unselAvg*2 {
		t.Errorf("selected rotation online brightness = %.1f, unselected = %.1f, want selected full and unselected dimmed", selAvg, unselAvg)
	}
	if unselMax := tileMaxChannel(rig.st.tt.Image(), unselR, 4); unselMax > 125 {
		t.Errorf("unselected rotation online tile max channel = %d, want dimmed below 125", unselMax)
	}
}

func TestOnlineTileLoadingSweepAndReveal(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(3)
	yellow := color.RGBA{R: 240, G: 200, B: 40, A: 255}
	thumb := testGalleryPNG(t, 20, 14, yellow)
	release := make(chan struct{})
	var once sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			once.Do(func() {})
			<-release
			return thumb, nil
		},
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	r, ok := rig.st.tt.Find(label)
	if !ok {
		t.Fatalf("online tile %q not found", label)
	}
	if !rig.st.tt.FramePending() {
		t.Error("loading tile did not request animation frames")
	}
	sampleLoading := func() [6]int {
		img := rig.st.tt.Image()
		var out [6]int
		pts := [][2]int{
			{int(r.X) + 16, int(r.Y) + 16},
			{int(r.X) + 16, int(r.Y) + int(r.H) - 16},
			{int(r.X) + int(r.W) - 16, int(r.Y) + 16},
			{int(r.X) + int(r.W) - 16, int(r.Y) + int(r.H) - 16},
			{int(r.X) + int(r.W/2), int(r.Y) + 12},
			{int(r.X) + int(r.W/2), int(r.Y) + int(r.H) - 12},
		}
		for i, pt := range pts {
			c := pixelAt(img, pt[0], pt[1])
			out[i] = (int(c.R) + int(c.G) + int(c.B)) / 3
			dr, db := int(c.R)-int(c.B), int(c.B)-int(c.R)
			if dr > 25 || db > 25 {
				t.Errorf("loading tile pixel %d = %v, want neutral loading state, not thumbnail colors", i, c)
			}
		}
		return out
	}
	first := sampleLoading()
	rig.st.tt.Advance(300 * time.Millisecond)
	rig.st.frame()
	second := sampleLoading()
	if first == second {
		t.Error("loading sweep did not change tile pixels over 300ms")
	}
	rig.st.tt.Advance(300 * time.Millisecond)
	rig.st.frame()
	third := sampleLoading()
	if first == third || second == third {
		t.Error("loading sweep animation stalled between frames")
	}
	if len(g.snapshot().thumbs) != 0 {
		t.Fatalf("thumbs loaded before fetch release: %d", len(g.snapshot().thumbs))
	}
	close(release)
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 3 })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	r, _ = rig.st.tt.Find(label)
	cx := int(r.X + r.W/2)
	topY := int(r.Y) + 14
	bottomY := int(r.Y+r.H) - 14
	startTop := pixelAt(rig.st.tt.Image(), cx, topY)
	startBottom := pixelAt(rig.st.tt.Image(), cx, bottomY)
	if int(startTop.R)+int(startTop.G)+int(startTop.B) > 350 || int(startBottom.R)+int(startBottom.G)+int(startBottom.B) > 350 {
		t.Errorf("reveal start pixels top=%v bottom=%v, want dim image before clearing", startTop, startBottom)
	}
	if !rig.st.tt.FramePending() {
		t.Error("reveal did not request animation frames")
	}
	rig.st.tt.Advance(300 * time.Millisecond)
	rig.st.frame()
	midTop := pixelAt(rig.st.tt.Image(), cx, topY)
	midBottom := pixelAt(rig.st.tt.Image(), cx, bottomY)
	if int(midBottom.R)+int(midBottom.G)+int(midBottom.B) <= int(midTop.R)+int(midTop.G)+int(midTop.B)+150 {
		t.Errorf("mid-reveal top=%v bottom=%v, want bottom cleared brighter than top", midTop, midBottom)
	}
	if !rig.st.tt.FramePending() {
		t.Error("mid-reveal stopped requesting animation frames")
	}
	rebuildTopBefore := pixelAt(rig.st.tt.Image(), cx, topY)
	rebuildBottomBefore := pixelAt(rig.st.tt.Image(), cx, bottomY)
	rig.st.frame()
	rebuildTopAfter := pixelAt(rig.st.tt.Image(), cx, topY)
	rebuildBottomAfter := pixelAt(rig.st.tt.Image(), cx, bottomY)
	if rebuildTopAfter != rebuildTopBefore || rebuildBottomAfter != rebuildBottomBefore {
		t.Errorf("rebuild restarted reveal: top %v -> %v, bottom %v -> %v", rebuildTopBefore, rebuildTopAfter, rebuildBottomBefore, rebuildBottomAfter)
	}
	rig.st.tt.Advance(400 * time.Millisecond)
	rig.st.frame()
	if rig.st.tt.FramePending() {
		t.Error("settled tile still requests animation frames")
	}
	finalTop := pixelAt(rig.st.tt.Image(), cx, topY)
	finalBottom := pixelAt(rig.st.tt.Image(), cx, bottomY)
	for _, c := range []color.RGBA{finalTop, finalBottom} {
		if c.R < 220 || c.G < 175 || c.B > 80 {
			t.Errorf("final revealed pixel = %v, want clear yellow thumbnail", c)
		}
	}
}

func pagedGalleryPhotos(page int) []onlinePhoto {
	base := (page - 1) * 100
	return []onlinePhoto{
		{ID: strconv.Itoa(base + 10), Author: "P" + strconv.Itoa(page) + " A"},
		{ID: strconv.Itoa(base + 11), Author: "P" + strconv.Itoa(page) + " B"},
	}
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

func loadGalleryPageForTest(t *testing.T, rig *galleryRig, g *onlineGallery, pump *testMainPump, page int) {
	t.Helper()
	pump.wait(t, "page loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == page
	})
	rig.st.frame()
	pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 2 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
}

func TestOnlineGalleryPaginationNextPrev(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			return pagedGalleryPhotos(page), nil
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	if !reflect.DeepEqual(rec.all(), []int{11}) {
		t.Fatalf("requested pages after open = %v, want [11]", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 11", "Previous", "Next", "Photo by P11 A", "Photo by P11 B"}, rig.st.width, rig.st.height)
	rig.st.click("Next")
	loadGalleryPageForTest(t, rig, g, rig.pump, 12)
	if !reflect.DeepEqual(rec.all(), []int{11, 12}) {
		t.Fatalf("requested pages after Next = %v, want [11 12]", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 12", "Previous", "Next", "Photo by P12 A", "Photo by P12 B"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Photo by P11 A"); ok {
		t.Error("page 11 tiles still shown on page 12")
	}
	rig.st.click("Previous")
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	if !reflect.DeepEqual(rec.all(), []int{11, 12, 11}) {
		t.Fatalf("requested pages after Previous = %v, want [11 12 11]", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 11", "Photo by P11 A"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Photo by P12 A"); ok {
		t.Error("page 12 tiles still shown after returning to page 11")
	}
	rig.st.click("Previous")
	loadGalleryPageForTest(t, rig, g, rig.pump, 10)
	if !reflect.DeepEqual(rec.all(), []int{11, 12, 11, 10}) {
		t.Fatalf("requested pages after second Previous = %v, want [11 12 11 10]", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 10", "Photo by P10 A"}, rig.st.width, rig.st.height)
}

func TestOnlineGalleryPrevDisabledOnPageOne(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	bmp, err := ui.DecodeBitmapScaled(solid, onlineThumbMaxSide)
	if err != nil {
		t.Fatal(err)
	}
	photos := pagedGalleryPhotos(1)
	g := &onlineGallery{
		state:    galleryLoaded,
		page:     1,
		photos:   photos,
		thumbs:   map[string]*ui.Bitmap{photos[0].ID: bmp, photos[1].ID: bmp},
		list:     func(page int) ([]onlinePhoto, error) { rec.record(page); return pagedGalleryPhotos(page), nil },
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 1", "Previous", "Next", "Photo by P1 A"}, rig.st.width, rig.st.height)
	prevR, _ := rig.st.tt.Find("Previous")
	rig.st.tt.ClickAt(prevR.X+prevR.W/2, prevR.Y+prevR.H/2)
	rig.st.frame()
	rig.pump.run()
	if got := rec.all(); len(got) != 0 || g.snapshot().page != 1 {
		t.Errorf("Previous at page 1 requested %v, page = %d, want no request", got, g.snapshot().page)
	}
	rig.st.click("Next")
	rig.pump.wait(t, "page 2 loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 2
	})
	if !reflect.DeepEqual(rec.all(), []int{2}) {
		t.Errorf("Next from page 1 requested %v, want [2]", rec.all())
	}
}

func TestOnlineGalleryEmptyNextPage(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			if page == 12 {
				return nil, nil
			}
			return pagedGalleryPhotos(page), nil
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	scrollSettingsToTop(rig.st, "Online gallery")
	rig.st.click("Next")
	rig.pump.wait(t, "empty next page handled", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.atEnd && snap.page == 11 && len(rec.all()) == 2
	})
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 11", "No more photos.", "Photo by P11 A", "Photo by P11 B"}, rig.st.width, rig.st.height)
	if snap := g.snapshot(); snap.state != galleryLoaded || len(snap.photos) != 2 || snap.page != 11 {
		t.Errorf("after empty next page: snapshot = %+v, want loaded page 11 with 2 photos", snap)
	}
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); ok {
		t.Error("empty next page showed an error")
	}
	nextR, _ := rig.st.tt.Find("Next")
	rig.st.tt.ClickAt(nextR.X+nextR.W/2, nextR.Y+nextR.H/2)
	rig.st.frame()
	rig.pump.run()
	if !reflect.DeepEqual(rec.all(), []int{11, 12}) {
		t.Errorf("clicking disabled Next at end requested %v, want no new request", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	rig.st.click("Previous")
	loadGalleryPageForTest(t, rig, g, rig.pump, 10)
	scrollSettingsToTop(rig.st, "Online gallery")
	if _, ok := rig.st.tt.Find("No more photos."); ok {
		t.Error("end-of-gallery message still shown after moving to previous page")
	}
	rig.st.click("Next")
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	if !reflect.DeepEqual(rec.all(), []int{11, 12, 10, 11}) {
		t.Errorf("requested pages = %v, want [11 12 10 11]", rec.all())
	}
}

func TestOnlineGalleryNextPageErrorAndRetry(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	var mu sync.Mutex
	page12Calls := 0
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			if page == 12 {
				mu.Lock()
				page12Calls++
				n := page12Calls
				mu.Unlock()
				if n == 1 {
					return nil, errors.New("offline")
				}
			}
			return pagedGalleryPhotos(page), nil
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	scrollSettingsToTop(rig.st, "Online gallery")
	rig.st.click("Next")
	rig.pump.wait(t, "page 12 failure", func() bool {
		snap := g.snapshot()
		return snap.state == galleryFailed && snap.page == 12 && len(rec.all()) == 2
	})
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 12", "Couldn't load the online gallery.", "Retry"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Photo by P11 A"); ok {
		t.Error("failed page load still shows old tiles")
	}
	rig.st.click("Retry")
	loadGalleryPageForTest(t, rig, g, rig.pump, 12)
	if !reflect.DeepEqual(rec.all(), []int{11, 12, 12}) {
		t.Errorf("requested pages after retry = %v, want [11 12 12]", rec.all())
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 12", "Photo by P12 A", "Photo by P12 B"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); ok {
		t.Error("gallery error still shown after retry succeeded")
	}
}

func TestOnlineGalleryStalePageResultIgnored(t *testing.T) {
	g := &onlineGallery{
		list:  func(page int) ([]onlinePhoto, error) { return nil, nil },
		fetch: func(string) ([]byte, error) { return nil, nil },
	}
	epoch, page, ok := g.beginCatalog(false)
	if !ok || page != 11 {
		t.Fatalf("initial beginCatalog = (%d, %d, %v), want page 11", epoch, page, ok)
	}
	photos11 := pagedGalleryPhotos(11)
	if !g.finishCatalog(epoch, photos11, nil) {
		t.Fatal("initial catalog was not accepted")
	}
	nextEpoch, nextPage, ok := g.beginStepPage(1)
	if !ok || nextPage != 12 {
		t.Fatalf("beginStepPage(1) = (%d, %d, %v), want page 12", nextEpoch, nextPage, ok)
	}
	if _, _, ok := g.beginStepPage(1); ok {
		t.Error("beginStepPage started a page load while one is in flight")
	}
	if g.finishCatalog(epoch, pagedGalleryPhotos(11), nil) {
		t.Error("stale page result was accepted")
	}
	if snap := g.snapshot(); snap.state != galleryLoading || snap.page != 12 || len(snap.photos) != 2 || snap.photos[0].Author != "P11 A" {
		t.Errorf("after stale page result: snapshot = %+v, want loading page 12 keeping old photos", snap)
	}
	photos12 := pagedGalleryPhotos(12)
	if !g.finishCatalog(nextEpoch, photos12, nil) {
		t.Fatal("current page result was ignored")
	}
	if snap := g.snapshot(); snap.state != galleryLoaded || snap.page != 12 || len(snap.photos) != 2 || snap.photos[0].Author != "P12 A" {
		t.Errorf("after page load: snapshot = %+v, want loaded page 12", snap)
	}
}

func TestOnlineGalleryChinesePagination(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	photosZH := func(page int) []onlinePhoto {
		base := (page - 1) * 100
		return []onlinePhoto{
			{ID: strconv.Itoa(base + 10), Author: "页" + strconv.Itoa(page) + "甲"},
			{ID: strconv.Itoa(base + 11), Author: "页" + strconv.Itoa(page) + "乙"},
		}
	}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			if page == 12 {
				return nil, nil
			}
			return photosZH(page), nil
		},
		fetch:    func(url string) ([]byte, error) { return solid, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langZH, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 2 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"第 11 页", "上一页", "下一页", "摄影：页11甲", "摄影：页11乙"}, rig.st.width, rig.st.height)
	rig.st.click("下一页")
	rig.pump.wait(t, "empty next page", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.atEnd && snap.page == 11 && len(rec.all()) == 2
	})
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"第 11 页", "没有更多图片。", "摄影：页11甲"}, rig.st.width, rig.st.height)
	nextR, _ := rig.st.tt.Find("下一页")
	rig.st.tt.ClickAt(nextR.X+nextR.W/2, nextR.Y+nextR.H/2)
	rig.st.frame()
	rig.pump.run()
	if !reflect.DeepEqual(rec.all(), []int{11, 12}) {
		t.Errorf("Chinese disabled 下一页 requested %v, want no new request", rec.all())
	}
	scrollSettingsToTop(rig.st, "在线图库")
	rig.st.click("上一页")
	rig.pump.wait(t, "previous page loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 10
	})
	if !reflect.DeepEqual(rec.all(), []int{11, 12, 10}) {
		t.Errorf("Chinese 上一页 requested %v, want [11 12 10]", rec.all())
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"第 10 页", "摄影：页10甲"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("没有更多图片。"); ok {
		t.Error("Chinese empty message still shown after 上一页")
	}
}

func TestOnlineCacheListingAndClearing(t *testing.T) {
	dir := t.TempDir()
	green := testGalleryPNG(t, 8, 8, color.RGBA{R: 20, G: 200, B: 90, A: 255})
	for _, id := range []string{"10", "11"} {
		if err := writeGalleryCache(dir, id, green); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"notes.txt", "abc.img", "12.img.bak", ".gallery-123.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "20.img"), 0o755); err != nil {
		t.Fatal(err)
	}
	g := &onlineGallery{cacheDir: dir}
	if ids := g.cachedOnlineIDs(); !reflect.DeepEqual(ids, []string{"10", "11"}) {
		t.Errorf("cachedOnlineIDs = %v, want [10 11]", ids)
	}
	if got := g.cachedOnlineCount(); got != 2 {
		t.Errorf("cachedOnlineCount = %d, want 2", got)
	}
	removed, err := g.clearOnlineCache(map[string]bool{"10": true})
	if err != nil || removed != 1 {
		t.Errorf("clearOnlineCache keep 10 = (%d, %v), want (1, nil)", removed, err)
	}
	if g.cachedOnlineCount() != 1 {
		t.Errorf("cachedOnlineCount after clear = %d, want 1", g.cachedOnlineCount())
	}
	if _, err := os.Stat(galleryCachePath(dir, "10")); err != nil {
		t.Errorf("kept cache file removed: %v", err)
	}
	if _, err := os.Stat(galleryCachePath(dir, "11")); !os.IsNotExist(err) {
		t.Errorf("cleared cache file still exists: %v", err)
	}
	for _, name := range []string{"notes.txt", "abc.img", "12.img.bak", ".gallery-123.tmp"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("unrelated file %q removed: %v", name, err)
		}
	}
	if st, err := os.Stat(filepath.Join(dir, "20.img")); err != nil || !st.IsDir() {
		t.Errorf("numeric directory touched: %v", err)
	}
	if snap := g.snapshot(); snap.cacheNotice != 1 {
		t.Errorf("cache notice = %d, want 1", snap.cacheNotice)
	}
	removed, err = g.clearOnlineCache(nil)
	if err != nil || removed != 1 || g.cachedOnlineCount() != 0 {
		t.Errorf("clear remaining = (%d, %v) count %d, want (1, nil) count 0", removed, err, g.cachedOnlineCount())
	}
	removed, err = g.clearOnlineCache(nil)
	if err != nil || removed != 0 {
		t.Errorf("clear empty = (%d, %v), want (0, nil)", removed, err)
	}
	var nilG *onlineGallery
	if nilG.cachedOnlineCount() != 0 || nilG.cachedOnlineIDs() != nil {
		t.Error("nil gallery cache queries should be empty")
	}
	if removed, err := nilG.clearOnlineCache(nil); removed != 0 || err != nil {
		t.Errorf("nil gallery clear = (%d, %v), want (0, nil)", removed, err)
	}
	empty := &onlineGallery{}
	if empty.cachedOnlineCount() != 0 {
		t.Error("gallery without cache dir reported cached images")
	}
	if removed, err := empty.clearOnlineCache(nil); removed != 0 || err != nil {
		t.Errorf("gallery without cache dir clear = (%d, %v), want (0, nil)", removed, err)
	}
	missing := &onlineGallery{cacheDir: filepath.Join(dir, "missing")}
	if missing.cachedOnlineCount() != 0 {
		t.Error("missing cache dir reported cached images")
	}
	if removed, err := missing.clearOnlineCache(nil); removed != 0 || err != nil {
		t.Errorf("missing cache dir clear = (%d, %v), want (0, nil)", removed, err)
	}
}

func TestBackgroundCacheSectionSingleMode(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	for _, id := range []string{"10", "11", "12"} {
		if err := writeGalleryCache(dir, id, full); err != nil {
			t.Fatal(err)
		}
	}
	unrelated := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(unrelated, []byte("stay"), 0o644); err != nil {
		t.Fatal(err)
	}
	photos := galleryPhotos(3)
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			if page == 12 {
				return pagedGalleryPhotos(12), nil
			}
			return photos, nil
		},
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	d := rig.draft()
	d.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:11"}
	bmp, err := ui.DecodeBitmapScaled(thumb, onlineThumbMaxSide)
	if err != nil {
		t.Fatal(err)
	}
	d.backgroundCache = map[string]*ui.Bitmap{"online:10": bmp, "online:11": bmp, "builtin:beach": bmp}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online image cache", "3 cached online images", "1 in use, kept when clearing", "Clear Image Cache", "View Cache",
	}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("No cached online images."); ok {
		t.Error("non-empty cache showed the empty label")
	}
	rig.st.click("Clear Image Cache")
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online image cache", "1 cached online image", "1 in use, kept when clearing", "Cleared 2 cached images.", "Clear Image Cache", "View Cache",
	}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("3 cached online images"); ok {
		t.Error("cache count did not update after clearing")
	}
	if _, err := os.Stat(galleryCachePath(dir, "11")); err != nil {
		t.Errorf("active online cache file 11 removed: %v", err)
	}
	for _, id := range []string{"10", "12"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); !os.IsNotExist(err) {
			t.Errorf("inactive cache file %s still exists: %v", id, err)
		}
	}
	if data, err := os.ReadFile(unrelated); err != nil || string(data) != "stay" {
		t.Errorf("unrelated cache-dir file changed: %q, %v", data, err)
	}
	if _, ok := d.backgroundCache["online:10"]; ok {
		t.Error("removed online image stayed in backgroundCache")
	}
	if _, ok := d.backgroundCache["online:11"]; !ok {
		t.Error("in-use online image dropped from backgroundCache")
	}
	if _, ok := d.backgroundCache["builtin:beach"]; !ok {
		t.Error("non-online backgroundCache entry removed")
	}
	if snap := g.snapshot(); snap.cacheNotice != 2 {
		t.Errorf("cache notice = %d, want 2", snap.cacheNotice)
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	rig.st.click("Next")
	rig.pump.wait(t, "page 12 loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 12
	})
	if snap := g.snapshot(); snap.cacheNotice != -1 {
		t.Errorf("cache notice after page change = %d, want cleared", snap.cacheNotice)
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	if _, ok := rig.st.tt.Find("Cleared 2 cached images."); ok {
		t.Error("cleared notice still shown after page change")
	}
}

func TestBackgroundCacheKeepsRotationPoolOnlineImages(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	for _, id := range []string{"10", "11", "12"} {
		if err := writeGalleryCache(dir, id, full); err != nil {
			t.Fatal(err)
		}
	}
	photos := galleryPhotos(3)
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	rig.draft().wallpaper = wallpaperConfig{
		Mode:            wallpaperModeRotation,
		Pool:            []string{"online:10", "online:11", "builtin:beach"},
		IntervalMinutes: 15,
	}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"3 cached online images", "2 in use, kept when clearing"}, rig.st.width, rig.st.height)
	rig.st.click("Clear Image Cache")
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"2 cached online images", "2 in use, kept when clearing", "Cleared 1 cached image."}, rig.st.width, rig.st.height)
	for _, id := range []string{"10", "11"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("rotation pool online cache file %s removed: %v", id, err)
		}
	}
	if _, err := os.Stat(galleryCachePath(dir, "12")); !os.IsNotExist(err) {
		t.Errorf("unused cache file 12 still exists: %v", err)
	}
}

func TestBackgroundCacheEmptyAndErrorState(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	probe := &galleryProbe{}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			return nil, errors.New("offline")
		},
		fetch:    func(url string) ([]byte, error) { return nil, errors.New("offline") },
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog failure", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Online image cache", "No cached online images.", "Clear Image Cache"}, rig.st.width, rig.st.height)
	btnR, _ := rig.st.tt.Find("Clear Image Cache")
	rig.st.tt.ClickAt(btnR.X+btnR.W/2, btnR.Y+btnR.H/2)
	rig.st.frame()
	rig.pump.run()
	if _, ok := rig.st.tt.Find("Cleared 0 cached images."); ok {
		t.Error("disabled Clear Image Cache button ran an action")
	}
	if snap := g.snapshot(); snap.cacheNotice != -1 {
		t.Errorf("disabled clear set cache notice %d", snap.cacheNotice)
	}
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	if err := writeGalleryCache(dir, "10", full); err != nil {
		t.Fatal(err)
	}
	rig.draft().refreshSettings()
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"1 cached online image", "Clear Image Cache"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("No cached online images."); ok {
		t.Error("cache with one file showed the empty label")
	}
	rig.st.click("Clear Image Cache")
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"No cached online images.", "Cleared 1 cached image."}, rig.st.width, rig.st.height)
	if g.cachedOnlineCount() != 0 {
		t.Errorf("cached count after clearing = %d, want 0", g.cachedOnlineCount())
	}
}

func TestBackgroundCacheChineseAndNilGallery(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	for _, id := range []string{"10", "11"} {
		if err := writeGalleryCache(dir, id, full); err != nil {
			t.Fatal(err)
		}
	}
	photos := galleryPhotos(2)
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langZH, now)
	rig.draft().wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图片缓存")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"在线图片缓存", "已缓存 2 张在线图片", "1 张正在使用，清理时保留", "清除图片缓存", "查看缓存"}, rig.st.width, rig.st.height)
	rig.st.click("清除图片缓存")
	scrollSettingsToTop(rig.st, "在线图片缓存")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"已缓存 1 张在线图片", "1 张正在使用，清理时保留", "已清理 1 张缓存图片。"}, rig.st.width, rig.st.height)
	if _, err := os.Stat(galleryCachePath(dir, "10")); err != nil {
		t.Errorf("Chinese in-use online cache file removed: %v", err)
	}
	nilW := &widget{pinned: defaultPinned, face: faceFlip, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := newSettingsTester(t, nilW, now)
	openBackgroundPage(st)
	for _, label := range []string{"Online image cache", "No cached online images.", "Clear Image Cache", "View Cache"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("nil gallery background panel shows %q", label)
		}
	}
	if got := nilW.inUseOnlineIDs(); len(got) != 0 {
		t.Errorf("nil widget inUseOnlineIDs = %v, want empty", got)
	}
}

func TestOnlineGalleryDownloadSurvivesPageSwitch(t *testing.T) {
	now := defaultSettingsNow()
	rec := &pageRecorder{}
	solid := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	green := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	fullStarted := make(chan struct{})
	releaseFull := make(chan struct{})
	var once sync.Once
	dir := t.TempDir()
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			return pagedGalleryPhotos(page), nil
		},
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return solid, nil
			}
			once.Do(func() { close(fullStarted) })
			<-releaseFull
			return green, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	loadGalleryPageForTest(t, rig, g, rig.pump, 11)
	scrollSettingsToTop(rig.st, "Online gallery")
	label := rig.w.lang.trf("settings_background_online_by_fmt", pagedGalleryPhotos(11)[0].Author)
	rig.st.click(label)
	waitGallerySignal(t, fullStarted, "full image download")
	if snap := g.snapshot(); snap.downloading != pagedGalleryPhotos(11)[0].ID {
		t.Fatalf("downloading = %q, want %s", snap.downloading, pagedGalleryPhotos(11)[0].ID)
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	rig.st.click("Next")
	loadGalleryPageForTest(t, rig, g, rig.pump, 12)
	if !reflect.DeepEqual(rec.all(), []int{11, 12}) {
		t.Fatalf("requested pages = %v, want [11 12]", rec.all())
	}
	close(releaseFull)
	spec := "online:" + pagedGalleryPhotos(11)[0].ID
	d := rig.draft()
	rig.pump.wait(t, "download applied after page switch", func() bool { return d.wallpaper.Spec == spec })
	if d.background == nil || d.backgroundErr || d.backgroundSpec != spec {
		t.Errorf("after page-switch download: background=%v spec=%q err=%v", d.background != nil, d.backgroundSpec, d.backgroundErr)
	}
	if rig.w.wallpaper.Spec == spec {
		t.Error("page-switch download modified the desktop widget before Save")
	}
	if snap := g.snapshot(); snap.downloading != "" || snap.downloadErr {
		t.Errorf("snapshot after download = %+v, want idle", snap)
	}
	if _, err := os.Stat(galleryCachePath(dir, pagedGalleryPhotos(11)[0].ID)); err != nil {
		t.Errorf("downloaded photo was not cached: %v", err)
	}
}

func TestCacheClearKeepsDownloadingOnlineImage(t *testing.T) {
	dir := t.TempDir()
	full := testGalleryPNG(t, 8, 8, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	for _, id := range []string{"10", "11", "12"} {
		if err := writeGalleryCache(dir, id, full); err != nil {
			t.Fatal(err)
		}
	}
	g := &onlineGallery{
		cacheDir: dir,
		fetch:    func(url string) ([]byte, error) { return nil, errors.New("offline") },
	}
	seq, _, ok := g.beginDownload("11")
	if !ok {
		t.Fatal("beginDownload failed")
	}
	w := &widget{face: faceFlip, wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}, gallery: g}
	keep := w.inUseOnlineIDs()
	if !keep["10"] || !keep["11"] || keep["12"] {
		t.Fatalf("inUseOnlineIDs = %v, want 10 (active) and 11 (downloading) kept", keep)
	}
	removed, err := g.clearOnlineCache(keep)
	if err != nil || removed != 1 {
		t.Fatalf("clearOnlineCache = (%d, %v), want (1, nil)", removed, err)
	}
	for _, id := range []string{"10", "11"} {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("kept cache file %s removed: %v", id, err)
		}
	}
	if _, err := os.Stat(galleryCachePath(dir, "12")); !os.IsNotExist(err) {
		t.Errorf("unused cache file 12 still exists: %v", err)
	}
	g.finishDownload(seq, nil)
}

func TestBackgroundDraftPreviewSaveAndPrevious(t *testing.T) {
	now := defaultSettingsNow()
	saved := []prefs{}
	w := &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     langEN,
		now:      func(time.Time) time.Time { return now },
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() {},
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "Background")
	st.click("Beach sunset")
	d := st.s.w
	if d.wallpaper.Spec != "builtin:beach" || d.background == nil {
		t.Fatalf("after Beach preview draft spec = %q", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec != "" || w.background != nil {
		t.Fatalf("desktop widget changed before Save: spec=%q background=%v", w.wallpaper.Spec, w.background != nil)
	}
	if len(saved) != 0 {
		t.Fatalf("clicking inside settings saved immediately: %+v", saved)
	}
	if _, ok := st.tt.Find("Previewing unsaved changes"); !ok {
		t.Error("unsaved preview indicator not shown")
	}
	st.click("Save")
	if len(saved) != 1 || saved[0].Wallpapers[faceBackgroundFlip].Spec != "builtin:beach" {
		t.Fatalf("saved after Save = %+v, want builtin:beach", saved)
	}
	if w.wallpaper.Spec != "builtin:beach" || w.background == nil {
		t.Fatalf("after Save desktop spec = %q background=%v, want committed builtin:beach", w.wallpaper.Spec, w.background != nil)
	}
	scrollSettingsToTop(st, "Background")
	st.click("Starry peak")
	if d.wallpaper.Spec != "builtin:night-peak" {
		t.Fatalf("after Starry preview draft spec = %q", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec != "builtin:beach" {
		t.Fatalf("desktop widget changed on Starry preview: spec = %q, want builtin:beach", w.wallpaper.Spec)
	}
	st.click("Previous settings")
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("Previous settings changed saved desktop spec %q, want builtin:beach", w.wallpaper.Spec)
	}
	if len(saved) != 1 {
		t.Errorf("Previous settings persisted changes: %+v", saved)
	}
}

func TestBackgroundLooseLayoutMetrics(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceFlip, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := openBackgroundTab(t, w, now)
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	tileW := (innerW - 2*backgroundTileGap) / 3
	for _, label := range []string{"No background", "Mountain dusk", "Beach sunset", "Forest light"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("tile %q not found", label)
		}
		if math.Abs(float64(r.H-backgroundTileH)) > 0.5 || math.Abs(float64(r.W-tileW)) > 0.5 {
			t.Errorf("tile %q size = %.1fx%.1f, want %.1fx%d", label, r.W, r.H, tileW, backgroundTileH)
		}
	}
	noneR, _ := st.tt.Find("No background")
	mountainR, _ := st.tt.Find("Mountain dusk")
	beachR, _ := st.tt.Find("Beach sunset")
	if gap := mountainR.X - (noneR.X + noneR.W); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("static tile horizontal gap = %.1f, want %d", gap, backgroundTileGap)
	}
	if gap := beachR.X - (mountainR.X + mountainR.W); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("static tile second horizontal gap = %.1f, want %d", gap, backgroundTileGap)
	}
	forestR, _ := st.tt.Find("Forest light")
	if gap := forestR.Y - (noneR.Y + noneR.H); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("static tile vertical gap = %.1f, want %d", gap, backgroundTileGap)
	}
	scrollSettingsToTop(st, "Lone streetlight")
	if r, ok := st.tt.Find("Lone streetlight"); !ok {
		t.Fatal("tile Lone streetlight not found")
	} else if math.Abs(float64(r.H-backgroundTileH)) > 0.5 || math.Abs(float64(r.W-tileW)) > 0.5 {
		t.Errorf("tile Lone streetlight size = %.1fx%.1f, want %.1fx%d", r.W, r.H, tileW, backgroundTileH)
	}
	scrollSettingsToTop(st, "Dynamic")
	liveW := (innerW - float32(backgroundTileGap)) / 2
	for _, label := range []string{"Aurora Flow", "Night Drift", "Water Light", "Day Cycle"} {
		r, ok := st.tt.Find(label)
		if !ok {
			t.Fatalf("dynamic tile %q not found", label)
		}
		if math.Abs(float64(r.H-backgroundLiveTileH)) > 0.5 || math.Abs(float64(r.W-liveW)) > 0.5 {
			t.Errorf("dynamic tile %q size = %.1fx%.1f, want %.1fx%d", label, r.W, r.H, liveW, backgroundLiveTileH)
		}
	}
	auroraR, _ := st.tt.Find("Aurora Flow")
	starsR, _ := st.tt.Find("Night Drift")
	if gap := starsR.X - (auroraR.X + auroraR.W); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("dynamic tile horizontal gap = %.1f, want %d", gap, backgroundTileGap)
	}
	waterR, _ := st.tt.Find("Water Light")
	if gap := waterR.Y - (auroraR.Y + auroraR.H); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("dynamic tile vertical gap = %.1f, want %d", gap, backgroundTileGap)
	}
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

func skeletonPixelIsPlaceholder(c color.RGBA) bool {
	hi := max(c.R, max(c.G, c.B))
	lo := min(c.R, min(c.G, c.B))
	return c.A >= 240 && hi-lo <= 8 && c.R >= 24
}

func TestOnlineGalleryPaginationLayoutHeightAndScrollAnchor(t *testing.T) {
	now := defaultSettingsNow()
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	started11, release11 := make(chan struct{}), make(chan struct{})
	started12, release12 := make(chan struct{}), make(chan struct{})
	started13, release13 := make(chan struct{}), make(chan struct{})
	var page13Calls sync.Mutex
	page13Count := 0
	rec := &pageRecorder{}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			rec.record(page)
			switch page {
			case 11:
				close(started11)
				<-release11
				return galleryPagePhotos(11, 12), nil
			case 12:
				close(started12)
				<-release12
				return galleryPagePhotos(12, 9), nil
			case 13:
				page13Calls.Lock()
				n := page13Count
				page13Count++
				page13Calls.Unlock()
				if n == 0 {
					close(started13)
					<-release13
					return nil, errors.New("offline")
				}
				return nil, nil
			}
			return nil, nil
		},
		fetch:    func(url string) ([]byte, error) { return thumb, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	waitGallerySignal(t, started11, "page 11 list fetch")
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	state := rig.st.s.scrollState("page-2")
	scrollY := state.Y
	if scrollY <= 0 {
		t.Fatalf("Face page scroll Y = %.1f after scrolling to Online gallery, want > 0", scrollY)
	}
	if !rig.st.tt.FramePending() {
		t.Error("loading skeleton did not request animation frames")
	}
	nextR, ok := rig.st.tt.Find("Next")
	if !ok {
		t.Fatal("Next label not found while loading")
	}
	pagerY := nextR.Y
	creditR, ok := rig.st.tt.Find("Photos from Picsum")
	if !ok {
		t.Fatal("Photos from Picsum label not found while loading")
	}
	creditY := creditR.Y
	prevR, _ := rig.st.tt.Find("Previous")
	pageR, ok := rig.st.tt.Find("Page 11")
	if !ok {
		t.Fatal("Page 11 label not found while loading")
	}
	if _, ok := rig.st.tt.Find("‹ Previous"); !ok {
		t.Error("Previous button missing its chevron label")
	}
	if _, ok := rig.st.tt.Find("Next ›"); !ok {
		t.Error("Next button missing its chevron label")
	}
	if math.Abs(float64((prevR.X+nextR.X+nextR.W)/2-(pageR.X+pageR.W/2))) > 1.5 {
		t.Errorf("page indicator center %.1f not centered between pager buttons (%.1f)", pageR.X+pageR.W/2, (prevR.X+nextR.X+nextR.W)/2)
	}
	if !(nextR.Y < creditY) {
		t.Errorf("pager Y %.1f not above source credit Y %.1f", nextR.Y, creditY)
	}
	gridTop := pagerY - float32(settingsSectionGap) - float32(backgroundOnlineGridH)
	innerLeft := float32(settingsPad + settingsSidebarW + settingsBodyGap + settingsSectionPadH)
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	tileW := (innerW - 2*backgroundTileGap) / 3
	img := rig.st.tt.Image()
	for row := 0; row < backgroundOnlineGridRows; row++ {
		for col := 0; col < backgroundOnlineGridCols; col++ {
			x := int(innerLeft + float32(col)*(tileW+backgroundTileGap) + tileW/2)
			y := int(gridTop + float32(row)*(backgroundTileH+backgroundTileGap) + backgroundTileH/2)
			c := pixelAt(img, x, y)
			if !skeletonPixelIsPlaceholder(c) {
				t.Errorf("loading skeleton row %d col %d pixel at (%d,%d) = %v, want neutral placeholder", row, col, x, y, c)
			}
		}
	}
	if c := pixelAt(img, int(innerLeft+tileW+backgroundTileGap/2), int(gridTop+backgroundTileH/2)); c.R > 20 || c.G > 20 || c.B > 20 {
		t.Errorf("gap between skeleton columns pixel = %v, want plain section background", c)
	}
	if c := pixelAt(img, int(innerLeft+tileW/2), int(gridTop+backgroundTileH+backgroundTileGap/2)); c.R > 20 || c.G > 20 || c.B > 20 {
		t.Errorf("gap between skeleton rows pixel = %v, want plain section background", c)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Loading gallery…", "Page 11", "Previous", "Next", "Photos from Picsum"}, rig.st.width, rig.st.height)
	checkAnchored := func(stage string) {
		t.Helper()
		if math.Abs(float64(state.Y-scrollY)) > 0.5 {
			t.Errorf("%s: Face scroll Y = %.1f, want %.1f", stage, state.Y, scrollY)
		}
		r, ok := rig.st.tt.Find("Next")
		if !ok {
			t.Fatalf("%s: Next label not found", stage)
		}
		if math.Abs(float64(r.Y-pagerY)) > 0.5 {
			t.Errorf("%s: pager Y = %.1f, want %.1f", stage, r.Y, pagerY)
		}
		c, ok := rig.st.tt.Find("Photos from Picsum")
		if !ok {
			t.Fatalf("%s: source credit not found", stage)
		}
		if math.Abs(float64(c.Y-creditY)) > 0.5 {
			t.Errorf("%s: source credit Y = %.1f, want %.1f", stage, c.Y, creditY)
		}
	}
	release11 <- struct{}{}
	rig.pump.wait(t, "page 11 loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 11
	})
	rig.st.frame()
	rig.pump.wait(t, "page 11 thumbs", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	checkAnchored("page 11 loaded")
	lastTile, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 12"))
	if !ok {
		t.Fatal("page 11 last tile label not found")
	}
	nextR, _ = rig.st.tt.Find("Next")
	if nextR.Y <= lastTile.Y+lastTile.H {
		t.Errorf("pager Y %.1f not below last tile bottom %.1f", nextR.Y, lastTile.Y+lastTile.H)
	}
	tileTop := lastTile.Y - float32(3*(backgroundTileH+backgroundTileGap))
	rig.st.click("Next")
	waitGallerySignal(t, started12, "page 12 list fetch")
	rig.st.frame()
	checkAnchored("page 12 loading")
	if _, ok := rig.st.tt.Find("Page 12"); !ok {
		t.Error("Page 12 label not shown while loading next page")
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P11 1")); ok {
		t.Error("page 11 tile still shown while page 12 loading")
	}
	for _, label := range []string{"Previous", "Next"} {
		r, ok := rig.st.tt.Find(label)
		if !ok {
			t.Fatalf("%s label missing while loading", label)
		}
		rig.st.tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	rig.st.frame()
	rig.pump.run()
	if snap := g.snapshot(); snap.state != galleryLoading || snap.page != 12 {
		t.Errorf("clicking disabled pager while loading changed snapshot: %+v", snap)
	}
	if got := rec.all(); !reflect.DeepEqual(got, []int{11, 12}) {
		t.Errorf("requested pages after disabled clicks = %v, want [11 12]", got)
	}
	release12 <- struct{}{}
	rig.pump.wait(t, "page 12 loaded", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.page == 12
	})
	rig.st.frame()
	checkAnchored("page 12 loaded")
	first12, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 1"))
	if !ok {
		t.Fatal("page 12 first tile label not found")
	}
	if math.Abs(float64(first12.Y-tileTop)) > 0.5 {
		t.Errorf("page 12 first tile Y = %.1f, want %.1f unchanged from page 11", first12.Y, tileTop)
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 9")); !ok {
		t.Error("page 12 short-page last tile missing")
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 10")); ok {
		t.Error("page 12 rendered a tenth tile")
	}
	rig.st.click("Next")
	waitGallerySignal(t, started13, "page 13 list fetch")
	rig.st.frame()
	checkAnchored("page 13 loading")
	release13 <- struct{}{}
	rig.pump.wait(t, "page 13 failed", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	checkAnchored("page 13 failed")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 13", "Couldn't load the online gallery.", "Retry"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 1")); ok {
		t.Error("failed page 13 still shows page 12 tiles")
	}
	rig.st.click("Retry")
	rig.pump.wait(t, "empty page 13 handled", func() bool {
		snap := g.snapshot()
		return snap.state == galleryLoaded && snap.atEnd && snap.page == 12 && len(snap.photos) == 9
	})
	rig.st.frame()
	checkAnchored("empty next page")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Page 12", "No more photos.", "Photos from Picsum"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); ok {
		t.Error("error still shown after retry returned an empty page")
	}
	if _, ok := rig.st.tt.Find(galleryPhotoLabel(rig.draft(), "P12 9")); !ok {
		t.Error("short final page tiles not kept after empty next page")
	}
}

func TestSettingsSmoothWheelAndProgrammaticScroll(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceFlip, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	state := st.s.scrollState("page-2")
	if state.Y != 0 {
		t.Fatalf("initial Face scroll Y = %.1f, want 0", state.Y)
	}
	if state.MaxY < 300 {
		t.Fatalf("Face page MaxY = %.1f, want > 300 for scroll test", state.MaxY)
	}
	x, y := faceScrollX, faceScrollY
	st.tt.Move(x, y)
	st.tt.Wheel(x, y, 0, 240)
	if state.Y != 0 {
		t.Errorf("wheel jumped immediately to Y = %.1f, want smooth glide from 0", state.Y)
	}
	st.tt.Advance(25 * time.Millisecond)
	st.tt.Frame()
	early := state.Y
	if early <= 0 || early >= 240 {
		t.Fatalf("wheel early frame Y = %.1f, want intermediate between 0 and 240", early)
	}
	st.s.w.refreshSettings()
	st.tt.Advance(25 * time.Millisecond)
	st.tt.Frame()
	later := state.Y
	if later <= early || later >= 240 {
		t.Fatalf("wheel frame after rebuild Y = %.1f, want advancing past %.1f below 240", later, early)
	}
	st.tt.Advance(400 * time.Millisecond)
	st.tt.Frame()
	settled := state.Y
	if math.Abs(float64(settled-240)) > 1 {
		t.Fatalf("wheel settled Y = %.1f, want 240", settled)
	}
	st.s.smoothScrollTo("page-2", 0)
	if !state.Scrolling() {
		t.Error("smoothScrollTo did not start a smooth scroll")
	}
	st.frame()
	st.tt.Advance(30 * time.Millisecond)
	st.tt.Frame()
	prog := state.Y
	if prog <= 0 || prog >= settled {
		t.Fatalf("smoothScrollTo frame Y = %.1f, want intermediate between 0 and %.1f", prog, settled)
	}
	st.s.w.refreshSettings()
	st.tt.Frame()
	if math.Abs(float64(state.Y-prog)) > 0.5 {
		t.Errorf("rebuild during smooth scroll changed Y from %.1f to %.1f", prog, state.Y)
	}
	st.tt.Advance(600 * time.Millisecond)
	st.tt.Frame()
	if math.Abs(float64(state.Y)) > 1 {
		t.Errorf("smoothScrollTo settled Y = %.1f, want 0", state.Y)
	}
}

func TestFaceBackgroundVisibilityByFace(t *testing.T) {
	now := defaultSettingsNow()
	hidden := []string{
		"Background", "No image", "No background", "Choose Image…", "Dynamic",
		"Online gallery", "Online image cache", "View Cache",
		"This background belongs to the selected face only.",
	}
	for _, face := range []int{faceClassic, faceHandwritten} {
		probe := &galleryProbe{}
		g := &onlineGallery{
			list: func(page int) ([]onlinePhoto, error) { probe.addList(); return galleryPhotos(3), nil },
			fetch: func(url string) ([]byte, error) {
				probe.addFetch(url)
				return testGalleryPNG(t, 8, 8, color.RGBA{R: 10, G: 20, B: 30, A: 255}), nil
			},
			cacheDir: t.TempDir(),
		}
		w := &widget{pinned: defaultPinned, face: face, lang: langEN, now: func(time.Time) time.Time { return now }, gallery: g}
		st := newSettingsTester(t, w, now)
		openBackgroundPage(st)
		scrollSettingsBy(st, -5000)
		st.tt.Advance(300 * time.Millisecond)
		st.frame()
		for _, label := range hidden {
			if _, ok := st.tt.Find(label); ok {
				t.Errorf("face %d shows background control %q", face, label)
			}
		}
		if probe.listCount() != 0 || len(probe.fetches()) != 0 {
			t.Errorf("face %d started online gallery before supported face: list=%d fetches=%v", face, probe.listCount(), probe.fetches())
		}
	}
	for _, face := range []int{faceFlip, faceScript} {
		w := &widget{pinned: defaultPinned, face: face, lang: langEN, now: func(time.Time) time.Time { return now }}
		st := newSettingsTester(t, w, now)
		openBackgroundPage(st)
		scrollSettingsToTop(st, "Background")
		assertSettingsLabelsInside(t, st.tt, []string{
			"Background", "This background belongs to the selected face only.", "No image", "No background",
		}, st.width, st.height)
		scrollSettingsToTop(st, "Dynamic")
		assertSettingsLabelsInside(t, st.tt, []string{"Dynamic", "Aurora Flow"}, st.width, st.height)
	}
	probe := &galleryProbe{}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { probe.addList(); return galleryPhotos(3), nil },
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			return testGalleryPNG(t, 8, 8, color.RGBA{R: 10, G: 20, B: 30, A: 255}), nil
		},
		cacheDir: t.TempDir(),
	}
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, now: func(time.Time) time.Time { return now }, gallery: g}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	if probe.listCount() != 0 {
		t.Fatal("classic face started online gallery")
	}
	st.s.w.setFaceDraft(faceFlip)
	st.tt.Advance(300 * time.Millisecond)
	st.frame()
	scrollSettingsBy(st, -5000)
	scrollSettingsToTop(st, "Background")
	if _, ok := st.tt.Find("This background belongs to the selected face only."); !ok {
		t.Error("switching classic to flip did not reveal background hint")
	}
	if _, ok := st.tt.Find("Choose Image…"); !ok {
		t.Error("switching classic to flip did not reveal background controls")
	}
	deadline := time.Now().Add(2 * time.Second)
	for probe.listCount() == 0 && time.Now().Before(deadline) {
		st.frame()
		time.Sleep(2 * time.Millisecond)
	}
	if probe.listCount() != 1 {
		t.Errorf("catalog list calls after switching to flip = %d, want 1", probe.listCount())
	}
}

func TestFaceBackgroundPerFaceDraftRemembered(t *testing.T) {
	now := defaultSettingsNow()
	var saved []prefs
	w := &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     langEN,
		now:      func(time.Time) time.Time { return now },
		saveLook: func(p prefs) { saved = append(saved, p) },
	}
	st := newSettingsTester(t, w, now)
	openBackgroundPage(st)
	scrollSettingsToTop(st, "Background")
	d := st.s.w
	if _, ok := st.tt.Find("This background belongs to the selected face only."); !ok {
		t.Error("flip Face page missing per-face background hint")
	}
	st.click("Beach sunset")
	if d.wallpaper.Spec != "builtin:beach" {
		t.Fatalf("flip draft spec = %q, want builtin:beach", d.wallpaper.Spec)
	}
	if w.wallpaper.Spec != "" {
		t.Fatalf("desktop spec changed before Save = %q, want empty", w.wallpaper.Spec)
	}
	if len(saved) != 0 {
		t.Fatalf("saved before Save = %+v", saved)
	}
	scrollSettingsBy(st, -5000)
	st.click("Handwritten text")
	if d.face != faceScript {
		t.Fatalf("draft face = %d after Handwritten text, want script", d.face)
	}
	if d.wallpaper.Spec != "" {
		t.Fatalf("script draft picked up flip background: %+v", d.wallpaper)
	}
	if w.face != faceFlip {
		t.Fatalf("desktop face = %d before Save, want flip", w.face)
	}
	scrollSettingsToTop(st, "Background")
	st.click("Starry peak")
	if d.wallpaper.Spec != "builtin:night-peak" {
		t.Fatalf("script draft spec = %q, want builtin:night-peak", d.wallpaper.Spec)
	}
	wps := d.snapshotWallpapers()
	if wps[faceBackgroundFlip].Spec != "builtin:beach" || wps[faceBackgroundScript].Spec != "builtin:night-peak" {
		t.Fatalf("per-face draft wallpapers = %+v, want flip beach and script night-peak", wps)
	}
	if len(saved) != 0 {
		t.Fatalf("saved before Save = %+v", saved)
	}
	scrollSettingsBy(st, -5000)
	st.click("Flip clock")
	if d.face != faceFlip || d.wallpaper.Spec != "builtin:beach" {
		t.Fatalf("flip draft after switching back = face %d spec %q, want flip beach", d.face, d.wallpaper.Spec)
	}
	scrollSettingsToTop(st, "Background")
	if got := countSettingsText(st.tt, "Beach sunset"); got != 2 {
		t.Errorf("Beach sunset labels after returning to flip = %d, want status and tile", got)
	}
	st.click("Save")
	if len(saved) != 1 {
		t.Fatalf("saved after Save = %+v, want one record", saved)
	}
	got := saved[0].Wallpapers
	if got[faceBackgroundFlip].Spec != "builtin:beach" || got[faceBackgroundScript].Spec != "builtin:night-peak" {
		t.Errorf("saved wallpapers = %+v, want flip beach and script night-peak", got)
	}
	if w.wallpaper.Spec != "builtin:beach" || w.face != faceFlip {
		t.Errorf("desktop after Save = face %d spec %q, want flip beach", w.face, w.wallpaper.Spec)
	}
	baseWps := w.snapshotWallpapers()
	if baseWps[faceBackgroundFlip].Spec != "builtin:beach" || baseWps[faceBackgroundScript].Spec != "builtin:night-peak" {
		t.Errorf("desktop wallpapers after Save = %+v, want both faces remembered", baseWps)
	}
}

func writeCachedPNG(t *testing.T, dir, id string, c color.RGBA) {
	t.Helper()
	if err := writeGalleryCache(dir, id, testGalleryPNG(t, 24, 16, c)); err != nil {
		t.Fatal(err)
	}
}

func colorClose(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && a.A >= 240
}

func TestCacheGalleryShowsImagesDeletesAndProtectsInUse(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	colors := map[string]color.RGBA{
		"10": {R: 0, G: 200, B: 0, A: 255},
		"11": {R: 220, G: 40, B: 40, A: 255},
		"12": {R: 40, G: 80, B: 220, A: 255},
		"13": {R: 230, G: 200, B: 40, A: 255},
		"14": {R: 180, G: 60, B: 210, A: 255},
		"15": {R: 20, G: 190, B: 200, A: 255},
		"16": {R: 240, G: 120, B: 40, A: 255},
	}
	for id, c := range colors {
		writeCachedPNG(t, dir, id, c)
	}
	unrelated := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(unrelated, []byte("stay"), 0o644); err != nil {
		t.Fatal(err)
	}
	photos := galleryPhotos(3)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	probe := &galleryProbe{}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			return photos, nil
		},
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			return thumb, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	d := rig.draft()
	d.face = faceFlip
	d.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}
	wps := d.ensureWallpapers()
	wps[faceBackgroundFlip] = d.wallpaper
	wps[faceBackgroundScript] = wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:11"}, IntervalMinutes: 15}
	d.wallpapers = wps
	rig.st.s.baseline = normalizePrefs(prefs{Wallpapers: faceWallpapers{
		faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: "online:12"},
		faceBackgroundScript: defaultWallpaperConfig(),
	}})
	rig.w.wallpapers = faceWallpapers{
		faceBackgroundFlip:   {Mode: wallpaperModeSingle, Spec: "online:13"},
		faceBackgroundScript: defaultWallpaperConfig(),
	}
	rig.w.wallpaper = rig.w.wallpapers[faceBackgroundFlip]
	bmp, err := ui.DecodeBitmapScaled(thumb, onlineThumbMaxSide)
	if err != nil {
		t.Fatal(err)
	}
	d.backgroundCache = map[string]*ui.Bitmap{"online:15": bmp, "online:10": bmp}
	rig.w.backgroundCache = map[string]*ui.Bitmap{"online:15": bmp, "online:10": bmp}
	seq, _, ok := g.beginDownload("14")
	if !ok {
		t.Fatal("beginDownload(14) failed")
	}
	defer g.finishDownload(seq, nil)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 3 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online image cache")
	viewR, ok := rig.st.tt.Find("View Cache")
	if !ok {
		t.Fatal("View Cache button not found in cache section")
	}
	clearR, ok := rig.st.tt.Find("Clear Image Cache")
	if !ok {
		t.Fatal("Clear Image Cache button not found in cache section")
	}
	if viewR.Y > clearR.Y+clearR.H || clearR.Y > viewR.Y+viewR.H {
		t.Errorf("View Cache rect %+v not beside Clear Image Cache rect %+v", viewR, clearR)
	}
	faceState := rig.st.s.scrollState("page-2")
	faceY := faceState.Y
	if faceY <= 0 {
		t.Fatalf("Face scroll Y = %.1f before opening cache gallery, want > 0", faceY)
	}
	fetchesBefore := len(probe.fetches())
	listsBefore := probe.listCount()
	rig.st.click("View Cache")
	rig.st.frame()
	if !d.cacheGalleryOpen {
		t.Fatal("View Cache did not open the cache gallery page")
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Back", "Cached online images", "7 cached online images",
		"Images in use can't be removed.",
	}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("Online gallery"); ok {
		t.Error("Face page online gallery still shown on cache gallery page")
	}
	if len(probe.fetches()) != fetchesBefore || probe.listCount() != listsBefore {
		t.Errorf("opening cache gallery used network: list %d->%d fetches %d->%d", listsBefore, probe.listCount(), fetchesBefore, len(probe.fetches()))
	}
	if got := countSettingsText(rig.st.tt, "In use"); got != 5 {
		t.Errorf("In use badges = %d, want 5", got)
	}
	img := rig.st.tt.Image()
	for id, want := range colors {
		photoLabel := rig.draft().lang.trf("settings_background_cache_photo_fmt", id)
		r, ok := rig.st.tt.Find(photoLabel)
		if !ok {
			t.Fatalf("cached photo label %q not found", photoLabel)
		}
		if math.Abs(float64(r.H-cacheGalleryImageH)) > 0.5 {
			t.Errorf("cached photo %s image height = %.1f, want %d", id, r.H, cacheGalleryImageH)
		}
		c := pixelAt(img, int(r.X+r.W/2), int(r.Y+r.H/2))
		if !colorClose(c, want, 6) {
			t.Errorf("cached photo %s pixel = %v, want %v", id, c, want)
		}
	}
	protected := []string{"10", "11", "12", "13", "14"}
	for _, id := range protected {
		label := rig.draft().lang.trf("settings_background_cache_delete_fmt", id)
		if _, ok := rig.st.tt.Find(label); ok {
			t.Errorf("protected cached photo %s has a delete button", id)
		}
	}
	for _, id := range []string{"15", "16"} {
		label := rig.draft().lang.trf("settings_background_cache_delete_fmt", id)
		if _, ok := rig.st.tt.Find(label); !ok {
			t.Errorf("removable cached photo %s missing delete button %q", id, label)
		}
	}
	if g.cacheThumb("16") == nil {
		t.Error("cacheThumb(16) nil after rendering gallery card")
	}
	if g.cacheThumb("15") == nil {
		t.Error("cacheThumb(15) nil after rendering gallery card")
	}
	delete15 := rig.draft().lang.trf("settings_background_cache_delete_fmt", "15")
	rig.st.click(delete15)
	rig.st.frame()
	if _, err := os.Stat(galleryCachePath(dir, "15")); !os.IsNotExist(err) {
		t.Errorf("deleted cache file 15 still exists: %v", err)
	}
	for _, id := range append(append([]string{}, protected...), "16") {
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("cache file %s removed unexpectedly: %v", id, err)
		}
	}
	if g.cacheThumb("15") != nil {
		t.Error("deleted image thumb still returned by cacheThumb")
	}
	if _, ok := d.backgroundCache["online:15"]; ok {
		t.Error("deleted online:15 still in draft backgroundCache")
	}
	if _, ok := rig.w.backgroundCache["online:15"]; ok {
		t.Error("deleted online:15 still in desktop backgroundCache")
	}
	if _, ok := d.backgroundCache["online:10"]; !ok {
		t.Error("in-use online:10 dropped from draft backgroundCache")
	}
	if _, ok := rig.w.backgroundCache["online:10"]; !ok {
		t.Error("in-use online:10 dropped from desktop backgroundCache")
	}
	if got := g.cachedOnlineCount(); got != 6 {
		t.Errorf("cachedOnlineCount after delete = %d, want 6", got)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Back", "Cached online images", "6 cached online images", "Removed cached photo #15.",
		"Images in use can't be removed.",
	}, rig.st.width, rig.st.height)
	if got := countSettingsText(rig.st.tt, "In use"); got != 5 {
		t.Errorf("In use badges after delete = %d, want 5", got)
	}
	if _, ok := rig.st.tt.Find(rig.draft().lang.trf("settings_background_cache_photo_fmt", "15")); ok {
		t.Error("deleted photo #15 still shown in gallery")
	}
	if _, ok := rig.st.tt.Find(rig.draft().lang.trf("settings_background_cache_photo_fmt", "16")); !ok {
		t.Error("remaining photo #16 missing after delete")
	}
	if _, ok := rig.st.tt.Find(rig.draft().lang.trf("settings_background_cache_delete_fmt", "16")); !ok {
		t.Error("remaining photo #16 lost its delete button after delete")
	}
	if len(probe.fetches()) != fetchesBefore || probe.listCount() != listsBefore {
		t.Errorf("deleting cached image used network: list %d->%d fetches %d->%d", listsBefore, probe.listCount(), fetchesBefore, len(probe.fetches()))
	}
	rig.st.click("Back")
	rig.st.frame()
	if d.cacheGalleryOpen {
		t.Error("Back did not close the cache gallery page")
	}
	if math.Abs(float64(faceState.Y-faceY)) > 0.5 {
		t.Errorf("Face scroll Y after Back = %.1f, want %.1f", faceState.Y, faceY)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online image cache", "6 cached online images", "5 in use, kept when clearing",
		"Clear Image Cache", "View Cache",
	}, rig.st.width, rig.st.height)
	backViewR, ok := rig.st.tt.Find("View Cache")
	if !ok {
		t.Fatal("View Cache not found after returning to Face page")
	}
	if math.Abs(float64(backViewR.Y-viewR.Y)) > 0.5 {
		t.Errorf("View Cache Y after Back = %.1f, want %.1f (no scroll jump)", backViewR.Y, viewR.Y)
	}
	if len(probe.fetches()) != fetchesBefore || probe.listCount() != listsBefore {
		t.Errorf("returning to Face page used network: list %d->%d fetches %d->%d", listsBefore, probe.listCount(), fetchesBefore, len(probe.fetches()))
	}
	if data, err := os.ReadFile(unrelated); err != nil || string(data) != "stay" {
		t.Errorf("unrelated cache-dir file changed: %q, %v", data, err)
	}
}

func TestCacheGalleryScrollStaysStableAcrossDelete(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	for i := 0; i < 15; i++ {
		id := strconv.Itoa(10 + i)
		writeCachedPNG(t, dir, id, color.RGBA{R: uint8(20 + i*12), G: 100, B: 180, A: 255})
	}
	g := &onlineGallery{
		list:     func(page int) ([]onlinePhoto, error) { return nil, errors.New("offline") },
		fetch:    func(url string) ([]byte, error) { return nil, errors.New("offline") },
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog failed", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	rig.st.click("View Cache")
	rig.st.frame()
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Back", "Cached online images", "15 cached online images"}, rig.st.width, rig.st.height)
	scroll := rig.st.s.scrollState("cache-gallery")
	if scroll.MaxY <= 0 {
		t.Fatalf("cache gallery MaxY = %.1f, want scrollable grid", scroll.MaxY)
	}
	x, y := faceScrollX, faceScrollY
	rig.st.tt.Move(x, y)
	rig.st.tt.Wheel(x, y, 0, 120)
	rig.st.tt.Advance(400 * time.Millisecond)
	rig.st.frame()
	yBefore := scroll.Y
	if yBefore <= 0 || yBefore >= scroll.MaxY {
		t.Fatalf("cache gallery wheel Y = %.1f, want between 0 and MaxY %.1f", yBefore, scroll.MaxY)
	}
	deleteLabel := rig.draft().lang.trf("settings_background_cache_delete_fmt", "14")
	if _, ok := rig.st.tt.Find(deleteLabel); !ok {
		t.Fatalf("delete label %q not found after wheel scroll", deleteLabel)
	}
	rig.st.click(deleteLabel)
	rig.st.frame()
	if _, err := os.Stat(galleryCachePath(dir, "14")); !os.IsNotExist(err) {
		t.Errorf("deleted cache file 14 still exists: %v", err)
	}
	if got := g.cachedOnlineCount(); got != 14 {
		t.Errorf("cached count after delete = %d, want 14", got)
	}
	if got := scroll.Y; math.Abs(float64(got-yBefore)) > 0.5 {
		t.Errorf("cache gallery scroll Y after delete = %.1f, want %.1f", got, yBefore)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Back", "Cached online images", "14 cached online images", "Removed cached photo #14.",
	}, rig.st.width, rig.st.height)
}

func TestCacheGalleryChineseAndEmpty(t *testing.T) {
	now := defaultSettingsNow()
	dir := t.TempDir()
	writeCachedPNG(t, dir, "10", color.RGBA{R: 20, G: 180, B: 60, A: 255})
	writeCachedPNG(t, dir, "11", color.RGBA{R: 200, G: 60, B: 40, A: 255})
	photos := galleryPhotos(2)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 30, G: 90, B: 210, A: 255})
	probe := &galleryProbe{}
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			return photos, nil
		},
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			return thumb, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langZH, now)
	rig.draft().wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 2 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "在线图片缓存")
	fetchesBefore := len(probe.fetches())
	listsBefore := probe.listCount()
	rig.st.click("查看缓存")
	rig.st.frame()
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"返回", "已缓存的在线图片", "已缓存 2 张在线图片",
		"正在使用的图片无法移除。", "图片 #10", "图片 #11", "使用中",
	}, rig.st.width, rig.st.height)
	if got := countSettingsText(rig.st.tt, "使用中"); got != 1 {
		t.Errorf("Chinese In use badges = %d, want 1", got)
	}
	if _, ok := rig.st.tt.Find("移除缓存的图片 10"); ok {
		t.Error("Chinese in-use photo 10 has a delete button")
	}
	if _, ok := rig.st.tt.Find("移除缓存的图片 11"); !ok {
		t.Fatal("Chinese removable photo 11 missing delete button")
	}
	if len(probe.fetches()) != fetchesBefore || probe.listCount() != listsBefore {
		t.Errorf("Chinese cache gallery used network: list %d->%d fetches %d->%d", listsBefore, probe.listCount(), fetchesBefore, len(probe.fetches()))
	}
	rig.st.click("移除缓存的图片 11")
	rig.st.frame()
	if _, err := os.Stat(galleryCachePath(dir, "11")); !os.IsNotExist(err) {
		t.Errorf("Chinese deleted cache file 11 still exists: %v", err)
	}
	if _, err := os.Stat(galleryCachePath(dir, "10")); err != nil {
		t.Errorf("Chinese in-use cache file 10 removed: %v", err)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"返回", "已缓存的在线图片", "已缓存 1 张在线图片", "已移除缓存的图片 #11。",
		"正在使用的图片无法移除。", "图片 #10",
	}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("图片 #11"); ok {
		t.Error("Chinese deleted photo #11 still shown")
	}
	rig.st.click("返回")
	rig.st.frame()
	if rig.draft().cacheGalleryOpen {
		t.Error("Chinese Back did not close cache gallery")
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{"在线图片缓存", "已缓存 1 张在线图片", "查看缓存"}, rig.st.width, rig.st.height)
	if len(probe.fetches()) != fetchesBefore || probe.listCount() != listsBefore {
		t.Errorf("Chinese Back used network: list %d->%d fetches %d->%d", listsBefore, probe.listCount(), fetchesBefore, len(probe.fetches()))
	}

	emptyProbe := &galleryProbe{}
	emptyDir := t.TempDir()
	eg := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			emptyProbe.addList()
			return nil, errors.New("offline")
		},
		fetch: func(url string) ([]byte, error) {
			emptyProbe.addFetch(url)
			return nil, errors.New("offline")
		},
		cacheDir: emptyDir,
	}
	erig := newGalleryRig(t, eg, langEN, now)
	openBackgroundPage(erig.st)
	erig.pump.wait(t, "empty catalog failed", func() bool { return eg.snapshot().state == galleryFailed })
	erig.st.frame()
	scrollSettingsToTop(erig.st, "Online image cache")
	assertSettingsLabelsInside(t, erig.st.tt, []string{"Online image cache", "No cached online images.", "View Cache"}, erig.st.width, erig.st.height)
	emptyFetches := len(emptyProbe.fetches())
	emptyLists := emptyProbe.listCount()
	erig.st.click("View Cache")
	erig.st.frame()
	if !erig.draft().cacheGalleryOpen {
		t.Fatal("View Cache did not open the empty cache gallery")
	}
	assertSettingsLabelsInside(t, erig.st.tt, []string{"Back", "Cached online images", "No cached online images."}, erig.st.width, erig.st.height)
	if _, ok := erig.st.tt.Find("Images in use can't be removed."); ok {
		t.Error("empty cache gallery shows in-use hint")
	}
	if _, ok := erig.st.tt.Find("Clear Image Cache"); ok {
		t.Error("empty cache gallery shows Face page Clear Image Cache button")
	}
	if countSettingsText(erig.st.tt, "In use") != 0 {
		t.Error("empty cache gallery shows In use badges")
	}
	if len(emptyProbe.fetches()) != emptyFetches || emptyProbe.listCount() != emptyLists {
		t.Errorf("empty cache gallery used network: list %d->%d fetches %d->%d", emptyLists, emptyProbe.listCount(), emptyFetches, len(emptyProbe.fetches()))
	}
	erig.st.click("Back")
	erig.st.frame()
	if erig.draft().cacheGalleryOpen {
		t.Error("empty cache gallery Back did not return to Face page")
	}
	assertSettingsLabelsInside(t, erig.st.tt, []string{"Online image cache", "No cached online images.", "View Cache", "Clear Image Cache"}, erig.st.width, erig.st.height)
}
