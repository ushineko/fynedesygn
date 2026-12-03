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

// Beside the cards a strip changes nothing.
func TestAStripIsForAColumn(t *testing.T) {
	w, _ := stripWindow(t, 1500)
	p := w.Panel()
	p.Drawer().SetSide(glance.Right)
	before := w.Window().Canvas().Size().Height
	p.Drawer().SetOpen(true)
	assert.InDelta(t, before, w.Window().Canvas().Size().Height, 1)
}

// A panel along the top or bottom stands its cards in the columns it is
// given, and its window is as wide as they need.
func TestColumnsThatAreAskedForSetTheWidth(t *testing.T) {
	w, width, _ := sideWindow(t, glance.Right)
	p := w.Panel()
	p.SetArrangement(glance.Grid)
	cards := p.Drawn()
	require.Greater(t, cards, 1, "the window needs several cards")

	p.SetColumns(cards)
	wide := w.Window().Canvas().Size().Width
	assert.Greater(t, wide, width*float32(cards)*0.9)
	assert.Equal(t, cards, columnsOf(p))

	assert.Equal(t, 1, p.ColumnsIn(0), "never none")
	assert.Greater(t, p.ColumnsIn(4*wide), p.ColumnsIn(wide))
}
