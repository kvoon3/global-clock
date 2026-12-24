package main

import (
	"flag"
	"fmt"
	"global-clock/clock"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const appVersion = "0.7.0"

type widget struct {
	now                   func(time.Time) time.Time
	zone                  int
	face                  int
	theme                 string
	systemDark            bool
	hour12                bool
	tempUnit              string
	reduceMotion          bool
	handFont              string
	settingsTab           int
	pinned                bool
	dragging              bool
	interacting           bool
	menu                  dropdownKind
	menuHost              dropdownHost
	placeAnchor           ui.Rect
	faceAnchor            ui.Rect
	windowSize            int
	dragStartX            float32
	dragStartY            float32
	dragStart             int
	dragSide              int
	dragMax               int
	workLimit             func() int
	resize                func(int)
	resizeCentered        func(int)
	closeWin              func()
	pin                   func(bool)
	saveLook              func(prefs)
	checkUpdate           func()
	openWhatsNew          func()
	openSettings          func()
	updateAvailable       string
	updateInstalling      bool
	updateInstalled       bool
	installUpdate         func()
	restartUpdate         func()
	refresh               func()
	pinChanged            func(bool)
	settingsWin           *settingsWindow
	tray                  *trayController
	present               func()
	lang                  Lang
	systemLang            Lang
	langPref              string
	loginOpen             func() bool
	loginSet              func(bool) error
	startAtLogin          bool
	loginErr              bool
	pinnedPlaces          []string
	zoneReady             bool
	prevZone              int
	placeFromHands        clock.Hands
	placeFromText         string
	placeFromZone         int
	placeAnimStart        time.Time
	placeAnimating        bool
	faceReady             bool
	prevFace              int
	switchFrom            int
	switchStart           time.Time
	switchAnimating       bool
	animFace              int
	flipDigits            string
	flipFrom              string
	flipStart             time.Time
	flipAnimating         bool
	scriptColor           string
	risoColor             string
	pickerOpen            bool
	zonePickerOpen        bool
	previousPreviewOpen   bool
	faceSubTab            int
	onlineLoadedCount     int
	previewEpoch          time.Time
	pickerColor           ui.Color
	deferPersistence      bool
	draft                 bool
	previousLook          *prefs
	sampleColor           colorSampler
	makeEyedropPreview    func() eyedropPreview
	onMain                func(func())
	wallpapers            faceWallpapers
	wallpaper             wallpaperConfig
	background            *ui.Bitmap
	backgroundSpec        string
	backgroundCache       map[string]*ui.Bitmap
	backgroundErr         bool
	wallpaperEpoch        time.Time
	fillCanvas            *ui.Canvas
	fillCanvasSize        [2]int
	fillCanvasKey         canvasFillKey
	previewFillCanvas     *ui.Canvas
	previewFillCanvasSize [2]int
	previewFillKey        canvasFillKey
	backgroundPicker      func(title string, parent *mygo.Window) (string, error)
	backgroundParent      func() *mygo.Window
	gallery               *onlineGallery
	cursor                func() mygo.Point
	windowBounds          func() mygo.Rectangle
	risoPtrX              float32
	risoPtrY              float32
	risoPtrAt             time.Time
	risoPtrReady          bool
	pixel                 *pixelFaceState
}

var (
	toolbarColorAnim = ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut}
	toolbarPillAnim  = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond, Bounce: 0.15}}
)

const (
	toolbarHeight        = 40
	toolbarPadX          = 4
	toolbarPadY          = 4
	compactPadX          = 3
	compactPadY          = 2
	fullToolbarMin       = 260
	defaultPinned        = true
	stateKey             = "main-v5"
	minSide              = 130
	defaultSize          = minSide
	shotSize             = 320
	maxSide              = 800
	resizeZone           = 40
	handleSize           = 26
	handleInset          = 8
	faceTriggerExtra     = 2
	placeTriggerW        = 92
	placeAnimDuration    = 480 * time.Millisecond
	flipAnimDuration     = 480 * time.Millisecond
	faceAnimDuration     = 420 * time.Millisecond
	faceSwitchScaleDelta = 0.08
	wheelZoomRate        = 0.0011
	wheelZoomMaxExp      = 0.18
)

