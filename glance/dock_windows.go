package glance

import (
	"math"
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
)

/*
The AppBar (spec 091).

The shell does the reserving and tells the window of changes; the window says
how deep the strip is and stands in it. Three things about that are not
obvious.

**The shell moves the window out of its own strip.** It applies the new work
area after ABM_SETPOS has returned and moves windows lying outside it back
in, the AppBar's own with them, so a window that had placed itself ended
beside its strip. Every move and size of the window passes WM_WINDOWPOSCHANGING
first, and there the place is corrected (hold): it is never anywhere else, for
the shell, a drawer's resize or a drag alike, and a wider window grows away
from its corner in one step.

**The strip is set from a message of its own** (dockSettle), posted when the
size has changed. SHAppBarMessage waits for the shell, which may be sending
this window messages meanwhile, and that must not happen inside a resize.

**A hidden window keeps its strip.** The full-screen watch hides the window
and the AppBar stays, so maximized windows do not move.

**A docked window does not stay minimised.** Windows 11 minimises the windows
of a screen that goes away, and a minimised one held an empty strip on the
screen that was left, as wide as a minimised window is.
*/

// dockSupported is true: the shell docks a window that registers as an
// AppBar.
const dockSupported = true

var (
	shell32               = syscall.NewLazyDLL("shell32.dll")
	shAppBarMessage       = shell32.NewProc("SHAppBarMessage")
	registerWindowMessage = user32.NewProc("RegisterWindowMessageW")
	enumDisplayMonitors   = user32.NewProc("EnumDisplayMonitors")
	enumDisplayDevices    = user32.NewProc("EnumDisplayDevicesW")
	showWindow            = user32.NewProc("ShowWindow")
)

const (
	abmNew      = 0
	abmRemove   = 1
	abmQueryPos = 2
	abmSetPos   = 3

	abnPosChanged = 1

	wmDestroy           = 0x0002
	wmWindowPosChanging = 0x0046
	wmWindowPosChanged  = 0x0047
	wmDisplayChange     = 0x007E
	wmDPIChanged        = 0x02E0

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010

	monitorInfoPrimary     = 1
	displayDeviceInterface = 1 // EDD_GET_DEVICE_INTERFACE_NAME
)

// abeOf are the shell's names for the edges.
var abeOf = map[Edge]uint32{EdgeLeft: 0, EdgeTop: 1, EdgeRight: 2, EdgeBottom: 3}

// appBarData is APPBARDATA.
type appBarData struct {
	size     uint32
	hwnd     uintptr
	callback uint32
	edge     uint32
	rect     edges
	param    uintptr
}

// windowPos is WINDOWPOS.
type windowPos struct {
	hwnd, after  uintptr
	x, y, cx, cy int32
	flags        uint32
}

// monitorInfoEx is MONITORINFOEXW.
type monitorInfoEx struct {
	monitorInfo
	device [32]uint16
}

// displayDevice is DISPLAY_DEVICEW.
type displayDevice struct {
	size   uint32
	name   [32]uint16
	label  [128]uint16
	flags  uint32
	id     [128]uint16
	regKey [128]uint16
}

// The messages a docked window is sent: the shell's, one of its own to set
// the strip, and the one a new taskbar announces itself with. Registered
// names, so they collide with nothing GLFW uses.
var dockNotify, dockSettle, taskbarCreated = windowMessage("fynedesygn.glance.dock"),
	windowMessage("fynedesygn.glance.dock.settle"), windowMessage("TaskbarCreated")

func windowMessage(name string) uintptr {
	s, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0
	}
	id, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(s)))
	return id
}

// appBar is a docked window. It is used on the UI thread alone, which is the
// window's own.
type appBar struct {
	hwnd uintptr
	w    *Window
	at   Docking

	registered bool
	// strip is what the shell was last given; placed is whether it has been.
	strip  edges
	placed bool
	// gap is Docking.Gap in device pixels, at the scale of the last settle.
	gap int32
	// width and height are the window's at the last settle.
	width, height int32
	// posted is whether a settle is on its way.
	posted bool
	// length is the last told to Docking.OnStrip.
	length float32
}

// docks are the docked windows. Read and written on the UI thread alone.
var docks = map[uintptr]*appBar{}

