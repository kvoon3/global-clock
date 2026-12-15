package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const appVersion = "0.4.0"

type widget struct {
	now             func(time.Time) time.Time
	zone            int
	face            int
	theme           string // appearance override: "", "light" or "dark" ("" follows the system)
	systemDark      bool   // current system/OS appearance
	hour12          bool
	pinned          bool
	dragging        bool
	interacting     bool
	menuOpen        bool
	windowSize      int
	dragStartX      float32
	dragStartY      float32
	dragStart       int
	dragSide        int
	dragMax         int
	workLimit       func() int
	resize          func(int)
	closeWin        func()
	pin             func(bool)
	saveLook        func(prefs)
	checkUpdate     func()
	openSettings    func()
	updateAvailable string
	refresh         func()
	pinChanged      func(bool)
	settingsWin     *settingsWindow
	tray            *trayController
	present         func()
	lang            Lang
	systemLang      Lang
	langPref        string // "", "en" or "zh-Hans"
	loginOpen       func() bool
	loginSet        func(bool) error
	startAtLogin    bool
	loginErr        bool
	pinnedPlaces    []string // nil = default (China Shanghai, Serbia Belgrade); [] = none
	zoneReady       bool
	prevZone        int
	placeFromHands  clock.Hands
	placeFromText   string
	placeFromZone   int
	placeAnimStart  time.Time
	placeAnimating  bool
	faceReady       bool
	prevFace        int
	switchFrom      int
	switchStart     time.Time
	switchAnimating bool
	animFace        int
	flipDigits      string
	flipFrom        string
	flipStart       time.Time
	flipAnimating   bool
}

const (
	toolbarHeight     = 40
	toolbarPadX       = 4
	toolbarPadY       = 4
	defaultPinned     = true
	stateKey          = "main-v4"
	defaultSize       = 320
	minSide           = 260
	maxSide           = 800
	resizeZone        = 40
	handleSize        = 26
	handleInset       = 8
	faceTriggerExtra  = 2
	formatButtonExtra = 2
	placeTriggerW     = 92
	placeAnimDuration = 480 * time.Millisecond
	flipAnimDuration  = 480 * time.Millisecond
	faceAnimDuration  = 420 * time.Millisecond
)

var (
	pillColor       = ui.RGBA(38, 36, 31, 0.94)
	pillBorder      = ui.RGBA(247, 242, 232, 0.12)
	pillShadow      = ui.RGBA(0, 0, 0, 0.28)
	trackColor      = ui.RGBA(247, 242, 232, 0.08)
	idleLabelColor  = ui.RGBA(247, 242, 232, 0.68)
	idleLabelHover  = ui.RGBA(247, 242, 232, 0.12)
	iconColor       = ui.RGBA(247, 242, 232, 0.82)
	iconHoverColor  = ui.Hex("#f7f2e8")
	controlHoverBg  = ui.RGBA(247, 242, 232, 0.12)
	controlPressBg  = ui.RGBA(247, 242, 232, 0.20)
	pinActiveColor  = ui.Hex("#e0645f")
	closeHoverBg    = ui.RGBA(199, 62, 58, 0.35)
	closeHoverColor = ui.Hex("#ffb4ad")
	pinIcon         = ui.MustParsePath("M16 9V4h1c.55 0 1-.45 1-1s-.45-1-1-1H7c-.55 0-1 .45-1 1s.45 1 1 1h1v5c0 1.66-1.34 3-3 3v2h5.97v7l1 1 1-1v-7H19v-2c-1.66 0-3-1.34-3-3z")
	moonIcon        = ui.MustParsePath("M12 3a9 9 0 1 0 9 9c0-.46-.04-.92-.1-1.36a5.39 5.39 0 0 1-4.4 2.26 5.4 5.4 0 0 1-3.14-9.8c-.44-.06-.9-.1-1.36-.1z")
	handIcon        = ui.MustParsePath("M3 17 C4 10 6 5 9 8 C11 10 8 15 6 16 C5 16 7 12 11 13 C14 14 15 9 17 6 C18 4 19 5 18 8")
	updateIcon      = ui.MustParsePath("M12 4V1L8 5l4 4V6c3.31 0 6 2.69 6 6 0 1.01-.25 1.97-.7 2.8l1.46 1.46A7.93 7.93 0 0 0 20 12c0-4.42-3.58-8-8-8zm0 14c-3.31 0-6-2.69-6-6 0-1.01.25-1.97.7-2.8L5.24 7.74A7.93 7.93 0 0 0 4 12c0 4.42 3.58 8 8 8v3l4-4-4-4v3z")
	settingsIcon    = ui.MustParsePath("M19.14 12.94c.04-.3.06-.61.06-.94s-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.49.49 0 0 0-.59-.22l-2.39.96a7.03 7.03 0 0 0-1.62-.94l-.36-2.54a.484.484 0 0 0-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96a.49.49 0 0 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6A3.6 3.6 0 1 1 12 8.4a3.6 3.6 0 0 1 0 7.2z")
)

func (w *widget) place() clock.Place {
	return clock.Places[w.zone]
}

func (w *widget) pinLabel(pinned bool) string {
	if pinned {
		return w.lang.tr("unpin")
	}
	return w.lang.tr("pin")
}

// isDark resolves the appearance the user currently sees: the stored theme
// override when there is one, otherwise the system appearance.
func (w *widget) isDark() bool {
	switch w.theme {
	case "dark":
		return true
	case "light":
		return false
	}
	return w.systemDark
}

// toggleTheme is the article's two-state algorithm over three model states:
// toggle to the opposite of what is currently shown; if that target equals
// the system preference, drop the override so the app follows the system
// again, otherwise store the literal target as the override. Only this user
// interaction adds or removes an override.
func (w *widget) toggleTheme() {
	targetDark := !w.isDark()
	switch {
	case targetDark == w.systemDark:
		w.theme = ""
	case targetDark:
		w.theme = "dark"
	default:
		w.theme = "light"
	}
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) notifyChanged() {
	if w.refresh != nil {
		w.refresh()
	}
	if w.settingsWin != nil {
		w.settingsWin.invalidate()
	}
}

