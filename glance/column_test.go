package glance_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/fynedesygn/glance"
)

// Spec 089: drawers in a column above and below the cards.

// sideWindow is a drawer window whose drawers stand on a vertical side, on a
// desktop where the window can move itself, and the window's closed size.
func sideWindow(t *testing.T, side glance.Side) (*glance.Window, float32, float32) {
	t.Helper()
	w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
	p := w.Panel()
	p.SetSelfMoving(true)
	p.Drawer().SetSide(side)
	closed := w.Window().Canvas().Size()
	return w, closed.Width, closed.Height
}

// frameTop and frameBottom are where an object starts and ends down the window.
func frameTop(d *glance.Drawer) float32    { return d.Frame().Position().Y }
func frameBottom(d *glance.Drawer) float32 { return frameTop(d) + d.Frame().Size().Height }

// R1, R2. The vertical sides say so; SetAutoVertical chooses on that axis,
// and SetAuto goes back to choosing beside.
func TestTheVerticalSidesAndTheirAutoChoice(t *testing.T) {
	assert.True(t, glance.Below.Vertical())
	assert.True(t, glance.Above.Vertical())
	assert.False(t, glance.Right.Vertical())
	assert.False(t, glance.Left.Vertical())

	w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
	d := w.Panel().Drawer()
	assert.False(t, d.AutoVertical(), "a new panel chooses beside the cards")

	d.SetAutoVertical()
	assert.True(t, d.Auto())
	assert.True(t, d.AutoVertical())
	assert.Equal(t, glance.Below, d.Side())

	d.SetSide(glance.Above)
	assert.False(t, d.Auto())
	assert.False(t, d.AutoVertical())

	d.SetAuto()
	assert.False(t, d.AutoVertical())
	assert.Equal(t, glance.Right, d.Side())
}

// R4. Choosing above or below: below where a drawer fits, above where it
// fits only there, and the roomier side where it fits on neither. The room
// beside is not read.
func TestAColumnChoosesTheSideWithRoom(t *testing.T) {
	w, _, closed := sideWindow(t, glance.Below)
	d := w.Panel().Drawer()
	d.SetOpen(true)
	need := w.Window().Canvas().Size().Height - closed
	d.SetOpen(false)
	require.Positive(t, need)
	d.SetAutoVertical()

	for _, c := range []struct {
		name         string
		above, below float32
		want         glance.Side
	}{
		{"room both ways", 2 * need, 2 * need, glance.Below},
		{"room below only", 0, need, glance.Below},
		{"room above only", need, need - 1, glance.Above},
		{"neither, more above", need - 1, need / 2, glance.Above},
		{"neither, more below", need / 2, need - 1, glance.Below},
		{"neither, the same", 10, 10, glance.Below},
	} {
		got := d.ChooseIn(glance.Room{Left: 5000, Right: 5000, Above: c.above, Below: c.below})
		assert.Equal(t, c.want, got, c.name)
		assert.True(t, d.AutoVertical(), c.name)
	}

	// An open column keeps its side.
	d.ChooseIn(glance.Room{Above: 2 * need})
	d.SetOpen(true)
	assert.Equal(t, glance.Above, d.ChooseIn(glance.Room{Below: 5000}))
}

// R5. Where the window cannot move itself and nothing holds its bottom edge,
// a column above opens below: the other choice is cards that jump.
func TestAColumnThatCannotGrowUpwardsOpensBelow(t *testing.T) {
	w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
	p, d := w.Panel(), w.Panel().Drawer()
	p.SetSelfMoving(false)

	d.SetSide(glance.Above)
	d.SetOpen(true)
	assert.Equal(t, glance.Below, d.Side())
	assert.Zero(t, p.CardsOrigin().Y)
	d.SetOpen(false)

	d.SetBottomHeld(true)
	d.SetSide(glance.Above)
	d.SetOpen(true)
	assert.Equal(t, glance.Above, d.Side())
	assert.Positive(t, p.CardsOrigin().Y)
}

// R5. On a desktop where the window cannot move itself a program chooses,
// then has the compositor hold the edge for the side chosen, then opens:
// the choice is above, and whether it can be is settled at the opening.
func TestAboveIsChosenBeforeTheEdgeIsHeld(t *testing.T) {
	for _, held := range []bool{true, false} {
		w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
		p, d := w.Panel(), w.Panel().Drawer()
		p.SetSelfMoving(false)
		d.SetAutoVertical()

		assert.Equal(t, glance.Above, d.ChooseIn(glance.Room{Above: 5000}))
		d.SetBottomHeld(held)
		d.SetOpen(true)
		if held {
			assert.Equal(t, glance.Above, d.Side())
		} else {
			assert.Equal(t, glance.Below, d.Side(), "a column that cannot grow upwards opened above")
		}
	}
}