var (
	uiTextColor     = ui.Hex("#ffffff")
	pillColor       = ui.RGBA(0, 0, 0, 0.88)
	pillBorder      = ui.RGBA(255, 255, 255, 0.12)
	pillShadow      = ui.RGBA(0, 0, 0, 0.40)
	idleLabelColor  = ui.RGBA(255, 255, 255, 0.66)
	iconColor       = ui.RGBA(255, 255, 255, 0.82)
	iconHoverColor  = ui.Hex("#ffffff")
	controlHoverBg  = ui.RGBA(255, 255, 255, 0.10)
	controlPressBg  = ui.RGBA(255, 255, 255, 0.18)
	pinActiveColor  = ui.Hex("#e0645f")
	closeHoverBg    = ui.RGBA(199, 62, 58, 0.35)
	closeHoverColor = ui.Hex("#ffb4ad")
	pinIcon         = ui.MustParsePath("M16 9V4h1c.55 0 1-.45 1-1s-.45-1-1-1H7c-.55 0-1 .45-1 1s.45 1 1 1h1v5c0 1.66-1.34 3-3 3v2h5.97v7l1 1 1-1v-7H19v-2c-1.66 0-3-1.34-3-3z")
	handIcon        = ui.MustParsePath("M3 17 C4 10 6 5 9 8 C11 10 8 15 6 16 C5 16 7 12 11 13 C14 14 15 9 17 6 C18 4 19 5 18 8")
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

func (w *widget) notifyChanged() {
	if w.refresh != nil {
		w.refresh()
	}
	w.refreshDropdown()
	w.refreshSettings()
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

func (w *widget) delegatedBase() *widget {
	if !w.draft || w.settingsWin == nil || !w.settingsWin.drafting {
		return nil
	}
	if b := w.settingsWin.base; b != nil && b != w {
		return b
	}
	return nil
}

func (w *widget) applyImmediate(fn func(b *widget)) {
	b := w.delegatedBase()
	if b == nil {
		fn(w)
		return
	}
	s := w.settingsWin
	fn(b)
	s.syncGlobalsFromBase()
	s.w.refreshSettings()
}

func (w *widget) setLanguagePref(pref string) {
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setLanguagePref(pref) })
		return
	}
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
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setStartAtLogin(on) })
		return
	}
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

func (w *widget) refreshSettings() {
	settingsNormalizeTab(w)
	if w.settingsWin != nil {
		if !w.draft && w.settingsWin.drafting {
			w.settingsWin.syncGlobalsFromBase()
		}
		w.settingsWin.invalidate()
	}
}

func (w *widget) refreshLoginState() {
	if w.loginOpen != nil {
		w.startAtLogin = w.loginOpen()
	}
}

