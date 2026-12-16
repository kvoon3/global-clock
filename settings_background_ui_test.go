package main

import (
	"errors"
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

func openBackgroundTab(t *testing.T, w *widget, now time.Time) *settingsTester {
	t.Helper()
	st := newSettingsTester(t, w, now)
	st.switchTab("Background")
	return st
}

func TestBackgroundRotationSelectionVisuals(t *testing.T) {
	now := defaultSettingsNow()
	open := func(pool []string) *settingsTester {
		w := &widget{
			pinned:    defaultPinned,
			face:      faceClassic,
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
		face:   faceClassic,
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
	if single.wallpaper.Spec != "builtin:beach" {
		t.Fatalf("clicking single-mode preset spec = %q, want builtin:beach", single.wallpaper.Spec)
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
	rig.w.wallpaper = wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:" + photos[0].ID, "builtin:beach"}, IntervalMinutes: 15}
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.st.switchTab("背景图片")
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
	rig.w.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:11"}
	bmp, err := ui.DecodeBitmapScaled(thumb, onlineThumbMaxSide)
	if err != nil {
		t.Fatal(err)
	}
	rig.w.backgroundCache = map[string]*ui.Bitmap{"online:10": bmp, "online:11": bmp, "builtin:beach": bmp}
	rig.st.switchTab("Background")
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online image cache", "3 cached online images", "1 in use, kept when clearing", "Clear Image Cache",
	}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("No cached online images."); ok {
		t.Error("non-empty cache showed the empty label")
	}
	rig.st.click("Clear Image Cache")
	scrollSettingsToTop(rig.st, "Online image cache")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online image cache", "1 cached online image", "1 in use, kept when clearing", "Cleared 2 cached images.", "Clear Image Cache",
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
	if _, ok := rig.w.backgroundCache["online:10"]; ok {
		t.Error("removed online image stayed in backgroundCache")
	}
	if _, ok := rig.w.backgroundCache["online:11"]; !ok {
		t.Error("in-use online image dropped from backgroundCache")
	}
	if _, ok := rig.w.backgroundCache["builtin:beach"]; !ok {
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
	rig.w.wallpaper = wallpaperConfig{
		Mode:            wallpaperModeRotation,
		Pool:            []string{"online:10", "online:11", "builtin:beach"},
		IntervalMinutes: 15,
	}
	rig.st.switchTab("Background")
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
	rig.st.switchTab("Background")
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
	rig.w.refreshSettings()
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
	rig.w.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}
	rig.st.switchTab("背景图片")
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图片缓存")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"在线图片缓存", "已缓存 2 张在线图片", "1 张正在使用，清理时保留", "清除图片缓存"}, rig.st.width, rig.st.height)
	rig.st.click("清除图片缓存")
	scrollSettingsToTop(rig.st, "在线图片缓存")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"已缓存 1 张在线图片", "1 张正在使用，清理时保留", "已清理 1 张缓存图片。"}, rig.st.width, rig.st.height)
	if _, err := os.Stat(galleryCachePath(dir, "10")); err != nil {
		t.Errorf("Chinese in-use online cache file removed: %v", err)
	}
	nilW := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := newSettingsTester(t, nilW, now)
	st.switchTab("Background")
	for _, label := range []string{"Online image cache", "No cached online images.", "Clear Image Cache"} {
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
	rig.st.switchTab("Background")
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
	rig.pump.wait(t, "download applied after page switch", func() bool { return rig.w.wallpaper.Spec == spec })
	if rig.w.background == nil || rig.w.backgroundErr || rig.w.backgroundSpec != spec {
		t.Errorf("after page-switch download: background=%v spec=%q err=%v", rig.w.background != nil, rig.w.backgroundSpec, rig.w.backgroundErr)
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
	w := &widget{wallpaper: wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"}, gallery: g}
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
		face:     faceClassic,
		lang:     langEN,
		now:      func(time.Time) time.Time { return now },
		saveLook: func(p prefs) { saved = append(saved, p) },
		refresh:  func() {},
	}
	st := newSettingsTester(t, w, now)
	st.switchTab("Background")
	st.click("Beach sunset")
	if w.wallpaper.Spec != "builtin:beach" || w.background == nil {
		t.Fatalf("after Beach preview spec = %q", w.wallpaper.Spec)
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
	st.click("Starry peak")
	if w.wallpaper.Spec != "builtin:night-peak" {
		t.Fatalf("after Starry preview spec = %q", w.wallpaper.Spec)
	}
	st.click("Previous settings")
	if w.wallpaper.Spec != "builtin:beach" {
		t.Errorf("Previous settings restored spec %q, want saved baseline builtin:beach", w.wallpaper.Spec)
	}
	if len(saved) != 1 {
		t.Errorf("Previous settings persisted changes: %+v", saved)
	}
}

func TestBackgroundLooseLayoutMetrics(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := newSettingsTester(t, w, now)
	st.switchTab("Background")
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	tileW := (innerW - 2*backgroundTileGap) / 3
	for _, label := range []string{"No background", "Mountain dusk", "Beach sunset", "Lone streetlight"} {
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
