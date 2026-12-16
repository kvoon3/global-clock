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

func fbm2(p vec2) float {
	s := 0.5 * noise2(p)
	p = mat2(0.8, -0.6, 0.6, 0.8) * p * 2.04 + vec2(11.7, 5.3)
	return (s + 0.25*noise2(p)) * (0.875 / 0.75)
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
	off := (vec2(hash12(cell + vec2(3.0, 11.0)), hash12(cell + vec2(13.0, 5.0))) - 0.5) * 0.52
	d := length(f - off)
	size := mix(0.05, 0.16, m*m)
	bright := 0.20 + 1.8*m*m*m*m
	tw := 0.25 + 0.75*(0.5 + 0.5*sin(t*(0.5 + 3.0*m) + h*61.0))
	temp := fract(h*7.31 + m*5.17)
	tint := mix(vec3(1.0, 0.74, 0.52), vec3(0.62, 0.76, 1.0), temp)
	tint = mix(tint, vec3(1.0, 0.94, 0.88), 0.35)
	amp := step(1.0 - density, h) * (bright*tw*(1.0 - smoothstep(0.0, size, d)) + step(0.90, m)*(1.0 - smoothstep(0.0, 0.08, d))*0.45)
	return tint * amp
}
`

const auroraShaderSrc = `package main

var Time float
` + shaderLib + `
func auroraCurtain(x float, y float, t float, seed float, base float, thick float, gain float, hue float, sc float) vec3 {
	xx := x*sc + seed*3.7
	drift := t*(0.34 + 0.14*hue)
	edge := base + 0.118*noise2(vec2(xx*1.85 + drift*0.45, seed*2.3 + t*0.04))
	edge += 0.05*sin(xx*2.9 + seed*1.7 + t*0.24) + 0.022*sin(xx*6.3 - drift*0.7 + seed*4.0)
	lean := x*0.35 + y*0.55
	wv := 0.5 + 0.5*sin(xx*2.6 + y*2.4 - drift*1.1 + seed*2.0)
	rayA := noise2(vec2(xx*8.2 + lean*4.0 + wv*1.1 - drift*0.8, seed*1.3 + y*0.50 - drift*1.1))
	rayB := noise2(vec2(xx*19.5 + lean*7.0 + wv*1.8 + 3.0 - drift*1.1, seed*2.1 + y*0.34 - drift*1.9))
	broad := 0.72 + 0.28*sin(xx*2.3 + y*2.6 - drift*0.9 + seed*1.3)
	rays := (0.02 + 1.25*pow(rayA, 2.3) + 0.60*pow(rayB, 2.6)*rayA)*broad
	rib0 := 0.60 + 0.28*sin(xx*1.35 + drift*0.3 + seed*2.0) + 0.16*sin(xx*2.9 - drift*0.22 + seed*4.7)
	rib := smoothstep(0.30, 0.78, rib0)
	rib = 0.06 + 0.94*rib
	h := y - edge
	under := smoothstep(-0.10, 0.018, h)
	up := max(h, 0.0)
	prof := under*exp(-up/thick)
	rim := under*exp(-up*26.0)
	hi := smoothstep(0.0, 0.10, h)
	hi2 := smoothstep(0.06, 0.22, h)
	hi3 := smoothstep(0.15, 0.40, h)
	cc := mix(vec3(0.12, 1.00, 0.38), vec3(0.05, 0.74, 0.68), hi)
	cc = mix(cc, vec3(0.16, 0.34, 0.95), hi2*0.82)
	cc = mix(cc, mix(vec3(0.55, 0.22, 0.98), vec3(0.98, 0.30, 0.72), hue), hi3*(0.55 + 0.45*hue))
	shim := 0.86 + 0.14*sin(t*1.6 + xx*2.4 + y*4.5)
	inten := (prof*(0.25 + 0.95*rays) + rim*(0.42 + 0.85*rays)*0.95)*rib*gain*shim
	return cc*inten
}

