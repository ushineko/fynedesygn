package glance

import (
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// movesItself is true where a window can move itself and read where it is,
// which is what a drawer on the left and a drawer that chooses its side
// need. Elsewhere the compositor does both; see Drawer.SetEdgeHeld and
// Drawer.Choose.
const movesItself = true

var (
	getWindowRect = user32.NewProc("GetWindowRect")
	setWindowPos  = user32.NewProc("SetWindowPos")
)

// hwndOf is the window's handle, or 0 before it is shown.
func hwndOf(win fyne.Window) uintptr {
	native, ok := win.(driver.NativeWindow)
	if !ok {
		return 0
	}
	var hwnd uintptr
	native.RunNative(func(ctx any) {
		if wc, ok := ctx.(driver.WindowsWindowContext); ok {
			hwnd = wc.HWND
		}
	})
	return hwnd
}

// moveWindowBy moves the window sideways by as much as its width changes from
// before to after, in Fyne's units, so its right edge stays; it leaves the
// size alone. See pixelsMoved.
func moveWindowBy(win fyne.Window, before, after float32) {
	nudge(win, pixelsMoved(win.Canvas().Scale(), before, after), 0)
}

// moveWindowUp moves the window up or down by as much as its height changes
// from before to after, in Fyne's units, so its bottom edge stays: a column
// of drawers above the cards (spec 089). It leaves the size alone.
func moveWindowUp(win fyne.Window, before, after float32) {
	nudge(win, 0, pixelsMoved(win.Canvas().Scale(), before, after))
}

// nudge moves the window by whole device pixels.
func nudge(win fyne.Window, dx, dy int32) {
	hwnd := hwndOf(win)
	if hwnd == 0 || (dx == 0 && dy == 0) {
		return
	}
	var r edges
	if ok, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return
	}
	const noSize, noZOrder, noActivate = 0x0001, 0x0004, 0x0010
	_, _, _ = setWindowPos.Call(hwnd, 0,
		uintptr(r.left+dx), uintptr(r.top+dy), 0, 0, noSize|noZOrder|noActivate)
}

// roomAround is the room between the window and each edge of its monitor's
// work area, the taskbar left out, in Fyne's units. A docked window's own
// strip is room it has.
func roomAround(win fyne.Window) (Room, bool) {
	hwnd, scale := hwndOf(win), win.Canvas().Scale()
	if hwnd == 0 || scale == 0 {
		return Room{}, false
	}
	var r edges
	if got, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); got == 0 {
		return Room{}, false
	}
	mon, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&r)), monitorDefaultToNearest)
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if got, _, _ := getMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info))); got == 0 {
		return Room{}, false
	}
	w := info.work
	if b := docks[hwnd]; b != nil && b.placed {
		w = joined(w, b.strip)
	}
	return Room{
		Left:  float32(r.left-w.left) / scale,
		Right: float32(w.right-r.right) / scale,
		Above: float32(r.top-w.top) / scale,
		Below: float32(w.bottom-r.bottom) / scale,
	}, true
}
