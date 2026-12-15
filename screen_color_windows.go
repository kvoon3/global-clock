//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

const screenColorSupported = true

var (
	screenUser32 = syscall.NewLazyDLL("user32.dll")
	screenGdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetAsyncKeyState = screenUser32.NewProc("GetAsyncKeyState")
	procGetCursorPos     = screenUser32.NewProc("GetCursorPos")
	procGetDC            = screenUser32.NewProc("GetDC")
	procReleaseDC        = screenUser32.NewProc("ReleaseDC")
	procGetPixel         = screenGdi32.NewProc("GetPixel")
)

type screenPoint struct {
	X int32
	Y int32
}

func screenKeyDown(vk int) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func sampleScreenColor() (ui.Color, bool) {
	for screenKeyDown(0x01) {
		if screenKeyDown(0x1b) {
			return ui.Color{}, false
		}
		time.Sleep(10 * time.Millisecond)
	}
	for {
		if screenKeyDown(0x1b) {
			return ui.Color{}, false
		}
		if screenKeyDown(0x01) {
			var pt screenPoint
			r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			if r == 0 {
				return ui.Color{}, false
			}
			hdc, _, _ := procGetDC.Call(0)
			if hdc == 0 {
				return ui.Color{}, false
			}
			pixel, _, _ := procGetPixel.Call(hdc, uintptr(pt.X), uintptr(pt.Y))
			procReleaseDC.Call(0, hdc)
			if pixel == 0xffffffff {
				return ui.Color{}, false
			}
			return ui.RGB(uint8(pixel&0xff), uint8((pixel>>8)&0xff), uint8((pixel>>16)&0xff)), true
		}
		time.Sleep(10 * time.Millisecond)
	}
}
