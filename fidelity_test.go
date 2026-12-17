package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	xdraw "golang.org/x/image/draw"

	"github.com/egoist/mygo/ui"
	"global-clock/clock"
)

const fidelityW = 392
const fidelityH = 476

type fidelityCase struct {
	face       int
	reference  string
	target     float64
	crop       image.Rectangle
	renderCrop image.Rectangle
}

func renderFaceAlone(face int, now time.Time, dark bool) image.Image {
	scale := 2
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			drawWatchFaceForTest(p, r, face, now, dark)
		})
	}, fidelityW*scale, fidelityH*scale, ui.TesterOptions{})
	tt.Frame()
	src := tt.Image()
	fitted := image.NewRGBA(image.Rect(0, 0, fidelityW, fidelityH))
	xdraw.CatmullRom.Scale(fitted, fitted.Bounds(), src, src.Bounds(), xdraw.Src, nil)
	return fitted
}

func drawWatchFaceForTest(p *ui.Painter, r ui.Rect, face int, now time.Time, dark bool) {
	switch face {
	case faceNumeralsDuo:
		drawNumeralsDuoFace(p, r, now)
	case faceNumeralsMono:
		drawNumeralsMonoFace(p, r, now)
	case faceStripes:
		drawStripesFace(p, r, now)
	case faceTypograph:
		drawTypographFace(p, r, now)
	case faceCalifornia:
		drawCaliforniaFace(p, r, now, dark)
	case faceGMT:
		drawGMTFace(p, r, now)
	case faceContour:
		drawContourFace(p, r, now)
	case faceExactograph:
		drawExactographFace(p, r, now)
	}
}

func loadFidelityReference(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("official reference imagery not available: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Skipf("reference imagery unreadable: %v", err)
	}
	crop := img.(interface {
		SubImage(r image.Rectangle) image.Image
	}).SubImage(image.Rect(24, 6, 416, 482))
	flat := image.NewRGBA(image.Rect(0, 0, crop.Bounds().Dx(), crop.Bounds().Dy()))
	for y := 0; y < crop.Bounds().Dy(); y++ {
		for x := 0; x < crop.Bounds().Dx(); x++ {
			flat.Set(x, y, crop.At(crop.Bounds().Min.X+x, crop.Bounds().Min.Y+y))
		}
	}
	return flat
}

func agreementScore(a, b image.Image) float64 {
	bestOff, best := 0, 0.0
	for dy := -16; dy <= 16; dy += 4 {
		for dx := -16; dx <= 16; dx += 4 {
			if s := agreementScoreTol(shiftedImage(a, dx, dy), b, fidelityTolerance); s > best {
				best, bestOff = s, dy*100+dx
			}
		}
	}
	cdy, cdx := bestOff/100, bestOff%100
	for _, dy := range []int{cdy - 3, cdy - 2, cdy - 1, cdy, cdy + 1, cdy + 2, cdy + 3} {
		for _, dx := range []int{cdx - 3, cdx - 2, cdx - 1, cdx, cdx + 1, cdx + 2, cdx + 3} {
			if s := agreementScoreTol(shiftedImage(a, dx, dy), b, fidelityTolerance); s > best {
				best = s
			}
		}
	}
	return best
}

func shiftedImage(img image.Image, dx, dy int) image.Image {
	bounds := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			sx, sy := x-dx, y-dy
			if sx < bounds.Min.X || sy < bounds.Min.Y || sx >= bounds.Max.X || sy >= bounds.Max.Y {
				continue
			}
			out.Set(x, y, img.At(sx, sy))
		}
	}
	return out
}

func agreementScoreTol(a, b image.Image, tol int) float64 {
	bounds := a.Bounds()
	w, h := float64(bounds.Dx()), float64(bounds.Dy())
	inCorner := func(x, y int) bool {
		fx, fy := float64(x)/w, float64(y)/h
		if fx < 0.18 && fy < 0.176 {
			return true
		}
		if fx > 0.82 && fy < 0.176 {
			return true
		}
		if fx < 0.18 && fy > 0.824 {
			return true
		}
		if fx > 0.82 && fy > 0.824 {
			return true
		}
		return false
	}
	n, hit := 0, 0
	for y := bounds.Min.Y + int(h*0.095); y < bounds.Max.Y-int(h*0.09); y++ {
		for x := bounds.Min.X + int(w*0.055); x < bounds.Max.X-int(w*0.055); x++ {
			if inCorner(x-bounds.Min.X, y-bounds.Min.Y) {
				continue
			}
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			dr := absFidelity(int(ar/257) - int(br/257))
			dg := absFidelity(int(ag/257) - int(bg/257))
			db := absFidelity(int(ab/257) - int(bb/257))
			if maxFidelity(maxFidelity(dr, dg), db) <= tol {
				hit++
			}
			n++
		}
	}
	return float64(hit) / float64(n) * 100
}

const fidelityTolerance = 24

func fidelitySweep(a, b image.Image) string {
	s := ""
	for _, tol := range []int{16, 24, 32, 48, 64} {
		s += fmt.Sprintf("tol%d=%.1f%% ", tol, agreementScoreTol(a, b, tol))
	}
	return s
}

