package main

import (
	"fmt"
	"global-clock/clock"
	"image"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

const pixelFontFamily = "Segoe UI, SF Pro Text, Helvetica Neue, Arial"

const (
	pxTick0    = 10 * pxK
	pxPitch    = 5 * pxK
	pxBar      = 3 * pxK
	pxTickBase = 132*pxK + 1
	pxThumbY   = 124 * pxK
	pxNumX     = 79 * pxK
	pxNumY     = 8 * pxK
	pxNumStep  = 20 * pxK
	pxNumRoll  = 37 * pxK
	pxDrop     = pxK
	pxFeather  = 5 * pxK
)

const (
	pxModeLoading = iota
	pxModeReady
	pxModeError
)

const (
	pxAnimRest = iota
	pxAnimDrag
	pxAnimFling
)

func pixelHourToCell(h float64) float64 {
	return float64(pxTick0) + float64(pxBar)/2 + h*float64(pxPitch)
}

func pixelCardRect(r ui.Rect) ui.Rect {
	w := r.W
	h := w * float32(pxCH) / float32(pxCW)
	if h > r.H {
		h = r.H
		w = h * float32(pxCW) / float32(pxCH)
	}
	return ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h}
}

func pixelRGBToColor(c pixelRGB) ui.Color {
	return ui.RGB(
		uint8(math.Round(c[0])),
		uint8(math.Round(c[1])),
		uint8(math.Round(c[2])),
	)
}

type pixelTrailPt struct {
	At time.Time
	H  float64
}

type pixelFaceState struct {
	scene       *pixelScene
	img         *image.RGBA
	bmp         *ui.Bitmap
	gImg        *image.RGBA
	gBmp        *ui.Bitmap
	gSign       string
	front       []uint8
	frontLine   string
	day         *pixelDay
	dayKey      string
	dayVersion  int
	cache       map[string]*pixelDay
	mode        int
	zoneIdx     int
	fixed       bool
	unitF       bool
	reduced     bool
	fetch       func(zoneIdx int, key string, fahrenheit bool)
	inFlightKey string
	h           float64
	v           float64
	target      float64
	anim        int
	press       float64
	temp        float64
	tempV       float64
	trail       []pixelTrailPt
	holding     bool
	lastTick    time.Time
	hasTick     bool
	owed        float64
	elapsed     float64
	calmSince   float64
	struckAt    float64
	invert      bool
	sign        string
	cardRect    ui.Rect
	stripRect   ui.Rect
	winW        float32
	winH        float32
}

func newPixelFaceState() *pixelFaceState {
	return &pixelFaceState{
		scene:    newPixelScene(),
		img:      image.NewRGBA(image.Rect(0, 0, pxCW, pxCH)),
		front:    make([]uint8, pxCW*pxCH),
		cache:    make(map[string]*pixelDay),
		mode:     pxModeLoading,
		struckAt: -1e9,
	}
}

var pixelSampleOnce sync.Once
var pixelSharedSample *pixelFaceState

func sharedPixelSampleState() *pixelFaceState {
	pixelSampleOnce.Do(func() {
		pixelSharedSample = newPixelFaceState()
		pixelSharedSample.fixed = true
	})
	return pixelSharedSample
}

func (w *widget) pixelState() *pixelFaceState {
	if w.pixel == nil {
		w.pixel = newPixelFaceState()
		if w.now != nil {
			w.pixel.fixed = true
		}
	}
	return w.pixel
}

func (w *widget) wirePixelFetch() *pixelFaceState {
	st := w.pixelState()
	if w.now == nil && w.onMain != nil && st.fetch == nil {
		st.fetch = func(zoneIdx int, key string, fahrenheit bool) {
			w.startPixelWeatherFetch(st, zoneIdx, key, fahrenheit)
		}
	}
	return st
}

func pixelHourNow(now time.Time) float64 {
	return float64(now.Hour()) + float64(now.Minute())/60 + (float64(now.Second())+float64(now.Nanosecond())/1e9)/3600
}

func (st *pixelFaceState) ensureDay(zoneIdx int, now time.Time) {
	unitTag := "C"
	if st.unitF {
		unitTag = "F"
	}
	key := strconv.Itoa(zoneIdx) + "|" + now.Format("2006-01-02") + "|" + unitTag
	if key == st.dayKey && st.day != nil {
		return
	}
	st.dayKey = key
	if d, ok := st.cache[key]; ok {
		st.day = d
		st.mode = pxModeReady
	} else if st.fixed || st.fetch == nil {
		st.day = pixelSampleDay()
		st.mode = pxModeReady
		st.cache[key] = st.day
	} else {
		st.day = pixelLoadingDay()
		st.mode = pxModeLoading
		st.startFetch()
	}
	st.dayVersion++
	st.h = pixelHourNow(now)
	st.target = st.h
	st.v = 0
	st.anim = pxAnimRest
	st.press = 0
	st.trail = nil
	st.holding = false
	st.temp = math.Round(st.day.tempAt(st.h))
	st.tempV = 0
	st.calmSince = st.elapsed
	st.struckAt = -1e9
	st.sign = ""
	st.frontLine = ""
}

