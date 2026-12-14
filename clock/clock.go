// Package clock holds the time arithmetic a clock face needs: the angles of
// its hands, its tick marks, and Belgrade wall time. It draws nothing.
package clock

import (
	"math"
	"time"
	_ "time/tzdata"
)

// Belgrade is the clock's time zone. The embedded tzdata makes
// LoadLocation succeed on platforms without a system zone database,
// Windows included; a failure here is a build mistake, not a runtime
// condition, so it panics at init.
var Belgrade = mustBelgrade()

func mustBelgrade() *time.Location {
	loc, err := time.LoadLocation("Europe/Belgrade")
	if err != nil {
		panic("clock: loading Europe/Belgrade: " + err.Error())
	}
	return loc
}

// In reads t in Belgrade wall time.
func In(t time.Time) time.Time { return t.In(Belgrade) }

// Hands are the angles of a clock's hands, in radians, measured clockwise
// from 12 o'clock.
type Hands struct {
	Hour   float64
	Minute float64
	Second float64
}

// HandsOf returns the hand angles at t. It reads the fields of t as given,
// so convert with In first. The second hand steps once per whole second,
// and the hour and minute hands follow the minute and second fields for
// the slow motion a quartz clock shows between steps.
func HandsOf(t time.Time) Hands {
	hour := float64(t.Hour()%12) + float64(t.Minute())/60 + float64(t.Second())/3600
	minute := float64(t.Minute()) + float64(t.Second())/60
	return Hands{
		Hour:   hour * (math.Pi / 6),
		Minute: minute * (math.Pi / 30),
		Second: float64(t.Second()) * (math.Pi / 30),
	}
}

// Tick is one of the 60 marks around the face.
type Tick struct {
	Angle float64
	Major bool
}

// Ticks returns the face's marks, one per minute, with every fifth major.
func Ticks() [60]Tick {
	var ticks [60]Tick
	for i := range ticks {
		ticks[i] = Tick{Angle: float64(i) * (math.Pi / 30), Major: i%5 == 0}
	}
	return ticks
}

// Endpoint returns the point at length along angle from (cx, cy), for an
// angle measured clockwise from straight up. A negative length points the
// other way, which is where a hand's tail goes.
func Endpoint(cx, cy, angle, length float64) (float64, float64) {
	return cx + math.Sin(angle)*length, cy - math.Cos(angle)*length
}
