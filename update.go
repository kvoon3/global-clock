package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	updWindowW    = 480
	updWindowH    = 420
	updPadX       = 24
	updPadY       = 22
	updContentW   = updWindowW - 2*updPadX
	releasesURL   = "https://github.com/kvoon3/global-clock/releases"
	updCheckEvery = 24 * time.Hour
)

var (
	updBg      = ui.Hex("#f7f2e8")
	updPanel   = ui.Hex("#efe8d9")
	updInk     = ui.Hex("#26241f")
	updMuted   = ui.Hex("#766e60")
	updTrack   = ui.Hex("#e0d7c4")
	updCream   = ui.Hex("#f7f2e8")
	updBorder  = ui.Hex("#d6cdbc")
	updHover   = ui.Hex("#ebe3d3")
	updPressed = ui.Hex("#e0d6c2")
	updPrimary = ui.Hex("#3a362e")
)

//go:embed resources/icon.png
var updateIconPNG []byte

var updateIconBitmap, _ = ui.DecodeBitmap(updateIconPNG)

type updateState int

const (
	updDisabled updateState = iota
	updChecking
	updUpToDate
	updAvailable
	updDownloading
	updInstalled
	updError
)

type updateModel struct {
	state         updateState
	current       string
	heading       string
	message       string
	detail        string
	date          string
	latestVersion string
	notes         []string
	progress      float32
	downloaded    int64
	total         int64
	retryInstall  bool
}

type appUpdater struct {
	mu             sync.Mutex
	main           *widget
	mainWin        *mygo.Window
	win            *mygo.Window
	model          updateModel
	latest         *mygo.Update
	checking       bool
	installing     bool
	downloadCancel context.CancelFunc
}

func newAppUpdater(main *widget, mainWin *mygo.Window) *appUpdater {
	return &appUpdater{
		main:    main,
		mainWin: mainWin,
		model:   updateModel{state: updChecking, current: mygo.App.Version(), heading: "Checking for updates"},
	}
}

func (u *appUpdater) startBackground() {
	if !mygo.Updater.Enabled() {
		return
	}
	go func() {
		timer := time.NewTimer(10 * time.Second)
		defer timer.Stop()
		for range timer.C {
			wait := updCheckEvery
			u.mu.Lock()
			busy := u.checking || u.installing
			u.mu.Unlock()
			if !busy {
				_, err := u.checkOnce()
				if err != nil && !isMissingRelease(err) {
					wait = time.Hour
				}
			}
			timer.Reset(wait)
		}
	}()
}

func (u *appUpdater) checkOnce() (*mygo.Update, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return mygo.Updater.Check(ctx)
}

// open shows the update window and checks for a newer release.
func (u *appUpdater) open() {
	u.mu.Lock()
	win := u.win
	state := u.model.state
	u.mu.Unlock()
	if win != nil {
		win.Show()
		win.Focus()
		if state != updDownloading && state != updInstalled && state != updDisabled {
			go u.beginCheck(true)
		}
		return
	}
	enabled := mygo.Updater.Enabled()
	u.mu.Lock()
	current := mygo.App.Version()
	if !enabled {
		u.model = disabledModel(current)
	} else {
		u.model = updateModel{
			state:   updChecking,
			current: current,
			heading: "Checking for updates",
			message: "Looking for the latest release on GitHub…",
			detail:  "This usually takes a moment.",
		}
	}
	u.mu.Unlock()
	win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "Software Update",
		Width:             updWindowW,
		Height:            updWindowH,
		UseContentSize:    true,
		DisableResize:     true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		Content:           ui.View(u.view),
	})
	u.mu.Lock()
	u.win = win
	u.mu.Unlock()
	win.OnClosed(func() {
		u.mu.Lock()
		if u.win == win {
			u.win = nil
		}
		cancel := u.downloadCancel
		u.downloadCancel = nil
		u.mu.Unlock()
		if cancel != nil {
			cancel()
		}
	})
	win.Focus()
	if enabled {
		go u.beginCheck(true)
	}
}

