//go:build !windows

package main

import "github.com/egoist/mygo/ui"

const screenColorSupported = false

func sampleScreenColor(publish func(eyedropPreviewFrame)) (ui.Color, bool) {
	return ui.Color{}, false
}
