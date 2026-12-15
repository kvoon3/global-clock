package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"global-clock/clock"
)

const (
	settingsFile       = "settings.json"
	prefsSchemaVersion = 2
)

type prefs struct {
	Face        int             `json:"face"`
	Theme       string          `json:"theme,omitempty"`
	Hour12      bool            `json:"hour12"`
	Zone        string          `json:"zone,omitempty"`
	Pinned      []string        `json:"pinned"`
	Language    string          `json:"language,omitempty"`
	Font        string          `json:"font,omitempty"`
	ScriptColor string          `json:"scriptColor,omitempty"`
	Wallpaper   wallpaperConfig `json:"wallpaper"`
}

type storedPrefs struct {
	Version     int              `json:"version,omitempty"`
	Face        int              `json:"face"`
	Dark        *bool            `json:"dark,omitempty"`
	Theme       string           `json:"theme,omitempty"`
	Hour12      bool             `json:"hour12"`
	Zone        string           `json:"zone,omitempty"`
	Pinned      []string         `json:"pinned"`
	Language    string           `json:"language,omitempty"`
	Font        string           `json:"font,omitempty"`
	ScriptColor string           `json:"scriptColor,omitempty"`
	Background  string           `json:"background,omitempty"`
	Wallpaper   *wallpaperConfig `json:"wallpaper,omitempty"`
}

func defaultPrefs() prefs {
	return prefs{Pinned: defaultPinnedPlaces(), Wallpaper: defaultWallpaperConfig()}
}

func normalizeTheme(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		return ""
	}
}

func normalizeLanguage(s string) string {
	low := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "_", "-"))
	switch {
	case low == "":
		return ""
	case low == "en" || strings.HasPrefix(low, "en-") || low == "english":
		return "en"
	case strings.HasPrefix(low, "zh") || low == "chinese" || low == "中文" || low == "简体中文":
		return "zh-Hans"
	default:
		return ""
	}
}

func normalizePinned(ids []string) []string {
	if ids == nil {
		return defaultPinnedPlaces()
	}
	out := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		i, ok := clock.FindPlace(id)
		if !ok {
			continue
		}
		canon := clock.Places[i].ID
		if seen[canon] {
			continue
		}
		seen[canon] = true
		out = append(out, canon)
	}
	return out
}

func storedWallpaper(st storedPrefs) wallpaperConfig {
	if st.Wallpaper != nil {
		return *st.Wallpaper
	}
	return wallpaperConfig{Mode: wallpaperModeSingle, Spec: st.Background}
}

func loadPrefs(path string) prefs {
	data, err := os.ReadFile(path)
	if err != nil {
		return defaultPrefs()
	}
	var st storedPrefs
	if err := json.Unmarshal(data, &st); err != nil {
		return defaultPrefs()
	}
	theme := normalizeTheme(st.Theme)
	if theme == "" && st.Dark != nil && *st.Dark {
		theme = "dark"
	}
	p := prefs{
		Face:        st.Face,
		Theme:       theme,
		Hour12:      st.Hour12,
		Zone:        st.Zone,
		Pinned:      normalizePinned(st.Pinned),
		Language:    normalizeLanguage(st.Language),
		Font:        normalizeHandFont(st.Font),
		ScriptColor: normalizeScriptColor(st.ScriptColor),
		Wallpaper:   normalizeWallpaperConfig(storedWallpaper(st)),
	}
	if p.Face < 0 || p.Face >= faceCount {
		p.Face = faceClassic
	}
	if p.Zone != "" {
		if i, ok := clock.FindPlace(p.Zone); ok {
			p.Zone = clock.Places[i].ID
		} else {
			p.Zone = ""
		}
	}
	return p
}

func normalizePrefs(p prefs) prefs {
	if p.Face < 0 || p.Face >= faceCount {
		p.Face = faceClassic
	}
	if p.Zone != "" {
		if i, ok := clock.FindPlace(p.Zone); ok {
			p.Zone = clock.Places[i].ID
		} else {
			p.Zone = ""
		}
	}
	p.Theme = normalizeTheme(p.Theme)
	p.Pinned = normalizePinned(p.Pinned)
	p.Language = normalizeLanguage(p.Language)
	p.Font = normalizeHandFont(p.Font)
	p.ScriptColor = normalizeScriptColor(p.ScriptColor)
	p.Wallpaper = normalizeWallpaperConfig(p.Wallpaper)
	return p
}

func savePrefs(path string, p prefs) error {
	p = normalizePrefs(p)
	cfg := p.Wallpaper
	st := storedPrefs{
		Version:     prefsSchemaVersion,
		Face:        p.Face,
		Theme:       p.Theme,
		Hour12:      p.Hour12,
		Zone:        p.Zone,
		Pinned:      p.Pinned,
		Language:    p.Language,
		Font:        p.Font,
		ScriptColor: p.ScriptColor,
		Wallpaper:   &cfg,
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}
