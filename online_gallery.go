package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	onlineGalleryPrefix    = "online:"
	onlineGalleryListURL   = "https://picsum.photos/v2/list?page=11&limit=12"
	onlineGalleryUserAgent = "global-clock/" + appVersion
	onlineImageMaxBytes    = 32 << 20
	onlineThumbMaxSide     = 240
	onlinePhotoMaxSide     = 1600
	onlinePhotoIDMaxLen    = 16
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
	mu          sync.Mutex
	state       galleryState
	epoch       int
	photos      []onlinePhoto
	thumbs      map[string]*ui.Bitmap
	thumbBusy   map[string]bool
	thumbFailed map[string]bool
	downloading string
	downloadSeq int
	downloadErr bool
	list        func() ([]onlinePhoto, error)
	fetch       func(url string) ([]byte, error)
	cacheDir    string
}

type gallerySnapshot struct {
	state       galleryState
	photos      []onlinePhoto
	thumbs      map[string]*ui.Bitmap
	downloading string
	downloadErr bool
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

func fetchOnlinePhotoList() ([]onlinePhoto, error) {
	data, err := onlineGet(onlineGalleryListURL)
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
	if err := writeGalleryCache(cacheDir, id, data); err != nil {
		return nil, err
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

func (g *onlineGallery) snapshot() gallerySnapshot {
	if g == nil {
		return gallerySnapshot{}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	thumbs := make(map[string]*ui.Bitmap, len(g.thumbs))
	for id, bmp := range g.thumbs {
		thumbs[id] = bmp
	}
	return gallerySnapshot{
		state:       g.state,
		photos:      append([]onlinePhoto(nil), g.photos...),
		thumbs:      thumbs,
		downloading: g.downloading,
		downloadErr: g.downloadErr,
	}
}

func (g *onlineGallery) beginCatalog(force bool) (int, bool) {
	if g == nil || g.list == nil {
		return 0, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state == galleryLoading || (g.state != galleryIdle && !force) {
		return 0, false
	}
	g.epoch++
	g.state = galleryLoading
	g.photos = nil
	g.thumbs = map[string]*ui.Bitmap{}
	g.thumbBusy = map[string]bool{}
	g.thumbFailed = map[string]bool{}
	g.downloadSeq++
	g.downloading = ""
	g.downloadErr = false
	return g.epoch, true
}

func (g *onlineGallery) finishCatalog(epoch int, photos []onlinePhoto, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if epoch != g.epoch || g.state != galleryLoading {
		return false
	}
	if err != nil || len(photos) == 0 {
		g.state = galleryFailed
		g.photos = nil
		return true
	}
	g.state = galleryLoaded
	g.photos = photos
	return true
}

func (g *onlineGallery) beginThumb(id string) (int, func(string) ([]byte, error), bool) {
	if g == nil || g.fetch == nil {
		return 0, nil, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.state != galleryLoaded || g.thumbs[id] != nil || g.thumbBusy[id] || g.thumbFailed[id] {
		return 0, nil, false
	}
	if g.thumbBusy == nil {
		g.thumbBusy = map[string]bool{}
	}
	g.thumbBusy[id] = true
	return g.epoch, g.fetch, true
}

func (g *onlineGallery) finishThumb(epoch int, id string, bmp *ui.Bitmap, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if epoch != g.epoch || g.state != galleryLoaded {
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
	g.downloading = id
	g.downloadErr = false
	return g.downloadSeq, g.fetch, true
}

func (g *onlineGallery) finishDownload(seq int, err error) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if seq != g.downloadSeq {
		return false
	}
	g.downloading = ""
	g.downloadErr = err != nil
	return true
}

func (w *widget) startGalleryCatalog(force bool) {
	g := w.gallery
	epoch, ok := g.beginCatalog(force)
	if !ok {
		return
	}
	list := g.list
	go func() {
		photos, err := list()
		w.runOnMain(func() {
			if g.finishCatalog(epoch, photos, err) {
				w.refreshSettings()
			}
		})
	}()
}

func (w *widget) retryGallery() {
	w.startGalleryCatalog(true)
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
	if w.wallpaper.Mode == wallpaperModeRotation && wallpaperInRotationPool(w.wallpaper, spec) {
		w.toggleRotationItem(spec)
		return
	}
	if w.wallpaper.Mode == wallpaperModeSingle && w.wallpaper.Spec == spec && w.background != nil && !w.backgroundErr {
		return
	}
	g := w.gallery
	seq, fetch, ok := g.beginDownload(id)
	if !ok {
		return
	}
	cacheDir := g.cacheDir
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
