package glance

/*
A glance window can be docked to an edge of the screen on Windows (spec 091).

Docked, it is an AppBar, as the taskbar is: the shell keeps the strip it
stands in out of the area windows are maximized into. The strip runs the whole
of the edge and is as deep as the window, and follows it. The window stands in
a corner of it, the top one down a side and the left one along the top or
bottom, and its drawers share the rest (SetStrip).

What is here is the geometry, in device pixels, so it is tested everywhere;
dock_windows.go does the asking. On Wayland a docked window is another kind of
surface, which the program asks its toolkit for before the window is made, and
Dock does nothing.
*/

// Edge is an edge of the screen.
type Edge int

// The edges a window can be docked to.
const (
	EdgeLeft Edge = iota
	EdgeRight
	EdgeTop
	EdgeBottom
)

// along reports whether the edge runs across the screen.
func (e Edge) along() bool { return e == EdgeTop || e == EdgeBottom }

// Docking is where a window is docked.
type Docking struct {
	Edge Edge

	// Gap is kept between the window and the start of the work area, in
	// Fyne's units: above the window, and below it at the bottom edge.
	Gap float32

	// Screen is the screen to dock on, as Window.ScreenName gives it. Empty
	// is the one the window opens on. A screen that is not there is the
	// primary one until it comes back.
	Screen string

	// OnStrip is told the strip's length in Fyne's units, from the cards'
	// start to the far end, once it is known and whenever it changes. The
	// panel has been given it by then (Panel.SetStrip). It runs on the UI
	// thread.
	OnStrip func(length float32)
}

// CanDock reports whether Dock docks a window on this system.
func CanDock() bool { return dockSupported }

/*
Dock docks the window when it is shown, and reports whether it will be: false
where CanDock is, and the window floats. It is called once, before
ShowAndRun.

A docked window is not moved by a drag, by the drawers or by anything else.
Give it drawers that go along its edge, Below down a side and Right along the
top or bottom, and offer neither Fill nor tucking.
*/
func (w *Window) Dock(d Docking) bool {
	if !dockSupported {
		return false
	}
	w.docking = &d
	return true
}

// ScreenName names the screen the window is on, for Docking.Screen: a name
// that is the same when the screen has been away. It is empty before the
// window is shown and where CanDock is false.
func (w *Window) ScreenName() string { return screenName(w.win) }

// display is a monitor as Docking.Screen chooses among them.
type display struct {
	name    string
	primary bool
	rect    edges
}

// chooseDisplay is the named screen, or the primary one while it is away.
func chooseDisplay(all []display, name string) (display, bool) {
	var fallback display
	found := false
	for _, s := range all {
		if s.name == name {
			return s, true
		}
		if s.primary || !found {
			fallback, found = s, true
		}
	}
	return fallback, found
}

// stripAt is the whole of an edge of the rectangle, that deep.
func stripAt(r edges, e Edge, depth int32) edges {
	switch e {
	case EdgeRight:
		r.left = r.right - depth
	case EdgeTop:
		r.bottom = r.top + depth
	case EdgeBottom:
		r.top = r.bottom - depth
	default:
		r.right = r.left + depth
	}
	return r
}

// stripDepth is how deep a strip is for a window of that size: the window's
// size across the edge, and the gap where it lies that way.
func stripDepth(e Edge, gap, width, height int32) int32 {
	if e.along() {
		return height + gap
	}
	return width
}

// stripCorner is where a window of that size stands in the strip.
func stripCorner(strip edges, e Edge, gap, width, height int32) (x, y int32) {
	switch e {
	case EdgeRight:
		return strip.right - width, strip.top + gap
	case EdgeBottom:
		return strip.left, strip.bottom - gap - height
	default:
		return strip.left, strip.top + gap
	}
}

// stripRun is how long the strip is from the cards' start to its far end.
func stripRun(strip edges, e Edge, gap int32) int32 {
	if e.along() {
		return strip.right - strip.left
	}
	return strip.bottom - strip.top - gap
}

// joined is the smallest rectangle holding both: a docked window's own strip
// is not in its screen's work area, and is room it has.
func joined(a, b edges) edges {
	return edges{
		left:   min(a.left, b.left),
		top:    min(a.top, b.top),
		right:  max(a.right, b.right),
		bottom: max(a.bottom, b.bottom),
	}
}
