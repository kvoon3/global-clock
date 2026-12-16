package main

import (
	_ "embed"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const (
	liveWallpaperPrefix = "live:"
	dayCycleSpec        = "set:daycycle"
	dayCycleSetID       = "daycycle"
)

type liveWallpaperPreset struct {
	ID      string
	NameKey string
}

var liveWallpaperPresets = []liveWallpaperPreset{
	{ID: "aurora", NameKey: "wallpaper_live_aurora"},
	{ID: "stars", NameKey: "wallpaper_live_stars"},
	{ID: "water", NameKey: "wallpaper_live_water"},
}

func lookupLiveWallpaper(id string) (liveWallpaperPreset, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, preset := range liveWallpaperPresets {
		if preset.ID == id {
			return preset, true
		}
	}
	return liveWallpaperPreset{}, false
}

func isLiveWallpaperSpec(spec string) bool {
	_, ok := lookupLiveWallpaper(strings.TrimPrefix(spec, liveWallpaperPrefix))
	return strings.HasPrefix(spec, liveWallpaperPrefix) && ok
}

func isDayCycleSpec(spec string) bool {
	return spec == dayCycleSpec
}

func isDynamicWallpaperSpec(spec string) bool {
	return isLiveWallpaperSpec(spec) || isDayCycleSpec(spec)
}

func normalizeLiveWallpaperSpec(spec string) string {
	if id, ok := strings.CutPrefix(spec, liveWallpaperPrefix); ok {
		if preset, found := lookupLiveWallpaper(id); found {
			return liveWallpaperPrefix + preset.ID
		}
		return ""
	}
	if id, ok := strings.CutPrefix(spec, "set:"); ok {
		if strings.ToLower(strings.TrimSpace(id)) == dayCycleSetID {
			return dayCycleSpec
		}
		return ""
	}
	return ""
}

func dayCycleHour(t time.Time) float32 {
	return float32(t.Hour()) + float32(t.Minute())/60 + float32(t.Second())/3600 + float32(t.Nanosecond())/3.6e12
}

func liveWallpaperElapsed(rawNow time.Time, epoch *time.Time) float32 {
	if epoch.IsZero() {
		*epoch = rawNow
	}
	d := rawNow.Sub(*epoch).Seconds()
	if d < 0 {
		d = 0
	}
	return float32(d)
}

func drawDynamicWallpaper(p *ui.Painter, r ui.Rect, spec string, hour, elapsed float32, radius float32) bool {
	if isDayCycleSpec(spec) {
		dayCycleShader.Draw(p, r, shader.Options{
			Uniforms: map[string]any{"Time": elapsed, "Hour": hour},
			Radius:   radius,
		})
		return true
	}
	if id, ok := strings.CutPrefix(spec, liveWallpaperPrefix); ok {
		switch id {
		case "aurora":
			auroraShader.Draw(p, r, shader.Options{Uniforms: map[string]any{"Time": elapsed}, Radius: radius})
			return true
		case "stars":
			starsShader.Draw(p, r, shader.Options{Uniforms: map[string]any{"Time": elapsed}, Radius: radius})
			return true
		case "water":
			waterShader.Draw(p, r, shader.Options{Uniforms: map[string]any{"Time": elapsed}, Radius: radius})
			return true
		}
	}
	return false
}

//go:embed resources/live/aurora.png
var auroraPosterPNG []byte

//go:embed resources/live/stars.png
var starsPosterPNG []byte

//go:embed resources/live/water.png
var waterPosterPNG []byte

//go:embed resources/live/daycycle-night.png
var dayCycleNightPosterPNG []byte

//go:embed resources/live/daycycle-dawn.png
var dayCycleDawnPosterPNG []byte

//go:embed resources/live/daycycle-day.png
var dayCycleDayPosterPNG []byte

//go:embed resources/live/daycycle-dusk.png
var dayCycleDuskPosterPNG []byte

var (
	auroraPosterBitmap, _  = ui.DecodeBitmap(auroraPosterPNG)
	starsPosterBitmap, _   = ui.DecodeBitmap(starsPosterPNG)
	waterPosterBitmap, _   = ui.DecodeBitmap(waterPosterPNG)
	dayCycleNightBitmap, _ = ui.DecodeBitmap(dayCycleNightPosterPNG)
	dayCycleDawnBitmap, _  = ui.DecodeBitmap(dayCycleDawnPosterPNG)
	dayCycleDayBitmap, _   = ui.DecodeBitmap(dayCycleDayPosterPNG)
	dayCycleDuskBitmap, _  = ui.DecodeBitmap(dayCycleDuskPosterPNG)
)

func liveWallpaperPoster(id string) *ui.Bitmap {
	switch id {
	case "aurora":
		return auroraPosterBitmap
	case "stars":
		return starsPosterBitmap
	case "water":
		return waterPosterBitmap
	}
	return nil
}

func dayCyclePoster(hour float32) *ui.Bitmap {
	switch {
	case hour < 3 || hour >= 21:
		return dayCycleNightBitmap
	case hour < 9:
		return dayCycleDawnBitmap
	case hour < 15:
		return dayCycleDayBitmap
	default:
		return dayCycleDuskBitmap
	}
}

var auroraShader = shader.MustCompile(auroraShaderSrc)

var starsShader = shader.MustCompile(starsShaderSrc)

var waterShader = shader.MustCompile(waterShaderSrc)

var dayCycleShader = shader.MustCompile(dayCycleShaderSrc)

const shaderLib = `
const tau = 6.2831853

func pcg(v uint) uint {
	s := v*747796405 + 2891336453
	w := ((s >> ((s >> 28) + 4)) ^ s) * 277803737
	return (w >> 22) ^ w
}

func hash12(p vec2) float {
	return float(pcg(uint(int(p.x)) ^ pcg(uint(int(p.y))))) * (1.0 / 4294967296.0)
}

func noise2(p vec2) float {
	i := floor(p)
	f := p - i
	f = f * f * (3.0 - 2.0 * f)
	return mix(
		mix(hash12(i), hash12(i + vec2(1.0, 0.0)), f.x),
		mix(hash12(i + vec2(0.0, 1.0)), hash12(i + vec2(1.0, 1.0)), f.x),
		f.y)
}

func fbm3(p vec2) float {
	s := 0.0
	a := 0.5
	for i := 0; i < 3; i++ {
		s += a * noise2(p)
		p = mat2(0.8, -0.6, 0.6, 0.8) * p * 2.04 + vec2(11.7, 5.3)
		a *= 0.5
	}
	return s
}

func fbm(p vec2) float {
	s := 0.0
	a := 0.5
	for i := 0; i < 4; i++ {
		s += a * noise2(p)
		p = mat2(0.8, -0.6, 0.6, 0.8) * p * 2.04 + vec2(11.7, 5.3)
		a *= 0.5
	}
	return s
}

func tone(x vec3) vec3 {
	return clamp((x*(2.51*x+0.03))/(x*(2.43*x+0.59)+0.14), 0.0, 1.0)
}

func stars(q vec2, scale float, t float, density float) vec3 {
	g := q * scale
	cell := floor(g)
	f := fract(g) - 0.5
	h := hash12(cell)
	m := hash12(cell + vec2(57.0, 23.0))
	off := (vec2(hash12(cell + vec2(3.0, 11.0)), hash12(cell + vec2(13.0, 5.0))) - 0.5) * 0.7
	d := length(f - off)
	size := mix(0.05, 0.18, m*m)
	bright := 0.20 + 1.8*m*m*m*m
	tw := 0.35 + 0.65*sin(t*(0.5 + 3.0*m) + h*61.0)
	temp := hash12(cell + vec2(91.0, 3.0))
	tint := mix(vec3(1.0, 0.74, 0.52), vec3(0.62, 0.76, 1.0), temp)
	tint = mix(tint, vec3(1.0, 0.94, 0.88), 0.35)
	amp := step(1.0 - density, h) * (bright*tw*(1.0 - smoothstep(0.0, size, d)) + step(0.90, m)*(1.0 - smoothstep(0.0, 0.09, d))*0.45)
	return tint * amp
}
`

const auroraShaderSrc = `package main

var Time float
` + shaderLib + `
func curtain(x float, y float, t float, seed float) vec4 {
	wx := x + 0.30*noise2(vec2(x*1.3 + seed*13.0, y*1.0 - t*0.5))
	edge := 0.22 + 0.17*noise2(vec2(wx*1.4 - t*0.40 + seed*9.0, seed*3.1)) - 0.10*sin(x*0.5 + seed*2.0)
	h := y - edge
	if h < 0.0 {
		return vec4(0)
	}
	rc := fbm3(vec2(wx*4.0 + seed*5.0, y*0.22 - t*0.50))
	rc = smoothstep(0.30, 0.72, rc)
	env := exp(-h*2.2) * (1.0 - smoothstep(0.35, 0.90, h))
	rim := exp(-h*14.0) * 0.85
	i := env*(0.08 + 1.30*rc) + rim
	colo := mix(vec3(0.08, 1.00, 0.40), vec3(0.14, 0.80, 0.72), clamp(edge*1.5, 0.0, 1.0)*0.35)
	colo = mix(colo, vec3(0.55, 0.20, 0.95), clamp(h*2.2, 0.0, 1.0))
	if seed > 2.0 && seed < 6.0 {
		colo = mix(colo, vec3(0.38, 0.28, 0.98), 0.55)
	}
	if seed > 5.0 {
		colo = mix(colo, vec3(0.98, 0.40, 0.60), clamp(h*2.4, 0.0, 1.0)*0.7)
	}
	return vec4(colo, clamp(i, 0.0, 1.0))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	hor := 0.66
	q := vec2((uv.x - 0.5) * asp, hor - uv.y)
	t := Time * 0.32
	breath := 0.72 + 0.28*sin(t*0.42)
	col := vec3(0)
	sum := 0.0
	if q.y >= 0.0 {
		hk := clamp(q.y/hor, 0.0, 1.0)
		col = mix(vec3(0.012, 0.034, 0.052), vec3(0.006, 0.010, 0.028), pow(hk, 0.8))
		col += stars(vec2(q.x, q.y + 3.0), 12.0, Time, 0.30) * smoothstep(0.03, 0.14, q.y) * 1.1
		c1 := curtain(q.x, q.y - 0.02, t, 0.0)
		c2 := curtain(q.x*1.3 + 0.8, q.y*1.4 - 0.37, t*1.18, 3.7)
		c3 := curtain(q.x*0.78 - 0.5, q.y*1.8 - 0.75, t*0.85, 7.3)
		sum = c1.a + c2.a + c3.a
		col += c1.rgb*c1.a*0.90 + c2.rgb*c2.a*0.55 + c3.rgb*c3.a*0.32
		col += vec3(0.05, 0.40, 0.30) * sum*sum * 0.06 * breath
		col += vec3(0.02, 0.130, 0.105) * exp(-max(q.y, 0.0)*7.0) * breath * (0.45 + 0.55*sum)
		mr := 0.10 + 0.15*noise2(vec2(q.x*2.0 + 5.0, 1.7))
		if q.y < mr {
			snowf := smoothstep(mr*0.58, mr*0.92, q.y)
			mcol := mix(vec3(0.008, 0.014, 0.024), vec3(0.20, 0.30, 0.40), snowf*0.6)
			mcol += vec3(0.07, 0.42, 0.32) * sum * 0.45 * snowf
			col = mcol
		}
	} else {
		wy := -q.y
		wob := 0.05*noise2(vec2(q.x*4.5 + t*1.7, wy*6.0))
		r1 := curtain(q.x + wob, wy*1.15 - 0.02, t, 0.0)
		fall := exp(-wy*1.6)
		col = vec3(0.003, 0.010, 0.014) + r1.rgb*r1.a*0.42*fall
		col += vec3(0.016, 0.085, 0.070) * exp(-wy*5.0) * breath
		stk := noise2(vec2(q.x*7.0, wy*4.5 - t*1.3)) * 7.0
		streak := pow(0.5 + 0.5*sin(wy*70.0 - wob*90.0 + stk), 5.0)
		col += vec3(0.02, 0.10, 0.08) * streak * (0.25 + 0.55*r1.a) * fall * 0.25
	}
	vq := vec2((uv.x - 0.5)*asp, uv.y - 0.5)
	col *= 1.0 - 0.30*dot(vq, vq)
	return vec4(tone(col*1.06), 1.0)
}
`

const starsShaderSrc = `package main

var Time float
` + shaderLib + `
func meteor(q vec2, t float) vec3 {
	ph := fract(t * (1.0 / 9.0))
	if ph > 0.14 {
		return vec3(0)
	}
	pr := ph / 0.14
	dirn := normalize(vec2(0.86, -0.5))
	head := vec2(0.55, 0.42) + dirn*(pr*0.9)
	rel := q - head
	along := dot(rel, dirn)
	perp := abs(dot(rel, vec2(-dirn.y, dirn.x)))
	trail := (1.0 - smoothstep(-0.30, 0.0, along)) * smoothstep(-0.36, -0.06, along)
	tail := trail * (1.0 - smoothstep(0.0, 0.016, perp))
	fade := sin(pr*3.14159)
	return vec3(0.9, 0.95, 1.0) * (tail*0.7 + (1.0 - smoothstep(0.0, 0.022, length(rel)))*1.2) * fade
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	q := vec2((uv.x - 0.5)*asp, uv.y - 0.5)
	t := Time
	bd := dot(q, normalize(vec2(0.62, 0.78)))
	ab := dot(q, vec2(-0.78, 0.62))
	warp := fbm3(q*1.2 + vec2(t*0.030, -t*0.020))
	neb := fbm3(q*1.9 + warp*1.7 + vec2(t*0.020, t*0.028))
	clump := fbm3(vec2(ab*2.4 - t*0.020, bd*6.0))
	band := exp(-bd*bd*5.5) * (0.30 + 1.2*clump*clump) * (1.0 + 0.18*sin(t*0.7 + ab*2.5))
	col := mix(vec3(0.006, 0.010, 0.024), vec3(0.016, 0.024, 0.052), smoothstep(-0.6, 0.6, q.y))
	col += vec3(0.11, 0.06, 0.22) * band * (0.25 + 0.9*neb) * 0.90
	col += vec3(0.04, 0.10, 0.16) * band * smoothstep(0.55, 0.85, neb) * 0.9
	col += vec3(0.03, 0.15, 0.17) * band * smoothstep(0.52, 0.80, fbm3(q*2.6 + vec2(7.0 + t*0.024, 3.0))) * 0.7
	col += vec3(0.32, 0.24, 0.20) * exp(-bd*bd*16.0) * (0.3 + 0.7*neb) * 0.5
	col += vec3(0.28, 0.10, 0.20) * band * pow(smoothstep(0.62, 0.95, warp), 2.0) * 0.5
	dust := fbm3(q*3.4 + warp*1.2 - vec2(t*0.020, 0.0))
	col *= 1.0 - 0.72*exp(-bd*bd*4.0)*smoothstep(0.42, 0.70, dust)
	col += vec3(0.02, 0.03, 0.05) * smoothstep(0.45, 0.85, neb) * 0.4
	dr := t * 0.028
	col += stars(q + vec2(dr, -dr*0.6) + vec2(2.0, 5.0), 11.0, t, 0.30) * 1.15
	col += stars(q + vec2(-dr*1.6, dr*0.9) + vec2(9.0, 1.0), 21.0, t, 0.26) * 0.75
	col += stars(q + vec2(dr*2.6, -dr*1.8) + vec2(4.0, 8.0), 38.0, t, 0.20) * 0.45
	col += meteor(q, t)
	col *= 1.0 - 0.26*dot(q, q)
	return vec4(tone(col*1.30), 1.0)
}
`

const waterShaderSrc = `package main

var Time float
` + shaderLib + `
func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	t := Time * 0.55
	hor := 0.15
	mx := 0.66
	qx := (uv.x - 0.5) * asp
	if uv.y < hor {
		dy := uv.y / hor
		col := mix(vec3(0.010, 0.026, 0.048), vec3(0.10, 0.16, 0.24), dy*dy)
		mp := vec2((mx - 0.5)*asp, hor - 0.09)
		md := length(vec2(qx, uv.y) - mp)
		col += vec3(0.28, 0.36, 0.50) * pow(clamp(1.0 - md/0.40, 0.0, 1.0), 3.0) * 0.90
		col = mix(col, vec3(0.93, 0.95, 1.0), smoothstep(0.055, 0.042, md))
		col += vec3(0.06, 0.10, 0.14) * dy*dy*dy * 0.8
		vq := vec2(qx, uv.y - 0.5)
		col *= 1.0 - 0.25*dot(vq, vq)
		return vec4(tone(col*1.25), 1.0)
	}
	dw := (uv.y - hor) / (1.0 - hor)
	zc := mix(11.0, 1.0, pow(dw, 0.6))
	wp := vec2(qx*zc*0.6, zc*0.85 - t*1.6)
	p1 := wp.x*2.4 + wp.y*3.2 + t*1.1
	p2 := wp.x*4.3 - wp.y*2.1 + t*1.5 + 1.7
	p3 := wp.x*1.3 + wp.y*5.6 - t*0.8 + 4.0
	hgt := 0.26*sin(p1) + 0.18*sin(p2) + 0.14*sin(p3)
	c1 := cos(p1)
	c2 := cos(p2)
	c3 := cos(p3)
	gx := 0.26*2.4*c1 + 0.18*4.3*c2 + 0.14*1.3*c3
	gy := 0.26*3.2*c1 - 0.18*2.1*c2 + 0.14*5.6*c3
	rip := fbm3(wp*1.6 + vec2(t*0.5, -t*0.7))
	hgt += 0.45*rip
	n := normalize(vec3(-gx*0.55 - 0.35*rip, 1.0, -gy*0.55))
	L := normalize(vec3((mx - 0.5)*asp*0.30, -1.3, 0.75))
	dl := clamp(dot(n, L), 0.0, 1.0)
	gxp := (uv.x - mx) / (0.02 + 0.15*dw*dw + 0.015)
	env := exp(-gxp*gxp)
	spark := pow(noise2(vec2(wp.x*9.0, wp.y*9.0 - t*3.0)), 3.0) * 1.4
	k1 := sin(wp.x*4.6 + wp.y*3.8 + t*1.2 + rip*6.0)
	k2 := sin(wp.x*3.1 - wp.y*5.2 - t*0.9 + rip*5.0)
	cau := pow(0.5 + 0.5*k1*k2, 4.0)
	col := mix(vec3(0.006, 0.030, 0.050), vec3(0.020, 0.095, 0.115), dw)
	haze := exp(-dw*6.5)
	col += vec3(0.05, 0.10, 0.14) * haze * 0.6
	col += vec3(0.07, 0.30, 0.32) * cau * (0.30 + 0.55*dw)
	foam := smoothstep(0.52, 0.86, hgt) * smoothstep(0.42, 0.72, rip) * smoothstep(0.15, 0.55, dw)
	col += vec3(0.30, 0.44, 0.48) * foam * 0.5
	glint := env * (0.10 + 1.6*pow(dl, 90.0) + 0.9*spark) * (0.45 + 0.55*rip)
	col += vec3(0.85, 0.90, 1.0) * glint * exp(-dw*0.5) * 0.85
	col += vec3(0.10, 0.16, 0.22) * pow(dl, 6.0) * haze
	vq := vec2(qx, uv.y - 0.5)
	col *= 1.0 - 0.28*dot(vq, vq)
	return vec4(tone(col*1.35), 1.0)
}
`

const dayCycleShaderSrc = `package main

var Time float
var Hour float
` + shaderLib + `
func skyGrad(v float, elev float, day float, twi float, dm float) vec3 {
	top := mix(vec3(0.012, 0.020, 0.052), vec3(0.170, 0.400, 0.720), day)
	bot := mix(vec3(0.048, 0.068, 0.125), vec3(0.580, 0.730, 0.870), day)
	wbot := mix(vec3(0.560, 0.260, 0.190), vec3(0.720, 0.420, 0.250), dm)
	wtop := mix(vec3(0.150, 0.110, 0.260), vec3(0.210, 0.160, 0.340), dm)
	bot = mix(bot, wbot, twi*0.9)
	top = mix(top, wtop, twi*0.55)
	return mix(top, bot, pow(clamp(v, 0.0, 1.0), 1.5))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	qx := (uv.x - 0.5) * asp
	t := Time * 0.05
	ang := (Hour - 6.0) / 24.0 * tau
	elev := sin(ang)
	day := smoothstep(-0.16, 0.28, elev)
	twi := 1.0 - smoothstep(0.0, 0.50, abs(elev))
	dm := smoothstep(-0.4, 0.4, cos(ang))
	sunX := 0.5 - 0.42*cos(ang)
	sunY := 0.55 - 0.46*max(elev, 0.0)
	moonX := 0.5 + 0.42*cos(ang)
	moonY := 0.50 - 0.40*max(-elev, 0.0)
	lakeY := 0.68
	warm := mix(vec3(1.0, 0.42, 0.18), vec3(1.0, 0.86, 0.62), smoothstep(0.0, 0.5, elev))
	vis := smoothstep(-0.12, 0.02, elev)
	ml := 1.0 - day
	col := skyGrad(uv.y, elev, day, twi, dm)
	sg := (1.0 - day) * (1.0 - smoothstep(0.46, 0.56, uv.y))
	col += stars(vec2(qx*1.1 + 3.0, uv.y*1.1), 13.0, Time, 0.30) * sg * 0.9
	sp := vec2((sunX - 0.5)*asp, sunY)
	sd := length(vec2(qx, uv.y) - sp)
	gl := clamp(1.0 - sd/0.50, 0.0, 1.0)
	col += warm * gl*gl*gl * vis * (0.30 + 0.65*twi)
	hz := (uv.y - 0.60) * 7.0
	hx := (uv.x - sunX) * 1.7
	col += warm * exp(-hz*hz - hx*hx) * twi * 0.55
	core := clamp(1.0 - sd/0.12, 0.0, 1.0)
	col += vec3(1.0, 0.90, 0.72) * core*core * vis
	col = mix(col, vec3(1.0, 0.97, 0.90), smoothstep(0.048, 0.036, sd)*vis)
	mp := vec2((moonX - 0.5)*asp, moonY)
	md := length(vec2(qx, uv.y) - mp)
	col += vec3(0.22, 0.30, 0.48) * pow(clamp(1.0 - md/0.32, 0.0, 1.0), 3.0) * ml * 0.5
	full := smoothstep(0.052, 0.040, md)
	bite := smoothstep(0.048, 0.034, length(vec2(qx, uv.y) - mp - vec2(0.020, 0.010)))
	moon := clamp(full - bite*0.85, 0.0, 1.0) * ml
	col = mix(col, vec3(0.90, 0.93, 1.0), moon)
	cp := vec2(uv.x*asp*1.3 + t*1.1, uv.y*4.2)
	cw := fbm3(cp*2.2 + vec2(t*0.7, 0.0))
	dens := fbm3(cp + 0.55*vec2(cw, cw*0.7))
	ca := smoothstep(0.52, 0.80, dens) * (1.0 - smoothstep(0.42, 0.55, uv.y)) * smoothstep(0.06, 0.16, uv.y)
	sx2 := (uv.x - sunX) * 2.0
	colo := mix(vec3(0.10, 0.12, 0.19), vec3(0.98, 0.99, 1.0), day)
	colo = mix(colo, vec3(0.60, 0.66, 0.78), day*smoothstep(0.62, 0.88, dens)*0.4)
	colo = mix(colo, warm*(0.85 + 0.3*smoothstep(0.6, 0.9, dens)), twi*exp(-sx2*sx2)*0.85)
	col = mix(col, colo, ca*(0.5 + 0.4*day + 0.25*twi))
	r1 := 0.545 + 0.055*noise2(vec2(qx*2.6 + 3.1, 7.1)) + 0.022*noise2(vec2(qx*5.5, 2.2))
	r2 := 0.600 + 0.040*noise2(vec2(qx*3.4 + 8.7, 5.5)) + 0.016*noise2(vec2(qx*7.5, 9.9))
	hzc := skyGrad(0.70, elev, day, twi, dm)
	m1 := smoothstep(r1, r1 + 0.006, uv.y)
	col = mix(col, mix(vec3(0.070, 0.090, 0.120), hzc, 0.48), m1)
	sc := smoothstep(r1-0.024, r1-0.002, uv.y) * smoothstep(0.560, 0.575, r1)
	snowCol := mix(vec3(0.16, 0.18, 0.24), vec3(0.92, 0.95, 1.00), day)
	col = mix(col, mix(snowCol, hzc, 0.30), sc*m1)
	m2 := smoothstep(r2, r2 + 0.005, uv.y)
	col = mix(col, mix(vec3(0.035, 0.048, 0.065), hzc, 0.22), m2)
	if uv.y > lakeY {
		dwl := (uv.y - lakeY) / (1.0 - lakeY)
		wob := 0.014*noise2(vec2(qx*8.0 + t*16.0, dwl*13.0)) + 0.007*noise2(vec2(qx*17.0 - t*28.0, dwl*22.0))
		rv := 2.0*lakeY - uv.y + wob
		rcol := skyGrad(rv, elev, day, twi, dm)
		base := mix(vec3(0.008, 0.014, 0.026), vec3(0.075, 0.190, 0.240), day)
		base = mix(base, vec3(0.060, 0.090, 0.120), twi*0.5)
		refl := mix(base, rcol, exp(-dwl*1.7)*0.85)
		gsx := (uv.x - sunX) / (0.02 + 0.11*dwl*dwl)
		gmx := (uv.x - moonX) / (0.016 + 0.09*dwl*dwl)
		spk := pow(noise2(vec2(qx*60.0, dwl*90.0 - Time*4.0)), 3.0)
		rp := 0.5 + 0.5*sin(dwl*110.0 + wob*160.0 + noise2(vec2(qx*9.0, dwl*26.0 - Time*2.0))*8.0)
		sunGlit := exp(-gsx*gsx) * vis * (0.22 + 1.3*spk)
		moonGlit := exp(-gmx*gmx) * ml * (0.16 + 1.0*spk)
		refl += warm * sunGlit * rp * exp(-dwl*0.6)
		refl += vec3(0.75, 0.82, 1.0) * moonGlit * rp * exp(-dwl*0.6)
		refl += vec3(0.90, 0.93, 1.0) * moon * rp * 0.30
		col = refl
	}
	tl := 0.945 + 0.016*noise2(vec2(qx*6.5, 4.4))
	spk2 := pow(0.5 + 0.5*sin(qx*60.0 + 2.5*noise2(vec2(qx*5.0, 3.0))), 3.0)
	tl -= 0.024*spk2
	tcol := mix(vec3(0.004, 0.008, 0.006), vec3(0.022, 0.048, 0.030), day*0.8 + twi*0.1)
	col = mix(col, tcol, smoothstep(tl, tl + 0.005, uv.y))
	vq := vec2(qx, uv.y - 0.5)
	col *= 1.0 - 0.22*dot(vq, vq)
	return vec4(tone(col*1.15), 1.0)
}
`
