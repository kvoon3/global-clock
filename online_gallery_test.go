package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type galleryProbe struct {
	mu        sync.Mutex
	listCalls int
	fetchURLs []string
}

func (p *galleryProbe) addList() {
	p.mu.Lock()
	p.listCalls++
	p.mu.Unlock()
}

func (p *galleryProbe) listCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.listCalls
}

func (p *galleryProbe) addFetch(url string) {
	p.mu.Lock()
	p.fetchURLs = append(p.fetchURLs, url)
	p.mu.Unlock()
}

func (p *galleryProbe) fetches() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.fetchURLs...)
}

type testMainPump struct {
	mu     sync.Mutex
	fns    []func()
	posted int
}

func (p *testMainPump) post(fn func()) {
	p.mu.Lock()
	p.fns = append(p.fns, fn)
	p.posted++
	p.mu.Unlock()
}

func (p *testMainPump) posts() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.posted
}

func (p *testMainPump) run() int {
	p.mu.Lock()
	fns := p.fns
	p.fns = nil
	p.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
	return len(fns)
}

func (p *testMainPump) wait(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		p.run()
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (p *testMainPump) waitPosts(t *testing.T, n int) {
	t.Helper()
	p.wait(t, fmt.Sprintf("%d main-thread posts", n), func() bool { return p.posts() >= n })
}

type galleryRig struct {
	t     *testing.T
	w     *widget
	pump  *testMainPump
	st    *settingsTester
	saved []prefs
	now   time.Time
}

func newGalleryRig(t *testing.T, g *onlineGallery, lang Lang, now time.Time) *galleryRig {
	t.Helper()
	rig := &galleryRig{t: t, now: now, pump: &testMainPump{}}
	rig.w = &widget{
		pinned:   defaultPinned,
		face:     faceFlip,
		lang:     lang,
		now:      func(time.Time) time.Time { return now },
		gallery:  g,
		onMain:   rig.pump.post,
		saveLook: func(p prefs) { rig.saved = append(rig.saved, p) },
		refresh:  func() {},
	}
	rig.st = newSettingsTester(t, rig.w, now)
	return rig
}

func testGalleryPNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func galleryPhotos(n int) []onlinePhoto {
	photos := make([]onlinePhoto, n)
	for i := range photos {
		photos[i] = onlinePhoto{ID: strconv.Itoa(10 + i), Author: fmt.Sprintf("Photographer %d", i+1)}
	}
	return photos
}

func waitGallerySignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func TestOnlineGalleryLoadsAndRendersTiles(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	probe := &galleryProbe{}
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	dir := t.TempDir()
	listStarted := make(chan struct{})
	releaseList := make(chan struct{})
	var listOnce sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			listOnce.Do(func() { close(listStarted) })
			<-releaseList
			return photos, nil
		},
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	waitGallerySignal(t, listStarted, "catalog list fetch")
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online gallery", "Fresh photos from the web, cached on this device.",
		"Loading gallery…",
	}, rig.st.width, rig.st.height)
	if !hasLabel(rig.st.tt, "Photos from Picsum") {
		t.Error("source credit missing while loading")
	}
	rig.st.frame()
	rig.st.frame()
	if got := probe.listCount(); got != 1 {
		t.Errorf("catalog list calls while loading = %d, want 1", got)
	}
	close(releaseList)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	labels := make([]string, len(photos))
	for i, p := range photos {
		labels[i] = rig.w.lang.trf("settings_background_online_by_fmt", p.Author)
	}
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Online gallery", "Fresh photos from the web, cached on this device."}, rig.st.width, rig.st.height)
	for _, label := range labels {
		if !hasLabel(rig.st.tt, label) {
			t.Fatalf("online tile %q not found", label)
		}
	}
	for _, label := range []string{"Page 11", "Previous", "Next"} {
		if hasLabel(rig.st.tt, label) {
			t.Errorf("online tab shows manual pager label %q", label)
		}
	}
	if _, ok := rig.st.tt.Find("Loading gallery…"); ok {
		t.Error("loaded gallery still shows the loading label")
	}
	scrollSettingsBy(rig.st, 4000)
	rig.st.frame()
	if _, ok := rig.st.tt.Find("Photos from Picsum"); !ok {
		t.Error("source credit missing after scrolling to bottom")
	}
	innerW := float32(settingsContentW - 2*settingsSectionPadH)
	_, tileW, tileH := wallpaperGridSize(innerW, false)
	var rects [6]ui.Rect
	for i := 6; i < 12; i++ {
		r, ok := rig.st.tt.Find(labels[i])
		top, bottom := settingsViewport(rig.st)
		if !ok || r.H < tileH-0.5 || r.W < tileW-0.5 || r.Y < top-1 || r.Y+r.H > bottom+1 {
			t.Fatalf("online tile %q not fully visible at bottom: %+v ok=%v viewport %.1f..%.1f", labels[i], r, ok, top, bottom)
		}
		rects[i-6] = r
		if math.Abs(float64(r.W-tileW)) > 0.5 || math.Abs(float64(r.H-tileH)) > 0.5 {
			t.Errorf("online tile %q size = %.1fx%.1f, want %.1fx%.1f", labels[i], r.W, r.H, tileW, tileH)
		}
	}
	for row := 0; row < 2; row++ {
		for col := 0; col < 3; col++ {
			i := row*3 + col
			if col > 0 {
				prev := rects[i-1]
				if math.Abs(float64(rects[i].Y-prev.Y)) > 0.5 {
					t.Errorf("online row %d col %d y = %.1f, want %.1f", row+2, col, rects[i].Y, prev.Y)
				}
				if gap := rects[i].X - (prev.X + prev.W); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
					t.Errorf("online row %d gap after col %d = %.1f, want %d", row+2, col-1, gap, backgroundTileGap)
				}
			}
		}
	}
	if gap := rects[3].Y - (rects[0].Y + rects[0].H); math.Abs(float64(gap-float32(backgroundTileGap))) > 0.5 {
		t.Errorf("online row gap = %.1f, want %d", gap, backgroundTileGap)
	}
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	fetchURLs := probe.fetches()
	if len(fetchURLs) != 12 {
		t.Fatalf("fetch calls after thumbnails = %d, want 12", len(fetchURLs))
	}
	for _, u := range fetchURLs {
		if !strings.HasPrefix(u, "https://picsum.photos/id/") || !strings.HasSuffix(u, "/400/240") {
			t.Errorf("thumbnail fetch URL = %q, want /id/<id>/400/240", u)
		}
	}
	r := scrollSubLabelFully(rig.st, labels[0])
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	if c := pixelAt(rig.st.tt.Image(), int(r.X)+10, int(r.Y)+10); c.B < 150 || c.R > 100 {
		t.Errorf("loaded thumbnail pixel = %v, want blue thumbnail image", c)
	}
	if _, err := os.Stat(galleryCachePath(dir, photos[0].ID)); err == nil {
		t.Error("thumbnail load wrote a full-image cache file")
	}
}

