package clock

import (
	"math"
	"testing"
	"time"
)

func deg(d float64) float64 { return d * math.Pi / 180 }

func at(hour, minute, second int) time.Time {
	return time.Date(2026, 6, 15, hour, minute, second, 0, Belgrade)
}

func near(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %.9f rad, want %.9f rad", name, got, want)
	}
}

func TestHandsOfKnownTimes(t *testing.T) {
	cases := []struct {
		name   string
		t      time.Time
		hour   float64
		minute float64
		second float64
	}{
		{"noon", at(12, 0, 0), 0, 0, 0},
		{"three o'clock", at(3, 0, 0), deg(90), 0, 0},
		{"quarter past one", at(1, 30, 15), deg(45.125), deg(181.5), deg(90)},
		{"quarter to ten", at(9, 45, 0), deg(292.5), deg(270), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := HandsOf(tc.t)
			near(t, "Hour", h.Hour, tc.hour)
			near(t, "Minute", h.Minute, tc.minute)
			near(t, "Second", h.Second, tc.second)
		})
	}
}

func TestHandsOf24KnownTimes(t *testing.T) {
	cases := []struct {
		name   string
		t      time.Time
		hour   float64
		minute float64
		second float64
	}{
		{"midnight", at(0, 0, 0), 0, 0, 0},
		{"six", at(6, 0, 0), deg(90), 0, 0},
		{"noon", at(12, 0, 0), deg(180), 0, 0},
		{"eighteen", at(18, 0, 0), deg(270), 0, 0},
		{"afternoon fractional", at(13, 30, 15), deg(202.5625), deg(181.5), deg(90)},
		{"late evening", at(23, 45, 0), deg(356.25), deg(270), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := HandsOf24(tc.t)
			near(t, "Hour", h.Hour, tc.hour)
			near(t, "Minute", h.Minute, tc.minute)
			near(t, "Second", h.Second, tc.second)
		})
	}
	noon := at(12, 0, 0)
	if HandsOf24(noon).Hour == HandsOf(noon).Hour {
		t.Error("HandsOf24 at noon equals 12-hour hour angle; want distinct 24-hour angle")
	}
}

func TestHandsOf24ReadsFieldsAsGiven(t *testing.T) {
	utc := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	belgrade := time.Date(2026, 6, 15, 10, 8, 42, 0, Belgrade)
	if got, want := HandsOf24(utc), HandsOf24(belgrade); got != want {
		t.Errorf("HandsOf24(%v) = %+v, want %+v", utc, got, want)
	}
}

func TestHandsOfReadsFieldsAsGiven(t *testing.T) {
	utc := time.Date(2026, 6, 15, 10, 8, 42, 0, time.UTC)
	belgrade := time.Date(2026, 6, 15, 10, 8, 42, 0, Belgrade)
	if got, want := HandsOf(utc), HandsOf(belgrade); got != want {
		t.Errorf("HandsOf(%v) = %+v, want %+v", utc, got, want)
	}
}

func TestBelgradeOffsets(t *testing.T) {
	winter := time.Date(2026, 1, 15, 12, 0, 0, 0, Belgrade)
	if got, want := winter.UTC(), time.Date(2026, 1, 15, 11, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("12:00 Belgrade in January = %v UTC, want %v", got, want)
	}
	summer := time.Date(2026, 7, 15, 12, 0, 0, 0, Belgrade)
	if got, want := summer.UTC(), time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("12:00 Belgrade in July = %v UTC, want %v", got, want)
	}
}

func TestBelgradeDST(t *testing.T) {
	spring := time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC).In(Belgrade)
	if spring.Hour() != 3 || spring.Minute() != 30 {
		t.Errorf("2026-03-29 01:30 UTC shows %02d:%02d Belgrade, want 03:30", spring.Hour(), spring.Minute())
	}
	if _, off := spring.Zone(); off != 2*3600 {
		t.Errorf("2026-03-29 01:30 UTC has offset %d, want +7200", off)
	}

	before := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC).In(Belgrade)
	if before.Hour() != 2 || before.Minute() != 30 {
		t.Errorf("2026-10-25 00:30 UTC shows %02d:%02d, want 02:30", before.Hour(), before.Minute())
	}
	if _, off := before.Zone(); off != 2*3600 {
		t.Errorf("2026-10-25 00:30 UTC has offset %d, want +7200 (CEST, before the change)", off)
	}
	after := time.Date(2026, 10, 25, 1, 30, 0, 0, time.UTC).In(Belgrade)
	if after.Hour() != 2 || after.Minute() != 30 {
		t.Errorf("2026-10-25 01:30 UTC shows %02d:%02d, want 02:30", after.Hour(), after.Minute())
	}
	if _, off := after.Zone(); off != 3600 {
		t.Errorf("2026-10-25 01:30 UTC has offset %d, want +3600 (CET, after the change)", off)
	}
}