// startDock docks the window, which has just been shown.
func startDock(w *Window) {
	hwnd := hwndOf(w.win)
	if w.docking == nil || hwnd == 0 || docks[hwnd] != nil {
		return
	}
	snapEdges(hwnd)
	b := &appBar{hwnd: hwnd, w: w, at: *w.docking}
	docks[hwnd] = b
	b.settle()
}

func (b *appBar) data() appBarData {
	d := appBarData{hwnd: b.hwnd, callback: uint32(dockNotify), edge: abeOf[b.at.Edge]}
	d.size = uint32(unsafe.Sizeof(d))
	return d
}

func (b *appBar) ask(message uintptr, d *appBarData) bool {
	ok, _, _ := shAppBarMessage.Call(message, uintptr(unsafe.Pointer(d)))
	return ok != 0
}

/*
settle gives the shell the strip the window needs as it is now, and stands the
window in it. Nothing is asked of the shell where the strip is the one it has,
so a notification that is the answer to the window's own request ends here.
*/
func (b *appBar) settle() {
	b.posted = false
	if !b.registered {
		d := b.data()
		if b.registered = b.ask(abmNew, &d); !b.registered {
			return // no shell yet: its taskbar announces itself (TaskbarCreated)
		}
	}
	if !b.restored() {
		return
	}
	on, ok := b.display()
	var r edges
	if got, _, _ := getWindowRect.Call(b.hwnd, uintptr(unsafe.Pointer(&r))); !ok || got == 0 {
		return
	}
	scale := b.w.win.Canvas().Scale()
	b.gap = int32(math.Round(float64(b.at.Gap * scale)))
	b.width, b.height = r.right-r.left, r.bottom-r.top
	depth := stripDepth(b.at.Edge, b.gap, b.width, b.height)

	d := b.data()
	d.rect = stripAt(on.rect, b.at.Edge, depth)
	b.ask(abmQueryPos, &d)
	// The shell moves the rectangle off the taskbar and other AppBars, and
	// may leave it shallower: the depth is the window's.
	d.rect = stripAt(d.rect, b.at.Edge, depth)
	if !b.placed || d.rect != b.strip {
		// Taken up before the shell is told, which moves windows while it is.
		b.strip, b.placed = d.rect, true
		b.ask(abmSetPos, &d)
		b.strip = d.rect
	}
	b.stand()
	b.tell(scale)
}

// restored takes the window out of its minimised state, and is whether it can
// be measured. One that is hidden too is left so, since showing it is the
// full-screen watch's to do, and that restores it: it has no size until then,
// so its strip is set again when it has one.
func (b *appBar) restored() bool {
	if iconic, _, _ := isIconic.Call(b.hwnd); iconic == 0 {
		return true
	}
	b.width, b.height = 0, 0
	if visible, _, _ := isWindowVisible.Call(b.hwnd); visible == 0 {
		return false
	}
	_, _, _ = showWindow.Call(b.hwnd, swShowNoActivate)
	iconic, _, _ := isIconic.Call(b.hwnd)
	return iconic == 0
}

