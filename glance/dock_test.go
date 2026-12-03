package glance

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"
)

// The strip runs the whole of its edge, and the window stands in its corner,
// the gap from the work area's edge and growing away from the corner.
func TestAWindowStandsInTheCornerOfItsStrip(t *testing.T) {
	mon := edges{left: 100, top: 50, right: 2100, bottom: 1050}
	const gap, w, h = 8, 300, 400
	for _, c := range []struct {
		name  string
		edge  Edge
		strip edges
		x, y  int32
		run   int32
	}{
		{"left", EdgeLeft, edges{100, 50, 400, 1050}, 100, 58, 992},
		{"right", EdgeRight, edges{1800, 50, 2100, 1050}, 1800, 58, 992},
		{"top", EdgeTop, edges{100, 50, 2100, 458}, 100, 58, 2000},
		{"bottom", EdgeBottom, edges{100, 642, 2100, 1050}, 100, 642, 2000},
	} {
		t.Run(c.name, func(t *testing.T) {
			strip := stripAt(mon, c.edge, stripDepth(c.edge, gap, w, h))
			require.Equal(t, c.strip, strip)
			x, y := stripCorner(strip, c.edge, gap, w, h)
			require.Equal(t, [2]int32{c.x, c.y}, [2]int32{x, y})
			require.Equal(t, c.run, stripRun(strip, c.edge, gap))
		})
	}

	// Before the strip has followed a wider window, it already grows away
	// from the screen's edge.
	strip := edges{1800, 50, 2100, 1050}
	x, _ := stripCorner(strip, EdgeRight, 0, 450, h)
	require.Equal(t, int32(1650), x, "a window on the right keeps its right edge")
}

// A named screen is docked on while it is there, and the primary one while it
// is away.
func TestTheNamedScreenIsDockedOnAndThePrimaryWhileItIsAway(t *testing.T) {
	first := display{name: "first", rect: edges{-1080, 0, 0, 1920}}
	main := display{name: "main", primary: true, rect: edges{0, 0, 2560, 1440}}
	side := display{name: "side", rect: edges{2560, 0, 4000, 2560}}

	got, ok := chooseDisplay([]display{first, main, side}, "side")
	require.True(t, ok)
	require.Equal(t, side, got)
	got, _ = chooseDisplay([]display{first, main}, "side")
	require.Equal(t, main, got)
	got, _ = chooseDisplay([]display{first}, "side")
	require.Equal(t, first, got, "no primary among them is still somewhere")
	_, ok = chooseDisplay(nil, "side")
	require.False(t, ok)
}

// The room a docked window has takes in its own strip, which the work area
// leaves out.
func TestADockedWindowsStripIsRoomItHas(t *testing.T) {
	work := edges{0, 0, 1700, 1000}
	require.Equal(t, edges{0, 0, 2000, 1000}, joined(work, edges{1700, 0, 2000, 1000}))
}

// Where the system has no docking the window floats, and says so.
func TestDockingIsRefusedWhereItIsNotSupported(t *testing.T) {
	if CanDock() {
		t.Skip("this system docks")
	}
	w := NewWindow(test.NewApp(), Options{Title: "dock"})
	require.False(t, w.Dock(Docking{Edge: EdgeRight}))
	require.Nil(t, w.docking)
	require.Empty(t, w.ScreenName())
}
