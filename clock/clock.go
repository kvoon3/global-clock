// Package clock holds the time arithmetic a clock face needs: the angles of
// its hands, its tick marks, and the places it can show. It draws nothing.
package clock

import (
	"math"
	"strings"
	"time"
	_ "time/tzdata"
)

// Place is a city the clock can show, with its time zone.
type Place struct {
	// ID is the stable identifier stored in settings and passed to --zone.
	ID string
	// ZoneName is the IANA time zone name.
	ZoneName string
	Zone     *time.Location
}

// Places are the time zones the clock can show. The first two are the
// original Belgrade and Shanghai zones; the remaining places are listed in
// menu order. Use MenuOrder for the display order, where China Shanghai and
// Serbia Belgrade are pinned first.
var Places = []Place{
	mustPlace("belgrade", "Europe/Belgrade"),
	mustPlace("shanghai", "Asia/Shanghai"),
	mustPlace("buenos-aires", "America/Argentina/Buenos_Aires"),
	mustPlace("sydney", "Australia/Sydney"),
	mustPlace("vienna", "Europe/Vienna"),
	mustPlace("sao-paulo", "America/Sao_Paulo"),
	mustPlace("toronto", "America/Toronto"),
	mustPlace("santiago", "America/Santiago"),
	mustPlace("bogota", "America/Bogota"),
	mustPlace("prague", "Europe/Prague"),
	mustPlace("copenhagen", "Europe/Copenhagen"),
	mustPlace("cairo", "Africa/Cairo"),
	mustPlace("helsinki", "Europe/Helsinki"),
	mustPlace("paris", "Europe/Paris"),
	mustPlace("berlin", "Europe/Berlin"),
	mustPlace("athens", "Europe/Athens"),
	mustPlace("budapest", "Europe/Budapest"),
	mustPlace("mumbai", "Asia/Kolkata"),
	mustPlace("jakarta", "Asia/Jakarta"),
	mustPlace("dublin", "Europe/Dublin"),
	mustPlace("jerusalem", "Asia/Jerusalem"),
	mustPlace("rome", "Europe/Rome"),
	mustPlace("tokyo", "Asia/Tokyo"),
	mustPlace("nairobi", "Africa/Nairobi"),
	mustPlace("mexico-city", "America/Mexico_City"),
	mustPlace("casablanca", "Africa/Casablanca"),
	mustPlace("kathmandu", "Asia/Kathmandu"),
	mustPlace("amsterdam", "Europe/Amsterdam"),
	mustPlace("auckland", "Pacific/Auckland"),
	mustPlace("oslo", "Europe/Oslo"),
	mustPlace("warsaw", "Europe/Warsaw"),
	mustPlace("lisbon", "Europe/Lisbon"),
	mustPlace("bucharest", "Europe/Bucharest"),
	mustPlace("moscow", "Europe/Moscow"),
	mustPlace("riyadh", "Asia/Riyadh"),
	mustPlace("singapore", "Asia/Singapore"),
	mustPlace("johannesburg", "Africa/Johannesburg"),
	mustPlace("seoul", "Asia/Seoul"),
	mustPlace("madrid", "Europe/Madrid"),
	mustPlace("stockholm", "Europe/Stockholm"),
	mustPlace("zurich", "Europe/Zurich"),
	mustPlace("tehran", "Asia/Tehran"),
	mustPlace("kuala-lumpur", "Asia/Kuala_Lumpur"),
	mustPlace("manila", "Asia/Manila"),
	mustPlace("bangkok", "Asia/Bangkok"),
	mustPlace("istanbul", "Europe/Istanbul"),
	mustPlace("dubai", "Asia/Dubai"),
	mustPlace("london", "Europe/London"),
	mustPlace("new-york", "America/New_York"),
	mustPlace("chicago", "America/Chicago"),
	mustPlace("los-angeles", "America/Los_Angeles"),
	mustPlace("ho-chi-minh", "Asia/Ho_Chi_Minh"),
	mustPlace("lagos", "Africa/Lagos"),
	mustPlace("lima", "America/Lima"),
}

// Belgrade is the first place's zone.
var Belgrade = Places[0].Zone

// Shanghai is the second place's zone (Asia/Shanghai, also Shenzhen and
// Huizhou).
var Shanghai = Places[1].Zone

// Shenzhen is kept as an alias for Shanghai for backward compatibility.
var Shenzhen = Shanghai

// PinnedPlaceOrder is the display order of the pinned top places: China
// Shanghai first, then Serbia Belgrade.
var PinnedPlaceOrder = []string{"shanghai", "belgrade"}

func mustPlace(id, zone string) Place {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		panic("clock: loading " + zone + ": " + err.Error())
	}
	return Place{ID: id, ZoneName: zone, Zone: loc}
}

// FindPlace returns the index of the place with the given ID, ignoring case.
func FindPlace(id string) (int, bool) {
	for i, p := range Places {
		if strings.EqualFold(p.ID, id) {
			return i, true
		}
	}
	return 0, false
}

// MenuOrder returns the place indices in dropdown order: the pinned China
// Shanghai and Serbia Belgrade items first, then every other place.
func MenuOrder() []int {
	order := make([]int, 0, len(Places))
	seen := make(map[int]bool, len(Places))
	for _, id := range PinnedPlaceOrder {
		if i, ok := FindPlace(id); ok && !seen[i] {
			order = append(order, i)
			seen[i] = true
		}
	}
	for i := range Places {
		if !seen[i] {
			order = append(order, i)
		}
	}
	return order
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
