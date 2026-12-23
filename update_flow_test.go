package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func newUpdateFlowSettings(t *testing.T, w *widget, now time.Time) (*settingsWindow, *ui.Tester) {
	t.Helper()
	s := newSettingsWindow(w, nil)
	w.settingsWin = s
	tt := ui.NewTesterWith(s.view, settingsWindowW, settingsWindowHeight(mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1080}), ui.TesterOptions{Now: now})
	tt.Frame()
	settleUpdateFlow(t, tt)
	return s, tt
}

func settleUpdateFlow(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 10 && tt.FramePending(); i++ {
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
	}
	if tt.FramePending() {
		t.Fatal("settings animation did not settle")
	}
}

func clickUpdateFlow(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("clicking %q: %v", label, err)
	}
	tt.Frame()
	settleUpdateFlow(t, tt)
}

func TestAboutPageDirectUpdateActions(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	t.Run("available installs directly", func(t *testing.T) {
		installs, checks := 0, 0
		w := &widget{
			pinned:          defaultPinned,
			face:            faceClassic,
			lang:            langEN,
			updateAvailable: "0.3.0",
			checkUpdate:     func() { checks++ },
			installUpdate:   func() { installs++ },
		}
		_, tt := newUpdateFlowSettings(t, w, now)
		clickUpdateFlow(t, tt, "About")
		if _, ok := tt.Find("Update available: v0.3.0"); !ok {
			t.Error("About tab does not show the available update status")
		}
		if _, ok := tt.Find("Install Update"); !ok {
			t.Fatal("Install Update button missing on the About tab")
		}
		if _, ok := tt.Find("Check for Updates"); ok {
			t.Error("Check for Updates still shown while an update is available")
		}
		clickUpdateFlow(t, tt, "Install Update")
		if installs != 1 || checks != 0 {
			t.Errorf("install calls = %d, check calls = %d, want 1 and 0", installs, checks)
		}
	})

	t.Run("available falls back to check", func(t *testing.T) {
		checks := 0
		w := &widget{
			pinned:          defaultPinned,
			face:            faceClassic,
			lang:            langEN,
			updateAvailable: "0.3.0",
			checkUpdate:     func() { checks++ },
		}
		_, tt := newUpdateFlowSettings(t, w, now)
		clickUpdateFlow(t, tt, "About")
		clickUpdateFlow(t, tt, "Install Update")
		if checks != 1 {
			t.Errorf("check calls = %d, want 1 when installUpdate is nil", checks)
		}
	})

	t.Run("installing shows disabled downloading button", func(t *testing.T) {
		w := &widget{
			pinned:           defaultPinned,
			face:             faceClassic,
			lang:             langEN,
			updateAvailable:  "0.3.0",
			updateInstalling: true,
			installUpdate:    func() {},
		}
		_, tt := newUpdateFlowSettings(t, w, now)
		clickUpdateFlow(t, tt, "About")
		if _, ok := tt.Find("Downloading update"); !ok {
			t.Fatal("Downloading update label missing on the About tab")
		}
		if _, ok := tt.Find("Downloading v0.3.0…"); !ok {
			t.Error("About tab does not show the downloading status")
		}
		if _, ok := tt.Find("Install Update"); ok {
			t.Error("Install Update shown while an update is downloading")
		}
		disabled := false
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleButton && info.Name == "Downloading update" && info.Disabled {
				disabled = true
			}
		}
		if !disabled {
			t.Error("Downloading update button is not disabled")
		}
	})

	t.Run("installed shows restart now", func(t *testing.T) {
		restarts := 0
		w := &widget{
			pinned:          defaultPinned,
			face:            faceClassic,
			lang:            langEN,
			updateAvailable: "0.3.0",
			updateInstalled: true,
			restartUpdate:   func() { restarts++ },
		}
		_, tt := newUpdateFlowSettings(t, w, now)
		clickUpdateFlow(t, tt, "About")
		if _, ok := tt.Find("Installed v0.3.0. Restart to finish."); !ok {
			t.Error("About tab does not show the installed status")
		}
		if _, ok := tt.Find("Restart Now"); !ok {
			t.Fatal("Restart Now button missing on the About tab")
		}
		if _, ok := tt.Find("Install Update"); ok {
			t.Error("Install Update shown after the update installed")
		}
		clickUpdateFlow(t, tt, "Restart Now")
		if restarts != 1 {
			t.Errorf("restart calls = %d, want 1", restarts)
		}
	})
}

func TestAboutPageUpdateActionsChinese(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*widget)
		labels []string
	}{
		{
			name:   "available",
			mutate: func(w *widget) { w.updateAvailable = "0.3.0" },
			labels: []string{"有可用更新：v0.3.0", "安装更新"},
		},
		{
			name: "installing",
			mutate: func(w *widget) {
				w.updateAvailable = "0.3.0"
				w.updateInstalling = true
			},
			labels: []string{"正在下载 0.3.0…", "正在下载更新"},
		},
		{
			name: "installed",
			mutate: func(w *widget) {
				w.updateAvailable = "0.3.0"
				w.updateInstalled = true
			},
			labels: []string{"已安装 0.3.0，重启后完成更新。", "立即重启"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &widget{pinned: defaultPinned, face: faceClassic, lang: langZH}
			if tc.mutate != nil {
				tc.mutate(w)
			}
			_, tt := newUpdateFlowSettings(t, w, now)
			clickUpdateFlow(t, tt, "关于")
			for _, label := range tc.labels {
				if _, ok := tt.Find(label); !ok {
					t.Errorf("Chinese About tab missing %q", label)
				}
			}
		})
	}
}

func TestAboutPageSyncsUpdateStateFromBaseDraft(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	w := &widget{pinned: defaultPinned, face: faceClassic, lang: langEN}
	_, tt := newUpdateFlowSettings(t, w, now)
	clickUpdateFlow(t, tt, "About")
	if _, ok := tt.Find("Check for Updates"); !ok {
		t.Fatal("baseline Check for Updates button missing")
	}
	w.updateAvailable = "0.3.0"
	w.updateInstalling = true
	w.refreshSettings()
	tt.Frame()
	settleUpdateFlow(t, tt)
	if _, ok := tt.Find("Downloading update"); !ok {
		t.Error("base updateInstalling did not sync into the open About page")
	}
	if _, ok := tt.Find("Downloading v0.3.0…"); !ok {
		t.Error("base updateAvailable did not sync the downloading status into the open About page")
	}
	w.updateInstalling = false
	w.updateInstalled = true
	w.refreshSettings()
	tt.Frame()
	settleUpdateFlow(t, tt)
	if _, ok := tt.Find("Restart Now"); !ok {
		t.Error("base updateInstalled did not sync into the open About page")
	}
	if _, ok := tt.Find("Installed v0.3.0. Restart to finish."); !ok {
		t.Error("base installed status did not sync into the open About page")
	}
}
