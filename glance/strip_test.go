package glance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/fynedesygn/glance"
)

// stripWindow is a window whose column goes down a strip that long.
func stripWindow(t *testing.T, length float32) (*glance.Window, float32) {
	t.Helper()
	w, _, closed := sideWindow(t, glance.Below)
	w.Panel().SetStrip(length)
	return w, closed
}

func drawerHeight(d *glance.Drawer) float32 { return d.Frame().Size().Height }

// The drawers that grow fill the strip to its end in equal parts, and share
// it again as one opens and closes. With none open the window is the cards.
func TestTheColumnFillsItsStrip(t *testing.T) {
	w, closed := stripWindow(t, 1500)
	p := w.Panel()
	height := func() float32 { return w.Window().Canvas().Size().Height }
	assert.InDelta(t, closed, height(), 1, "a strip alone resizes nothing")

	first, second := p.Drawer(), p.AddDrawer()
	first.SetOpen(true)
	assert.InDelta(t, 1500, height(), 1)
	alone := drawerHeight(first)

	second.SetOpen(true)
	assert.InDelta(t, 1500, height(), 1)
	assert.InDelta(t, drawerHeight(first), drawerHeight(second), 1)
	assert.Less(t, drawerHeight(first), alone)
	assert.InDelta(t, 1500, frameBottom(second), 1)

	second.SetOpen(false)
	assert.InDelta(t, alone, drawerHeight(first), 1)
	first.SetOpen(false)
	assert.InDelta(t, closed, height(), 1)
}

// A drawer that is read whole takes what it needs and the list the rest; one
// that needs more than its part is held to it; alone, it ends where it ends.
func TestAFixedDrawerTakesWhatItNeeds(t *testing.T) {
	w, closed := stripWindow(t, 1500)
	p := w.Panel()
	list, whole := p.Drawer(), p.AddDrawer()
	list.SetOpen(true)
	whole.SetOpen(true)

	whole.SetShare(false, 10)
	assert.Less(t, drawerHeight(whole), drawerHeight(list))
	assert.InDelta(t, 1500, frameBottom(whole), 1)

	whole.SetShare(false, 1000)
	assert.InDelta(t, drawerHeight(list), drawerHeight(whole), 1, "more than its part")
	assert.InDelta(t, 1500, frameBottom(whole), 1)

	whole.SetShare(false, 10)
	list.SetOpen(false)
	got := w.Window().Canvas().Size().Height
	assert.Greater(t, got, closed)
	assert.Less(t, got, float32(1500), "nothing to show in the rest of the strip")
}

// Another drawer fits while each would still be a drawer's usual height.
func TestAnotherDrawerFitsWhileTheStripHasAPartForIt(t *testing.T) {
	w, closed := stripWindow(t, 0)
	p := w.Panel()
	d := p.Drawer()
	d.SetOpen(true)
	usual := w.Window().Canvas().Size().Height - closed
	require.Positive(t, usual)

	p.SetStrip(closed + 2*usual + 2)
	assert.True(t, p.FitsIn(glance.Room{}), "the column reaches the end, and shares")
	p.SetStrip(closed + 2*usual - 2)
	assert.False(t, p.FitsIn(glance.Room{Below: 5000}))
}

// A row fills the strip's width and leaves the panel's height alone; another
// drawer fits while it would still have its usual width.
func TestARowFillsItsStrip(t *testing.T) {
	w, _, _ := sideWindow(t, glance.Right)
	p := w.Panel()
	closed := w.Window().Canvas().Size()
	first, second := p.Drawer(), p.AddDrawer()
	usual := first.Reach()
	length := closed.Width + 2*usual + 100
	p.SetStrip(length)
	size := func() (float32, float32) {
		s := w.Window().Canvas().Size()
		return s.Width, s.Height
	}

	first.SetOpen(true)
	width, height := size()
	assert.InDelta(t, length, width, 1)
	assert.InDelta(t, closed.Height, height, 1)
	assert.InDelta(t, closed.Width, p.CardsSize().Width, 1, "the cards took some of it")
	assert.True(t, p.FitsIn(glance.Room{}), "the row reaches the end, and shares")

	second.SetOpen(true)
	width, _ = size()
	assert.InDelta(t, length, width, 1)
	assert.InDelta(t, first.Frame().Size().Width, second.Frame().Size().Width, 1)
	assert.False(t, p.FitsIn(glance.Room{Right: 5000}))

	// A reading resizes the panel and changes nothing.
	p.Resize()
	width, _ = size()
	assert.InDelta(t, length, width, 1)

	p.CloseDrawers()
	width, _ = size()
	assert.InDelta(t, closed.Width, width, 1)
}
