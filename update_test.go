package main

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestUpdateWindowStates(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	up := &mygo.Update{
		Version: "0.3.0",
		Notes:   "- Added a new face.\n- Fixed an update bug.",
		Date:    time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	}
	cases := []struct {
		name   string
		model  updateModel
		labels []string
	}{
		{
			name:   "checking",
			model:  updateModel{state: updChecking, current: "0.2.0", heading: "Checking for updates", message: "Looking for the latest release on GitHub…", detail: "This usually takes a moment."},
			labels: []string{"Checking for updates", "Looking for the latest release on GitHub…", "Close"},
		},
		{
			name:   "up to date",
			model:  upToDateModel(langEN, "0.2.0", ""),
			labels: []string{"You're up to date", "Global Clock 0.2.0 is the latest version.", "Check Again", "Close"},
		},
		{
			name:   "available",
			model:  availableModel(langEN, "0.2.0", up, ""),
			labels: []string{"Update available", "Version 0.3.0 is available. You have 0.2.0.", "• Added a new face.", "• Fixed an update bug.", "Install Update", "Later"},
		},
		{
			name:   "downloading",
			model:  updateModel{state: updDownloading, current: "0.2.0", heading: "Downloading update", latestVersion: "0.3.0", message: "Version 0.3.0 is downloading. Keep Global Clock open while it finishes.", progress: 0.5, downloaded: 2 << 20, total: 4 << 20},
			labels: []string{"Downloading update", "Version 0.3.0 is downloading. Keep Global Clock open while it finishes.", "50%", "2.0 MB of 4.0 MB", "Cancel"},
		},
		{
			name:   "installed",
			model:  updateModel{state: updInstalled, current: "0.2.0", heading: "Restart to update", latestVersion: "0.3.0", message: "Global Clock 0.3.0 is installed and ready.", detail: "Restart the app to use the new version."},
			labels: []string{"Restart to update", "Global Clock 0.3.0 is installed and ready.", "Restart Now", "Later"},
		},
		{
			name:   "network error",
			model:  checkErrorModel(langEN, "0.2.0", errors.New("mygo: checking for updates: GET https://github.com/x: dial tcp: lookup github.com: no such host")),
			labels: []string{"Couldn't reach GitHub", "Check your internet connection and try again.", "Try Again", "Open Releases"},
		},
		{
			name:   "install error",
			model:  updateModel{state: updError, current: "0.2.0", heading: "Update didn't finish", message: "The update couldn't be installed. Please try again.", detail: "If it keeps happening, download the latest release from GitHub.", retryInstall: true},
			labels: []string{"Update didn't finish", "The update couldn't be installed. Please try again.", "Try Again", "Open Releases"},
		},
		{
			name:   "disabled",
			model:  disabledModel(langEN, "0.2.0"),
			labels: []string{"Automatic updates unavailable", "This copy of Global Clock can't update itself.", "Open Releases", "Close"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := &appUpdater{model: tc.model}
			tt := ui.NewTesterWith(u.view, updWindowW, updWindowH, ui.TesterOptions{Now: now})
			tt.Frame()
			for _, label := range tc.labels {
				r, ok := tt.Find(label)
				if !ok {
					t.Errorf("%q not found", label)
					continue
				}
				if r.X < 0 || r.Y < 0 || r.X+r.W > updWindowW || r.Y+r.H > updWindowH {
					t.Errorf("%q spans %.1f..%.1f x %.1f..%.1f, outside window", label, r.X, r.X+r.W, r.Y, r.Y+r.H)
				}
			}
		})
	}
}