func (u *appUpdater) beginCheck(user bool) {
	u.mu.Lock()
	if u.checking {
		u.mu.Unlock()
		return
	}
	u.checking = true
	if user {
		current := mygo.App.Version()
		u.model = updateModel{
			state:   updChecking,
			current: current,
			heading: "Checking for updates",
			message: "Looking for the latest release on GitHub…",
			detail:  "This usually takes a moment.",
		}
	}
	win := u.win
	u.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}

	up, err := u.checkOnce()
	u.finishCheck(up, err)
}

func (u *appUpdater) finishCheck(up *mygo.Update, err error) {
	u.mu.Lock()
	u.checking = false
	current := mygo.App.Version()
	win := u.win
	var changed bool
	var version string
	switch {
	case err != nil:
		if isMissingRelease(err) {
			u.latest = nil
			if win != nil {
				u.model = upToDateModel(current, "No published release was found on GitHub. Check again later.")
			}
			changed = true
		} else if win != nil {
			u.model = checkErrorModel(current, err)
		}
	case up == nil:
		u.latest = nil
		if win != nil {
			u.model = upToDateModel(current, "")
		}
		changed = true
	default:
		u.latest = up
		if win != nil {
			u.model = availableModel(current, up, "")
		}
		changed = true
		version = up.Version
	}
	u.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}
	if changed && u.mainWin != nil {
		u.mainWin.Update(func() {
			u.main.updateAvailable = version
		})
	}
}

func (u *appUpdater) install() {
	u.mu.Lock()
	up := u.latest
	if up == nil || u.installing {
		u.mu.Unlock()
		return
	}
	u.installing = true
	ctx, cancel := context.WithCancel(context.Background())
	u.downloadCancel = cancel
	current := u.model.current
	u.model = updateModel{
		state:         updDownloading,
		current:       current,
		heading:       "Downloading update",
		latestVersion: up.Version,
		message:       "Version " + up.Version + " is downloading. Keep Global Clock open while it finishes.",
	}
	win := u.win
	u.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}

	go func() {
		last := time.Time{}
		err := up.Install(ctx, func(done, total int64) {
			now := time.Now()
			if total > 0 && done < total && now.Sub(last) < 80*time.Millisecond {
				return
			}
			last = now
			u.mu.Lock()
			u.model.downloaded = done
			u.model.total = total
			if total > 0 {
				p := float64(done) / float64(total)
				if p < 0 {
					p = 0
				}
				if p > 1 {
					p = 1
				}
				u.model.progress = float32(p)
			}
			w := u.win
			u.mu.Unlock()
			if w != nil {
				w.Invalidate()
			}
		})
		u.mu.Lock()
		u.installing = false
		u.downloadCancel = nil
		cancel()
		current := u.model.current
		switch {
		case err == nil:
			u.model = updateModel{
				state:         updInstalled,
				current:       current,
				heading:       "Restart to update",
				latestVersion: up.Version,
				message:       "Global Clock " + up.Version + " is installed and ready.",
				detail:        "Restart the app to use the new version.",
			}
		case errors.Is(err, context.Canceled):
			u.model = availableModel(current, up, "Download canceled. Install the update whenever you're ready.")
		default:
			u.model = updateModel{
				state:         updError,
				current:       current,
				heading:       "Update didn't finish",
				latestVersion: up.Version,
				message:       "The update couldn't be installed. Please try again.",
				detail:        "If it keeps happening, download the latest release from GitHub.",
				retryInstall:  true,
			}
		}
		w := u.win
		u.mu.Unlock()
		if w != nil {
			w.Invalidate()
		}
	}()
}