func languageForPref(pref string, system Lang) Lang {
	switch normalizeLanguage(pref) {
	case "en":
		return langEN
	case "zh-Hans":
		return langZH
	default:
		return resolveLang(string(system))
	}
}

func (w *widget) setLanguagePref(pref string) {
	pref = normalizeLanguage(pref)
	if w.langPref == pref {
		return
	}
	w.langPref = pref
	w.lang = languageForPref(pref, w.systemLang)
	w.rememberLook()
	w.notifyChanged()
	if w.tray != nil {
		w.tray.relocalize()
	}
}

func (w *widget) setStartAtLogin(on bool) {
	if w.loginSet == nil {
		return
	}
	w.loginErr = false
	if err := w.loginSet(on); err != nil {
		w.loginErr = true
		w.notifyChanged()
		return
	}
	w.startAtLogin = on
	w.notifyChanged()
}

func (w *widget) refreshLoginState() {
	if w.loginOpen != nil {
		w.startAtLogin = w.loginOpen()
	}
}

func (w *widget) setThemePreference(theme string) {
	theme = normalizeTheme(theme)
	if w.theme == theme {
		return
	}
	w.theme = theme
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setHour12(v bool) {
	if w.hour12 == v {
		return
	}
	w.hour12 = v
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setPinned(v bool) {
	if w.pinned == v {
		return
	}
	w.pinned = v
	if w.pin != nil {
		go w.pin(v)
	}
	w.rememberLook()
	w.notifyChanged()
	if w.pinChanged != nil {
		w.pinChanged(v)
	}
}

// setSystemDark records a system appearance change. It never adds, removes
// or rewrites an override: an override that now happens to match the system
// stays stored, and only changes what is shown while following the system.
func (w *widget) setSystemDark(dark bool) {
	w.systemDark = dark
}

// themeLabel describes the toggle's action. With an override, when the
// opposite appearance is the system default, the label says switching back
// will follow the system again.
func (w *widget) themeLabel() string {
	current := w.isDark()
	target := !current
	if w.theme != "" && target == w.systemDark {
		if target {
			return w.lang.tr("switch_dark_system")
		}
		return w.lang.tr("switch_light_system")
	}
	if current {
		return w.lang.tr("switch_light")
	}
	return w.lang.tr("switch_dark")
}

func (w *widget) formatLabel(hour12 bool) string {
	if hour12 {
		return w.lang.tr("switch_24")
	}
	return w.lang.tr("switch_12")
}

func defaultPinnedPlaces() []string {
	return []string{"shanghai", "belgrade"}
}

// pinnedIDs returns the user's pinned place ids. A nil slice means the
// default pins (China Shanghai and Serbia Belgrade); an empty non-nil slice
// means the user unpinned every place.
func (w *widget) pinnedIDs() []string {
	if w.pinnedPlaces == nil {
		return defaultPinnedPlaces()
	}
	return w.pinnedPlaces
}

func (w *widget) isPinned(id string) bool {
	for _, p := range w.pinnedIDs() {
		if p == id {
			return true
		}
	}
	return false
}

func (w *widget) togglePinned(id string) {
	next := make([]string, 0, len(w.pinnedIDs())+1)
	found := false
	for _, p := range w.pinnedIDs() {
		if p == id {
			found = true
			continue
		}
		next = append(next, p)
	}
	if !found {
		next = append(next, id)
	}
	w.pinnedPlaces = next
	w.rememberLook()
	if w.settingsWin != nil {
		w.settingsWin.invalidate()
	}
}

func (w *widget) rememberLook() {
	if w.saveLook != nil {
		pins := make([]string, len(w.pinnedIDs()))
		copy(pins, w.pinnedIDs())
		w.saveLook(prefs{Face: w.face, Theme: w.theme, Hour12: w.hour12, Zone: w.place().ID, Pinned: pins, Language: w.langPref})
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func easeInOut(t float64) float64 {
	t = clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - u*u*u/2
}

func lerpAngle(a, b, t float64) float64 {
	d := math.Mod(b-a+math.Pi, 2*math.Pi) - math.Pi
	return a + d*t
}

func lerpHands(a, b clock.Hands, t float64) clock.Hands {
	return clock.Hands{
		Hour:   lerpAngle(a.Hour, b.Hour, t),
		Minute: lerpAngle(a.Minute, b.Minute, t),
		Second: lerpAngle(a.Second, b.Second, t),
	}
}

type toolbarIcon int

const (
	iconPin toolbarIcon = iota
	iconClose
	iconSun
	iconMoon
	iconFormat12
	iconFormat24
	iconUpdate
	iconSettings
)

type toolbarControl struct {
	icon       toolbarIcon
	label      string
	disabled   bool
	filled     bool
	badge      bool
	color      ui.Color
	hoverColor ui.Color
	hoverBg    ui.Color
	onClick    func()
}

type toolbarMetrics struct {
	font    float32
	button  float32
	gap     float32
	segPadX float32
	segPadY float32
}

func toolbarMetricsFor(float32) toolbarMetrics {
	return toolbarMetrics{font: 10, button: 22, gap: 2, segPadX: 2, segPadY: 3}
}

func toolbarHeightFor(float32) float32 {
	return toolbarHeight
}

func resizedSide(start int, dx, dy float32) int {
	delta := dx
	if math.Abs(float64(dy)) > math.Abs(float64(dx)) {
		delta = dy
	}
	return min(max(start+int(math.Round(float64(delta))), minSide), maxSide)
}

func (w *widget) inResizeZone(x, y float32) bool {
	cut := float32(w.windowSize - resizeZone)
	return x >= cut && y >= cut
}

func (w *widget) handlePointer(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		w.interacting = true
		if ev.Button != 0 || !w.inResizeZone(ev.X, ev.Y) {
			return false
		}
		w.dragging = true
		w.dragStartX, w.dragStartY = ev.X, ev.Y
		w.dragStart = w.windowSize
		w.dragSide = w.windowSize
		w.dragMax = maxSide
		if w.workLimit != nil {
			if lim := min(w.workLimit(), maxSide); lim >= minSide {
				w.dragMax = lim
			}
		}
		if w.dragMax < w.windowSize {
			w.dragMax = w.windowSize
		}
		return true
	case ui.InputPointerMove:
		if !w.dragging {
			return false
		}
		side := min(resizedSide(w.dragStart, ev.X-w.dragStartX, ev.Y-w.dragStartY), w.dragMax)
		if side != w.dragSide {
			w.dragSide = side
			if w.resize != nil {
				w.resize(side)
			}
		}
		return true
	case ui.InputPointerUp:
		w.interacting = false
		if !w.dragging {
			return false
		}
		w.dragging = false
		return true
	case ui.InputScroll:
		if w.menuOpen || w.dragging || ev.DY == 0 {
			return false
		}
		// Wheel up (negative DY) zooms in, wheel down zooms out. A
		// multiplicative factor keeps one notch feeling the same at every
		// zoom level and makes up/down symmetric (one notch each way returns
		// to the starting size). The same top-left anchor and limits as
		// dragging apply.
		exp := math.Min(math.Max(-float64(ev.DY)*0.0011, -0.18), 0.18)
		factor := math.Exp(exp)
		maxSize := maxSide
		if w.workLimit != nil {
			if lim := w.workLimit(); lim > 0 {
				maxSize = min(maxSize, lim)
			}
		}
		if maxSize < minSide {
			maxSize = minSide
		}
		cur := max(w.windowSize, minSide)
		target := int(math.Round(float64(cur) * factor))
		if target == cur {
			if factor > 1 {
				target = cur + 1
			} else {
				target = cur - 1
			}
		}
		target = min(max(target, minSide), maxSize)
		if target == cur {
			return false
		}
		w.windowSize = target
		w.dragSide = target
		if w.resize != nil {
			w.resize(target)
		}
		return true
	}
	return false
}

func (w *widget) view(c *ui.Context) {
	root := c.Root()
	root.Background(ui.Transparent).DragWindow()
	root.HandleInput(w.handlePointer)
	wSize, _ := c.Size()
	w.windowSize = int(math.Round(float64(wSize)))
	w.menuOpen = false
	rawNow := c.Now()
	now := rawNow.In(w.place().Zone)
	if w.now != nil {
		now = w.now(rawNow)
	}
	if !w.zoneReady {
		w.zoneReady = true
		w.prevZone = w.zone
		w.placeFromZone = w.zone
	}
	if w.now == nil && w.prevZone != w.zone {
		oldZone := w.prevZone
		oldNow := rawNow.In(clock.Places[oldZone].Zone)
		startHands := clock.HandsOf(oldNow)
		if w.placeAnimating {
			raw := clamp01(float64(rawNow.Sub(w.placeAnimStart)) / float64(placeAnimDuration))
			startHands = lerpHands(w.placeFromHands, startHands, easeInOut(raw))
		}
		w.placeFromHands = startHands
		w.placeFromText = oldNow.Format("15:04")
		w.placeFromZone = oldZone
		w.placeAnimStart = rawNow
		w.placeAnimating = true
		w.prevZone = w.zone
	}
	trans := faceTransition{}
	if w.now == nil && w.placeAnimating {
		raw := float64(rawNow.Sub(w.placeAnimStart)) / float64(placeAnimDuration)
		if raw >= 1 {
			w.placeAnimating = false
			w.placeFromText = ""
		} else {
			trans = faceTransition{
				Active:    true,
				Progress:  float32(easeInOut(raw)),
				HandsFrom: w.placeFromHands,
				TextFrom:  w.placeFromText,
				FromZone:  w.placeFromZone,
			}
		}
	}
	hands := clock.HandsOf(now)
	if trans.Active {
		hands = lerpHands(trans.HandsFrom, hands, float64(trans.Progress))
	}
	if !w.faceReady {
		w.faceReady = true
		w.prevFace = w.face
		w.switchFrom = w.face
	}
	if w.now == nil && w.prevFace != w.face {
		w.switchFrom = w.prevFace
		w.switchStart = rawNow
		w.switchAnimating = true
		w.prevFace = w.face
	}
	faceSwitch, faceSwitching := float32(0), false
	if w.now == nil && w.switchAnimating {
		raw := float64(rawNow.Sub(w.switchStart)) / float64(faceAnimDuration)
		if raw >= 1 {
			w.switchAnimating = false
			w.switchFrom = w.face
		} else {
			if raw < 0 {
				raw = 0
			}
			faceSwitching = true
			faceSwitch = float32(easeInOut(raw))
		}
	}
	anim := w.faceAnimation(rawNow, now)
	if w.interacting && !root.Hovered() && !w.dragging {
		w.interacting = false
	}
	shown := root.Hovered() || w.dragging || w.interacting

	w.toolbar(c, shown, trans)

	dark := w.isDark()
	ui.Box(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
		if faceSwitching && w.switchFrom != w.face {
			// Old face slides up out of the face area while the new face
			// slides in from below, clipped to the face area.
			p.Clip(r, 0, func() {
				h := r.H
				p.Transform(ui.Translation(0, -faceSwitch*h), 0, 0, func() {
					drawFace(p, r, w.switchFrom, dark, w.hour12, now, hands, faceAnim{}, w.lang, trans)
				})
				p.Transform(ui.Translation(0, (1-faceSwitch)*h), 0, 0, func() {
					drawFace(p, r, w.face, dark, w.hour12, now, hands, anim, w.lang, trans)
				})
			})
			return
		}
		drawFace(p, r, w.face, dark, w.hour12, now, hands, anim, w.lang, trans)
	})
	w.updateNotice(c)
	if shown {
		w.resizeHandle(c, w.dragging)
	}
	if w.now != nil {
		return
	}
	if anim.Active || trans.Active || faceSwitching {
		c.AnimationFrame()
	}
	// Every build arms the next boundary. A frame that schedules nothing
	// clears the timer the previous build armed, so a rebuild between
	// ticks would stop the clock. The runtime keeps one timer, and its
	// earliest time wins, so this still arms each boundary once.
	next := now.Truncate(time.Second).Add(time.Second)
	c.After(next.Sub(now))
}

func (w *widget) faceAnimation(animNow, now time.Time) faceAnim {
	if w.animFace != w.face {
		w.animFace = w.face
		w.flipDigits, w.flipFrom = "", ""
		w.flipAnimating = false
	}
	if w.now != nil || w.face != faceFlip {
		w.flipDigits, w.flipFrom = "", ""
		w.flipAnimating = false
		return faceAnim{}
	}
	digits := formatClockDigits(now, w.hour12)
	if w.flipDigits == "" {
		w.flipDigits = digits
		w.flipFrom = ""
		w.flipAnimating = false
		return faceAnim{}
	}
	if digits != w.flipDigits {
		from := w.flipDigits
		w.flipDigits = digits
		w.flipFrom = from
		w.flipStart = animNow
		w.flipAnimating = from != ""
		if !w.flipAnimating {
			return faceAnim{}
		}
		return faceAnim{Active: true, Progress: 0, From: w.flipFrom}
	}
	if !w.flipAnimating {
		return faceAnim{}
	}
	raw := float64(animNow.Sub(w.flipStart)) / float64(flipAnimDuration)
	if raw >= 1 {
		w.flipAnimating = false
		w.flipFrom = ""
		return faceAnim{}
	}
	if raw < 0 {
		raw = 0
	}
	return faceAnim{Active: true, Progress: float32(easeInOut(raw)), From: w.flipFrom}
}

func (w *widget) toolbar(c *ui.Context, shown bool, trans faceTransition) {
	m := toolbarMetricsFor(0)
	strip := ui.Box(c).Height(toolbarHeight)
	strip.Children(func() {
		if !shown {
			return
		}
		ui.Row(c).Fill().Center().Children(func() {
			pill := ui.Row(c).Padding(toolbarPadY, toolbarPadX).Gap(m.gap).Radius(999).Background(pillColor).Border(1, pillBorder).Shadow(0, 2, 10, 0, pillShadow)
			pill.Children(func() {
				w.placePicker(c, m, trans)
				w.facePicker(c, m)
				for _, spec := range w.toolbarControls() {
					toolbarIconButton(c, spec, m.button)
				}
			})
		})
	})
}

func (w *widget) toolbarControls() [5]toolbarControl {
	format := toolbarControl{icon: iconFormat24, label: w.formatLabel(w.hour12), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		w.hour12 = !w.hour12
		w.rememberLook()
	}}
	if w.hour12 {
		format.icon = iconFormat12
	}
	if w.face != faceFlip {
		format.disabled = true
		format.label = w.lang.tr("format_unavailable")
		format.onClick = nil
	}
	themeIcon := iconSun
	if w.isDark() {
		themeIcon = iconMoon
	}
	theme := toolbarControl{icon: themeIcon, label: w.themeLabel(), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: w.toggleTheme}
	if !faceHasTheme(w.face) {
		theme.disabled = true
		theme.label = w.lang.tr("theme_unavailable")
		theme.onClick = nil
	}
	settings := toolbarControl{icon: iconSettings, label: w.lang.tr("settings_title"), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: w.openSettings}
	if w.openSettings == nil {
		settings.disabled = true
		settings.onClick = nil
	}
	pinColor, pinHover := iconColor, iconHoverColor
	if w.pinned {
		pinColor, pinHover = pinActiveColor, pinActiveColor
	}
	return [5]toolbarControl{
		format,
		theme,
		settings,
		{icon: iconPin, label: w.pinLabel(w.pinned), filled: w.pinned, color: pinColor, hoverColor: pinHover, hoverBg: controlHoverBg, onClick: func() {
			w.setPinned(!w.pinned)
		}},
		{icon: iconClose, label: w.lang.tr("close"), color: iconColor, hoverColor: closeHoverColor, hoverBg: closeHoverBg, onClick: func() {
			if w.closeWin != nil {
				go w.closeWin()
			}
		}},
	}
}

// fitSpanText trims s (adding an ellipsis) so it fits within maxW in span's
// font.
func fitSpanText(p *ui.Painter, s string, span ui.Span, maxW float32) string {
	if maxW <= 0 {
		return ""
	}
	span.Text = s
	if w, _ := p.MeasureText(0, span); w <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		span.Text = string(runes) + "…"
		if w, _ := p.MeasureText(0, span); w <= maxW {
			return span.Text
		}
	}
	return "…"
}

