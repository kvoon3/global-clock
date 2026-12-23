package main

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	risoBricolage = "Bricolage Grotesque"
	risoSpaceMono = "Space Mono"
	risoUnbounded = "Unbounded"

	risoCanon       = 600
	risoTextureSize = 600
	risoHeavyWeight = 800
	risoBoldWeight  = 700

	risoBlobSteps  = 24
	risoStampTime  = 180 * time.Millisecond
	risoScrollRate = 36

	risoCornerScale     = 0.03
	risoParallaxMinUnit = 0.22

	risoClusterGrowStart = 0.24
	risoClusterGrowEnd   = 0.46
	risoWideStart        = 120
	risoWideEnd          = 200

	risoPillSlideStart = 0.22
	risoPillSlideEnd   = 0.36
	risoLimeLiftEnd    = 0.46

	risoSmallHideStart  = 0.20
	risoSmallHideEnd    = 0.30
	risoDetailFadeStart = 0.30
	risoDetailFadeEnd   = 0.42

	risoMicroFadeStart = 0.30
	risoMicroFadeEnd   = 0.46

	risoConfettiBaseCount = 2
	risoSnowBaseCount     = 10
	risoSnowDotsCount     = 20
	risoSnowCrystalStart  = 0.20
	risoSnowCrystalEnd    = 0.44

	risoStickerText        = "25"
	risoBlackPillText      = "MERRY CHRISTMAS"
	risoLimePillText       = "DEC 25 · 00:00"
	risoIssueText          = "GLOBAL CLOCK — CHRISTMAS COUNTDOWN"
	risoPaperMark          = "NO. 01 · RISO POP"
	risoCountdownMaxSize   = 102
	risoCountdownMaxWidth  = 390
	risoFinalMaxSize       = 118
	risoFinalMaxWidth      = 450
	risoHeadlineMaxWidth   = 420
	risoHeadlineLine1Size  = 104
	risoHeadlineLine2Size  = 82
	risoAfterglowLine1Size = 96
	risoAfterglowLine2Size = 82

	risoColorwayClassic   = "classic"
	risoColorwayChristmas = "christmas"
	risoColorwayCobalt    = "cobalt"
	risoColorwayTomato    = "tomato"
)

type risoPhase int

const (
	risoPhaseCountdown risoPhase = iota
	risoPhaseFinalHours
	risoPhaseChristmasDay
	risoPhaseAfterglow
)

var risoMarqueePhrases = [3]string{"MERRY CHRISTMAS", "MERRY CHRISTMAS", "MERRY CHRISTMAS"}

type risoPointer struct {
	x, y float32
}

var (
	risoCream    = ui.Hex("#f4ecd9")
	risoCharcoal = ui.Hex("#131315")
	risoRed      = ui.Hex("#ff3b4a")
	risoLime     = ui.Hex("#c8f25a")
	risoCobalt   = ui.Hex("#2a3cff")
	risoSnow     = ui.Hex("#ffffff")

	risoWarmPaper  = ui.Hex("#f3e6c8")
	risoHollyRed   = ui.Hex("#d92f3b")
	risoPineGreen  = ui.Hex("#2e7d4f")
	risoEvergreen  = ui.Hex("#163d2b")
	risoDeepCobalt = ui.Hex("#10186e")
	risoDeepTomato = ui.Hex("#76121f")
)

type risoPalette struct {
	paper, ink, red, lime, cobalt, cream ui.Color
	texture                              ui.Color
	dotAlpha, grainAlpha                 float32
	dotStep, dotRadius                   float32
}

func risoPaletteFor(dark bool) risoPalette {
	if dark {
		return risoPalette{
			paper:      risoCharcoal,
			ink:        risoCream,
			red:        risoRed,
			lime:       risoLime,
			cobalt:     risoCobalt,
			cream:      risoCream,
			texture:    risoCream,
			dotAlpha:   0.28,
			grainAlpha: 0.07,
			dotStep:    5,
			dotRadius:  1.05,
		}
	}
	return risoPalette{
		paper:      risoCream,
		ink:        risoCharcoal,
		red:        risoRed,
		lime:       risoLime,
		cobalt:     risoCobalt,
		cream:      risoCream,
		texture:    risoCharcoal,
		dotAlpha:   0.32,
		grainAlpha: 0.24,
		dotStep:    5,
		dotRadius:  1.05,
	}
}

func risoPaletteCobalt(dark bool) risoPalette {
	if dark {
		return risoPalette{
			paper:      risoDeepCobalt,
			ink:        risoCream,
			red:        risoRed,
			lime:       risoLime,
			cobalt:     risoCharcoal,
			cream:      risoCream,
			texture:    risoCream,
			dotAlpha:   0.28,
			grainAlpha: 0.07,
			dotStep:    5,
			dotRadius:  1.05,
		}
	}
	return risoPalette{
		paper:      risoCobalt,
		ink:        risoCream,
		red:        risoRed,
		lime:       risoLime,
		cobalt:     risoCharcoal,
		cream:      risoCream,
		texture:    risoCream,
		dotAlpha:   0.26,
		grainAlpha: 0.055,
		dotStep:    5,
		dotRadius:  1.05,
	}
}

func risoPaletteTomato(dark bool) risoPalette {
	if dark {
		return risoPalette{
			paper:      risoDeepTomato,
			ink:        risoCream,
			red:        risoCharcoal,
			lime:       risoLime,
			cobalt:     risoCobalt,
			cream:      risoCream,
			texture:    risoCream,
			dotAlpha:   0.28,
			grainAlpha: 0.07,
			dotStep:    5,
			dotRadius:  1.05,
		}
	}
	return risoPalette{
		paper:      risoRed,
		ink:        risoCream,
		red:        risoCharcoal,
		lime:       risoLime,
		cobalt:     risoCobalt,
		cream:      risoCream,
		texture:    risoCream,
		dotAlpha:   0.28,
		grainAlpha: 0.06,
		dotStep:    5,
		dotRadius:  1.05,
	}
}

func risoPaletteChristmas(dark bool) risoPalette {
	if dark {
		return risoPalette{
			paper:      risoCharcoal,
			ink:        risoCream,
			red:        risoHollyRed,
			lime:       risoPineGreen,
			cobalt:     risoEvergreen,
			cream:      risoCream,
			texture:    risoCream,
			dotAlpha:   0.28,
			grainAlpha: 0.07,
			dotStep:    5,
			dotRadius:  1.05,
		}
	}
	return risoPalette{
		paper:      risoWarmPaper,
		ink:        risoCharcoal,
		red:        risoHollyRed,
		lime:       risoPineGreen,
		cobalt:     risoEvergreen,
		cream:      risoCream,
		texture:    risoCharcoal,
		dotAlpha:   0.32,
		grainAlpha: 0.24,
		dotStep:    5,
		dotRadius:  1.05,
	}
}

func normalizeRisoColor(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case risoColorwayClassic, "original":
		return risoColorwayClassic
	case risoColorwayChristmas, "classic-christmas", "xmas", "noel":
		return risoColorwayChristmas
	case risoColorwayCobalt, "blue":
		return risoColorwayCobalt
	case risoColorwayTomato, "red":
		return risoColorwayTomato
	default:
		return risoColorwayChristmas
	}
}

