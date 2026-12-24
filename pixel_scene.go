package main

import (
	"math"
	"sync"
)

const (
	pxK      = 2
	pxUnits  = 138
	pxShore  = 71
	pxCW     = 276
	pxSH     = 216
	pxCH     = 284
	pxWaterR = pxShore * pxK
)

const (
	pxMatSky   = 0
	pxMatFar   = 1
	pxMatMid   = 2
	pxMatNear  = 3
	pxMatTree  = 4
	pxMatWall  = 6
	pxMatSide  = 7
	pxMatRoof  = 8
	pxMatGlass = 9
	pxMatWood  = 10
	pxMatWater = 12
)

func pxUnit(cell int) float64 {
	return (float64(cell)+0.5)/pxK - 0.5
}

var (
	pixelFarRidge  = pxRidge([]float64{-10, 60, 8, 59, 20, 58, 28, 52.5, 35, 44, 41, 37.5, 47, 31, 54, 37, 61, 46, 70, 53, 82, 59, 94, 59, 106, 52, 119, 45, 130, 50, 150, 57})
	pixelMidRidge  = pxRidge([]float64{-10, 58, 6, 60.5, 20, 63.5, 36, 65, 52, 67.5, 70, 67.5, 88, 65, 104, 61, 120, 56, 150, 50})
	pixelNearRidge = pxRidge([]float64{40, 90, 72, 72.5, 82, 70.6, 96, 69, 112, 66, 124, 62, 150, 53})
)

const (
	pxHouseX = 89
	pxHouseY = pxShore - 15
)

func pxSpires(x, pitch, lo, hi float64, seed int) float64 {
	best := 0.0
	n0 := int(math.Floor(x / pitch))
	for n := n0 - 1; n <= n0+1; n++ {
		c := (float64(n) + 0.5 + (pxHash(n, seed)-0.5)*0.7) * pitch
		ht := pxLerp(lo, hi, math.Pow(pxHash(n, seed+7), 1.6))
		v := ht * (1 - math.Abs(x-c)/(pitch*0.85))
		if v > best {
			best = v
		}
	}
	return best
}

var (
	pixelBigPines   = []float64{113, 68, 17, 4, 119, 67, 21, 5, 126, 67, 18, 4.4, 132, 66, 24, 5.6, 137, 67, 19, 5, 84, 70, 12, 3, 80, 71, 8, 2.4, 109, 69, 11, 2.8, 122, 69, 12, 3, 129, 70, 11, 3, 116, 70, 9, 2.6, 77.5, 71, 5, 1.7, 135, 71, 10, 3}
	pixelSmallPines = []float64{1, 69, 7, 2, 5, 70, 5, 1.6, 8, 70, 3.5, 1.2, 23.5, 70, 4, 1.3, 26, 70, 6, 1.8, 30, 70, 9, 2.4, 35, 70, 7, 2, 39, 70, 4, 1.4, 41.5, 70, 3, 1, 58, 70, 4, 1.2, 60.5, 70, 3, 1}
)

type pixelLand struct {
	mat  []uint8
	base []float64
	turn []float64
	bank []uint8
}

func buildPixelLand() pixelLand {
	mat := make([]uint8, pxCW*pxSH)
	base := make([]float64, pxCW*pxSH)
	turn := make([]float64, pxCW*pxSH)
	put := func(x, y int, m uint8, b float64, n float64) {
		if x < 0 || y < 0 || x >= pxCW || y >= pxSH {
			return
		}
		i := y*pxCW + x
		mat[i] = m
		base[i] = b
		turn[i] = n
	}
	peaks := [2]int{47, 119}
	for x := 0; x < pxCW; x++ {
		ux := pxUnit(x)
		far := pixelFarRidge(ux) + (pxNoise(ux/3.2, 7)-0.5)*3 + (pxNoise(ux/1.1, 19)-0.5)*1.3
		mid := pixelMidRidge(ux) - pxSpires(ux, 1.7, 0.6, 3.4, 91)
		near := pixelNearRidge(ux) + (pxNoise(ux/4, 33)-0.5)*1.4 - pxSpires(ux, 1.3, 0.1, 1.3, 41)
		slope := (pixelMidRidge(ux+3) - pixelMidRidge(ux-3)) / 6
		for y := 0; y < pxSH; y++ {
			uy := pxUnit(y)
			if y >= pxWaterR {
				put(x, y, pxMatWater, 1, 0)
				continue
			}
			if uy >= far {
				d := uy - far
				p := peaks[0]
				if math.Abs(ux-float64(peaks[1])) < math.Abs(ux-float64(peaks[0])) {
					p = peaks[1]
				}
				pf := float64(p)
				zig := (pxNoise(uy/4.5, pf)-0.5)*13 + (pxNoise(ux/7, uy/9+pf)-0.5)*16 + (pxNoise(uy/1.4, pf+3)-0.5)*2.6
				side := pxClamp((ux-pf+zig-d*0.15)/1.8, -1, 1)
				gully := (pxFbm(ux/5+uy/7, uy/11) - 0.5) * 0.8
				lean := 0.55
				if ux >= pf {
					lean = -0.55
				}
				rib := (pxNoise((ux+uy*lean)/1.25, uy/6+pf) - 0.5) * 0.75
				capY := 7.5 + (pxNoise(ux/2.1, 51)-0.5)*9 + (pxNoise((ux+uy*lean)/0.9, 12)-0.5)*5 + side*1.5
				snow := p == 47 && d < capY
				b := 1.5 + d*0.014 + gully*0.4 + rib*0.45
				tn := side*0.75 + gully*0.9 + rib*0.6
				if snow {
					b = 2.45 + rib*0.35
					tn = side*1.15 + gully*0.9 + rib*0.6
				}
				put(x, y, pxMatFar, b, tn)
			}
			if uy >= mid {
				d := uy - mid
				tex := (pxNoise(ux/1.1, uy*1.1)-0.5)*0.7 + (pxNoise(ux*1.7, uy*1.4)-0.5)*0.4
				if d < 1.6 {
					tex -= 0.25
				}
				face := slope*1.6 + (pxFbm(ux/5, uy/3)-0.5)*1.7
				put(x, y, pxMatMid, 1.1+pxClamp(d*0.03, 0, 0.35)+tex*0.7, pxClamp(face, -1, 1))
			}
			if uy >= near {
				d := uy - near
				tex := (pxNoise(ux/1.6, uy/0.9)-0.5)*0.9 + (pxNoise(ux*1.6, uy*1.6)-0.5)*0.4
				face := 0.25 + (pxFbm(ux/6, uy/3+9)-0.5)*1.7
				put(x, y, pxMatNear, 1.15-d*0.035+tex*0.6, pxClamp(face, -1, 1))
			}
			if y >= pxWaterR-1 && mat[y*pxCW+x] != pxMatSky {
				put(x, y, mat[y*pxCW+x], 0.15, 0)
			}
		}
	}
	pine := func(ux, foot, uh, uw, dark float64) {
		px := int(math.Round(ux * pxK))
		by := int(math.Round(foot * pxK))
		h := int(math.Round(uh * pxK))
		w := uw * pxK
		r := newPixelRand(int32(px*131 + h*17))
		tiers := 6
		if h <= 26 {
			tiers = 4
		}
		for j := 0; j < h; j++ {
			t := float64(j) / float64(h-1)
			tier := float64(j%tiers) / float64(tiers)
			reach := math.Max(0, (t*0.8+tier*0.27-0.03)*w)
			l := int(math.Round(reach * (0.82 + r.next()*0.28)))
			q := int(math.Round(reach * (0.82 + r.next()*0.28)))
			for k := -l; k <= q; k++ {
				var e float64
				if k < 0 {
					e = float64(k) / math.Max(1, float64(l))
				} else {
					e = float64(k) / math.Max(1, float64(q))
				}
				droop := math.Mod(tier*float64(tiers)-math.Abs(e)*1.6+float64(tiers), float64(tiers))
				b := 0.2 - dark
				if droop < 1.2 {
					b += 0.34
				}
				b += (r.next() - 0.5) * 0.34
				put(px+k, by-h+j, pxMatTree, b, e)
			}
		}
		for j := 0; j < 3; j++ {
			for k := 0; k < 2; k++ {
				put(px+k, by+j-1, pxMatTree, 0, 0)
			}
		}
	}
	plant := func(list []float64, dark float64) {
		for i := 0; i+3 < len(list); i += 4 {
			pine(list[i], list[i+1], list[i+2], list[i+3], dark)
		}
	}
	plant(pixelBigPines, 0)
	plant(pixelSmallPines, 0.1)
	for j := 0; j < 28; j++ {
		for i := 0; i < 43; i++ {
			if m, tone, ok := pixelCottage(i, j); ok {
				put(pxHouseX*pxK+i, pxHouseY*pxK+j, m, tone, 0)
			}
		}
	}
	for x := 74 * pxK; x < 90*pxK; x++ {
		b := 1.6
		if x%4 == 0 {
			b = 0.5
		}
		put(x, pxWaterR, pxMatWood, b, 0)
		put(x, pxWaterR+1, pxMatWood, 0.3, 0)
	}
	for _, u := range []float64{74.5, 78, 81.5, 85, 88.5} {
		for j := 2; j < 6; j++ {
			put(int(math.Round(u*pxK)), pxWaterR+j, pxMatWood, 0, 0)
		}
	}
	return pixelLand{mat: mat, base: base, turn: turn, bank: buildPixelBank()}
}