func TestOnlineGalleryThumbnailsPlaceholderThenRender(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	thumbStarted := make(chan struct{})
	releaseThumbs := make(chan struct{})
	var once sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			once.Do(func() { close(thumbStarted) })
			<-releaseThumbs
			return thumb, nil
		},
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	waitGallerySignal(t, thumbStarted, "thumbnail fetch")
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	r, ok := rig.st.tt.Find(label)
	if !ok {
		t.Fatalf("online tile %q not found", label)
	}
	if len(g.snapshot().thumbs) != 0 {
		t.Fatalf("thumbnails cached before fetch released: %d", len(g.snapshot().thumbs))
	}
	rig.st.frame()
	before := pixelAt(rig.st.tt.Image(), int(r.X)+10, int(r.Y)+10)
	if before.B-before.R > 30 || before.A < 200 {
		t.Errorf("placeholder tile pixel = %v, want neutral placeholder before thumbnail loads", before)
	}
	if !rig.st.tt.FramePending() {
		t.Error("loading tile did not request animation frames")
	}
	close(releaseThumbs)
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	after := pixelAt(rig.st.tt.Image(), int(r.X)+10, int(r.Y)+10)
	if after.B < 150 || after.R > 100 {
		t.Errorf("thumbnail tile pixel after load = %v, want blue image, before %v", after, before)
	}
}

func TestOnlineGalleryErrorAndRetry(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	probe := &galleryProbe{}
	var calls atomic.Int32
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			if calls.Add(1) == 1 {
				return nil, errors.New("offline")
			}
			return photos, nil
		},
		fetch:    func(url string) ([]byte, error) { probe.addFetch(url); return thumb, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog failure", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"Online gallery", "Couldn't load the online gallery.", "Retry",
	}, rig.st.width, rig.st.height)
	if !hasLabel(rig.st.tt, "Photos from Picsum") {
		t.Error("source credit missing in error state")
	}
	if _, ok := rig.st.tt.Find("Loading gallery…"); ok {
		t.Error("error state still shows the loading label")
	}
	if _, ok := rig.st.tt.Find("Photo by Photographer 1"); ok {
		t.Error("error state shows gallery tiles")
	}
	rig.st.frame()
	rig.st.frame()
	if got := probe.listCount(); got != 1 {
		t.Errorf("list calls in error state after rebuilds = %d, want 1", got)
	}
	rig.st.click("Retry")
	rig.pump.wait(t, "catalog loaded after Retry", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	assertSettingsLabelsInside(t, rig.st.tt, []string{label, "Online gallery"}, rig.st.width, rig.st.height)
	if !hasLabel(rig.st.tt, "Photos from Picsum") {
		t.Error("source credit missing after retry loaded")
	}
	if _, ok := rig.st.tt.Find("Couldn't load the online gallery."); ok {
		t.Error("gallery error still shown after Retry succeeded")
	}
	if _, ok := rig.st.tt.Find("Retry"); ok {
		t.Error("Retry button still shown after gallery loaded")
	}
	if got := probe.listCount(); got != 2 {
		t.Errorf("list calls after Retry = %d, want 2", got)
	}
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
}