func (st *pixelFaceState) startFetch() {
	if st.fetch == nil || st.inFlightKey == st.dayKey {
		return
	}
	st.inFlightKey = st.dayKey
	st.fetch(st.zoneIdx, st.dayKey, st.unitF)
}

func (st *pixelFaceState) finishFetch(key string, day *pixelDay, err error) {
	if st.inFlightKey == key {
		st.inFlightKey = ""
	}
	if err == nil && day != nil {
		if st.cache == nil {
			st.cache = make(map[string]*pixelDay)
		}
		st.cache[key] = day
		if key == st.dayKey {
			st.day = day
			st.mode = pxModeReady
			st.dayVersion++
		}
		return
	}
	if key == st.dayKey && st.mode != pxModeReady {
		st.mode = pxModeError
	}
}

func (st *pixelFaceState) retry() {
	if st.mode != pxModeError {
		return
	}
	st.inFlightKey = ""
	st.mode = pxModeLoading
	st.day = pixelLoadingDay()
	st.dayVersion++
	st.startFetch()
}

func pxSpring(x, v, to, dt, k, c float64) (float64, float64) {
	speed := v + (-k*(x-to)-c*v)*dt
	return x + speed*dt, speed
}

func (st *pixelFaceState) stepSpring(dt float64) {
	switch st.anim {
	case pxAnimDrag:
		st.h, st.v = pxSpring(st.h, st.v, st.target, dt, 620, 46)
	case pxAnimFling:
		st.h, st.v = pxSpring(st.h, st.v, st.target, dt, 27, 8.1)
		if math.Abs(st.h-st.target) < 0.006 && math.Abs(st.v) < 0.05 {
			st.h = st.target
			st.v = 0
			st.anim = pxAnimRest
		}
	}
	goal := 0.0
	if st.anim == pxAnimDrag {
		goal = 1
	}
	st.press += (goal - st.press) * math.Min(1, dt*18)
	to := math.Round(st.day.tempAt(pxClamp(st.h, 0, float64(st.day.last))))
	st.temp, st.tempV = pxSpring(st.temp, st.tempV, to, dt, 210, 24)
	if math.Abs(st.tempV) < 0.01 && math.Abs(st.temp-to) < 0.003 {
		st.temp = to
	}
}

func (st *pixelFaceState) advance(nowRaw time.Time) {
	if st.fixed {
		return
	}
	if st.reduced && st.day != nil {
		st.h = pxClamp(st.target, 0, float64(st.day.last))
		st.v = 0
		st.press = 0
		st.temp = math.Round(st.day.tempAt(st.h))
		st.tempV = 0
		st.owed = 0
		if st.anim == pxAnimFling {
			st.anim = pxAnimRest
		}
		st.lastTick = nowRaw
		st.hasTick = true
		return
	}
	if !st.hasTick {
		st.lastTick = nowRaw
		st.hasTick = true
		return
	}
	dt := nowRaw.Sub(st.lastTick).Seconds()
	st.lastTick = nowRaw
	if dt < 0 {
		dt = 0
	}
	if dt > 0.06 {
		dt = 0.06
	}
	st.elapsed += dt
	st.owed += dt
	const sub = 1.0 / 240
	for st.owed >= sub {
		st.owed -= sub
		st.stepSpring(sub)
	}
}

func (st *pixelFaceState) travel(to float64, anim int) {
	if anim == pxAnimFling {
		st.target = pxClamp(math.Round(to), 0, float64(st.day.last))
	} else {
		st.target = to
	}
	st.anim = anim
}