// R6, R7, R8, R10. A drawer below: the window grows down by the drawer and a
// gap, is as wide as the drawer, and the cards stand at the top at that
// width with the drawer under them.
func TestADrawerBelowTheCards(t *testing.T) {
	w, width, height := sideWindow(t, glance.Below)
	p, d := w.Panel(), w.Panel().Drawer()
	cards := p.CardsSize()

	d.SetOpen(true)
	open := w.Window().Canvas().Size()
	assert.Greater(t, open.Height, height+d.HeightInEms()*10, "the window did not grow down by a drawer")
	assert.Equal(t, open, p.Size())
	assert.InDelta(t, max(width, d.Frame().Size().Width), open.Width, 0.01)

	assert.Zero(t, p.CardsOrigin().X)
	assert.Zero(t, p.CardsOrigin().Y)
	assert.InDelta(t, open.Width, p.CardsWidth(), 0.01, "the cards are not as wide as the column")
	assert.InDelta(t, open.Width, d.Frame().Size().Width, 0.01, "the drawer is not as wide as the column")
	assert.Greater(t, frameTop(d), cards.Height, "the drawer is not under the cards")
	assert.InDelta(t, open.Height, frameBottom(d), 0.01, "the drawer does not end where the window does")
	assert.Equal(t, cards, p.CardsSize(), "the cards' own size took the column in")
}

// R6. Three below stand one under another, the first next to the cards,
// with the same gap between each pair as between the cards and the first.
func TestAColumnOfThree(t *testing.T) {
	for _, side := range []glance.Side{glance.Below, glance.Above} {
		w, _, _ := sideWindow(t, side)
		p := w.Panel()
		ds := []*glance.Drawer{p.Drawer(), p.AddDrawer(), p.AddDrawer()}
		for _, d := range ds {
			d.SetOpen(true)
		}
		size := w.Window().Canvas().Size()
		cardsTop := p.CardsOrigin().Y
		cardsBottom := cardsTop + p.CardsSize().Height

		if side == glance.Below {
			assert.Zero(t, cardsTop)
			gap := frameTop(ds[0]) - cardsBottom
			require.Positive(t, gap)
			assert.InDelta(t, gap, frameTop(ds[1])-frameBottom(ds[0]), 0.01)
			assert.InDelta(t, gap, frameTop(ds[2])-frameBottom(ds[1]), 0.01)
			assert.InDelta(t, size.Height, frameBottom(ds[2]), 0.01)
		} else {
			assert.InDelta(t, size.Height, cardsBottom, 0.01, "the cards are not at the bottom")
			gap := cardsTop - frameBottom(ds[0])
			require.Positive(t, gap)
			assert.InDelta(t, gap, frameTop(ds[0])-frameBottom(ds[1]), 0.01)
			assert.InDelta(t, gap, frameTop(ds[1])-frameBottom(ds[2]), 0.01)
			assert.InDelta(t, 0, frameTop(ds[2]), 0.01, "the outermost is not at the top")
		}
	}
}

// R7. The column is as wide as its widest drawer, and closing that one
// narrows the window to the next widest; closing every one puts back the
// window it had.
func TestTheColumnIsAsWideAsItsWidestDrawer(t *testing.T) {
	w, width, height := sideWindow(t, glance.Below)
	p := w.Panel()
	narrow, wide := p.Drawer(), p.AddDrawer()
	narrow.SetWidthInEms(glance.CardWidthInEms)
	wide.SetWidthInEms(60)

	narrow.SetOpen(true)
	// A drawer is never narrower than a card's least, which these cards are.
	one := w.Window().Canvas().Size().Width
	assert.GreaterOrEqual(t, one, width)
	assert.InDelta(t, one, narrow.Frame().Size().Width, 0.01)

	wide.SetOpen(true)
	two := w.Window().Canvas().Size().Width
	assert.InDelta(t, 60*wideText(wide), float64(two), 1)
	assert.Greater(t, two, one)
	assert.InDelta(t, two, narrow.Frame().Size().Width, 0.01, "the narrow drawer is not as wide as the column")
	assert.InDelta(t, two, p.CardsWidth(), 0.01, "the cards are not as wide as the column")

	wide.SetOpen(false)
	assert.InDelta(t, one, w.Window().Canvas().Size().Width, 0.01, "closing the widest did not narrow the window")
	p.CloseDrawers()
	assert.InDelta(t, width, w.Window().Canvas().Size().Width, 0.01)
	assert.InDelta(t, height, w.Window().Canvas().Size().Height, 0.01)
}

// wideText is the drawer's text size, from its own width in ems.
func wideText(d *glance.Drawer) float64 {
	return float64(d.Frame().Size().Width) / float64(d.WidthInEms())
}

// R9. Every change of shape in a column is one resize of the window.
func TestEachChangeOfAColumnIsOneResize(t *testing.T) {
	w, _, _ := sideWindow(t, glance.Above)
	p := w.Panel()
	first, second := p.Drawer(), p.AddDrawer()
	n := p.CountResizes()

	first.SetOpen(true)
	assert.Equal(t, 1, *n, "opening")
	second.SetOpen(true)
	assert.Equal(t, 2, *n, "opening another")
	second.SetHeightInEms(30)
	assert.Equal(t, 3, *n, "a new height")
	second.SetWidthInEms(50)
	assert.Equal(t, 4, *n, "a new width")
	p.CloseDrawers()
	assert.Equal(t, 5, *n, "closing them all")
}