func TestOnlineGallerySelectDownloadsCachesAndPersists(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	probe := &galleryProbe{}
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	dir := t.TempDir()
	fullStarted := make(chan struct{})
	releaseFull := make(chan struct{})
	var fullOnce sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			fullOnce.Do(func() { close(fullStarted) })
			<-releaseFull
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	r, ok := rig.st.tt.Find(label)
	if !ok {
		t.Fatalf("online tile %q not found", label)
	}
	lit := pixelAt(rig.st.tt.Image(), int(r.X)+10, int(r.Y)+10)
	rig.st.click(label)
	waitGallerySignal(t, fullStarted, "full image download")
	if snap := g.snapshot(); snap.downloading != photos[0].ID || snap.downloadErr {
		t.Errorf("while downloading: snapshot = %+v, want downloading %s", snap, photos[0].ID)
	}
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Downloading…"}, rig.st.width, rig.st.height)
	r, _ = rig.st.tt.Find(label)
	dim := pixelAt(rig.st.tt.Image(), int(r.X)+10, int(r.Y)+10)
	if int(dim.R)+int(dim.G)+int(dim.B) >= int(lit.R)+int(lit.G)+int(lit.B) {
		t.Errorf("downloading tile pixel = %v, want dimmed below %v", dim, lit)
	}
	close(releaseFull)
	spec := "online:" + photos[0].ID
	d := rig.draft()
	rig.pump.wait(t, "online background applied", func() bool { return d.wallpaper.Spec == spec })
	if d.background == nil || d.backgroundErr || d.backgroundSpec != spec {
		t.Errorf("after download: background=%v spec=%q err=%v", d.background != nil, d.backgroundSpec, d.backgroundErr)
	}
	if d.wallpaper.Mode != wallpaperModeSingle {
		t.Errorf("after download: mode = %q, want single", d.wallpaper.Mode)
	}
	if rig.w.wallpaper.Spec == spec {
		t.Error("draft download modified the desktop widget before Save")
	}
	if len(rig.saved) != 0 {
		t.Errorf("saved before Save = %+v, want draft only", rig.saved)
	}
	rig.st.click("Save")
	if len(rig.saved) != 1 || rig.saved[0].Wallpapers[faceBackgroundFlip].Spec != spec {
		t.Errorf("saved after Save = %+v, want one record with %s", rig.saved, spec)
	}
	fullURL := "https://picsum.photos/id/" + photos[0].ID + "/1600/1000"
	cached, err := os.ReadFile(galleryCachePath(dir, photos[0].ID))
	if err != nil {
		t.Fatalf("cache file missing: %v", err)
	}
	if !bytes.Equal(cached, full) {
		t.Error("cache file does not hold the downloaded bytes")
	}
	fetches := probe.fetches()
	if fetches[len(fetches)-1] != fullURL {
		t.Errorf("last fetch URL = %q, want %q", fetches[len(fetches)-1], fullURL)
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	if snap := g.snapshot(); snap.downloading != "" || snap.downloadErr {
		t.Errorf("after download: snapshot = %+v, want idle", snap)
	}
	if _, ok := rig.st.tt.Find("Downloading…"); ok {
		t.Error("Downloading… still shown after download finished")
	}
	r, _ = rig.st.tt.Find(label)
	if c := pixelAt(rig.st.tt.Image(), int(math.Round(float64(r.X+r.W/2))), int(r.Y)+1); c.R < 230 || c.G < 230 || c.B < 230 || c.A < 230 {
		t.Errorf("selected online tile edge pixel = %v, want white outline", c)
	}
	otherLabel := rig.w.lang.trf("settings_background_online_by_fmt", photos[1].Author)
	other, _ := rig.st.tt.Find(otherLabel)
	if c := pixelAt(rig.st.tt.Image(), int(math.Round(float64(other.X+other.W/2))), int(other.Y)+1); c.R > 230 && c.G > 230 && c.B > 230 && c.A > 230 {
		t.Errorf("unselected online tile edge pixel = %v, want no white outline", c)
	}
	countBefore := len(probe.fetches())
	rig.st.click(label)
	rig.st.frame()
	rig.pump.run()
	if got := len(probe.fetches()); got != countBefore {
		t.Errorf("re-clicking the selected online tile fetched %d URLs, want 0", got-countBefore)
	}
	openBackgroundSection(rig.st)
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Background", "Online photo"}, rig.st.width, rig.st.height)
	img := renderWidgetImage(rig.w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("widget top pixel with online background = %v, want green", c)
	}
}

func TestOnlineGalleryRestartLoadsFromCacheWithoutNetwork(t *testing.T) {
	cacheDir := t.TempDir()
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	if err := writeGalleryCache(cacheDir, "10", full); err != nil {
		t.Fatal(err)
	}
	probe := &galleryProbe{}
	g := &onlineGallery{
		list:     func(page int) ([]onlinePhoto, error) { probe.addList(); return nil, errors.New("offline") },
		fetch:    func(url string) ([]byte, error) { probe.addFetch(url); return nil, errors.New("offline") },
		cacheDir: cacheDir,
	}
	prefsPath := filepath.Join(t.TempDir(), "settings.json")
	if err := savePrefs(prefsPath, prefs{Face: faceClassic, Wallpapers: legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:10"})}); err != nil {
		t.Fatal(err)
	}
	loaded := loadPrefs(prefsPath)
	if loaded.Wallpapers[faceBackgroundFlip].Spec != "online:10" {
		t.Fatalf("persisted online spec = %q, want online:10", loaded.Wallpapers[faceBackgroundFlip].Spec)
	}
	w := &widget{face: faceFlip, lang: langEN, gallery: g, saveLook: func(prefs) {}}
	if !w.loadWallpaperConfig(loaded.Wallpapers[faceBackgroundFlip]) {
		t.Fatal("loadWallpaperConfig failed for cached online background")
	}
	if w.background == nil || w.backgroundErr || w.backgroundSpec != "online:10" || w.wallpaper.Spec != "online:10" {
		t.Errorf("after restart: background=%v spec=%q err=%v wallpaper=%+v", w.background != nil, w.backgroundSpec, w.backgroundErr, w.wallpaper)
	}
	now := defaultSettingsNow()
	img := renderWidgetImage(w, testSize, now)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("restart render top pixel = %v, want cached green photo", c)
	}
	if got := w.bitmapForWallpaper("online:10"); got == nil {
		t.Error("bitmapForWallpaper returned nil for cached online background")
	}
	if b, err := readBackgroundFrom(cacheDir, "online:10"); err != nil || b == nil {
		t.Errorf("readBackgroundFrom(cached online:10) = %v, %v", b, err)
	}
	if b, err := readOnlineBackground(cacheDir, "online:bad"); err == nil || b != nil {
		t.Errorf("readOnlineBackground(online:bad) = %v, %v, want error", b, err)
	}
	missing := &widget{face: faceFlip, lang: langEN, gallery: &onlineGallery{cacheDir: t.TempDir(), fetch: g.fetch}}
	if missing.loadWallpaperConfig(wallpaperConfig{Mode: wallpaperModeSingle, Spec: "online:404"}) {
		t.Error("loadWallpaperConfig succeeded for an uncached online photo")
	}
	if !missing.backgroundErr || missing.background != nil || missing.wallpaper.Spec != "online:404" {
		t.Errorf("uncached online load: background=%v err=%v wallpaper=%+v", missing.background != nil, missing.backgroundErr, missing.wallpaper)
	}
	if missing.loadBackground("online:404") {
		t.Error("loadBackground succeeded for an uncached online photo")
	}
	if !missing.backgroundErr || missing.background != nil {
		t.Errorf("uncached loadBackground: background=%v err=%v, want error and nil", missing.background != nil, missing.backgroundErr)
	}
	if probe.listCount() != 0 || len(probe.fetches()) != 0 {
		t.Errorf("offline restore used network: list=%d fetches=%v", probe.listCount(), probe.fetches())
	}
}

func TestOnlineGalleryDownloadFailureKeepsPreviousAndAllowsRetry(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	probe := &galleryProbe{}
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	dir := t.TempDir()
	var failFull atomic.Bool
	failFull.Store(true)
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			if failFull.Load() {
				return nil, errors.New("offline")
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	d := rig.draft()
	if !d.setBuiltinBackground("beach") {
		t.Fatal("setBuiltinBackground(beach) failed")
	}
	beach, _ := lookupBuiltinBackground("beach")
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	rig.st.click(label)
	rig.pump.wait(t, "download failure", func() bool { return g.snapshot().downloadErr })
	if d.wallpaper.Spec != "builtin:beach" || d.background != beach.Bitmap || d.backgroundErr {
		t.Errorf("after failed download: wallpaper=%+v background=%v err=%v, want previous beach", d.wallpaper, d.background == beach.Bitmap, d.backgroundErr)
	}
	if rig.w.wallpaper.Spec != "" {
		t.Errorf("desktop widget wallpaper = %q before Save, want untouched", rig.w.wallpaper.Spec)
	}
	if len(rig.saved) != 0 {
		t.Errorf("saved after failed download = %+v, want draft only", rig.saved)
	}
	if _, err := os.Stat(galleryCachePath(dir, photos[0].ID)); err == nil {
		t.Error("failed download wrote a cache file")
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"Couldn't download that image.", label}, rig.st.width, rig.st.height)
	r, _ := rig.st.tt.Find(label)
	if c := pixelAt(rig.st.tt.Image(), int(math.Round(float64(r.X+r.W/2))), int(r.Y)+1); c.R > 230 && c.G > 230 && c.B > 230 && c.A > 230 {
		t.Errorf("failed tile edge pixel = %v, want no selection outline", c)
	}
	failFull.Store(false)
	rig.st.click(label)
	spec := "online:" + photos[0].ID
	rig.pump.wait(t, "retry applied", func() bool { return d.wallpaper.Spec == spec })
	if d.background == nil || d.backgroundErr || d.backgroundSpec != spec {
		t.Errorf("after retry: background=%v spec=%q err=%v", d.background != nil, d.backgroundSpec, d.backgroundErr)
	}
	rig.st.click("Save")
	if len(rig.saved) != 1 || rig.saved[0].Wallpapers[faceBackgroundFlip].Spec != spec {
		t.Errorf("saved after retry = %+v, want %s", rig.saved, spec)
	}
	if _, err := os.Stat(galleryCachePath(dir, photos[0].ID)); err != nil {
		t.Errorf("retry did not write cache file: %v", err)
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "Online gallery")
	if _, ok := rig.st.tt.Find("Couldn't download that image."); ok {
		t.Error("download error still shown after retry succeeded")
	}
}

func TestOnlineGalleryLatestDownloadWins(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	green := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	red := testGalleryPNG(t, 32, 20, color.RGBA{R: 200, G: 20, B: 20, A: 255})
	firstStarted := make(chan struct{})
	secondStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	releaseSecond := make(chan struct{})
	var firstOnce, secondOnce sync.Once
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			switch {
			case strings.HasPrefix(url, "https://picsum.photos/id/"+photos[0].ID+"/"):
				firstOnce.Do(func() { close(firstStarted) })
				<-releaseFirst
				return green, nil
			case strings.HasPrefix(url, "https://picsum.photos/id/"+photos[1].ID+"/"):
				secondOnce.Do(func() { close(secondStarted) })
				<-releaseSecond
				return red, nil
			}
			return nil, errors.New("unexpected URL")
		},
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	labelA := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	labelB := rig.w.lang.trf("settings_background_online_by_fmt", photos[1].Author)
	rig.st.click(labelA)
	waitGallerySignal(t, firstStarted, "first download")
	rig.st.click(labelB)
	waitGallerySignal(t, secondStarted, "second download")
	close(releaseSecond)
	specB := "online:" + photos[1].ID
	d := rig.draft()
	rig.pump.wait(t, "second download applied", func() bool { return d.wallpaper.Spec == specB })
	afterSecond := rig.pump.posts()
	close(releaseFirst)
	rig.pump.waitPosts(t, afterSecond+1)
	if d.wallpaper.Spec != specB {
		t.Errorf("stale download overwrote selection: spec = %q, want %q", d.wallpaper.Spec, specB)
	}
	if rig.w.wallpaper.Spec != "" {
		t.Errorf("desktop widget wallpaper = %q before Save, want untouched", rig.w.wallpaper.Spec)
	}
	if len(rig.saved) != 0 {
		t.Errorf("saved before Save = %+v, want draft only", rig.saved)
	}
	rig.st.click("Save")
	if len(rig.saved) != 1 || rig.saved[0].Wallpapers[faceBackgroundFlip].Spec != specB {
		t.Errorf("saved after stale download = %+v, want only %s", rig.saved, specB)
	}
	img := renderWidgetImage(rig.w, testSize, now)
	if c := pixelAt(img, 160, 10); c.R < 150 || c.G > 100 || c.B > 100 {
		t.Errorf("widget top pixel = %v, want second (red) download applied", c)
	}
}