func (u *appUpdater) cancelDownload() {
	u.mu.Lock()
	cancel := u.downloadCancel
	u.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (u *appUpdater) closeWindow() {
	u.mu.Lock()
	win := u.win
	u.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (u *appUpdater) snapshot() updateModel {
	u.mu.Lock()
	defer u.mu.Unlock()
	m := u.model
	m.notes = append([]string(nil), u.model.notes...)
	return m
}

func disabledModel(current string) updateModel {
	return updateModel{
		state:   updDisabled,
		current: current,
		heading: "Automatic updates unavailable",
		message: "This copy of Global Clock can't update itself.",
		detail:  "Install a signed release build to receive updates, or download the latest release from GitHub.",
	}
}

func upToDateModel(current, detail string) updateModel {
	return updateModel{
		state:   updUpToDate,
		current: current,
		heading: "You're up to date",
		message: "Global Clock " + current + " is the latest version.",
		detail:  detail,
	}
}

func availableModel(current string, up *mygo.Update, note string) updateModel {
	date := ""
	if !up.Date.IsZero() {
		date = "Released " + up.Date.Format("Jan 2, 2006")
	}
	return updateModel{
		state:         updAvailable,
		current:       current,
		heading:       "Update available",
		latestVersion: up.Version,
		message:       "Version " + up.Version + " is available. You have " + current + ".",
		detail:        note,
		date:          date,
		notes:         formatNotes(up.Notes),
	}
}

func checkErrorModel(current string, err error) updateModel {
	low := strings.ToLower(err.Error())
	heading := "Couldn't check for updates"
	message := "Something went wrong while checking for updates."
	detail := "Please try again. If it keeps happening, download the latest release from GitHub."
	if strings.Contains(low, "403") || strings.Contains(low, "429") || strings.Contains(low, "rate limit") {
		message = "GitHub is temporarily limiting requests."
		detail = "Please wait a few minutes and try again."
	} else if strings.Contains(low, "timeout") || strings.Contains(low, "deadline") ||
		strings.Contains(low, "no such host") || strings.Contains(low, "dial tcp") ||
		strings.Contains(low, "connection") || strings.Contains(low, "network") ||
		strings.Contains(low, "proxy") {
		heading = "Couldn't reach GitHub"
		message = "Check your internet connection and try again."
		detail = ""
	}
	return updateModel{
		state:   updError,
		current: current,
		heading: heading,
		message: message,
		detail:  detail,
	}
}

func isMissingRelease(err error) bool {
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "404") || strings.Contains(low, "not found")
}

func formatNotes(notes string) []string {
	var out []string
	for _, raw := range strings.Split(strings.ReplaceAll(notes, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		bullet := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ")
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimPrefix(line, "* ")
		line = strings.ReplaceAll(line, "**", "")
		line = strings.ReplaceAll(line, "`", "")
		if line == "" {
			continue
		}
		if bullet {
			line = "• " + line
		}
		out = append(out, line)
	}
	return out
}

func formatBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KB", "MB", "GB"}
	v := float64(n)
	for _, unit := range units {
		v /= 1024
		if v < 1024 || unit == "GB" {
			if v >= 100 {
				return fmt.Sprintf("%.0f %s", v, unit)
			}
			return fmt.Sprintf("%.1f %s", v, unit)
		}
	}
	return fmt.Sprintf("%d B", n)
}

func (u *appUpdater) view(c *ui.Context) {
	m := u.snapshot()
	root := ui.Column(c).Fill().Background(updBg).Padding(updPadY, updPadX).Gap(16)
	root.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
			if updateIconBitmap != nil {
				ui.Image(c, updateIconBitmap).Size(58, 58).Fit(ui.Contain)
			}
			ui.Column(c).Gap(2).Children(func() {
				eyebrow := "GLOBAL CLOCK"
				if m.current != "" {
					eyebrow += "  ·  VERSION " + m.current
				}
				ui.Text(c, eyebrow).FontSize(11).FontWeight(700).TextColor(updMuted).SingleLine()
				ui.Text(c, m.heading).FontSize(21).FontWeight(700).TextColor(updInk).SingleLine()
			})
		})
		u.body(c, m)
		u.buttons(c, m)
	})
}