func pxNum(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func (st *pixelFaceState) tick(nowRaw time.Time) {
	if st.day == nil {
		return
	}
	st.advance(nowRaw)
	h := pxClamp(st.h, 0, 23.999)
	lv := st.day.levelsAt(h)
	if st.reduced || lv.Bolt < 0.8 || lv.Rain <= 0.5 || math.Abs(st.v) > 1.5 {
		st.calmSince = st.elapsed
	} else if st.elapsed-st.calmSince > 0.38 && st.elapsed-st.struckAt > 4.6 {
		st.struckAt = st.elapsed
	}
	since := st.elapsed - st.struckAt
	flash := 0.0
	if since < 0.27 {
		flash = 0.9
	} else {
		flash = math.Max(0, 0.9*math.Exp((0.27-since)/0.19)-0.02)
	}
	st.invert = since < 0.085 || (since >= 0.150 && since < 0.270)
	bolt := since < 0.4
	t := 0.0
	rainT := 0.0
	if !st.fixed && !st.reduced {
		t = math.Floor(st.elapsed*12+0.001) / 12
		if lv.Rain > 0.02 {
			rainT = math.Floor(st.elapsed*24+0.001) / 24
		}
	}
	shake := math.Min(since, 1.1)
	if shake < 0 {
		shake = 0
	}
	waiting := st.mode != pxModeReady
	empty := st.mode == pxModeError
	sign := strconv.Itoa(st.dayVersion) + "|" + pxNum(h) + "|" + pxNum(t) + "|" + pxNum(rainT) + "|" + pxNum(flash) + "|" + pxNum(shake) + "|" + pxNum(st.temp) + "|" + pxNum(st.press)
	if waiting {
		sign += "|w"
	}
	if empty {
		sign += "|e"
	}
	if sign == st.sign {
		return
	}
	st.sign = sign
	P := pixelPaletteAt(st.day, h)
	st.scene.render(st.day, P, pixelSceneState{Hour: h, T: t, RainT: rainT, Flash: flash, Bolt: bolt})
	idx := st.scene.idx
	if !waiting {
		drawPixelTemperature(idx, st.temp)
	}
	if !empty {
		drawPixelStrip(idx, st.day, h, st.press, shake, waiting)
	}
	st.rasterize(P, h)
}

func (st *pixelFaceState) rasterize(P pixelPalette, h float64) {
	light := pixelLightAt(st.day.solar(h))
	lx := light.X * pxK
	ly := light.Y * pxK
	reach := P.wave * 1.4
	arrived := func(x, y int) bool {
		return reach-math.Hypot(float64(x)-lx, (float64(y)-ly)*1.1)/(170*pxK) > pxScreen(x>>1, y>>1)*0.4
	}
	wholeIsA := true
	hasWhole := false
	if P.wave <= 0 {
		hasWhole = true
		wholeIsA = true
	} else if P.wave >= 1 {
		hasWhole = true
		wholeIsA = false
	}
	if !hasWhole {
		line := pxNum(P.wave) + "|" + pxNum(lx) + "|" + pxNum(ly)
		if line != st.frontLine {
			st.frontLine = line
			for y := 0; y < pxCH; y++ {
				for x := 0; x < pxCW; x++ {
					v := uint8(0)
					if arrived(x, y) {
						v = 1
					}
					st.front[y*pxCW+x] = v
				}
			}
		}
	}
	pack := func(c pixelRGB) uint32 {
		return uint32(math.Round(c[0])) | uint32(math.Round(c[1]))<<8 | uint32(math.Round(c[2]))<<16 | 255<<24
	}
	var aPacked, bPacked [6]uint32
	for i := 0; i < 6 && i < len(P.a); i++ {
		aPacked[i] = pack(P.a[i])
	}
	for i := 0; i < 6 && i < len(P.b); i++ {
		bPacked[i] = pack(P.b[i])
	}
	idx := st.scene.idx
	pix := st.img.Pix
	for i, k := range idx {
		kk := int(k)
		if st.invert {
			kk = 3 - kk
		}
		var c uint32
		if hasWhole {
			if wholeIsA {
				c = aPacked[kk]
			} else {
				c = bPacked[kk]
			}
		} else if st.front[i] != 0 {
			c = bPacked[kk]
		} else {
			c = aPacked[kk]
		}
		pix[i*4] = uint8(c)
		pix[i*4+1] = uint8(c >> 8)
		pix[i*4+2] = uint8(c >> 16)
		pix[i*4+3] = 255
	}
	if st.bmp == nil {
		st.bmp = ui.NewBitmap(st.img).Pixelated()
	} else {
		st.bmp.Update(st.img)
	}
}

func drawPixelTemperature(idx []uint8, value float64) {
	v := math.Abs(value)
	ones := math.Mod(v, 10)
	tens := math.Floor(v/10) + pxClamp01(ones-9)
	hundreds := math.Floor(v/100) + pxClamp01(math.Mod(v, 100)-99)
	below := math.Round(value) < 0
	paint := func(set func(i, ink int)) {
		roll := func(x0 int, pos float64, blank bool) {
			off := int(math.Round(pos * pxNumRoll))
			for pass := 0; pass < 2; pass++ {
				shift := 0
				if pass == 0 {
					shift = pxDrop
				}
				for y := 1 - pxFeather; y < pixelDigitH+pxFeather; y++ {
					row := y + off - shift
					n := int(math.Floor(float64(row) / float64(pxNumRoll)))
					gy := row - n*pxNumRoll
					if gy >= pixelDigitH || n < 0 || (blank && n == 0) {
						continue
					}
					digit := pixelDigitMasks[n%10]
					edge := 1.0
					if y < 0 {
						edge = float64(pxFeather+y) / float64(pxFeather)
					} else if y >= pixelDigitH {
						edge = float64(pixelDigitH+pxFeather-y) / float64(pxFeather)
					}
					for x := 0; x < pixelDigitW; x++ {
						if digit[gy*pixelDigitW+x] == 0 {
							continue
						}
						cx := x0 + x + shift
						cy := pxNumY + y
						if edge == 1 || pxScreen(cx, cy) <= edge*0.8 {
							set(cy*pxCW+cx, pass*3)
						}
					}
				}
			}
		}
		if hundreds > 0 {
			roll(pxNumX-pxNumStep, hundreds, true)
		}
		roll(pxNumX, tens, true)
		roll(pxNumX+pxNumStep, ones, false)
		stamp := func(x0, y0, w, hh int, mask []uint8) {
			for pass := 0; pass < 2; pass++ {
				shift := 0
				if pass == 0 {
					shift = pxDrop
				}
				for i := 0; i < w*hh; i++ {
					if mask != nil && mask[i] == 0 {
						continue
					}
					set((y0+i/w+shift)*pxCW+x0+(i%w)+shift, pass*3)
				}
			}
		}
		stamp(pxNumX+pixelDigitW*2+7*pxK, pxNumY, pixelDegreeW, pixelDegreeW, pixelDegreeMask)
		if below {
			lead := 1
			if v >= 99.5 {
				lead = -1
			} else if v >= 9.5 {
				lead = 0
			}
			stamp(pxNumX+pxNumStep*lead-15*pxK, pxNumY+14*pxK, 11*pxK, 4*pxK, nil)
		}
	}
	if hundreds > 0 || below {
		paint(func(i, ink int) {
			if ink == 0 {
				return
			}
			for dy := -4; dy <= 4; dy++ {
				for dx := -4; dx <= 4; dx++ {
					if dx*dx+dy*dy < 18 {
						j := i + dy*pxCW + dx
						if j >= 0 && j < len(idx) && idx[j] == 3 {
							idx[j] = 1
						}
					}
				}
			}
		})
	}
	paint(func(i, ink int) {
		if i >= 0 && i < len(idx) {
			idx[i] = uint8(ink)
		}
	})
}

func drawPixelStrip(idx []uint8, day *pixelDay, h, press, since float64, waiting bool) {
	put := func(x, y, k int) {
		if x >= 0 && x < pxCW && y >= pxSH-4*pxK && y < pxCH {
			idx[y*pxCW+x] = uint8(k)
		}
	}
	thumb := pixelHourToCell(h)
	for i := 0; i < day.bars; i++ {
		c := pxTick0 + pxPitch*i
		dist := (float64(c) + float64(pxBar)/2 - thumb) / float64(pxPitch)
		far := math.Abs(dist)
		swell := 0.0
		if !waiting {
			swell = math.Exp(-dist*dist*0.42) * 2.2
		}
		rumble := 0.0
		if since < 1.1 {
			rumble = math.Sin(since/0.046-far*1.5) * 2.6 * math.Exp(-since/0.26) * math.Exp(-far*0.13)
		}
		duck := 1.0
		if !waiting {
			duck = pxClamp01((far - 0.95) / 0.6)
		}
		tall := int(math.Round(math.Max(2, 2.6+day.riseAt(float64(i))+swell+rumble) * duck * pxK))
		now := day.levelsAt(float64(i))
		falls := !waiting && math.Max(now.Rain, now.Snow) > 0.3
		for j := 0; j < tall; j++ {
			for k := 0; k < pxBar; k++ {
				if !falls || ((j+k)&1) == 0 || j == tall-1 {
					ink := 1
					if !waiting && float64(i) < h {
						ink = 2
					}
					put(c+k, pxTickBase-j, ink)
				}
			}
		}
	}
	if waiting {
		return
	}
	lv := day.levelsAt(h)
	rain := lv.Rain
	snow := lv.Snow
	night := pixelNightAt(day.solar(h))
	R := (4.6 + press*0.9 - rain*0.1) * pxK
	cx := int(math.Round(thumb - 0.5))
	half := func(dy, r float64) float64 {
		circle := -1.0
		if math.Abs(dy) <= r {
			circle = math.Sqrt(r*r - dy*dy)
		}
		if dy >= 0 {
			return circle
		}
		tip := r * 1.56
		drop := -1.0
		if dy >= -tip {
			drop = r * (1 - math.Pow(-dy/tip, 1.45))
		}
		return pxLerp(circle, drop, math.Max(rain, math.Min(0.9, rain*2.2)))
	}
	flake := func(x, y float64) bool {
		d := math.Hypot(x, y)
		if d > R*1.12 {
			return false
		}
		for a := 0; a < 3; a++ {
			an := float64(a)*math.Pi/3 + math.Pi/2
			along := math.Abs(x*math.Cos(an) + y*math.Sin(an))
			side := math.Abs(y*math.Cos(an) - x*math.Sin(an))
			if side < 0.45*pxK || (along > R*0.5 && math.Abs(along-R*0.5-side) < 0.42*pxK && side < R*0.36) {
				return true
			}
		}
		return false
	}
	for y := -11 * pxK; y <= 8*pxK; y++ {
		for x := -9 * pxK; x <= 9*pxK; x++ {
			if math.Abs(float64(x)) > half(float64(y), R+1.4*pxK) {
				continue
			}
			k := 0
			if math.Abs(float64(x)) <= half(float64(y), R) {
				k = 3
			}
			if snow > 0.15 {
				if flake(float64(x), float64(y)) {
					k = 3
				} else {
					k = 0
				}
			} else if k != 0 && night > 0.5 && rain < 0.15 && math.Hypot(float64(x)-2.6*pxK, float64(y)+1.8*pxK) < R*0.82 {
				k = 0
			}
			put(cx+x, pxThumbY+y, k)
		}
	}
}

func pixelHourText(lang Lang, h float64, hour12 bool) string {
	n := ((int(math.Round(h)) % 24) + 24) % 24
	if !hour12 {
		return fmt.Sprintf("%02d:00", n)
	}
	if lang.code() == langZH {
		switch {
		case n == 0:
			return "午夜"
		case n == 12:
			return "正午"
		case n < 12:
			return fmt.Sprintf("上午 %d 点", n)
		default:
			return fmt.Sprintf("下午 %d 点", n-12)
		}
	}
	switch {
	case n == 0:
		return "Midnight"
	case n == 12:
		return "Noon"
	case n < 12:
		return fmt.Sprintf("%d am", n)
	default:
		return fmt.Sprintf("%d pm", n-12)
	}
}

func pixelAxisText(lang Lang, hh int, hour12 bool) string {
	if !hour12 {
		return fmt.Sprintf("%02d:00", hh)
	}
	if lang.code() == langZH {
		if hh == 0 {
			return "上午 12 点"
		}
		return pixelHourText(lang, float64(hh), hour12)
	}
	if hh == 0 {
		return "12 am"
	}
	return pixelHourText(lang, float64(hh), hour12)
}

func pixelTimeText(v float64, hour12 bool, zh bool) string {
	m := int(math.Round(v * 60))
	hh := (m / 60) % 24
	mm := m % 60
	if !hour12 {
		return fmt.Sprintf("%02d:%02d", hh, mm)
	}
	h12 := hh % 12
	if h12 == 0 {
		h12 = 12
	}
	if zh {
		suffix := "上午"
		if hh >= 12 {
			suffix = "下午"
		}
		return fmt.Sprintf("%s %d:%02d", suffix, h12, mm)
	}
	suffix := "am"
	if hh >= 12 {
		suffix = "pm"
	}
	return fmt.Sprintf("%d:%02d %s", h12, mm, suffix)
}

func pixelConditionText(lang Lang, day *pixelDay, hRound int, hour12 bool) string {
	h := pxClamp(float64(hRound), 0, float64(day.last))
	hr := day.hours[int(h)]
	if hr.Label != "" {
		return hr.Label
	}
	zh := lang.code() == langZH
	i := 0.75
	if hr.IntensitySet {
		i = hr.Intensity
	}
	cond := hr.Condition
	if cond == "" {
		cond = pixelClear
	}
	switch cond {
	case pixelStorm:
		if zh {
			return "雷暴"
		}
		return "Thunderstorm"
	case pixelRain:
		if i < 0.45 {
			if zh {
				return "小雨"
			}
			return "Light rain"
		}
		if i > 0.85 {
			if zh {
				return "大雨"
			}
			return "Heavy rain"
		}
		if zh {
			return "降雨"
		}
		return "Rain"
	case pixelSnow:
		if i < 0.45 {
			if zh {
				return "小雪"
			}
			return "Light snow"
		}
		if i > 0.85 {
			if zh {
				return "大雪"
			}
			return "Heavy snow"
		}
		if zh {
			return "降雪"
		}
		return "Snow"
	case pixelFog:
		if h > 3 && h < 10 {
			if zh {
				return "晨雾"
			}
			return "Morning mist"
		}
		if i < 0.5 {
			if zh {
				return "薄雾"
			}
			return "Mist"
		}
		if zh {
			return "雾"
		}
		return "Fog"
	case pixelCloudy:
		if zh {
			return "多云"
		}
		return "Cloudy"
	case pixelWind:
		if zh {
			return "有风"
		}
		return "Windy"
	}
	if h <= day.sunset && h > day.sunset-1.6 {
		if zh {
			return "日落 " + pixelTimeText(day.sunset, hour12, true)
		}
		return "Sunset " + pixelTimeText(day.sunset, hour12, false)
	}
	if cond == pixelPartlyCloud {
		if zh {
			return "局部多云"
		}
		return "Partly cloudy"
	}
	if pixelNightAt(day.solar(h)) > 0.55 {
		if zh {
			return "晴夜"
		}
		return "Clear night"
	}
	if h < day.sunrise || h > day.sunset {
		if zh {
			return "晴"
		}
		return "Clear"
	}
	if zh {
		return "晴朗"
	}
	return "Sunny"
}

func drawPixelHaloText(p *ui.Painter, x, y float32, span ui.Span, halo ui.Color) {
	w, h := centeredSpanSize(span)
	cx := x + w/2
	cy := y + h/2
	off := float32(math.Max(1, float64(span.Size)*0.06))
	haloSpan := span
	haloSpan.Color = halo.Alpha(0.45)
	for _, d := range [][2]float32{{off, 0}, {-off, 0}, {0, off}, {0, -off}} {
		drawCenteredSpan(p, cx+d[0], cy+d[1], haloSpan)
	}
	drawCenteredSpan(p, cx, cy, span)
}

func (st *pixelFaceState) drawGround(p *ui.Painter, r, card ui.Rect, P pixelPalette, h float64) {
	cellPx := float64(card.W) / float64(pxCW)
	gw := int(math.Ceil(float64(r.W) / cellPx))
	gh := int(math.Ceil(float64(r.H) / cellPx))
	if gw < 1 {
		gw = 1
	}
	if gh < 1 {
		gh = 1
	}
	left := int(math.Round(float64(card.X-r.X) / cellPx))
	top := int(math.Round(float64(card.Y-r.Y) / cellPx))
	light := pixelLightAt(st.day.solar(h))
	lx := light.X * pxK
	ly := light.Y * pxK
	reach := P.wave * 1.4
	arrived := func(x, y int) bool {
		return reach-math.Hypot(float64(x)-lx, (float64(y)-ly)*1.1)/(170*pxK) > pxScreen(x>>1, y>>1)*0.4
	}
	pack := func(c pixelRGB) uint32 {
		return uint32(math.Round(c[0])) | uint32(math.Round(c[1]))<<8 | uint32(math.Round(c[2]))<<16 | 255<<24
	}
	packSet := func(set []pixelRGB) (uint32, uint32) {
		ink := 0
		if st.invert {
			ink = 3
		}
		s := (pack(set[ink]) & 0x00ffffff) | (70 << 24)
		return 0, s
	}
	aG, aS := packSet(P.a)
	bG, bS := packSet(P.b)
	night := pixelNightAt(st.day.solar(h))
	shade := pxLerp(0.98, 0.8, night) * (1 - st.day.levelsAt(h).Storm*0.3)
	mx := float64(left) + float64(pxCW)/2 + pxClamp((62-light.X)/50, -1, 1)*4*pxK
	my := float64(top) + float64(pxCH)/2 + (4+pxClamp01((light.Y-19)/43)*2)*pxK
	sign := strings.Join([]string{
		strconv.Itoa(st.dayVersion), pxNum(P.wave), pxNum(lx), pxNum(ly),
		strconv.FormatBool(st.invert), pxNum(shade),
		strconv.Itoa(gw), strconv.Itoa(gh), strconv.Itoa(left), strconv.Itoa(top),
		strconv.FormatUint(uint64(aG), 10), strconv.FormatUint(uint64(aS), 10),
		strconv.FormatUint(uint64(bG), 10), strconv.FormatUint(uint64(bS), 10),
	}, "|")
	sizeChanged := st.gImg == nil || st.gImg.Bounds().Dx() != gw || st.gImg.Bounds().Dy() != gh
	if sign != st.gSign || sizeChanged {
		if sizeChanged {
			st.gImg = image.NewRGBA(image.Rect(0, 0, gw, gh))
			st.gBmp = nil
		}
		pix := st.gImg.Pix
		for gy := 0; gy < gh; gy++ {
			for gx := 0; gx < gw; gx++ {
				hasWhole := false
				wholeIsA := true
				if P.wave <= 0 {
					hasWhole = true
					wholeIsA = true
				} else if P.wave >= 1 {
					hasWhole = true
					wholeIsA = false
				}
				ground, shadow := aG, aS
				if hasWhole {
					if !wholeIsA {
						ground, shadow = bG, bS
					}
				} else if arrived(gx-left, gy-top) {
					ground, shadow = bG, bS
				}
				c := ground
				qx := math.Abs(float64(gx)+0.5-mx) - float64(pxCW)/2 + 9*pxK
				qy := math.Abs(float64(gy)+0.5-my) - float64(pxCH)/2 + 9*pxK
				if qx < 14*pxK && qy < 14*pxK {
					far := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - 9*pxK
					if pxClamp01((4.5*pxK-far)/(10*pxK))*shade > pxScreen(gx, gy) {
						c = shadow
					}
				}
				i := (gy*gw + gx) * 4
				pix[i] = uint8(c)
				pix[i+1] = uint8(c >> 8)
				pix[i+2] = uint8(c >> 16)
				pix[i+3] = 255
			}
		}
		if st.gBmp == nil {
			st.gBmp = ui.NewBitmap(st.gImg).Pixelated()
		} else {
			st.gBmp.Update(st.gImg)
		}
		st.gSign = sign
	}
	if st.gBmp == nil {
		return
	}
	p.ImageRegion(st.gBmp, ui.Rect{}, r, ui.ImageOptions{})
}

func drawPixelFace(p *ui.Painter, r ui.Rect, now time.Time, hour12 bool, lang Lang, st *pixelFaceState) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if st == nil {
		st = sharedPixelSampleState()
	}
	st.ensureDay(st.zoneIdx, now)
	st.tick(p.Now())
	if st.bmp == nil || st.day == nil {
		return
	}
	day := st.day
	h := pxClamp(st.h, 0, 23.999)
	P := pixelPaletteAt(day, h)
	card := pixelCardRect(r)
	st.cardRect = card
	st.drawGround(p, r, card, P, h)
	radius := card.W * 0.058
	p.Clip(card, radius, func() {
		p.ImageRegion(st.bmp, ui.Rect{}, card, ui.ImageOptions{})
	})
	inkMix := func(k int) ui.Color {
		kk := k
		if st.invert {
			kk = 3 - k
		}
		return pixelRGBToColor(P.mix[kk])
	}
	skyIdx := 1
	if P.tone[0] < 0.5 {
		skyIdx = 0
	}
	if st.invert {
		skyIdx = 3 - skyIdx
	}
	skyCol := pixelRGBToColor(P.mix[skyIdx])
	lineW := float32(math.Max(0.75, float64(card.W)*0.002))
	p.Stroke(card, pixelRGBToColor(P.mix[0]).Alpha(0.3), radius, lineW)
	pxU := card.W / 483
	placeID := "belgrade"
	if st.zoneIdx >= 0 && st.zoneIdx < len(clock.Places) {
		placeID = clock.Places[st.zoneIdx].ID
	}
	locText := lang.placeCity(placeID)
	condText := ""
	switch st.mode {
	case pxModeError:
		condText = lang.tr("weather_no_forecast")
	case pxModeLoading:
		condText = lang.tr("weather_loading")
	default:
		condText = pixelConditionText(lang, day, int(math.Round(h)), hour12)
	}
	maxFrac := float32(0.42)
	if st.mode != pxModeReady {
		maxFrac = 0.86
	}
	locX := card.X + card.W*0.0704
	topY := card.Y + card.H*0.0483
	locSize := float32(math.Max(3.5, float64(25*pxU)))
	locSpan := ui.Span{Font: pixelFontFamily, Size: locSize, Weight: 500, LetterSpacing: -0.012 * locSize, Color: inkMix(3)}
	drawPixelHaloText(p, locX, topY, pixelSpanText(locSpan, fitSpanText(p, locText, locSpan, maxFrac*card.W)), skyCol)
	condSize := float32(math.Max(3, float64(17*pxU)))
	condSpan := ui.Span{Font: pixelFontFamily, Size: condSize, Weight: 400, LetterSpacing: -0.012 * condSize, Color: inkMix(3)}
	condY := topY + locSize*1.12 + 2*float32(pxU)
	drawPixelHaloText(p, locX, condY, pixelSpanText(condSpan, fitSpanText(p, condText, condSpan, maxFrac*card.W)), skyCol)
	if st.mode == pxModeReady {
		cell := card.W / float32(pxCW)
		hourSize := float32(math.Max(3, float64(18*pxU)))
		label := pixelHourText(lang, h, hour12)
		edge := card.W * 0.095
		cx := card.X + float32(pxClamp(float64(pixelHourToCell(h))*float64(cell), float64(edge), float64(card.W-edge)))
		cy := card.Y + card.H*0.76 + 12*float32(pxU)
		drawCenteredSpan(p, cx, cy, ui.Span{Text: label, Font: pixelFontFamily, Size: hourSize, Weight: 500, Color: inkMix(3)})
		axisSize := float32(math.Max(2.5, float64(14*pxU)))
		for _, hh := range []int{0, 6, 12, 18} {
			if hh > day.last {
				continue
			}
			span := ui.Span{Text: pixelAxisText(lang, hh, hour12), Font: pixelFontFamily, Size: axisSize, Weight: 500, Color: inkMix(2)}
			w, _ := centeredSpanSize(span)
			tx := card.X + float32(pixelHourToCell(float64(hh)))*cell
			cyA := card.Y + card.H - 9*float32(pxU) - axisSize*0.4
			if hh == 0 {
				drawCenteredSpan(p, tx+w/2, cyA, span)
			} else {
				drawCenteredSpan(p, tx, cyA, span)
			}
		}
	}
}