// stand puts the window in its corner; hold gives the place. A minimised one
// takes it when it is restored.
func (b *appBar) stand() {
	if iconic, _, _ := isIconic.Call(b.hwnd); iconic != 0 {
		return
	}
	_, _, _ = setWindowPos.Call(b.hwnd, 0, 0, 0, 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
}

// tell gives the panel the strip's length when it has changed.
func (b *appBar) tell(scale float32) {
	if scale <= 0 {
		return
	}
	length := float32(stripRun(b.strip, b.at.Edge, b.gap)) / scale
	if length == b.length {
		return
	}
	b.length = length
	fyne.Do(func() {
		if docks[b.hwnd] != b || b.length != length {
			return
		}
		b.w.panel.SetStrip(length)
		if b.at.OnStrip != nil {
			b.at.OnStrip(length)
		}
	})
}

// later posts a settle, one at a time.
func (b *appBar) later() {
	if b.posted {
		return
	}
	ok, _, _ := postMessage.Call(b.hwnd, dockSettle, 0, 0)
	b.posted = ok != 0
}

// hold corrects a place the window is about to take to its corner of the
// strip, at the size it will have there. A minimised window is left where
// Windows keeps those.
func (b *appBar) hold(p *windowPos) {
	if !b.placed || p.flags&(swpNoMove|swpNoSize) == swpNoMove|swpNoSize {
		return
	}
	if iconic, _, _ := isIconic.Call(b.hwnd); iconic != 0 {
		return
	}
	width, height := p.cx, p.cy
	if p.flags&swpNoSize != 0 {
		var r edges
		if ok, _, _ := getWindowRect.Call(b.hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
			return
		}
		width, height = r.right-r.left, r.bottom-r.top
	}
	p.x, p.y = stripCorner(b.strip, b.at.Edge, b.gap, width, height)
	p.flags &^= swpNoMove
}

// after sees a message once the window's own procedure has had it.
func (b *appBar) after(msg, wparam, lparam uintptr) {
	switch msg {
	case wmWindowPosChanging:
		if lparam != 0 {
			// lParam is a WINDOWPOS the system owns for the length of the call.
			b.hold((*windowPos)(unsafe.Add(nil, lparam)))
		}
	case wmWindowPosChanged:
		var r edges
		if ok, _, _ := getWindowRect.Call(b.hwnd, uintptr(unsafe.Pointer(&r))); ok != 0 &&
			(r.right-r.left != b.width || r.bottom-r.top != b.height) {
			b.later()
		}
	case wmDisplayChange, wmDPIChanged:
		b.later()
	case dockNotify:
		if wparam == abnPosChanged {
			b.later()
		}
	case dockSettle:
		b.settle()
	case taskbarCreated:
		// A new shell knows of no AppBar. The message also comes when the
		// taskbar has only changed its scale, and then the shell has this
		// one still and refuses it a second time, so it is taken out first.
		d := b.data()
		b.ask(abmRemove, &d)
		b.registered, b.placed = false, false
		b.later()
	case wmDestroy:
		d := b.data()
		b.ask(abmRemove, &d)
		delete(docks, b.hwnd)
	}
}

// display is the screen the window is docked on: the named one, the primary while
// that is away, and with no name the one the window is on.
func (b *appBar) display() (display, bool) {
	if b.at.Screen != "" {
		return chooseDisplay(displays(), b.at.Screen)
	}
	mon, _, _ := monitorFromWindow.Call(b.hwnd, monitorDefaultToNearest)
	return displayOf(mon)
}

// screenName is the name of the screen the window is on.
func screenName(win fyne.Window) string {
	hwnd := hwndOf(win)
	if hwnd == 0 {
		return ""
	}
	mon, _, _ := monitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	s, _ := displayOf(mon)
	return s.name
}

// displayOf describes a monitor. Its name is the path of the display device,
// which is the screen's own on its connector; \\.\DISPLAY1 is only an order,
// and another screen's once one has gone. It is that order where there is no
// device.
func displayOf(mon uintptr) (display, bool) {
	info := monitorInfoEx{}
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := getMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return display{}, false
	}
	s := display{
		name:    syscall.UTF16ToString(info.device[:]),
		primary: info.flags&monitorInfoPrimary != 0,
		rect:    info.monitor,
	}
	dev := displayDevice{}
	dev.size = uint32(unsafe.Sizeof(dev))
	ok, _, _ := enumDisplayDevices.Call(uintptr(unsafe.Pointer(&info.device[0])), 0,
		uintptr(unsafe.Pointer(&dev)), displayDeviceInterface)
	if id := syscall.UTF16ToString(dev.id[:]); ok != 0 && id != "" {
		s.name = id
	}
	return s, true
}

// enumerated is what the callback has found, on the UI thread alone. The
// callback is made once: the runtime keeps a fixed number of them.
var (
	enumerated  []display
	monitorProc = syscall.NewCallback(func(mon, _, _, _ uintptr) uintptr {
		if s, ok := displayOf(mon); ok {
			enumerated = append(enumerated, s)
		}
		return 1
	})
)

// displays are the monitors there are.
func displays() []display {
	enumerated = nil
	_, _, _ = enumDisplayMonitors.Call(0, 0, monitorProc, 0)
	return enumerated
}
