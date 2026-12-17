package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
)

//go:embed resources/tray.png
var trayIconPNG []byte

type trayActions struct {
	showHide     func()
	settings     func()
	checkUpdates func()
	quit         func()
}

type trayController struct {
	w          *widget
	tray       *mygo.Tray
	actions    trayActions
	pinItem    *mygo.MenuItem
	toggleItem *mygo.MenuItem
	checkItem  *mygo.MenuItem
}

func newTrayController(w *widget, actions trayActions) *trayController {
	t := &trayController{w: w, actions: actions}
	menu := t.buildMenu()
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "main",
		Icon:    trayIconPNG,
		ToolTip: w.lang.tr("tray_tooltip"),
		Menu:    menu,
	})
	if err != nil {
		log.Printf("global-clock: creating tray icon: %v", err)
		return nil
	}
	t.tray = tray
	w.pinChanged = func(bool) { t.refresh() }
	t.refresh()
	return t
}

func (t *trayController) buildMenu() *mygo.Menu {
	w := t.w
	t.toggleItem = &mygo.MenuItem{
		ID:    "toggle",
		Label: w.lang.tr("tray_toggle"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			if t.actions.showHide != nil {
				t.actions.showHide()
			}
		},
	}
	settingsItem := &mygo.MenuItem{
		ID:    "settings",
		Label: w.lang.tr("tray_settings"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			if t.actions.settings != nil {
				t.actions.settings()
			}
		},
	}
	t.checkItem = &mygo.MenuItem{
		ID:    "check-updates",
		Label: w.lang.tr("tray_check_updates"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			if t.actions.checkUpdates != nil {
				t.actions.checkUpdates()
			}
		},
	}
	t.pinItem = &mygo.MenuItem{
		ID:      "pin",
		Label:   w.lang.tr("tray_pin"),
		Type:    mygo.MenuItemCheckbox,
		Checked: w.pinned,
		Click: func(item *mygo.MenuItem, _ *mygo.Window) {
			w.setPinned(item.Checked)
		},
	}
	quitItem := &mygo.MenuItem{
		ID:    "quit",
		Label: w.lang.tr("tray_quit"),
		Click: func(*mygo.MenuItem, *mygo.Window) {
			if t.actions.quit != nil {
				t.actions.quit()
			}
		},
	}
	return mygo.NewMenu(append(devMenuTitle(),
		t.toggleItem,
		settingsItem,
		t.checkItem,
		mygo.Separator(),
		t.pinItem,
		mygo.Separator(),
		quitItem,
	))
}

func (t *trayController) relocalize() {
	if t == nil {
		return
	}
	menu := t.buildMenu()
	if t.tray != nil {
		t.tray.SetMenu(menu)
	}
	t.refresh()
}

func (t *trayController) refresh() {
	if t == nil {
		return
	}
	w := t.w
	if t.pinItem != nil {
		t.pinItem.SetChecked(w.pinned)
	}
	if t.checkItem != nil {
		label := w.lang.tr("tray_check_updates")
		if w.updateAvailable != "" {
			label = w.lang.trf("update_notice_fmt", w.updateAvailable)
		}
		t.checkItem.SetLabel(label)
	}
	if t.tray != nil {
		tip := w.lang.tr("tray_tooltip")
		if w.updateAvailable != "" {
			tip = w.lang.trf("tray_update_tip_fmt", w.updateAvailable)
		}
		t.tray.SetToolTip(tip + devTraySuffix())
	}
}