func pixelSpanText(s ui.Span, t string) ui.Span {
	s.Text = t
	return s
}

func (st *pixelFaceState) hourUnder(ev ui.InputEvent) float64 {
	if st.cardRect.W <= 0 || st.day == nil {
		return st.h
	}
	localX := float64(ev.X + (st.stripRect.X - st.cardRect.X))
	h := ((localX/float64(st.cardRect.W))*pxCW - float64(pxTick0) - float64(pxBar)/2) / float64(pxPitch)
	if h < 0 {
		return h * 0.25
	}
	if h > float64(st.day.last) {
		return float64(st.day.last) + (h-float64(st.day.last))*0.25
	}
	return h
}

func (st *pixelFaceState) release(now time.Time) {
	if len(st.trail) == 0 {
		st.travel(st.target, pxAnimFling)
		return
	}
	a := st.trail[0]
	b := st.trail[len(st.trail)-1]
	dur := b.At.Sub(a.At)
	speed := 0.0
	if now.Sub(b.At) < 70*time.Millisecond && dur > 8*time.Millisecond {
		speed = (b.H - a.H) / dur.Seconds()
	}
	if math.Abs(speed) > 2 {
		st.v = pxClamp(speed, -70, 70)
		st.travel(st.h+speed*0.32, pxAnimFling)
	} else {
		st.travel(st.target, pxAnimFling)
	}
}

