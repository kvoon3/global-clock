package clock

import (
	"math"
	"strings"
	"time"
	_ "time/tzdata"
)

type Place struct {
	ID       string
	ZoneName string
	Zone     *time.Location
}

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

var Belgrade = Places[0].Zone

var Shanghai = Places[1].Zone

var PinnedPlaceOrder = []string{"shanghai", "belgrade"}

func mustPlace(id, zone string) Place {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		panic("clock: loading " + zone + ": " + err.Error())
	}
	return Place{ID: id, ZoneName: zone, Zone: loc}
}

func FindPlace(id string) (int, bool) {
	for i, p := range Places {
		if strings.EqualFold(p.ID, id) {
			return i, true
		}
	}
	return 0, false
}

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

type Hands struct {
	Hour   float64
	Minute float64
	Second float64
}

func HandsOf(t time.Time) Hands {
	hour := float64(t.Hour()%12) + float64(t.Minute())/60 + float64(t.Second())/3600
	minute := float64(t.Minute()) + float64(t.Second())/60
	return Hands{
		Hour:   hour * (math.Pi / 6),
		Minute: minute * (math.Pi / 30),
		Second: float64(t.Second()) * (math.Pi / 30),
	}
}

func HandsOfSmooth(t time.Time) Hands {
	sec := float64(t.Second()) + float64(t.Nanosecond())/1e9
	minute := float64(t.Minute()) + sec/60
	hour := float64(t.Hour()%12) + minute/60
	return Hands{
		Hour:   hour * (math.Pi / 6),
		Minute: minute * (math.Pi / 30),
		Second: sec * (math.Pi / 30),
	}
}

func HandsOf24(t time.Time) Hands {
	hour := float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600
	minute := float64(t.Minute()) + float64(t.Second())/60
	return Hands{
		Hour:   hour * (math.Pi / 12),
		Minute: minute * (math.Pi / 30),
		Second: float64(t.Second()) * (math.Pi / 30),
	}
}

type Tick struct {
	Angle float64
	Major bool
}

func Ticks() [60]Tick {
	var ticks [60]Tick
	for i := range ticks {
		ticks[i] = Tick{Angle: float64(i) * (math.Pi / 30), Major: i%5 == 0}
	}
	return ticks
}

func Endpoint(cx, cy, angle, length float64) (float64, float64) {
	return cx + math.Sin(angle)*length, cy - math.Cos(angle)*length
}
