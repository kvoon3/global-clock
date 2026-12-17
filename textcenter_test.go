package main

import (
	"global-clock/clock"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDrawCenteredSpanOpticalCenter(t *testing.T) {
	spans := []struct {
		name string
		span ui.Span
		tol  float64
	}{
		{"update11", ui.Span{Text: "Update available · v0.3.0", Size: 11, Weight: 600}, 1.2},
		{"noticeZH11", ui.Span{Text: "有可用更新 · v0.3.0", Size: 11, Weight: 600}, 1.2},
		{"placeZH10", ui.Span{Text: "上海", Size: 10, Weight: 600, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial"}, 1.2},
		{"format", ui.Span{Text: "24h", Size: 9.24, Weight: 700, Font: "Bahnschrift, DIN Alternate, Segoe UI"}, 1.2},
		{"flipdate", ui.Span{Text: "MON 15", Size: 10.5, Weight: 600, Font: "SF Pro Text, Segoe UI, Helvetica Neue, Arial"}, 1.2},
		{"flipdatezh", ui.Span{Text: "周一 15 · 下午", Size: 10.5, Weight: 600, Font: "SF Pro Text, Segoe UI, Helvetica Neue, Arial"}, 1.2},
		{"script", ui.Span{Text: "14:00", Size: 60, Weight: 600, Font: handFont}, 1.2},
		{"descender", ui.Span{Text: "Belgrade", Size: 10, Weight: 600, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial"}, 2.0},
	}
	const cx, cy = 200, 60
	for _, tc := range spans {
		sp := tc.span
		sp.Color = ui.RGBA(0, 0, 0, 1)
		tt := ui.NewTesterWith(func(c *ui.Context) {
			root := c.Root()
			root.Background(ui.Transparent)
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				drawCenteredSpan(p, cx, cy, sp)
			})
		}, 400, 120, ui.TesterOptions{Now: time.Unix(0, 0)})
		tt.Frame()
		img := tt.Image()
		top, bottom, n := 9999, -1, 0
		for y := 0; y < 120; y++ {
			for x := 0; x < 400; x++ {
				if pixelAt(img, x, y).A > 80 {
					n++
					if y < top {
						top = y
					}
					if y > bottom {
						bottom = y
					}
				}
			}
		}
		if n == 0 {
			t.Errorf("%s: no ink rendered", tc.name)
			continue
		}
		center := float64(top+bottom) / 2
		target := 59.5
		if diff := center - target; diff < -tc.tol || diff > tc.tol {
			t.Errorf("%s: ink center %.1f, target %.1f (diff %+.1fpx, tol %.1f)", tc.name, center, target, diff, tc.tol)
		}
	}
}

func TestCenteredUIButtonLabels(t *testing.T) {
	cases := []struct {
		name string
		text string
		size float32
		h    float32
	}{
		{"en13", "Check for Updates", 13, 34},
		{"zh13", "检查更新", 13, 34},
		{"en12", "12-hour", 12, 30},
		{"zh12", "24 小时制", 12, 30},
		{"en11", "Update available · v0.3.0", 11, 28},
		{"zh11", "有可用更新 · v0.3.0", 11, 28},
	}
	for _, tc := range cases {
		text, size, h := tc.text, tc.size, tc.h
		tt := ui.NewTesterWith(func(c *ui.Context) {
			root := c.Root()
			root.Background(ui.Transparent)
			ui.Row(c).Fill().Center().Children(func() {
				ui.ButtonBase(c.Key("b")).Height(h).Width(200).Children(func() {
					centeredUI(c, text, size, 600, ui.RGBA(255, 255, 255, 1))
				})
			})
		}, 200, int(h)+40, ui.TesterOptions{Now: time.Unix(0, 0)})
		tt.Frame()
		img := tt.Image()
		minY, maxY, n := 9999, -1, 0
		for y := 0; y < int(h)+40; y++ {
			for x := 0; x < 200; x++ {
				p := pixelAt(img, x, y)
				if p.A > 80 && p.R > 80 {
					n++
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		if n == 0 {
			t.Errorf("%s: no ink rendered", tc.name)
			continue
		}
		center := float64(minY+maxY) / 2
		target := 20 + float64(h)/2 - 0.5
		if diff := center - target; diff < -1.2 || diff > 1.2 {
			t.Errorf("%s: text center %.1f, button center %.1f (diff %+.1fpx)", tc.name, center, target, diff)
		}
	}
}

func TestFlipDateBadgeTextCentered(t *testing.T) {
	now := time.Date(2026, 6, 15, 16, 42, 0, 0, clock.Belgrade)
	for _, size := range []int{320, 480} {
		for _, lang := range []Lang{langEN, langZH} {
			for _, hour12 := range []bool{false, true} {
				for _, dark := range []bool{false, true} {
					w := &widget{face: faceFlip, lang: lang, hour12: hour12, systemDark: dark, pinned: defaultPinned}
					tt := ui.NewTesterWith(w.view, size, size, ui.TesterOptions{Now: now})
					tt.Frame()
					img := tt.Image()
					inset := toolbarHeightFor(float32(size))
					r := ui.Rect{X: 0, Y: inset, W: float32(size), H: float32(size) - inset - w.devFaceBand()}
					badge, _ := flipBadgeLayout(r, now, hour12, lang, flipPalette(dark))
					_, _, _, u := faceMetrics(r)
					top, bottom, n := 9999, -1, 0
					for y := int(badge.Y) + 2; y < int(badge.Y+badge.H)-2; y++ {
						for x := int(badge.X) + int(5*u); x < int(badge.X+badge.W)-int(5*u); x++ {
							c := pixelAt(img, x, y)
							ink := c.A > 200 && c.R < 100 && c.G < 100 && c.B < 100
							if dark {
								ink = c.A > 200 && c.R > 170 && c.G > 160 && c.B > 145
							}
							if ink {
								n++
								if y < top {
									top = y
								}
								if y > bottom {
									bottom = y
								}
							}
						}
					}
					if n < 20 {
						t.Errorf("size %d lang %s hour12=%v dark=%v: badge text ink pixels=%d, want visible date badge", size, lang, hour12, dark, n)
						continue
					}
					center := float64(top+bottom) / 2
					badgeCenter := float64(badge.Y) + float64(badge.H)/2 - 0.5
					diff := center - badgeCenter
					if diff < -1.5 || diff > 1.5 {
						t.Errorf("size %d lang %s hour12=%v dark=%v: date badge text center %.1f, badge center %.1f (diff %+.1fpx)", size, lang, hour12, dark, center, badgeCenter, diff)
					}
				}
			}
		}
	}
}