func (w *widget) pixelStripInput(ev ui.InputEvent) bool {
	st := w.pixelState()
	wx := st.stripRect.X + ev.X
	wy := st.stripRect.Y + ev.Y
	zone := resizeZoneFor(int(st.winW))
	inWinZone := st.winW > 0 && wx >= st.winW-zone && wy >= st.winH-zone
	if w.dragging || (ev.Kind == ui.InputPointerDown && inWinZone) {
		ev2 := ev
		ev2.X = wx
		ev2.Y = wy
		return w.handlePointer(ev2)
	}
	if st.mode != pxModeReady || st.day == nil {
		return false
	}
	if ev.Kind == ui.InputKeyDown {
		switch ev.Key {
		case ui.KeyRight, ui.KeyUp:
			st.travel(st.target+1, pxAnimFling)
		case ui.KeyLeft, ui.KeyDown:
			st.travel(st.target-1, pxAnimFling)
		case ui.KeyPageUp:
			st.travel(st.target+3, pxAnimFling)
		case ui.KeyPageDown:
			st.travel(st.target-3, pxAnimFling)
		case ui.KeyHome:
			st.travel(0, pxAnimFling)
		case ui.KeyEnd:
			st.travel(float64(st.day.last), pxAnimFling)
		default:
			return false
		}
		return true
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		st.holding = true
		st.trail = nil
		st.travel(st.hourUnder(ev), pxAnimDrag)
		return true
	case ui.InputPointerMove:
		if !st.holding {
			return false
		}
		hh := st.hourUnder(ev)
		st.trail = append(st.trail, pixelTrailPt{At: ev.Time, H: hh})
		for len(st.trail) > 2 && ev.Time.Sub(st.trail[0].At) > 90*time.Millisecond {
			st.trail = st.trail[1:]
		}
		st.travel(hh, pxAnimDrag)
		return true
	case ui.InputPointerUp:
		if !st.holding {
			return false
		}
		st.holding = false
		st.release(ev.Time)
		return true
	}
	return false
}