func pixelCottage(i, j int) (uint8, float64, bool) {
	a := (float64(i) + 0.5) / 2
	b := (float64(j) + 0.5) / 2
	if i >= 29 && i < 33 && j >= 19 && j < 26 {
		if i == 32 && j == 22 {
			return pxMatWood, 2.4, true
		}
		return pxMatWood, 0.5, true
	}
	if math.Hypot(float64(i)-9.5, float64(j)-12) < 1.6 {
		return pxMatGlass, 0.4, true
	}
	for _, wx := range []int{7, 22, 35} {
		if i >= wx && i < wx+5 && j >= 18 && j < 23 {
			if i == wx+2 || j == 20 {
				return pxMatSide, 1.6, true
			}
			return pxMatGlass, 0.4, true
		}
	}
	if b >= 13 {
		if a > 0.4 && a < 20.8 {
			return pxMatRoof, 0.1, true
		}
		return 0, 0, false
	}
	if b >= 8 {
		if a > 1 && a < 9 {
			if j%3 == 1 {
				return pxMatWall, 2.5, true
			}
			return pxMatWall, 2.85, true
		}
		if a >= 9 && a < 20 {
			if j == 16 {
				return pxMatSide, 1.3, true
			}
			if j%3 == 1 {
				return pxMatSide, 1.85, true
			}
			return pxMatSide, 2.25, true
		}
		return 0, 0, false
	}
	gable := (b-1.6)*0.8 - math.Abs(a-5)
	if gable > 0 {
		if gable < 1 {
			return pxMatRoof, 0.12, true
		}
		return pxMatWall, 2.75, true
	}
	if b >= 2 && a >= 5+(b-1.6)*0.8 && a < 18.2+(b-2)*0.55 {
		if b > 7.4 {
			return pxMatRoof, 0.1, true
		}
		if b < 2.6 {
			return pxMatRoof, 1.3, true
		}
		if j%3 == 0 {
			return pxMatRoof, 0.3, true
		}
		if (i+(j/3%2)*3)%6 == 0 {
			return pxMatRoof, 0.35, true
		}
		return pxMatRoof, 0.82 + (pxHash(i>>1, j)-0.5)*0.4, true
	}
	if b < 1 && a > 14.5 && a < 18 {
		return pxMatRoof, 0.35, true
	}
	if b < 4 && a > 15 && a < 17.5 {
		tone := 1.2
		if a < 16.2 {
			tone = 2
		}
		if j%3 == 2 {
			tone -= 0.35
		}
		return pxMatSide, tone, true
	}
	return 0, 0, false
}

