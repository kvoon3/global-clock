package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const appVersion = "0.2.0"

type widget struct {
	now             func(time.Time) time.Time
	zone            int
	face            int
	dark            bool
	hour12          bool
	pinned          bool
	dragging        bool
	interacting     bool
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
	updateAvailable string
	animFace        int
	animBase        int64
	flipMinute      int64
	flipDigits      string
	flipPrev        string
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
)

func (w *widget) place() clock.Place {
	return clock.Places[w.zone]
}

func pinLabel(pinned bool) string {
	if pinned {
		return "Unpin"
	}
	return "Pin on top"
}

func themeLabel(dark bool) string {
	if dark {
		return "Switch to light face"
	}
	return "Switch to dark face"
}

func formatLabel(hour12 bool) string {
	if hour12 {
		return "Switch to 24-hour time"
	}
	return "Switch to 12-hour time"
}

func (w *widget) rememberLook() {
	if w.saveLook != nil {
		w.saveLook(prefs{Face: w.face, Dark: w.dark, Hour12: w.hour12})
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
	}
	return false
}

func (w *widget) view(c *ui.Context) {
	root := c.Root()
	root.Background(ui.Transparent).DragWindow()
	root.HandleInput(w.handlePointer)
	wSize, _ := c.Size()
	w.windowSize = int(math.Round(float64(wSize)))
	now := c.Now().In(w.place().Zone)
	if w.now != nil {
		now = w.now(c.Now())
	}
	hands := clock.HandsOf(now)
	anim := w.faceAnimation(root, now)
	if w.interacting && !root.Hovered() && !w.dragging {
		w.interacting = false
	}
	shown := root.Hovered() || w.dragging || w.interacting

	w.toolbar(c, shown)

	ui.Box(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
		drawFace(p, r, w.face, w.dark, w.hour12, now, hands, anim)
	})
	if shown {
		w.resizeHandle(c, w.dragging)
	}
	if w.now != nil {
		return
	}
	// Every build arms the next boundary. A frame that schedules nothing
	// clears the timer the previous build armed, so a rebuild between
	// ticks would stop the clock. The runtime keeps one timer, and its
	// earliest time wins, so this still arms each boundary once.
	next := now.Truncate(time.Second).Add(time.Second)
	c.After(next.Sub(now))
}

func (w *widget) faceAnimation(root ui.Element, now time.Time) faceAnim {
	if w.animFace != w.face {
		w.animFace = w.face
		w.animBase = 0
		w.flipMinute = 0
		w.flipDigits, w.flipPrev = "", ""
	}
	if w.now != nil || w.face != faceFlip {
		return faceAnim{}
	}
	progress := func(v, target float32) (bool, float32) {
		if math.Abs(float64(v-target)) <= 1e-4 {
			return false, 0
		}
		frac := v - float32(math.Floor(float64(v)))
		return true, min(max(frac, 0), 1)
	}
	if w.animBase == 0 {
		w.animBase = now.Unix() - now.Unix()%60
	}
	minute := now.Unix() / 60
	target := float32(minute - w.animBase/60)
	v := root.AnimateTo("flip-minute", target, ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.EaseInOut})
	active, frac := progress(v, target)
	digits := formatClockDigits(now, w.hour12)
	if w.flipDigits == "" || minute != w.flipMinute || digits != w.flipDigits {
		if w.flipDigits != "" && minute != w.flipMinute {
			w.flipPrev = w.flipDigits
		} else {
			w.flipPrev = ""
		}
		w.flipDigits = digits
		w.flipMinute = minute
	}
	return faceAnim{Active: active, Progress: frac, From: w.flipPrev}
}

func (w *widget) toolbar(c *ui.Context, shown bool) {
	m := toolbarMetricsFor(0)
	strip := ui.Box(c).Height(toolbarHeight)
	strip.Children(func() {
		if !shown {
			return
		}
		ui.Row(c).Fill().Center().Children(func() {
			pill := ui.Row(c).Padding(toolbarPadY, toolbarPadX).Gap(m.gap).Radius(999).Background(pillColor).Border(1, pillBorder).Shadow(0, 2, 10, 0, pillShadow)
			pill.Children(func() {
				w.placePicker(c, m)
				w.facePicker(c, m)
				for _, spec := range w.toolbarControls() {
					toolbarIconButton(c, spec, m.button)
				}
			})
		})
	})
}

func (w *widget) toolbarControls() [5]toolbarControl {
	format := toolbarControl{icon: iconFormat24, label: formatLabel(w.hour12), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		w.hour12 = !w.hour12
		w.rememberLook()
	}}
	if w.hour12 {
		format.icon = iconFormat12
	}
	if w.face != faceFlip {
		format.disabled = true
		format.label = "Time format not available"
		format.onClick = nil
	}
	themeIcon := iconSun
	if w.dark {
		themeIcon = iconMoon
	}
	theme := toolbarControl{icon: themeIcon, label: themeLabel(w.dark), color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: func() {
		w.dark = !w.dark
		w.rememberLook()
	}}
	if !faceHasTheme(w.face) {
		theme.disabled = true
		theme.label = "Theme not available"
		theme.onClick = nil
	}
	update := toolbarControl{icon: iconUpdate, label: "Check for updates", color: iconColor, hoverColor: iconHoverColor, hoverBg: controlHoverBg, onClick: w.checkUpdate}
	if w.updateAvailable != "" {
		update.label = "Update available: " + w.updateAvailable
		update.badge = true
	}
	if w.checkUpdate == nil {
		update.disabled = true
		update.onClick = nil
	}
	pinColor, pinHover := iconColor, iconHoverColor
	if w.pinned {
		pinColor, pinHover = pinActiveColor, pinActiveColor
	}
	return [5]toolbarControl{
		format,
		theme,
		update,
		{icon: iconPin, label: pinLabel(w.pinned), filled: w.pinned, color: pinColor, hoverColor: pinHover, hoverBg: controlHoverBg, onClick: func() {
			w.pinned = !w.pinned
			if w.pin != nil {
				v := w.pinned
				go w.pin(v)
			}
		}},
		{icon: iconClose, label: "Close", color: iconColor, hoverColor: closeHoverColor, hoverBg: closeHoverBg, onClick: func() {
			if w.closeWin != nil {
				go w.closeWin()
			}
		}},
	}
}

