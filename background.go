package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func readBackgroundFrom(cacheDir, spec string) (*ui.Bitmap, error) {
	spec = strings.TrimSpace(spec)
	if strings.HasPrefix(spec, builtinBackgroundPrefix) {
		b, ok := builtinBackgroundFromSpec(spec)
		if !ok || b.Bitmap == nil {
			return nil, fmt.Errorf("unknown builtin background %q", spec)
		}
		return b.Bitmap, nil
	}
	if strings.HasPrefix(spec, onlineGalleryPrefix) {
		return readOnlineBackground(cacheDir, spec)
	}
	if isDynamicWallpaperSpec(spec) {
		return nil, errors.New("dynamic wallpaper has no static bitmap")
	}
	data, err := os.ReadFile(spec)
	if err != nil {
		return nil, err
	}
	return ui.DecodeBitmapScaled(data, 1600)
}

func readBackground(spec string) (*ui.Bitmap, error) {
	return readBackgroundFrom("", spec)
}

func (w *widget) readBackground(spec string) (*ui.Bitmap, error) {
	dir := ""
	if w.gallery != nil {
		dir = w.gallery.cacheDir
	}
	return readBackgroundFrom(dir, spec)
}

func isStaticWallpaperSpec(spec string) bool {
	return spec != "" && !isDynamicWallpaperSpec(spec)
}

func (w *widget) loadBackground(spec string) bool {
	raw := strings.TrimSpace(spec)
	spec = normalizeWallpaperSpec(raw)
	if raw != "" && spec == "" {
		w.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle}
		w.storeCurrentWallpaper()
		w.background = nil
		w.backgroundSpec = ""
		w.backgroundErr = true
		return false
	}
	w.wallpaper = wallpaperConfig{Mode: wallpaperModeSingle, Spec: spec}
	if faceSupportsBackground(w.face) {
		w.storeCurrentWallpaper()
	}
	if spec == "" {
		w.background = nil
		w.backgroundSpec = ""
		w.backgroundErr = false
		return true
	}
	if isDynamicWallpaperSpec(spec) {
		w.background = nil
		w.backgroundSpec = spec
		w.backgroundErr = false
		return true
	}
	b, err := w.readBackground(spec)
	if err != nil {
		w.background = nil
		w.backgroundSpec = spec
		w.backgroundErr = true
		return false
	}
	w.background = b
	w.backgroundSpec = spec
	w.backgroundErr = false
	return true
}

func (w *widget) loadWallpaperConfig(cfg wallpaperConfig) bool {
	cfg = normalizeWallpaperConfig(cfg)
	if !faceSupportsBackground(w.face) {
		w.ensureWallpapers()
		w.wallpaper = defaultWallpaperConfig()
		w.background = nil
		w.backgroundSpec = ""
		w.backgroundErr = false
		return true
	}
	w.ensureWallpapers()[faceBackgroundKey(w.face)] = cfg
	w.wallpaper = cfg
	w.backgroundErr = false
	if cfg.Mode == wallpaperModeSingle {
		if cfg.Spec == "" {
			w.background = nil
			w.backgroundSpec = ""
			return true
		}
		if isDynamicWallpaperSpec(cfg.Spec) {
			w.background = nil
			w.backgroundSpec = cfg.Spec
			return true
		}
		b, err := w.readBackground(cfg.Spec)
		if err != nil {
			w.background = nil
			w.backgroundSpec = cfg.Spec
			w.backgroundErr = true
			return false
		}
		w.background = b
		w.backgroundSpec = cfg.Spec
		return true
	}
	w.background = nil
	w.backgroundSpec = ""
	return true
}

func (w *widget) singleModeConfig(spec string) wallpaperConfig {
	return wallpaperConfig{Mode: wallpaperModeSingle, Spec: spec, Placement: w.wallpaper.Placement}
}

func (w *widget) setWallpaperSpec(spec string) bool {
	spec = normalizeWallpaperSpec(spec)
	if spec == "" || !faceSupportsBackground(w.face) {
		return false
	}
	if isDynamicWallpaperSpec(spec) {
		w.wallpaper = w.singleModeConfig(spec)
		w.storeCurrentWallpaper()
		w.background = nil
		w.backgroundSpec = spec
		w.backgroundErr = false
		w.rememberLook()
		w.notifyChanged()
		return true
	}
	b, err := w.readBackground(spec)
	if err != nil {
		w.backgroundErr = true
		w.notifyChanged()
		return false
	}
	w.wallpaper = w.singleModeConfig(spec)
	w.storeCurrentWallpaper()
	w.background = b
	w.backgroundSpec = spec
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
	return true
}

func (w *widget) setBackgroundImage(path string) bool {
	path = normalizeWallpaperSpec(path)
	if path == "" {
		return false
	}
	return w.setWallpaperSpec(path)
}

func (w *widget) setBuiltinBackground(id string) bool {
	b, ok := lookupBuiltinBackground(id)
	if !ok || b.Bitmap == nil {
		return false
	}
	return w.setWallpaperSpec(builtinBackgroundPrefix + b.ID)
}