func auroraSky(x float, y float, t float) vec3 {
	col := auroraCurtain(x, y, t, 5.6, 0.20, 0.50, 0.50, 0.00, 0.88)
	col += auroraCurtain(x, y, t, 1.2, 0.10, 0.30, 1.00, 0.10, 1.00)
	col += auroraCurtain(x, y, t, 3.9, 0.015, 0.17, 0.62, 0.35, 1.25)
	return col
}

func auroraRefl(x float, y float, t float) vec3 {
	col := auroraCurtain(x, y, t, 1.2, 0.10, 0.30, 1.05, 0.10, 1.00)
	col += auroraCurtain(x, y, t, 3.9, 0.015, 0.17, 0.72, 0.35, 1.25)
	return col*0.75
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	hor := 0.70
	q := vec2((uv.x - 0.5)*asp, hor - uv.y)
	t := Time*0.32
	breath := 0.78 + 0.22*sin(t*0.45)
	col := vec3(0)
	if q.y >= 0.0 {
		hk := clamp(q.y/hor, 0.0, 1.0)
		col = mix(vec3(0.014, 0.042, 0.062), vec3(0.004, 0.008, 0.022), pow(hk, 0.75))
		col += stars(vec2(q.x, q.y + 3.0), 12.0, Time, 0.30)*smoothstep(0.03, 0.14, q.y)*1.15
		col += stars(vec2(q.x*1.7 + 1.0, q.y*1.7 + 3.0), 22.0, Time, 0.32)*smoothstep(0.03, 0.14, q.y)*0.55
		au := auroraSky(q.x, q.y, t)
		alc := dot(au, vec3(0.35, 0.55, 0.25))
		col += au
		col += vec3(0.04, 0.34, 0.26)*alc*0.35*breath
		col += vec3(0.020, 0.115, 0.095)*exp(-q.y*6.5)*breath*(0.5 + 0.6*alc)
		rg := 0.024 + 0.040*noise2(vec2(q.x*1.5 + 4.0, 2.0)) + 0.014*noise2(vec2(q.x*4.2, 7.0)) + 0.006*sin(q.x*3.1 + 1.0)
		if q.y < rg + 0.004 {
			st := clamp(q.y/rg, 0.0, 1.0)
			stick := noise2(vec2(q.x*9.0, q.y*80.0))
			snow := mix(vec3(0.022, 0.044, 0.066), vec3(0.095, 0.165, 0.195), st*st)
			snow *= 0.82 + 0.36*stick
			snow += au*(0.45 + 0.55*st) + vec3(0.05, 0.22, 0.19)*st*(0.6 + 0.4*breath)
			crest := exp(-abs(q.y - rg)*190.0)
			snow += vec3(0.25, 0.55, 0.48)*crest*0.45
			rm := smoothstep(rg + 0.003, rg - 0.005, q.y)
			col = mix(col, snow, rm)
		}
	} else {
		wy := -q.y
		wob := 0.030*sin(q.x*6.0 + wy*43.0 - t*1.3) + 0.015*sin(q.x*11.0 - wy*71.0 + t*1.9)
		ry := wy*1.02 + 0.012*sin(q.x*7.0 + t*0.6)
		rf := auroraRefl(q.x + wob, ry, t)
		stk := noise2(vec2(q.x*5.5 + t*0.4, wy*58.0 - t*1.5))
		stk2 := noise2(vec2(q.x*12.0 - t*0.3, wy*100.0 - t*2.4))
		depth := smoothstep(0.0, 0.30, wy)
		wcol := mix(vec3(0.014, 0.044, 0.060), vec3(0.003, 0.012, 0.022), depth)
		wcol += vec3(0.016, 0.085, 0.072)*exp(-wy*8.0)*breath
		wcol += rf*(0.36 + 0.72*stk)*exp(-wy*1.3)
		wcol += vec3(0.035, 0.20, 0.15)*pow(stk2, 3.0)*exp(-wy*2.4)*0.30
		wcol += vec3(0.24, 0.52, 0.46)*exp(-wy*90.0)*0.20
		col = wcol
	}
	vq := vec2((uv.x - 0.5)*asp, uv.y - 0.5)
	col *= 1.0 - 0.25*dot(vq, vq)
	return vec4(tone(col*1.22), 1.0)
}
`

const starsShaderSrc = `package main

