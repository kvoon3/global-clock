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

var whatsNew whatsNewWindow

func openWhatsNew(lang Lang, entry changelogEntry) {
	whatsNew.mu.Lock()
	whatsNew.lang = lang
	whatsNew.version = entry.Version
	whatsNew.lines = formatNotes(entry.Body)
	win := whatsNew.win
	whatsNew.mu.Unlock()
	if win != nil {
		win.Show()
		win.Focus()
		win.Invalidate()
		return
	}
	win = mygo.NewWindow(mygo.WindowOptions{
		Title:             lang.tr("whatsnew_title"),
		Width:             updWindowW,
		Height:            updWindowH,
		UseContentSize:    true,
		DisableResize:     true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		Content:           ui.View(whatsNew.view),
	})
	whatsNew.mu.Lock()
	whatsNew.win = win
	whatsNew.mu.Unlock()
	win.OnClosed(func() {
		whatsNew.mu.Lock()
		if whatsNew.win == win {
			whatsNew.win = nil
		}
		whatsNew.mu.Unlock()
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
	lines := append([]string(nil), w.lines...)
	w.mu.Unlock()

	root := ui.Column(c).Fill().Background(updBg).Padding(updPadY, updPadX).Gap(16)
	root.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
			if updateIconBitmap != nil {
				ui.Image(c, updateIconBitmap).Size(58, 58).Fit(ui.Contain)
			}
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, lang.trf("update_eyebrow_fmt", version)).FontSize(11).FontWeight(700).TextColor(updMuted).SingleLine()
				ui.Text(c, lang.tr("whatsnew_title")).FontSize(21).FontWeight(700).TextColor(updInk).SingleLine()
			})
		})
		notes := ui.Scroll(c).Grow(1).Width(updContentW).Background(updPanel).Radius(14).Padding(12, 16).Gap(6)
		notes.Children(func() {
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
