// Package clock holds the time arithmetic a clock face needs: the angles of
// its hands, its tick marks, and the places it can show. It draws nothing.
package clock

import (
	"math"
	"time"
	_ "time/tzdata"
)

// Place is a city the clock can show, with its time zone.
type Place struct {
	Name string
	Zone *time.Location
}

// Places are the cities the clock can show, in selector order.
var Places = []Place{
	{"Belgrade", mustLoc("Europe/Belgrade")},
	{"Huizhou", mustLoc("Asia/Shanghai")},
	{"Shenzhen", mustLoc("Asia/Shanghai")},
}

// Belgrade is the first place's zone.
var Belgrade = Places[0].Zone

// The embedded tzdata makes LoadLocation succeed on platforms without a
// system zone database, Windows included; a failure here is a build
// mistake, not a runtime condition, so it panics at init.
func mustLoc(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic("clock: loading " + name + ": " + err.Error())
	}
	return loc
}

// Hands are the angles of a clock's hands, in radians, measured clockwise
// from 12 o'clock.
type Hands struct {
	Hour   float64
	Minute float64
	Second float64
}

// HandsOf returns the hand angles at t. It reads the fields of t as given,
// so convert t into its place's zone first. The second hand steps once per
// whole second, and the hour and minute hands follow the minute and second
// fields for the slow motion a quartz clock shows between steps.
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