// R8. A drawer in a column is its own height whatever it shows: sixty rows
// leave the window as it was, and the list is cut to Fit.
func TestAColumnDrawersContentDoesNotSetTheHeight(t *testing.T) {
	w, _, _ := sideWindow(t, glance.Below)
	d := w.Panel().Drawer()
	d.SetOpen(true)
	open := w.Window().Canvas().Size()

	var pieces []glance.Piece
	for range 60 {
		pieces = append(pieces, glance.NewRow("process", glance.NoRate()))
	}
	d.SetContent(pieces...)
	w.Panel().Resize()
	assert.Equal(t, open, w.Window().Canvas().Size())

	fit := d.Fit(pieces[0])
	assert.Positive(t, fit)
	assert.Less(t, fit, 60)
	assert.Less(t, d.Available().Height, d.Frame().Size().Height)
	assert.InDelta(t, d.Frame().Size().Width, d.Available().Width+d.Margins(), 0.01)
}

// R8. SetHeightInEms has a floor, and beside the cards it changes nothing
// the window shows.
func TestADrawersHeightInEms(t *testing.T) {
	w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
	d := w.Panel().Drawer()
	assert.Equal(t, float32(glance.DrawerHeightInEms), d.HeightInEms())
	d.SetHeightInEms(1)
	assert.Greater(t, d.HeightInEms(), float32(1))

	d.SetOpen(true)
	beside := w.Window().Canvas().Size()
	d.SetHeightInEms(40)
	assert.Equal(t, beside, w.Window().Canvas().Size(), "a height changed a drawer beside the cards")
}

// R11. FitsIn and RoomIn for a column read the room on its side.
func TestFitsAndRoomInAColumn(t *testing.T) {
	w, _, _ := sideWindow(t, glance.Below)
	p, d := w.Panel(), w.Panel().Drawer()
	assert.True(t, p.FitsIn(glance.Room{}), "with none open, the first always opens")

	d.SetOpen(true)
	text := float32(wideText(d))
	enough := (glance.DrawerHeightInEms + 2) * text
	assert.True(t, p.FitsIn(glance.Room{Below: enough}))
	assert.False(t, p.FitsIn(glance.Room{Below: 3 * text, Right: 5000, Left: 5000, Above: 5000}),
		"the room on the other sides was read")
	assert.InDelta(t, p.RoomIn(glance.Room{Below: enough}), p.RoomIn(glance.Room{Below: enough, Above: 9000}), 0.01)
}

// R12. Filling a column makes every drawer the same number of pixels taller
// until the window reaches the edge; a second press puts them back.
func TestFillingAColumn(t *testing.T) {
	for _, side := range []glance.Side{glance.Below, glance.Above} {
		w, _, _ := sideWindow(t, side)
		p := w.Panel()
		first, second := p.Drawer(), p.AddDrawer()
		first.SetOpen(true)
		second.SetOpen(true)
		before := w.Window().Canvas().Size()
		own := first.Frame().Size().Height

		require.True(t, p.FillIn(glance.Room{Left: 999, Right: 999, Above: 101, Below: 101}))
		after := w.Window().Canvas().Size()
		assert.InDelta(t, math.Ceil(float64(before.Height))+101, math.Ceil(float64(after.Height)), 0.01,
			"the window did not reach the edge")
		assert.InDelta(t, before.Width, after.Width, 0.01, "filling a column changed its width")
		assert.Equal(t, first.Frame().Size().Height, second.Frame().Size().Height)
		assert.Greater(t, first.Frame().Size().Height, own)
		if side == glance.Above {
			assert.InDelta(t, after.Height, p.CardsOrigin().Y+p.CardsSize().Height, 1,
				"the cards are not at the bottom of a filled column")
		}

		p.Unfill()
		assert.Equal(t, before, w.Window().Canvas().Size())
	}
}

// R14. Moving drawers that are open from the row to the column, and back, is
// one resize each way and keeps them open.
func TestChangingAxisWithDrawersOpen(t *testing.T) {
	w, _, _ := drawerWindow(t, glance.Options{Title: "column"})
	p, d := w.Panel(), w.Panel().Drawer()
	p.SetSelfMoving(true)
	d.SetSide(glance.Right)
	d.SetOpen(true)
	row := w.Window().Canvas().Size()
	n := p.CountResizes()

	d.SetSide(glance.Below)
	assert.Equal(t, 1, *n)
	assert.True(t, d.Open())
	col := w.Window().Canvas().Size()
	assert.Greater(t, col.Height, row.Height)
	assert.Less(t, col.Width, row.Width)

	d.SetSide(glance.Right)
	assert.Equal(t, 2, *n)
	assert.Equal(t, row, w.Window().Canvas().Size())
}