func TestOnlineGalleryRotationModeTogglesPool(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(12)
	probe := &galleryProbe{}
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	dir := t.TempDir()
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: dir,
	}
	rig := newGalleryRig(t, g, langEN, now)
	d := rig.draft()
	d.wallpaper = wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"builtin:beach"}, IntervalMinutes: 15}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "Online gallery")
	if _, ok := rig.st.tt.Find("No background"); ok {
		t.Error("rotation mode shows the No background tile")
	}
	label := rig.w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	spec := "online:" + photos[0].ID
	scrollSubLabelFully(rig.st, label)
	rig.st.click(label)
	rig.pump.wait(t, "online photo added to pool", func() bool { return wallpaperInRotationPool(d.wallpaper, spec) })
	if d.wallpaper.Mode != wallpaperModeRotation || !reflect.DeepEqual(d.wallpaper.Pool, []string{"builtin:beach", spec}) {
		t.Errorf("rotation pool after adding online photo = %+v", d.wallpaper)
	}
	if len(rig.saved) != 0 {
		t.Errorf("saved before Save = %+v, want draft only", rig.saved)
	}
	rig.st.click("Save")
	if len(rig.saved) != 1 || rig.saved[0].Wallpapers[faceBackgroundFlip].Mode != wallpaperModeRotation || !reflect.DeepEqual(rig.saved[0].Wallpapers[faceBackgroundFlip].Pool, []string{"builtin:beach", spec}) {
		t.Errorf("saved after adding online photo = %+v", rig.saved)
	}
	if _, err := os.Stat(galleryCachePath(dir, photos[0].ID)); err != nil {
		t.Errorf("rotation online add did not cache file: %v", err)
	}
	if d.backgroundErr {
		t.Error("backgroundErr set after rotation online add")
	}
	rig.st.frame()
	r := scrollSubLabelFully(rig.st, label)
	if c := pixelAt(rig.st.tt.Image(), int(math.Round(float64(r.X+r.W/2))), int(r.Y)+1); c.R >= 230 && c.G >= 230 && c.B >= 230 && c.A >= 230 {
		t.Errorf("online tile in rotation pool edge pixel = %v, want no white outline in rotation mode", c)
	}
	if !tileHasWhiteBadge(rig.st.tt.Image(), r) {
		t.Errorf("online tile in rotation pool has no check badge at %+v", r)
	}
	otherLabel := rig.w.lang.trf("settings_background_online_by_fmt", photos[1].Author)
	other, _ := rig.st.tt.Find(otherLabel)
	if tileHasWhiteBadge(rig.st.tt.Image(), other) {
		t.Error("unselected online rotation tile shows a check badge")
	}
	fetchesBefore := len(probe.fetches())
	scrollSubLabelFully(rig.st, label)
	rig.st.click(label)
	rig.st.frame()
	rig.pump.run()
	if !reflect.DeepEqual(d.wallpaper.Pool, []string{"builtin:beach"}) {
		t.Errorf("pool after removing online photo = %v, want builtin:beach only", d.wallpaper.Pool)
	}
	if len(rig.saved) != 1 {
		t.Errorf("saved before Save = %+v, want draft only", rig.saved)
	}
	rig.st.click("Save")
	if len(rig.saved) != 2 || !reflect.DeepEqual(rig.saved[1].Wallpapers[faceBackgroundFlip].Pool, []string{"builtin:beach"}) {
		t.Errorf("saved after removing online photo = %+v", rig.saved)
	}
	if got := len(probe.fetches()); got != fetchesBefore {
		t.Errorf("removing online photo from pool fetched %d URLs, want 0", got-fetchesBefore)
	}
	scrollSubLabelFully(rig.st, label)
	rig.st.click(label)
	rig.pump.wait(t, "online photo re-added to pool", func() bool { return wallpaperInRotationPool(d.wallpaper, spec) })
	if got := len(probe.fetches()); got != fetchesBefore {
		t.Errorf("re-adding cached online photo fetched %d URLs, want 0", got-fetchesBefore)
	}
	if _, err := os.Stat(galleryCachePath(dir, photos[0].ID)); err != nil {
		t.Errorf("cache file missing after re-add: %v", err)
	}
}