func normalizeStoredRisoColor(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case risoColorwayClassic, "original":
		return risoColorwayClassic
	case risoColorwayChristmas, "classic-christmas", "xmas", "noel":
		return risoColorwayChristmas
	case risoColorwayCobalt, "blue":
		return risoColorwayCobalt
	case risoColorwayTomato, "red":
		return risoColorwayTomato
	default:
		return ""
	}
}

func risoFacePalette(dark bool, colorway string, phase risoPhase) (risoPalette, int) {
	colorway = normalizeRisoColor(colorway)
	if phase == risoPhaseChristmasDay {
		pal := risoPaletteFor(dark)
		switch colorway {
		case risoColorwayClassic:
			pal.red, pal.lime = risoLime, risoRed
		case risoColorwayChristmas:
			pal.red, pal.lime, pal.cobalt = risoPineGreen, risoHollyRed, risoEvergreen
		case risoColorwayCobalt:
			pal.red, pal.cobalt = risoCobalt, risoRed
		case risoColorwayTomato:
		}
		if dark {
			return pal, 1
		}
		return pal, 0
	}
	switch colorway {
	case risoColorwayChristmas:
		if dark {
			return risoPaletteChristmas(true), 1
		}
		return risoPaletteChristmas(false), 4
	case risoColorwayCobalt:
		if dark {
			return risoPaletteCobalt(true), 1
		}
		return risoPaletteCobalt(false), 2
	case risoColorwayTomato:
		if dark {
			return risoPaletteTomato(true), 1
		}
		return risoPaletteTomato(false), 3
	default:
		if dark {
			return risoPaletteFor(true), 1
		}
		return risoPaletteFor(false), 0
	}
}

func (w *widget) setRisoColor(spec string) {
	spec = normalizeRisoColor(spec)
	if w.risoColor == spec {
		return
	}
	w.risoColor = spec
	w.rememberLook()
	w.notifyChanged()
}

type risoTexture struct {
	grain *ui.Bitmap
	dots  *ui.Bitmap
}

var risoTextures = [5]risoTexture{
	risoBuildTextureFor(risoPaletteFor(false)),
	risoBuildTextureFor(risoPaletteFor(true)),
	risoBuildTextureFor(risoPaletteCobalt(false)),
	risoBuildTextureFor(risoPaletteTomato(false)),
	risoBuildTextureFor(risoPaletteChristmas(false)),
}

func risoOverlay(dark bool) risoTexture {
	if dark {
		return risoTextures[1]
	}
	return risoTextures[0]
}

func risoOverlayFor(id int) risoTexture {
	if id < 0 || id >= len(risoTextures) {
		return risoTextures[0]
	}
	return risoTextures[id]
}

func risoBuildTextureFor(pal risoPalette) risoTexture {
	blob := risoBlobPolygon()
	grain := image.NewRGBA(image.Rect(0, 0, risoTextureSize, risoTextureSize))
	dots := image.NewRGBA(image.Rect(0, 0, risoTextureSize, risoTextureSize))
	for y := range risoTextureSize {
		for x := range risoTextureSize {
			v := risoNoise(x, y)
			risoPutInk(grain, x, y, pal.texture, pal.grainAlpha*v*v)
			px, py := float32(x)+0.5, float32(y)+0.5
			if risoInDotRegion(px, py, blob) {
				risoPutInk(dots, x, y, pal.texture, pal.dotAlpha*risoDotCoverage(pal, px, py))
			}
		}
	}
	return risoTexture{grain: ui.NewBitmap(grain), dots: ui.NewBitmap(dots)}
}

func risoPutInk(img *image.RGBA, x, y int, c ui.Color, alpha float32) {
	if alpha < 0.002 {
		return
	}
	i := img.PixOffset(x, y)
	img.Pix[i+0] = uint8(math.Round(float64(float32(c.R) * alpha)))
	img.Pix[i+1] = uint8(math.Round(float64(float32(c.G) * alpha)))
	img.Pix[i+2] = uint8(math.Round(float64(float32(c.B) * alpha)))
	img.Pix[i+3] = uint8(math.Round(float64(alpha * 255)))
}

func risoNoise(x, y int) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + 0x9e3779b9
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float32(h&0xffff) / 65535
}

func risoInDotRegion(x, y float32, blob [][2]float32) bool {
	dx, dy := x-575, y-95
	if dx*dx+dy*dy <= 175*175 {
		return true
	}
	if x < -95 || x > 335 || y < 415 || y > 645 {
		return false
	}
	return risoPointInPolygon(x, y, blob)
}

func risoDotCoverage(pal risoPalette, x, y float32) float32 {
	step := pal.dotStep
	ox := step * 0.32
	dx := x - (ox + step*float32(math.Floor(float64((x-ox)/step))))
	dy := y - (ox + step*float32(math.Floor(float64((y-ox)/step))))
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	return min(max(pal.dotRadius+0.5-dist, 0), 1)
}

