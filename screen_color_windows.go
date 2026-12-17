//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

const screenColorSupported = true

//go:embed resources/eyedropper.png
var eyedropperPNG []byte

var (
	screenUser32 = syscall.NewLazyDLL("user32.dll")
	screenGdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetAsyncKeyState     = screenUser32.NewProc("GetAsyncKeyState")
	procGetCursorPos         = screenUser32.NewProc("GetCursorPos")
	procGetDC                = screenUser32.NewProc("GetDC")
	procReleaseDC            = screenUser32.NewProc("ReleaseDC")
	procCreateIconIndirect   = screenUser32.NewProc("CreateIconIndirect")
	procDestroyCursor        = screenUser32.NewProc("DestroyCursor")
	procSetSystemCursor      = screenUser32.NewProc("SetSystemCursor")
	procSystemParametersInfo = screenUser32.NewProc("SystemParametersInfoW")
	procCreateDIBSection     = screenGdi32.NewProc("CreateDIBSection")
	procCreateBitmap         = screenGdi32.NewProc("CreateBitmap")
	procDeleteObject         = screenGdi32.NewProc("DeleteObject")
	procCreateCompatibleDC   = screenGdi32.NewProc("CreateCompatibleDC")
	procSelectObject         = screenGdi32.NewProc("SelectObject")
	procBitBlt               = screenGdi32.NewProc("BitBlt")
	procDeleteDC             = screenGdi32.NewProc("DeleteDC")
)

type screenPoint struct {
	X int32
	Y int32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [3]uint32
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

var dropperCursorIDs = [...]uintptr{32512, 32513, 32649, 32515}

func screenKeyDown(vk int) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func cursorDIBPixels(img image.Image) (int, int, []byte) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return 0, 0, nil
	}
	pixels := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c, ok := color.NRGBAModel.Convert(img.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			if !ok {
				c = color.NRGBA{}
			}
			off := (y*w + x) * 4
			pixels[off] = c.B
			pixels[off+1] = c.G
			pixels[off+2] = c.R
			pixels[off+3] = c.A
		}
	}
	return w, h, pixels
}

func createDropperCursor(pixels []byte, w, h int) uintptr {
	info := bitmapInfo{}
	info.Header.Size = uint32(unsafe.Sizeof(info.Header))
	info.Header.Width = int32(w)
	info.Header.Height = -int32(h)
	info.Header.Planes = 1
	info.Header.BitCount = 32
	info.Header.Compression = 0
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return 0
	}
	var bits unsafe.Pointer
	hbmColor, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	procReleaseDC.Call(0, hdc)
	if hbmColor == 0 || bits == nil {
		return 0
	}
	copy(unsafe.Slice((*byte)(bits), len(pixels)), pixels)
	maskStride := ((w + 15) / 16) * 2
	maskBits := make([]byte, h*maskStride)
	var maskPtr uintptr
	if len(maskBits) > 0 {
		maskPtr = uintptr(unsafe.Pointer(&maskBits[0]))
	}
	hbmMask, _, _ := procCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, maskPtr)
	runtime.KeepAlive(maskBits)
	if hbmMask == 0 {
		procDeleteObject.Call(hbmColor)
		return 0
	}
	ii := iconInfo{fIcon: 1, xHotspot: 2, yHotspot: 2, hbmMask: hbmMask, hbmColor: hbmColor}
	cur, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	procDeleteObject.Call(hbmMask)
	procDeleteObject.Call(hbmColor)
	return cur
}

func installDropperCursor() bool {
	img, err := png.Decode(bytes.NewReader(eyedropperPNG))
	if err != nil {
		return false
	}
	w, h, pixels := cursorDIBPixels(img)
	if w <= 0 || h <= 0 {
		return false
	}
	handles := make([]uintptr, 0, len(dropperCursorIDs))
	for range dropperCursorIDs {
		cur := createDropperCursor(pixels, w, h)
		if cur == 0 {
			for _, handle := range handles {
				procDestroyCursor.Call(handle)
			}
			return false
		}
		handles = append(handles, cur)
	}
	changed := false
	for i, id := range dropperCursorIDs {
		ok, _, _ := procSetSystemCursor.Call(handles[i], id)
		if ok == 0 {
			continue
		}
		changed = true
	}
	return changed
}