func (w *widget) placePicker(c *ui.Context, m toolbarMetrics, trans faceTransition) {
	sel := ui.SelectBase(c.Key("place"), &w.zone)
	if sel.Open() {
		w.menuOpen = true
	}
	trigger := sel.Trigger.Width(placeTriggerW).Height(m.button).Radius(m.button / 2).Label(w.lang.tr("choose_place"))
	hovered := trigger.Hovered()
	pressed := trigger.Pressed()
	bg := ui.Transparent
	fg := iconColor
	if hovered {
		bg = controlHoverBg
		fg = iconHoverColor
	}
	if pressed {
		bg = controlPressBg
	}
	trigger.Background(bg)
	trigger.Children(func() {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			area := ui.Rect{X: r.X + 8, Y: r.Y, W: r.W - 22, H: r.H}
			fontSize := float32(10)
			curCity := w.lang.placeCity(w.place().ID)
			drawCity := func(s string, alpha, dy float32) {
				if alpha <= 0.001 || s == "" {
					return
				}
				span := ui.Span{Text: s, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: fontSize, Weight: 600, Color: fg.Alpha(alpha)}
				span.Text = fitSpanText(p, s, span, area.W)
				drawCenteredSpan(p, area.X+area.W/2, r.Y+r.H/2+dy, span)
			}
			if trans.Active && trans.FromZone >= 0 && trans.FromZone < len(clock.Places) && trans.FromZone != w.zone {
				oldCity := w.lang.placeCity(clock.Places[trans.FromZone].ID)
				if oldCity != curCity {
					prog := trans.Progress
					p.Clip(area, 0, func() {
						drawCity(oldCity, 1-prog, -3.5*prog)
						drawCity(curCity, prog, 3.5*(1-prog))
					})
				} else {
					drawCity(curCity, 1, 0)
				}
			} else {
				drawCity(curCity, 1, 0)
			}
			chx := r.X + r.W - 8.5
			chy := r.Y + r.H/2 - 0.5
			p.StrokePolyline([][2]float32{{chx - 2.2, chy - 1.0}, {chx, chy + 1.4}, {chx + 2.2, chy - 1.0}}, 1.3, fg.Alpha(0.75))
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(12).Background(pillColor).Border(1, pillBorder).MaxHeight(272)
		pinnedSet := map[string]bool{}
		var pinned, others []int
		for _, id := range w.pinnedIDs() {
			i, ok := clock.FindPlace(id)
			if !ok {
				continue
			}
			canon := clock.Places[i].ID
			if pinnedSet[canon] {
				continue
			}
			pinnedSet[canon] = true
			pinned = append(pinned, i)
		}
		for _, idx := range clock.MenuOrder() {
			if !pinnedSet[clock.Places[idx].ID] {
				others = append(others, idx)
			}
		}
		item := func(idx int, isPinned bool) {
			id := clock.Places[idx].ID
			label := w.lang.placeLabel(id)
			ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
				row := sel.Item(idx).Grow(1).Height(24).Padding(0, 8).Radius(7)
				if row.Highlighted() {
					row.Background(controlHoverBg)
				}
				textColor := idleLabelColor
				if idx == w.zone {
					textColor = faceColor
				}
				row.Children(func() {
					centeredUI(c, label, 11, 0, textColor)
				})
				pinText := w.lang.trf("pin_place_fmt", label)
				if isPinned {
					pinText = w.lang.trf("unpin_place_fmt", label)
				}
				pb := ui.ButtonBase(c.Key("place-pin-" + id)).Width(22).Height(22).Radius(999).Label(pinText)
				hovered := pb.Hovered()
				bg := ui.Transparent
				if hovered {
					bg = controlHoverBg
					if pb.Pressed() {
						bg = controlPressBg
					}
				}
				pb.Background(bg)
				pb.Draw(func(p *ui.Painter, r ui.Rect) {
					fg := idleLabelColor.Alpha(0.55)
					if isPinned {
						fg = pinActiveColor
					} else if hovered {
						fg = iconHoverColor
					}
					drawToolbarIcon(p, iconPin, r.X+r.W/2, r.Y+r.H/2, 22, fg, isPinned)
				})
				pb.OnClick(func() {
					w.togglePinned(id)
				})
			})
		}
		ui.Scroll(c).Shrink(1).Padding(0, 12, 0, 0).Children(func() {
			if len(pinned) > 0 {
				ui.Text(c, w.lang.tr("pinned")).FontSize(9).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).Padding(4, 8)
				for _, idx := range pinned {
					item(idx, true)
				}
				if len(others) > 0 {
					ui.Box(c).Height(1).Margin(4, 4, 4, 4).Background(pillBorder)
				}
			}
			if len(others) > 0 {
				ui.Text(c, w.lang.tr("all_places")).FontSize(9).FontWeight(700).TextColor(idleLabelColor.Alpha(0.55)).Padding(4, 8)
				for _, idx := range others {
					item(idx, false)
				}
			}
		})
	})
	if sel.Trigger.Changed() {
		w.rememberLook()
	}
}

