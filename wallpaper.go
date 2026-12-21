package main

import (
	"strings"
	"time"
)

const (
	wallpaperModeSingle   = "single"
	wallpaperModeRotation = "rotation"

	wallpaperPlacementText = "text"

	defaultRotationMinutes = 15
)

var rotationIntervalOptions = []int{5, 15, 30, 60, 1440}

type wallpaperConfig struct {
	Mode            string   `json:"mode,omitempty"`
	Placement       string   `json:"placement,omitempty"`
	Spec            string   `json:"spec,omitempty"`
	Pool            []string `json:"pool,omitempty"`
	IntervalMinutes int      `json:"intervalMinutes,omitempty"`
}

func defaultWallpaperConfig() wallpaperConfig {
	return wallpaperConfig{Mode: wallpaperModeSingle}
}

func normalizeRotationInterval(minutes int) int {
	for _, v := range rotationIntervalOptions {
		if v == minutes {
			return minutes
		}
	}
	return defaultRotationMinutes
}

func normalizeWallpaperSpec(spec string) string {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return ""
	}
	if strings.HasPrefix(spec, builtinBackgroundPrefix) {
		if b, ok := builtinBackgroundFromSpec(spec); ok {
			return builtinBackgroundPrefix + b.ID
		}
		return ""
	}
	if strings.HasPrefix(spec, onlineGalleryPrefix) {
		if id, ok := onlinePhotoID(spec); ok {
			return onlineGalleryPrefix + id
		}
		return ""
	}
	if strings.HasPrefix(spec, liveWallpaperPrefix) || strings.HasPrefix(spec, "set:") {
		return normalizeLiveWallpaperSpec(spec)
	}
	return spec
}

func normalizeWallpaperPlacement(placement string) string {
	if strings.EqualFold(strings.TrimSpace(placement), wallpaperPlacementText) {
		return wallpaperPlacementText
	}
	return ""
}

func normalizeWallpaperConfig(cfg wallpaperConfig) wallpaperConfig {
	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	if cfg.Mode != wallpaperModeRotation {
		cfg.Mode = wallpaperModeSingle
	}
	cfg.Placement = normalizeWallpaperPlacement(cfg.Placement)
	cfg.Spec = normalizeWallpaperSpec(cfg.Spec)
	if cfg.Mode == wallpaperModeSingle {
		cfg.Pool = nil
		cfg.IntervalMinutes = 0
		return cfg
	}
	pool := make([]string, 0, len(cfg.Pool))
	seen := make(map[string]bool, len(cfg.Pool))
	for _, raw := range cfg.Pool {
		spec := normalizeWallpaperSpec(raw)
		if spec == "" || seen[spec] {
			continue
		}
		seen[spec] = true
		pool = append(pool, spec)
	}
	if len(pool) == 0 {
		cfg.Mode = wallpaperModeSingle
		cfg.Pool = nil
		cfg.IntervalMinutes = 0
		return cfg
	}
	cfg.Pool = pool
	cfg.IntervalMinutes = normalizeRotationInterval(cfg.IntervalMinutes)
	return cfg
}

func resolveWallpaperSpec(cfg wallpaperConfig, now time.Time) string {
	if cfg.Mode == wallpaperModeRotation && len(cfg.Pool) > 0 {
		interval := int64(normalizeRotationInterval(cfg.IntervalMinutes)) * 60
		idx := (now.Unix() / interval) % int64(len(cfg.Pool))
		if idx < 0 {
			idx += int64(len(cfg.Pool))
		}
		return cfg.Pool[idx]
	}
	return cfg.Spec
}

func wallpaperInRotationPool(cfg wallpaperConfig, spec string) bool {
	if cfg.Mode != wallpaperModeRotation {
		return false
	}
	for _, item := range cfg.Pool {
		if item == spec {
			return true
		}
	}
	return false
}

const (
	faceBackgroundFlip   = "flip"
	faceBackgroundScript = "script"
)

type faceWallpapers map[string]wallpaperConfig

func faceSupportsBackground(face int) bool {
	return face == faceFlip || face == faceScript
}

func faceBackgroundKey(face int) string {
	switch face {
	case faceFlip:
		return faceBackgroundFlip
	case faceScript:
		return faceBackgroundScript
	}
	return ""
}

func defaultFaceWallpapers() faceWallpapers {
	return faceWallpapers{
		faceBackgroundFlip:   defaultWallpaperConfig(),
		faceBackgroundScript: defaultWallpaperConfig(),
	}
}

func normalizeFaceWallpapers(in faceWallpapers) faceWallpapers {
	out := defaultFaceWallpapers()
	for key := range out {
		if cfg, ok := in[key]; ok {
			out[key] = normalizeWallpaperConfig(cfg)
		}
	}
	return out
}

func cloneFaceWallpapers(in faceWallpapers) faceWallpapers {
	return normalizeFaceWallpapers(in)
}

func legacyFaceWallpapers(cfg wallpaperConfig) faceWallpapers {
	out := defaultFaceWallpapers()
	cfg = normalizeWallpaperConfig(cfg)
	out[faceBackgroundFlip] = cfg
	out[faceBackgroundScript] = cfg
	return out
}