func TestUpdateErrorMapping(t *testing.T) {
	missing := errors.New("mygo: checking for updates: GET https://github.com/kvoon3/global-clock/releases/latest/download/update-windows-amd64.json: 404 Not Found")
	if !isMissingRelease(missing) {
		t.Fatal("404 error not recognized as a missing release")
	}
	for _, raw := range []string{
		"mygo: checking for updates: GET https://github.com/x: 403 Forbidden",
		"mygo: checking for updates: GET https://github.com/x: 429 Too Many Requests",
		"mygo: checking for updates: GET https://github.com/x: dial tcp: lookup github.com: no such host",
		"mygo: checking for updates: something weird",
	} {
		m := checkErrorModel(langEN, "0.2.0", errors.New(raw))
		if m.state != updError {
			t.Errorf("%q: state = %v, want updError", raw, m.state)
		}
		for _, text := range []string{m.heading, m.message, m.detail} {
			if strings.Contains(text, "GET https://") || strings.Contains(text, "mygo:") || strings.Contains(text, "github.com/x") {
				t.Errorf("%q leaked raw error text %q", raw, text)
			}
		}
		if m.heading == "" || m.message == "" {
			t.Errorf("%q: missing friendly copy", raw)
		}
	}
}

func TestUpdateWindowChinese(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	up := &mygo.Update{
		Version: "0.3.0",
		Notes:   "- 新表盘",
		Date:    time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	}
	cases := []struct {
		name   string
		model  updateModel
		labels []string
	}{
		{
			name:   "available",
			model:  availableModel(langZH, "0.2.0", up, ""),
			labels: []string{"有可用更新", "版本 0.3.0 已发布，当前版本 0.2.0。", "发布于 2026年6月1日", "• 新表盘", "安装更新", "稍后", "GLOBAL CLOCK  ·  版本 0.2.0"},
		},
		{
			name:   "up to date",
			model:  upToDateModel(langZH, "0.2.0", ""),
			labels: []string{"已是最新版本", "Global Clock 0.2.0 已是最新版本。", "重新检查", "关闭"},
		},
		{
			name:   "network error",
			model:  checkErrorModel(langZH, "0.2.0", errors.New("dial tcp: no such host")),
			labels: []string{"无法连接 GitHub", "请检查网络连接后重试。", "重试", "打开发布页"},
		},
		{
			name:   "disabled",
			model:  disabledModel(langZH, "0.2.0"),
			labels: []string{"无法自动更新", "当前这份 Global Clock 无法自行更新。", "打开发布页", "关闭"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := &appUpdater{model: tc.model, lang: langZH}
			tt := ui.NewTesterWith(u.view, updWindowW, updWindowH, ui.TesterOptions{Now: now})
			tt.Frame()
			for _, label := range tc.labels {
				r, ok := tt.Find(label)
				if !ok {
					t.Errorf("%q not found", label)
					continue
				}
				if r.X < 0 || r.Y < 0 || r.X+r.W > updWindowW || r.Y+r.H > updWindowH {
					t.Errorf("%q spans %.1f..%.1f x %.1f..%.1f, outside window", label, r.X, r.X+r.W, r.Y, r.Y+r.H)
				}
			}
		})
	}
}

