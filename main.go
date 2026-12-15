package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

type widget struct {
	now      func(time.Time) time.Time
	zone     int
	zoom     int
	pinned   bool
	resize   func(int)
	closeWin func()
	pin      func(bool)
}

var zoomSizes = [...]int{320, 400, 480, 560, 640}

const (
	toolbarHeight = 40
	defaultPinned = true
)

var pillColor = ui.RGBA(30, 29, 26, 0.85)

func (w *widget) place() clock.Place {
	return clock.Places[w.zone]
}

func (w *widget) stepZoom(delta int) {
	idx := w.zoom + delta
	if idx < 0 {
		idx = 0
	}
	if idx > len(zoomSizes)-1 {
		idx = len(zoomSizes) - 1
	}
	w.zoom = idx
	if w.resize != nil {
		target := zoomSizes[idx]
		// A window change issued inside the press's build pass does not
		// take on the real window; hop to the next main-loop turn.
		go w.resize(target)
	}
}

func pinLabel(pinned bool) string {
	if pinned {
		return "📍"
	}
	return "📌"
}

func (w *widget) view(c *ui.Context) {
	root := c.Root()
	root.Background(ui.Transparent).DragWindow()
	hovered := root.Hovered()
	wSize, _ := c.Size()
	compact := wSize < 400
	now := c.Now().In(w.place().Zone)
	if w.now != nil {
		now = w.now(c.Now())
	}
	hands := clock.HandsOf(now)

	strip := ui.Box(c).Height(toolbarHeight)
	if hovered {
		insetX, insetY, radius := float32(6), float32(4), float32(12)
		if compact {
			insetX, insetY, radius = 4, 2, 10
		}
		strip = strip.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y + insetY, W: r.W - 2*insetX, H: r.H - 2*insetY}, pillColor, radius)
		})
	}
	strip.Children(func() {
		if !hovered {
			return
		}
		gap, fontSize, buttonWidth := float32(2), float32(12), float32(28)
		if compact {
			gap, fontSize, buttonWidth = 1, 10, 22
		}
		ui.Row(c).Fill().Center().Gap(gap).Children(func() {
			ui.Segmented(c, &w.zone, "Belgrade", "Huizhou", "Shenzhen").FontSize(fontSize)
			ui.Button(c, "−").Width(buttonWidth).Padding(6, 2).
				Disabled(w.zoom == 0).DimDisabled(true).
				OnClick(func() { w.stepZoom(-1) })
			ui.Button(c, "+").Width(buttonWidth).Padding(6, 2).
				Disabled(w.zoom == len(zoomSizes)-1).DimDisabled(true).
				OnClick(func() { w.stepZoom(1) })
			ui.Button(c, pinLabel(w.pinned)).Width(buttonWidth).Padding(6, 2).OnClick(func() {
				w.pinned = !w.pinned
				if w.pin != nil {
					v := w.pinned
					go w.pin(v)
				}
			})
			ui.Button(c, "✕").Width(buttonWidth).Padding(6, 2).OnClick(func() {
				if w.closeWin != nil {
					go w.closeWin()
				}
			})
		})
	})

	ui.Box(c).Grow(1).Draw(func(p *ui.Painter, r ui.Rect) {
		drawClock(p, r, hands)
	})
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

const (
	faceMargin = 10

	tickOuterInset  = 9
	minorTickLength = 6
	minorTickWidth  = 1.5
	majorTickLength = 11
	majorTickWidth  = 3

	numeralRadiusFraction = 0.72
	numeralSize           = 22

	hourLengthFraction   = 0.48
	hourWidth            = 7
	minuteLengthFraction = 0.68
	minuteWidth          = 5
	secondLengthFraction = 0.76
	secondWidth          = 2
	handTailFraction     = 0.12
	secondTailFraction   = 0.18

	hubRadius       = 5
	secondPinRadius = 2.5
	secondPinWidth  = 1.5
)

var (
	faceColor      = ui.Hex("#f7f2e8")
	ringColor      = ui.Hex("#26241f")
	tickMajorColor = ui.Hex("#3a372f")
	tickMinorColor = ui.Hex("#8a8374")
	numeralColor   = ui.Hex("#26241f")
	handColor      = ui.Hex("#26241f")
	secondColor    = ui.Hex("#c73e3a")
	shadowColor    = ui.RGBA(0, 0, 0, 0.18)
)