func TestPlaces(t *testing.T) {
	if len(Places) < 40 {
		t.Fatalf("len(Places) = %d, want a broad world list", len(Places))
	}
	if Places[0].ID != "belgrade" || Places[1].ID != "shanghai" {
		t.Fatalf("Places[0..1] = %q,%q, want belgrade,shanghai", Places[0].ID, Places[1].ID)
	}
	if Places[0].Zone != Belgrade || Places[1].Zone != Shanghai {
		t.Error("Belgrade/Shanghai variables do not match Places[0..1]")
	}
	seen := map[string]bool{}
	zones := map[string]bool{}
	for _, p := range Places {
		if p.ID == "" || p.ZoneName == "" || p.Zone == nil {
			t.Errorf("invalid place %+v", p)
		}
		if seen[p.ID] {
			t.Errorf("place id %q repeats", p.ID)
		}
		seen[p.ID] = true
		if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
			t.Errorf("place %q lat/lon out of range: %.2f,%.2f", p.ID, p.Lat, p.Lon)
		}
		zones[p.ZoneName] = true
	}
	belgradeJan := time.Date(2026, 1, 15, 12, 0, 0, 0, Belgrade)
	if _, off := belgradeJan.Zone(); off != 3600 {
		t.Errorf("Belgrade January offset = %d, want 3600", off)
	}
	belgradeJul := time.Date(2026, 7, 15, 12, 0, 0, 0, Belgrade)
	if _, off := belgradeJul.Zone(); off != 7200 {
		t.Errorf("Belgrade July offset = %d, want 7200", off)
	}
	for _, m := range []int{1, 7} {
		sh := time.Date(2026, time.Month(m), 15, 12, 0, 0, 0, Shanghai)
		if _, off := sh.Zone(); off != 28800 {
			t.Errorf("Shanghai month %d offset = %d, want 28800", m, off)
		}
	}
	order := MenuOrder()
	if len(order) != len(Places) {
		t.Fatalf("MenuOrder len = %d, want %d", len(order), len(Places))
	}
	if order[0] != 1 || order[1] != 0 {
		t.Errorf("MenuOrder starts %v, want China Shanghai (1) then Serbia Belgrade (0) pinned", order[:2])
	}
	inOrder := map[int]bool{}
	for _, idx := range order {
		if idx < 0 || idx >= len(Places) || inOrder[idx] {
			t.Errorf("MenuOrder invalid or duplicate index %d", idx)
		}
		inOrder[idx] = true
	}
	if idx, ok := FindPlace("SHANGHAI"); !ok || idx != 1 {
		t.Errorf("FindPlace(SHANGHAI) = %d,%v; want 1,true", idx, ok)
	}
	if _, ok := FindPlace("atlantis"); ok {
		t.Error("FindPlace(atlantis) succeeded")
	}
}

func TestChinaPlaces(t *testing.T) {
	type bound struct {
		lo, hi float64
	}
	cases := []struct {
		id  string
		lat bound
		lon bound
	}{
		{"shenzhen", bound{22, 23}, bound{113, 115}},
		{"huizhou", bound{22, 24}, bound{113, 116}},
	}
	for _, tc := range cases {
		idx, ok := FindPlace(tc.id)
		if !ok {
			t.Fatalf("FindPlace(%q) missing", tc.id)
		}
		p := Places[idx]
		if p.ZoneName != "Asia/Shanghai" {
			t.Errorf("%s zone = %q, want Asia/Shanghai", tc.id, p.ZoneName)
		}
		if p.Lat < tc.lat.lo || p.Lat > tc.lat.hi || p.Lon < tc.lon.lo || p.Lon > tc.lon.hi {
			t.Errorf("%s coords = %.2f,%.2f, want lat %.0f..%.0f lon %.0f..%.0f", tc.id, p.Lat, p.Lon, tc.lat.lo, tc.lat.hi, tc.lon.lo, tc.lon.hi)
		}
	}
}

func TestTicks(t *testing.T) {
	ticks := Ticks()
	if len(ticks) != 60 {
		t.Fatalf("%d ticks, want 60", len(ticks))
	}
	major := 0
	for i, tick := range ticks {
		near(t, "tick angle", tick.Angle, float64(i)*math.Pi/30)
		if want := i%5 == 0; tick.Major != want {
			t.Errorf("tick %d Major = %v, want %v", i, tick.Major, want)
		}
		if i > 0 && tick.Angle <= ticks[i-1].Angle {
			t.Errorf("tick %d angle %v does not increase past %v", i, tick.Angle, ticks[i-1].Angle)
		}
		if tick.Major {
			major++
		}
	}
	if major != 12 {
		t.Errorf("%d major ticks, want 12", major)
	}
}

func TestEndpoint(t *testing.T) {
	cases := []struct {
		name   string
		angle  float64
		length float64
		x, y   float64
	}{
		{"up", 0, 5, 10, 15},
		{"right", deg(90), 5, 15, 20},
		{"down", deg(180), 5, 10, 25},
		{"left", deg(270), 5, 5, 20},
		{"tail", 0, -5, 10, 25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := Endpoint(10, 20, tc.angle, tc.length)
			near(t, "x", x, tc.x)
			near(t, "y", y, tc.y)
		})
	}
}
