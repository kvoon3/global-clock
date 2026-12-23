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
	repoURL       = "https://github.com/kvoon3/global-clock"
	updCheckEvery = 24 * time.Hour
	updFirstCheck = 10 * time.Second
	updRetryCheck = time.Hour
)

var (
	updBg      = ui.RGB(0, 0, 0)
	updPanel   = ui.RGBA(255, 255, 255, 0.055)
	updInk     = ui.Hex("#ffffff")
	updMuted   = ui.RGBA(255, 255, 255, 0.66)
	updTrack   = ui.RGBA(255, 255, 255, 0.14)
	updBorder  = ui.RGBA(255, 255, 255, 0.12)
	updHover   = ui.RGBA(255, 255, 255, 0.10)
	updPressed = ui.RGBA(255, 255, 255, 0.18)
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
	lang           Lang
	model          updateModel
	latest         *mygo.Update
	checking       bool
	installing     bool
	downloadCancel context.CancelFunc

	checkFn       func() (*mygo.Update, error)
	installFn     func(ctx context.Context, up *mygo.Update, progress func(downloaded, total int64)) error
	onAvailable   func(version string)
	onInstalled   func(up *mygo.Update)
	stopCheck     chan struct{}
	firstDelay    time.Duration
	checkInterval time.Duration
	retryInterval time.Duration
}

func newAppUpdater(main *widget, mainWin *mygo.Window, lang Lang) *appUpdater {
	return &appUpdater{
		main:    main,
		mainWin: mainWin,
		lang:    lang,
		model:   updateModel{state: updChecking, current: mygo.App.Version(), heading: lang.tr("update_checking_heading")},
	}
}

func (u *appUpdater) startBackground() {
	if u.checkFn == nil && !mygo.Updater.Enabled() {
		return
	}
	first := u.firstDelay
	if first <= 0 {
		first = updFirstCheck
	}
	interval := u.checkInterval
	if interval <= 0 {
		interval = updCheckEvery
	}
	retry := u.retryInterval
	if retry <= 0 {
		retry = updRetryCheck
	}
	go func() {
		timer := time.NewTimer(first)
		defer timer.Stop()
		for {
			if u.stopCheck != nil {
				select {
				case <-u.stopCheck:
					return
				case <-timer.C:
				}
			} else {
				<-timer.C
			}
			wait := interval
			u.mu.Lock()
			busy := u.checking || u.installing
			if !busy {
				u.checking = true
			}
			u.mu.Unlock()
			if !busy {
				up, err := u.doCheck()
				u.finishCheck(up, err)
				if err != nil && !isMissingRelease(err) {
					wait = retry
				}
			}
			if u.stopCheck != nil {
				select {
				case <-u.stopCheck:
					return
				default:
				}
			}
			timer.Reset(wait)
		}
	}()
}

func (u *appUpdater) doCheck() (*mygo.Update, error) {
	if u.checkFn != nil {
		return u.checkFn()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return mygo.Updater.Check(ctx)
}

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
		u.model = disabledModel(u.lang, current)
	} else {
		u.model = u.checkingModel(current)
	}
	u.mu.Unlock()
	win = mygo.NewWindow(fixedDialogOptions(u.lang.tr("update_title"), u.view))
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
		u.model = u.checkingModel(mygo.App.Version())
	}
	win := u.win
	u.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}

	up, err := u.doCheck()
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
				u.model = upToDateModel(u.lang, current, u.lang.tr("update_no_release"))
			}
			changed = true
		} else if win != nil {
			u.model = checkErrorModel(u.lang, current, err)
		}
	case up == nil:
		u.latest = nil
		if win != nil {
			u.model = upToDateModel(u.lang, current, "")
		}
		changed = true
	default:
		u.latest = up
		if win != nil {
			u.model = availableModel(u.lang, current, up, "")
		}
		changed = true
		version = up.Version
	}
	u.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}
	if changed {
		if u.onAvailable != nil {
			u.onAvailable(version)
		} else if u.mainWin != nil {
			u.mainWin.Update(func() {
				u.main.updateAvailable = version
				u.main.refreshSettings()
				if u.main.tray != nil {
					u.main.tray.refresh()
				}
			})
		}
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
	installFn := u.installFn
	u.model = updateModel{
		state:         updDownloading,
		current:       current,
		heading:       u.lang.tr("update_downloading_heading"),
		latestVersion: up.Version,
		message:       u.lang.trf("update_downloading_message", up.Version),
	}
	win := u.win
	u.mu.Unlock()
	u.setInstallState(true, false)
	if win != nil {
		win.Invalidate()
	}

	go func() {
		last := time.Time{}
		progress := func(done, total int64) {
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
		}
		var err error
		if installFn != nil {
			err = installFn(ctx, up, progress)
		} else {
			err = up.Install(ctx, progress)
		}
		if err == nil {
			u.setInstallState(false, true)
		} else {
			u.setInstallState(false, false)
		}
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
				heading:       u.lang.tr("update_installed_heading"),
				latestVersion: up.Version,
				message:       u.lang.trf("update_installed_message", up.Version),
				detail:        u.lang.tr("update_installed_detail"),
			}
		case errors.Is(err, context.Canceled):
			u.model = availableModel(u.lang, current, up, u.lang.tr("update_download_canceled"))
		default:
			u.model = updateModel{
				state:         updError,
				current:       current,
				heading:       u.lang.tr("update_install_error_heading"),
				latestVersion: up.Version,
				message:       u.lang.tr("update_install_error_message"),
				detail:        u.lang.tr("update_install_error_detail"),
				retryInstall:  true,
			}
		}
		w := u.win
		u.mu.Unlock()
		if w != nil {
			w.Invalidate()
		}
		if err == nil && u.onInstalled != nil {
			u.onInstalled(up)
		}
	}()
}

