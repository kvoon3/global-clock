package main

import (
	"fmt"
	"image"
	"math"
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
	risoCompactU    = 0.35
	risoMonoAdvance = 0.612
	risoHeavyWeight = 800
	risoBoldWeight  = 700

	risoBlobSteps  = 24
	risoStampTime  = 180 * time.Millisecond
	risoScrollRate = 36

	risoBlackPillText = "MERRY XMAS"
	risoLimePillText  = "FRI · DEC 25"
	risoStickerText   = "25"
	risoIssueText     = "GLOBAL CLOCK — HOLIDAY ISSUE"
	risoPaperMark     = "NO. 01 · RISO"
)

var risoMarqueePhrases = [3]string{"MERRY CHRISTMAS", "JOYEUX NOËL", "FELIZ NAVIDAD"}

var (
	risoCream    = ui.Hex("#f4ecd9")
	risoCharcoal = ui.Hex("#131315")
	risoRed      = ui.Hex("#ff3b4a")
	risoLime     = ui.Hex("#c8f25a")
	risoCobalt   = ui.Hex("#2a3cff")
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
			grainAlpha: 0.16,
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

var risoOverlays = [2]*ui.Bitmap{risoBuildOverlay(false), risoBuildOverlay(true)}

func risoOverlay(dark bool) *ui.Bitmap {
	if dark {
		return risoOverlays[1]
	}
	return risoOverlays[0]
}

func risoBuildOverlay(dark bool) *ui.Bitmap {
	pal := risoPaletteFor(dark)
	blob := risoBlobPolygon()
	img := image.NewRGBA(image.Rect(0, 0, risoTextureSize, risoTextureSize))
	for y := range risoTextureSize {
		for x := range risoTextureSize {
			alpha := risoOverlayAlpha(pal, x, y, blob)
			if alpha < 0.002 {
				continue
			}
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(math.Round(float64(float32(pal.texture.R) * alpha)))
			img.Pix[i+1] = uint8(math.Round(float64(float32(pal.texture.G) * alpha)))
			img.Pix[i+2] = uint8(math.Round(float64(float32(pal.texture.B) * alpha)))
			img.Pix[i+3] = uint8(math.Round(float64(alpha * 255)))
		}
	}
	return ui.NewBitmap(img)
}

func risoOverlayAlpha(pal risoPalette, x, y int, blob [][2]float32) float32 {
	v := risoNoise(x, y)
	alpha := pal.grainAlpha * v * v
	px, py := float32(x)+0.5, float32(y)+0.5
	if risoInDotRegion(px, py, blob) {
		alpha = 1 - (1-alpha)*(1-pal.dotAlpha*risoDotCoverage(pal, px, py))
	}
	return alpha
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
	compact      bool
	sx, sy       float32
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
	confetti     int
}

func risoLayoutFor(r ui.Rect) risoLayout {
	u := max(min(r.W, r.H)/risoCanon, 0.001)
	compact := u < risoCompactU
	right, bottom := r.X+r.W, r.Y+r.H
	l := risoLayout{
		rect:     r,
		u:        u,
		compact:  compact,
		sx:       r.W / risoCanon,
		sy:       r.H / risoCanon,
		timeSize: 164 * u,
	}
	if compact {
		l.sx, l.sy = u, u
	}
	l.clusterY = r.Y + r.H/2 - 80*u
	if compact || r.W-risoCanon*u > 120*u {
		l.clusterX = r.X + r.W/2 - 205*u
	} else {
		l.clusterX = r.X + 38*u
	}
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
	l.stickerR = 46 * u
	l.stickerSize = 26 * u
	if compact {
		l.stickerR = max(l.stickerR, 11)
		l.stickerSize = max(l.stickerSize, 6.4)
	}
	l.star1 = [3]float32{r.X + 74*u, r.Y + 108*u, 9.1 * u}
	l.star2 = [3]float32{r.X + 132*u, r.Y + 148*u, 6.3 * u}
	l.pillBlack, l.pillLime = risoPillsFor(l)
	l = risoBandLayout(l)
	l.confetti = 7
	if compact {
		l.confetti = 2
	}
	return l
}

func risoPillsFor(l risoLayout) (risoPillLayout, risoPillLayout) {
	u := l.u
	if !l.compact {
		black := risoPillLayout{cx: l.clusterX + 110*u, cy: l.clusterY + 98*u, w: 212 * u, h: 40 * u, rot: -4, size: 11.5 * u, track: 3 * u}
		lime := risoPillLayout{cx: l.clusterX + 318*u, cy: l.clusterY + 124*u, w: 176 * u, h: 38 * u, rot: 5, size: 11 * u, track: 2.6 * u}
		return black, lime
	}
	left := l.clusterX + 4*u
	top := l.clusterY + 78*u
	black := risoCompactPill(risoBlackPillText, left, top, 11.5*u, 5.8, 3.0/11.5, 40*u, -4)
	limeTop := top + black.h + max(2*u, 1.6)
	lime := risoCompactPill(risoLimePillText, left, limeTop, 11*u, 5.6, 2.6/11, 38*u, 5)
	return black, lime
}

func risoCompactPill(text string, left, top, baseSize, minSize, trackRatio, baseH, rot float32) risoPillLayout {
	size := max(baseSize, minSize)
	track := size * trackRatio
	h := max(baseH, size*1.62)
	w := risoMonoWidth(text, size, track) + size*2.2
	return risoPillLayout{cx: left + w/2, cy: top + h/2, w: w, h: h, rot: rot, size: size, track: track}
}

func risoBandLayout(l risoLayout) risoLayout {
	u := l.u
	font := 12 * u
	if l.compact {
		font = max(font, 6)
	}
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
	if l.compact {
		return l.rect.X + cx*l.u, l.rect.Y + l.rect.H - (risoCanon-cy)*l.u
	}
	return l.rect.X + cx*l.sx, l.rect.Y + cy*l.sy
}

func risoMonoWidth(text string, size, track float32) float32 {
	return float32(len([]rune(text))) * (risoMonoAdvance*size + track)
}

func risoTimeText(now time.Time, hour12 bool) string {
	h := now.Hour()
	if hour12 {
		h %= 12
		if h == 0 {
			h = 12
		}
	}
	return fmt.Sprintf("%02d:%02d", h, now.Minute())
}

func risoDateText(now time.Time) string {
	return strings.ToUpper(now.Format("Mon · Jan 02 · 2006"))
}

func risoClockSeconds(now time.Time) float64 {
	return float64(now.Unix()) + float64(now.Nanosecond())/1e9
}

func risoRegistrationOffset(now time.Time, t float64) (float32, float32) {
	ox := float32(8 + 3*math.Sin(t*0.9))
	oy := float32(6 + 2*math.Cos(t*0.7))
	since := time.Duration(now.Second())*time.Second + time.Duration(now.Nanosecond())
	if since < risoStampTime {
		ox += 6 * (1 - float32(since)/float32(risoStampTime))
	}
	return ox, oy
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

func risoStroke(width float32, compact bool) float32 {
	if compact {
		return max(width, 0.8)
	}
	return width
}

func risoEllipse(path *ui.Path, cx, cy, rx, ry float32) {
	const kappa = 0.5522848
	kx, ky := rx*kappa, ry*kappa
	path.MoveTo(cx+rx, cy)
	path.CubeTo(cx+rx, cy+ky, cx+kx, cy+ry, cx, cy+ry)
	path.CubeTo(cx-kx, cy+ry, cx-rx, cy+ky, cx-rx, cy)
	path.CubeTo(cx-rx, cy-ky, cx-kx, cy-ry, cx, cy-ry)
	path.CubeTo(cx+kx, cy-ry, cx+rx, cy-ky, cx+rx, cy)
	path.Close()
}

func risoRedPath(l risoLayout) *ui.Path {
	var path ui.Path
	if l.compact {
		path.Circle(l.rect.X+l.rect.W-25*l.u, l.rect.Y+95*l.u, 175*l.u)
		return &path
	}
	risoEllipse(&path, l.rect.X+575*l.sx, l.rect.Y+95*l.sy, 175*l.sx, 175*l.sy)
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

func drawRisoFace(p *ui.Painter, r ui.Rect, now time.Time, dark, hour12 bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	pal := risoPaletteFor(dark)
	l := risoLayoutFor(r)
	t := risoClockSeconds(now)
	p.Clip(r, 0, func() {
		drawRisoArt(p, l, pal, now, dark, hour12, t)
	})
}

func drawRisoArt(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, dark, hour12 bool, t float64) {
	p.Fill(l.rect, pal.paper, 0)
	drawRisoBackdrop(p, l, pal)
	if !l.compact {
		p.ImageRegion(risoOverlay(dark), ui.Rect{}, l.rect, ui.ImageOptions{})
	}
	drawRisoConfetti(p, l, pal, t)
	drawRisoMicroTop(p, l, pal)
	drawRisoTime(p, l, pal, now, hour12, t)
	drawRisoTree(p, l, pal, t)
	drawRisoDecor(p, l, pal)
	drawRisoSticker(p, l, pal, t)
	drawRisoPills(p, l, pal, t)
	drawRisoBand(p, l, pal, t)
	drawRisoMicroBottom(p, l, pal, now)
}

func drawRisoBackdrop(p *ui.Painter, l risoLayout, pal risoPalette) {
	p.FillPath(risoRedPath(l), pal.red)
	p.FillPath(risoBlobPath(l), pal.lime)
}

func drawRisoTime(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time, hour12 bool, t float64) {
	text := risoTimeText(now, hour12)
	ox, oy := risoRegistrationOffset(now, t)
	p.Transform(ui.Rotation(-3), l.timeCx, l.timeCy, func() {
		red := ui.Span{Text: text, Font: risoBricolage, Size: l.timeSize, Weight: risoHeavyWeight, Color: pal.red, LetterSpacing: -5 * l.u}
		risoText(p, l.timeX+ox*l.u, l.timeBaseline+oy*l.u, red)
		ink := red
		ink.Color = pal.ink
		risoText(p, l.timeX, l.timeBaseline, ink)
		drawRisoSquiggle(p, l, pal)
	})
}

func drawRisoSquiggle(p *ui.Painter, l risoLayout, pal risoPalette) {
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
	p.StrokePath(&path, max(4.5*l.u, 1.0), pal.cobalt)
}

func drawRisoMicroTop(p *ui.Painter, l risoLayout, pal risoPalette) {
	if l.compact {
		return
	}
	risoText(p, l.topMicroX, l.topMicroY, ui.Span{Text: risoIssueText, Font: risoSpaceMono, Size: 11 * l.u, Weight: risoBoldWeight, Color: pal.ink, LetterSpacing: 2.6 * l.u})
}

func drawRisoMicroBottom(p *ui.Painter, l risoLayout, pal risoPalette, now time.Time) {
	if l.compact {
		return
	}
	size, track := 10*l.u, 2.6*l.u
	risoText(p, l.bottomLeftX, l.bottomY, ui.Span{Text: risoDateText(now), Font: risoSpaceMono, Size: size, Color: risoCharcoal, LetterSpacing: track})
	mark := ui.Span{Text: risoPaperMark, Font: risoSpaceMono, Size: size, Color: pal.ink, LetterSpacing: track}
	risoText(p, l.bottomRightX-risoTextWidth(mark), l.bottomY, mark)
}

func drawRisoTree(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	u := l.u
	stroke := risoStroke(3*u, l.compact)
	tiers := [3][8]float32{
		{0, -88, 34, -28, 0, -42, -34, -28},
		{0, -36, 54, 36, 0, 22, -54, 36},
		{0, 16, 74, 102, 0, 88, -74, 102},
	}
	colors := [3]ui.Color{pal.red, pal.lime, pal.cobalt}
	p.Transform(ui.Rotation(3), l.treeCx, l.treeCy, func() {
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
		starStroke := risoStroke(2.4*u, l.compact)
		p.Transform(ui.Rotation(rot), starX, starY, func() {
			star := risoStar8Path(starX, starY, 26*u, 17.4*u, 0)
			p.FillPath(star, pal.paper)
			p.StrokePath(star, starStroke, pal.ink)
		})
	})
}

func drawRisoDecor(p *ui.Painter, l risoLayout, pal risoPalette) {
	for _, s := range [2][3]float32{l.star1, l.star2} {
		p.FillPath(risoSparklePath(s[0], s[1], s[2]), pal.ink.Alpha(0.85))
	}
}

func drawRisoSticker(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	rot := float32(8 + 3.5*math.Sin(t*0.7))
	stroke := risoStroke(2.4*l.u, l.compact)
	p.Transform(ui.Rotation(rot), l.stickerCx, l.stickerCy, func() {
		star := risoStar8Path(l.stickerCx, l.stickerCy, l.stickerR, l.stickerR*0.6739, 0)
		p.FillPath(star, pal.paper)
		p.StrokePath(star, stroke, pal.ink)
		span := ui.Span{Text: risoStickerText, Font: risoUnbounded, Size: l.stickerSize, Weight: risoHeavyWeight, Color: pal.ink}
		w := risoTextWidth(span)
		risoText(p, l.stickerCx-w/2, l.stickerCy+0.385*l.stickerSize, span)
	})
}

func drawRisoPills(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	blackFloat := float32(3 * math.Sin(t*0.9))
	drawRisoPill(p, l, l.pillBlack, risoBlackPillText, blackFloat, pal.ink, pal.paper, ui.Transparent, 0)
	limeFloat := float32(3 * math.Sin(t*0.6+1))
	stroke := risoStroke(2*l.u, l.compact)
	drawRisoPill(p, l, l.pillLime, risoLimePillText, limeFloat, pal.lime, risoCharcoal, risoCharcoal, stroke)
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

func risoMarqueeCycle(l risoLayout) float32 {
	total := float32(0)
	for _, phrase := range risoMarqueePhrases {
		total += risoMonoWidth(phrase, l.bandFont, l.bandTrack) + 2*l.bandGap + 2*l.bandStar
	}
	return total
}

func drawRisoMarquee(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	cycle := risoMarqueeCycle(l)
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
		for _, phrase := range risoMarqueePhrases {
			span := ui.Span{Text: phrase, Font: risoSpaceMono, Size: l.bandFont, Weight: risoBoldWeight, Color: pal.cream, LetterSpacing: l.bandTrack}
			risoText(p, x, baseline, span)
			x += risoTextWidth(span) + l.bandGap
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

func drawRisoConfetti(p *ui.Painter, l risoLayout, pal risoPalette, t float64) {
	alpha := float32(0.88)
	scale := l.u
	if l.compact {
		alpha = 0.5
		scale = max(scale, 0.25)
	}
	for i := range l.confetti {
		spec := risoConfettiSpecs[i]
		prog := risoConfettiProgress(spec, t)
		cx := l.rect.X + (spec.x0+(spec.x1-spec.x0)*prog)/risoCanon*l.rect.W
		cy := l.rect.Y + (spec.y0+(spec.y1-spec.y0)*prog)*l.u
		risoDrawConfetti(p, l, spec, cx, cy, scale, pal, alpha)
	}
}

func risoDrawConfetti(p *ui.Painter, l risoLayout, spec risoConfettiSpec, cx, cy, scale float32, pal risoPalette, alpha float32) {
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