func (w *widget) facePicker(c *ui.Context, m toolbarMetrics) {
	sel := ui.SelectBase(c.Key("face"), &w.face)
	if sel.Open() {
		w.menuOpen = true
	}
	triggerW := m.button + faceTriggerExtra
	trigger := sel.Trigger.Width(triggerW).Height(m.button).Radius(m.button / 2).Label(w.lang.tr("choose_face"))
	hovered := trigger.Hovered()
	pressed := trigger.Pressed()
	bg := ui.Transparent
	fg := iconColor
	if hovered {
		bg = controlHoverBg
		fg = iconHoverColor
	}
	if pressed {
		bg = controlPressBg
	}
	trigger.Background(bg)
	trigger.Children(func() {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			cx := r.X + r.W*0.43
			cy := r.Y + r.H/2
			drawFaceIcon(p, w.face, cx, cy, m.button, fg)
			chx := r.X + r.W - 8.5
			chy := cy - 0.5
			p.StrokePolyline([][2]float32{{chx - 2.2, chy - 1.0}, {chx, chy + 1.4}, {chx + 2.2, chy - 1.0}}, 1.3, fg.Alpha(0.75))
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Margin(4, 0, 0, 0).Padding(4).Radius(12).Background(pillColor).Border(1, pillBorder)
		for i := 0; i < faceCount; i++ {
			item := sel.Item(i).Padding(5, 8).Radius(8)
			if item.Highlighted() {
				item.Background(controlHoverBg)
			}
			textColor := idleLabelColor
			if i == w.face {
				textColor = faceColor
			}
			item.Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(18).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
						drawFaceIcon(p, i, r.X+r.W/2, r.Y+r.H/2, 20, textColor)
					})
					centeredUI(c, w.lang.faceLabel(i), 11, 0, textColor)
				})
			})
		}
	})
	if sel.Trigger.Changed() {
		w.rememberLook()
	}
}