func buildPixelBank() []uint8 {
	b := make([]uint8, pxCW*pxSH)
	top := func(u float64) float64 {
		return 105.2 - pxSmooth(40, -8, u)*9 - pxSmooth(100, 150, u)*4 + (pxNoise(u/5, 3)-0.5)*2.4 + (pxNoise(u/1.2, 5)-0.5)*0.9
	}
	set := func(x, y int) {
		if x >= 0 && x < pxCW && y >= 0 && y < pxSH {
			b[y*pxCW+x] = 1
		}
	}
	for x := 0; x < pxCW; x++ {
		y0 := int(math.Round(top(pxUnit(x)) * pxK))
		if y0 < 0 {
			y0 = 0
		}
		for y := y0; y < pxSH; y++ {
			b[y*pxCW+x] = 1
		}
	}
	r := newPixelRand(8)
	reed := func(u, uh, lean, thick float64) (int, int) {
		y0 := int(math.Round(top(u) * pxK))
		hh := int(math.Round(uh * pxK))
		for j := -1; j < hh; j++ {
			frac := math.Max(0, float64(j)) / float64(hh)
			xx := int(math.Round((u + lean*frac*frac) * pxK))
			set(xx, y0-j)
			if float64(j) < float64(hh)*thick {
				set(xx+1, y0-j)
			}
		}
		return int(math.Round((u + lean) * pxK)), y0 - hh
	}
	for n := 0; n < 64; n++ {
		reed(r.next()*46, 2.5+r.next()*7.5, (r.next()-0.5)*6, 0.45)
	}
	for n := 0; n < 26; n++ {
		reed(44+r.next()*54, 0.8+r.next()*2, (r.next()-0.5)*2, 0)
	}
	for n := 0; n < 42; n++ {
		reed(97+r.next()*41, 1.5+r.next()*5.5, (r.next()-0.5)*5, 0.4)
	}
	rushes := []float64{9, 18, 2, 14, 23, 3, 20, 16, -2, 27, 12, 2, 5, 14, -1.5, 128, 13, -2, 133, 10, 2}
	for i := 0; i+2 < len(rushes); i += 3 {
		tx, ty := reed(rushes[i], rushes[i+1], rushes[i+2], 0.6)
		for j := 0; j < 10; j++ {
			for k := -1; k < 2; k++ {
				if k == 0 || (j > 0 && j < 9) {
					set(tx+k, ty+j)
				}
			}
		}
		for j := 1; j < 4; j++ {
			set(tx, ty-j)
		}
	}
	return b
}

type pixelCloud struct {
	X     float64
	Y     float64
	Drift float64
	S     float64
	Seed  int
	Puffs [][3]float64
}

var pixelClouds = buildPixelClouds()

func buildPixelClouds() []pixelCloud {
	specs := []struct {
		x, y, drift, s float64
		seed           int
	}{
		{6, 45, 5.5, 1.15, 3},
		{62, 42, 1.6, 0.8, 5},
		{100, 51, 3.2, 0.9, 9},
		{130, 49, 5, 1, 12},
		{-34, 43, 4.6, 1, 21},
		{-74, 47, 4, 0.9, 27},
	}
	out := make([]pixelCloud, 0, len(specs))
	for _, sp := range specs {
		r := newPixelRand(int32(sp.seed))
		var puffs [][3]float64
		topP := 0.3 + r.next()*0.4
		n := 7
		for i := 0; i < n; i++ {
			u := float64(i) / float64(n-1)
			hump := math.Max(0, 1-math.Abs(u-topP)*2.1)
			puffs = append(puffs, [3]float64{
				(u-0.5)*36*sp.s + (r.next()-0.5)*3,
				-(hump*5.5 + r.next()*1.5) * sp.s,
				(2.4 + hump*3.6 + r.next()*2) * sp.s,
			})
		}
		for i := 0; i < 12; i++ {
			p := puffs[int(r.next()*float64(n))]
			an := -math.Pi * (0.1 + r.next()*0.8)
			puffs = append(puffs, [3]float64{
				p[0] + math.Cos(an)*p[2]*0.8,
				p[1] + math.Sin(an)*p[2]*0.8,
				p[2] * (0.28 + r.next()*0.2),
			})
		}
		out = append(out, pixelCloud{X: sp.x, Y: sp.y, Drift: sp.drift, S: sp.s, Seed: sp.seed, Puffs: puffs})
	}
	return out
}

var (
	pixelBirds     = []int{70, 34, 63, 31, 59, 36, 52, 33, 47, 38}
	pixelWingsUp   = []int{-4, -3, -3, -2, -2, -1, -1, -1, 0, 0, 1, -1, 2, -1, 3, -2, 4, -3, 0, 1}
	pixelWingsDown = []int{-4, 2, -3, 1, -2, 0, -1, 0, 0, 0, 1, 0, 2, 0, 3, 1, 4, 2, 0, 1}
)

var pixelBolt = buildPixelBolt()

func buildPixelBolt() []int {
	var out []int
	line := func(p []float64, w0, w1 float64) {
		n := len(p)/2 - 1
		for k := 0; k < n; k++ {
			x0 := p[k*2] * pxK
			y0 := p[k*2+1] * pxK
			x1 := p[k*2+2] * pxK
			y1 := p[k*2+3] * pxK
			steps := int(math.Ceil(math.Max(math.Abs(y1-y0), math.Abs(x1-x0))))
			if steps < 1 {
				steps = 1
			}
			for j := 0; j <= steps; j++ {
				f := float64(j) / float64(steps)
				w := int(math.Round(pxLerp(w0, w1, (float64(k)+f)/float64(n))))
				if w < 1 {
					w = 1
				}
				out = append(out, int(math.Round(pxLerp(x0, x1, f))), int(math.Round(pxLerp(y0, y1, f))), w)
			}
		}
	}
	line([]float64{67, 12, 60, 21, 58, 25, 65, 25.5, 58, 34, 54, 39, 61, 39.5, 54, 50, 49, 57}, 7, 1)
	line([]float64{57, 40, 66, 51, 64, 51.5, 68, 57}, 3, 1)
	line([]float64{60, 22, 50, 30, 51, 31, 43, 37}, 2, 1)
	return out
}

var pixelBoat = []string{
	"LL......................RR",
	"LLh....ss......ss.....hhRR",
	".hhhhhhhhhhhhhhhhhhhhhhhh.",
	"..mmmmmmmmmmmmmmmmmmmmmm..",
	"...hhhhhhhhhhhhhhhhhhhh...",
	"....kkkkkkkkkkkkkkkkkk....",
}

const (
	pixelDigitW  = 16 * pxK
	pixelDigitH  = 31 * pxK
	pixelDegreeW = 11 * pxK
)

func pixelDots(rows []string, from int) [][2]float64 {
	var out [][2]float64
	for y, row := range rows {
		for x, c := range row {
			if c == '#' {
				out = append(out, [2]float64{float64(x), float64(y + from)})
			}
		}
	}
	return out
}