func (u *appUpdater) body(c *ui.Context, m updateModel) {
	body := ui.Column(c).Grow(1).Width(updContentW).Gap(10)
	body.Children(func() {
		switch m.state {
		case updChecking:
			ui.Column(c).Grow(1).Gap(6).Children(func() {
				ui.Text(c, m.message).FontSize(14).FontWeight(600).TextColor(updInk)
				if m.detail != "" {
					ui.Text(c, m.detail).FontSize(12).TextColor(updMuted)
				}
			})
		case updDisabled, updUpToDate, updInstalled:
			ui.Column(c).Width(updContentW).Background(updPanel).Radius(14).Padding(12, 16).Gap(4).Children(func() {
				ui.Text(c, m.message).FontSize(14).FontWeight(600).TextColor(updInk)
				if m.detail != "" {
					ui.Text(c, m.detail).FontSize(12).TextColor(updMuted)
				}
			})
		case updError:
			ui.Column(c).Width(updContentW).Background(updPanel).Radius(14).Padding(12, 16).Gap(4).Children(func() {
				ui.Text(c, m.message).FontSize(14).FontWeight(600).TextColor(updInk)
				if m.detail != "" {
					ui.Text(c, m.detail).FontSize(12).TextColor(updMuted)
				}
			})
		case updAvailable:
			ui.Text(c, m.message).FontSize(13).TextColor(updInk)
			if m.detail != "" {
				ui.Text(c, m.detail).FontSize(12).TextColor(updMuted)
			}
			if m.date != "" {
				ui.Text(c, m.date).FontSize(11).FontWeight(600).TextColor(updMuted)
			}
			notes := ui.Scroll(c).Grow(1).Width(updContentW).Background(updPanel).Radius(14).Padding(12, 16).Gap(6)
			notes.Children(func() {
				if len(m.notes) == 0 {
					ui.Text(c, "No release notes were provided.").FontSize(13).TextColor(updMuted)
					return
				}
				for _, line := range m.notes {
					ui.Text(c, line).FontSize(13).TextColor(updInk).Width(updContentW - 32)
				}
			})
		case updDownloading:
			ui.Column(c).Grow(1).Gap(12).Children(func() {
				ui.Text(c, m.message).FontSize(13).TextColor(updInk).Width(updContentW)
				if m.total > 0 {
					ui.Progress(c, float64(m.progress)).Width(updContentW).Height(10).Radius(999).Background(updTrack).TextColor(updInk)
				} else {
					ui.Progress(c, -1).Width(updContentW).Height(10).Radius(999).Background(updTrack).TextColor(updInk)
				}
				ui.Row(c).Width(updContentW).Justify(ui.SpaceBetween).Children(func() {
					pct := int(math.Round(float64(m.progress) * 100))
					ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(12).FontWeight(600).TextColor(updInk)
					if m.total > 0 {
						ui.Text(c, formatBytes(m.downloaded)+" of "+formatBytes(m.total)).FontSize(12).TextColor(updMuted)
					}
				})
			})
		}
	})
}

func (u *appUpdater) buttons(c *ui.Context, m updateModel) {
	footer := ui.Row(c).Width(updContentW).Justify(ui.End).AlignItems(ui.Center).Gap(8)
	closeLater := func() { go u.closeWindow() }
	footer.Children(func() {
		switch m.state {
		case updChecking:
			u.button(c, "update-close", "Close", false, closeLater)
		case updUpToDate:
			u.button(c, "update-close", "Close", false, closeLater)
			u.button(c, "update-recheck", "Check Again", true, func() { go u.beginCheck(true) })
		case updAvailable:
			u.button(c, "update-later", "Later", false, closeLater)
			u.button(c, "update-install", "Install Update", true, u.install)
		case updDownloading:
			u.button(c, "update-cancel", "Cancel", false, u.cancelDownload)
		case updInstalled:
			u.button(c, "update-later", "Later", false, closeLater)
			u.button(c, "update-restart", "Restart Now", true, func() { go mygo.App.Relaunch() })
		case updError:
			u.button(c, "update-releases", "Open Releases", false, openReleases)
			if m.retryInstall {
				u.button(c, "update-retry", "Try Again", true, u.install)
			} else {
				u.button(c, "update-retry", "Try Again", true, func() { go u.beginCheck(true) })
			}
		case updDisabled:
			u.button(c, "update-close", "Close", false, closeLater)
			u.button(c, "update-releases", "Open Releases", true, openReleases)
		}
	})
}

func (u *appUpdater) button(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Height(34).Padding(0, 16).Radius(9)
	hovered := b.Hovered()
	bg := ui.Transparent
	fg := updInk
	border := updBorder
	if primary {
		bg, fg, border = updInk, updCream, updInk
		if hovered {
			bg = updPrimary
		}
	} else if hovered {
		bg = updHover
		if b.Pressed() {
			bg = updPressed
		}
	} else if b.Pressed() {
		bg = updPressed
	}
	b.Background(bg).Border(1, border)
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(fg).SingleLine()
	})
	b.OnClick(onClick)
}

func openReleases() {
	go mygo.Shell.OpenExternal(releasesURL)
}