func drawClock(p *ui.Painter, r ui.Rect, hands clock.Hands) {
	cx := float64(r.X) + float64(r.W)/2
	cy := float64(r.Y) + float64(r.H)/2
	faceR := float64(min(r.W, r.H))/2 - faceMargin

	p.Shadow(ui.Rect{
		X: float32(cx - faceR),
		Y: float32(cy - faceR),
		W: float32(2 * faceR),
		H: float32(2 * faceR),
	}, float32(faceR), 0, 3, 12, 0, shadowColor)

	var face ui.Path
	face.Circle(float32(cx), float32(cy), float32(faceR))
	p.FillPath(&face, faceColor)
	p.StrokePath(&face, 2, ringColor)

	tickOuter := faceR - tickOuterInset
	for _, tick := range clock.Ticks() {
		length, width, color := float64(minorTickLength), float64(minorTickWidth), tickMinorColor
		if tick.Major {
			length, width, color = majorTickLength, majorTickWidth, tickMajorColor
		}
		x0, y0 := clock.Endpoint(cx, cy, tick.Angle, tickOuter-length)
		x1, y1 := clock.Endpoint(cx, cy, tick.Angle, tickOuter)
		p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, float32(width), color)
	}

	numeralRadius := faceR * numeralRadiusFraction
	for n := 1; n <= 12; n++ {
		label := strconv.Itoa(n)
		x, y := clock.Endpoint(cx, cy, float64(n)*math.Pi/6, numeralRadius)
		w, h := p.MeasureText(0, ui.Span{Text: label, Size: numeralSize})
		p.Text(float32(x)-w/2, float32(y)-h/2, label, numeralSize, numeralColor)
	}

	drawHand(p, cx, cy, hands.Hour, faceR*hourLengthFraction, hourWidth, handColor, handTailFraction)
	drawHand(p, cx, cy, hands.Minute, faceR*minuteLengthFraction, minuteWidth, handColor, handTailFraction)
	drawHand(p, cx, cy, hands.Second, faceR*secondLengthFraction, secondWidth, secondColor, secondTailFraction)

	var hub ui.Path
	hub.Circle(float32(cx), float32(cy), hubRadius)
	p.FillPath(&hub, handColor)

	var pin ui.Path
	pin.Circle(float32(cx), float32(cy), secondPinRadius)
	p.StrokePath(&pin, secondPinWidth, secondColor)
}

func drawHand(p *ui.Painter, cx, cy, angle, length, width float64, color ui.Color, tailFraction float64) {
	x0, y0 := clock.Endpoint(cx, cy, angle, -length*tailFraction)
	x1, y1 := clock.Endpoint(cx, cy, angle, length)
	p.StrokePolyline([][2]float32{{float32(x0), float32(y0)}, {float32(x1), float32(y1)}}, float32(width), color)
}

func windowOptions(w *widget) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:         "Global Clock",
		Width:         320,
		Height:        320,
		Frameless:     true,
		Transparent:   true,
		AlwaysOnTop:   defaultPinned,
		DisableResize: true,
		SkipTaskbar:   true,
		StateKey:      "main-v4",
		Content:       ui.View(w.view),
	}
}

func main() {
	shot := flag.String("shot", "", "render wall time HH:MM:SS in the chosen place, write a PNG, and exit")
	utc := flag.String("utc", "", "render RFC3339 instant in the chosen place, write a PNG, and exit")
	zone := flag.String("zone", "", "place to show: Belgrade, Huizhou, or Shenzhen")
	out := flag.String("out", "clock.png", "PNG path written by --shot or --utc")
	flag.Parse()

	place, err := placeByName(*zone)
	if err != nil {
		log.Fatal(err)
	}

	w := &widget{zone: placeIndex(place), pinned: defaultPinned}
	if *utc != "" {
		fixed, err := fixedUTC(*utc, place)
		if err != nil {
			log.Fatal(err)
		}
		w.now = func(time.Time) time.Time { return fixed }
		runShot(w, *out)
		return
	}
	if *shot != "" {
		fixed, err := fixedTime(*shot, place)
		if err != nil {
			log.Fatal(err)
		}
		w.now = func(time.Time) time.Time { return fixed }
		runShot(w, *out)
		return
	}

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(windowOptions(w))
		wireWindow(w, win)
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

func wireWindow(w *widget, win *mygo.Window) {
	w.resize = func(s int) {
		b := win.Bounds()
		b.X = anchoredLeft(b.X, b.Width, s)
		b.Width, b.Height = s, s
		win.SetBounds(b)
	}
	w.closeWin = win.Close
	w.pin = win.SetAlwaysOnTop
}

// anchoredLeft keeps a top-centered bar in place while the window
// widens: the left edge walks left by half the growth.
func anchoredLeft(oldX, oldW, newW int) int {
	return oldX - (newW-oldW)/2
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
