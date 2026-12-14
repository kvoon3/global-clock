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
	now func(time.Time) time.Time
}

func (w *widget) view(c *ui.Context) {
	c.Root().Background(ui.Transparent)
	now := clock.In(c.Now())
	if w.now != nil {
		now = w.now(c.Now())
	}
	hands := clock.HandsOf(now)
	ui.Box(c).Fill().DragWindow().Draw(func(p *ui.Painter, r ui.Rect) {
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
		DisableResize: true,
		CornerRadius:  160,
		SkipTaskbar:   true,
		StateKey:      "main",
		Content:       ui.View(w.view),
	}
}

func main() {
	shot := flag.String("shot", "", "render Belgrade wall time HH:MM:SS, write a PNG, and exit")
	out := flag.String("out", "clock.png", "PNG path written by --shot")
	flag.Parse()

	w := &widget{}
	if *shot != "" {
		fixed, err := fixedTime(*shot)
		if err != nil {
			log.Fatal(err)
		}
		w.now = func(time.Time) time.Time { return fixed }
		runShot(w, *out)
		return
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(windowOptions(w))
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func fixedTime(hhmmss string) (time.Time, error) {
	parsed, err := time.Parse("15:04:05", hhmmss)
	if err != nil {
		return time.Time{}, fmt.Errorf("--shot: %w", err)
	}
	today := clock.In(time.Now())
	return time.Date(today.Year(), today.Month(), today.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, clock.Belgrade), nil
}

func runShot(w *widget, out string) {
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(windowOptions(w))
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
