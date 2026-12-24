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
	Lat      float64
	Lon      float64
}

var Places = []Place{
	mustPlace("belgrade", "Europe/Belgrade", 44.82, 20.46),
	mustPlace("shanghai", "Asia/Shanghai", 31.23, 121.47),
	mustPlace("buenos-aires", "America/Argentina/Buenos_Aires", -34.60, -58.38),
	mustPlace("sydney", "Australia/Sydney", -33.87, 151.21),
	mustPlace("vienna", "Europe/Vienna", 48.21, 16.37),
	mustPlace("sao-paulo", "America/Sao_Paulo", -23.55, -46.63),
	mustPlace("toronto", "America/Toronto", 43.65, -79.38),
	mustPlace("santiago", "America/Santiago", -33.45, -70.67),
	mustPlace("bogota", "America/Bogota", 4.71, -74.07),
	mustPlace("prague", "Europe/Prague", 50.08, 14.42),
	mustPlace("copenhagen", "Europe/Copenhagen", 55.68, 12.57),
	mustPlace("cairo", "Africa/Cairo", 30.04, 31.24),
	mustPlace("helsinki", "Europe/Helsinki", 60.17, 24.94),
	mustPlace("paris", "Europe/Paris", 48.85, 2.35),
	mustPlace("berlin", "Europe/Berlin", 52.52, 13.40),
	mustPlace("athens", "Europe/Athens", 37.98, 23.73),
	mustPlace("budapest", "Europe/Budapest", 47.50, 19.04),
	mustPlace("mumbai", "Asia/Kolkata", 19.08, 72.88),
	mustPlace("jakarta", "Asia/Jakarta", -6.21, 106.85),
	mustPlace("dublin", "Europe/Dublin", 53.35, -6.26),
	mustPlace("jerusalem", "Asia/Jerusalem", 31.77, 35.21),
	mustPlace("rome", "Europe/Rome", 41.90, 12.50),
	mustPlace("tokyo", "Asia/Tokyo", 35.68, 139.69),
	mustPlace("nairobi", "Africa/Nairobi", -1.29, 36.82),
	mustPlace("mexico-city", "America/Mexico_City", 19.43, -99.13),
	mustPlace("casablanca", "Africa/Casablanca", 33.57, -7.59),
	mustPlace("kathmandu", "Asia/Kathmandu", 27.71, 85.32),
	mustPlace("amsterdam", "Europe/Amsterdam", 52.37, 4.90),
	mustPlace("auckland", "Pacific/Auckland", -36.85, 174.76),
	mustPlace("oslo", "Europe/Oslo", 59.91, 10.75),
	mustPlace("warsaw", "Europe/Warsaw", 52.23, 21.01),
	mustPlace("lisbon", "Europe/Lisbon", 38.72, -9.14),
	mustPlace("bucharest", "Europe/Bucharest", 44.43, 26.10),
	mustPlace("moscow", "Europe/Moscow", 55.76, 37.62),
	mustPlace("riyadh", "Asia/Riyadh", 24.71, 46.68),
	mustPlace("singapore", "Asia/Singapore", 1.35, 103.82),
	mustPlace("johannesburg", "Africa/Johannesburg", -26.20, 28.05),
	mustPlace("seoul", "Asia/Seoul", 37.57, 126.98),
	mustPlace("madrid", "Europe/Madrid", 40.42, -3.70),
	mustPlace("stockholm", "Europe/Stockholm", 59.33, 18.07),
	mustPlace("zurich", "Europe/Zurich", 47.38, 8.54),
	mustPlace("tehran", "Asia/Tehran", 35.69, 51.39),
	mustPlace("kuala-lumpur", "Asia/Kuala_Lumpur", 3.14, 101.69),
	mustPlace("manila", "Asia/Manila", 14.60, 120.98),
	mustPlace("bangkok", "Asia/Bangkok", 13.76, 100.50),
	mustPlace("istanbul", "Europe/Istanbul", 41.01, 28.98),
	mustPlace("dubai", "Asia/Dubai", 25.20, 55.27),
	mustPlace("london", "Europe/London", 51.51, -0.13),
	mustPlace("new-york", "America/New_York", 40.71, -74.01),
	mustPlace("chicago", "America/Chicago", 41.88, -87.63),
	mustPlace("los-angeles", "America/Los_Angeles", 34.05, -118.24),
	mustPlace("ho-chi-minh", "Asia/Ho_Chi_Minh", 10.82, 106.63),
	mustPlace("lagos", "Africa/Lagos", 6.52, 3.37),
	mustPlace("lima", "America/Lima", -12.05, -77.04),
	mustPlace("shenzhen", "Asia/Shanghai", 22.54, 114.06),
	mustPlace("huizhou", "Asia/Shanghai", 23.11, 114.42),
}

var Belgrade = Places[0].Zone

var Shanghai = Places[1].Zone

var PinnedPlaceOrder = []string{"shanghai", "belgrade"}

func mustPlace(id, zone string, lat, lon float64) Place {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		panic("clock: loading " + zone + ": " + err.Error())
	}
	return Place{ID: id, ZoneName: zone, Zone: loc, Lat: lat, Lon: lon}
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