func toolbarIconButton(c *ui.Context, spec toolbarControl, size float32) {
	width := size
	if spec.icon == iconFormat12 || spec.icon == iconFormat24 {
		width = size + formatButtonExtra
	}
	b := ui.ButtonBase(c).Width(width).Height(size).Radius(999).Label(spec.label).Disabled(spec.disabled).DimDisabled(false)
	hovered := b.Hovered() && !spec.disabled
	bg := ui.Transparent
	fg := spec.color
	if hovered {
		bg = spec.hoverBg
		fg = spec.hoverColor
		if b.Pressed() && spec.icon != iconClose {
			bg = controlPressBg
		}
	}
	if spec.disabled {
		fg = spec.color.Alpha(0.28)
	}
	b.Background(bg)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		drawToolbarIcon(p, spec.icon, r.X+r.W/2, r.Y+r.H/2, size, fg, spec.filled)
		if spec.badge {
			var dot ui.Path
			dot.Circle(r.X+r.W/2+size*0.31, r.Y+r.H/2-size*0.31, size*0.11)
			p.FillPath(&dot, pinActiveColor)
		}
	})
	if spec.onClick != nil {
		b.OnClick(spec.onClick)
	}
}

// updateNotice draws the clickable top-right update button while a newer
// version is available; it opens the Software Update window.
func (w *widget) updateNotice(c *ui.Context) {
	if w.updateAvailable == "" || w.now != nil {
		return
	}
	accessible := w.lang.trf("update_available_fmt", w.updateAvailable)
	text := w.lang.trf("update_notice_fmt", w.updateAvailable)
	span := ui.Span{Text: text, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: 11, Weight: 600, Color: faceColor}
	tw, _ := centeredSpanSize(span)
	const padX, dotSize, gap = float32(10), float32(8), float32(6)
	width := padX + dotSize + gap + tw + padX
	b := ui.ButtonBase(c.Key("update-notice")).Label(accessible).Absolute().Right(12).Top(toolbarHeight + 8).Width(width).Height(28).Radius(999)
	hovered := b.Hovered()
	bg := pillColor
	border := ui.RGBA(247, 242, 232, 0.16)
	if hovered {
		bg = ui.RGBA(52, 49, 43, 0.97)
		border = ui.RGBA(247, 242, 232, 0.28)
	}
	if b.Pressed() {
		bg = ui.RGBA(62, 58, 50, 0.98)
	}
	b.Background(bg).Border(1, border).Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.28))
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		cy := r.Y + r.H/2
		var dot ui.Path
		dot.Circle(r.X+padX+dotSize/2, cy, dotSize/2)
		p.FillPath(&dot, pinActiveColor)
		textCenter := r.X + padX + dotSize + gap + tw/2
		drawCenteredSpan(p, textCenter, cy, span)
	})
	if w.checkUpdate != nil {
		b.OnClick(w.checkUpdate)
	}
}
func (w *widget) resizeHandle(c *ui.Context, dragging bool) {
	box := ui.Box(c).Absolute().Right(0).Bottom(0).Width(resizeZone).Height(resizeZone).Cursor(ui.CursorResizeNWSE)
	hovered := box.Hovered() && !dragging
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		x := r.X + resizeZone - handleSize - handleInset
		y := r.Y + resizeZone - handleSize - handleInset
		h := ui.Rect{X: x, Y: y, W: handleSize, H: handleSize}
		fg := iconColor
		width := float32(1.8)
		if dragging {
			fg, width = pinActiveColor, 2.2
		} else if hovered {
			fg, width = iconHoverColor, 2.0
		}
		pts := [][2]float32{
			{h.X + 7, h.Y + h.H - 8},
			{h.X + h.W - 8, h.Y + h.H - 8},
			{h.X + h.W - 8, h.Y + 7},
		}
		// A dark under-stroke keeps the background-less polyline legible on
		// light desktops; the light stroke carries it on dark ones.
		p.StrokePolyline(pts, width+2.8, ui.RGBA(12, 12, 12, 0.62))
		p.StrokePolyline(pts, width, fg)
	})
	if dragging {
		badge := ui.Box(c).Absolute().Right(handleInset).Bottom(resizeZone + 2).Width(54).Height(20)
		badge.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, pillColor, 6)
			p.Stroke(r, pillBorder, 6, 1)
			span := ui.Span{Text: fmt.Sprintf("%d px", w.dragSide), Size: 10, Weight: 600, Color: faceColor}
			tw, th := p.MeasureText(0, span)
			p.RichText(r.X+(r.W-tw)/2, r.Y+(r.H-th)/2, 0, span)
		})
	}
}

