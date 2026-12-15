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

const auroraShaderSrc = `package main

var Time float

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	f = f * f * (3.0 - 2.0 * f)
	a := hash(i)
	b := hash(i + vec2(1.0, 0.0))
	c := hash(i + vec2(0.0, 1.0))
	d := hash(i + vec2(1.0, 1.0))
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func fbm(p vec2) float {
	return 0.55*noise(p) + 0.30*noise(p*2.03 + vec2(17.1, 3.7)) + 0.15*noise(p*4.10 + vec2(4.2, 9.1))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	q := vec2((uv.x - 0.5) * asp, uv.y - 0.5)
	t := Time * 0.10
	n1 := fbm(vec2(q.x*1.6 + t*0.8, q.y*1.1 - t*0.3) + vec2(0.0, 1.5))
	n2 := fbm(vec2(q.x*2.1 - t*0.5, q.y*2.4 + n1*1.6 + 3.0))
	band := smoothstep(0.40, 0.86, n1*0.6 + n2*0.55)
	veil := smoothstep(0.48, 0.95, n2)
	top := mix(vec3(0.012, 0.024, 0.055), vec3(0.018, 0.060, 0.095), smoothstep(-0.6, 0.6, q.y))
	col := top
	col += vec3(0.045, 0.270, 0.235) * band * smoothstep(0.55, -0.25, q.y)
	col += vec3(0.130, 0.080, 0.280) * veil * 0.72
	col += vec3(0.018, 0.060, 0.075) * smoothstep(0.30, 1.0, uv.y) * 0.45
	col *= max(1.0 - 0.35*dot(q, q), 0.38)
	return vec4(col, 1.0)
}
`

const starsShaderSrc = `package main

var Time float

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	f = f * f * (3.0 - 2.0 * f)
	a := hash(i)
	b := hash(i + vec2(1.0, 0.0))
	c := hash(i + vec2(0.0, 1.0))
	d := hash(i + vec2(1.0, 1.0))
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func fbm(p vec2) float {
	return 0.55*noise(p) + 0.30*noise(p*2.03 + vec2(17.1, 3.7)) + 0.15*noise(p*4.10 + vec2(4.2, 9.1))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	p := vec2((uv.x - 0.5) * asp, uv.y - 0.5)
	t := Time * 0.04
	grad := mix(vec3(0.012, 0.020, 0.050), vec3(0.026, 0.050, 0.120), smoothstep(-0.7, 0.7, p.y))
	neb := fbm(vec2(p.x*1.3 + t*0.4, p.y*1.8 - t*0.2) + 4.0)
	col := grad + vec3(0.070, 0.055, 0.170) * smoothstep(0.45, 0.90, neb) * 0.55
	col += vec3(0.025, 0.085, 0.120) * smoothstep(0.50, 0.95, neb) * 0.35
	g := vec2(p.x*15.0, p.y*15.0)
	cell := floor(g)
	f := fract(g) - 0.5
	h := hash(cell)
	h2 := hash(cell + 11.3)
	off := (vec2(hash(cell + 3.1), hash(cell + 7.7)) - 0.5) * 0.55
	d := length(f + off)
	brightness := smoothstep(0.86, 0.995, h)
	size := mix(0.035, 0.115, h2)
	tw := 0.55 + 0.45*sin(Time*(1.5 + h2*2.2) + h*31.0)
	star := brightness * smoothstep(size, 0.0, d) * tw
	col += vec3(0.85, 0.90, 1.0) * star * 1.35 + vec3(0.30, 0.45, 0.85) * star * 0.25
	col += vec3(0.045, 0.060, 0.105) * smoothstep(0.55, 1.0, uv.y) * 0.45
	col *= 1.0 - 0.24*dot(p, p)
	return vec4(col, 1.0)
}
`

const waterShaderSrc = `package main

var Time float

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	f = f * f * (3.0 - 2.0 * f)
	a := hash(i)
	b := hash(i + vec2(1.0, 0.0))
	c := hash(i + vec2(0.0, 1.0))
	d := hash(i + vec2(1.0, 1.0))
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func fbm(p vec2) float {
	return 0.55*noise(p) + 0.30*noise(p*2.03 + vec2(17.1, 3.7)) + 0.15*noise(p*4.10 + vec2(4.2, 9.1))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	p := vec2((uv.x - 0.5) * asp, uv.y - 0.5)
	t := Time * 0.13
	warp := noise(vec2(p.x*3.0, p.y*3.0 - t*0.4))
	w1 := sin(p.x*7.0 + p.y*4.0 + t*1.2 + warp*3.0)
	w2 := sin(p.x*9.5 - p.y*6.0 - t*0.9 + noise(vec2(p.x*4.0 + 2.0, p.y*4.0 + t*0.2))*2.5)
	caustic := pow(clamp(w1*w2*0.5 + 0.5, 0.0, 1.0), 4.0)
	swell := fbm(vec2(p.x*2.0 + t*0.3, p.y*5.0 - t*0.6) + 2.0)
	base := mix(vec3(0.010, 0.030, 0.052), vec3(0.018, 0.080, 0.100), uv.y)
	col := base + vec3(0.045, 0.250, 0.270) * caustic * 0.55
	col += vec3(0.070, 0.130, 0.190) * smoothstep(0.55, 0.92, swell) * 0.35
	col += vec3(0.070, 0.140, 0.115) * smoothstep(0.35, 0.0, uv.y) * 0.25
	col *= 1.0 - 0.35*dot(p, p)
	return vec4(col, 1.0)
}
`