func pixelSlant(x0, y0, x1, y1 float64) [][2]float64 {
	var out [][2]float64
	yi0 := int(y0)
	yi1 := int(y1)
	for i := 0; i <= yi1-yi0; i++ {
		out = append(out, [2]float64{math.Round(pxLerp(x0, x1, float64(i)/float64(yi1-yi0))*100) / 100, float64(yi0 + i)})
	}
	return out
}

func pixelBuildGlyphs() [][][2]float64 {
	o := "#...#"
	glyphs := make([][][2]float64, 10)
	glyphs[0] = pixelDots([]string{".###.", o, o, o, "#.#.#", "#.#.#", o, o, o, ".###."}, 0)
	glyphs[1] = pixelDots([]string{"..#..", ".##..", "..#..", "..#..", "..#..", "..#..", "..#..", "..#..", "..#..", "#####"}, 0)
	glyphs[2] = append(pixelDots([]string{".###.", o, o, "....#"}, 0), pixelSlant(3.67, 4, 1, 8)...)
	glyphs[2] = append(glyphs[2], pixelDots([]string{"#####"}, 9)...)
	glyphs[3] = pixelDots([]string{".###.", o, "....#", "....#", "..##.", "....#", "....#", "....#", o, ".###."}, 0)
	g4 := pixelSlant(2.67, 0, 1, 5)
	g4 = append(g4, [2]float64{0.33, 6}, [2]float64{0.67, 6})
	g4 = append(g4, pixelDots([]string{"...#.", "...#.", "#####", "...#.", "...#."}, 5)...)
	glyphs[4] = g4
	glyphs[5] = pixelDots([]string{"#####", "#....", "#....", "#....", "####.", "....#", "....#", "....#", o, ".###."}, 0)
	glyphs[6] = pixelDots([]string{".###.", o, "#....", "#....", "####.", o, o, o, o, ".###."}, 0)
	g7 := pixelDots([]string{"#####", o, "....#"}, 0)
	g7 = append(g7, pixelSlant(3.67, 3, 1.67, 9)...)
	glyphs[7] = g7
	glyphs[8] = pixelDots([]string{".###.", o, o, o, ".###.", o, o, o, o, ".###."}, 0)
	glyphs[9] = pixelDots([]string{".###.", o, o, o, o, ".####", "....#", "....#", o, ".###."}, 0)
	return glyphs
}

var (
	pixelDigitMasks = buildPixelDigits()
	pixelDegreeMask = buildPixelDegree()
)

func buildPixelDigits() [10][]uint8 {
	glyphs := pixelBuildGlyphs()
	var out [10][]uint8
	for gi, glyph := range glyphs {
		b := make([]uint8, pixelDigitW*pixelDigitH)
		for _, pt := range glyph {
			x0 := int(math.Round(pt[0] * 3 * pxK))
			y0 := int(math.Round(pt[1] * 3 * pxK))
			for y := y0; y < pixelDigitH && y < y0+4*pxK; y++ {
				for x := x0; x < pixelDigitW && x < x0+4*pxK; x++ {
					if x >= 0 && y >= 0 {
						b[y*pixelDigitW+x] = 1
					}
				}
			}
		}
		on := func(x, y int) bool {
			return x >= 0 && y >= 0 && x < pixelDigitW && y < pixelDigitH && b[y*pixelDigitW+x] == 1
		}
		var cut []int
		for y := 0; y < pixelDigitH; y++ {
			for x := 0; x < pixelDigitW; x++ {
				for _, dx := range []int{1, -1} {
					for _, dy := range []int{1, -1} {
						ok := on(x, y)
						for n := 0; n < 5 && ok; n++ {
							ok = on(x+dx*n, y) && on(x, y+dy*n) && !on(x+dx*n, y-dy) && !on(x-dx, y+dy*n)
						}
						if ok {
							cut = append(cut, y*pixelDigitW+x, y*pixelDigitW+x+dx, (y+dy)*pixelDigitW+x)
						}
					}
				}
			}
		}
		for _, i := range cut {
			if i >= 0 && i < len(b) {
				b[i] = 0
			}
		}
		out[gi] = b
	}
	return out
}

func buildPixelDegree() []uint8 {
	out := make([]uint8, pixelDegreeW*pixelDegreeW)
	c := (float64(pixelDegreeW) - 1) / 2
	for i := range out {
		d := math.Hypot(float64(i%pixelDegreeW)-c, float64(i/pixelDegreeW)-c)
		if d < float64(pixelDegreeW)/2 && d > float64(pixelDegreeW)/2-6 {
			out[i] = 1
		}
	}
	return out
}

type pixelSceneState struct {
	Hour  float64
	T     float64
	RainT float64
	Flash float64
	Bolt  bool
}

type pixelStar struct {
	X, Y  int
	M, Ph float64
}

type pixelDrop struct {
	X, Y, V float64
	Near    bool
}

type pixelRing struct {
	X, Y, Ph, Per float64
}

type pixelFlake struct {
	X, Y, V, Sway, Size float64
}

type pixelScene struct {
	land      pixelLand
	tone      []float64
	still     []float64
	moved     []float64
	idx       []uint8
	stars     []pixelStar
	drops     []pixelDrop
	rings     []pixelRing
	flakes    []pixelFlake
	keptDay   *pixelDay
	keptH     float64
	keptFlash float64
	keptT     float64
}

var (
	pixelLandOnce   sync.Once
	pixelSharedLand pixelLand
)

func pixelShared() pixelLand {
	pixelLandOnce.Do(func() {
		pixelSharedLand = buildPixelLand()
	})
	return pixelSharedLand
}

func newPixelScene() *pixelScene {
	sc := &pixelScene{
		land:  pixelShared(),
		tone:  make([]float64, pxCW*pxSH),
		still: make([]float64, pxCW*pxSH),
		moved: make([]float64, pxCW*pxSH),
		idx:   make([]uint8, pxCW*pxCH),
	}
	r := newPixelRand(77)
	for i := 0; i < 190; i++ {
		sc.stars = append(sc.stars, pixelStar{
			X:  int(math.Floor(r.next() * pxCW)),
			Y:  int(math.Floor(r.next() * 52 * pxK)),
			M:  r.next(),
			Ph: r.next(),
		})
	}
	for i := 0; i < 400; i++ {
		sc.drops = append(sc.drops, pixelDrop{
			X:    math.Mod(float64(i)*0.61803, 1) * (pxCW + 40*pxK),
			Y:    r.next() * pxSH,
			V:    (74 + r.next()*24) * pxK,
			Near: r.next() > 0.55,
		})
	}
	for i := 0; i < 32; i++ {
		sc.rings = append(sc.rings, pixelRing{
			X:   4 + math.Mod(float64(i)*0.61803, 1)*(pxUnits-8),
			Y:   pxShore + 3 + ((float64(i)+r.next())/32)*31,
			Ph:  r.next(),
			Per: 0.6 + r.next()*0.3,
		})
	}
	for i := 0; i < 420; i++ {
		sc.flakes = append(sc.flakes, pixelFlake{
			X:    math.Mod(float64(i)*0.61803, 1) * pxCW,
			Y:    r.next() * pxSH,
			V:    (7 + r.next()*9) * pxK,
			Sway: r.next() * 6.28,
			Size: r.next(),
		})
	}
	return sc
}

