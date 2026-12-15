package main

import (
	"os"
	"strings"

	"github.com/egoist/mygo/ui"
)

func normalizeBackground(s string) string {
	return strings.TrimSpace(s)
}

func readBackground(path string) (*ui.Bitmap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ui.DecodeBitmapScaled(data, 1600)
}

func (w *widget) loadBackground(path string) bool {
	b, err := readBackground(path)
	if err != nil {
		w.background = nil
		w.backgroundErr = true
		return false
	}
	w.background = b
	w.backgroundErr = false
	return true
}

func (w *widget) setBackgroundImage(path string) bool {
	path = normalizeBackground(path)
	if path == "" {
		return false
	}
	b, err := readBackground(path)
	if err != nil {
		w.backgroundErr = true
		w.notifyChanged()
		return false
	}
	w.backgroundPath = path
	w.background = b
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
	return true
}

func (w *widget) clearBackground() {
	if w.backgroundPath == "" && w.background == nil && !w.backgroundErr {
		return
	}
	w.backgroundPath = ""
	w.background = nil
	w.backgroundErr = false
	w.rememberLook()
	w.notifyChanged()
}

func (w *widget) chooseBackground() {
	picker := w.backgroundPicker
	if picker == nil {
		return
	}
	title := w.lang.tr("settings_background_pick_title")
	go func() {
		path, err := picker(title)
		if err != nil || path == "" {
			return
		}
		w.runOnMain(func() {
			w.setBackgroundImage(path)
		})
	}()
}