func risoPointInPolygon(x, y float32, poly [][2]float32) bool {
	inside := false
	j := len(poly) - 1
	for i := range poly {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

func risoBlobCurves() [3][8]float32 {
	return [3][8]float32{
		{-40, 470, 60, 420, 180, 430, 240, 470},
		{240, 470, 330, 530, 210, 640, 80, 630},
		{80, 630, -20, 620, -90, 520, -40, 470},
	}
}

func risoBlobPolygon() [][2]float32 {
	curves := risoBlobCurves()
	out := make([][2]float32, 0, 3*risoBlobSteps)
	for _, c := range curves {
		for i := 1; i <= risoBlobSteps; i++ {
			t := float32(i) / risoBlobSteps
			mt := 1 - t
			x := mt*mt*mt*c[0] + 3*mt*mt*t*c[2] + 3*mt*t*t*c[4] + t*t*t*c[6]
			y := mt*mt*mt*c[1] + 3*mt*mt*t*c[3] + 3*mt*t*t*c[5] + t*t*t*c[7]
			out = append(out, [2]float32{x, y})
		}
	}
	return out
}

type risoPillLayout struct {
	cx, cy, w, h, rot, size, track float32
}

type risoLayout struct {
	rect         ui.Rect
	u            float32
	small        float32
	microAlpha   float32
	ptrX, ptrY   float32
	clusterX     float32
	clusterY     float32
	timeCx       float32
	timeCy       float32
	timeX        float32
	timeBaseline float32
	timeSize     float32
	topMicroX    float32
	topMicroY    float32
	bottomLeftX  float32
	bottomRightX float32
	bottomY      float32
	treeCx       float32
	treeCy       float32
	stickerCx    float32
	stickerCy    float32
	stickerR     float32
	stickerSize  float32
	star1        [3]float32
	star2        [3]float32
	pillBlack    risoPillLayout
	pillLime     risoPillLayout
	bandCx       float32
	bandCy       float32
	bandTop      float32
	bandLeft     float32
	bandW        float32
	bandH        float32
	bandFont     float32
	bandTrack    float32
	bandStar     float32
	bandGap      float32
}

func risoLayoutFor(r ui.Rect) risoLayout {
	u := max(min(r.W, r.H)/risoCanon, 0.001)
	right, bottom := r.X+r.W, r.Y+r.H
	l := risoLayout{
		rect:       r,
		u:          u,
		small:      1 - smoothstep(risoSmallHideStart, risoSmallHideEnd, u),
		timeSize:   risoCountdownMaxSize * u,
		microAlpha: smoothstep(risoMicroFadeStart, risoMicroFadeEnd, u),
	}
	l.clusterY = r.Y + r.H/2 - 80*u
	left := r.X + 38*u
	center := r.X + r.W/2 - 205*u
	wide := smoothstep(risoWideStart, risoWideEnd, (r.W-risoCanon*u)/u)
	grow := smoothstep(risoClusterGrowStart, risoClusterGrowEnd, u)
	l.clusterX = risoLerp(center, left, grow*(1-wide))
	l.timeCx = l.clusterX + 262*u
	l.timeCy = l.clusterY
	l.timeX = l.clusterX
	l.timeBaseline = l.clusterY + 38*u
	l.topMicroX = r.X + 40*u
	l.topMicroY = r.Y + 52*u
	l.bottomY = bottom - 14*u
	l.bottomLeftX = r.X + 40*u
	l.bottomRightX = right - 40*u
	l.treeCx = right - 130*u
	l.treeCy = bottom - 212*u
	l.stickerCx = right - 95*u
	l.stickerCy = r.Y + 120*u
	l.stickerR = max(46*u, 11)
	l.stickerSize = max(26*u, 6.4)
	l.star1 = [3]float32{r.X + 74*u, r.Y + 108*u, 9.1 * u}
	l.star2 = [3]float32{r.X + 132*u, r.Y + 148*u, 6.3 * u}
	l.pillBlack, l.pillLime = risoPillsFor(l)
	l = risoBandLayout(l)
	return l
}

func risoDetailAlpha(u float32) float32 {
	return smoothstep(risoDetailFadeStart, risoDetailFadeEnd, u)
}

func risoLerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

func risoDetailText(l risoLayout) float32 {
	return risoDetailAlpha(l.u)
}

func risoFadePalette(pal risoPalette, alpha float32) risoPalette {
	if alpha >= 1 {
		return pal
	}
	pal.paper = pal.paper.Alpha(alpha)
	pal.ink = pal.ink.Alpha(alpha)
	pal.red = pal.red.Alpha(alpha)
	pal.lime = pal.lime.Alpha(alpha)
	pal.cobalt = pal.cobalt.Alpha(alpha)
	pal.cream = pal.cream.Alpha(alpha)
	pal.texture = pal.texture.Alpha(alpha)
	return pal
}

func risoPillsFor(l risoLayout) (risoPillLayout, risoPillLayout) {
	u := l.u
	blackSize := max(11.5*u, 5.8)
	blackTrack := blackSize * (3.0 / 11.5)
	blackH := max(40*u, blackSize*1.62)
	blackW := max(212*u, risoPillTextWidth(risoBlackPillText, blackSize, blackTrack)+blackSize*2.2)
	black := risoPillLayout{
		cx:    l.clusterX + 4*u + blackW/2,
		cy:    l.clusterY + 78*u + blackH/2,
		w:     blackW,
		h:     blackH,
		rot:   -4,
		size:  blackSize,
		track: blackTrack,
	}
	limeSize := max(11*u, 5.6)
	limeTrack := limeSize * (2.6 / 11)
	limeH := max(38*u, limeSize*1.62)
	limeW := max(176*u, risoPillTextWidth(risoLimePillText, limeSize, limeTrack)+limeSize*2.2)
	stackedX := l.clusterX + 4*u + limeW/2
	fullX := l.clusterX + 318*u
	stackedY := l.clusterY + 78*u + blackH + max(2*u, 1.6) + limeH/2
	fullY := l.clusterY + 124*u
	lime := risoPillLayout{
		cx:    risoLerp(stackedX, fullX, smoothstep(risoPillSlideStart, risoPillSlideEnd, u)),
		cy:    risoLerp(stackedY, fullY, smoothstep(risoPillSlideEnd, risoLimeLiftEnd, u)),
		w:     limeW,
		h:     limeH,
		rot:   5,
		size:  limeSize,
		track: limeTrack,
	}
	return black, lime
}

func risoBandLayout(l risoLayout) risoLayout {
	u := l.u
	font := max(12*u, 6)
	l.bandFont = font
	l.bandTrack = 2.6 * font / 12
	l.bandStar = 6 * font / 12
	l.bandGap = 13 * font / 12
	l.bandH = max(42*u, font*1.85)
	l.bandTop = l.rect.Y + l.rect.H - 38*u - l.bandH
	l.bandCy = l.bandTop + l.bandH/2
	l.bandCx = l.rect.X + l.rect.W/2
	l.bandLeft = l.rect.X - 80*u
	l.bandW = l.rect.W + 160*u
	return l
}

func (l risoLayout) shapePoint(cx, cy float32) (float32, float32) {
	return l.rect.X + cx*l.u, l.rect.Y + l.rect.H - (risoCanon-cy)*l.u
}

func risoPillTextWidth(text string, size, track float32) float32 {
	return risoTextWidth(ui.Span{Text: text, Font: risoSpaceMono, Size: size, Weight: risoBoldWeight, LetterSpacing: track})
}

func risoTargetChristmas(now time.Time) time.Time {
	loc, year := now.Location(), now.Year()
	target := time.Date(year, time.December, 25, 0, 0, 0, 0, loc)
	if !now.Before(target) {
		target = time.Date(year+1, time.December, 25, 0, 0, 0, 0, loc)
	}
	return target
}

func risoPhaseFor(now time.Time) risoPhase {
	loc := now.Location()
	start := time.Date(now.Year(), time.December, 25, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 1)
	if !now.Before(start) && now.Before(end) {
		return risoPhaseChristmasDay
	}
	if !now.Before(end) && now.Before(end.AddDate(0, 0, 1)) {
		return risoPhaseAfterglow
	}
	if risoTargetChristmas(now).Sub(now) <= 12*time.Hour {
		return risoPhaseFinalHours
	}
	return risoPhaseCountdown
}

func risoPhaseAt(now time.Time) risoPhase {
	if phase, ok := devRisoPhaseOverride(); ok {
		return phase
	}
	return risoPhaseFor(now)
}

func risoCountdownDays(now time.Time) int {
	remaining := risoTargetChristmas(now).Sub(now)
	if remaining < 0 {
		remaining = 0
	}
	return int(math.Ceil(remaining.Hours() / 24))
}

func risoCountdownText(now time.Time, phase risoPhase) string {
	if phase == risoPhaseFinalHours {
		remaining := risoTargetChristmas(now).Sub(now)
		if remaining < 0 {
			remaining = 0
		}
		total := int64(remaining / time.Second)
		return fmt.Sprintf("%02d:%02d:%02d", total/3600, (total%3600)/60, total%60)
	}
	return strconv.Itoa(risoCountdownDays(now))
}

func risoDaysUntilNextChristmas(now time.Time) int {
	target := risoTargetChristmas(now)
	year, month, day := now.Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	christmas := time.Date(target.Year(), time.December, 25, 0, 0, 0, 0, time.UTC)
	return int(christmas.Sub(today) / (24 * time.Hour))
}

func risoDateText(now time.Time) string {
	return strings.ToUpper(now.Format("Mon · Jan 02 · 2006"))
}

func risoClockSeconds(now time.Time) float64 {
	return float64(now.Unix()) + float64(now.Nanosecond())/1e9
}

func risoRegistrationOffset(now time.Time, t float64, phase risoPhase) (float32, float32) {
	ox := float32(8 + 4.5*math.Sin(t*0.9))
	oy := float32(6 + 3.2*math.Cos(t*0.7))
	since := time.Duration(now.Second())*time.Second + time.Duration(now.Nanosecond())
	if since < risoStampTime {
		ox += 6 * (1 - float32(since)/float32(risoStampTime))
	}
	switch phase {
	case risoPhaseFinalHours:
		ox, oy = ox*1.18, oy*1.18
	case risoPhaseChristmasDay:
		ox, oy = ox*1.5, oy*1.5
	case risoPhaseCountdown, risoPhaseAfterglow:
	}
	return ox, oy
}

func risoFitTextSize(text string, maxW, maxSize float32) float32 {
	probe := ui.Span{Text: text, Font: risoBricolage, Size: 164, Weight: risoHeavyWeight, LetterSpacing: -5}
	width := risoTextWidth(probe)
	if width <= 0 {
		return maxSize
	}
	return min(maxSize, 164*maxW/width)
}

func risoTreeRotation(t float64) float32 {
	return float32(1.2 + 2.4*math.Sin(t*0.8))
}

func risoText(p *ui.Painter, x, baseline float32, span ui.Span) float32 {
	layout := shapedSpan(span)
	w, _ := layout.Size()
	base := float32(0)
	if lines := layout.Lines(); len(lines) > 0 {
		base = lines[0].Baseline
	}
	p.TextLayout(layout, x, baseline-base, span.Color)
	return w
}

func risoTextWidth(span ui.Span) float32 {
	w, _ := shapedSpan(span).Size()
	return w
}

func risoStroke(width float32) float32 {
	return max(width, 0.8)
}

func risoCornerRadius(r ui.Rect) float32 {
	return min(max(min(r.W, r.H)*risoCornerScale, radiusTile), radiusWindow)
}

func risoRedPath(l risoLayout) *ui.Path {
	var path ui.Path
	right := l.rect.X + l.rect.W
	path.Circle(right-25*l.u, l.rect.Y+95*l.u, 175*l.u)
	return &path
}

func risoBlobPath(l risoLayout) *ui.Path {
	curves := risoBlobCurves()
	var path ui.Path
	for i, c := range curves {
		a0, b0 := l.shapePoint(c[0], c[1])
		if i == 0 {
			path.MoveTo(a0, b0)
		}
		a1, b1 := l.shapePoint(c[2], c[3])
		a2, b2 := l.shapePoint(c[4], c[5])
		a3, b3 := l.shapePoint(c[6], c[7])
		path.CubeTo(a1, b1, a2, b2, a3, b3)
	}
	path.Close()
	return &path
}

func risoStar4Path(cx, cy, outer, inner, rot float32) *ui.Path {
	var path ui.Path
	for i := range 8 {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		a := float64(rot-90+float32(i)*45) * math.Pi / 180
		x := cx + r*float32(math.Cos(a))
		y := cy + r*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}

func risoStar8Path(cx, cy, outer, inner, rot float32) *ui.Path {
	var path ui.Path
	for i := range 16 {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		a := float64(rot-90+float32(i)*22.5) * math.Pi / 180
		x := cx + r*float32(math.Cos(a))
		y := cy + r*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}

func risoSparklePath(cx, cy, r float32) *ui.Path {
	k := r / 70
	var path ui.Path
	path.MoveTo(cx, cy-70*k)
	path.CubeTo(cx+8*k, cy-18*k, cx+18*k, cy-8*k, cx+70*k, cy)
	path.CubeTo(cx+18*k, cy+8*k, cx+8*k, cy+18*k, cx, cy+70*k)
	path.CubeTo(cx-8*k, cy+18*k, cx-18*k, cy+8*k, cx-70*k, cy)
	path.CubeTo(cx-18*k, cy-8*k, cx-8*k, cy-18*k, cx, cy-70*k)
	path.Close()
	return &path
}

func drawRisoFace(p *ui.Painter, r ui.Rect, now time.Time, dark bool, colorway string, pointer risoPointer) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	phase := risoPhaseAt(now)
	pal, texID := risoFacePalette(dark, colorway, phase)
	l := risoLayoutFor(r)
	l.ptrX = min(max(pointer.x, -1), 1)
	l.ptrY = min(max(pointer.y, -1), 1)
	t := risoClockSeconds(now)
	p.Clip(r, risoCornerRadius(r), func() {
		drawRisoArt(p, l, pal, now, texID, phase, t)
	})
}

func drawRisoArt(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, texID int, phase risoPhase, t float64) {
	u := l.u
	pu := max(u, risoParallaxMinUnit)
	backDX, backDY := -6*pu*l.ptrX, -4*pu*l.ptrY
	midDX, midDY := 4*pu*l.ptrX, 2.8*pu*l.ptrY
	frontDX, frontDY := 10*pu*l.ptrX, 7*pu*l.ptrY
	shift := func(dx, dy float32, fn func()) {
		if dx == 0 && dy == 0 {
			fn()
			return
		}
		p.Transform(ui.Translation(dx, dy), 0, 0, fn)
	}
	festive := phase == risoPhaseChristmasDay
	p.Fill(l.rect, pal.paper, 0)
	shift(backDX, backDY, func() {
		drawRisoBackdrop(p, l, pal)
	})
	drawRisoTexture(p, l, texID)
	shift(midDX, midDY, func() {
		drawRisoSnow(p, l, pal, t, festive)
		drawRisoConfetti(p, l, pal, t)
		if festive {
			drawRisoConfetti(p, l, pal, t+6)
		}
	})
	shift(frontDX, frontDY, func() {
		drawRisoMicroTop(p, l, pal, phase)
		drawRisoTime(p, l, pal, now, phase, t)
		drawRisoTree(p, l, pal, t, festive)
		drawRisoDecor(p, l, pal)
		drawRisoSticker(p, l, pal, t)
		drawRisoPills(p, l, pal, t)
	})
	shift(midDX*0.75, midDY*0.75, func() {
		drawRisoBand(p, l, pal, t)
	})
	shift(frontDX, frontDY, func() {
		drawRisoMicroBottom(p, l, pal, now)
	})
}

func drawRisoBackdrop(p *ui.Painter, l risoLayout, pal risoPalette) {
	p.FillPath(risoRedPath(l), pal.red)
	p.FillPath(risoBlobPath(l), pal.lime)
}

func drawRisoTexture(p *ui.Painter, l risoLayout, texID int) {
	tex := risoOverlayFor(texID)
	p.ImageRegion(tex.grain, ui.Rect{}, l.rect, ui.ImageOptions{})
	u := l.u
	right, bottom := l.rect.X+l.rect.W, l.rect.Y+l.rect.H
	redDst := ui.Rect{X: right - risoCanon*u, Y: l.rect.Y, W: risoCanon * u, H: risoCanon * u}
	blobDst := ui.Rect{X: l.rect.X, Y: bottom - risoCanon*u, W: risoCanon * u, H: risoCanon * u}
	dots := func() {
		p.ClipPath(risoRedPath(l), func() {
			p.ImageRegion(tex.dots, ui.Rect{}, redDst, ui.ImageOptions{})
		})
		p.ClipPath(risoBlobPath(l), func() {
			p.ImageRegion(tex.dots, ui.Rect{}, blobDst, ui.ImageOptions{})
		})
	}
	pu := max(u, risoParallaxMinUnit)
	dx, dy := -6*pu*l.ptrX, -4*pu*l.ptrY
	if dx == 0 && dy == 0 {
		dots()
		return
	}
	p.Transform(ui.Translation(dx, dy), 0, 0, dots)
}

func drawRisoTime(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, phase risoPhase, t float64) {
	if phase == risoPhaseChristmasDay || phase == risoPhaseAfterglow {
		drawRisoHeadline(p, l, pal, now, phase, t)
		return
	}
	if phase == risoPhaseCountdown {
		drawRisoDaysCountdown(p, l, pal, now, phase, t)
		return
	}
	text := risoCountdownText(now, phase)
	maxSize := float32(risoCountdownMaxSize) * l.u
	maxW := float32(risoCountdownMaxWidth) * l.u
	if phase == risoPhaseFinalHours {
		maxSize = risoFinalMaxSize * l.u
		maxW = risoFinalMaxWidth * l.u
	}
	if l.small > 0 {
		maxW = risoLerp(maxW, 0.84*l.rect.W/l.u, l.small)
		maxSize = risoLerp(maxSize, 220*l.u, l.small)
	}
	size := risoFitTextSize(text, maxW, maxSize)
	span := ui.Span{Text: text, Font: risoBricolage, Size: size, Weight: risoHeavyWeight, LetterSpacing: -5 * size / 164}
	width := risoTextWidth(span)
	x := risoLerp(l.timeX, l.rect.X+l.rect.W/2-width/2, l.small)
	baseline := risoLerp(l.timeBaseline, l.rect.Y+l.rect.H*0.45+0.36*size, l.small)
	pivotX := risoLerp(l.timeCx, l.rect.X+l.rect.W/2, l.small)
	pivotY := risoLerp(l.timeCy, baseline-0.36*size, l.small)
	ox, oy := risoRegistrationOffset(now, t, phase)
	p.Transform(ui.Rotation(-3), pivotX, pivotY, func() {
		red := span
		red.Color = pal.red
		risoText(p, x+ox*l.u, baseline+oy*l.u, red)
		ink := red
		ink.Color = pal.ink
		risoText(p, x, baseline, ink)
		drawRisoSquiggle(p, l, pal)
	})
}

func drawRisoDaysCountdown(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, phase risoPhase, t float64) {
	days := risoCountdownDays(now)
	if days < 0 {
		days = 0
	}
	text := strconv.Itoa(days)
	unit := "DAYS"
	if days == 1 {
		unit = "DAY"
	}
	maxSize := float32(risoCountdownMaxSize+88) * l.u
	maxW := float32(risoCountdownMaxWidth) * l.u
	if l.small > 0 {
		maxW = risoLerp(maxW, 0.84*l.rect.W/l.u, l.small)
		maxSize = risoLerp(maxSize, 300*l.u, l.small)
	}
	const labelScale = 0.17
	const labelTrack = 0.24
	const labelGap = 0.10
	numberProbe := ui.Span{Text: text, Font: risoBricolage, Size: 164, Weight: risoHeavyWeight, LetterSpacing: -5}
	labelProbe := ui.Span{Text: unit, Font: risoSpaceMono, Size: 164 * labelScale, Weight: risoBoldWeight, LetterSpacing: 164 * labelScale * labelTrack}
	combined := risoTextWidth(numberProbe) + 164*labelGap + risoTextWidth(labelProbe)
	size := min(maxSize, 164*maxW/combined)
	numberSpan := ui.Span{Text: text, Font: risoBricolage, Size: size, Weight: risoHeavyWeight, LetterSpacing: -5 * size / 164}
	labelSize := size * labelScale
	labelSpan := ui.Span{Text: unit, Font: risoSpaceMono, Size: labelSize, Weight: risoBoldWeight, LetterSpacing: labelSize * labelTrack}
	numberW := risoTextWidth(numberSpan)
	labelW := risoTextWidth(labelSpan)
	gap := size * labelGap
	total := numberW + gap + labelW
	x := risoLerp(l.timeX, l.rect.X+l.rect.W/2-total/2, l.small)
	baseline := risoLerp(l.timeBaseline, l.rect.Y+l.rect.H*0.45+0.36*size, l.small)
	pivotX := risoLerp(l.timeCx, l.rect.X+l.rect.W/2, l.small)
	pivotY := risoLerp(l.timeCy, baseline-0.36*size, l.small)
	ox, oy := risoRegistrationOffset(now, t, phase)
	p.Transform(ui.Rotation(-3), pivotX, pivotY, func() {
		draw := func(span ui.Span, sx float32) {
			red := span
			red.Color = pal.red
			risoText(p, sx+ox*l.u, baseline+oy*l.u, red)
			ink := red
			ink.Color = pal.ink
			risoText(p, sx, baseline, ink)
		}
		draw(numberSpan, x)
		draw(labelSpan, x+numberW+gap)
		drawRisoSquiggle(p, l, pal)
	})
}

func drawRisoHeadline(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, phase risoPhase, t float64) {
	lines := [2]string{"MERRY", "CHRISTMAS"}
	sizes := [2]float32{risoHeadlineLine1Size * l.u, risoHeadlineLine2Size * l.u}
	if phase == risoPhaseAfterglow {
		lines[0] = "SEE YOU"
		lines[1] = fmt.Sprintf("IN %d DAYS", risoDaysUntilNextChristmas(now))
		sizes[0] = risoAfterglowLine1Size * l.u
		sizes[1] = risoAfterglowLine2Size * l.u
	}
	maxW := float32(risoHeadlineMaxWidth) * l.u
	if l.small > 0 {
		maxW = risoLerp(maxW, 0.84*l.rect.W/l.u, l.small)
		sizes[0] = risoLerp(sizes[0], 150*l.u, l.small)
		sizes[1] = risoLerp(sizes[1], 120*l.u, l.small)
	}
	var spans [2]ui.Span
	var widths, xs, baselines [2]float32
	for i, line := range lines {
		sizes[i] = risoFitTextSize(line, maxW, sizes[i])
		spans[i] = ui.Span{Text: line, Font: risoBricolage, Size: sizes[i], Weight: risoHeavyWeight, LetterSpacing: -5 * sizes[i] / 164}
		widths[i] = risoTextWidth(spans[i])
		xs[i] = risoLerp(l.timeX, l.rect.X+l.rect.W/2-widths[i]/2, l.small)
	}
	normalBase := [2]float32{l.clusterY + 6*l.u, l.clusterY + 64*l.u}
	cap1, cap2 := 0.72*sizes[0], 0.72*sizes[1]
	gap := 0.08 * sizes[1]
	total := cap1 + gap + cap2
	top := l.rect.Y + l.rect.H*0.45 - total/2
	smallBase := [2]float32{top + cap1, top + cap1 + gap + cap2}
	for i := range baselines {
		baselines[i] = risoLerp(normalBase[i], smallBase[i], l.small)
	}
	pivotX := risoLerp(l.timeCx, l.rect.X+l.rect.W/2, l.small)
	pivotY := risoLerp(l.timeCy, l.rect.Y+l.rect.H*0.45, l.small)
	ox, oy := risoRegistrationOffset(now, t, phase)
	p.Transform(ui.Rotation(-3), pivotX, pivotY, func() {
		for i, span := range spans {
			red := span
			red.Color = pal.red
			risoText(p, xs[i]+ox*l.u, baselines[i]+oy*l.u, red)
			ink := red
			ink.Color = pal.ink
			risoText(p, xs[i], baselines[i], ink)
		}
	})
}

func drawRisoSquiggle(p *ui.Painter, l risoLayout, pal risoPalette) {
	alpha := risoDetailText(l)
	if alpha <= 0.001 {
		return
	}
	x0 := l.clusterX + 6*l.u
	y := l.clusterY + 66*l.u
	var path ui.Path
	path.MoveTo(x0, y)
	for i := range 5 {
		cx := x0 + (26+52*float32(i))*l.u
		cy := y - 14*l.u
		if i%2 == 1 {
			cy = y + 14*l.u
		}
		path.QuadTo(cx, cy, x0+(52+52*float32(i))*l.u, y)
	}
	p.StrokePath(&path, max(4.5*l.u, 1.0), pal.cobalt.Alpha(alpha))
}

func risoIssueTextFor(phase risoPhase) string {
	switch phase {
	case risoPhaseChristmasDay:
		return "GLOBAL CLOCK — MERRY CHRISTMAS"
	case risoPhaseAfterglow:
		return "GLOBAL CLOCK — SEE YOU NEXT YEAR"
	case risoPhaseCountdown, risoPhaseFinalHours:
		return risoIssueText
	}
	return risoIssueText
}

func drawRisoMicroTop(p *ui.Painter, l risoLayout, pal risoPalette, phase risoPhase) {
	if l.microAlpha <= 0.001 {
		return
	}
	risoText(p, l.topMicroX, l.topMicroY, ui.Span{Text: risoIssueTextFor(phase), Font: risoSpaceMono, Size: 11 * l.u, Weight: risoBoldWeight, Color: pal.ink.Alpha(l.microAlpha), LetterSpacing: 2.6 * l.u})
}

func drawRisoMicroBottom(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time) {
	if l.microAlpha <= 0.001 {
		return
	}
	size, track := 10*l.u, 2.6*l.u
	risoText(p, l.bottomLeftX, l.bottomY, ui.Span{Text: risoDateText(now), Font: risoSpaceMono, Size: size, Color: pal.ink.Alpha(l.microAlpha), LetterSpacing: track})
	mark := ui.Span{Text: risoPaperMark, Font: risoSpaceMono, Size: size, Color: pal.ink.Alpha(l.microAlpha), LetterSpacing: track}
	risoText(p, l.bottomRightX-risoTextWidth(mark), l.bottomY, mark)
}

func drawRisoTree(p *ui.Painter, l risoLayout, pal risoPalette, t float64, festive bool) {
	alpha := risoDetailText(l)
	if alpha <= 0.001 {
		return
	}
	pal = risoFadePalette(pal, alpha)
	u := l.u
	stroke := risoStroke(3 * u)
	tiers := [3][8]float32{
		{0, -88, 34, -28, 0, -42, -34, -28},
		{0, -36, 54, 36, 0, 22, -54, 36},
		{0, 16, 74, 102, 0, 88, -74, 102},
	}
	colors := [3]ui.Color{pal.red, pal.lime, pal.cobalt}
	pivotY := l.treeCy + 108*u
	p.Transform(ui.Rotation(risoTreeRotation(t)), l.treeCx, pivotY, func() {
		for i, q := range tiers {
			var path ui.Path
			path.MoveTo(l.treeCx+q[0]*u, l.treeCy+q[1]*u)
			path.LineTo(l.treeCx+q[2]*u, l.treeCy+q[3]*u)
			path.LineTo(l.treeCx+q[4]*u, l.treeCy+q[5]*u)
			path.LineTo(l.treeCx+q[6]*u, l.treeCy+q[7]*u)
			path.Close()
			p.FillPath(&path, colors[i])
			p.StrokePath(&path, stroke, pal.ink)
		}
		trunk := ui.Rect{X: l.treeCx - 11*u, Y: l.treeCy + 96*u, W: 22 * u, H: 34 * u}
		p.Fill(trunk, pal.ink, 4*u)
		starX, starY := l.treeCx, l.treeCy-98*u
		rot := float32(math.Mod(10+14*t, 360))
		if festive {
			drawRisoStarRays(p, starX, starY, rot, t, u, pal)
		}
		starStroke := risoStroke(2.4 * u)
		p.Transform(ui.Rotation(rot), starX, starY, func() {
			star := risoStar8Path(starX, starY, 26*u, 17.4*u, 0)
			p.FillPath(star, pal.paper)
			p.StrokePath(star, starStroke, pal.ink)
		})
	})
}

func drawRisoStarRays(p *ui.Painter, cx, cy, rot float32, t float64, u float32, pal risoPalette) {
	for i := range 12 {
		angle := float64(rot*0.35+float32(i)*30) * math.Pi / 180
		inner := 31 * u
		outer := (42 + 5*float32(math.Sin(t*4+float64(i)*0.9))) * u
		dx, dy := float32(math.Cos(angle)), float32(math.Sin(angle))
		col := pal.ink
		if i%2 == 1 {
			col = pal.cobalt
		}
		p.StrokePolyline([][2]float32{{cx + inner*dx, cy + inner*dy}, {cx + outer*dx, cy + outer*dy}}, risoStroke(2.2*u), col)
	}
}

func drawRisoDecor(p *ui.Painter, l risoLayout, pal risoPalette) {
	alpha := risoDetailText(l)
	if alpha <= 0.001 {
		return
	}
	for _, s := range [2][3]float32{l.star1, l.star2} {
		p.FillPath(risoSparklePath(s[0], s[1], s[2]), pal.ink.Alpha(0.85*alpha))
	}
}

func drawRisoSticker(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	alpha := risoDetailText(l)
	if alpha <= 0.001 {
		return
	}
	pal = risoFadePalette(pal, alpha)
	rot := float32(8 + 4.2*math.Sin(t*0.7))
	cy := l.stickerCy + 4.5*l.u*float32(math.Sin(t*0.75+0.8))
	pulse := 1 + 0.04*float32(math.Sin(t*0.9+0.3))
	r := l.stickerR * pulse
	size := l.stickerSize * pulse
	stroke := risoStroke(2.4 * l.u)
	p.Transform(ui.Rotation(rot), l.stickerCx, cy, func() {
		star := risoStar8Path(l.stickerCx, cy, r, r*0.6739, 0)
		p.FillPath(star, pal.paper)
		p.StrokePath(star, stroke, pal.ink)
		span := ui.Span{Text: risoStickerText, Font: risoUnbounded, Size: size, Weight: risoHeavyWeight, Color: pal.ink}
		w := risoTextWidth(span)
		risoText(p, l.stickerCx-w/2, cy+0.385*size, span)
	})
}

func risoColorLuminance(c ui.Color) float32 {
	channel := func(v uint8) float32 {
		x := float32(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return float32(math.Pow(float64((x+0.055)/1.055), 2.4))
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func drawRisoPills(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	alpha := risoDetailText(l)
	if alpha <= 0.001 {
		return
	}
	blackFloat := float32(3.0 * math.Sin(t*0.55))
	drawRisoPill(p, l, l.pillBlack, risoBlackPillText, blackFloat, pal.ink.Alpha(alpha), pal.paper.Alpha(alpha), ui.Transparent, 0)
	limeFloat := float32(3.0 * math.Sin(t*0.55+0.35))
	stroke := risoStroke(2 * l.u)
	limeInk := risoCharcoal.Alpha(alpha)
	if risoColorLuminance(pal.lime) < 0.20 {
		limeInk = pal.cream.Alpha(alpha)
	}
	drawRisoPill(p, l, l.pillLime, risoLimePillText, limeFloat, pal.lime.Alpha(alpha), limeInk, limeInk, stroke)
}

func drawRisoPill(p *ui.Painter, l risoLayout, pill risoPillLayout, text string, floatY float32, fill, textColor, stroke ui.Color, strokeW float32) {
	cy := pill.cy + floatY*l.u
	p.Transform(ui.Rotation(pill.rot), pill.cx, cy, func() {
		rect := ui.Rect{X: pill.cx - pill.w/2, Y: cy - pill.h/2, W: pill.w, H: pill.h}
		radius := pill.h / 2
		p.Fill(rect, fill, radius)
		if stroke.A > 0 && strokeW > 0 {
			p.Stroke(rect, stroke, radius, strokeW)
		}
		span := ui.Span{Text: text, Font: risoSpaceMono, Size: pill.size, Weight: risoBoldWeight, Color: textColor, LetterSpacing: pill.track}
		w := risoTextWidth(span)
		risoText(p, pill.cx-w/2, cy+0.36*pill.size, span)
	})
}

func drawRisoBand(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	p.Transform(ui.Rotation(-2.5), l.bandCx, l.bandCy, func() {
		var clip ui.Path
		clip.MoveTo(l.bandLeft, l.bandTop)
		clip.LineTo(l.bandLeft+l.bandW, l.bandTop)
		clip.LineTo(l.bandLeft+l.bandW, l.bandTop+l.bandH)
		clip.LineTo(l.bandLeft, l.bandTop+l.bandH)
		clip.Close()
		p.ClipPath(&clip, func() {
			p.FillPath(&clip, pal.cobalt)
			drawRisoMarquee(p, l, pal, t)
		})
	})
}

func drawRisoMarquee(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	var spans [3]ui.Span
	var widths [3]float32
	cycle := float32(0)
	for i, phrase := range risoMarqueePhrases {
		spans[i] = ui.Span{Text: phrase, Font: risoSpaceMono, Size: l.bandFont, Weight: risoBoldWeight, Color: pal.cream, LetterSpacing: l.bandTrack}
		widths[i] = risoTextWidth(spans[i])
		cycle += widths[i] + 2*l.bandGap + 2*l.bandStar
	}
	if cycle <= 0 {
		return
	}
	scroll := float32(math.Mod(t*risoScrollRate*float64(l.u), float64(cycle)))
	if scroll < 0 {
		scroll += cycle
	}
	baseline := l.bandCy + 0.38*l.bandFont
	starY := l.bandCy + 0.02*l.bandFont
	end := l.bandLeft + l.bandW
	for pen := l.bandLeft - scroll; pen < end; pen += cycle {
		x := pen
		for i, span := range spans {
			risoText(p, x, baseline, span)
			x += widths[i] + l.bandGap
			p.FillPath(risoStar4Path(x+l.bandStar, starY, l.bandStar, l.bandStar*0.34, 0), pal.cream)
			x += 2*l.bandStar + l.bandGap
		}
	}
}

const (
	risoPieceStar = iota
	risoPieceCircle
	risoPiecePlus
	risoPieceSquare
)

const (
	risoColorRed = iota
	risoColorLime
	risoColorCobalt
	risoColorInk
)

type risoConfettiSpec struct {
	x0, x1     float32
	y0, y1     float32
	dur, begin float32
	kind       int
	color      int
	size       float32
	rot        float32
	stroke     float32
}

var risoConfettiSpecs = [7]risoConfettiSpec{
	{96, 104, -40, 650, 19, -3, risoPieceStar, risoColorRed, 10, 16, 0},
	{536, 520, -30, 650, 23, -11, risoPieceCircle, risoColorCobalt, 5, 0, 0},
	{336, 352, -50, 660, 27, -17, risoPiecePlus, risoColorInk, 7, 0, 3},
	{392, 380, -30, 650, 21, -8, risoPieceSquare, risoColorLime, 6, 24, 2},
	{52, 40, -20, 650, 25, -14, risoPieceStar, risoColorCobalt, 9, -12, 0},
	{300, 290, -20, 650, 29, -21, risoPieceCircle, risoColorRed, 4, 0, 0},
	{560, 574, -40, 650, 17, -6, risoPiecePlus, risoColorRed, 6, 0, 2.6},
}

func risoConfettiColor(pal risoPalette, idx int) ui.Color {
	switch idx {
	case risoColorRed:
		return pal.red
	case risoColorLime:
		return pal.lime
	case risoColorCobalt:
		return pal.cobalt
	default:
		return pal.ink
	}
}

func risoConfettiProgress(spec risoConfettiSpec, t float64) float32 {
	p := math.Mod((t-float64(spec.begin))/float64(spec.dur), 1)
	if p < 0 {
		p++
	}
	return float32(p)
}

func risoConfettiVisibility(idx int, u float32) float32 {
	if idx < risoConfettiBaseCount {
		return 1
	}
	start := 0.20 + float32(idx-risoConfettiBaseCount)*0.03
	return smoothstep(start, start+0.12, u)
}

func drawRisoConfetti(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	alpha := risoLerp(0.5, 0.88, smoothstep(0.15, 0.45, l.u))
	scale := max(l.u, 0.25)
	for i := range risoConfettiSpecs {
		vis := risoConfettiVisibility(i, l.u)
		if vis <= 0.001 {
			continue
		}
		spec := risoConfettiSpecs[i]
		prog := risoConfettiProgress(spec, t)
		cx := l.rect.X + (spec.x0+(spec.x1-spec.x0)*prog)/risoCanon*l.rect.W
		cy := l.rect.Y + (spec.y0+(spec.y1-spec.y0)*prog)*l.u
		risoDrawConfetti(p, spec, cx, cy, scale, pal, alpha*vis)
	}
}

func risoDrawConfetti(p *ui.Painter, spec risoConfettiSpec, cx, cy, scale float32, pal risoPalette, alpha float32) {
	col := risoConfettiColor(pal, spec.color).Alpha(alpha)
	switch spec.kind {
	case risoPieceStar:
		r := spec.size * scale
		p.FillPath(risoStar4Path(cx, cy, r, r*0.24, spec.rot), col)
	case risoPieceCircle:
		var path ui.Path
		path.Circle(cx, cy, max(spec.size*scale, 1))
		p.FillPath(&path, col)
	case risoPiecePlus:
		reach := spec.size * scale
		w := max(spec.stroke*scale, 0.8)
		p.StrokePolyline([][2]float32{{cx - reach, cy}, {cx + reach, cy}}, w, col)
		p.StrokePolyline([][2]float32{{cx, cy - reach}, {cx, cy + reach}}, w, col)
	default:
		risoDrawConfettiSquare(p, spec, cx, cy, scale, pal, col, alpha)
	}
}

func risoDrawConfettiSquare(p *ui.Painter, spec risoConfettiSpec, cx, cy, scale float32, pal risoPalette, col ui.Color, alpha float32) {
	half := spec.size * scale
	a := float64(spec.rot) * math.Pi / 180
	ca, sa := float32(math.Cos(a)), float32(math.Sin(a))
	var path ui.Path
	for i := range 4 {
		lx, ly := half, half
		if i == 1 || i == 2 {
			lx = -half
		}
		if i >= 2 {
			ly = -half
		}
		x := cx + lx*ca - ly*sa
		y := cy + lx*sa + ly*ca
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	p.FillPath(&path, col)
	p.StrokePath(&path, max(spec.stroke*scale, 0.8), pal.ink.Alpha(alpha))
}

type risoSnowSpec struct {
	x, r       float32
	dur, begin float32
	sway       float32
	swayRate   float32
	phase      float32
	alpha      float32
	crystal    bool
}

var risoSnowSpecs = [28]risoSnowSpec{
	{48, 3.6, 19, -4, 20, 0.8, 0.3, 0.86, false},
	{112, 2.5, 15, -11, 12, 1.1, 2.1, 0.78, false},
	{168, 4.8, 24, -19, 26, 0.6, 4.0, 0.92, false},
	{228, 2.3, 16, -7, 11, 0.95, 1.2, 0.75, false},
	{286, 5.6, 27, -23, 28, 0.55, 3.3, 0.94, false},
	{342, 2.8, 14, -2, 10, 1.25, 5.2, 0.8, false},
	{400, 4.2, 22, -15, 22, 0.75, 1.9, 0.88, false},
	{458, 2.4, 17, -9, 11, 0.9, 0.7, 0.76, false},
	{518, 5.0, 25, -21, 25, 0.62, 4.6, 0.9, false},
	{570, 2.7, 15, -3, 12, 1.05, 2.8, 0.79, false},
	{76, 4.4, 23, -13, 20, 0.68, 5.7, 0.88, false},
	{140, 2.6, 18, -25, 13, 0.85, 3.9, 0.8, false},
	{198, 3.3, 20, -6, 17, 0.72, 1.5, 0.84, false},
	{254, 5.8, 29, -18, 30, 0.5, 2.6, 0.93, false},
	{314, 2.2, 13, -8, 9, 1.15, 0.9, 0.75, false},
	{372, 4.0, 21, -27, 21, 0.64, 4.8, 0.86, false},
	{430, 2.9, 16, -12, 14, 0.98, 3.1, 0.8, false},
	{486, 4.6, 26, -1, 24, 0.56, 5.4, 0.9, false},
	{542, 2.5, 17, -20, 12, 1.02, 2.2, 0.78, false},
	{574, 3.8, 22, -16, 18, 0.7, 0.5, 0.85, false},
	{92, 8.0, 31, -25, 16, 0.45, 0.2, 0.86, true},
	{160, 9.5, 36, -12, 20, 0.4, 2.4, 0.9, true},
	{232, 7.2, 28, -6, 15, 0.55, 4.9, 0.84, true},
	{298, 8.8, 33, -18, 18, 0.5, 3.8, 0.88, true},
	{364, 6.8, 27, -30, 14, 0.6, 1.6, 0.82, true},
	{428, 9.0, 35, -9, 20, 0.42, 5.3, 0.88, true},
	{494, 7.4, 29, -22, 16, 0.52, 2.9, 0.84, true},
	{548, 8.2, 32, -4, 18, 0.47, 4.2, 0.86, true},
}

func risoSnowProgress(spec risoSnowSpec, t float64) float32 {
	p := math.Mod((t-float64(spec.begin))/float64(spec.dur), 1)
	if p < 0 {
		p++
	}
	return float32(p)
}

func risoSnowVisibility(idx int, u float32) float32 {
	if idx < risoSnowBaseCount {
		return 1
	}
	if idx >= risoSnowDotsCount {
		start := risoSnowCrystalStart + float32(idx-risoSnowDotsCount)*0.015
		return smoothstep(start, start+0.18, u)
	}
	start := 0.18 + float32(idx-risoSnowBaseCount)*0.03
	return smoothstep(start, start+0.12, u)
}

func risoSnowPoint(spec risoSnowSpec, l risoLayout, t float64) (float32, float32) {
	prog := risoSnowProgress(spec, t)
	sway := spec.sway * float32(math.Sin(t*float64(spec.swayRate)+float64(spec.phase)))
	cx := l.rect.X + (spec.x+sway)/risoCanon*l.rect.W
	cy := l.rect.Y + (-30+prog*660)*l.u
	return cx, cy
}

func drawRisoSnow(p *ui.Painter, l risoLayout, pal risoPalette, t float64, festive bool) {
	scale := max(l.u, 0.42)
	baseAlpha := risoLerp(0.78, 1, smoothstep(0.15, 0.42, l.u))
	if festive {
		scale *= 1.12
		baseAlpha = 1
	}
	for i, spec := range risoSnowSpecs {
		vis := risoSnowVisibility(i, l.u)
		if vis <= 0.001 {
			continue
		}
		cx, cy := risoSnowPoint(spec, l, t)
		alpha := spec.alpha * baseAlpha * vis
		if spec.crystal {
			risoDrawSnowCrystal(p, cx, cy, max(spec.r*l.u, 2.0), float32(math.Mod(t*12+float64(spec.phase)*57.3, 360)), pal, alpha)
			continue
		}
		r := max(spec.r*scale, 1.0)
		var path ui.Path
		path.Circle(cx, cy, r)
		p.FillPath(&path, risoSnow.Alpha(alpha))
		p.StrokePath(&path, risoStroke(r*0.22), pal.ink.Alpha(alpha*0.55))
	}
}

func risoDrawSnowCrystal(p *ui.Painter, cx, cy, r, rot float32, pal risoPalette, alpha float32) {
	arm := func(width float32, col ui.Color) {
		for i := range 3 {
			a := float64(rot+float32(i)*60) * math.Pi / 180
			dx, dy := float32(math.Cos(a))*r, float32(math.Sin(a))*r
			p.StrokePolyline([][2]float32{{cx - dx, cy - dy}, {cx + dx, cy + dy}}, width, col)
		}
	}
	arm(risoStroke(r*0.52), pal.ink.Alpha(alpha*0.5))
	arm(risoStroke(r*0.28), risoSnow.Alpha(alpha))
	var center ui.Path
	center.Circle(cx, cy, max(r*0.18, 0.8))
	p.FillPath(&center, risoSnow.Alpha(alpha))
}