func drawToolbarIcon(p *ui.Painter, icon toolbarIcon, cx, cy, size float32, color ui.Color, filled bool) {
	switch icon {
	case iconClose:
		d := size * 0.19
		p.StrokePolyline([][2]float32{{cx - d, cy - d}, {cx + d, cy + d}}, 1.7, color)
		p.StrokePolyline([][2]float32{{cx + d, cy - d}, {cx - d, cy + d}}, 1.7, color)
	case iconPin:
		s := size * 0.62 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			if filled {
				p.FillPath(pinIcon, color)
			} else {
				p.StrokePath(pinIcon, 1.8/s, color)
			}
		})
	case iconSun:
		rad := size * 0.14
		var sun ui.Path
		sun.Circle(cx, cy, rad)
		p.StrokePath(&sun, 1.5, color)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			x0 := cx + float32(math.Sin(a))*rad*1.65
			y0 := cy - float32(math.Cos(a))*rad*1.65
			x1 := cx + float32(math.Sin(a))*rad*2.25
			y1 := cy - float32(math.Cos(a))*rad*2.25
			p.Line(x0, y0, x1, y1, 1.5, color)
		}
	case iconMoon:
		s := size * 0.62 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			p.FillPath(moonIcon, color)
		})
	case iconFormat12, iconFormat24:
		text := "24h"
		if icon == iconFormat12 {
			text = "12h"
		}
		span := ui.Span{Text: text, Font: "Bahnschrift, DIN Alternate, Segoe UI", Size: size * 0.42, Weight: 700, Color: color}
		drawCenteredSpan(p, cx, cy, span)
	case iconUpdate:
		s := size * 0.68 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			p.FillPath(updateIcon, color)
		})
	case iconSettings:
		s := size * 0.70 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			p.FillPath(settingsIcon, color)
		})
	}
}

