//go:build devbadge

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

var devBranch string

const (
	devBadgeInset      = 8
	devBadgeHeight     = 22
	devBadgePadX       = 10
	devBadgeGap        = 5
	devCopyBtnSize     = 16
	devCopyInset       = 6
	devBadgeFont       = 10
	devBadgeBand       = 34
	devSuffixBranchMax = 32
	devGitCommandLimit = 2 * time.Second
	devCopyFlash       = 1200 * time.Millisecond
)

var (
	devBadgeBg     = ui.RGBA(0, 0, 0, 0.88)
	devBadgeFg     = ui.RGBA(255, 255, 255, 1)
	devBadgeHover  = ui.RGBA(255, 255, 255, 0.16)
	devBranchOnce  sync.Once
	devBranchValue string
	devCopiedAt    time.Time
	devCopyBranch  = func(branch string) {
		_ = mygo.Clipboard.Write(transfer.TextData(branch))
	}
)

func devBranchName() string {
	devBranchOnce.Do(func() {
		devBranchValue = devBranch
		if devBranchValue == "" {
			devBranchValue = gitBranchName()
		}
	})
	return devBranchValue
}

func gitBranchName() string {
	for _, root := range gitRoots() {
		if b, ok := gitOutput(root, "branch", "--show-current"); ok && b != "" {
			return b
		}
		if b, ok := gitOutput(root, "rev-parse", "--short", "HEAD"); ok && b != "" {
			return b
		}
	}
	return ""
}

func gitRoots() []string {
	roots := []string{}
	if exe, err := os.Executable(); err == nil {
		roots = append(roots, filepath.Dir(exe))
	}
	if cwd, err := os.Getwd(); err == nil {
		roots = append(roots, cwd)
	}
	return roots
}

func gitOutput(root string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), devGitCommandLimit)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}

func devSuffix(branch string) string {
	if branch == "" {
		return ""
	}
	return " [" + truncateRunes(branch, devSuffixBranchMax) + "]"
}

func devTraySuffix() string { return devSuffix(devBranchName()) }

func devTitle(branch string) []*mygo.MenuItem {
	if branch == "" {
		return nil
	}
	return []*mygo.MenuItem{{ID: "dev-branch", Label: branch, Disabled: true}, mygo.Separator()}
}

func devMenuTitle() []*mygo.MenuItem { return devTitle(devBranchName()) }

func (w *widget) devFaceBand() float32 {
	if w.now != nil || devBranchName() == "" {
		return 0
	}
	return devBadgeBand
}

func (w *widget) devBadge(c *ui.Context) {
	if w.now != nil {
		return
	}
	w.devBadgeBranch(c, devBranchName())
}

func (w *widget) devBadgeBranch(c *ui.Context, branch string) {
	if branch == "" {
		return
	}
	span := ui.Span{Text: branch, Font: "Segoe UI, SF Pro Text, Helvetica Neue, Arial", Size: devBadgeFont, Weight: 600, Color: devBadgeFg}
	tw, _ := centeredSpanSize(span)
	width := devBadgePadX + tw + devBadgeGap + devCopyBtnSize + devCopyInset
	left := (float32(w.windowSize) - width) / 2
	if left < devBadgeInset {
		left = devBadgeInset
	}
	pill := ui.Box(c.Key("dev-badge")).Label(branch).
		Absolute().Left(left).Bottom(devBadgeInset).
		Width(width).Height(devBadgeHeight)
	pill.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, devBadgeBg, radiusPill)
		drawCenteredSpan(p, r.X+devBadgePadX+tw/2, r.Y+r.H/2, span)
	})
	copied := !devCopiedAt.IsZero() && time.Since(devCopiedAt) < devCopyFlash
	if copied {
		c.AnimationFrame()
	}
	pill.Children(func() {
		btn := ui.ButtonBase(c.Key("dev-badge-copy")).Label("copy branch name").
			Absolute().Right(devCopyInset).Top((devBadgeHeight - devCopyBtnSize) / 2).
			Width(devCopyBtnSize).Height(devCopyBtnSize)
		hovered := btn.Hovered()
		pressed := btn.Pressed()
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if hovered || pressed {
				var bg ui.Path
				bg.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2)
				p.FillPath(&bg, devBadgeHover)
			}
			drawCopyGlyph(p, r, copied, pressed)
		})
		btn.OnClick(func() {
			devCopyBranch(branch)
			devCopiedAt = time.Now()
		})
	})
}

func drawCopyGlyph(p *ui.Painter, r ui.Rect, copied, pressed bool) {
	fg := devBadgeFg
	if pressed {
		fg = fg.Alpha(0.7)
	}
	if copied {
		var path ui.Path
		path.MoveTo(r.X+r.W*0.22, r.Y+r.H*0.54)
		path.LineTo(r.X+r.W*0.43, r.Y+r.H*0.74)
		path.LineTo(r.X+r.W*0.78, r.Y+r.H*0.32)
		p.StrokePath(&path, 1.6, fg)
		return
	}
	back := ui.Rect{X: r.X + r.W*0.34, Y: r.Y + r.H*0.14, W: r.W * 0.5, H: r.H * 0.5}
	front := ui.Rect{X: r.X + r.W*0.16, Y: r.Y + r.H*0.34, W: r.W * 0.5, H: r.H * 0.5}
	p.Stroke(back, fg, 2, 1.3)
	p.Fill(front, devBadgeBg, 2)
	p.Stroke(front, fg, 2, 1.3)
}

var devRisoState int

func devFaceMenuExtraHeight() float32 { return 28 }

func devRisoPhaseOverride() (risoPhase, bool) {
	switch devRisoState {
	case 1:
		return risoPhaseChristmasDay, true
	case 2:
		return risoPhaseAfterglow, true
	}
	return 0, false
}

func devRisoPreviewText(lang Lang) string {
	zh := lang.code() == langZH
	switch devRisoState {
	case 1:
		if zh {
			return "预览：午夜套印"
		}
		return "Preview: Midnight overprint"
	case 2:
		if zh {
			return "预览：余温卡片"
		}
		return "Preview: Afterglow"
	}
	if zh {
		return "预览：自动"
	}
	return "Preview: Auto"
}

func (w *widget) devRisoPreviewRow(c *ui.Context) {
	label := devRisoPreviewText(w.lang)
	anim := ui.Animation{Duration: dropdownRowColorAnim, Ease: ui.EaseOut}
	ui.Row(c).Key("dev-riso-preview-row").FillWidth().AlignItems(ui.Center).Gap(2).Children(func() {
		b := ui.ButtonBase(c.Key("dev-riso-preview-item")).Grow(1).Height(24).Padding(0, 8).Radius(radiusButton).Label(label).Justify(ui.Start)
		hovered := b.Hovered()
		targetBg := ui.RGBA(255, 255, 255, 0.04)
		if hovered {
			targetBg = controlHoverBg
			if b.Pressed() {
				targetBg = controlPressBg
			}
		}
		b.Background(b.AnimateColor("bg", targetBg, anim))
		fg := b.AnimateColor("fg", idleLabelColor.Alpha(0.72), anim)
		b.Children(func() {
			centeredUI(c, label, 10, 600, fg)
		})
		b.OnClick(func() {
			devRisoState = (devRisoState + 1) % 3
			w.notifyChanged()
		})
	})
}
