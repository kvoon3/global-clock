package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func normalizeBackground(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, builtinBackgroundPrefix) {
		if b, ok := builtinBackgroundFromSpec(s); ok {
			return builtinBackgroundPrefix + b.ID
		}
		return ""
	}
	return s
}

func readBackground(spec string) (*ui.Bitmap, error) {
	spec = strings.TrimSpace(spec)
	if strings.HasPrefix(spec, builtinBackgroundPrefix) {
		b, ok := builtinBackgroundFromSpec(spec)
		if !ok || b.Bitmap == nil {
			return nil, fmt.Errorf("unknown builtin background %q", spec)
		}
		return b.Bitmap, nil
	}
	data, err := os.ReadFile(spec)
	if err != nil {
		return nil, err
	}
	return ui.DecodeBitmapScaled(data, 1600)
}

func (w *widget) loadBackground(spec string) bool {
	b, err := readBackground(spec)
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

func (w *widget) setBuiltinBackground(id string) bool {
	b, ok := lookupBuiltinBackground(id)
	if !ok || b.Bitmap == nil {
		return false
	}
	w.backgroundPath = builtinBackgroundPrefix + b.ID
	w.background = b.Bitmap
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
	var parent *mygo.Window
	if w.backgroundParent != nil {
		parent = w.backgroundParent()
	}
	title := w.lang.tr("settings_background_pick_title")
	go func() {
		path, err := picker(title, parent)
		if err != nil || path == "" {
			return
		}
		w.runOnMain(func() {
			w.setBackgroundImage(path)
		})
	}()
}