func drawFaceIcon(p *ui.Painter, face int, cx, cy, size float32, color ui.Color) {
	switch face {
	case faceHandwritten:
		s := size * 0.62 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			p.StrokePath(handIcon, 2.1/s, color)
		})
	case faceFlip:
		r := ui.Rect{X: cx - size*0.22, Y: cy - size*0.27, W: size * 0.44, H: size * 0.54}
		p.Stroke(r, color, size*0.08, 1.4)
		p.Line(cx-size*0.19, cy, cx+size*0.19, cy, 1.4, color)
		p.Line(cx-size*0.14, cy-size*0.11, cx-size*0.14, cy+size*0.11, 1.4, color)
		p.Line(cx+size*0.14, cy-size*0.11, cx+size*0.14, cy+size*0.11, 1.4, color)
	case faceScript:
		span := ui.Span{Text: "12", Font: handFont, Size: size * 0.52, Weight: 600, Color: color}
		w, h := p.MeasureText(0, span)
		p.RichText(cx-w/2, cy-h/2-size*0.03, 0, span)
	default:
		rad := size * 0.27
		var dial ui.Path
		dial.Circle(cx, cy, rad)
		p.StrokePath(&dial, 1.5, color)
		p.Line(cx, cy, cx, cy-rad*0.55, 1.5, color)
		p.Line(cx, cy, cx+rad*0.45, cy+rad*0.12, 1.5, color)
	}
}

func windowOptions(w *widget) mygo.WindowOptions {
	opts := mygo.WindowOptions{
		Title:         "Global Clock",
		Width:         defaultSize,
		Height:        defaultSize,
		Frameless:     true,
		Transparent:   true,
		AlwaysOnTop:   defaultPinned,
		DisableResize: true,
		DisableShadow: true,
		SkipTaskbar:   true,
		Content:       ui.View(w.view),
	}
	if w.now == nil {
		opts.StateKey = stateKey
	}
	return opts
}

// dataDirOverride resolves GLOBAL_CLOCK_DATA_DIR to the absolute directory to
// use instead of the default user-data directory, creating it, or returns ""
// when the variable is unset. Parallel instances — for example one dev build
// per git worktree — then keep separate settings.json, window-state and
// locale files instead of sharing them with each other and the installed app.
func dataDirOverride(env string) (string, error) {
	if env == "" {
		return "", nil
	}
	abs, err := filepath.Abs(env)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	return abs, nil
}