func TestOnlineGalleryChineseLabels(t *testing.T) {
	now := defaultSettingsNow()
	photos := make([]onlinePhoto, 12)
	for i := range photos {
		photos[i] = onlinePhoto{ID: strconv.Itoa(10 + i), Author: fmt.Sprintf("摄影师 %d", i+1)}
	}
	probe := &galleryProbe{}
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	listStarted := make(chan struct{})
	releaseList := make(chan struct{})
	fullStarted := make(chan struct{})
	releaseFull := make(chan struct{})
	var listCalls, fullCalls atomic.Int32
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) {
			probe.addList()
			if listCalls.Add(1) == 1 {
				close(listStarted)
				<-releaseList
				return nil, errors.New("offline")
			}
			return photos, nil
		},
		fetch: func(url string) ([]byte, error) {
			probe.addFetch(url)
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			if fullCalls.Add(1) == 1 {
				close(fullStarted)
				<-releaseFull
				return nil, errors.New("offline")
			}
			return full, nil
		},
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langZH, now)
	openBackgroundPage(rig.st)
	waitGallerySignal(t, listStarted, "catalog list fetch")
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{
		"在线图库", "从网络加载并缓存在本机的图片。", "正在加载图库…",
	}, rig.st.width, rig.st.height)
	if !hasLabel(rig.st.tt, "图片来自 Picsum") {
		t.Error("Chinese source credit missing while loading")
	}
	close(releaseList)
	rig.pump.wait(t, "catalog failure", func() bool { return g.snapshot().state == galleryFailed })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"无法加载在线图库。", "重试"}, rig.st.width, rig.st.height)
	if _, ok := rig.st.tt.Find("正在加载图库…"); ok {
		t.Error("Chinese error state still shows the loading label")
	}
	rig.st.click("重试")
	rig.pump.wait(t, "catalog loaded after retry", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"在线图库", "摄影：摄影师 1"}, rig.st.width, rig.st.height)
	scrollSubLabelFully(rig.st, "摄影：摄影师 12")
	if !hasLabel(rig.st.tt, "摄影：摄影师 12") || !hasLabel(rig.st.tt, "图片来自 Picsum") {
		t.Error("Chinese last tile or source credit missing after scrolling")
	}
	scrollSettingsToTop(rig.st, "在线图库")
	rig.pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == 12 })
	rig.st.frame()
	advanceReveal(rig.st, galleryRevealDuration+100*time.Millisecond)
	scrollSettingsToTop(rig.st, "在线图库")
	rig.st.click("摄影：摄影师 1")
	waitGallerySignal(t, fullStarted, "full image download")
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"正在下载…"}, rig.st.width, rig.st.height)
	close(releaseFull)
	rig.pump.wait(t, "download failure", func() bool { return g.snapshot().downloadErr })
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	assertSettingsLabelsInside(t, rig.st.tt, []string{"无法下载该图片。"}, rig.st.width, rig.st.height)
	rig.st.click("摄影：摄影师 1")
	spec := "online:" + photos[0].ID
	rig.pump.wait(t, "retry applied", func() bool { return rig.draft().wallpaper.Spec == spec })
	if len(rig.saved) != 0 {
		t.Errorf("saved before Save = %+v, want draft only", rig.saved)
	}
	rig.st.click("保存")
	if len(rig.saved) != 1 || rig.saved[0].Wallpapers[faceBackgroundFlip].Spec != spec {
		t.Errorf("saved after Chinese download = %+v, want %s", rig.saved, spec)
	}
	rig.st.frame()
	scrollSettingsToTop(rig.st, "在线图库")
	if _, ok := rig.st.tt.Find("无法下载该图片。"); ok {
		t.Error("Chinese download error still shown after retry succeeded")
	}
	if _, ok := rig.st.tt.Find("正在下载…"); ok {
		t.Error("Chinese downloading label still shown after download finished")
	}
	openBackgroundSection(rig.st)
	assertSettingsLabelsInside(t, rig.st.tt, []string{"背景图片", "在线图片"}, rig.st.width, rig.st.height)
	scrollSubLabelFully(rig.st, "无背景图")
	if _, ok := rig.st.tt.Find("未设置"); ok {
		t.Error("Chinese panel still shows 未设置 after choosing an online photo")
	}
}

func TestOnlineGalleryNilAndLazyStart(t *testing.T) {
	now := defaultSettingsNow()
	w := &widget{pinned: defaultPinned, face: faceFlip, lang: langEN, now: func(time.Time) time.Time { return now }}
	st := newSettingsTester(t, w, now)
	openBackgroundSection(st)
	assertSettingsLabelsInside(t, st.tt, []string{"Background", "No image"}, st.width, st.height)
	scrollSubLabelFully(st, "No background")
	scrollSubLabelFully(st, "Choose Image…")
	assertSettingsLabelsInside(t, st.tt, []string{"Choose Image…"}, st.width, st.height)
	openBackgroundPage(st)
	for _, label := range []string{"Online gallery", "Loading gallery…", "Photos from Picsum"} {
		if _, ok := st.tt.Find(label); ok {
			t.Errorf("nil gallery settings panel shows %q", label)
		}
	}
	probe := &galleryProbe{}
	photos := galleryPhotos(12)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	g := &onlineGallery{
		list:     func(page int) ([]onlinePhoto, error) { probe.addList(); return photos, nil },
		fetch:    func(url string) ([]byte, error) { probe.addFetch(url); return thumb, nil },
		cacheDir: t.TempDir(),
	}
	rig := newGalleryRig(t, g, langEN, now)
	rig.st.settle()
	rig.st.frame()
	if got := probe.listCount(); got != 0 {
		t.Errorf("catalog listed %d times before Background tab opened, want 0", got)
	}
	openBackgroundPage(rig.st)
	rig.pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	rig.st.frame()
	rig.st.frame()
	if got := probe.listCount(); got != 1 {
		t.Errorf("catalog listed %d times after first Background build, want 1", got)
	}
	reopened := newSettingsTester(t, rig.w, now)
	reopened.settle()
	reopened.frame()
	rig.pump.run()
	if got := probe.listCount(); got != 1 {
		t.Errorf("catalog listed %d times after reopening settings, want 1", got)
	}
}