func (w *widget) setThemePreference(theme string) {
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setThemePreference(theme) })
		return
	}
	theme = normalizeTheme(theme)
	if w.theme == theme {
		return
	}
	w.theme = theme
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setHour12(v bool) {
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setHour12(v) })
		return
	}
	if w.hour12 == v {
		return
	}
	w.hour12 = v
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setTempUnitF(f bool) {
	unit := ""
	if f {
		unit = "F"
	}
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setTempUnitF(f) })
		return
	}
	if w.tempUnit == unit {
		return
	}
	w.tempUnit = unit
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setReduceMotion(v bool) {
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setReduceMotion(v) })
		return
	}
	if w.reduceMotion == v {
		return
	}
	w.reduceMotion = v
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) setZonePreference(idx int) {
	if idx < 0 || idx >= len(clock.Places) {
		return
	}
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) {
			b.zone = idx
			b.rememberLook()
			b.notifyChanged()
		})
		return
	}
	if w.zone == idx {
		return
	}
	w.zone = idx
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
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.setPinned(v) })
		return
	}
	if w.pinned == v {
		return
	}
	w.pinned = v
	if w.pin != nil {
		w.pin(v)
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
	if w.delegatedBase() != nil {
		w.applyImmediate(func(b *widget) { b.togglePinned(id) })
		return
	}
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

func (w *widget) faceLook() faceLook {
	return faceLookFromPrefs(prefs{Face: w.face, Font: w.handFont, ScriptColor: w.scriptColor, RisoColor: w.risoColor, Wallpapers: w.snapshotWallpapers()})
}

func (w *widget) applyFaceLook(fl faceLook) {
	fl = normalizeFaceLook(cloneFaceLook(fl))
	w.face = fl.Face
	w.handFont = fl.Font
	w.scriptColor = fl.ScriptColor
	w.risoColor = fl.RisoColor
	w.wallpapers = cloneFaceWallpapers(fl.Wallpapers)
	cfg := defaultWallpaperConfig()
	if key := faceBackgroundKey(w.face); key != "" {
		cfg = w.wallpapers[key]
	}
	w.loadWallpaperConfig(cfg)
	w.pickerOpen = false
	w.previousPreviewOpen = false
}

func (w *widget) lookPrefs() prefs {
	pins := make([]string, len(w.pinnedPlaces))
	copy(pins, w.pinnedPlaces)
	ap := w.pinned
	return prefs{Face: w.face, Theme: w.theme, Hour12: w.hour12, TempUnit: w.tempUnit, ReduceMotion: w.reduceMotion, Zone: w.place().ID, AlwaysOnTop: &ap, Pinned: pins, Language: w.langPref, Font: w.handFont, ScriptColor: w.scriptColor, RisoColor: w.risoColor, Wallpapers: w.snapshotWallpapers()}
}

func (w *widget) currentPrefs() prefs {
	p := normalizePrefs(w.lookPrefs())
	p.Edition = christmasReleaseEdition
	p.Previous = cloneLookPtr(w.previousLook)
	return p
}

func (w *widget) persistLook() {
	if w.saveLook != nil {
		w.saveLook(w.currentPrefs())
	}
}

func (w *widget) rememberLook() {
	if w.deferPersistence {
		return
	}
	w.persistLook()
}

func (w *widget) currentSettings() *settingsWindow {
	if w == nil {
		return nil
	}
	if s := w.settingsWin; s != nil && s.drafting && s.w != nil {
		return s
	}
	return nil
}

func (w *widget) activeDraft() *settingsWindow {
	if w == nil || w.draft {
		return nil
	}
	return w.currentSettings()
}

func (w *widget) quickSwitchFace(face int) {
	if s := w.activeDraft(); s != nil {
		s.w.switchFace(face)
		s.saveDraft()
		s.w.refreshSettings()
		return
	}
	if !w.switchFace(face) {
		return
	}
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) quickSelectZone(idx int) {
	if idx < 0 || idx >= len(clock.Places) {
		return
	}
	if s := w.activeDraft(); s != nil {
		s.base.zone = idx
		s.base.rememberLook()
		s.base.notifyChanged()
		s.syncGlobalsFromBase()
		s.w.refreshSettings()
		return
	}
	if w.zone == idx {
		return
	}
	w.zone = idx
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) quickTogglePinnedPlace(id string) {
	if s := w.activeDraft(); s != nil {
		s.base.togglePinned(id)
		s.syncGlobalsFromBase()
		s.w.refreshSettings()
		return
	}
	w.togglePinned(id)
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
	iconSettings
)

type toolbarControl struct {
	icon       toolbarIcon
	label      string
	disabled   bool
	filled     bool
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

func compactToolbar(size float32) bool {
	return size < fullToolbarMin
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

func pillSizeFor(size float32) (w, h float32) {
	m := toolbarMetricsFor(size)
	padX, padY := float32(toolbarPadX), float32(toolbarPadY)
	placeW, faceW := float32(placeTriggerW), m.button+faceTriggerExtra
	if compactToolbar(size) {
		padX, padY = compactPadX, compactPadY
		placeW, faceW = m.button, m.button
	}
	w = 2*padX + placeW + faceW + 3*m.button + 4*m.gap
	h = 2*padY + m.button
	return w, h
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

func (w *widget) risoPointer(fr ui.Rect, now time.Time) risoPointer {
	var tx, ty float32
	if w.now == nil && w.cursor != nil && w.windowBounds != nil {
		b := w.windowBounds()
		c := w.cursor()
		cx := float64(b.X) + float64(b.Width)/2
		cy := float64(b.Y) + float64(b.Height)/2
		span := math.Max(float64(b.Width)*0.9, 220)
		tx = float32(math.Max(-1, math.Min(1, (float64(c.X)-cx)/span)))
		ty = float32(math.Max(-1, math.Min(1, (float64(c.Y)-cy)/span)))
	}
	if !w.risoPtrReady {
		w.risoPtrX, w.risoPtrY, w.risoPtrReady = tx, ty, true
		w.risoPtrAt = now
	} else {
		dt := now.Sub(w.risoPtrAt).Seconds()
		if dt < 0 {
			dt = 0
		}
		if dt > 0.12 {
			dt = 0.12
		}
		k := 1 - math.Exp(-dt/0.12)
		w.risoPtrX += (tx - w.risoPtrX) * float32(k)
		w.risoPtrY += (ty - w.risoPtrY) * float32(k)
		w.risoPtrAt = now
	}
	return risoPointer{x: w.risoPtrX, y: w.risoPtrY}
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
	default:
		return false
	}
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
	inset := toolbarHeightFor(float32(wSize))
	band := w.devFaceBand()
	cyFraction := float32(0.5)
	if wSize > 0 {
		cyFraction = 0.5 + (inset-band)/(2*wSize)
	}
	activeWallpaper := ""
	if faceSupportsBackground(w.face) {
		activeWallpaper = w.activeWallpaperSpec(now)
	}
	var staticBitmap *ui.Bitmap
	if isStaticWallpaperSpec(activeWallpaper) {
		staticBitmap = w.bitmapForWallpaper(activeWallpaper)
	}
	showDynamic := isDynamicWallpaperSpec(activeWallpaper)
	wallpaperHour := dayCycleHour(now)
	wallpaperTime := liveWallpaperElapsed(rawNow, &w.wallpaperEpoch)
	textPlacement := w.face == faceScript && w.wallpaper.Placement == wallpaperPlacementText
	fillBacked := textPlacement && (showDynamic || staticBitmap != nil)
	var fillNow scriptInkFill
	ui.Box(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
		if activeWallpaper == "" {
			return
		}
		if textPlacement {
			if showDynamic {
				px := int(math.Ceil(float64(r.W) * float64(p.Scale())))
				py := int(math.Ceil(float64(r.H) * float64(p.Scale())))
				key := canvasFillKey{spec: activeWallpaper, hour: wallpaperHour, elapsed: wallpaperTime}
				cv, size := ensureCanvas(w.fillCanvas, w.fillCanvasSize, px, py)
				if cv != w.fillCanvas || w.fillCanvasKey != key {
					cv.Draw(p, func(cp *ui.Painter) {
						drawDynamicWallpaper(cp, ui.Rect{X: 0, Y: 0, W: r.W, H: r.H}, activeWallpaper, wallpaperHour, wallpaperTime, 0)
					})
					w.fillCanvasKey = key
				}
				w.fillCanvas, w.fillCanvasSize = cv, size
				fillNow = scriptInkFill{bitmap: cv.Bitmap(), origin: [2]float32{r.X, r.Y}, full: [2]float32{r.W, r.H}}
				return
			}
			if staticBitmap != nil {
				fillNow = scriptInkFill{bitmap: staticBitmap, origin: [2]float32{r.X, r.Y}, full: [2]float32{r.W, r.H}}
			}
			return
		}
		p.Clip(r, 18, func() {
			if showDynamic {
				if drawDynamicWallpaper(p, r, activeWallpaper, wallpaperHour, wallpaperTime, 0) {
					return
				}
			}
			if staticBitmap != nil {
				p.Image(staticBitmap, r, ui.Cover)
			}
		})
	}).Children(func() {
		faceDraw := func(face int, faceAnim faceAnim) func(p *ui.Painter, r ui.Rect) {
			return func(p *ui.Painter, r ui.Rect) {
				fr := ui.Rect{X: r.X, Y: r.Y + inset, W: r.W, H: r.H - inset - band}
				drawNow := now
				var pointer risoPointer
				var pixel *pixelFaceState
				animateRiso := face == faceRiso && w.now == nil && !faceSwitching && !c.WindowHidden()
				animatePixel := face == facePixel && w.now == nil && !faceSwitching && !c.WindowHidden()
				if face == faceRiso && w.now == nil {
					raw := p.Now()
					drawNow = raw.In(w.place().Zone)
					if !faceSwitching {
						pointer = w.risoPointer(fr, raw)
					}
				}
				if face == facePixel {
					pixel = w.wirePixelFetch()
					pixel.zoneIdx = w.zone
					pixel.unitF = w.tempUnit == "F"
					pixel.reduced = w.reduceMotion
					pixel.winW = wSize
					pixel.winH = wSize
				}
				drawFace(p, fr, face, dark, w.hour12, drawNow, hands, faceAnim, w.lang, trans, handFamily, w.scriptColor, w.risoColor, inset, fillNow, pointer, pixel)
				if animateRiso {
					p.AnimationFrame()
				} else if animatePixel && pixel != nil && (pixel.paintedHere || pixel.moving) {
					p.AnimationFrame()
				}
			}
		}
		layer := func(face int, faceAnim faceAnim) ui.Element {
			outer := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
			if face == faceScript && !fillBacked {
				if fx, ok := scriptGlassEffect(w.scriptColor, dark, float32(wSize)); ok {
					outer.Children(func() {
						ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Draw(faceDraw(face, faceAnim)).Effect(fx)
					})
					return outer
				}
			}
			if face == w.face && !faceSwitching {
				if face == facePixel {
					st := w.wirePixelFetch()
					st.zoneIdx = w.zone
					st.winW = wSize
					st.winH = wSize
					fr := ui.Rect{X: 0, Y: inset, W: wSize, H: wSize - inset - band}
					card := pixelCardRect(fr)
					strip := ui.Rect{X: card.X, Y: card.Y + card.H*0.76, W: card.W, H: card.H * 0.24}
					st.cardRect = card
					st.stripRect = strip
					return outer.Children(func() {
						ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Draw(faceDraw(face, faceAnim))
						ui.Box(c).Key("pixel-strip").Label(w.lang.tr("weather_scrub")).Focusable().Absolute().Left(strip.X).Top(strip.Y).Width(strip.W).Height(strip.H).Cursor(ui.CursorGrab).HandleInput(w.pixelStripInput)
						if st.mode == pxModeError {
							bw, bh := float32(96), float32(28)
							b := ui.ButtonBase(c.Key("pixel-retry")).Label(w.lang.tr("weather_retry")).Absolute().Left(card.X + card.W/2 - bw/2).Top(strip.Y + strip.H/2 - bh/2).Width(bw).Height(bh).Radius(radiusPill).Background(pillColor)
							b.Children(func() {
								centeredUI(c, w.lang.tr("weather_retry"), 11.5, 600, uiTextColor)
							})
							b.OnClick(func() {
								st.retry()
								if w.refresh != nil {
									w.refresh()
								}
							})
						}
					})
				}
			}
			return outer.Draw(faceDraw(face, faceAnim))
		}
		if faceSwitching && w.switchFrom != w.face {
			progress := faceSwitch
			maxBlur := min(max(float32(wSize)*0.03, 4), 12)
			if outAlpha := 1 - progress; outAlpha > 0.001 {
				layer(w.switchFrom, faceAnim{}).
					Opacity(outAlpha).
					Blur(maxBlur*progress).
					Scale(1-faceSwitchScaleDelta*progress, 1-faceSwitchScaleDelta*progress).
					TransformOrigin(0.5, cyFraction)
			}
			if progress > 0.001 {
				inScale := 1 + faceSwitchScaleDelta*(1-progress)
				layer(w.face, anim).
					Opacity(progress).
					Blur(maxBlur*(1-progress)).
					Scale(inScale, inScale).
					TransformOrigin(0.5, cyFraction)
			}
			return
		}
		layer(w.face, anim)
	})
	w.updateNotice(c)
	w.devBadge(c)
	w.toolbar(c, shown, trans)
	if shown {
		w.resizeHandle(c, w.dragging)
	}
	if w.now != nil {
		return
	}
	activeMotion := anim.Active || trans.Active || faceSwitching
	if activeMotion {
		c.AnimationFrame()
	}
	if (w.face == faceIOS || w.face == faceIOS26) && !activeMotion && w.now == nil && !c.WindowHidden() {
		c.AnimationFrame()
	}
	if w.face == faceRiso && !activeMotion && w.now == nil && !c.WindowHidden() {
		return
	}
	if w.face == facePixel && !activeMotion && w.now == nil && !c.WindowHidden() {
		px := w.pixel
		switch {
		case px == nil:
			return
		case px.moving:
			return
		case !px.reduced:
			c.After(px.nextWakeDelay(now))
			return
		}
	}
	next := now.Truncate(time.Second).Add(time.Second)
	delay := next.Sub(now)
	if !activeMotion && showDynamic && !c.WindowHidden() {
		if d := time.Second / 30; d < delay {
			delay = d
		}
	}
	c.After(delay)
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
			pill := ui.Row(c).Padding(padY, padX).Radius(radiusPill).Background(pillColor).Shadow(0, 2, 10, 0, pillShadow)
			pw, ph := pillSizeFor(size)
			aw := pill.AnimateTo("pill-w", pw, toolbarPillAnim)
			ah := pill.AnimateTo("pill-h", ph, toolbarPillAnim)
			pill.Width(aw).Height(ah)
			fade := float32(0.3)
			blur := float32(5)
			if aw > pw-2 && aw < pw+2 {
				fade = 1
				blur = 0
			}
			pill.Children(func() {
				inner := ui.Row(c).Gap(m.gap).Width(aw-2*padX).Height(ah-2*padY).ClipInset(0, 0, 0, 0, ah/2-padY)
				inner.Opacity(inner.AnimateTo("pill-fade", fade, toolbarColorAnim)).Blur(inner.AnimateTo("pill-blur", blur, toolbarColorAnim)).Children(func() {
					w.placeTrigger(c, m, trans, compactToolbar(size))
					w.faceTrigger(c, m, compactToolbar(size))
					for _, spec := range w.toolbarControls(size) {
						toolbarIconButton(c, spec, m.button)
					}
				})
			})
		})
	})
}