func absFidelity(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxFidelity(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func TestFaceFidelityAgainstOfficialImagery(t *testing.T) {
	now := time.Date(2026, 6, 15, 10, 9, 30, 0, clock.Belgrade)
	cases := []fidelityCase{
		{faceNumeralsDuo, ".refs/research/guide/img/numerals-duo-01.png", 91, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceNumeralsMono, ".refs/research/guide/img/numerals-mono-01.png", 68, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceStripes, ".refs/research/guide/img/stripes-01.png", 92, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceTypograph, ".refs/research/guide/img/typograph-01.png", 63, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceCalifornia, ".refs/research/guide/img/california-01.png", 78, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceGMT, ".refs/research/guide/img/gmt-01.png", 38, image.Rect(17, 68, 353, 404), image.Rect(28, 70, 364, 406)},
		{faceContour, ".refs/research/guide/img/contour-01.png", 84, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
		{faceExactograph, ".refs/research/guide/img/exactograph-01.png", 42, image.Rect(0, 0, 392, 476), image.Rect(0, 0, 392, 476)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(faceNames[tc.face], func(t *testing.T) {
			official := loadFidelityReference(t, tc.reference)
			rendered := cropToRect(renderFaceAlone(tc.face, now, false), tc.renderCrop)
			official = cropToRect(official, tc.crop)
			saveFidelityRender(t, faceNames[tc.face], rendered)
			saveFidelityDiff(t, faceNames[tc.face], rendered, official)
			score := agreementScore(rendered, official)
			structural := agreementScoreTol(downscale(rendered, 98, 119), downscale(official, 98, 119), 16)
			ssim := ssimScore(rendered, official, 8)
			t.Logf("%s ssim %.4f | structural %.2f%% | pixel %.2f%%", faceNames[tc.face], ssim, structural, score)
			if score < tc.target {
				t.Errorf("%s pixel fidelity %.2f%%, want >= %.2f%% (structural %.2f%%, ssim %.4f)", faceNames[tc.face], score, tc.target, structural, ssim)
			}
		})
	}
}

func cropToRect(img image.Image, rect image.Rectangle) image.Image {
	bounds := img.Bounds()
	rect = rect.Intersect(bounds)
	flat := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	for y := 0; y < rect.Dy(); y++ {
		for x := 0; x < rect.Dx(); x++ {
			flat.Set(x, y, img.At(bounds.Min.X+rect.Min.X+x, bounds.Min.Y+rect.Min.Y+y))
		}
	}
	return flat
}

func ssimScore(a, b image.Image, window int) float64 {
	bounds := a.Bounds()
	const l = 255.0
	c1, c2 := (0.01*l)*(0.01*l), (0.03*l)*(0.03*l)
	total, count := 0.0, 0
	for wy := bounds.Min.Y; wy+window <= bounds.Max.Y; wy += window / 2 {
		for wx := bounds.Min.X; wx+window <= bounds.Max.X; wx += window / 2 {
			var sa, sb, sa2, sb2, sab float64
			n := float64(window * window)
			for y := wy; y < wy+window; y++ {
				for x := wx; x < wx+window; x++ {
					ar, ag, ab, _ := a.At(x, y).RGBA()
					br, bg, bb, _ := b.At(x, y).RGBA()
					lumA := (float64(ar) + float64(ag) + float64(ab)) / 3 / 257
					lumB := (float64(br) + float64(bg) + float64(bb)) / 3 / 257
					sa += lumA
					sb += lumB
					sa2 += lumA * lumA
					sb2 += lumB * lumB
					sab += lumA * lumB
				}
			}
			muA, muB := sa/n, sb/n
			varA := sa2/n - muA*muA
			varB := sb2/n - muB*muB
			covAB := sab/n - muA*muB
			total += ((2*muA*muB + c1) * (2*covAB + c2)) / ((muA*muA + muB*muB + c1) * (varA + varB + c2))
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}

func downscale(img image.Image, w, h int) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	return out
}

func saveFidelityDiff(t *testing.T, name string, rendered, official image.Image) {
	t.Helper()
	dir := ".refs/harness/fidelity"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	bounds := rendered.Bounds()
	out := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ar, ag, ab, _ := rendered.At(x, y).RGBA()
			br, bg, bb, _ := official.At(x, y).RGBA()
			dr := absFidelity(int(ar/257) - int(br/257))
			dg := absFidelity(int(ag/257) - int(bg/257))
			db := absFidelity(int(ab/257) - int(bb/257))
			if maxFidelity(maxFidelity(dr, dg), db) <= 24 {
				out.Set(x, y, color.RGBA{0, 0, 0, 255})
				continue
			}
			shade := uint8(min(255, 40+3*maxFidelity(maxFidelity(dr, dg), db)))
			out.Set(x, y, color.RGBA{shade, 0, 0, 255})
		}
	}
	f, err := os.Create(fmt.Sprintf("%s/%s-diff.png", dir, name))
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, out)
}

func saveFidelityRender(t *testing.T, name string, img image.Image) {
	t.Helper()
	dir := ".refs/harness/fidelity"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.Create(fmt.Sprintf("%s/%s.png", dir, name))
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}