func (w *widget) clearBackground() {
	if !faceSupportsBackground(w.face) {
		return
	}
	if w.wallpaper.Mode == wallpaperModeSingle && w.wallpaper.Spec == "" && w.background == nil && !w.backgroundErr {
		return
	}
	w.wallpaper = defaultWallpaperConfig()
	w.storeCurrentWallpaper()
	w.background = nil
	w.backgroundSpec = ""
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setRotationMode(on bool) {
	if !faceSupportsBackground(w.face) || on == (w.wallpaper.Mode == wallpaperModeRotation) {
		return
	}
	cfg := w.wallpaper
	if on {
		cfg.Mode = wallpaperModeRotation
		if len(cfg.Pool) == 0 {
			if cfg.Spec != "" {
				cfg.Pool = []string{cfg.Spec}
			} else {
				for _, preset := range builtinBackgrounds {
					cfg.Pool = append(cfg.Pool, builtinBackgroundPrefix+preset.ID)
				}
			}
		}
		if cfg.IntervalMinutes == 0 {
			cfg.IntervalMinutes = defaultRotationMinutes
		}
	} else {
		spec := cfg.Spec
		if spec == "" && len(cfg.Pool) > 0 {
			spec = cfg.Pool[0]
		}
		cfg = w.singleModeConfig(spec)
	}
	cfg = normalizeWallpaperConfig(cfg)
	if cfg.Mode == wallpaperModeRotation {
		w.wallpaper = cfg
		w.background = nil
		w.backgroundSpec = ""
		w.backgroundErr = false
	} else {
		w.wallpaper = cfg
		if cfg.Spec != "" && !isDynamicWallpaperSpec(cfg.Spec) {
			b, err := w.readBackground(cfg.Spec)
			if err != nil {
				w.background = nil
				w.backgroundSpec = cfg.Spec
				w.backgroundErr = true
			} else {
				w.background = b
				w.backgroundSpec = cfg.Spec
				w.backgroundErr = false
			}
		} else {
			w.background = nil
			w.backgroundSpec = cfg.Spec
			w.backgroundErr = false
		}
	}
	w.storeCurrentWallpaper()
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setWallpaperPlacement(placement string) {
	if !faceSupportsBackground(w.face) {
		return
	}
	placement = normalizeWallpaperPlacement(placement)
	if w.wallpaper.Placement == placement {
		return
	}
	w.wallpaper.Placement = placement
	w.storeCurrentWallpaper()
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) toggleRotationItem(spec string) bool {
	spec = normalizeWallpaperSpec(spec)
	if spec == "" || !faceSupportsBackground(w.face) || w.wallpaper.Mode != wallpaperModeRotation {
		return false
	}
	cfg := w.wallpaper
	next := make([]string, 0, len(cfg.Pool)+1)
	found := false
	for _, item := range cfg.Pool {
		if item == spec {
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		next = append(next, spec)
	}
	cfg.Pool = next
	cfg = normalizeWallpaperConfig(cfg)
	w.wallpaper = cfg
	w.storeCurrentWallpaper()
	w.backgroundErr = false
	if cfg.Mode == wallpaperModeSingle {
		w.background = nil
		w.backgroundSpec = ""
		if cfg.Spec != "" && !isDynamicWallpaperSpec(cfg.Spec) {
			if b, err := w.readBackground(cfg.Spec); err == nil {
				w.background = b
				w.backgroundSpec = cfg.Spec
			}
		}
	}
	w.rememberLook()
	w.notifyChanged()
	return true
}

func (w *widget) addRotationWallpaper(path string) bool {
	path = normalizeWallpaperSpec(path)
	if path == "" || !faceSupportsBackground(w.face) || w.wallpaper.Mode != wallpaperModeRotation {
		return false
	}
	if isStaticWallpaperSpec(path) {
		if _, err := w.readBackground(path); err != nil {
			w.backgroundErr = true
			w.notifyChanged()
			return false
		}
	}
	cfg := w.wallpaper
	if !wallpaperInRotationPool(cfg, path) {
		cfg.Pool = append(cfg.Pool, path)
	}
	w.wallpaper = normalizeWallpaperConfig(cfg)
	w.storeCurrentWallpaper()
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
	return true
}

func (w *widget) setRotationInterval(minutes int) {
	cfg := w.wallpaper
	if !faceSupportsBackground(w.face) || cfg.Mode != wallpaperModeRotation {
		return
	}
	cfg.IntervalMinutes = normalizeRotationInterval(minutes)
	w.wallpaper = normalizeWallpaperConfig(cfg)
	w.storeCurrentWallpaper()
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) bitmapForWallpaper(spec string) *ui.Bitmap {
	if !isStaticWallpaperSpec(spec) {
		return nil
	}
	if w.background != nil && w.backgroundSpec == spec {
		return w.background
	}
	if strings.HasPrefix(spec, builtinBackgroundPrefix) {
		if b, ok := builtinBackgroundFromSpec(spec); ok && b.Bitmap != nil {
			w.background = b.Bitmap
			w.backgroundSpec = spec
			return b.Bitmap
		}
		return nil
	}
	if w.backgroundCache != nil {
		if b, ok := w.backgroundCache[spec]; ok {
			w.background = b
			w.backgroundSpec = spec
			return b
		}
	}
	b, err := w.readBackground(spec)
	if err != nil {
		return nil
	}
	if w.backgroundCache == nil {
		w.backgroundCache = make(map[string]*ui.Bitmap)
	}
	w.backgroundCache[spec] = b
	w.background = b
	w.backgroundSpec = spec
	return b
}

func (w *widget) activeWallpaperSpec(now time.Time) string {
	if !faceSupportsBackground(w.face) {
		return ""
	}
	return resolveWallpaperSpec(w.wallpaper, now)
}

func (w *widget) chooseBackground() {
	picker := w.backgroundPicker
	if picker == nil || !faceSupportsBackground(w.face) {
		return
	}
	var parent *mygo.Window
	if w.backgroundParent != nil {
		parent = w.backgroundParent()
	}
	title := w.lang.tr("settings_background_pick_title")
	go func() {
		path, err := picker(title, parent)
		if err != nil || path == "" {
			return
		}
		w.runOnMain(func() {
			if w.wallpaper.Mode == wallpaperModeRotation {
				w.addRotationWallpaper(path)
				return
			}
			w.setBackgroundImage(path)
		})
	}()
}
