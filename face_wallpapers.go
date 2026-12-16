package main

func (w *widget) ensureWallpapers() faceWallpapers {
	if w.wallpapers == nil {
		w.wallpapers = defaultFaceWallpapers()
		if key := faceBackgroundKey(w.face); key != "" {
			w.wallpapers[key] = normalizeWallpaperConfig(w.wallpaper)
		}
		return w.wallpapers
	}
	w.wallpapers = normalizeFaceWallpapers(w.wallpapers)
	return w.wallpapers
}

func (w *widget) storeCurrentWallpaper() {
	if key := faceBackgroundKey(w.face); key != "" {
		w.ensureWallpapers()[key] = normalizeWallpaperConfig(w.wallpaper)
	}
}

func (w *widget) snapshotWallpapers() faceWallpapers {
	w.storeCurrentWallpaper()
	return cloneFaceWallpapers(w.ensureWallpapers())
}

func (w *widget) loadFaceWallpaperConfig(wps faceWallpapers) bool {
	w.wallpapers = normalizeFaceWallpapers(wps)
	cfg := defaultWallpaperConfig()
	if key := faceBackgroundKey(w.face); key != "" {
		cfg = w.wallpapers[key]
	}
	return w.loadWallpaperConfig(cfg)
}

func (w *widget) switchFace(face int) bool {
	if face < 0 || face >= faceCount || face == w.face {
		return false
	}
	wasSupported := faceSupportsBackground(w.face)
	if wasSupported {
		w.storeCurrentWallpaper()
	}
	w.face = face
	cfg := defaultWallpaperConfig()
	if faceSupportsBackground(face) {
		w.ensureWallpapers()
		cfg = w.wallpapers[faceBackgroundKey(face)]
	}
	w.loadWallpaperConfig(cfg)
	return true
}
