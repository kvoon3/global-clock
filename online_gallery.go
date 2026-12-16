package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	onlineGalleryPrefix    = "online:"
	onlineGalleryStartPage = 11
	onlineGalleryPageSize  = 12
	onlineGalleryUserAgent = "global-clock/" + appVersion
	onlineImageMaxBytes    = 32 << 20
	onlineThumbMaxSide     = 240
	onlinePhotoMaxSide     = 1600
	onlinePhotoIDMaxLen    = 16
	galleryRevealDuration  = 600 * time.Millisecond
	gallerySweepPeriod     = 1200 * time.Millisecond
)

var onlineHTTPClient = &http.Client{Timeout: 15 * time.Second}

type onlinePhoto struct {
	ID     string `json:"id"`
	Author string `json:"author"`
}

type galleryState int

const (
	galleryIdle galleryState = iota
	galleryLoading
	galleryLoaded
	galleryFailed
)

type onlineGallery struct {
	mu            sync.Mutex
	state         galleryState
	epoch         int
	thumbEpoch    int
	page          int
	pendingPage   int
	pendingAppend bool
	loadingMore   bool
	loadMoreErr   bool
	atEnd         bool
	photos        []onlinePhoto
	thumbs        map[string]*ui.Bitmap
	savedThumbs   map[string]*ui.Bitmap
	thumbBusy     map[string]bool
	thumbFailed   map[string]bool
	reveals       map[string]time.Time
	downloading   string
	downloadSeq   int
	downloads     map[int]string
	downloadErr   bool
	cacheThumbs   map[string]*ui.Bitmap
	cacheRemoved  string
	cacheNotice   int
	cacheNoticeOn bool
	list          func(page int) ([]onlinePhoto, error)
	fetch         func(url string) ([]byte, error)
	cacheDir      string
}

type gallerySnapshot struct {
	state       galleryState
	page        int
	atEnd       bool
	loadingMore bool
	loadMoreErr bool
	photos      []onlinePhoto
	thumbs      map[string]*ui.Bitmap
	downloading string
	downloadErr bool
	cacheNotice int
	removedID   string
}

type cachedOnlinePhoto struct {
	ID   string
	Path string
}

func defaultGalleryCacheDir() string {
	for _, name := range []mygo.PathName{mygo.PathCache, mygo.PathUserData} {
		if dir, err := mygo.App.Path(name); err == nil && dir != "" {
			return filepath.Join(dir, "gallery")
		}
	}
	return ""
}

func defaultOnlineGallery() *onlineGallery {
	return &onlineGallery{
		list:     fetchOnlinePhotoList,
		fetch:    fetchOnlinePhotoImage,
		cacheDir: defaultGalleryCacheDir(),
	}
}

func onlineGet(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", onlineGalleryUserAgent)
	resp, err := onlineHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("online gallery: GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, onlineImageMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > onlineImageMaxBytes {
		return nil, fmt.Errorf("online gallery: GET %s: response too large", url)
	}
	return data, nil
}

func onlineGalleryListURL(page int) string {
	return fmt.Sprintf("https://picsum.photos/v2/list?page=%d&limit=%d", page, onlineGalleryPageSize)
}

func fetchOnlinePhotoList(page int) ([]onlinePhoto, error) {
	data, err := onlineGet(onlineGalleryListURL(page))
	if err != nil {
		return nil, err
	}
	return parseOnlinePhotoList(data)
}

func parseOnlinePhotoList(data []byte) ([]onlinePhoto, error) {
	var items []onlinePhoto
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	photos := make([]onlinePhoto, 0, len(items))
	for _, item := range items {
		id := strings.TrimSpace(item.ID)
		if !isOnlinePhotoID(id) {
			continue
		}
		photos = append(photos, onlinePhoto{ID: id, Author: strings.TrimSpace(item.Author)})
	}
	return photos, nil
}

func fetchOnlinePhotoImage(url string) ([]byte, error) {
	return onlineGet(url)
}

