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
	theme           string
	systemDark      bool
	hour12          bool
	handFont        string
	pinned          bool
	dragging        bool
	interacting     bool
	menu            dropdownKind
	menuHost        dropdownHost
	placeAnchor     ui.Rect
	faceAnchor      ui.Rect
	windowSize      int
	dragStartX      float32
	dragStartY      float32
	dragStart       int
	dragSide        int
	dragMax         int
	workLimit       func() int
	resize          func(int)
	resizeCentered  func(int)
	closeWin        func()
	pin             func(bool)
	saveLook        func(prefs)
	checkUpdate     func()
	openSettings    func()
	updateAvailable string
	refresh         func()
	pinChanged      func(bool)
	settingsAnchor  ui.Rect
	tray            *trayController
	present         func()
	lang            Lang
	systemLang      Lang
	langPref        string
	loginOpen       func() bool
	loginSet        func(bool) error
	startAtLogin    bool
	loginErr        bool
	pinnedPlaces    []string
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
	compactPadX       = 3
	compactPadY       = 2
	fullToolbarMin    = 260
	compactExtrasMin  = 160
	defaultPinned     = true
	stateKey          = "main-v5"
	minSide           = 130
	defaultSize       = minSide
	shotSize          = 320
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
	wheelZoomRate     = 0.0011
	wheelZoomMaxExp   = 0.18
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

func (w *widget) isDark() bool {
	switch w.theme {
	case "dark":
		return true
	case "light":
		return false
	}
	return w.systemDark
}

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
	w.refreshDropdown()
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