func TestBackgroundUpdateChecksRunAutomaticallyAndPeriodically(t *testing.T) {
	var calls int32
	callCh := make(chan int, 8)
	availCh := make(chan string, 8)
	stop := make(chan struct{})
	u := &appUpdater{
		main:          &widget{},
		lang:          langEN,
		firstDelay:    15 * time.Millisecond,
		checkInterval: 25 * time.Millisecond,
		retryInterval: 15 * time.Millisecond,
		stopCheck:     stop,
		onAvailable:   func(v string) { availCh <- v },
		checkFn: func() (*mygo.Update, error) {
			n := int(atomic.AddInt32(&calls, 1))
			callCh <- n
			if n == 1 {
				return &mygo.Update{Version: "0.9.0"}, nil
			}
			return nil, nil
		},
	}
	u.startBackground()
	defer close(stop)
	select {
	case n := <-callCh:
		if n != 1 {
			t.Fatalf("first background check call = %d, want 1", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("background update check did not run after the first delay")
	}
	select {
	case v := <-availCh:
		if v != "0.9.0" {
			t.Fatalf("background check announced %q, want 0.9.0", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("background check found an update but did not set the available badge")
	}
	select {
	case n := <-callCh:
		if n < 2 {
			t.Fatalf("periodic background check call = %d, want >= 2", n)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("background update check did not run periodically")
	}
	select {
	case v := <-availCh:
		if v != "" {
			t.Fatalf("up-to-date background check announced %q, want cleared badge", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("up-to-date background check did not clear the available badge")
	}
}

func TestBackgroundUpdateCheckRetriesAfterError(t *testing.T) {
	var calls int32
	callCh := make(chan int, 8)
	availCh := make(chan string, 8)
	stop := make(chan struct{})
	u := &appUpdater{
		main:          &widget{},
		lang:          langEN,
		firstDelay:    10 * time.Millisecond,
		checkInterval: 2 * time.Second,
		retryInterval: 15 * time.Millisecond,
		stopCheck:     stop,
		onAvailable:   func(v string) { availCh <- v },
		checkFn: func() (*mygo.Update, error) {
			n := int(atomic.AddInt32(&calls, 1))
			callCh <- n
			if n == 1 {
				return nil, errors.New("dial tcp: no such host")
			}
			return &mygo.Update{Version: "0.9.0"}, nil
		},
	}
	u.startBackground()
	defer close(stop)
	select {
	case <-callCh:
	case <-time.After(2 * time.Second):
		t.Fatal("first background check did not run")
	}
	select {
	case v := <-availCh:
		t.Fatalf("failed background check changed the badge to %q", v)
	case <-time.After(10 * time.Millisecond):
	}
	select {
	case <-callCh:
	case <-time.After(2 * time.Second):
		t.Fatal("background check did not retry after an error")
	}
	select {
	case v := <-availCh:
		if v != "0.9.0" {
			t.Fatalf("retry announced %q, want 0.9.0", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("successful retry did not set the update badge")
	}
}

func TestFormatNotes(t *testing.T) {
	got := formatNotes("## 0.3.0\n\n- Add **bold** feature\n* Fix `code`\nPlain line\n")
	want := []string{"• Add bold feature", "• Fix code", "Plain line"}
	if len(got) != len(want) {
		t.Fatalf("formatNotes = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("formatNotes[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFormatBytes(t *testing.T) {
	cases := map[int64]string{
		0:         "0 B",
		512:       "512 B",
		2048:      "2.0 KB",
		2 << 20:   "2.0 MB",
		105 << 20: "105 MB",
	}
	for in, want := range cases {
		if got := formatBytes(in); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestAvailableModelChangelogFallback(t *testing.T) {
	manifest := &mygo.Update{Version: "0.3.0", Notes: "- Manifest note wins."}
	m := availableModel(langEN, "0.2.0", manifest, "")
	if len(m.notes) != 1 || m.notes[0] != "• Manifest note wins." {
		t.Errorf("manifest notes = %q, want the manifest bullet", m.notes)
	}

	fallback := &mygo.Update{Version: "0.4.0"}
	m = availableModel(langEN, "0.2.0", fallback, "")
	if len(m.notes) == 0 {
		t.Fatal("empty manifest notes did not fall back to the embedded changelog")
	}
	if m.notes[0] != "• Windows installer (NSIS): per-user install, Start menu and optional desktop" {
		t.Errorf("fallback first note = %q, want the embedded 0.4.0 opening line", m.notes[0])
	}
	found := false
	for _, line := range m.notes {
		if line == "• Single instance; launching again restores and focuses the running clock." {
			found = true
		}
	}
	if !found {
		t.Errorf("fallback notes %q are missing the single-instance bullet", m.notes)
	}

	tagged := &mygo.Update{Version: "v0.4.0"}
	m = availableModel(langEN, "0.2.0", tagged, "")
	if len(m.notes) == 0 {
		t.Error("v-tagged manifest version did not match the embedded entry")
	}

	unknown := &mygo.Update{Version: "9.9.9"}
	m = availableModel(langEN, "0.2.0", unknown, "")
	if m.notes != nil {
		t.Errorf("unknown version notes = %q, want nil", m.notes)
	}
	u := &appUpdater{model: m, lang: langEN}
	tt := ui.NewTesterWith(u.view, updWindowW, updWindowH, ui.TesterOptions{})
	tt.Frame()
	if _, ok := tt.Find("No release notes were provided."); !ok {
		t.Error("unknown version did not render the no-notes message")
	}
}

func scanDialogPalette(t *testing.T, tt *ui.Tester) (cream, dark, light int) {
	t.Helper()
	img := tt.Image()
	b := img.Bounds()
	warm := func(x, y int) bool {
		c := pixelAt(img, x, y)
		return c.A > 0 && c.R > 200 && c.G > 190 && c.B > 165 && int(c.R)-int(c.B) >= 8
	}
	for y := b.Min.Y + 1; y < b.Max.Y-1; y++ {
		for x := b.Min.X + 1; x < b.Max.X-1; x++ {
			c := pixelAt(img, x, y)
			if c.A > 200 && c.R < 40 && c.G < 40 && c.B < 40 {
				dark++
			}
			if c.A > 200 && c.R > 200 && c.G > 200 && c.B > 200 {
				light++
			}
			if x >= updPadX && x < updPadX+58 && y >= updPadY && y < updPadY+58 {
				continue
			}
			if !warm(x, y) {
				continue
			}
			flat := true
			for dy := -1; dy <= 1 && flat; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if !warm(x+dx, y+dy) {
						flat = false
						break
					}
				}
			}
			if flat {
				cream++
			}
		}
	}
	return cream, dark, light
}

func TestFixedDialogOptionsFramelessBlackWindow(t *testing.T) {
	opts := fixedDialogOptions("Software Update", func(*ui.Context) {})
	if !opts.Frameless || !opts.Transparent || !opts.DisableShadow {
		t.Errorf("frameless=%v transparent=%v disableShadow=%v, want all true", opts.Frameless, opts.Transparent, opts.DisableShadow)
	}
	if opts.Width != updWindowW || opts.Height != updWindowH || !opts.UseContentSize || !opts.DisableResize || !opts.DisableMaximize || !opts.DisableFullScreen || !opts.AlwaysOnTop {
		t.Errorf("dialog options = %+v, want fixed %dx%d content-sized window", opts, updWindowW, updWindowH)
	}
	if opts.Title != "Software Update" || opts.Content == nil {
		t.Errorf("dialog title=%q content=%v, want title and content set", opts.Title, opts.Content != nil)
	}
}

func TestUpdateWindowDarkTheme(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	up := &mygo.Update{
		Version: "0.3.0",
		Notes:   "- Added a new face.\n- Fixed an update bug.",
		Date:    time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	}
	cases := []struct {
		name  string
		model updateModel
	}{
		{"available", availableModel(langEN, "0.2.0", up, "")},
		{"downloading", updateModel{state: updDownloading, current: "0.2.0", heading: "Downloading update", latestVersion: "0.3.0", message: "Version 0.3.0 is downloading. Keep Global Clock open while it finishes.", progress: 0.5, downloaded: 2 << 20, total: 4 << 20}},
		{"installed", updateModel{state: updInstalled, current: "0.2.0", heading: "Restart to update", latestVersion: "0.3.0", message: "Global Clock 0.3.0 is installed and ready.", detail: "Restart the app to use the new version."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := &appUpdater{model: tc.model, lang: langEN}
			tt := ui.NewTesterWith(u.view, updWindowW, updWindowH, ui.TesterOptions{Now: now})
			tt.Frame()
			cream, dark, light := scanDialogPalette(t, tt)
			if cream != 0 {
				t.Errorf("warm cream pixels = %d, want the black chrome palette", cream)
			}
			if dark < updWindowW*updWindowH/2 {
				t.Errorf("dark pixels = %d, want a mostly dark window", dark)
			}
			if light < 50 {
				t.Errorf("light ink pixels = %d, want visible white text", light)
			}
			img := tt.Image()
			for _, pt := range [][2]int{{updPadX / 2, updWindowH / 2}, {updWindowW - updPadX/2, updWindowH / 2}} {
				c := pixelAt(img, pt[0], pt[1])
				if c.A != 255 || c.R > 20 || c.G > 20 || c.B > 20 {
					t.Errorf("background pixel at %v = %+v, want opaque near-black", pt, c)
				}
			}
		})
	}
}

func TestUpdateNotesBodyPrefersManifestThenChangelog(t *testing.T) {
	if got := updateNotesBody(&mygo.Update{Version: "0.3.0", Notes: "- Manifest note wins.\n- Second."}); !strings.Contains(got, "Manifest note wins.") {
		t.Errorf("manifest body = %q, want manifest notes", got)
	}
	if got := updateNotesBody(&mygo.Update{Version: "0.4.0"}); !strings.Contains(got, "Single instance") {
		t.Errorf("fallback body = %q, want embedded changelog", got)
	}
	if got := updateNotesBody(&mygo.Update{Version: "9.9.9"}); got != "" {
		t.Errorf("unknown version body = %q, want empty", got)
	}
	if got := updateNotesBody(&mygo.Update{Version: "0.4.0", Notes: "## Only heading\n"}); !strings.Contains(got, "Single instance") {
		t.Errorf("heading-only notes body = %q, want embedded changelog fallback", got)
	}
}

func TestUpdaterInstallWithMock(t *testing.T) {
	up := &mygo.Update{Version: "0.3.0", Notes: "- Added a new face."}
	installed := make(chan *mygo.Update, 1)
	u := &appUpdater{
		main:        &widget{},
		lang:        langEN,
		latest:      up,
		model:       availableModel(langEN, "0.2.0", up, ""),
		onInstalled: func(got *mygo.Update) { installed <- got },
	}
	var progressCalls int32
	u.installFn = func(ctx context.Context, got *mygo.Update, progress func(downloaded, total int64)) error {
		if got != up {
			t.Errorf("installFn update = %v, want latest update", got)
		}
		progress(50, 100)
		atomic.AddInt32(&progressCalls, 1)
		return nil
	}
	u.install()
	select {
	case got := <-installed:
		if got != up {
			t.Errorf("onInstalled update = %v, want %v", got, up)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("onInstalled was not called after a successful install")
	}
	u.mu.Lock()
	state := u.model.state
	modelVersion := u.model.latestVersion
	installing := u.installing
	u.mu.Unlock()
	if state != updInstalled {
		t.Errorf("model state = %v, want updInstalled", state)
	}
	if modelVersion != "0.3.0" {
		t.Errorf("model version = %q, want 0.3.0", modelVersion)
	}
	if installing {
		t.Error("installing flag stayed true after success")
	}
	if u.main.updateInstalling || !u.main.updateInstalled {
		t.Errorf("widget installing=%v installed=%v, want false/true", u.main.updateInstalling, u.main.updateInstalled)
	}
	if atomic.LoadInt32(&progressCalls) != 1 {
		t.Error("installFn was not invoked through the progress callback contract")
	}
}

func TestUpdaterInstallCancelAndErrorResetInstalling(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		state updateState
	}{
		{"cancel", context.Canceled, updAvailable},
		{"error", errors.New("download failed"), updError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			up := &mygo.Update{Version: "0.3.0", Notes: "- Note"}
			started := make(chan struct{})
			release := make(chan struct{})
			called := make(chan *mygo.Update, 1)
			w := &widget{}
			u := &appUpdater{
				main:        w,
				lang:        langEN,
				latest:      up,
				model:       availableModel(langEN, "0.2.0", up, ""),
				onInstalled: func(got *mygo.Update) { called <- got },
				installFn: func(ctx context.Context, _ *mygo.Update, _ func(int64, int64)) error {
					close(started)
					<-release
					return tc.err
				},
			}
			u.install()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("installFn did not start")
			}
			if !w.updateInstalling || w.updateInstalled {
				t.Errorf("during install installing=%v installed=%v, want true/false", w.updateInstalling, w.updateInstalled)
			}
			if got := u.snapshot().state; got != updDownloading {
				t.Errorf("during install state = %v, want updDownloading", got)
			}
			close(release)
			deadline := time.Now().Add(2 * time.Second)
			for {
				if u.snapshot().state == tc.state {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("state after install %s = %v, want %v", tc.name, u.snapshot().state, tc.state)
				}
				time.Sleep(time.Millisecond)
			}
			if w.updateInstalling || w.updateInstalled {
				t.Errorf("after %s installing=%v installed=%v, want both false", tc.name, w.updateInstalling, w.updateInstalled)
			}
			select {
			case <-called:
				t.Errorf("%s unexpectedly called onInstalled", tc.name)
			default:
			}
			u.mu.Lock()
			installing := u.installing
			u.mu.Unlock()
			if installing {
				t.Error("installing flag stayed true")
			}
		})
	}
}