func TestOnlineGalleryStaleResultsIgnored(t *testing.T) {
	g := &onlineGallery{
		list:  func(page int) ([]onlinePhoto, error) { return nil, nil },
		fetch: func(string) ([]byte, error) { return nil, nil },
	}
	epoch, page, ok := g.beginCatalog(false)
	if !ok || page != onlineGalleryStartPage {
		t.Fatal("first beginCatalog did not start a load")
	}
	if _, _, ok := g.beginCatalog(false); ok {
		t.Error("beginCatalog started another load while one is in flight")
	}
	if g.finishCatalog(epoch-1, galleryPhotos(3), nil) {
		t.Error("stale catalog result was accepted")
	}
	if !g.finishCatalog(epoch, nil, errors.New("offline")) {
		t.Error("current catalog failure was ignored")
	}
	if snap := g.snapshot(); snap.state != galleryFailed || len(snap.photos) != 0 {
		t.Errorf("after catalog failure: snapshot = %+v, want failed and empty", snap)
	}
	if _, _, ok := g.beginCatalog(false); ok {
		t.Error("beginCatalog without force refetched from the failed state")
	}
	retryEpoch, retryPage, ok := g.beginCatalog(true)
	if !ok || retryEpoch == epoch || retryPage != onlineGalleryStartPage {
		t.Fatalf("retry beginCatalog = (%d, %d, %v), want a fresh epoch for page %d", retryEpoch, retryPage, ok, onlineGalleryStartPage)
	}
	if g.finishCatalog(epoch, galleryPhotos(3), nil) {
		t.Error("stale catalog result from an earlier epoch was accepted")
	}
	if !g.finishCatalog(retryEpoch, galleryPhotos(12), nil) {
		t.Fatal("retry catalog result was ignored")
	}
	if snap := g.snapshot(); snap.state != galleryLoaded || len(snap.photos) != 12 {
		t.Errorf("after retry: state=%v photos=%d, want loaded with 12", snap.state, len(snap.photos))
	}
	thumbEpoch, fetch, ok := g.beginThumb("10")
	if !ok || fetch == nil {
		t.Fatal("beginThumb did not start a thumbnail fetch")
	}
	if _, _, ok := g.beginThumb("10"); ok {
		t.Error("beginThumb started a duplicate thumbnail fetch")
	}
	bmp, err := ui.DecodeBitmapScaled(testGalleryPNG(t, 8, 8, color.RGBA{R: 1, G: 2, B: 3, A: 255}), onlineThumbMaxSide)
	if err != nil {
		t.Fatal(err)
	}
	reloadEpoch, _, ok := g.beginCatalog(true)
	if !ok {
		t.Fatal("reload beginCatalog failed")
	}
	if g.finishThumb(thumbEpoch, "10", bmp, nil) {
		t.Error("stale thumbnail result from an earlier epoch was accepted")
	}
	if !g.finishCatalog(reloadEpoch, galleryPhotos(12), nil) {
		t.Fatal("reload catalog result was ignored")
	}
	if snap := g.snapshot(); snap.state != galleryLoaded || len(snap.thumbs) != 0 {
		t.Errorf("snapshot after stale thumb: state=%v thumbs=%d, want loaded with 0", snap.state, len(snap.thumbs))
	}
	g2 := &onlineGallery{fetch: func(string) ([]byte, error) { return nil, nil }}
	seq1, _, ok := g2.beginDownload("10")
	if !ok {
		t.Fatal("first beginDownload failed")
	}
	if _, _, ok := g2.beginDownload("10"); ok {
		t.Error("beginDownload restarted the same in-flight photo")
	}
	seq2, _, ok := g2.beginDownload("11")
	if !ok || seq2 == seq1 {
		t.Fatalf("second beginDownload = (%d, %v), want a new sequence", seq2, ok)
	}
	if g2.finishDownload(seq1, nil) {
		t.Error("stale download result was accepted")
	}
	if snap := g2.snapshot(); snap.downloading != "11" || snap.downloadErr {
		t.Errorf("after stale download: snapshot = %+v, want still downloading 11", snap)
	}
	if !g2.finishDownload(seq2, errors.New("offline")) {
		t.Fatal("current download result was ignored")
	}
	if snap := g2.snapshot(); snap.downloading != "" || !snap.downloadErr {
		t.Errorf("after current failure: snapshot = %+v, want idle with error", snap)
	}
}

func TestWallpaperOnlineSpecNormalizationAndPool(t *testing.T) {
	cases := map[string]string{
		"online:10":                "online:10",
		"  online:10  ":            "online:10",
		"online:":                  "",
		"online:abc":               "",
		"online:../../etc/passwd":  "",
		"online:12345678901234567": "",
		"online:1234567890123456":  "online:1234567890123456",
	}
	for in, want := range cases {
		if got := normalizeWallpaperSpec(in); got != want {
			t.Errorf("normalizeWallpaperSpec(%q) = %q, want %q", in, got, want)
		}
	}
	if !isStaticWallpaperSpec("online:10") || isDynamicWallpaperSpec("online:10") {
		t.Error("online:<id> must classify as a static wallpaper spec")
	}
	cfg := normalizeWallpaperConfig(wallpaperConfig{
		Mode:            wallpaperModeRotation,
		Spec:            "online:10",
		Pool:            []string{"online:10", " builtin:beach ", "online:nope", "online:10"},
		IntervalMinutes: 30,
	})
	if cfg.Mode != wallpaperModeRotation || !reflect.DeepEqual(cfg.Pool, []string{"online:10", "builtin:beach"}) || cfg.IntervalMinutes != 30 {
		t.Errorf("normalized online rotation config = %+v", cfg)
	}
	if !wallpaperInRotationPool(cfg, "online:10") || wallpaperInRotationPool(cfg, "online:11") {
		t.Error("wallpaperInRotationPool online membership mismatch")
	}
	base := time.Unix(0, 0)
	if got := resolveWallpaperSpec(cfg, base); got != "online:10" {
		t.Errorf("rotation bucket 0 = %q, want online:10", got)
	}
	if got := resolveWallpaperSpec(cfg, base.Add(30*time.Minute)); got != "builtin:beach" {
		t.Errorf("rotation bucket 1 = %q, want builtin:beach", got)
	}
	en := &widget{lang: langEN}
	zh := &widget{lang: langZH}
	if got := en.wallpaperName("online:10"); got != "Online photo" {
		t.Errorf("English online wallpaper name = %q, want Online photo", got)
	}
	if got := zh.wallpaperName("online:10"); got != "在线图片" {
		t.Errorf("Chinese online wallpaper name = %q, want 在线图片", got)
	}
	single := &widget{lang: langEN, wallpaper: singleWallpaper("online:10")}
	if got := single.backgroundStatusLabel(); got != "Online photo" {
		t.Errorf("single online status = %q, want Online photo", got)
	}
	rot := &widget{lang: langEN, wallpaper: cfg, now: func(time.Time) time.Time { return base }}
	if got := rot.backgroundStatusLabel(); got != "Rotating · Online photo" {
		t.Errorf("rotation online status = %q, want Rotating · Online photo", got)
	}
	prefsPath := filepath.Join(t.TempDir(), "settings.json")
	p := prefs{Face: faceClassic, Wallpapers: legacyFaceWallpapers(wallpaperConfig{Mode: wallpaperModeRotation, Spec: "online:10", Pool: []string{"online:10", "builtin:beach"}, IntervalMinutes: 15})}
	if err := savePrefs(prefsPath, p); err != nil {
		t.Fatal(err)
	}
	if got := loadPrefs(prefsPath).Wallpapers[faceBackgroundFlip]; !reflect.DeepEqual(got, normalizeWallpaperConfig(p.Wallpapers[faceBackgroundFlip])) {
		t.Errorf("online wallpaper prefs roundtrip = %+v, want %+v", got, normalizeWallpaperConfig(p.Wallpapers[faceBackgroundFlip]))
	}
	cacheDir := t.TempDir()
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	if err := writeGalleryCache(cacheDir, "10", full); err != nil {
		t.Fatal(err)
	}
	probe := &galleryProbe{}
	w := &widget{
		face:     faceFlip,
		lang:     langEN,
		now:      func(time.Time) time.Time { return base },
		saveLook: func(prefs) {},
		gallery: &onlineGallery{
			cacheDir: cacheDir,
			fetch:    func(url string) ([]byte, error) { probe.addFetch(url); return nil, errors.New("offline") },
		},
	}
	offline := normalizeWallpaperConfig(wallpaperConfig{Mode: wallpaperModeRotation, Pool: []string{"online:10", "builtin:beach"}, IntervalMinutes: 15})
	if !w.loadWallpaperConfig(offline) {
		t.Fatal("loadWallpaperConfig failed for rotation with cached online photo")
	}
	if bm := w.bitmapForWallpaper(resolveWallpaperSpec(w.wallpaper, base)); bm == nil {
		t.Fatal("cached online rotation bitmap is nil")
	}
	beach, _ := lookupBuiltinBackground("beach")
	if got := w.bitmapForWallpaper(resolveWallpaperSpec(w.wallpaper, base.Add(15*time.Minute))); got != beach.Bitmap {
		t.Error("rotation builtin bitmap does not match the beach preset")
	}
	img := renderWidgetImage(w, testSize, base)
	if c := pixelAt(img, 160, 10); !isBackgroundGreen(c) {
		t.Errorf("offline rotation render top pixel = %v, want cached green online photo", c)
	}
	if urls := probe.fetches(); len(urls) != 0 {
		t.Errorf("offline rotation restore fetched %v, want no network", urls)
	}
}

