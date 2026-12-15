package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestTrayMenuActionsAndLabels(t *testing.T) {
	showHide, settings, check, quit := 0, 0, 0, 0
	pinCh := make(chan bool, 1)
	w := &widget{pinned: true, lang: langEN, pin: func(v bool) { pinCh <- v }}
	tr := &trayController{w: w, actions: trayActions{
		showHide:     func() { showHide++ },
		settings:     func() { settings++ },
		checkUpdates: func() { check++ },
		quit:         func() { quit++ },
	}}
	menu := tr.buildMenu()
	items := menu.Items()
	if len(items) != 7 {
		t.Fatalf("tray menu has %d items, want 7 (two separators)", len(items))
	}
	if items[0].Label != "Show / Hide Clock" || items[1].Label != "Settings…" || items[2].Label != "Check for Updates…" || items[4].Label != "Pin on Top" || items[6].Label != "Quit Global Clock" {
		t.Errorf("English tray labels = %q %q %q %q %q", items[0].Label, items[1].Label, items[2].Label, items[4].Label, items[6].Label)
	}
	if items[3].Type != mygo.MenuItemSeparator || items[5].Type != mygo.MenuItemSeparator {
		t.Error("tray separators missing")
	}
	if items[4].Type != mygo.MenuItemCheckbox || !items[4].Checked {
		t.Errorf("pin tray item type=%v checked=%v, want checked checkbox", items[4].Type, items[4].Checked)
	}
	items[0].Click(items[0], nil)
	items[1].Click(items[1], nil)
	items[2].Click(items[2], nil)
	items[6].Click(items[6], nil)
	if showHide != 1 || settings != 1 || check != 1 || quit != 1 {
		t.Errorf("tray actions = showHide %d settings %d check %d quit %d, want 1 each", showHide, settings, check, quit)
	}
	// Menu checkbox toggles its Checked state before Click; the widget is
	// updated to match.
	items[4].Checked = false
	items[4].Click(items[4], nil)
	if w.pinned {
		t.Error("tray pin click did not unpin the widget")
	}
	select {
	case v := <-pinCh:
		if v {
			t.Error("pin callback got true, want false")
		}
	case <-time.After(time.Second):
		t.Error("pin callback was not called")
	}

	// Chinese labels.
	w2 := &widget{pinned: true, lang: langZH}
	tr2 := &trayController{w: w2, actions: trayActions{}}
	items2 := tr2.buildMenu().Items()
	if items2[0].Label != "显示/隐藏时钟" || items2[1].Label != "设置…" || items2[2].Label != "检查更新…" || items2[4].Label != "窗口置顶" || items2[6].Label != "退出 Global Clock" {
		t.Errorf("Chinese tray labels = %q %q %q %q %q", items2[0].Label, items2[1].Label, items2[2].Label, items2[4].Label, items2[6].Label)
	}
}

func TestTrayRelocalize(t *testing.T) {
	w := &widget{pinned: true, lang: langEN}
	tr := &trayController{w: w, actions: trayActions{}}
	tr.buildMenu()
	if tr.toggleItem.Label != "Show / Hide Clock" {
		t.Fatalf("initial tray label = %q", tr.toggleItem.Label)
	}
	w.lang = langZH
	tr.relocalize()
	if tr.toggleItem.Label != "显示/隐藏时钟" || tr.checkItem.Label != "检查更新…" || tr.pinItem.Label != "窗口置顶" {
		t.Errorf("relocalized tray labels = %q %q %q", tr.toggleItem.Label, tr.checkItem.Label, tr.pinItem.Label)
	}
}

func TestTrayCheckItemShowsUpdate(t *testing.T) {
	w := &widget{pinned: true, lang: langEN, updateAvailable: "0.3.0"}
	tr := &trayController{w: w, actions: trayActions{}}
	tr.buildMenu()
	tr.refresh()
	if tr.checkItem.Label != "Update available · v0.3.0" {
		t.Errorf("tray check item label = %q, want update available label", tr.checkItem.Label)
	}
}
