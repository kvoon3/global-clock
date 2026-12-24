package main

import (
	"encoding/json"
	"global-clock/clock"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	settingsFile            = "settings.json"
	prefsSchemaVersion      = 5
	christmasReleaseEdition = "christmas-2026"
)

type prefs struct {
	Face         int            `json:"face"`
	Theme        string         `json:"theme,omitempty"`
	Hour12       bool           `json:"hour12"`
	TempUnit     string         `json:"tempUnit,omitempty"`
	ReduceMotion bool           `json:"reduceMotion,omitempty"`
	Zone         string         `json:"zone,omitempty"`
	AlwaysOnTop  *bool          `json:"alwaysOnTop,omitempty"`
	Pinned       []string       `json:"pinned"`
	Language     string         `json:"language,omitempty"`
	Font         string         `json:"font,omitempty"`
	ScriptColor  string         `json:"scriptColor,omitempty"`
	RisoColor    string         `json:"risoColor,omitempty"`
	Edition      string         `json:"edition,omitempty"`
	Wallpapers   faceWallpapers `json:"wallpapers"`
	Previous     *prefs         `json:"-"`
}

type storedLook struct {
	Face         int              `json:"face"`
	Theme        string           `json:"theme,omitempty"`
	Hour12       bool             `json:"hour12"`
	TempUnit     string           `json:"tempUnit,omitempty"`
	ReduceMotion bool             `json:"reduceMotion,omitempty"`
	Zone         string           `json:"zone,omitempty"`
	Pinned       []string         `json:"pinned"`
	Language     string           `json:"language,omitempty"`
	Font         string           `json:"font,omitempty"`
	ScriptColor  string           `json:"scriptColor,omitempty"`
	RisoColor    string           `json:"risoColor,omitempty"`
	Wallpapers   faceWallpapers   `json:"wallpapers,omitempty"`
	Wallpaper    *wallpaperConfig `json:"wallpaper,omitempty"`
}

type storedPrefs struct {
	Version      int              `json:"version,omitempty"`
	Face         int              `json:"face"`
	Dark         *bool            `json:"dark,omitempty"`
	Theme        string           `json:"theme,omitempty"`
	Hour12       bool             `json:"hour12"`
	TempUnit     string           `json:"tempUnit,omitempty"`
	ReduceMotion bool             `json:"reduceMotion,omitempty"`
	Zone         string           `json:"zone,omitempty"`
	AlwaysOnTop  *bool            `json:"alwaysOnTop,omitempty"`
	Pinned       []string         `json:"pinned"`
	Language     string           `json:"language,omitempty"`
	Font         string           `json:"font,omitempty"`
	ScriptColor  string           `json:"scriptColor,omitempty"`
	RisoColor    string           `json:"risoColor,omitempty"`
	Edition      string           `json:"edition,omitempty"`
	Background   string           `json:"background,omitempty"`
	Wallpaper    *wallpaperConfig `json:"wallpaper,omitempty"`
	Wallpapers   faceWallpapers   `json:"wallpapers,omitempty"`
	Previous     *storedLook      `json:"previous,omitempty"`
}

func defaultPrefs() prefs {
	return prefs{Face: faceRiso, RisoColor: risoColorwayChristmas, Edition: christmasReleaseEdition, Pinned: defaultPinnedPlaces(), Wallpapers: defaultFaceWallpapers()}
}

func applyChristmasRelease(p prefs) (prefs, bool) {
	if p.Edition == christmasReleaseEdition {
		return p, false
	}
	p.Face = faceRiso
	p.RisoColor = risoColorwayChristmas
	p.Edition = christmasReleaseEdition
	return p, true
}