func (w *widget) toolbarControls(size float32) []toolbarControl {
	settings := toolbarControl{icon: iconSettings, label: w.lang.tr("settings_title"), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		if w.openSettings != nil {
			w.openSettings()
		}
	}}
	pinColor, pinHover := iconColor, iconHoverColor
	if w.pinned {
		pinColor, pinHover = pinActiveColor, pinActiveColor
	}
	pin := toolbarControl{icon: iconPin, label: w.pinLabel(w.pinned), filled: w.pinned, color: pinColor, hoverColor: pinHover, hoverBg: controlHoverBg, onClick: func() {
		w.setPinned(!w.pinned)
	}}
	closeControl := toolbarControl{icon: iconClose, label: w.lang.tr("close"), color: iconColor, hoverColor: closeHoverColor, hoverBg: closeHoverBg, onClick: func() {
		if w.closeWin != nil {
			go w.closeWin()
		}
	}}
	return []toolbarControl{settings, pin, closeControl}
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
	trigger := ui.ButtonBase(c.Key("place-trigger")).Width(width).Height(m.button).Radius(radiusPill).Label(w.lang.tr("choose_place"))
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
	trigger.Background(trigger.AnimateColor("bg", bg, toolbarColorAnim))
	fg = trigger.AnimateColor("fg", fg, toolbarColorAnim)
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
	trigger := ui.ButtonBase(c.Key("face-trigger")).Width(triggerW).Height(m.button).Radius(radiusPill).Label(w.lang.tr("choose_face"))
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
	trigger.Background(trigger.AnimateColor("bg", bg, toolbarColorAnim))
	fg = trigger.AnimateColor("fg", fg, toolbarColorAnim)
	trigger.Children(func() {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			cy := r.Y + r.H/2
			if compact {
				drawFaceIcon(p, faceClassic, r.X+r.W/2, cy, m.button, fg, "")
				return
			}
			cx := r.X + r.W*0.43
			drawFaceIcon(p, faceClassic, cx, cy, m.button, fg, "")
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

func toolbarIconButton(c *ui.Context, spec toolbarControl, size float32) ui.Element {
	b := ui.ButtonBase(c).Width(size).Height(size).Radius(radiusPill).Label(spec.label).Disabled(spec.disabled).DimDisabled(false)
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
	b.Background(b.AnimateColor("bg", bg, toolbarColorAnim))
	fg = b.AnimateColor("fg", fg, toolbarColorAnim)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		drawToolbarIcon(p, spec.icon, r.X+r.W/2, r.Y+r.H/2, size, fg, spec.filled)
	})
	if spec.onClick != nil {
		b.OnClick(spec.onClick)
	}
	return b
}