const dayCycleShaderSrc = `package main

var Time float
var Hour float

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	f = f * f * (3.0 - 2.0 * f)
	a := hash(i)
	b := hash(i + vec2(1.0, 0.0))
	c := hash(i + vec2(0.0, 1.0))
	d := hash(i + vec2(1.0, 1.0))
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func fbm(p vec2) float {
	return 0.55*noise(p) + 0.30*noise(p*2.03 + vec2(17.1, 3.7)) + 0.15*noise(p*4.10 + vec2(4.2, 9.1))
}

func Fragment(dst vec4, pos vec2) vec4 {
	sz := rectSize()
	uv := pos / sz
	asp := sz.x / sz.y
	q := vec2((uv.x - 0.5) * asp, uv.y)
	t := Time * 0.045
	ang := (Hour - 6.0) / 24.0 * 6.2831853
	elev := sin(ang)
	day := smoothstep(-0.18, 0.32, elev)
	twilight := smoothstep(0.55, 0.0, abs(elev))
	dawnMix := smoothstep(-0.4, 0.4, cos(ang))
	nightTop := vec3(0.010, 0.018, 0.045)
	nightBot := vec3(0.032, 0.055, 0.110)
	dayTop := vec3(0.035, 0.090, 0.180)
	dayBot := vec3(0.220, 0.350, 0.460)
	dawnTop := vec3(0.100, 0.120, 0.240)
	dawnBot := vec3(0.500, 0.270, 0.200)
	duskTop := vec3(0.080, 0.085, 0.200)
	duskBot := vec3(0.460, 0.220, 0.170)
	top := mix(nightTop, dayTop, day)
	bot := mix(nightBot, dayBot, day)
	warmBot := mix(duskBot, dawnBot, dawnMix)
	warmTop := mix(duskTop, dawnTop, dawnMix)
	bot = mix(bot, warmBot, twilight*0.85)
	top = mix(top, warmTop, twilight*0.50)
	col := mix(top, bot, pow(1.0 - uv.y, 1.6))
	g := vec2((uv.x - 0.5)*asp*13.0, uv.y*13.0)
	cell := floor(g)
	f := fract(g) - 0.5
	h := hash(cell)
	d := length(f + (vec2(hash(cell + 2.1), hash(cell + 7.7)) - 0.5) * 0.5)
	star := smoothstep(0.90, 0.998, h) * smoothstep(0.11, 0.0, d) * (0.55 + 0.45*sin(Time*2.0 + h*40.0))
	col += vec3(0.85, 0.90, 1.0) * star * (1.0 - day) * 0.95
	sunX := 0.5 - 0.40*cos(ang)
	sunY := 0.74 - 0.58*max(elev, 0.0)
	sunPos := vec2((sunX - 0.5)*asp, sunY)
	sunD := length(q - sunPos)
	sunVisible := smoothstep(-0.10, 0.06, elev)
	col += vec3(0.95, 0.62, 0.34) * pow(clamp(1.0 - sunD/0.42, 0.0, 1.0), 3.0) * sunVisible * (0.30 + 0.55*twilight)
	disc := smoothstep(0.075, 0.062, sunD) * sunVisible
	col = mix(col, vec3(1.0, 0.92, 0.78), disc)
	moonX := 0.5 + 0.40*cos(ang)
	moonY := 0.78 - 0.58*max(-elev, 0.0)
	moonPos := vec2((moonX - 0.5)*asp, moonY)
	moonD := length(q - moonPos)
	moonlight := 1.0 - day
	col += vec3(0.22, 0.30, 0.48) * pow(clamp(1.0 - moonD/0.34, 0.0, 1.0), 3.0) * moonlight * 0.45
	col = mix(col, vec3(0.88, 0.92, 1.0), smoothstep(0.060, 0.048, moonD) * moonlight)
	x := uv.x * 3.2
	back := 0.63 + 0.14*noise(vec2(x*1.15 + 5.2, 0.7)) + 0.05*noise(vec2(x*2.7 + 1.1, 2.2))
	front := 0.75 + 0.10*noise(vec2(x*1.6 + 9.4, 4.1)) + 0.04*noise(vec2(x*3.8 + 3.0, 1.1))
	backCol := mix(vec3(0.028, 0.036, 0.068), vec3(0.080, 0.110, 0.160), day*0.65 + twilight*0.25)
	frontCol := mix(vec3(0.012, 0.018, 0.034), vec3(0.030, 0.046, 0.070), day*0.55)
	col = mix(col, backCol, smoothstep(back, back + 0.014, uv.y))
	col = mix(col, frontCol, smoothstep(front, front + 0.012, uv.y))
	cl := smoothstep(0.58, 0.92, fbm(vec2(q.x*1.5 + t, uv.y*4.0 + t*0.2))) * (0.05 + 0.08*day)
	col += vec3(0.22, 0.25, 0.33) * cl * (1.0 - smoothstep(0.42, 0.72, uv.y))
	col *= 1.0 - 0.24*dot(vec2((uv.x - 0.5)*asp, uv.y - 0.5), vec2((uv.x - 0.5)*asp, uv.y - 0.5))
	return vec4(col, 1.0)
}
`