var Time float
` + shaderLib + `
func brightStar(q vec2, p vec2, sz float, tint vec3, t float, ph float) vec3 {
	d := q - p
	d2 := dot(d, d)
	tw := 0.80 + 0.20*sin(t*(1.2 + 0.3*ph) + ph*7.0)
	core := exp(-d2/(sz*sz))
	halo := exp(-d2/(sz*sz*20.0))
	sx := exp(-abs(d.x)/(sz*3.4))*exp(-abs(d.y)/(sz*0.40))
	sy := exp(-abs(d.y)/(sz*3.4))*exp(-abs(d.x)/(sz*0.40))
	return tint*(core*1.7 + halo*0.34 + (sx + sy)*0.14)*tw
}

func meteor(q vec2, t float) vec3 {
	ph := fract(t*(1.0/7.0))
	if ph > 0.15 {
		return vec3(0)
	}
	pr := ph/0.15
	dirn := normalize(vec2(0.88, 0.47))
	head := vec2(-0.52, -0.36) + dirn*(pr*0.98)
	rel := q - head
	along := dot(rel, dirn)
	perp := abs(dot(rel, vec2(-dirn.y, dirn.x)))
	tt := -along/0.36
	trail := smoothstep(0.0, 0.03, tt)*(1.0 - smoothstep(0.45, 1.0, tt))
	width := 0.0035 + 0.014*tt
	line := exp(-(perp*perp)/(width*width))
	glow := exp(-(perp*perp)/(width*width*7.0))
	fade := pow(sin(pr*3.14159), 0.65)
	d2 := dot(rel, rel)
	core := exp(-d2/0.00055)
	col := vec3(0.80, 0.90, 1.0)*line*trail*1.5 + vec3(0.45, 0.60, 0.95)*glow*trail*0.30
	col += vec3(1.0, 0.96, 0.90)*core*1.6
	return col*fade
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	q := vec2((uv.x - 0.5)*asp, uv.y - 0.5)
	t := Time
	dr := t*0.028
	bd := dot(q, normalize(vec2(0.62, 0.78)))
	ab := dot(q, vec2(-0.78, 0.62))
	warp := fbm3(q*1.15 + vec2(t*0.014, -t*0.010) + vec2(3.7, 1.9))
	warp2 := noise2(q*2.6 - warp*1.4 + vec2(-t*0.018, t*0.013) + vec2(1.3, 6.1))
	bw := bd + 0.19*(warp - 0.48) + 0.055*sin(ab*2.3 + 0.9 + warp2)
	band := exp(-bw*bw*7.8)
	coreG := exp(-(ab + 0.10)*(ab + 0.10)*3.6)
	clump := fbm3(vec2(ab*3.0 - t*0.016, bw*8.5 + warp*1.6))
	clouds := smoothstep(0.30, 0.78, clump)
	neb := fbm3(q*2.1 + warp*1.9 + vec2(t*0.022, t*0.012))
	teal := noise2(q*2.9 + warp*1.4 + vec2(7.0 - t*0.018, 3.0))
	col := mix(vec3(0.004, 0.006, 0.016), vec3(0.008, 0.011, 0.030), smoothstep(-0.6, 0.6, q.y))
	col += vec3(0.075, 0.035, 0.200)*band*(0.22 + 0.85*neb)*0.85
	col += vec3(0.015, 0.070, 0.210)*band*smoothstep(0.46, 0.76, neb)*clouds*0.95
	col += vec3(0.006, 0.100, 0.115)*band*smoothstep(0.50, 0.80, teal)*0.90
	col += vec3(0.260, 0.045, 0.135)*band*pow(smoothstep(0.60, 0.90, warp2), 2.0)*0.80
	filN := fbm3(vec2(ab*3.0 - t*0.020, bw*9.0 + warp*2.0) + vec2(2.3, 5.1))
	rid := pow(1.0 - abs(2.0*filN - 1.0), 5.0)
	col += mix(vec3(0.16, 0.22, 0.52), vec3(0.78, 0.46, 0.26), coreG*0.7)*band*rid*(0.25 + 0.85*coreG)*0.85
	col += vec3(0.82, 0.42, 0.16)*exp(-bw*bw*16.0)*coreG*(0.25 + 0.95*clouds)*0.72
	col += vec3(1.00, 0.72, 0.38)*exp(-bw*bw*44.0)*coreG*coreG*0.60
	col += vec3(0.55, 0.42, 0.34)*band*clouds*0.10
	dustN := fbm3(vec2(ab*2.4 + warp*1.8 + 1.3, bw*12.5 + warp2*2.4 + 4.2 - t*0.012))
	laneBroad := smoothstep(0.515, 0.560, dustN)
	laneFine := smoothstep(0.80, 0.93, 1.0 - abs(2.0*dustN - 1.0))
	dustF := noise2(vec2(ab*5.2 - t*0.018, bw*22.0 + warp*2.6) + vec2(8.0, 2.0))
	laneF2 := smoothstep(0.70, 0.88, 1.0 - abs(2.0*dustF - 1.0))
	occ := clamp(band*1.5, 0.0, 1.0)
	dustAmt := clamp(0.82*laneBroad + 0.42*laneFine + 0.32*laneF2, 0.0, 0.95)*occ
	col *= 1.0 - dustAmt
	col += vec3(0.30, 0.17, 0.09)*smoothstep(0.475, 0.515, dustN)*(1.0 - smoothstep(0.515, 0.560, dustN))*band*0.40
	col += vec3(0.035, 0.055, 0.095)*smoothstep(0.45, 0.85, neb)*band*0.45
	col += stars(q + vec2(dr*0.55, -dr*0.35) + vec2(3.0, 7.0), 46.0, t, 0.60)*(0.10 + 1.05*band*(0.25 + 0.95*clouds))*(1.0 - dustAmt)*1.10
	col += stars(q + vec2(dr, -dr*0.6) + vec2(2.0, 5.0), 11.0, t, 0.32)*1.15
	col += stars(q + vec2(-dr*1.7, dr*0.9) + vec2(9.0, 1.0), 21.0, t, 0.30)*0.85
	col += stars(q + vec2(dr*2.8, -dr*1.9) + vec2(4.0, 8.0), 38.0, t, 0.24)*0.50
	col += brightStar(q, vec2(-0.62, -0.28), 0.009, vec3(0.74, 0.85, 1.0), t, 0.3)
	col += brightStar(q, vec2(0.56, 0.24), 0.011, vec3(1.0, 0.90, 0.78), t, 1.7)
	col += brightStar(q, vec2(0.14, -0.36), 0.007, vec3(0.84, 0.91, 1.0), t, 2.9)
	col += brightStar(q, vec2(-0.20, 0.30), 0.007, vec3(1.0, 0.82, 0.68), t, 4.1)
	col += meteor(q, t)
	col *= 1.0 - 0.30*dot(q, q)
	return vec4(tone(col*1.35), 1.0)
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
		col := mix(vec3(0.006, 0.016, 0.034), vec3(0.085, 0.145, 0.225), pow(dy, 1.7))
		mp := vec2((mx - 0.5)*asp, hor - 0.095)
		mv := vec2(qx, uv.y) - mp
		md := length(mv)
		col += stars(vec2(qx + 0.9, uv.y + 2.0), 15.0, Time, 0.22)*smoothstep(0.0, 0.06, hor - 0.03 - uv.y)*smoothstep(0.14, 0.32, md)*0.55
		col += vec3(0.22, 0.30, 0.44)*pow(clamp(1.0 - md/0.46, 0.0, 1.0), 3.0)*0.85
		col += vec3(0.32, 0.42, 0.58)*exp(-md*md/0.014)*0.55
		col += vec3(0.07, 0.12, 0.17)*exp(-(hor - uv.y)*22.0)*0.55
		disc := smoothstep(0.050, 0.042, md)
		shade := 0.86 + 0.14*noise2(mv*36.0 + 3.0)
		col = mix(col, vec3(0.93, 0.95, 1.0)*shade, disc)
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
	p4 := wp.x*6.2 + wp.y*1.4 + t*2.1 + 2.6
	hgt := 0.24*sin(p1) + 0.17*sin(p2) + 0.13*sin(p3) + 0.08*sin(p4)
	c1 := cos(p1)
	c2 := cos(p2)
	c3 := cos(p3)
	c4 := cos(p4)
	gx := 0.24*2.4*c1 + 0.17*4.3*c2 + 0.13*1.3*c3 + 0.08*6.2*c4
	gy := 0.24*3.2*c1 - 0.17*2.1*c2 + 0.13*5.6*c3 + 0.08*1.4*c4
	rip := fbm3(wp*1.55 + vec2(t*0.45, -t*0.65))
	rip2 := noise2(wp*4.4 + vec2(-t*0.8, t*0.5) + 3.0)
	hgt += 0.42*rip + 0.10*rip2
	n := normalize(vec3(-gx*0.55 - 0.35*rip, 1.0, -gy*0.55))
	L := normalize(vec3((mx - 0.5)*asp*0.30, -1.3, 0.75))
	dl := clamp(dot(n, L), 0.0, 1.0)
	gxp := (uv.x - mx) / (0.022 + 0.145*dw*dw + 0.015)
	env := exp(-gxp*gxp)
	sp1 := pow(noise2(vec2(wp.x*9.0, wp.y*9.0 - t*3.0)), 3.0)
	sp2 := pow(noise2(vec2(wp.x*17.0 + 3.0, wp.y*13.0 - t*4.2)), 4.0)
	spark := (sp1*1.25 + sp2*1.0)*(0.5 + 0.85*rip2)
	k1 := sin(wp.x*4.6 + wp.y*3.8 + t*1.2 + rip*6.0)
	k2 := sin(wp.x*3.1 - wp.y*5.2 - t*0.9 + rip*5.0)
	cau := pow(clamp(0.5 + 0.42*k1*k2 + 0.22*(rip2 - 0.5), 0.0, 1.0), 3.2)*(0.55 + 0.7*rip2)
	col := mix(vec3(0.005, 0.026, 0.045), vec3(0.018, 0.090, 0.112), dw)
	haze := exp(-dw*6.0)
	col += vec3(0.06, 0.115, 0.155)*haze*0.75
	col += vec3(0.07, 0.30, 0.32)*cau*(0.32 + 0.55*dw)
	crest := smoothstep(0.58, 0.86, hgt)*(0.35 + 0.65*rip2)
	col += vec3(0.16, 0.34, 0.38)*crest*(0.25 + 0.55*dw)
	glint := env*(0.10 + 1.7*pow(dl, 90.0) + 0.95*spark)*(0.42 + 0.58*rip)
	col += vec3(0.85, 0.90, 1.0)*glint*exp(-dw*0.5)*0.85
	col += vec3(0.10, 0.16, 0.22)*pow(dl, 6.0)*haze
	col += vec3(0.45, 0.55, 0.72)*env*exp(-dw*2.5)*0.10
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
	top := mix(vec3(0.010, 0.018, 0.048), vec3(0.130, 0.350, 0.690), day)
	bot := mix(vec3(0.046, 0.066, 0.125), vec3(0.580, 0.730, 0.870), day)
	wbot := mix(vec3(0.560, 0.260, 0.190), vec3(0.720, 0.420, 0.250), dm)
	wtop := mix(vec3(0.150, 0.110, 0.260), vec3(0.210, 0.160, 0.340), dm)
	bot = mix(bot, wbot, twi*0.9)
	top = mix(top, wtop, twi*0.55)
	return mix(top, bot, pow(clamp(v, 0.0, 1.0), 1.5))
}

