package glance

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/*
Fyne destroys the renderer of a widget that has not been drawn for a minute,
a hidden one among them, and makes a new one when the widget is next shown.
It does not lay the widget out again at the size it already has, so a new
renderer learns its size only from the widget, never from Layout (#272).
Each test makes the renderer Fyne would make, for a widget already at its
size, and refreshes it as showing the widget does.
*/

// A plot shown again after its renderer was dropped draws its traces.
func TestAPlotsNewRendererDrawsAtThePlotsSize(t *testing.T) {
	test.NewTempApp(t)
	s := NewSparkline(60)
	s.AddSeries("read", color.White, 1)
	s.SetSamples(map[string][]float64{"read": {1, 2, 3, 4, 5}})
	s.Resize(fyne.NewSize(385, 52))

	r := s.CreateRenderer()
	r.Refresh()

	require.Len(t, r.Objects(), 4, "a segment between each two of five samples")
	last := r.Objects()[3].(*canvas.Line)
	assert.InDelta(t, 385, last.Position2.X, 0.01, "the newest sample at the right edge")
}

// A meter's bar shown again after its renderer was dropped is as wide as its
// bar, and its value that fraction of it.
func TestABarsNewRendererDrawsAtTheBarsSize(t *testing.T) {
	test.NewTempApp(t)
	b := newBar()
	b.set(0.5, theme.ColorNamePrimary)
	b.Resize(fyne.NewSize(200, BarHeight))

	r := b.CreateRenderer()
	r.Refresh()

	objs := r.Objects()
	assert.InDelta(t, 200, objs[0].Size().Width, 0.01, "the track")
	assert.InDelta(t, 100, objs[1].Size().Width, 0.01, "the value")
}

// A heat strip's cells shown again after their renderer was dropped share
// the cells' width.
func TestHeatCellsNewRendererDrawsAtTheirSize(t *testing.T) {
	test.NewTempApp(t)
	c := newHeatCells()
	c.values = []float64{0.1, 0.5, 0.9}
	c.Resize(fyne.NewSize(300, HeatCellHeight))

	r := c.CreateRenderer()
	r.Refresh()

	objs := r.Objects()
	require.Len(t, objs, 3)
	assert.Positive(t, objs[0].Size().Width)
	assert.Greater(t, objs[2].Position().X, objs[1].Position().X)
}