func (u *appUpdater) setInstallState(installing, installed bool) {
	apply := func() {
		if u.main == nil {
			return
		}
		u.main.updateInstalling = installing
		u.main.updateInstalled = installed
		u.main.refreshSettings()
	}
	if u.mainWin != nil {
		u.mainWin.Update(apply)
		return
	}
	apply()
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

func (u *appUpdater) checkingModel(current string) updateModel {
	return updateModel{
		state:   updChecking,
		current: current,
		heading: u.lang.tr("update_checking_heading"),
		message: u.lang.tr("update_checking_message"),
		detail:  u.lang.tr("update_checking_detail"),
	}
}

func disabledModel(lang Lang, current string) updateModel {
	return updateModel{
		state:   updDisabled,
		current: current,
		heading: lang.tr("update_disabled_heading"),
		message: lang.tr("update_disabled_message"),
		detail:  lang.tr("update_disabled_detail"),
	}
}

func upToDateModel(lang Lang, current, detail string) updateModel {
	return updateModel{
		state:   updUpToDate,
		current: current,
		heading: lang.tr("update_uptodate_heading"),
		message: lang.trf("update_uptodate_message", current),
		detail:  detail,
	}
}

func availableModel(lang Lang, current string, up *mygo.Update, note string) updateModel {
	date := ""
	if !up.Date.IsZero() {
		date = lang.trf("update_released_fmt", formatReleaseDate(lang, up.Date))
	}
	notes := formatNotes(updateNotesBody(up))
	return updateModel{
		state:         updAvailable,
		current:       current,
		heading:       lang.tr("update_available_heading"),
		latestVersion: up.Version,
		message:       lang.trf("update_available_message", up.Version, current),
		detail:        note,
		date:          date,
		notes:         notes,
	}
}

func checkErrorModel(lang Lang, current string, err error) updateModel {
	low := strings.ToLower(err.Error())
	headingKey := "update_error_heading"
	messageKey := "update_error_message"
	detailKey := "update_error_detail"
	if strings.Contains(low, "403") || strings.Contains(low, "429") || strings.Contains(low, "rate limit") {
		messageKey = "update_rate_message"
		detailKey = "update_rate_detail"
	} else if strings.Contains(low, "timeout") || strings.Contains(low, "deadline") ||
		strings.Contains(low, "no such host") || strings.Contains(low, "dial tcp") ||
		strings.Contains(low, "connection") || strings.Contains(low, "network") ||
		strings.Contains(low, "proxy") {
		headingKey = "update_network_heading"
		messageKey = "update_network_message"
		detailKey = ""
	}
	detail := ""
	if detailKey != "" {
		detail = lang.tr(detailKey)
	}
	return updateModel{
		state:   updError,
		current: current,
		heading: lang.tr(headingKey),
		message: lang.tr(messageKey),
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

func updateNotesBody(up *mygo.Update) string {
	if up == nil {
		return ""
	}
	if len(formatNotes(up.Notes)) > 0 {
		return up.Notes
	}
	if entry, ok := changelogFor(changelogEntries, up.Version); ok {
		return entry.Body
	}
	return ""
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
	c.Root().Background(ui.Transparent)
	root := ui.Column(c).Fill().Background(updBg).Radius(radiusWindow).Padding(updPadY, updPadX).Gap(16)
	root.Children(func() {
		eyebrow := "GLOBAL CLOCK"
		if m.current != "" {
			eyebrow = u.lang.trf("update_eyebrow_fmt", m.current)
		}
		updateWindowHeader(c, eyebrow, m.heading)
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
			ui.Column(c).Width(updContentW).Background(updPanel).Radius(radiusCard).Padding(12, 16).Gap(4).Children(func() {
				ui.Text(c, m.message).FontSize(14).FontWeight(600).TextColor(updInk)
				if m.detail != "" {
					ui.Text(c, m.detail).FontSize(12).TextColor(updMuted)
				}
			})
		case updError:
			ui.Column(c).Width(updContentW).Background(updPanel).Radius(radiusCard).Padding(12, 16).Gap(4).Children(func() {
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
			updateNotesPanel(c, func() {
				if len(m.notes) == 0 {
					ui.Text(c, u.lang.tr("update_no_notes")).FontSize(13).TextColor(updMuted)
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
					ui.Progress(c, float64(m.progress)).Width(updContentW).Height(10).Radius(radiusPill).Background(updTrack).TextColor(updInk)
				} else {
					ui.Progress(c, -1).Width(updContentW).Height(10).Radius(radiusPill).Background(updTrack).TextColor(updInk)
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
			u.button(c, "update-close", u.lang.tr("btn_close"), false, closeLater)
		case updUpToDate:
			u.button(c, "update-close", u.lang.tr("btn_close"), false, closeLater)
			u.button(c, "update-recheck", u.lang.tr("btn_check_again"), true, func() { go u.beginCheck(true) })
		case updAvailable:
			u.button(c, "update-later", u.lang.tr("btn_later"), false, closeLater)
			u.button(c, "update-install", u.lang.tr("btn_install"), true, u.install)
		case updDownloading:
			u.button(c, "update-cancel", u.lang.tr("btn_cancel"), false, u.cancelDownload)
		case updInstalled:
			u.button(c, "update-later", u.lang.tr("btn_later"), false, closeLater)
			u.button(c, "update-restart", u.lang.tr("btn_restart"), true, func() { go mygo.App.Relaunch() })
		case updError:
			u.button(c, "update-releases", u.lang.tr("btn_releases"), false, openReleases)
			if m.retryInstall {
				u.button(c, "update-retry", u.lang.tr("btn_retry"), true, u.install)
			} else {
				u.button(c, "update-retry", u.lang.tr("btn_retry"), true, func() { go u.beginCheck(true) })
			}
		case updDisabled:
			u.button(c, "update-close", u.lang.tr("btn_close"), false, closeLater)
			u.button(c, "update-releases", u.lang.tr("btn_releases"), true, openReleases)
		}
	})
}

func (u *appUpdater) button(c *ui.Context, key, label string, primary bool, onClick func()) {
	updateWindowButton(c, key, label, primary, onClick)
}

func fixedDialogOptions(title string, content func(*ui.Context)) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:             title,
		Width:             updWindowW,
		Height:            updWindowH,
		UseContentSize:    true,
		Frameless:         true,
		Transparent:       true,
		DisableResize:     true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		AlwaysOnTop:       true,
		Content:           ui.View(content),
	}
}

func updateWindowHeader(c *ui.Context, eyebrow, title string) {
	ui.Row(c).AlignItems(ui.Center).Gap(14).DragWindow().Children(func() {
		if updateIconBitmap != nil {
			ui.Image(c, updateIconBitmap).Size(58, 58).Fit(ui.Contain)
		}
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, eyebrow).FontSize(11).FontWeight(700).TextColor(updMuted).SingleLine()
			ui.Text(c, title).FontSize(21).FontWeight(700).TextColor(updInk).SingleLine()
		})
	})
}

func updateNotesPanel(c *ui.Context, body func()) {
	panel := ui.Scroll(c).Grow(1).Width(updContentW).Background(updPanel).Radius(radiusCard).Padding(12, 16).Gap(6)
	panel.Children(body)
}

func updateWindowButton(c *ui.Context, key, label string, primary bool, onClick func()) {
	b := ui.ButtonBase(c.Key(key)).Label(label).Height(34).Padding(0, 16).Radius(radiusButton)
	hovered := b.Hovered()
	pressed := b.Pressed()
	bg := ui.Transparent
	fg := updInk
	border := updBorder
	switch {
	case primary:
		bg, fg, border = uiTextColor, ui.Hex("#0a0a0a"), uiTextColor
		if hovered {
			bg = ui.Hex("#ebebeb")
		}
		if pressed {
			bg = ui.Hex("#d6d6d6")
		}
	case hovered:
		bg = updHover
		if pressed {
			bg = updPressed
		}
	case pressed:
		bg = updPressed
	}
	b.Background(bg).Border(1, border)
	b.Children(func() {
		centeredUI(c, label, 13, 600, fg)
	})
	b.OnClick(onClick)
}

func openReleases() {
	go mygo.Shell.OpenExternal(releasesURL)
}