func (p prefs) alwaysOnTopOrDefault() bool {
	if p.AlwaysOnTop == nil {
		return defaultPinned
	}
	return *p.AlwaysOnTop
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

func normalizeTempUnit(s string) string {
	if strings.EqualFold(strings.TrimSpace(s), "f") {
		return "F"
	}
	return ""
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

func cloneLook(p prefs) prefs {
	p.Previous = nil
	if p.Pinned != nil {
		p.Pinned = append([]string{}, p.Pinned...)
	}
	p.Wallpapers = cloneFaceWallpapers(p.Wallpapers)
	return p
}

func cloneLookPtr(p *prefs) *prefs {
	if p == nil {
		return nil
	}
	c := cloneLook(*p)
	return &c
}

func lookToStored(p prefs) storedLook {
	return storedLook{
		Face:         p.Face,
		Theme:        p.Theme,
		Hour12:       p.Hour12,
		TempUnit:     p.TempUnit,
		ReduceMotion: p.ReduceMotion,
		Zone:         p.Zone,
		Pinned:       p.Pinned,
		Language:     p.Language,
		Font:         p.Font,
		ScriptColor:  p.ScriptColor,
		RisoColor:    p.RisoColor,
		Wallpapers:   cloneFaceWallpapers(p.Wallpapers),
	}
}

func storedLookToPrefs(sl storedLook) prefs {
	wps := sl.Wallpapers
	if wps == nil {
		if sl.Wallpaper != nil {
			wps = legacyFaceWallpapers(*sl.Wallpaper)
		} else {
			wps = defaultFaceWallpapers()
		}
	}
	return normalizePrefs(prefs{
		Face:         sl.Face,
		Theme:        sl.Theme,
		Hour12:       sl.Hour12,
		TempUnit:     sl.TempUnit,
		ReduceMotion: sl.ReduceMotion,
		Zone:         sl.Zone,
		Pinned:       sl.Pinned,
		Language:     sl.Language,
		Font:         sl.Font,
		ScriptColor:  sl.ScriptColor,
		RisoColor:    sl.RisoColor,
		Wallpapers:   wps,
	})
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
	var wps faceWallpapers
	if len(st.Wallpapers) > 0 {
		wps = st.Wallpapers
	} else {
		wps = legacyFaceWallpapers(storedWallpaper(st))
	}
	p := prefs{
		Face:         st.Face,
		Theme:        theme,
		Hour12:       st.Hour12,
		TempUnit:     normalizeTempUnit(st.TempUnit),
		ReduceMotion: st.ReduceMotion,
		Zone:         st.Zone,
		AlwaysOnTop:  st.AlwaysOnTop,
		Pinned:       normalizePinned(st.Pinned),
		Language:     normalizeLanguage(st.Language),
		Font:         normalizeHandFont(st.Font),
		ScriptColor:  normalizeScriptColor(st.ScriptColor),
		RisoColor:    normalizeStoredRisoColor(st.RisoColor),
		Edition:      st.Edition,
		Wallpapers:   wps,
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
	if st.Previous != nil {
		prev := storedLookToPrefs(*st.Previous)
		p.Previous = &prev
	}
	p = normalizePrefs(p)
	return p
}

func normalizePrefs(p prefs) prefs {
	prevPtr := p.Previous
	p = cloneLook(p)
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
	p.TempUnit = normalizeTempUnit(p.TempUnit)
	p.Pinned = normalizePinned(p.Pinned)
	p.Language = normalizeLanguage(p.Language)
	p.Font = normalizeHandFont(p.Font)
	p.ScriptColor = normalizeScriptColor(p.ScriptColor)
	p.RisoColor = normalizeStoredRisoColor(p.RisoColor)
	p.Wallpapers = normalizeFaceWallpapers(p.Wallpapers)
	if prevPtr != nil {
		prev := normalizePrefs(*prevPtr)
		p.Previous = &prev
	}
	return p
}

func wallpaperConfigEqual(a, b wallpaperConfig) bool {
	return a.Mode == b.Mode &&
		a.Placement == b.Placement &&
		a.Spec == b.Spec &&
		slices.Equal(a.Pool, b.Pool) &&
		a.IntervalMinutes == b.IntervalMinutes
}

type faceLook struct {
	Face        int
	Font        string
	ScriptColor string
	RisoColor   string
	Wallpapers  faceWallpapers
}

func normalizeFaceLook(fl faceLook) faceLook {
	if fl.Face < 0 || fl.Face >= faceCount {
		fl.Face = faceClassic
	}
	fl.Font = normalizeHandFont(fl.Font)
	fl.ScriptColor = normalizeScriptColor(fl.ScriptColor)
	fl.RisoColor = normalizeRisoColor(fl.RisoColor)
	fl.Wallpapers = normalizeFaceWallpapers(cloneFaceWallpapers(fl.Wallpapers))
	return fl
}

func cloneFaceLook(fl faceLook) faceLook {
	fl.Wallpapers = cloneFaceWallpapers(fl.Wallpapers)
	return fl
}

func faceLookFromPrefs(p prefs) faceLook {
	return normalizeFaceLook(faceLook{Face: p.Face, Font: p.Font, ScriptColor: p.ScriptColor, RisoColor: p.RisoColor, Wallpapers: p.Wallpapers})
}

func (p prefs) withFaceLook(fl faceLook) prefs {
	fl = normalizeFaceLook(cloneFaceLook(fl))
	p.Face = fl.Face
	p.Font = fl.Font
	p.ScriptColor = fl.ScriptColor
	p.RisoColor = fl.RisoColor
	p.Wallpapers = cloneFaceWallpapers(fl.Wallpapers)
	return p
}

func faceLookEqual(a, b faceLook) bool {
	a = normalizeFaceLook(cloneFaceLook(a))
	b = normalizeFaceLook(cloneFaceLook(b))
	return a.Face == b.Face &&
		a.Font == b.Font &&
		a.ScriptColor == b.ScriptColor &&
		a.RisoColor == b.RisoColor &&
		wallpaperConfigEqual(a.Wallpapers[faceBackgroundFlip], b.Wallpapers[faceBackgroundFlip]) &&
		wallpaperConfigEqual(a.Wallpapers[faceBackgroundScript], b.Wallpapers[faceBackgroundScript])
}

func lookEqual(a, b prefs) bool {
	a = normalizePrefs(cloneLook(a))
	b = normalizePrefs(cloneLook(b))
	return a.Face == b.Face &&
		a.Theme == b.Theme &&
		a.Hour12 == b.Hour12 &&
		a.TempUnit == b.TempUnit &&
		a.ReduceMotion == b.ReduceMotion &&
		a.Zone == b.Zone &&
		slices.Equal(a.Pinned, b.Pinned) &&
		a.alwaysOnTopOrDefault() == b.alwaysOnTopOrDefault() &&
		a.Language == b.Language &&
		a.Font == b.Font &&
		a.ScriptColor == b.ScriptColor &&
		a.RisoColor == b.RisoColor &&
		wallpaperConfigEqual(a.Wallpapers[faceBackgroundFlip], b.Wallpapers[faceBackgroundFlip]) &&
		wallpaperConfigEqual(a.Wallpapers[faceBackgroundScript], b.Wallpapers[faceBackgroundScript])
}

func writeFileAtomic(path string, data []byte) error {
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

func savePrefs(path string, p prefs) error {
	p = normalizePrefs(p)
	st := storedPrefs{
		Version:      prefsSchemaVersion,
		Face:         p.Face,
		Theme:        p.Theme,
		Hour12:       p.Hour12,
		TempUnit:     p.TempUnit,
		ReduceMotion: p.ReduceMotion,
		Zone:         p.Zone,
		AlwaysOnTop:  p.AlwaysOnTop,
		Pinned:       p.Pinned,
		Language:     p.Language,
		Font:         p.Font,
		ScriptColor:  p.ScriptColor,
		RisoColor:    p.RisoColor,
		Edition:      p.Edition,
		Wallpapers:   cloneFaceWallpapers(p.Wallpapers),
	}
	if p.Previous != nil {
		prev := lookToStored(cloneLook(*p.Previous))
		st.Previous = &prev
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}