func ridgeShape(x float, seed float) float {
	n1 := 1.0 - abs(2.0*noise2(vec2(x*1.15 + seed*3.1, seed*1.7)) - 1.0)
	n2 := noise2(vec2(x*2.5 + seed*5.3, seed*2.9 + 4.0))
	n3 := noise2(vec2(x*7.5 + seed*7.7, seed*3.3 + 9.0))
	return 0.46*n1 + 0.28*n2 + 0.26*n3
}

func ridgeFar(x float) float {
	return 0.592 - 0.108*ridgeShape(x*1.60 + 1.3, 2.7)
}

func ridgeMid(x float) float {
	return 0.626 - 0.060*ridgeShape(x*2.40 + 4.1, 6.4)
}

func ridgeNear(x float) float {
	n := noise2(vec2(x*2.7 + 5.0, 4.4))
	n2 := noise2(vec2(x*8.1 + 1.0, 7.3))
	return 0.704 - 0.046*n - 0.022*n2
}

func forestTop(x float, seed float) float {
	a := fbm3(vec2(x*3.2 + seed, seed*1.9))
	b := fbm3(vec2(x*8.5 - seed, seed*3.3 + 2.0))
	c := 1.0 - abs(2.0*noise2(vec2(x*22.0 + seed*2.0, seed*5.7)) - 1.0)
	d := noise2(vec2(x*41.0 - seed*3.0, seed*7.1 + 4.0))
	e := noise2(vec2(x*73.0 + seed*4.0, seed*9.3 + 1.0))
	return 0.42*a + 0.34*b + 0.24*c + 0.12*d + 0.07*e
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
	hzc := skyGrad(0.70, elev, day, twi, dm)
	sunSide := exp(-((uv.x - sunX)*2.3)*((uv.x - sunX)*2.3)) * smoothstep(-0.14, 0.04, elev)
	warmTint := warm * sunSide * (0.95*twi + 0.15*day)
	if uv.y < 0.56 {
		cp := vec2(uv.x*asp*1.12 + t*1.05, uv.y*3.5)
		cw := noise2(cp*1.55 + vec2(t*0.55, 0.0) + vec2(2.0, 5.0))
		cw2 := noise2(cp*2.6 - vec2(t*0.35, 0.0) + vec2(7.0, 1.0))
		base := cp + 0.80*vec2(cw - 0.5, (cw2 - 0.5)*0.9)
		dMain := fbm2(base)
		dDet := fbm2(base*2.45 + vec2(1.7, 3.1) + vec2(t*0.25, 0.0))
		dens := dMain + 0.42*(dDet - 0.44)
		er := noise2(base*4.6 + vec2(3.0, 1.0))
		sdxc := (sunX - uv.x)*asp
		sdyc := sunY - uv.y
		ll := length(vec2(sdxc, sdyc)) + 0.001
		lvec := vec2(sdxc, sdyc) / ll
		dSun := fbm2(base + lvec*0.16)
		thick := smoothstep(0.47, 0.84, dens)
		facing := clamp(0.50 + 7.5*(dMain - dSun), 0.0, 1.0)
		lit0 := clamp(facing*(1.0 - 0.35*thick) + 0.10*(1.0 - thick), 0.0, 1.0)
		litc := smoothstep(0.10, 0.88, lit0)
		cdens := dens + 0.20*(er - 0.5)
		ca := smoothstep(0.50, 0.61, cdens) * (1.0 - smoothstep(0.40, 0.54, uv.y)) * smoothstep(0.05, 0.15, uv.y)
		cShadow := mix(vec3(0.020, 0.028, 0.050), vec3(0.30, 0.38, 0.55), day)
		cLit := mix(vec3(0.095, 0.115, 0.185), vec3(1.0, 0.99, 0.96), day)
		sunNear := exp(-sdxc*sdxc*1.6)
		cLit = mix(cLit, warm*1.18, clamp(sunNear*(0.95*twi + 0.25*day), 0.0, 0.90))
		cShadow = mix(cShadow, vec3(0.20, 0.14, 0.26), twi*0.70)
		ccol := mix(cShadow, cLit, litc)
		ccol *= 0.86 + 0.28*dDet
		ccol += cLit*0.22*smoothstep(0.58, 0.80, facing)*(1.0 - thick)
		col = mix(col, ccol, ca*(0.45 + 0.55*thick)*(0.72 + 0.28*day)*(0.84 + 0.16*litc))
	}
	if uv.y > 0.47 && uv.y < 0.688 {
		ldxMix := smoothstep(-0.12, 0.06, elev)
		ldx := mix((moonX - uv.x)*asp, (sunX - uv.x)*asp, ldxMix)
		rockLo := mix(vec3(0.014, 0.022, 0.040), vec3(0.16, 0.22, 0.35), day)
		rockHi := mix(vec3(0.055, 0.080, 0.135), vec3(0.38, 0.47, 0.62), day)
		snowLo := mix(vec3(0.055, 0.072, 0.118), vec3(0.66, 0.75, 0.86), day)
		snowHi := mix(vec3(0.125, 0.155, 0.235), vec3(0.96, 0.98, 1.00), day)
		r1 := ridgeFar(qx)
		m1 := smoothstep(r1 - 0.0035, r1 + 0.0035, uv.y)
		if m1 > 0.002 {
			sl1 := (ridgeFar(qx + 0.012) - r1)*(1.0/0.012)
			lit1 := clamp(0.5 + 0.72*sl1*ldx, 0.0, 1.0)
			tex := noise2(vec2(qx*22.0 + 3.0, uv.y*58.0 + 1.0))
			rc := mix(rockLo, rockHi, lit1)*(0.84 + 0.32*tex) + warmTint*lit1*0.35
			sy := 0.532 + 0.013*noise2(vec2(qx*6.0, 1.7)) + 0.007*noise2(vec2(qx*17.0, 6.1))
			sp2 := noise2(vec2(qx*15.0, uv.y*64.0))
			sn := smoothstep(sy + 0.006, sy - 0.006, uv.y + 0.016*(tex - 0.5) + 0.012*(sp2 - 0.5))
			sn *= smoothstep(0.26, 0.58, sp2*0.55 + tex*0.55)
			sc := mix(snowLo, snowHi, 0.30 + 0.70*lit1) + warmTint*(0.55 + 0.55*lit1)
			lc := mix(rc, sc, sn*0.94)
			h1 := 0.34 + 0.30*smoothstep(0.52, 0.64, uv.y)
			lc = mix(lc, hzc, h1)
			col = mix(col, lc, m1)
		}
		r2 := ridgeMid(qx)
		m2 := smoothstep(r2 - 0.0035, r2 + 0.0035, uv.y)
		if m2 > 0.002 {
			sl2 := (ridgeMid(qx + 0.010) - r2)*(1.0/0.010)
			lit2 := clamp(0.5 + 0.80*sl2*ldx, 0.0, 1.0)
			tex2 := noise2(vec2(qx*27.0 + 5.0, uv.y*70.0 + 3.0))
			rl2 := mix(vec3(0.008, 0.013, 0.026), vec3(0.085, 0.130, 0.215), day)
			rh2 := mix(vec3(0.034, 0.052, 0.090), vec3(0.28, 0.36, 0.49), day)
			rc2 := mix(rl2, rh2, lit2)*(0.82 + 0.36*tex2) + warmTint*lit2*0.25
			sy2 := 0.582 + 0.010*noise2(vec2(qx*7.5 + 4.0, 2.7)) + 0.005*noise2(vec2(qx*21.0, 8.1))
			sp3 := noise2(vec2(qx*19.0, uv.y*78.0))
			sn2 := smoothstep(sy2 + 0.005, sy2 - 0.005, uv.y + 0.012*(tex2 - 0.5) + 0.010*(sp3 - 0.5))
			sn2 *= smoothstep(0.30, 0.62, sp3*0.55 + tex2*0.55)
			sc2 := mix(vec3(0.036, 0.050, 0.085), vec3(0.90, 0.94, 0.98), day)*(0.45 + 0.55*lit2) + warmTint*(0.40 + 0.5*lit2)
			lc2 := mix(rc2, sc2, sn2*0.92)
			h2 := 0.16 + 0.24*smoothstep(0.60, 0.68, uv.y)
			lc2 = mix(lc2, hzc, h2)
			col = mix(col, lc2, m2)
		}
		r3 := ridgeNear(qx)
		m3 := smoothstep(r3 - 0.0035, r3 + 0.0035, uv.y)
		if m3 > 0.002 {
			tex3 := noise2(vec2(qx*34.0 + 7.0, uv.y*90.0))
			nl := mix(vec3(0.004, 0.008, 0.011), vec3(0.045, 0.085, 0.060), day*0.85 + twi*0.15)
			nh := mix(vec3(0.012, 0.022, 0.030), vec3(0.085, 0.150, 0.095), day*0.85 + twi*0.15)
			nc := mix(nl, nh, 0.35 + 0.35*tex3) + warmTint*0.20
			nc = mix(nc, hzc, 0.10)
			col = mix(col, nc, m3)
		}
	}
	if uv.y > lakeY {
		dwl := (uv.y - lakeY) / (1.0 - lakeY)
		wob := 0.014*noise2(vec2(qx*8.0 + t*16.0, dwl*13.0)) + 0.007*noise2(vec2(qx*17.0 - t*28.0, dwl*22.0))
		rv := 2.0*lakeY - uv.y + wob
		rcol := skyGrad(rv, elev, day, twi, dm)
		base := mix(vec3(0.008, 0.014, 0.026), vec3(0.075, 0.190, 0.240), day)
		base = mix(base, vec3(0.060, 0.090, 0.120), twi*0.5)
		refl := mix(base, rcol, exp(-dwl*1.7)*0.85)
		refl = mix(refl, hzc*0.55, exp(-dwl*14.0)*0.35)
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
	if uv.y > 0.86 {
		tb := 0.876 + 0.060*forestTop(qx, 2.0)
		mb := smoothstep(tb - 0.0025, tb + 0.0025, uv.y)
		tcolB := mix(vec3(0.008, 0.015, 0.018), vec3(0.040, 0.082, 0.060), day*0.85 + twi*0.14)
		tcolB += warmTint*0.10
		tcolB = mix(tcolB, hzc, 0.06)
		col = mix(col, tcolB, mb)
		tf := 0.914 + 0.050*forestTop(qx + 1.37, 5.0)
		mf := smoothstep(tf - 0.0025, tf + 0.0025, uv.y)
		tcolF := mix(vec3(0.003, 0.006, 0.007), vec3(0.014, 0.032, 0.024), day*0.8 + twi*0.10)
		col = mix(col, tcolF, mf)
	}
	vq := vec2(qx, uv.y - 0.5)
	col *= 1.0 - 0.22*dot(vq, vq)
	return vec4(tone(col*1.15), 1.0)
}
`
