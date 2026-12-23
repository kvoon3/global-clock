package main

import (
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type whatsNewWindow struct {
	mu      sync.Mutex
	lang    Lang
	version string
	lines   []string
	win     *mygo.Window
}

func (w *whatsNewWindow) open(lang Lang, entry changelogEntry) {
	w.mu.Lock()
	w.lang = lang
	w.version = entry.Version
	w.lines = formatNotes(entry.Body)
	win := w.win
	w.mu.Unlock()
	if win != nil {
		win.Show()
		win.Focus()
		win.Invalidate()
		return
	}
	win = mygo.NewWindow(fixedDialogOptions(lang.tr("whatsnew_title"), w.view))
	w.mu.Lock()
	w.win = win
	w.mu.Unlock()
	win.OnClosed(func() {
		w.mu.Lock()
		if w.win == win {
			w.win = nil
		}
		w.mu.Unlock()
	})
	win.Focus()
}

func (w *whatsNewWindow) closeWindow() {
	w.mu.Lock()
	win := w.win
	w.mu.Unlock()
	if win != nil {
		win.Close()
	}
}

func (w *whatsNewWindow) view(c *ui.Context) {
	w.mu.Lock()
	lang := w.lang
	version := w.version
	lines := w.lines
	w.mu.Unlock()

	c.Root().Background(ui.Transparent)
	root := ui.Column(c).Fill().Background(updBg).Radius(radiusWindow).Padding(updPadY, updPadX).Gap(16)
	root.Children(func() {
		updateWindowHeader(c, lang.trf("update_eyebrow_fmt", version), lang.tr("whatsnew_title"))
		updateNotesPanel(c, func() {
			for _, line := range lines {
				ui.Text(c, line).FontSize(13).TextColor(updInk).Width(updContentW - 32)
			}
		})
		footer := ui.Row(c).Width(updContentW).Justify(ui.End).AlignItems(ui.Center).Gap(8)
		footer.Children(func() {
			updateWindowButton(c, "whatsnew-releases", lang.tr("btn_releases"), false, openReleases)
			updateWindowButton(c, "whatsnew-close", lang.tr("btn_close"), true, func() { go w.closeWindow() })
		})
	})
}