func (w *widget) updateNotice(c *ui.Context) {
	if w.updateAvailable == "" || w.now != nil {
		return
	}
	winW, _ := c.Size()
	if winW <= 0 {
		winW = float32(w.windowSize)
	}
	compact := compactToolbar(winW)
	accessible := w.lang.trf("update_available_fmt", w.updateAvailable)
	text := w.lang.trf("update_notice_fmt", w.updateAvailable)
	fontSize := float32(11)
	height := float32(28)
	padX, dotSize, gap := float32(10), float32(8), float32(6)
	inset := float32(12)
	if compact {
		text = w.lang.trf("update_notice_compact_fmt", w.updateAvailable)
		fontSize = 10
		height = 26
		padX, dotSize, gap = 8, 7, 5
		inset = 8
	}
	span := ui.Span{Text: text, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: fontSize, Weight: 600, Color: uiTextColor}
	tw, _ := centeredSpanSize(span)
	width := padX + dotSize + gap + tw + padX
	if maxW := winW - 2*inset; maxW > 0 && width > maxW {
		width = maxW
	}
	b := ui.ButtonBase(c.Key("update-notice")).Label(accessible).Absolute().Right(inset).Top(toolbarHeight + 8).Width(width).Height(height).Radius(radiusPill)
	hovered := b.Hovered()
	bg := pillColor
	if hovered {
		bg = ui.RGBA(18, 18, 18, 0.95)
	}
	if b.Pressed() {
		bg = ui.RGBA(30, 30, 30, 0.96)
	}
	b.Background(bg).Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.28))
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		cy := r.Y + r.H/2
		var dot ui.Path
		dot.Circle(r.X+padX+dotSize/2, cy, dotSize/2)
		p.FillPath(&dot, pinActiveColor)
		avail := r.W - 2*padX - dotSize - gap
		if avail < 0 {
			avail = 0
		}
		span.Text = fitSpanText(p, text, span, avail)
		spanW, _ := centeredSpanSize(span)
		textCenter := r.X + padX + dotSize + gap + spanW/2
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
			span := ui.Span{Text: fmt.Sprintf("%d px", w.dragSide), Size: 10, Weight: 600, Color: uiTextColor}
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
	case faceIOS:
		rad := size * 0.27
		var dial ui.Path
		dial.Circle(cx, cy, rad)
		p.StrokePath(&dial, 1.5, color)
		p.Line(cx, cy, cx-rad*0.42, cy-rad*0.38, 1.9, color)
		p.Line(cx, cy, cx+rad*0.62, cy-rad*0.5, 1.6, color)
		p.Line(cx, cy, cx, cy+rad*0.68, 1.1, ui.Hex("#ff9500"))
		var dot ui.Path
		dot.Circle(cx, cy, 1.3)
		p.FillPath(&dot, color)
	case faceIOS26:
		rad := size * 0.27
		p.Stroke(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, color, rad*0.38, 1.4)
		p.Line(cx, cy-rad*0.72, cx, cy-rad*0.52, 1.6, color)
		p.Line(cx, cy+rad*0.72, cx, cy+rad*0.52, 1.6, color)
		p.Line(cx-rad*0.72, cy, cx-rad*0.52, cy, 1.6, color)
		p.Line(cx+rad*0.72, cy, cx+rad*0.52, cy, 1.6, color)
		p.Line(cx, cy, cx-rad*0.34, cy-rad*0.34, 1.9, color)
		p.Line(cx, cy, cx+rad*0.5, cy-rad*0.42, 1.6, color)
		p.Line(cx, cy, cx, cy+rad*0.66, 1.1, ui.Hex("#ff9500"))
		var dot ui.Path
		dot.Circle(cx, cy, 1.3)
		p.FillPath(&dot, color)
	case faceRiso:
		r := size * 0.27
		p.FillPath(risoStar4Path(cx+r*0.2, cy+r*0.2, r, r*0.3, 0), risoRed)
		p.FillPath(risoStar4Path(cx, cy, r, r*0.3, 0), color)
	case facePixel:
		r := size * 0.27
		rr := ui.Rect{X: cx - r, Y: cy - r, W: 2 * r, H: 2 * r}
		p.Stroke(rr, color, r*0.55, 1.4)
		var sunPath ui.Path
		sunPath.Circle(cx+r*0.38, cy-r*0.38, r*0.24)
		p.FillPath(&sunPath, color)
		for i, bh := range []float32{0.42, 0.62, 0.5} {
			bx := cx - r*0.55 + float32(i)*r*0.55
			p.StrokePolyline([][2]float32{{bx, cy + r*0.78}, {bx, cy + r*0.78 - bh*r}}, 1.6, color)
		}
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
		AlwaysOnTop:   w.pinned,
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
		mygo.App.SetName(dataDirInstanceName(dir))
	}
	shot := flag.String("shot", "", "render wall time HH:MM:SS in the chosen place, write a PNG, and exit")
	utc := flag.String("utc", "", "render RFC3339 instant in the chosen place, write a PNG, and exit")
	zone := flag.String("zone", "", "place to show: Shanghai, Belgrade, or a place id/name")
	out := flag.String("out", "clock.png", "PNG path written by --shot or --utc")
	faceFlag := flag.String("face", "", "face drawn by --shot or --utc: classic, handwritten, flip, script, ios, ios26, riso, or pixel")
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
		if migrated, changed := applyChristmasRelease(p); changed {
			p = migrated
			if path != "" {
				_ = savePrefs(path, p)
			}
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
		w.tempUnit = normalizeTempUnit(p.TempUnit)
		w.reduceMotion = p.ReduceMotion
		w.scriptColor = p.ScriptColor
		w.risoColor = p.RisoColor
		w.previousLook = cloneLookPtr(p.Previous)
		w.theme = normalizeTheme(p.Theme)
		w.wallpapers = cloneFaceWallpapers(p.Wallpapers)
		cfg := defaultWallpaperConfig()
		if key := faceBackgroundKey(w.face); key != "" {
			cfg = w.wallpapers[key]
		}
		if !w.loadWallpaperConfig(cfg) {
			log.Printf("global-clock: loading wallpaper %q: failed", cfg.Spec)
		}
		if *darkFlag {
			w.theme = "dark"
		}
		w.systemDark = mygo.Theme.IsDark()
		w.pinnedPlaces = normalizePinned(p.Pinned)
		w.pinned = p.alwaysOnTopOrDefault()
		if path != "" {
			save := coalesce(func(next prefs) { _ = savePrefs(path, next) })
			w.saveLook = save
		}
		win := mygo.NewWindow(windowOptions(w))
		w.onMain = func(fn func()) { win.Update(fn) }
		w.backgroundParent = func() *mygo.Window {
			return backgroundDialogParent(w.settingsWin, win)
		}
		w.backgroundPicker = func(title string, parent *mygo.Window) (string, error) {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent: parent,
				Title:  title,
				Filters: []mygo.FileFilter{{
					Name:       "Images",
					Extensions: []string{"png", "jpg", "jpeg", "webp", "bmp", "gif"},
				}},
			})
			if err != nil || len(paths) == 0 {
				return "", err
			}
			return paths[0], nil
		}
		w.gallery = defaultOnlineGallery()
		if screenColorSupported {
			w.sampleColor = sampleScreenColor
			w.makeEyedropPreview = func() eyedropPreview {
				return newEyedropperPreview(w)
			}
		}
		host := &flyoutDropdowns{w: w, win: win}
		w.menuHost = host
		settings := newSettingsWindow(w, win)
		w.settingsWin = settings
		w.openSettings = settings.open
		wireWindow(w, win)
		mygo.Theme.OnUpdated(func() {
			w.setSystemDark(mygo.Theme.IsDark())
			w.notifyChanged()
		})
		update := newAppUpdater(w, win, w.lang)
		w.checkUpdate = update.open
		w.installUpdate = update.install
		w.restartUpdate = func() { go mygo.App.Relaunch() }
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
		whatsNewWin := &whatsNewWindow{}
		w.openWhatsNew = func() {
			if entry, ok := changelogFor(changelogEntries, currentAppVersion()); ok {
				whatsNewWin.open(w.lang, entry)
			}
		}
		statePath := ""
		if path != "" {
			statePath = filepath.Join(filepath.Dir(path), appStateFile)
		}
		update.onInstalled = func(up *mygo.Update) {
			if up == nil {
				return
			}
			win.Update(func() {
				version := normalizeVersionTag(up.Version)
				body := updateNotesBody(up)
				if body == "" {
					body = "- " + w.lang.tr("update_no_notes")
				}
				whatsNewWin.open(w.lang, changelogEntry{Version: version, Body: body})
				if statePath != "" {
					st := loadAppState(statePath)
					st.LastSeenVersion = version
					if err := saveAppState(statePath, st); err != nil {
						log.Printf("global-clock: saving %s: %v", appStateFile, err)
					}
				}
			})
		}
		if statePath != "" {
			st := loadAppState(statePath)
			cur := currentAppVersion()
			if entry, show := whatsNewDecision(st.LastSeenVersion, cur, changelogEntries); show {
				whatsNewWin.open(w.lang, entry)
			}
			if st.LastSeenVersion != cur {
				st.LastSeenVersion = cur
				if err := saveAppState(statePath, st); err != nil {
					log.Printf("global-clock: saving %s: %v", appStateFile, err)
				}
			}
		}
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
	w.cursor = mygo.Screen.CursorScreenPoint
	w.windowBounds = win.Bounds
	w.pin = coalesce(win.SetAlwaysOnTop)
	w.refresh = win.Invalidate
	w.present = func() {
		win.Show()
		win.Restore()
		win.Focus()
	}
}

var shotAnchorDate = time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC)

func fixedTime(hhmmss string, place clock.Place) (time.Time, error) {
	parsed, err := time.Parse("15:04:05", hhmmss)
	if err != nil {
		return time.Time{}, fmt.Errorf("--shot: %w", err)
	}
	return time.Date(shotAnchorDate.Year(), shotAnchorDate.Month(), shotAnchorDate.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, place.Zone), nil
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
