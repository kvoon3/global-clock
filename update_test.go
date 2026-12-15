package main

import (
	"errors"
	"strings"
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