func (w *widget) setHandFont(id string) {
	id = normalizeHandFont(id)
	if w.handFont == id {
		return
	}
	w.handFont = id
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) handFontFamily() string {
	return handFontFamily(w.handFont)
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

func (w *widget) setSystemDark(dark bool) {
	w.systemDark = dark
}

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

func (w *widget) isPinned(id string) bool {
	for _, p := range w.pinnedPlaces {
		if p == id {
			return true
		}
	}
	return false
}

func (w *widget) togglePinned(id string) {
	next := make([]string, 0, len(w.pinnedPlaces)+1)
	found := false
	for _, p := range w.pinnedPlaces {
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
	w.refreshDropdown()
}

func (w *widget) rememberLook() {
	if w.saveLook != nil {
		pins := make([]string, len(w.pinnedPlaces))
		copy(pins, w.pinnedPlaces)
		w.saveLook(prefs{Face: w.face, Theme: w.theme, Hour12: w.hour12, Zone: w.place().ID, Pinned: pins, Language: w.langPref, Font: w.handFont})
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

func faceInsetFor(size float32) float32 {
	if size <= minSide {
		return 0
	}
	if size >= fullToolbarMin {
		return toolbarHeight
	}
	return toolbarHeight * (size - minSide) / (fullToolbarMin - minSide)
}

func compactToolbar(size float32) bool {
	return size < fullToolbarMin
}

func tinyToolbar(size float32) bool {
	return size < compactExtrasMin
}

func toolbarMetricsFor(size float32) toolbarMetrics {
	if compactToolbar(size) {
		return toolbarMetrics{font: 10, button: 20, gap: 1, segPadX: 1, segPadY: 2}
	}
	return toolbarMetrics{font: 10, button: 22, gap: 2, segPadX: 2, segPadY: 3}
}

func toolbarHeightFor(float32) float32 {
	return toolbarHeight
}

func resizeZoneFor(size int) float32 {
	if compactToolbar(float32(size)) {
		return 32
	}
	return resizeZone
}

func handleSizeFor(size int) float32 {
	if compactToolbar(float32(size)) {
		return 18
	}
	return handleSize
}

func handleInsetFor(size int) float32 {
	if compactToolbar(float32(size)) {
		return 6
	}
	return handleInset
}

func resizedSide(start int, dx, dy float32) int {
	delta := dx
	if math.Abs(float64(dy)) > math.Abs(float64(dx)) {
		delta = dy
	}
	return min(max(start+int(math.Round(float64(delta))), minSide), maxSide)
}

func centeredResizeLeft(oldX, oldW, newW int) int {
	return oldX - (newW-oldW)/2
}

func (w *widget) inResizeZone(x, y float32) bool {
	cut := float32(w.windowSize) - resizeZoneFor(w.windowSize)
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
		if w.menu != dropdownNone || w.dragging || ev.DY == 0 {
			return false
		}
		exp := math.Min(math.Max(-float64(ev.DY)*wheelZoomRate, -wheelZoomMaxExp), wheelZoomMaxExp)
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
		if w.resizeCentered != nil {
			w.resizeCentered(target)
		} else if w.resize != nil {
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
		startHands := handsFor(oldNow, w.hour12)
		if w.placeAnimating {
			raw := clamp01(float64(rawNow.Sub(w.placeAnimStart)) / float64(placeAnimDuration))
			startHands = lerpHands(w.placeFromHands, startHands, easeInOut(raw))
		}
		w.placeFromHands = startHands
		w.placeFromText = scriptTimeText(oldNow, w.hour12, w.lang)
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
	hands := handsFor(now, w.hour12)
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
	shown := root.Hovered() || w.dragging || w.interacting || w.menu != dropdownNone

	dark := w.isDark()
	handFamily := w.handFontFamily()
	inset := faceInsetFor(float32(wSize))
	ui.Box(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
		fr := ui.Rect{X: r.X, Y: r.Y + inset, W: r.W, H: r.H - inset}
		if faceSwitching && w.switchFrom != w.face {
			p.Clip(fr, 0, func() {
				h := fr.H
				p.Transform(ui.Translation(0, -faceSwitch*h), 0, 0, func() {
					drawFace(p, fr, w.switchFrom, dark, w.hour12, now, hands, faceAnim{}, w.lang, trans, handFamily, inset)
				})
				p.Transform(ui.Translation(0, (1-faceSwitch)*h), 0, 0, func() {
					drawFace(p, fr, w.face, dark, w.hour12, now, hands, anim, w.lang, trans, handFamily, inset)
				})
			})
			return
		}
		drawFace(p, fr, w.face, dark, w.hour12, now, hands, anim, w.lang, trans, handFamily, inset)
	})
	w.updateNotice(c)
	w.toolbar(c, shown, trans)
	if shown {
		w.resizeHandle(c, w.dragging)
	}
	if w.now != nil {
		return
	}
	if anim.Active || trans.Active || faceSwitching {
		c.AnimationFrame()
	}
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
	size := float32(w.windowSize)
	m := toolbarMetricsFor(size)
	padX, padY := float32(toolbarPadX), float32(toolbarPadY)
	if compactToolbar(size) {
		padX, padY = compactPadX, compactPadY
	}
	strip := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(toolbarHeight)
	strip.Children(func() {
		if !shown {
			return
		}
		ui.Row(c).Fill().Center().Children(func() {
			pill := ui.Row(c).Padding(padY, padX).Gap(m.gap).Radius(999).Background(pillColor).Border(1, pillBorder).Shadow(0, 2, 10, 0, pillShadow)
			pill.Children(func() {
				w.placeTrigger(c, m, trans, compactToolbar(size))
				w.faceTrigger(c, m, compactToolbar(size))
				for _, spec := range w.toolbarControls(size) {
					b := toolbarIconButton(c, spec, m.button, compactToolbar(size))
					if spec.icon == iconSettings {
						w.settingsAnchor = b.Bounds()
					}
				}
			})
		})
	})
}

func (w *widget) toolbarControls(size float32) []toolbarControl {
	format := toolbarControl{icon: iconFormat24, label: w.formatLabel(w.hour12), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		w.hour12 = !w.hour12
		w.rememberLook()
	}}
	if w.hour12 {
		format.icon = iconFormat12
	}
	themeIcon := iconSun
	if w.isDark() {
		themeIcon = iconMoon
	}
	theme := toolbarControl{icon: themeIcon, label: w.themeLabel(), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: w.toggleTheme}
	settings := toolbarControl{icon: iconSettings, label: w.lang.tr("settings_title"), badge: w.updateAvailable != "" && compactToolbar(size), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		w.toggleDropdown(dropdownSettings, w.settingsAnchor)
	}}
	pinColor, pinHover := iconColor, iconHoverColor
	if w.pinned {
		pinColor, pinHover = pinActiveColor, pinActiveColor
	}
	pin := toolbarControl{icon: iconPin, label: w.pinLabel(w.pinned), filled: w.pinned, color: pinColor, hoverColor: pinHover, hoverBg: controlHoverBg, onClick: func() {
		w.setPinned(!w.pinned)
	}}
	close := toolbarControl{icon: iconClose, label: w.lang.tr("close"), color: iconColor, hoverColor: closeHoverColor, hoverBg: closeHoverBg, onClick: func() {
		if w.closeWin != nil {
			go w.closeWin()
		}
	}}
	if tinyToolbar(size) {
		return []toolbarControl{settings, pin, close}
	}
	return []toolbarControl{format, theme, settings, pin, close}
}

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

func (w *widget) placeTrigger(c *ui.Context, m toolbarMetrics, trans faceTransition, compact bool) {
	width := float32(placeTriggerW)
	if compact {
		width = m.button
	}
	trigger := ui.ButtonBase(c.Key("place-trigger")).Width(width).Height(m.button).Radius(m.button / 2).Label(w.lang.tr("choose_place"))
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
			if compact {
				drawPlaceIcon(p, r.X+r.W/2, r.Y+r.H/2, m.button, fg)
				return
			}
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
	w.placeAnchor = trigger.Bounds()
	trigger.OnClick(func() {
		w.toggleDropdown(dropdownPlace, w.placeAnchor)
	})
}

func (w *widget) faceTrigger(c *ui.Context, m toolbarMetrics, compact bool) {
	triggerW := m.button + faceTriggerExtra
	if compact {
		triggerW = m.button
	}
	trigger := ui.ButtonBase(c.Key("face-trigger")).Width(triggerW).Height(m.button).Radius(m.button / 2).Label(w.lang.tr("choose_face"))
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
			cy := r.Y + r.H/2
			if compact {
				drawFaceIcon(p, w.face, r.X+r.W/2, cy, m.button, fg, w.handFontFamily())
				return
			}
			cx := r.X + r.W*0.43
			drawFaceIcon(p, w.face, cx, cy, m.button, fg, w.handFontFamily())
			chx := r.X + r.W - 8.5
			chy := cy - 0.5
			p.StrokePolyline([][2]float32{{chx - 2.2, chy - 1.0}, {chx, chy + 1.4}, {chx + 2.2, chy - 1.0}}, 1.3, fg.Alpha(0.75))
		})
	})
	w.faceAnchor = trigger.Bounds()
	trigger.OnClick(func() {
		w.toggleDropdown(dropdownFace, w.faceAnchor)
	})
}

