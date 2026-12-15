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
	// The EU changes clocks at 01:00 UTC. On 2026-03-29 that is 02:00 CET
	// jumping to 03:00 CEST, so 01:30 UTC is 03:30 CEST.
	spring := time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC).In(Belgrade)
	if spring.Hour() != 3 || spring.Minute() != 30 {
		t.Errorf("2026-03-29 01:30 UTC shows %02d:%02d Belgrade, want 03:30", spring.Hour(), spring.Minute())
	}
	if _, off := spring.Zone(); off != 2*3600 {
		t.Errorf("2026-03-29 01:30 UTC has offset %d, want +7200", off)
	}

	// On 2026-10-25 01:00 UTC, 03:00 CEST falls back to 02:00 CET. At
	// 00:30 UTC the change has not happened, so CEST shows 02:30; at
	// 01:30 UTC it has, so CET also shows 02:30. Both are correct, with
	// different offsets.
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
	if Shenzhen != Shanghai {
		t.Error("Shenzhen alias should share Shanghai's Asia/Shanghai zone")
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
		if zones[p.ZoneName] {
			t.Errorf("zone %q repeats", p.ZoneName)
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