func (w *widget) placePicker(c *ui.Context, m toolbarMetrics) {
	seg := ui.SegmentedBase(c.Key("place"), &w.zone, len(clock.Places))
	seg.Track.Padding(2).Radius(999).Background(trackColor).Children(func() {
		for i, place := range clock.Places {
			s := seg.Segment(i).Padding(m.segPadY, m.segPadX).Radius(999).TextColor(idleLabelColor)
			if i == w.zone {
				s.Background(faceColor).TextColor(ringColor).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.22))
			} else if s.Hovered() {
				s.Background(idleLabelHover).TextColor(iconHoverColor)
			}
			s.Children(func() {
				label := ui.Text(c, place.Name).FontSize(m.font).SingleLine().Translate(0, -1)
				if i == w.zone {
					label.FontWeight(600)
				}
			})
		}
	})
}

func (w *widget) facePicker(c *ui.Context, m toolbarMetrics) {
	sel := ui.SelectBase(c.Key("face"), &w.face)
	triggerW := m.button + faceTriggerExtra
	trigger := sel.Trigger.Width(triggerW).Height(m.button).Radius(m.button / 2).Label("Choose face")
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
				ui.Row(c).Gap(8).Children(func() {
					ui.Box(c).Width(18).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
						drawFaceIcon(p, i, r.X+r.W/2, r.Y+r.H/2, 20, textColor)
					})
					ui.Text(c, faceLabels[i]).FontSize(11).TextColor(textColor)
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
		w, h := p.MeasureText(0, span)
		p.RichText(cx-w/2, cy-h/2-size*0.09, 0, span)
	case iconUpdate:
		s := size * 0.68 / 24
		p.Transform(ui.Scaling(s, s).Then(ui.Translation(cx-12*s, cy-12*s)), 0, 0, func() {
			p.FillPath(updateIcon, color)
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

func main() {
	shot := flag.String("shot", "", "render wall time HH:MM:SS in the chosen place, write a PNG, and exit")
	utc := flag.String("utc", "", "render RFC3339 instant in the chosen place, write a PNG, and exit")
	zone := flag.String("zone", "", "place to show: Belgrade or Shenzhen")
	out := flag.String("out", "clock.png", "PNG path written by --shot or --utc")
	faceFlag := flag.String("face", "", "face drawn by --shot or --utc: classic, handwritten, or flip")
	darkFlag := flag.Bool("dark", false, "draw the dark face with --shot or --utc")
	hour12Flag := flag.Bool("hour12", false, "use 12-hour time with --shot or --utc, or start live in 12-hour mode")
	flag.Parse()

	place, err := placeByName(*zone)
	if err != nil {
		log.Fatal(err)
	}

	w := &widget{zone: placeIndex(place), pinned: defaultPinned}
	fixed := *utc != "" || *shot != ""
	if fixed {
		if *faceFlag != "" {
			f, ok := faceByName(*faceFlag)
			if !ok {
				log.Fatalf("--face: unknown face %q", *faceFlag)
			}
			w.face = f
		}
		w.dark = *darkFlag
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
	mygo.App.WhenReady(func() {
		p := prefs{}
		path := ""
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			path = filepath.Join(dir, settingsFile)
			p = loadPrefs(path)
		}
		if *faceFlag != "" {
			if f, ok := faceByName(*faceFlag); ok {
				p.Face = f
			} else {
				log.Printf("--face: unknown face %q", *faceFlag)
			}
		}
		if *darkFlag {
			p.Dark = true
		}
		if *hour12Flag {
			p.Hour12 = true
		}
		w.face, w.dark, w.hour12 = p.Face, p.Dark, p.Hour12
		if path != "" {
			save := coalesce(func(next prefs) { _ = savePrefs(path, next) })
			w.saveLook = save
		}
		win := mygo.NewWindow(windowOptions(w))
		wireWindow(w, win)
		update := newAppUpdater(w, win)
		w.checkUpdate = update.open
		update.startBackground()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func placeByName(name string) (clock.Place, error) {
	if name == "" {
		return clock.Places[0], nil
	}
	for _, p := range clock.Places {
		if p.Name == name {
			return p, nil
		}
	}
	return clock.Place{}, fmt.Errorf("--zone: unknown place %q", name)
}

func placeIndex(place clock.Place) int {
	for i, p := range clock.Places {
		if p.Name == place.Name {
			return i
		}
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