func toolbarIconButton(c *ui.Context, spec toolbarControl, size float32, compact bool) ui.Element {
	width := size
	if !compact && (spec.icon == iconFormat12 || spec.icon == iconFormat24) {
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
	return b
}

func (w *widget) openSettingsMenu() {
	anchor := w.settingsAnchor
	if anchor.W <= 0 || anchor.H <= 0 {
		side := w.windowSize
		if side <= 0 {
			side = defaultSize
		}
		anchor = ui.Rect{X: float32(side) - 32, Y: 4, W: 24, H: 24}
	}
	w.openDropdown(dropdownSettings, anchor)
}

func (w *widget) updateNotice(c *ui.Context) {
	if w.updateAvailable == "" || w.now != nil || compactToolbar(float32(w.windowSize)) {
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
	zone := resizeZoneFor(w.windowSize)
	hs := handleSizeFor(w.windowSize)
	inset := handleInsetFor(w.windowSize)
	box := ui.Box(c).Absolute().Right(0).Bottom(0).Width(zone).Height(zone).Cursor(ui.CursorResizeNWSE)
	hovered := box.Hovered() && !dragging
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		x := r.X + zone - hs - inset
		y := r.Y + zone - hs - inset
		h := ui.Rect{X: x, Y: y, W: hs, H: hs}
		fg := iconColor
		width := float32(1.8)
		if dragging {
			fg, width = pinActiveColor, 2.2
		} else if hovered {
			fg, width = iconHoverColor, 2.0
		}
		pad, edge := float32(7), float32(8)
		if hs != handleSize {
			pad, edge = 5, 5
		}
		pts := [][2]float32{
			{h.X + pad, h.Y + h.H - edge},
			{h.X + h.W - edge, h.Y + h.H - edge},
			{h.X + h.W - edge, h.Y + pad},
		}
		p.StrokePolyline(pts, width+2.8, ui.RGBA(12, 12, 12, 0.62))
		p.StrokePolyline(pts, width, fg)
	})
	if dragging {
		badge := ui.Box(c).Absolute().Right(inset).Bottom(zone + 2).Width(54).Height(20)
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

func drawPlaceIcon(p *ui.Painter, cx, cy, size float32, color ui.Color) {
	rad := size * 0.27
	var globe ui.Path
	globe.Circle(cx, cy, rad)
	p.StrokePath(&globe, 1.4, color)
	p.Line(cx-rad, cy, cx+rad, cy, 1.4, color)
	var meridian ui.Path
	meridian.MoveTo(cx, cy-rad)
	meridian.CubeTo(cx-rad*0.9, cy-rad*0.5, cx-rad*0.9, cy+rad*0.5, cx, cy+rad)
	meridian.CubeTo(cx+rad*0.9, cy+rad*0.5, cx+rad*0.9, cy-rad*0.5, cx, cy-rad)
	p.StrokePath(&meridian, 1.4, color)
}

func drawFaceIcon(p *ui.Painter, face int, cx, cy, size float32, color ui.Color, handFamily string) {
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
		span := ui.Span{Text: "12", Font: handFamily, Size: size * 0.52, Weight: 600, Color: color}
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
	size := defaultSize
	if w.now != nil {
		size = shotSize
	}
	opts := mygo.WindowOptions{
		Title:         "Global Clock",
		Width:         size,
		Height:        size,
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

	w := &widget{zone: placeIndex(place), pinned: defaultPinned, pinnedPlaces: defaultPinnedPlaces()}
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
		if *hour12Flag {
			p.Hour12 = true
		}
		w.face, w.hour12, w.handFont = p.Face, p.Hour12, p.Font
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
		win := mygo.NewWindow(windowOptions(w))
		host := &flyoutDropdowns{w: w, win: win}
		w.menuHost = host
		w.openSettings = func() {
			win.Show()
			win.Focus()
			w.openSettingsMenu()
		}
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
			settings:     w.openSettings,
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
	w.resizeCentered = coalesce(func(side int) {
		b := win.Bounds()
		d := mygo.Screen.DisplayMatching(b)
		x := centeredResizeLeft(b.X, b.Width, side)
		if d.WorkArea.Width > 0 {
			maxX := d.WorkArea.X + d.WorkArea.Width - side
			if x > maxX {
				x = maxX
			}
			if x < d.WorkArea.X {
				x = d.WorkArea.X
			}
		}
		b.X = x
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
	png, err := win.CapturePage()
	if err != nil {
		log.Printf("global-clock: capture: %v", err)
		mygo.App.Exit(1)
		return
	}
	if err := os.WriteFile(out, png, 0o644); err != nil {
		log.Printf("global-clock: writing %s: %v", out, err)
		mygo.App.Exit(1)
		return
	}
	mygo.App.Quit()
}
