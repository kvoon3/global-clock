package main

import (
	"math"
	"strconv"
	"strings"
)

type pixelCondition string

const (
	pixelClear       pixelCondition = "clear"
	pixelPartlyCloud pixelCondition = "partly-cloudy"
	pixelCloudy      pixelCondition = "cloudy"
	pixelRain        pixelCondition = "rain"
	pixelStorm       pixelCondition = "storm"
	pixelSnow        pixelCondition = "snow"
	pixelWind        pixelCondition = "wind"
	pixelFog         pixelCondition = "fog"
)

type pixelHour struct {
	Temp         float64
	Condition    pixelCondition
	Intensity    float64
	IntensitySet bool
	Label        string
}

func pxClamp(v, a, b float64) float64 {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}

func pxClamp01(v float64) float64 {
	return pxClamp(v, 0, 1)
}

func pxLerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func pxSmooth(a, b, v float64) float64 {
	t := pxClamp01((v - a) / (b - a))
	return t * t * (3 - 2*t)
}

var pixelBayer = func() [64]float64 {
	quarter := func(x, y int) int {
		if y != 0 {
			if x != 0 {
				return 1
			}
			return 3
		}
		if x != 0 {
			return 2
		}
		return 0
	}
	var out [64]float64
	for i := range out {
		x := i & 7
		y := i >> 3
		v := 0
		for bit := 0; bit < 3; bit++ {
			v = v*4 + quarter((x>>bit)&1, (y>>bit)&1)
		}
		out[i] = (float64(v) + 0.5) / 64
	}
	return out
}()

func pxScreen(x, y int) float64 {
	return pixelBayer[(y&7)*8+(x&7)]
}

type pixelRand struct {
	a int32
}

func newPixelRand(seed int32) *pixelRand {
	return &pixelRand{a: seed}
}

func (r *pixelRand) next() float64 {
	r.a |= 0
	r.a = int32(uint32(r.a) + 0x6d2b79f5)
	u := uint32(r.a)
	t := int32(u^(u>>15)) * int32(u|1)
	u2 := uint32(t)
	t = (t + int32(u2^(u2>>7))*int32(u2|61)) ^ t
	u3 := uint32(t)
	return float64(u3^(u3>>14)) / 4294967296
}

func pxHash(x, y int) float64 {
	h := int32(x)*374761393 + int32(y)*668265263
	u := uint32(h)
	h = int32(u^(u>>13)) * 1274126177
	u = uint32(h)
	return float64(u^(u>>16)) / 4294967296
}

func pxNoise(x, y float64) float64 {
	xi := int(math.Floor(x))
	yi := int(math.Floor(y))
	u := pxSmooth(0, 1, x-float64(xi))
	v := pxSmooth(0, 1, y-float64(yi))
	return pxLerp(
		pxLerp(pxHash(xi, yi), pxHash(xi+1, yi), u),
		pxLerp(pxHash(xi, yi+1), pxHash(xi+1, yi+1), u),
		v,
	)
}

func pxFbm(x, y float64) float64 {
	return pxNoise(x, y)*0.55 + pxNoise(x*2.1, y*2.1)*0.3 + pxNoise(x*4.3, y*4.3)*0.15
}

func pxRidge(p []float64) func(float64) float64 {
	return func(x float64) float64 {
		i := 0
		for i < len(p)-4 && x > p[i+2] {
			i += 2
		}
		x0 := p[i]
		x1 := p[i+2]
		k := pxSmooth(x0, x1, x)*0.35 + pxClamp01((x-x0)/(x1-x0))*0.65
		return pxLerp(p[i+1], p[i+3], k)
	}
}

func pxKeyed(p []float64) func(float64) float64 {
	return func(x float64) float64 {
		for i := 0; i < len(p)-2; i += 2 {
			if x <= p[i+2] {
				return pxLerp(p[i+1], p[i+3], pxSmooth(p[i], p[i+2], x))
			}
		}
		return p[len(p)-1]
	}
}

type pixelRGB [3]float64

func pxToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func pxToGamma(c float64) float64 {
	if c <= 0.0031308 {
		return c * 12.92
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

func pxHexToLab(x string) pixelRGB {
	var rgbArr [3]float64
	for i := 0; i < 3; i++ {
		n, _ := strconv.ParseInt(x[i*2:i*2+2], 16, 32)
		rgbArr[i] = pxToLinear(float64(n) / 255)
	}
	r, g, b := rgbArr[0], rgbArr[1], rgbArr[2]
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return pixelRGB{
		0.2104542553*l + 0.793617785*m - 0.0040720468*s,
		1.9779984951*l - 2.428592205*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.808675766*s,
	}
}

func pxLabToRgb(c pixelRGB) pixelRGB {
	L, a, b := c[0], c[1], c[2]
	lv := L + 0.3963377774*a + 0.2158037573*b
	mv := L - 0.1055613458*a - 0.0638541728*b
	sv := L - 0.0894841775*a - 1.291485548*b
	l := lv * lv * lv
	m := mv * mv * mv
	s := sv * sv * sv
	vals := [3]float64{
		4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.707614701*s,
	}
	var out pixelRGB
	for i, v := range vals {
		out[i] = math.Round(255 * pxClamp01(pxToGamma(pxClamp01(v))))
	}
	return out
}

func pxMixLab(a, b pixelRGB, t float64) pixelRGB {
	return pixelRGB{
		pxLerp(a[0], b[0], t),
		pxLerp(a[1], b[1], t),
		pxLerp(a[2], b[2], t),
	}
}

type pixelInks struct {
	lab  []pixelRGB
	rgb  []pixelRGB
	tone [11]float64
}

func pixelMakeInks(hexes string, tone [11]float64) pixelInks {
	parts := strings.Fields(hexes)
	lab := make([]pixelRGB, 0, len(parts))
	for _, p := range parts {
		lab = append(lab, pxHexToLab(p))
	}
	ground := lab[4]
	light := ground[0] > 0.5
	other := lab[0]
	t := 0.6
	if light {
		other = lab[1]
		t = 0.26
	}
	shadow := pxMixLab(ground, other, t)
	rgb := make([]pixelRGB, 0, len(lab)+1)
	for _, c := range lab {
		rgb = append(rgb, pxLabToRgb(c))
	}
	rgb = append(rgb, pxLabToRgb(shadow))
	return pixelInks{lab: lab, rgb: rgb, tone: tone}
}

const pixelNightHex = "0a1526 17375a 5b8fa8 f7e6b4 14293f"

type pixelCanonicalStop struct {
	h    float64
	inks pixelInks
}

var pixelCanonicalDay = []pixelCanonicalStop{
	{0, pixelMakeInks(pixelNightHex, [11]float64{0.04, 1.95, 1.75, 0.62, 0, 0.06, 0, 10, 1.1, 1.4, 1})},
	{4.2, pixelMakeInks("0c1a30 1b4268 6a9db3 f8e4b9 1b3850", [11]float64{0.2, 2, 1.6, 0.6, 0.03, 0.1, 0.2, 12, 1.3, 1.7, 1})},
	{5.6, pixelMakeInks("14233c 2f5d7e e79a86 ffe2bb 6f8796", [11]float64{0.75, 2.15, 1.6, 0.46, 0.05, 0.2, 0.8, 14, 1.7, 2.1, 0.8})},
	{7, pixelMakeInks("26304a c5545a f9a47c ffeac4 f5cba9", [11]float64{1, 2.3, 1.5, 0.68, 0.1, 0.2, 0.9, 10, 2.5, 2.6, 1.1})},
	{8.2, pixelMakeInks("1c4049 4f9585 f5c389 fff1cb f3dcb0", [11]float64{1, 2.45, 1.45, 0.78, 0.1, 0.24, 0.9, 11, 2.7, 2.7, 1})},
	{9.6, pixelMakeInks("133e49 168a94 86cfc2 fff2ce f0e4ba", [11]float64{1, 2.5, 1.5, 0.95, 0.1, 0.22, 0.8, 10, 3, 2.7, 1})},
	{12, pixelMakeInks("10394c 1576a8 78c4cb fff6da ebe2c0", [11]float64{1, 2.4, 1.6, 1, 0.05, 0.15, 0.75, 9, 3.1, 2.6, 0.9})},
	{15.2, pixelMakeInks("15414c 1c7f93 8accbd fff3cf ede3bb", [11]float64{1, 2.45, 1.55, 0.95, 0.08, 0.2, 0.8, 10, 3, 2.6, 1})},
	{17.7, pixelMakeInks("1a3138 2c7a74 ecb559 fff1c0 efcf93", [11]float64{1, 2.4, 1.3, 0.75, 0.05, 0.15, 0.9, 12, 2.5, 2.4, 1.1})},
	{19, pixelMakeInks("2b1a20 a9372b f3923a ffe196 f1b871", [11]float64{1, 2.3, 1.3, 0.56, 0, 0.12, 1, 12, 2.3, 2.4, 1.2})},
	{20.3, pixelMakeInks("141c2e 30506f e07a66 ffd9a2 c98873", [11]float64{0.7, 2.35, 1.7, 0.42, 0, 0.08, 0.6, 14, 1.6, 2, 0.9})},
	{21.5, pixelMakeInks("0b1628 193b60 5f94ad f9e6b2 172e47", [11]float64{0.08, 2, 1.75, 0.62, 0, 0.06, 0, 10, 1.2, 1.5, 1})},
	{24, pixelMakeInks(pixelNightHex, [11]float64{0.04, 1.95, 1.75, 0.62, 0, 0.06, 0, 10, 1.1, 1.4, 1})},
}

var (
	pixelOvercastInks = pixelMakeInks("17394a 2b7293 86b9bb fbf0d4 d9d5b9", [11]float64{1, 2.3, 1.5, 0.92, 0.05, 0.2, 0.7, 10, 2.8, 2.5, 0.8})
	pixelWetInks      = pixelMakeInks("13222b 35575f 82a39b eae7c8 93a79c", [11]float64{0.8, 1.92, 1, 0.66, 0.05, 0.3, 0.3, 10, 1.9, 2, 0.3})
	pixelDryingInks   = pixelMakeInks("14272c 36625e 9bae86 f3eabd aeb78f", [11]float64{0.85, 2.3, 1, 0.72, 0.05, 0.25, 0.5, 12, 2, 2, 0.5})
	pixelSnowyInks    = pixelMakeInks("1a2c40 4b6d8c a9c4d3 fbf8ee cddae2", [11]float64{0.8, 2.1, 1.1, 0.8, 0.12, 0.3, 0.3, 10, 2.2, 2.4, 0.3})
	pixelFoggyInks    = pixelMakeInks("22313a 5a757f b3c1bd f4f0df c8cfc8", [11]float64{0.9, 2.2, 1.1, 0.7, 0.12, 0.4, 0.3, 12, 2.2, 2.4, 0.3})
)

type pixelLevels struct {
	Storm float64
	Rain  float64
	Bolt  float64
	Snow  float64
	Fog   float64
	Wind  float64
}

func pixelLevelsOf(hour pixelHour) pixelLevels {
	var v pixelLevels
	c := hour.Condition
	if c == "" {
		c = pixelClear
	}
	def := 1.0
	if c == pixelRain || c == pixelSnow {
		def = 0.75
	}
	i := def
	if hour.IntensitySet {
		i = hour.Intensity
	}
	i = pxClamp01(i)
	switch c {
	case pixelPartlyCloud:
		v.Storm = 0.18 * i
	case pixelCloudy:
		v.Storm = 0.82 * i
	case pixelRain:
		v.Storm = pxLerp(0.75, 1, i)
		v.Rain = i
	case pixelStorm:
		v.Storm = 1
		v.Rain = i
		v.Bolt = 1
	case pixelSnow:
		v.Storm = pxLerp(0.6, 0.9, i)
		v.Snow = i
	case pixelFog:
		v.Fog = i
	case pixelWind:
		v.Storm = 0.12 * i
		v.Wind = i
	case pixelClear:
	}
	return v
}

type pixelStop struct {
	h    float64
	inks pixelInks
}

type pixelDay struct {
	hours    []pixelHour
	last     int
	bars     int
	sunrise  float64
	sunset   float64
	marks    [4][2]float64
	stops    []pixelStop
	levelArr []pixelLevels
	lo       float64
	rng      float64
}

func pixelParseTime(v string, or float64) float64 {
	for i := 0; i+2 < len(v); i++ {
		if v[i] != ':' {
			continue
		}
		hs := i
		for hs > 0 && v[hs-1] >= '0' && v[hs-1] <= '9' {
			hs--
		}
		hoursPart := v[hs:i]
		if len(hoursPart) < 1 || len(hoursPart) > 2 {
			continue
		}
		if i+2 >= len(v) {
			continue
		}
		m1, m2 := v[i+1], v[i+2]
		if m1 < '0' || m1 > '9' || m2 < '0' || m2 > '9' {
			continue
		}
		hh, err1 := strconv.Atoi(hoursPart)
		mm, err2 := strconv.Atoi(v[i+1 : i+3])
		if err1 != nil || err2 != nil {
			continue
		}
		return float64(hh) + float64(mm)/60
	}
	return or
}

const (
	pixelSunriseCanon = 6.0
	pixelSunsetCanon  = 20 + 2.0/60.0
)

func pixelWarpMarks(marks [4][2]float64, from, to int, v float64) float64 {
	i := 0
	for i < 2 && v > marks[i+1][from] {
		i++
	}
	p := marks[i]
	q := marks[i+1]
	return p[to] + ((v-p[from])/(q[from]-p[from]))*(q[to]-p[to])
}

func createPixelDay(hourly []pixelHour, sunriseStr, sunsetStr string, fahrenheit bool) *pixelDay {
	known := func(h *pixelHour) bool {
		return h != nil && !math.IsNaN(h.Temp) && !math.IsInf(h.Temp, 0)
	}
	before := 0.0
	found := false
	for i := range hourly {
		if known(&hourly[i]) {
			before = hourly[i].Temp
			found = true
			break
		}
	}
	if !found {
		before = 0
	}
	src := hourly
	if len(src) > 25 {
		src = src[:25]
	}
	hours := make([]pixelHour, 0, len(src))
	for _, h := range src {
		hh := h
		if known(&hh) {
			before = hh.Temp
		} else {
			hh.Temp = before
		}
		hours = append(hours, hh)
	}
	if len(hours) == 0 {
		hours = append(hours, pixelHour{Temp: 0})
	}
	last := len(hours) - 1
	sunrise := pxClamp(pixelParseTime(sunriseStr, pixelSunriseCanon), 0.5, 21)
	set := pixelParseTime(sunsetStr, pixelSunsetCanon)
	if set < sunrise {
		set += 24
	}
	sunset := pxClamp(set, sunrise+2, 23.5)
	d := &pixelDay{
		hours:   hours,
		last:    last,
		sunrise: sunrise,
		sunset:  sunset,
		marks: [4][2]float64{
			{0, 0},
			{sunrise, pixelSunriseCanon},
			{sunset, pixelSunsetCanon},
			{24, 24},
		},
	}
	if len(hours) < 24 {
		d.bars = len(hours)
	} else {
		d.bars = 24
	}
	d.levelArr = make([]pixelLevels, len(hours))
	for i, h := range hours {
		d.levelArr[i] = pixelLevelsOf(h)
	}
	lo := hours[0].Temp
	hi := hours[0].Temp
	for _, h := range hours {
		if h.Temp < lo {
			lo = h.Temp
		}
		if h.Temp > hi {
			hi = h.Temp
		}
	}
	minRange := 14.0
	if fahrenheit {
		minRange = 25.2
	}
	d.lo = lo
	d.rng = math.Max(minRange, hi-lo)
	d.stops = d.buildStops()
	return d
}

func (d *pixelDay) span(h float64) (a, b int, f float64) {
	a = int(math.Floor(h))
	maxA := d.last - 1
	if maxA < 0 {
		maxA = 0
	}
	if a < 0 {
		a = 0
	}
	if a > maxA {
		a = maxA
	}
	b = a + 1
	if b > d.last {
		b = d.last
	}
	return a, b, pxClamp01(h - float64(a))
}

func (d *pixelDay) tempAt(h float64) float64 {
	a, b, f := d.span(h)
	return pxLerp(d.hours[a].Temp, d.hours[b].Temp, f)
}

func (d *pixelDay) levelsAt(h float64) pixelLevels {
	a, b, f := d.span(h)
	k := pxSmooth(0.25, 1, f)
	la := d.levelArr[a]
	lb := d.levelArr[b]
	return pixelLevels{
		Storm: pxLerp(la.Storm, lb.Storm, k),
		Rain:  pxLerp(la.Rain, lb.Rain, k),
		Bolt:  pxLerp(la.Bolt, lb.Bolt, k),
		Snow:  pxLerp(la.Snow, lb.Snow, k),
		Fog:   pxLerp(la.Fog, lb.Fog, k),
		Wind:  pxLerp(la.Wind, lb.Wind, k),
	}
}

func (d *pixelDay) settledAt(h float64) float64 {
	sum := 0.0
	for i, l := range d.levelArr {
		if l.Snow != 0 && float64(i) <= h {
			w := math.Min(1, h-float64(i))
			if i == 0 {
				w = 1.5
			}
			sum += l.Snow * w
		}
	}
	return pxClamp01(sum / 1.5)
}

func (d *pixelDay) solar(h float64) float64 {
	return pixelWarpMarks(d.marks, 0, 1, h)
}

func (d *pixelDay) clockHour(h float64) float64 {
	return pixelWarpMarks(d.marks, 1, 0, h)
}

func (d *pixelDay) riseAt(h float64) float64 {
	return ((d.tempAt(h) - d.lo) / d.rng) * 12.04
}

func (d *pixelDay) buildStops() []pixelStop {
	stops := make([]pixelStop, 0, len(pixelCanonicalDay))
	for _, s := range pixelCanonicalDay {
		stops = append(stops, pixelStop{h: d.clockHour(s.h), inks: s.inks})
	}
	filtered := stops[:0]
	for _, s := range stops {
		H := d.solar(s.h)
		edge := math.Abs(H-5.6) < 0.05 || math.Abs(H-20.3) < 0.05
		if !edge || d.levelsAt(s.h).Storm < 0.55 {
			filtered = append(filtered, s)
		}
	}
	stops = filtered
	cover := func(from, to float64, add []pixelStop) {
		kept := stops[:0]
		for _, s := range stops {
			if s.h < from || s.h > to || s.h == 0 || s.h == 24 {
				kept = append(kept, s)
			}
		}
		stops = kept
		for _, s := range add {
			if s.h > 0.1 && s.h < 23.9 {
				stops = append(stops, s)
			}
		}
	}
	byDay := func(h float64) bool {
		s := d.solar(h)
		return s > 6.6 && s < 19.6
	}
	falls := make([]bool, len(d.levelArr))
	for i, l := range d.levelArr {
		falls[i] = byDay(float64(i)) && math.Max(l.Rain, l.Snow) > 0.1
	}
	eachRun := func(on []bool, done func(s, e int)) {
		for s := 0; s < len(on); s++ {
			if !on[s] {
				continue
			}
			e := s
			for e+1 < len(on) && (on[e+1] || (e+2 < len(on) && on[e+2])) {
				e++
			}
			done(s, e)
			s = e
		}
	}
	hold := func(set pixelInks) func(s, e int) {
		return func(s, e int) {
			src := []int{s}
			if e != s {
				src = append(src, e)
			}
			add := make([]pixelStop, 0, len(src))
			for _, h := range src {
				add = append(add, pixelStop{h: float64(h), inks: set})
			}
			cover(float64(s)-0.7, float64(e)+0.7, add)
		}
	}
	overcastRun := make([]bool, len(d.levelArr))
	for i, l := range d.levelArr {
		var prevFall, curFall, nextFall bool
		if i-1 >= 0 {
			prevFall = falls[i-1]
		}
		curFall = falls[i]
		if i+1 < len(falls) {
			nextFall = falls[i+1]
		}
		overcastRun[i] = byDay(float64(i)) && l.Storm > 0.6 && !prevFall && !curFall && !nextFall
	}
	eachRun(overcastRun, hold(pixelOvercastInks))
	fogRun := make([]bool, len(d.levelArr))
	for i, l := range d.levelArr {
		fogRun[i] = byDay(float64(i)) && d.solar(float64(i)) > 8.6 && l.Fog > 0.5
	}
	eachRun(fogRun, hold(pixelFoggyInks))
	eachRun(falls, func(s, e int) {
		from := float64(s) - 1.4
		to := float64(e) + 0.5
		if e <= s {
			to = float64(e) + 1.2
		}
		kind := func(h int) pixelInks {
			var snow, rain float64
			if h >= 0 && h < len(d.levelArr) {
				snow = d.levelArr[h].Snow
				rain = d.levelArr[h].Rain
			}
			if snow > rain {
				return pixelSnowyInks
			}
			return pixelWetInks
		}
		var add []pixelStop
		if byDay(from) {
			add = append(add, pixelStop{h: from, inks: pixelOvercastInks})
		}
		end := e - 1
		if s > end {
			end = s
		}
		for h := s; h <= end; h++ {
			if h == s || h == end || kind(h).tone != kind(h-1).tone {
				add = append(add, pixelStop{h: float64(h), inks: kind(h)})
			}
		}
		endSet := pixelDryingInks
		if kind(end).tone == pixelSnowyInks.tone {
			endSet = pixelOvercastInks
		}
		if byDay(to) {
			add = append(add, pixelStop{h: to, inks: endSet})
		}
		cover(from-0.3, to+0.3, add)
	})
	for i := 1; i < len(stops); i++ {
		for j := i; j > 0 && stops[j].h < stops[j-1].h; j-- {
			stops[j], stops[j-1] = stops[j-1], stops[j]
		}
	}
	result := make([]pixelStop, 0, len(stops))
	for i, s := range stops {
		if i == 0 || s.h-stops[i-1].h > 0.05 {
			result = append(result, s)
		}
	}
	return result
}

type pixelPalette struct {
	a    []pixelRGB
	b    []pixelRGB
	wave float64
	mix  []pixelRGB
	tone [11]float64
}

func pixelPaletteAt(d *pixelDay, h float64) pixelPalette {
	stops := d.stops
	i := 0
	for i < len(stops)-2 && h > stops[i+1].h {
		i++
	}
	a := stops[i]
	b := stops[i+1]
	k := (h - a.h) / (b.h - a.h)
	t := pxSmooth(0, 1, k)
	mix := make([]pixelRGB, len(a.inks.lab))
	for n, l := range a.inks.lab {
		mix[n] = pxLabToRgb(pxMixLab(l, b.inks.lab[n], t))
	}
	var tone [11]float64
	for n := range tone {
		tone[n] = pxLerp(a.inks.tone[n], b.inks.tone[n], t)
	}
	return pixelPalette{
		a:    a.inks.rgb,
		b:    b.inks.rgb,
		wave: pxSmooth(0.16, 0.84, k),
		mix:  mix,
		tone: tone,
	}
}

type pixelBody struct {
	X  float64
	Y  float64
	Up bool
}

var pixelFairCurve = pxKeyed([]float64{0, 0, 6, 0.2, 8, 0.4, 10, 0.85, 12, 1, 14, 1, 17, 0.9, 19.5, 0.75, 21, 0.12, 24, 0})

func pixelNightAt(hour float64) float64 {
	return 1 - pxSmooth(4.6, 6.4, hour)*(1-pxSmooth(19.4, 21, hour))
}

func pixelLampAt(hour, gloom float64) float64 {
	return pxClamp01(1 - pxSmooth(5.8, 6.6, hour) + pxSmooth(0.05, 0.9, gloom) + pxSmooth(18.4, 19.2, hour))
}

func pixelSunAt(hour float64) pixelBody {
	t := (hour - 6) / 14
	return pixelBody{
		X:  pxLerp(8, 90, t) + 10*math.Sin(math.Pi*pxClamp(t, 0, 1)),
		Y:  62 - 43*math.Sin(math.Pi*pxClamp(t, -0.2, 1.2)),
		Up: t > -0.1 && t < 1.1,
	}
}

func pixelMoonAt(hour float64) pixelBody {
	hh := hour
	if hh < 12 {
		hh += 24
	}
	t := (hh - 18.6) / 11.4
	return pixelBody{
		X:  pxLerp(14, 88, t),
		Y:  64 - 40*math.Sin(math.Pi*pxClamp(t, -0.2, 1.2)),
		Up: t > -0.05 && t < 1.05,
	}
}

func pixelLightAt(hour float64) pixelBody {
	if hour > 5 && hour < 20.6 {
		return pixelSunAt(hour)
	}
	return pixelMoonAt(hour)
}

func pixelFromWeatherCode(code int) (pixelCondition, float64) {
	switch {
	case code >= 95:
		if code == 95 {
			return pixelStorm, 0.8
		}
		return pixelStorm, 1
	case code >= 85:
		if code == 85 {
			return pixelSnow, 0.5
		}
		return pixelSnow, 1
	case code >= 80:
		if code == 80 {
			return pixelRain, 0.5
		}
		if code == 81 {
			return pixelRain, 0.75
		}
		return pixelRain, 1
	case code >= 71:
		if code == 73 {
			return pixelSnow, 0.7
		}
		if code == 75 {
			return pixelSnow, 1
		}
		return pixelSnow, 0.4
	case code >= 61:
		if code == 65 || code == 67 {
			return pixelRain, 1
		}
		if code == 63 {
			return pixelRain, 0.7
		}
		return pixelRain, 0.4
	case code >= 51:
		if code == 55 || code == 57 {
			return pixelRain, 0.4
		}
		if code == 53 {
			return pixelRain, 0.3
		}
		return pixelRain, 0.2
	case code >= 45:
		return pixelFog, 1
	case code == 3:
		return pixelCloudy, 1
	case code == 2:
		return pixelPartlyCloud, 1
	default:
		return pixelClear, 1
	}
}