func (sc *pixelScene) render(day *pixelDay, pal pixelPalette, state pixelSceneState) {
	h := state.Hour
	t := state.T
	rainT := state.RainT
	flash := state.Flash
	H := day.solar(h)
	top := pal.tone[0]
	horizon := pal.tone[1]
	curve := pal.tone[2]
	gain := pal.tone[3]
	lift := pal.tone[4]
	haze := pal.tone[5]
	glow := pal.tone[6]
	halo := pal.tone[7]
	cloudTone := pal.tone[8]
	mistTone := pal.tone[9]
	glitter := pal.tone[10]
	lv := day.levelsAt(h)
	sto := lv.Storm
	rain := lv.Rain
	snow := lv.Snow
	wind := lv.Wind
	fog := lv.Fog
	snap := func(b pixelBody) pixelBody {
		return pixelBody{X: math.Round(b.X*pxK) / pxK, Y: math.Round(b.Y*pxK) / pxK, Up: b.Up}
	}
	sun := snap(pixelSunAt(H))
	moon := snap(pixelMoonAt(H))
	night := pixelNightAt(H)
	mistBase := 0.15 * (1 - pxSmooth(4.6, 6.4, H))
	if H > 8.4 {
		mistBase = 0.15 * pxSmooth(8.4, 24, H)
	}
	mist := math.Max(fog, mistBase)
	murk := fog * pxSmooth(8.4, 9.6, H) * (1 - pxSmooth(18.4, 20, H))
	lamp := pixelLampAt(H, math.Max(rain, math.Max(snow, murk)))
	fair := pixelFairCurve(H) * (1 - pxSmooth(0.55, 1, sto)) * (1 - murk)
	daylight := 1 - night
	lit := daylight * (1 - sto*0.85) * (1 - murk*0.7)
	lx := pxClamp((sun.X-66)/40, -1, 1)
	mlx := pxClamp((moon.X-66)/40, -1, 1)
	sunR := 8.2 + (1-pxClamp((58-sun.Y)/34, 0, 1))*2.4
	moonR := 7.45
	skyOn := (1 - sto) * (1 - murk*0.8)
	low := 1 - night*0.62
	dim := math.Max(night, pxSmooth(18.3, 19, H))
	settled := day.settledAt(h)
	white := settled * (1 - night*0.45)
	mat := sc.land.mat
	base := sc.land.base
	turn := sc.land.turn
	bank := sc.land.bank
	same := sc.keptDay == day && sc.keptH == h && sc.keptFlash == flash
	if same && sc.keptT == t {
		copy(sc.tone, sc.moved)
	} else {
		if same {
			copy(sc.tone, sc.still)
		} else {
			for y := 0; y < pxWaterR; y++ {
				uy := pxUnit(y)
				v := pxClamp01((uy - 21) / 45)
				sky := pxLerp(top, horizon, math.Pow(v, curve*0.82))
				for x := 0; x < pxCW; x++ {
					ux := pxUnit(x)
					i := y*pxCW + x
					m := mat[i]
					b := base[i]
					n := turn[i]
					o := sky
					if m <= pxMatFar && sun.Up && skyOn > 0 {
						d := math.Hypot(ux-sun.X, uy-sun.Y)
						if d < sunR {
							o = pxLerp(o, 3.2, pxSmooth(0, 0.6, skyOn))
						} else {
							ring := math.Exp(-(d-sunR)/halo) * glow * skyOn * pxClamp01(2.22-o)
							up := uy
							if ux >= 48 {
								up += 14
							}
							o += ring * pxSmooth(4, 26, up)
						}
					}
					switch m {
					case pxMatSky:
						if night > 0.02 {
							bandD := (ux*0.62 + uy*1.1 - 78) / 13
							band := math.Exp(-bandD * bandD)
							o += band * (pxFbm(ux/7, uy/5) - 0.28) * 1.15 * night * (1 - v*0.6)
							if moon.Up {
								dx := ux - moon.X
								dy := uy - moon.Y
								d := math.Hypot(dx, dy)
								if d < moonR {
									sea := math.Hypot(dx+2.2, dy+1.8) < 2.3 || math.Hypot(dx+0.2, dy+3) < 1.5 || math.Hypot(dx-2.6, dy-1.6) < 1.7 || math.Hypot(dx-1.6, dy+3.6) < 1 || math.Hypot(dx+1.6, dy-3.6) < 0.9 || math.Hypot(dx-4.6, dy+1.4) < 0.7
									face := 3.2
									if sea {
										face = 2.05 + (pxFbm(dx+20, dy+20)-0.5)*0.7
									}
									o = pxLerp(o, face, pxSmooth(0.15, 0.7, night))
								} else {
									o += math.Exp(-(d-moonR)/8) * 0.95 * night
								}
							}
						}
					case pxMatFar:
						behind := math.Min(o, 2.4)
						o = (b+n*lx*0.62*lit+n*mlx*0.35*night)*gain + lift
						if b > 2.2 {
							o = pxLerp(o, 1.5*gain, sto*0.8*(1-settled))
						} else {
							o = math.Min(o, behind-0.42-sto*0.25)
						}
						if white > 0 {
							o += white * (0.75 + n*0.45)
						}
						o = pxLerp(o, pxLerp(sky, horizon, 0.4), haze*(0.45+0.55*pxSmooth(34, 68, uy)))
					case pxMatMid:
						o = (b+n*lx*0.5*lit)*gain*low + lift*0.7
						o = pxLerp(o, horizon*0.8, haze*0.34)
						if white > 0 {
							o += white * (0.55 + n*0.5)
						}
					case pxMatNear:
						o = (b+n*lx*0.45*lit+lit*0.12)*gain*low + lift*0.35
						if white > 0 {
							o += white * (1.25 + n*0.35)
						}
					case pxMatTree:
						o = b + n*lx*0.55*lit + (lit-0.6)*0.12
						if white > 0 {
							if b > 0.4 {
								o += white * 1.9
							} else if b > 0.27 {
								o += white * 0.5
							}
						}
					case pxMatWall:
						o = pxLerp(b-math.Max(0, lx)*0.6*lit-sto*0.35, 1, dim)
					case pxMatSide:
						o = pxLerp(b+math.Max(0, lx)*0.5*lit-sto*0.35, 0.8, dim)
					case pxMatGlass:
						o = pxLerp(0.3, 3.2, lamp)
					default:
						o = b * pxLerp(1, 0.6, night)
						if white > 0 && m == pxMatRoof && b > 0.25 {
							tgt := 2.75
							if b < 0.36 {
								tgt = 2.25
							}
							o = pxLerp(o, tgt, white)
						}
					}
					if murk > 0 {
						deep := 0.3
						switch m {
						case pxMatSky:
							deep = 0.62
						case pxMatFar:
							deep = 0.86
						case pxMatMid:
							deep = 0.66
						}
						drifts := 0.72 + 0.5*pxFbm((ux+h*5)/16, uy/5)
						o = pxLerp(o, mistTone, pxClamp(murk*deep*drifts*pxSmooth(18, 46, uy), 0, 0.92))
					}
					if flash > 0 {
						add := 0.35 + math.Max(0, -n)*0.9
						if m == pxMatSky {
							add = 0.9
						}
						o += flash * add
					}
					sc.tone[i] = o
				}
			}
			if fair > 0.01 {
				for _, c := range pixelClouds {
					ox := c.X + (h-13)*c.Drift
					x0 := int(math.Max(0, math.Floor((ox-25*c.S)*pxK)))
					x1 := int(math.Min(pxCW-1, math.Ceil((ox+25*c.S)*pxK)))
					y0 := int(math.Max(0, math.Floor((c.Y-18*c.S)*pxK)))
					topLit := pxLerp(cloudTone, cloudTone-0.9, sto)
					yEnd := int(math.Round(c.Y * pxK))
					if yEnd > pxWaterR-1 {
						yEnd = pxWaterR - 1
					}
					for y := y0; y <= yEnd; y++ {
						ly := pxUnit(y) - c.Y
						for x := x0; x <= x1; x++ {
							i := y*pxCW + x
							if mat[i] != pxMatSky {
								continue
							}
							pxv := pxUnit(x) - ox
							best := 0.0
							shade := 0.0
							for _, p := range c.Puffs {
								dx := (pxv - p[0]) / p[2]
								dy := (ly - p[1]) / p[2]
								q := 1 - dx*dx - dy*dy
								if q > best {
									best = q
									shade = -dy*0.62 + dx*lx*0.55
								}
							}
							if best <= 0 {
								continue
							}
							if fair*(0.35+math.Min(1, best*2.2)) < pxScreen(x+5, y+3) {
								continue
							}
							under := pxSmooth(-5*c.S, 0.5, ly) * pxLerp(0.95, 0.35, sto)
							wisp := (pxFbm(pxv/2.6+float64(c.Seed), ly/1.5) - 0.5) * 0.7
							sc.tone[i] = pxClamp(topLit+shade*0.75+wisp-under, 0, 3.1) + flash*0.6
						}
					}
				}
			}
			if sto > 0.01 {
				bots := [3]float64{45, 32, 18}
				darks := [3]float64{1, 0.62, 0.22}
				ws := [3]float64{7.2, 10.5, 14}
				for k := 0; k < 3; k++ {
					bot0 := pxLerp(-18-float64(k*4), bots[k], sto)
					drift := h * (3 + float64(k*3))
					for x := 0; x < pxCW; x++ {
						ux := pxUnit(x)
						q := (ux+drift)/ws[k] + float64(k)*1.7
						belly := math.Sqrt(math.Abs(math.Sin(q+math.Sin(q*0.37)*1.2))) * (3 + float64(k)*1.2)
						rag := (pxNoise((ux+drift)/20, 2+float64(k))-0.5)*12 + (pxNoise((ux+drift)/1.8, 8+float64(k))-0.5)*1.6
						bottom := bot0 + belly + rag
						limit := math.Min(float64(pxWaterR), bottom*pxK)
						for y := 0; float64(y) < limit; y++ {
							i := y*pxCW + x
							if mat[i] != pxMatSky {
								continue
							}
							uy := pxUnit(y)
							roll := pxFbm((ux+drift)/10, uy/4+float64(k*5))
							o := darks[k] + (roll-0.45)*0.75 + pxSmooth(9, 0, bottom-uy)*0.62
							o += flash * (0.5 + roll*0.9)
							sc.tone[i] = pxLerp(sc.tone[i], o, pxSmooth(0, 0.3, sto))
						}
					}
				}
				if rain > 0.02 {
					for y := 42 * pxK; y < pxWaterR; y++ {
						for x := 0; x < pxCW; x++ {
							i := y*pxCW + x
							if mat[i] != pxMatSky {
								continue
							}
							q := math.Sin((pxUnit(x) + pxUnit(y)*0.5 + h*9) / 8.5)
							if q > 0.1 {
								sc.tone[i] += math.Min(1.95-sc.tone[i], (q-0.1)*0.6) * rain
							}
						}
					}
				}
			}
			copy(sc.still, sc.tone)
		}
		starry := night * pxClamp01(1-sto*1.3) * (1 - fog*0.6)
		if starry > 0.02 {
			for _, s := range sc.stars {
				ux := pxUnit(s.X)
				uy := pxUnit(s.Y)
				if uy < 25 && ux < 46 {
					continue
				}
				i := s.Y*pxCW + s.X
				if mat[i] != pxMatSky || s.M > starry*1.15-0.1 {
					continue
				}
				if math.Hypot(ux-moon.X, uy-moon.Y) < moonR+3 {
					continue
				}
				twinkle := math.Mod(s.Ph+t/2.4, 1)
				vv := 2.1
				switch {
				case s.M < 0.22:
					vv = 3.2
				case twinkle < 0.16:
					vv = 1.4
				case s.M < 0.6:
					vv = 2.9
				}
				sc.tone[i] = vv
				if s.M >= 0.1 {
					continue
				}
				arm := 1
				if s.M < 0.04 {
					arm = 2
				}
				for a := 1; a <= arm; a++ {
					for q := 0; q < 4; q++ {
						x := s.X
						y := s.Y
						switch q {
						case 0:
							x += a
						case 1:
							x -= a
						case 2:
							y += a
						default:
							y -= a
						}
						if x < 0 || x >= pxCW || y < 0 || y >= pxSH {
							continue
						}
						j := y*pxCW + x
						if mat[j] != pxMatSky {
							continue
						}
						av := 2.0
						if a < arm {
							av = 3
						}
						if av > sc.tone[j] {
							sc.tone[j] = av
						}
					}
				}
			}
		}
		early := pxSmooth(5.8, 6.8, H) * (1 - pxSmooth(8.4, 9.6, H))
		late := pxSmooth(17.4, 18.4, H) * (1 - pxSmooth(20, 20.6, H))
		if lit*(1-snow)*(early+late) > 0.4 {
			for n := 0; n < len(pixelBirds)/2; n++ {
				pxc := int(math.Floor((math.Mod(float64(pixelBirds[n*2])+t*16.25, 156) - 9) * pxK))
				pyc := int(math.Round((float64(pixelBirds[n*2+1]) + math.Sin(t*2.618+float64(n))*1.2) * pxK))
				wings := pixelWingsDown
				if int(math.Floor(t*6+float64(n)*1.7))%4 < 2 {
					wings = pixelWingsUp
				}
				for q := 0; q+1 < len(wings); q += 2 {
					x := pxc + wings[q]
					y := pyc + wings[q+1]
					if x >= 0 && x < pxCW && y >= 0 && y < pxSH && mat[y*pxCW+x] == pxMatSky {
						sc.tone[y*pxCW+x] = 0
					}
				}
			}
		}
		smoke := pxClamp01(lamp*(1-rain*0.6) + mist*0.5)
		if smoke > 0.05 {
			for n := 0; n < 12; n++ {
				a := math.Mod(float64(n)/12+t/2.4, 1)
				pxc := (pxHouseX + 16.2 + math.Sin(a*5+float64(n))*(0.6+a*1.5) + a*(7+wind*14)) * pxK
				pyc := (pxHouseY - 0.6 - a*17*(1-wind*0.55)) * pxK
				rad := (0.5 + a*2.5) * pxK
				x0 := int(math.Max(0, math.Floor(pxc-rad)))
				y0 := int(math.Max(0, math.Floor(pyc-rad)))
				for y := y0; float64(y) <= pyc+rad; y++ {
					for x := x0; float64(x) <= pxc+rad && x < pxCW; x++ {
						dx := float64(x) - pxc
						dy := float64(y) - pyc
						if dx*dx+dy*dy > rad*rad {
							continue
						}
						i := y*pxCW + x
						if mat[i] < pxMatWall {
							sc.tone[i] += (1 - a) * 0.6 * smoke
						}
					}
				}
			}
		}
		if mist > 0.02 {
			for y := 52 * pxK; y < pxWaterR; y++ {
				uy := pxUnit(y)
				for x := 0; x < pxCW; x++ {
					i := y*pxCW + x
					if mat[i] > pxMatTree {
						continue
					}
					ux := pxUnit(x)
					shoreD := (uy - 67) / 3.2
					shore := math.Exp(-shoreD*shoreD) * 0.85
					above := math.Exp(-math.Pow((uy-60-math.Sin(ux/17)*1.5)/2, 2)) * 0.5
					nv := 0.55 + 0.6*pxFbm((ux+h*5)/12, uy/2.5)
					lie := (shore + above*pxSmooth(90, 40, ux)) * nv * mist
					sc.tone[i] = pxLerp(sc.tone[i], mistTone, pxClamp01(lie))
				}
			}
		}
		bySun := sun.Up && daylight > 0.3
		lightX := moon.X
		lightK := 0.0
		if bySun {
			lightX = sun.X
			lightK = daylight * skyOn * glitter
		} else if moon.Up {
			lightK = night * 0.95 * (1 - sto)
		}
		for y := pxWaterR; y < pxSH; y++ {
			n := y - pxWaterR
			d := float64(n) / pxK
			u := float64(n) / float64(pxSH-pxWaterR)
			amp := (0.4 + d*0.085) * (1 + wind*0.9)
			row := n + int(math.Floor(t*2.5+1e-6))%24
			wob := math.Sin(d*1.15+t*5.235)*0.6 + math.Sin(d*0.47-t*2.618+1)*0.9 + math.Sin(float64(n)*1.9+t*5.235)*0.45
			sy := pxWaterR - 1 - int(math.Round(float64(n)*1.55))
			if sy < 0 {
				sy = 0
			}
			if sy > pxWaterR-1 {
				sy = pxWaterR - 1
			}
			for x := 0; x < pxCW; x++ {
				i := y*pxCW + x
				if mat[i] != pxMatWater {
					sc.tone[i] = base[i] * pxLerp(1, 0.6, night)
					continue
				}
				ux := pxUnit(x)
				chop := math.Sin(ux*0.33+d*0.9+t*2.618)*0.5 + math.Sin(ux*0.17-d*0.6-t*5.235)*0.5
				sx := int(pxClamp(math.Round(float64(x)+(wob+chop*0.9)*amp*pxK), 0, pxCW-1))
				o := sc.tone[sy*pxCW+sx]
				o = pxLerp(o, pxLerp(horizon, top, u), 0.16+u*0.14) - 0.22 - u*0.2
				glint := pxNoise(ux/(5+u*4)+float64(row)*3.7, float64(n)*(0.8-u*0.35)) + math.Sin(d*2.1+ux*0.05+t*2.618)*0.12
				if glint > 0.76-wind*0.1 {
					o += 0.42 * (1 - rain*0.7)
				} else if glint < 0.2 {
					o -= 0.27 * (1 - rain*0.7)
				}
				if lightK > 0.02 {
					dx := math.Abs(ux-lightX+wob*1.2) / (2.2 + d*0.4)
					if dx < 1.5 {
						band := math.Sin(float64(n)*(1.9-u*0.5) - t*5.235 + math.Sin(ux*0.8+d)*1.2)
						kk := (1.35 - dx) * lightK
						if (band*0.5+0.5)*kk > 0.36 {
							o = math.Max(o, 2.1+kk*1.1)
						}
					}
				}
				sc.tone[i] = o + flash*0.5
			}
		}
		copy(sc.moved, sc.tone)
		sc.keptDay = day
		sc.keptH = h
		sc.keptFlash = flash
		sc.keptT = t
	}
	if rain > 0.02 {
		count := int(math.Round(float64(len(sc.rings)) * rain))
		for _, p := range sc.rings[:count] {
			arg := rainT/p.Per + p.Ph
			a := arg - math.Floor(arg)
			cycle := math.Floor(arg)
			cx := math.Mod(p.X+cycle*37, pxUnits)
			near := (p.Y - pxShore) / 34
			rx := (0.8 + a*(2.2+near*6)) * pxK
			ry := rx * (0.26 + near*0.1)
			steps := int(math.Ceil(rx * 5))
			for q := 0; q < steps; q++ {
				an := float64(q) / float64(steps) * 2 * math.Pi
				x := int(math.Round(cx*pxK + math.Cos(an)*rx))
				y := int(math.Round(p.Y*pxK + math.Sin(an)*ry))
				if x < 0 || x >= pxCW || y < pxWaterR+2 || y >= pxSH {
					continue
				}
				i := y*pxCW + x
				if mat[i] == pxMatWater {
					sc.tone[i] = math.Max(sc.tone[i], 3.2-a*1.5)
				}
			}
			if a < 0.2 {
				x := int(pxClamp(math.Round(cx*pxK), 1, pxCW-2))
				y := int(math.Round(p.Y * pxK))
				if a < 0.1 {
					y -= 4
				} else {
					y -= 2
				}
				if y >= 0 && y+1 < pxSH {
					sc.tone[y*pxCW+x] = 3
					sc.tone[(y+1)*pxCW+x] = 3
					ox := x - 1
					if a < 0.1 {
						ox = x + 1
					}
					sc.tone[(y+1)*pxCW+ox] = 2.6
				}
			}
		}
	}
	by := pxWaterR + 8*pxK
	if math.Max(rain, wind) > 0.4 && math.Sin(t*5.235) > 0 {
		by++
	}
	bx := 51 * pxK
	wood := pxLerp(2.9, 1.5, math.Max(night, sto*0.6))
	partTone := func(ch byte) (float64, bool) {
		switch ch {
		case 'h':
			return wood, true
		case 'm':
			return wood * 0.55, true
		case 's':
			return wood * 0.75, true
		case 'k':
			return 0.2, true
		case 'L':
			return pxLerp(2.6, 1.3, night), true
		case 'R':
			return pxLerp(2.6, 1.3, night), true
		}
		return 0, false
	}
	for j, line := range pixelBoat {
		for k := 0; k < len(line); k++ {
			if v, ok := partTone(line[k]); ok {
				sc.tone[(by+j)*pxCW+bx+k] = v
			}
		}
	}
	for j := 0; j < 3; j++ {
		for k := 4 + j; k < 22-j; k++ {
			sway := int(math.Round(math.Sin(t*5.235+float64(k)*0.5+float64(j)) * 1.2))
			i := (by+6+j)*pxCW + bx + k + sway
			if j < 2 || k%3 != 0 {
				sc.tone[i] = math.Min(sc.tone[i], 0.5+float64(j)*0.3)
			}
		}
	}
	for y := 0; y < pxSH; y++ {
		for x := 0; x < pxCW; x++ {
			i := y*pxCW + x
			if bank[i] != 0 {
				v := uint8(0)
				if settled > 0 && y > 0 && bank[i-pxCW] == 0 && settled*0.9 > pxScreen(x, y) {
					if night > 0.5 {
						v = 2
					} else {
						v = 3
					}
				}
				sc.idx[i] = v
				continue
			}
			v := pxClamp(sc.tone[i], 0, 3)
			f := math.Floor(v)
			fr := pxClamp01((v - f - 0.06) / 0.88)
			iv := int(f)
			if fr > pxScreen(x, y) {
				iv++
			}
			if iv > 3 {
				iv = 3
			}
			sc.idx[i] = uint8(iv)
		}
	}
	clearX := func(x int) int {
		if x > 74*pxK {
			return 41 * pxK
		}
		return 25 * pxK
	}
	if rain > 0.02 {
		count := int(math.Round(float64(len(sc.drops)) * rain))
		for _, p := range sc.drops[:count] {
			y0 := int(math.Floor(math.Mod(p.Y+rainT*p.V, pxSH)))
			length := 6
			if p.Near {
				length = 11
			}
			for j := 0; j < length; j++ {
				yy := y0 - j
				xx := int(math.Round(p.X - 14*pxK - float64(yy)*0.34))
				if yy < clearX(xx) || yy >= pxSH-1 || xx < 0 || xx >= pxCW {
					continue
				}
				i := yy*pxCW + xx
				if bank[i] == 0 {
					nv := int(sc.idx[i]) + 1
					if p.Near {
						nv = int(sc.idx[i]) + 2
					}
					if nv > 3 {
						nv = 3
					}
					sc.idx[i] = uint8(nv)
				}
			}
		}
	}
	if snow > 0.02 {
		count := int(math.Round(float64(len(sc.flakes)) * snow))
		for _, p := range sc.flakes[:count] {
			y := int(math.Floor(math.Mod(p.Y+t*p.V, pxSH)))
			x := int(math.Round(math.Mod(p.X+math.Sin(t*1.3+p.Sway)*5+pxCW, pxCW)))
			if y < clearX(x) {
				continue
			}
			size := 1
			if p.Size > 0.86 {
				size = 3
			} else if p.Size > 0.5 {
				size = 2
			}
			for j := 0; j < size; j++ {
				for k := 0; k < size; k++ {
					if size == 3 && j != 1 && k != 1 {
						continue
					}
					if y+j < pxSH-1 && x+k < pxCW {
						v := uint8(2)
						if size > 1 {
							v = 3
						}
						sc.idx[(y+j)*pxCW+x+k] = v
					}
				}
			}
		}
	}
	if state.Bolt {
		for q := 0; q+2 < len(pixelBolt); q += 3 {
			byy := pixelBolt[q+1]
			bw := pixelBolt[q+2]
			for k := 0; k < bw; k++ {
				xx := pixelBolt[q] + k
				if xx >= 0 && xx < pxCW && byy >= 0 && byy < pxSH {
					sc.idx[byy*pxCW+xx] = 3
				}
			}
		}
	}
	for i := pxSH * pxCW; i < len(sc.idx); i++ {
		sc.idx[i] = 0
	}
}