func restoreSystemCursors() {
	procSystemParametersInfo.Call(0x0057, 0, 0, 0)
}

type gridCapturer struct {
	hdc   uintptr
	memDC uintptr
	hbm   uintptr
	old   uintptr
	bits  unsafe.Pointer
}

func newGridCapturer(hdc uintptr) *gridCapturer {
	g := &gridCapturer{hdc: hdc}
	g.memDC, _, _ = procCreateCompatibleDC.Call(hdc)
	if g.memDC == 0 {
		return g
	}
	bi := bitmapInfo{}
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = 11
	bi.Header.Height = -11
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	bi.Header.Compression = 0
	g.hbm, _, _ = procCreateDIBSection.Call(g.memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&g.bits)), 0, 0)
	if g.hbm == 0 {
		procDeleteDC.Call(g.memDC)
		g.memDC = 0
		return g
	}
	g.old, _, _ = procSelectObject.Call(g.memDC, g.hbm)
	return g
}

func (g *gridCapturer) close() {
	if g.memDC != 0 {
		if g.old != 0 {
			procSelectObject.Call(g.memDC, g.old)
		}
		if g.hbm != 0 {
			procDeleteObject.Call(g.hbm)
		}
		procDeleteDC.Call(g.memDC)
	}
	procReleaseDC.Call(0, g.hdc)
}

func (g *gridCapturer) capture(cx, cy int) [11][11]ui.Color {
	var grid [11][11]ui.Color
	if g.memDC == 0 || g.bits == nil {
		return grid
	}
	ok, _, _ := procBitBlt.Call(g.memDC, 0, 0, 11, 11, g.hdc, uintptr(int32(cx-5)), uintptr(int32(cy-5)), uintptr(0x40cc0020))
	if ok == 0 {
		return grid
	}
	pix := unsafe.Slice((*byte)(g.bits), 11*11*4)
	for gy := 0; gy < 11; gy++ {
		for gx := 0; gx < 11; gx++ {
			off := (gy*11 + gx) * 4
			grid[gy][gx] = ui.RGB(pix[off+2], pix[off+1], pix[off])
		}
	}
	return grid
}

func sampleScreenColor(publish func(eyedropPreviewFrame)) (ui.Color, bool) {
	restored := false
	defer func() {
		if restored {
			restoreSystemCursors()
		}
	}()
	if installDropperCursor() {
		restored = true
	}
	for screenKeyDown(0x01) {
		if screenKeyDown(0x1b) {
			return ui.Color{}, false
		}
		time.Sleep(10 * time.Millisecond)
	}
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return ui.Color{}, false
	}
	capturer := newGridCapturer(hdc)
	defer capturer.close()
	var lastPublish time.Time
	var lastX, lastY int
	haveLast := false
	for {
		if screenKeyDown(0x1b) {
			return ui.Color{}, false
		}
		var pt screenPoint
		r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		if r == 0 {
			return ui.Color{}, false
		}
		cx, cy := int(pt.X), int(pt.Y)
		grid := capturer.capture(cx, cy)
		center := grid[5][5]
		if publish != nil {
			now := time.Now()
			if !haveLast || cx != lastX || cy != lastY || now.Sub(lastPublish) >= 33*time.Millisecond {
				publish(eyedropPreviewFrame{X: cx, Y: cy, Center: center, Grid: grid})
				lastPublish = now
				lastX, lastY = cx, cy
				haveLast = true
			}
		}
		if screenKeyDown(0x01) {
			return center, true
		}
		time.Sleep(16 * time.Millisecond)
	}
}