func TestOnlineGalleryDefaultsAndParsing(t *testing.T) {
	if onlineHTTPClient.Timeout != 15*time.Second {
		t.Errorf("HTTP timeout = %v, want 15s", onlineHTTPClient.Timeout)
	}
	if !strings.HasPrefix(onlineGalleryUserAgent, "global-clock/") || strings.ContainsAny(onlineGalleryUserAgent, "\r\n") {
		t.Errorf("User-Agent = %q, want a generic global-clock agent", onlineGalleryUserAgent)
	}
	if onlineGalleryListURL(11) != "https://picsum.photos/v2/list?page=11&limit=12" {
		t.Errorf("list URL page 11 = %q", onlineGalleryListURL(11))
	}
	if onlineGalleryListURL(12) != "https://picsum.photos/v2/list?page=12&limit=12" {
		t.Errorf("list URL page 12 = %q", onlineGalleryListURL(12))
	}
	if got := onlineThumbURL("42"); got != "https://picsum.photos/id/42/400/240" {
		t.Errorf("thumbnail URL = %q", got)
	}
	if got := onlineFullURL("42"); got != "https://picsum.photos/id/42/1600/1000" {
		t.Errorf("full URL = %q", got)
	}
	raw := `[{"id":"0","author":"Alejandro Escamilla","width":5000,"height":3333,"url":"https://unsplash.com/photos/x","download_url":"https://picsum.photos/id/0/5000/3333"},{"id":"../bad","author":"Skip"},{"id":"7","author":" Second "}]`
	got, err := parseOnlinePhotoList([]byte(raw))
	if err != nil {
		t.Fatalf("parseOnlinePhotoList: %v", err)
	}
	want := []onlinePhoto{{ID: "0", Author: "Alejandro Escamilla"}, {ID: "7", Author: "Second"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseOnlinePhotoList = %+v, want %+v", got, want)
	}
	if _, err := parseOnlinePhotoList([]byte("not json")); err == nil {
		t.Error("parseOnlinePhotoList accepted invalid JSON")
	}
	g := defaultOnlineGallery()
	if g.list == nil || g.fetch == nil {
		t.Error("defaultOnlineGallery is missing fetch functions")
	}
}

func TestLoadOnlineBackgroundKeepsBitmapWhenCacheWriteFails(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(blocker, "gallery")
	full := testGalleryPNG(t, 8, 8, color.RGBA{R: 20, G: 200, B: 90, A: 255})
	fetched := 0
	bmp, err := loadOnlineBackground(cacheDir, "7", func(url string) ([]byte, error) {
		fetched++
		return full, nil
	})
	if err != nil || bmp == nil {
		t.Fatalf("loadOnlineBackground with unwritable cache = %v, %v; want decoded bitmap", bmp, err)
	}
	if fetched != 1 {
		t.Errorf("fetch calls = %d, want 1", fetched)
	}
	if _, statErr := os.Stat(galleryCachePath(cacheDir, "7")); statErr == nil {
		t.Error("cache file exists under blocked path")
	}
}

func TestOnlineCacheGalleryEntriesThumbAndDelete(t *testing.T) {
	dir := t.TempDir()
	for i, id := range []string{"10", "11", "12"} {
		data := testGalleryPNG(t, 24, 16, color.RGBA{R: uint8(30 + i*60), G: 180, B: uint8(200 - i*50), A: 255})
		if err := writeGalleryCache(dir, id, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &onlineGallery{
		cacheDir: dir,
		fetch:    func(url string) ([]byte, error) { return nil, errors.New("offline") },
	}
	entries := g.cachedPhotos()
	if len(entries) != 3 {
		t.Fatalf("cachedPhotos len = %d, want 3", len(entries))
	}
	for i, wantID := range []string{"10", "11", "12"} {
		if entries[i].ID != wantID || entries[i].Path != galleryCachePath(dir, wantID) {
			t.Errorf("cachedPhotos[%d] = %+v, want id %s path %s", i, entries[i], wantID, galleryCachePath(dir, wantID))
		}
	}
	bmp10 := g.cacheThumb("10")
	if bmp10 == nil {
		t.Fatal("cacheThumb(10) = nil, want decoded image")
	}
	if again := g.cacheThumb("10"); again != bmp10 {
		t.Error("cacheThumb(10) decoded again instead of returning cached bitmap")
	}
	if g.cacheThumb("10x") != nil || g.cacheThumb("999") != nil {
		t.Error("cacheThumb returned an image for an invalid or missing id")
	}
	corrupt := filepath.Join(dir, "13.img")
	if err := os.WriteFile(corrupt, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	if g.cacheThumb("13") != nil {
		t.Error("cacheThumb decoded a corrupt cache file")
	}
	if err := os.Remove(corrupt); err != nil {
		t.Fatal(err)
	}
	if removed, err := g.deleteCachedPhoto("10", map[string]bool{"10": true}); removed || err != nil {
		t.Errorf("deleteCachedPhoto protected 10 = (%v, %v), want (false, nil)", removed, err)
	}
	if _, err := os.Stat(galleryCachePath(dir, "10")); err != nil {
		t.Errorf("protected cache file 10 removed: %v", err)
	}
	if removed, err := g.deleteCachedPhoto("11", nil); !removed || err != nil {
		t.Errorf("deleteCachedPhoto 11 = (%v, %v), want (true, nil)", removed, err)
	}
	if _, err := os.Stat(galleryCachePath(dir, "11")); !os.IsNotExist(err) {
		t.Errorf("deleted cache file 11 still exists: %v", err)
	}
	if g.cacheThumb("11") != nil {
		t.Error("cacheThumb(11) still returned a bitmap after deletion")
	}
	if snap := g.snapshot(); snap.removedID != "11" {
		t.Errorf("snapshot removedID = %q, want 11", snap.removedID)
	}
	if got := g.cachedPhotos(); len(got) != 2 {
		t.Errorf("cachedPhotos after delete len = %d, want 2", len(got))
	}
	seqA, _, ok := g.beginDownload("10")
	if !ok {
		t.Fatal("beginDownload(10) failed")
	}
	seqB, _, ok := g.beginDownload("12")
	if !ok {
		t.Fatal("beginDownload(12) failed")
	}
	for _, id := range []string{"10", "12"} {
		if removed, err := g.deleteCachedPhoto(id, nil); removed || err != nil {
			t.Errorf("deleteCachedPhoto in-flight %s = (%v, %v), want (false, nil)", id, removed, err)
		}
		if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
			t.Errorf("in-flight cache file %s removed: %v", id, err)
		}
	}
	if g.finishDownload(seqA, nil) {
		t.Error("stale finishDownload accepted as current")
	}
	if removed, err := g.deleteCachedPhoto("10", nil); !removed || err != nil {
		t.Errorf("deleteCachedPhoto 10 after stale download finished = (%v, %v), want (true, nil)", removed, err)
	}
	if removed, err := g.deleteCachedPhoto("12", nil); removed || err != nil {
		t.Errorf("deleteCachedPhoto current in-flight 12 = (%v, %v), want (false, nil)", removed, err)
	}
	if !g.finishDownload(seqB, nil) {
		t.Error("current finishDownload rejected")
	}
	if removed, err := g.deleteCachedPhoto("12", nil); !removed || err != nil {
		t.Errorf("deleteCachedPhoto 12 after finish = (%v, %v), want (true, nil)", removed, err)
	}
	for _, id := range []string{"10", "11", "12"} {
		data := testGalleryPNG(t, 12, 8, color.RGBA{R: 90, G: 40, B: 160, A: 255})
		if err := writeGalleryCache(dir, id, data); err != nil {
			t.Fatal(err)
		}
	}
	b10 := g.cacheThumb("10")
	if b10 == nil || g.cacheThumb("11") == nil || g.cacheThumb("12") == nil {
		t.Fatal("cacheThumb failed after cached files were rewritten")
	}
	removed, err := g.clearOnlineCache(map[string]bool{"10": true})
	if err != nil || removed != 2 {
		t.Fatalf("clearOnlineCache keep 10 = (%d, %v), want (2, nil)", removed, err)
	}
	if g.cacheThumb("10") != b10 {
		t.Error("kept image thumb lost after clearing unrelated cache files")
	}
	if g.cacheThumb("11") != nil || g.cacheThumb("12") != nil {
		t.Error("cleared image thumbs still returned from cache map")
	}
	if snap := g.snapshot(); snap.cacheNotice != 2 || snap.removedID != "" {
		t.Errorf("snapshot after clear = notice %d removedID %q, want notice 2 and no removedID", snap.cacheNotice, snap.removedID)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "notes.txt")); err != nil || string(data) != "keep" {
		t.Errorf("unrelated cache dir file changed: %q, %v", data, err)
	}
}

func TestOnlineGalleryKeepsTextPlacement(t *testing.T) {
	now := defaultSettingsNow()
	photos := galleryPhotos(2)
	thumb := testGalleryPNG(t, 20, 14, color.RGBA{R: 20, G: 60, B: 220, A: 255})
	full := testGalleryPNG(t, 32, 20, color.RGBA{R: 0, G: 200, B: 0, A: 255})
	g := &onlineGallery{
		list: func(page int) ([]onlinePhoto, error) { return photos, nil },
		fetch: func(url string) ([]byte, error) {
			if strings.HasSuffix(url, "/400/240") {
				return thumb, nil
			}
			return full, nil
		},
		cacheDir: t.TempDir(),
	}
	pump := &testMainPump{}
	w := &widget{
		pinned:     defaultPinned,
		face:       faceScript,
		lang:       langEN,
		now:        func(time.Time) time.Time { return now },
		gallery:    g,
		wallpapers: defaultFaceWallpapers(),
		onMain:     pump.post,
		refresh:    func() {},
	}
	st := newSettingsTester(t, w, now)
	openBackgroundSection(st)
	st.frame()
	pump.wait(t, "catalog loaded", func() bool { return g.snapshot().state == galleryLoaded })
	st.frame()
	pump.wait(t, "thumbnails loaded", func() bool { return len(g.snapshot().thumbs) == len(photos) })
	st.frame()
	scrollSubLabelFully(st, "Inside text")
	st.click("Inside text")
	st.frame()
	d := faceDraftForTest(st)
	if d.wallpaper.Placement != wallpaperPlacementText {
		t.Fatalf("placement after choosing text = %q, want text", d.wallpaper.Placement)
	}
	advanceReveal(st, galleryRevealDuration+100*time.Millisecond)
	scrollSubLabelFully(st, "Online gallery")
	label := w.lang.trf("settings_background_online_by_fmt", photos[0].Author)
	scrollSubLabelFully(st, label)
	st.click(label)
	spec := "online:" + photos[0].ID
	pump.wait(t, "online background applied", func() bool { return d.wallpaper.Spec == spec })
	if d.wallpaper.Placement != wallpaperPlacementText {
		t.Errorf("placement after online pick = %q, want text", d.wallpaper.Placement)
	}
}