func onlineThumbURL(id string) string {
	return "https://picsum.photos/id/" + id + "/400/240"
}

func onlineFullURL(id string) string {
	return "https://picsum.photos/id/" + id + "/1600/1000"
}

func isOnlinePhotoID(id string) bool {
	if id == "" || len(id) > onlinePhotoIDMaxLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
	}
	return true
}

func onlinePhotoID(spec string) (string, bool) {
	id, ok := strings.CutPrefix(strings.TrimSpace(spec), onlineGalleryPrefix)
	if !ok || !isOnlinePhotoID(id) {
		return "", false
	}
	return id, true
}

func galleryCachePath(cacheDir, id string) string {
	return filepath.Join(cacheDir, id+".img")
}

func writeGalleryCache(cacheDir, id string, data []byte) error {
	if cacheDir == "" || !isOnlinePhotoID(id) {
		return errors.New("online gallery: cache directory unavailable")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(cacheDir, ".gallery-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, galleryCachePath(cacheDir, id)); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

func loadOnlineBackground(cacheDir, id string, fetch func(string) ([]byte, error)) (*ui.Bitmap, error) {
	if cacheDir == "" {
		cacheDir = defaultGalleryCacheDir()
	}
	if cacheDir != "" {
		if data, err := os.ReadFile(galleryCachePath(cacheDir, id)); err == nil {
			if bmp, err := ui.DecodeBitmapScaled(data, onlinePhotoMaxSide); err == nil {
				return bmp, nil
			}
		}
	}
	if fetch == nil {
		return nil, errors.New("online gallery: no downloader")
	}
	data, err := fetch(onlineFullURL(id))
	if err != nil {
		return nil, err
	}
	bmp, err := ui.DecodeBitmapScaled(data, onlinePhotoMaxSide)
	if err != nil {
		return nil, err
	}
	if cacheDir != "" {
		_ = writeGalleryCache(cacheDir, id, data)
	}
	return bmp, nil
}

func readOnlineBackground(cacheDir, spec string) (*ui.Bitmap, error) {
	id, ok := onlinePhotoID(spec)
	if !ok {
		return nil, fmt.Errorf("invalid online background %q", spec)
	}
	if cacheDir == "" {
		cacheDir = defaultGalleryCacheDir()
	}
	if cacheDir == "" {
		return nil, errors.New("online gallery: cache directory unavailable")
	}
	data, err := os.ReadFile(galleryCachePath(cacheDir, id))
	if err != nil {
		return nil, err
	}
	return ui.DecodeBitmapScaled(data, onlinePhotoMaxSide)
}

func (g *onlineGallery) cacheDirectory() string {
	if g == nil {
		return ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cacheDir
}

func (g *onlineGallery) snapshot() gallerySnapshot {
	if g == nil {
		return gallerySnapshot{cacheNotice: -1}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	thumbs := make(map[string]*ui.Bitmap, len(g.thumbs))
	for id, bmp := range g.thumbs {
		thumbs[id] = bmp
	}
	page := g.page
	if g.state == galleryLoading && g.pendingPage != 0 {
		page = g.pendingPage
	}
	if page == 0 {
		page = onlineGalleryStartPage
	}
	notice := -1
	if g.cacheNoticeOn {
		notice = g.cacheNotice
	}
	return gallerySnapshot{
		state:       g.state,
		page:        page,
		atEnd:       g.atEnd,
		loadingMore: g.loadingMore,
		loadMoreErr: g.loadMoreErr,
		photos:      append([]onlinePhoto(nil), g.photos...),
		thumbs:      thumbs,
		downloading: g.downloading,
		downloadErr: g.downloadErr,
		cacheNotice: notice,
		removedID:   g.cacheRemoved,
	}
}

func (g *onlineGallery) currentPageLocked() int {
	if g.pendingPage != 0 {
		return g.pendingPage
	}
	if g.page != 0 {
		return g.page
	}
	return onlineGalleryStartPage
}

func (g *onlineGallery) beginPageLocked(page int, force bool) (int, bool) {
	if g.state == galleryLoading || g.loadingMore || (g.state != galleryIdle && !force) {
		return 0, false
	}
	g.epoch++
	g.thumbEpoch++
	g.state = galleryLoading
	g.pendingPage = page
	g.pendingAppend = false
	g.loadingMore = false
	g.loadMoreErr = false
	g.atEnd = false
	g.savedThumbs = g.thumbs
	g.thumbs = map[string]*ui.Bitmap{}
	g.thumbBusy = map[string]bool{}
	g.thumbFailed = map[string]bool{}
	g.cacheNoticeOn = false
	g.cacheRemoved = ""
	return g.epoch, true
}

func (g *onlineGallery) beginCatalog(force bool) (int, int, bool) {
	if g == nil || g.list == nil {
		return 0, 0, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	page := g.currentPageLocked()
	epoch, ok := g.beginPageLocked(page, force)
	if !ok {
		return 0, 0, false
	}
	return epoch, page, true
}

func (g *onlineGallery) beginNextPageLocked(retry bool) (int, int, bool) {
	if g == nil || g.list == nil {
		return 0, 0, false
	}
	if g.state != galleryLoaded || g.loadingMore || g.pendingAppend || g.atEnd {
		return 0, 0, false
	}
	if g.loadMoreErr && !retry {
		return 0, 0, false
	}
	page := g.page + 1
	if g.page == 0 {
		page = onlineGalleryStartPage
	}
	g.epoch++
	g.pendingPage = page
	g.pendingAppend = true
	g.loadingMore = true
	g.loadMoreErr = false
	return g.epoch, page, true
}

func (g *onlineGallery) beginNextPage() (int, int, bool) {
	if g == nil {
		return 0, 0, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.beginNextPageLocked(false)
}

func (g *onlineGallery) retryNextPage() (int, int, bool) {
	if g == nil {
		return 0, 0, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.beginNextPageLocked(true)
}

func photoIDInList(photos []onlinePhoto, id string) bool {
	for _, p := range photos {
		if p.ID == id {
			return true
		}
	}
	return false
}

func (g *onlineGallery) finishCatalog(epoch int, photos []onlinePhoto, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if epoch != g.epoch {
		return false
	}
	if g.pendingAppend {
		if g.state != galleryLoaded || !g.loadingMore {
			return false
		}
		g.loadingMore = false
		g.pendingAppend = false
		target := g.pendingPage
		g.pendingPage = 0
		if err != nil {
			g.loadMoreErr = true
			return true
		}
		if len(photos) == 0 {
			g.atEnd = true
			return true
		}
		added := 0
		for _, p := range photos {
			if !photoIDInList(g.photos, p.ID) {
				g.photos = append(g.photos, p)
				added++
			}
		}
		g.page = target
		g.loadMoreErr = false
		if added == 0 {
			g.atEnd = true
		}
		return true
	}
	if g.state != galleryLoading {
		return false
	}
	target := g.pendingPage
	if err != nil {
		g.state = galleryFailed
		g.atEnd = false
		g.savedThumbs = nil
		g.pendingPage = 0
		return true
	}
	if len(photos) > 0 {
		g.state = galleryLoaded
		g.page = target
		g.pendingPage = 0
		g.photos = photos
		g.atEnd = false
		g.savedThumbs = nil
		g.reveals = map[string]time.Time{}
		return true
	}
	if g.savedThumbs != nil {
		g.thumbs = g.savedThumbs
		g.savedThumbs = nil
	} else if g.thumbs == nil {
		g.thumbs = map[string]*ui.Bitmap{}
	}
	g.state = galleryLoaded
	if g.page == 0 {
		g.page = target
	}
	g.atEnd = target >= g.page
	g.pendingPage = 0
	return true
}

func (g *onlineGallery) beginThumb(id string) (int, func(string) ([]byte, error), bool) {
	if g == nil || g.fetch == nil {
		return 0, nil, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state != galleryLoaded || g.thumbFailed[id] || g.thumbBusy[id] {
		return 0, nil, false
	}
	if _, ok := g.thumbs[id]; ok {
		return 0, nil, false
	}
	if g.thumbBusy == nil {
		g.thumbBusy = map[string]bool{}
	}
	g.thumbBusy[id] = true
	return g.thumbEpoch, g.fetch, true
}

func (g *onlineGallery) finishThumb(epoch int, id string, bmp *ui.Bitmap, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if epoch != g.thumbEpoch || g.state != galleryLoaded {
		return false
	}
	delete(g.thumbBusy, id)
	if err != nil || bmp == nil {
		if g.thumbFailed == nil {
			g.thumbFailed = map[string]bool{}
		}
		g.thumbFailed[id] = true
		return true
	}
	if g.thumbs == nil {
		g.thumbs = map[string]*ui.Bitmap{}
	}
	g.thumbs[id] = bmp
	return true
}

func (g *onlineGallery) thumbInFlight(id string) bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.state == galleryLoaded && g.thumbBusy[id]
}

func (g *onlineGallery) revealProgress(id string, now time.Time) float32 {
	if g == nil {
		return 1
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.thumbs[id] == nil {
		return 1
	}
	if g.reveals == nil {
		g.reveals = map[string]time.Time{}
	}
	start, ok := g.reveals[id]
	if !ok {
		g.reveals[id] = now
		return 0
	}
	elapsed := now.Sub(start)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= galleryRevealDuration {
		return 1
	}
	return float32(elapsed) / float32(galleryRevealDuration)
}

func (g *onlineGallery) beginDownload(id string) (int, func(string) ([]byte, error), bool) {
	if g == nil || g.fetch == nil {
		return 0, nil, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.downloading == id {
		return 0, nil, false
	}
	g.downloadSeq++
	if g.downloads == nil {
		g.downloads = map[int]string{}
	}
	g.downloads[g.downloadSeq] = id
	g.downloading = id
	g.downloadErr = false
	g.cacheNoticeOn = false
	return g.downloadSeq, g.fetch, true
}

func (g *onlineGallery) finishDownload(seq int, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.downloads, seq)
	if seq != g.downloadSeq {
		return false
	}
	g.downloading = ""
	g.downloadErr = err != nil
	return true
}

func (g *onlineGallery) inFlightDownloadIDs() map[string]bool {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]bool{}
	if g.downloading != "" {
		out[g.downloading] = true
	}
	for _, id := range g.downloads {
		if id != "" {
			out[id] = true
		}
	}
	return out
}

func (g *onlineGallery) resetCacheNotice() {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.cacheNoticeOn = false
	g.mu.Unlock()
}

func cachedOnlineIDsIn(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		id, ok := strings.CutSuffix(entry.Name(), ".img")
		if !ok || !isOnlinePhotoID(id) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (g *onlineGallery) cachedOnlineIDs() []string {
	return cachedOnlineIDsIn(g.cacheDirectory())
}

func (g *onlineGallery) cachedOnlineCount() int {
	return len(g.cachedOnlineIDs())
}

func (g *onlineGallery) cachedPhotos() []cachedOnlinePhoto {
	dir := g.cacheDirectory()
	if dir == "" {
		return nil
	}
	ids := cachedOnlineIDsIn(dir)
	out := make([]cachedOnlinePhoto, 0, len(ids))
	for _, id := range ids {
		out = append(out, cachedOnlinePhoto{ID: id, Path: galleryCachePath(dir, id)})
	}
	return out
}

func (g *onlineGallery) cacheThumb(id string) *ui.Bitmap {
	if g == nil || !isOnlinePhotoID(id) {
		return nil
	}
	dir := g.cacheDirectory()
	if dir == "" {
		return nil
	}
	g.mu.Lock()
	if bmp, ok := g.cacheThumbs[id]; ok && bmp != nil {
		g.mu.Unlock()
		return bmp
	}
	g.mu.Unlock()
	data, err := os.ReadFile(galleryCachePath(dir, id))
	if err != nil {
		return nil
	}
	bmp, err := ui.DecodeBitmapScaled(data, 320)
	if err != nil || bmp == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, err := os.Stat(galleryCachePath(dir, id)); err != nil {
		return nil
	}
	if g.cacheThumbs == nil {
		g.cacheThumbs = map[string]*ui.Bitmap{}
	}
	if existing := g.cacheThumbs[id]; existing != nil {
		return existing
	}
	g.cacheThumbs[id] = bmp
	return bmp
}

func (g *onlineGallery) resetCacheRemovedNotice() {
	if g == nil {
		return
	}
	g.mu.Lock()
	g.cacheRemoved = ""
	g.mu.Unlock()
}

func (g *onlineGallery) deleteCachedPhoto(id string, keep map[string]bool) (bool, error) {
	if g == nil || !isOnlinePhotoID(id) {
		return false, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if keep[id] || g.downloading == id {
		return false, nil
	}
	for _, inFlight := range g.downloads {
		if inFlight == id {
			return false, nil
		}
	}
	if g.cacheDir == "" {
		return false, nil
	}
	err := os.Remove(galleryCachePath(g.cacheDir, id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	delete(g.cacheThumbs, id)
	g.cacheRemoved = id
	g.cacheNoticeOn = false
	return true, nil
}

func clearOnlineCacheIn(dir string, keep map[string]bool) (int, error) {
	removed := 0
	var firstErr error
	for _, id := range cachedOnlineIDsIn(dir) {
		if keep[id] {
			continue
		}
		if err := os.Remove(galleryCachePath(dir, id)); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		removed++
	}
	return removed, firstErr
}

func (g *onlineGallery) clearOnlineCache(keep map[string]bool) (int, error) {
	if g == nil {
		return 0, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	removed, err := clearOnlineCacheIn(g.cacheDir, keep)
	for id := range g.cacheThumbs {
		if keep[id] {
			continue
		}
		if _, statErr := os.Stat(galleryCachePath(g.cacheDir, id)); statErr != nil {
			delete(g.cacheThumbs, id)
		}
	}
	g.cacheRemoved = ""
	g.cacheNotice = removed
	g.cacheNoticeOn = true
	return removed, err
}

func (w *widget) startGalleryCatalog(force bool) bool {
	g := w.gallery
	epoch, page, ok := g.beginCatalog(force)
	if !ok {
		return false
	}
	w.fetchGalleryPage(epoch, page)
	return true
}

func (w *widget) fetchGalleryPage(epoch, page int) {
	g := w.gallery
	list := g.list
	go func() {
		photos, err := list(page)
		w.runOnMain(func() {
			if g.finishCatalog(epoch, photos, err) {
				w.refreshSettings()
			}
		})
	}()
}

func (w *widget) retryGallery() {
	g := w.gallery
	if g == nil {
		return
	}
	snap := g.snapshot()
	if snap.state == galleryLoaded && snap.loadMoreErr {
		epoch, page, ok := g.retryNextPage()
		if !ok {
			return
		}
		w.refreshSettings()
		w.fetchGalleryPage(epoch, page)
		return
	}
	if w.startGalleryCatalog(true) {
		w.refreshSettings()
	}
}

func (w *widget) loadMoreGallery() {
	g := w.gallery
	if g == nil {
		return
	}
	epoch, page, ok := g.beginNextPage()
	if !ok {
		return
	}
	w.refreshSettings()
	w.fetchGalleryPage(epoch, page)
}

func (w *widget) requestGalleryThumb(id string) {
	g := w.gallery
	epoch, fetch, ok := g.beginThumb(id)
	if !ok {
		return
	}
	go func() {
		var bmp *ui.Bitmap
		data, err := fetch(onlineThumbURL(id))
		if err == nil {
			bmp, err = ui.DecodeBitmapScaled(data, onlineThumbMaxSide)
		}
		w.runOnMain(func() {
			if g.finishThumb(epoch, id, bmp, err) {
				w.refreshSettings()
			}
		})
	}()
}

func (w *widget) selectOnlinePhoto(id string) {
	if !isOnlinePhotoID(id) {
		return
	}
	spec := onlineGalleryPrefix + id
	g := w.gallery
	if w.wallpaper.Mode == wallpaperModeRotation && wallpaperInRotationPool(w.wallpaper, spec) {
		g.resetCacheNotice()
		w.toggleRotationItem(spec)
		return
	}
	if w.wallpaper.Mode == wallpaperModeSingle && w.wallpaper.Spec == spec && w.background != nil && !w.backgroundErr {
		return
	}
	seq, fetch, ok := g.beginDownload(id)
	if !ok {
		return
	}
	cacheDir := g.cacheDirectory()
	w.refreshSettings()
	go func() {
		bmp, err := loadOnlineBackground(cacheDir, id, fetch)
		w.runOnMain(func() {
			if !g.finishDownload(seq, err) {
				return
			}
			if err != nil {
				w.refreshSettings()
				return
			}
			w.applyOnlineBackground(id, bmp)
		})
	}()
}

func (w *widget) applyOnlineBackground(id string, bmp *ui.Bitmap) {
	spec := onlineGalleryPrefix + id
	if w.backgroundCache == nil {
		w.backgroundCache = make(map[string]*ui.Bitmap)
	}
	w.backgroundCache[spec] = bmp
	if w.wallpaper.Mode == wallpaperModeRotation {
		w.toggleRotationItem(spec)
		return
	}
	w.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: spec}
	w.background = bmp
	w.backgroundSpec = spec
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
}

func addWallpaperOnlineIDs(keep map[string]bool, cfg wallpaperConfig) {
	if cfg.Mode == wallpaperModeRotation {
		for _, spec := range cfg.Pool {
			if id, ok := onlinePhotoID(spec); ok {
				keep[id] = true
			}
		}
		return
	}
	if id, ok := onlinePhotoID(cfg.Spec); ok {
		keep[id] = true
	}
}

func (w *widget) inUseOnlineIDs() map[string]bool {
	keep := map[string]bool{}
	for _, cfg := range w.snapshotWallpapers() {
		addWallpaperOnlineIDs(keep, cfg)
	}
	if s := w.currentSettings(); s != nil && s.w == w {
		for _, cfg := range s.baseline.Wallpapers {
			addWallpaperOnlineIDs(keep, cfg)
		}
		if s.base != nil {
			for _, cfg := range s.base.snapshotWallpapers() {
				addWallpaperOnlineIDs(keep, cfg)
			}
		}
	}
	if w.gallery != nil {
		if snap := w.gallery.snapshot(); snap.downloading != "" {
			keep[snap.downloading] = true
		}
		for id := range w.gallery.inFlightDownloadIDs() {
			keep[id] = true
		}
	}
	return keep
}

func (w *widget) clearGalleryCache() {
	g := w.gallery
	if g == nil {
		return
	}
	keep := w.inUseOnlineIDs()
	_, _ = g.clearOnlineCache(keep)
	for spec := range w.backgroundCache {
		id, ok := onlinePhotoID(spec)
		if ok && !keep[id] {
			delete(w.backgroundCache, spec)
		}
	}
	w.refreshSettings()
}

func (w *widget) deleteCachedPhoto(id string) {
	g := w.gallery
	if g == nil || !isOnlinePhotoID(id) {
		return
	}
	keep := w.inUseOnlineIDs()
	if keep[id] {
		return
	}
	removed, _ := g.deleteCachedPhoto(id, keep)
	if removed {
		spec := onlineGalleryPrefix + id
		delete(w.backgroundCache, spec)
		if s := w.currentSettings(); s != nil && s.base != nil {
			delete(s.base.backgroundCache, spec)
		}
	}
	w.refreshSettings()
}