func main() {
	dir, err := dataDirOverride(os.Getenv("GLOBAL_CLOCK_DATA_DIR"))
	if err != nil {
		log.Fatalf("GLOBAL_CLOCK_DATA_DIR: %v", err)
	}
	if dir != "" {
		mygo.App.SetPath(mygo.PathUserData, dir)
	}
	shot := flag.String("shot", "", "render wall time HH:MM:SS in the chosen place, write a PNG, and exit")
	utc := flag.String("utc", "", "render RFC3339 instant in the chosen place, write a PNG, and exit")
	zone := flag.String("zone", "", "place to show: Shanghai, Belgrade, or a place id/name")
	out := flag.String("out", "clock.png", "PNG path written by --shot or --utc")
	faceFlag := flag.String("face", "", "face drawn by --shot or --utc: classic, handwritten, flip, or script")
	darkFlag := flag.Bool("dark", false, "draw the dark face with --shot or --utc")
	hour12Flag := flag.Bool("hour12", false, "use 12-hour time with --shot or --utc, or start live in 12-hour mode")
	langFlag := flag.String("lang", "", "UI language: en or zh-Hans (default follows the system)")
	flag.Parse()

	place, err := placeByName(*zone)
	if err != nil {
		log.Fatal(err)
	}

	w := &widget{zone: placeIndex(place), pinned: defaultPinned}
	if *langFlag != "" {
		w.lang = resolveLang(*langFlag)
	}
	fixed := *utc != "" || *shot != ""
	if fixed {
		if *faceFlag != "" {
			f, ok := faceByName(*faceFlag)
			if !ok {
				log.Fatalf("--face: unknown face %q", *faceFlag)
			}
			w.face = f
		}
		if *darkFlag {
			w.theme = "dark"
		}
		w.hour12 = *hour12Flag
	}
	if *utc != "" {
		fixedAt, err := fixedUTC(*utc, place)
		if err != nil {
			log.Fatal(err)
		}
		w.now = func(time.Time) time.Time { return fixedAt }
		runShot(w, *out)
		return
	}
	if *shot != "" {
		fixedAt, err := fixedTime(*shot, place)
		if err != nil {
			log.Fatal(err)
		}
		w.now = func(time.Time) time.Time { return fixedAt }
		runShot(w, *out)
		return
	}

	if mygo.App.Version() == "" {
		// Plain go builds carry no package version; packaged mygo builds
		// report the version from mygo.json instead.
		mygo.App.SetVersion(appVersion)
	}
	mygo.App.SetLanguages("en", "zh-Hans")
	w.systemLang = resolveLang(mygo.App.Locale())
	w.lang = w.systemLang
	if *langFlag != "" {
		w.lang = resolveLang(*langFlag)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		if w.present != nil {
			w.present()
		}
	})
	mygo.App.WhenReady(func() {
		p := prefs{}
		path := ""
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			path = filepath.Join(dir, settingsFile)
			p = loadPrefs(path)
		}
		w.langPref = normalizeLanguage(p.Language)
		w.lang = languageForPref(w.langPref, w.systemLang)
		if *langFlag != "" {
			w.lang = resolveLang(*langFlag)
		}
		w.loginOpen = mygo.App.OpenAtLogin
		w.loginSet = mygo.App.SetOpenAtLogin
		w.startAtLogin = mygo.App.OpenAtLogin()
		if *zone == "" && p.Zone != "" {
			if idx, ok := clock.FindPlace(p.Zone); ok {
				w.zone = idx
			}
		}
		if *faceFlag != "" {
			if f, ok := faceByName(*faceFlag); ok {
				p.Face = f
			} else {
				log.Printf("--face: unknown face %q", *faceFlag)
			}
		}
		if *darkFlag {
			p.Theme = "dark"
		}
		if *hour12Flag {
			p.Hour12 = true
		}
		w.face, w.hour12 = p.Face, p.Hour12
		w.theme = normalizeTheme(p.Theme)
		if *darkFlag {
			w.theme = "dark"
		}
		w.systemDark = mygo.Theme.IsDark()
		w.pinnedPlaces = normalizePinned(p.Pinned)
		if path != "" {
			save := coalesce(func(next prefs) { _ = savePrefs(path, next) })
			w.saveLook = save
		}
		settings := &settingsWindow{w: w}
		w.openSettings = settings.open
		win := mygo.NewWindow(windowOptions(w))
		wireWindow(w, win)
		mygo.Theme.OnUpdated(func() {
			w.setSystemDark(mygo.Theme.IsDark())
			w.notifyChanged()
		})
		update := newAppUpdater(w, win, w.lang)
		w.checkUpdate = update.open
		update.startBackground()
		w.tray = newTrayController(w, trayActions{
			showHide: func() {
				if win.IsVisible() {
					win.Hide()
				} else {
					win.Show()
					win.Focus()
				}
			},
			settings:     settings.open,
			checkUpdates: update.open,
			quit:         mygo.App.Quit,
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func placeByName(name string) (clock.Place, error) {
	if name == "" {
		return clock.Places[0], nil
	}
	q := strings.ToLower(strings.TrimSpace(name))
	if q == "shenzhen" || q == "huizhou" || q == "深圳" || q == "惠州" {
		return clock.Places[1], nil
	}
	if i, ok := clock.FindPlace(q); ok {
		return clock.Places[i], nil
	}
	for _, lang := range []Lang{langEN, langZH} {
		for _, p := range clock.Places {
			pt := lang.placeText(p.ID)
			candidates := []string{
				strings.ToLower(p.ZoneName),
				strings.ToLower(pt.City),
				strings.ToLower(pt.Country),
				strings.ToLower(pt.Country + " " + pt.City),
				strings.ToLower(pt.Country + " · " + pt.City),
				strings.ToLower(pt.Country + " " + pt.City),
			}
			for _, c := range candidates {
				if c == q {
					return p, nil
				}
			}
		}
	}
	return clock.Place{}, fmt.Errorf("--zone: unknown place %q", name)
}

func placeIndex(place clock.Place) int {
	if i, ok := clock.FindPlace(place.ID); ok {
		return i
	}
	return 0
}

func coalesce[T any](apply func(T)) func(T) {
	ch := make(chan T, 1)
	go func() {
		for v := range ch {
			apply(v)
		}
	}()
	return func(v T) {
		for {
			select {
			case ch <- v:
				return
			default:
			}
			select {
			case <-ch:
			default:
			}
		}
	}
}

func resizeLimit(x, y int, work mygo.Rectangle) int {
	limit := maxSide
	if work.Width > 0 && work.Height > 0 {
		limit = max(minSide, min(limit, min(work.X+work.Width-x, work.Y+work.Height-y)))
	}
	return limit
}

func wireWindow(w *widget, win *mygo.Window) {
	w.resize = coalesce(func(side int) {
		b := win.Bounds()
		b.Width, b.Height = side, side
		win.SetBounds(b)
	})
	w.workLimit = func() int {
		b := win.Bounds()
		d := mygo.Screen.DisplayMatching(mygo.Rectangle{X: b.X, Y: b.Y, Width: maxSide, Height: maxSide})
		return resizeLimit(b.X, b.Y, d.WorkArea)
	}
	w.closeWin = win.Close
	w.pin = win.SetAlwaysOnTop
	w.refresh = win.Invalidate
	w.present = func() {
		win.Show()
		win.Restore()
		win.Focus()
	}
}

func fixedTime(hhmmss string, place clock.Place) (time.Time, error) {
	parsed, err := time.Parse("15:04:05", hhmmss)
	if err != nil {
		return time.Time{}, fmt.Errorf("--shot: %w", err)
	}
	today := time.Now().In(place.Zone)
	return time.Date(today.Year(), today.Month(), today.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, place.Zone), nil
}

func fixedUTC(rfc3339 string, place clock.Place) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return time.Time{}, fmt.Errorf("--utc: %w", err)
	}
	return parsed.In(place.Zone), nil
}

func runShot(w *widget, out string) {
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(windowOptions(w))
		wireWindow(w, win)
		win.OnReadyToShow(func() {
			go capture(win, out)
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func capture(win *mygo.Window, out string) {
	// The window is ready after its first frame, so the first capture
	// should succeed; the deadline only bounds a failure.
	deadline := time.Now().Add(5 * time.Second)
	for {
		png, err := win.CapturePage()
		if err == nil {
			if err := os.WriteFile(out, png, 0o644); err != nil {
				log.Printf("global-clock: writing %s: %v", out, err)
				mygo.App.Exit(1)
			}
			mygo.App.Quit()
			return
		}
		if time.Now().After(deadline) {
			log.Printf("global-clock: capture gave up: %v", err)
			mygo.App.Exit(1)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
