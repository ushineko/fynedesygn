package glance

import (
	"math"

	"fyne.io/fyne/v2"
)

/*
A panel docked to an edge has a strip of the screen to itself, and its
drawers use the whole of it.

Down a side, the cards stand at the strip's start and the column of drawers
shares what is left (SetStrip): a drawer that shows a list grows, and one
that is read whole is as tall as its content, or an equal share when that is
less. Along the top or bottom the cards stand side by side in a number of
columns the program gives (SetColumns), with the drawers beyond them.

The shares are worked out in device pixels and drawn as a filled column's
are (Fill), and are worked out again whenever the cards or the column change,
so the column never runs past the strip.
*/

/*
SetStrip gives the panel the length of the strip it is docked in, from the
cards' start to the far end, in Fyne's units, and shares it among the drawers
of a column below or above the cards. Zero is no strip: every drawer is its
own height, as in a floating panel.

It has no effect on drawers beside the cards.
*/
func (p *Panel) SetStrip(length float32) {
	length = max(0, length)
	if p.strip == length {
		return
	}
	before := p.extent()
	p.endFill()
	p.strip = length
	p.reshape(before)
	p.placeFill()
}

// Strip is the length given to SetStrip, or 0.
func (p *Panel) Strip() float32 { return p.strip }

/*
SetShare says how the drawer shares a strip (SetStrip): one that grows takes
an equal part of what the others leave, and one that does not is its own
height (SetHeightInEms), or an equal part where that is less. A new drawer
grows. Where there is no strip only the height has an effect.

Like the height, it is for the program to set when the drawer is given a
subject or its content changes shape, and not on a reading.
*/
func (d *Drawer) SetShare(grows bool, ems float32) {
	ems = max(ems, leastHeightInEms)
	if d.fixed == !grows && d.hems == ems {
		return
	}
	p := d.panel
	if !d.open || !p.side.Vertical() {
		d.fixed, d.hems = !grows, ems
		return
	}
	before := p.extent()
	p.endFill()
	d.fixed, d.hems = !grows, ems
	p.reshape(before)
	p.placeFill()
}

// ContentHeightInEms is the height, in text sizes, at which a drawer in a
// column shows all of its content without scrolling.
func (d *Drawer) ContentHeightInEms() float32 {
	return (d.bodied.MinSize().Height + d.frameHeight()) / d.textSize()
}

// share fills the strip with the open drawers, under cards that tall. It
// changes nothing without a strip, a column and an open drawer.
func (p *Panel) share(cards float32) {
	n := len(p.row)
	if p.strip <= 0 || !p.side.Vertical() || n == 0 {
		return
	}
	own, fixed := make([]float32, n), make([]bool, n)
	for i, d := range p.row {
		own[i], fixed[i] = d.height(), d.fixed
	}
	f, ok := planShare(p.scale(), cards, p.gap(), p.strip, own, fixed)
	if !ok {
		p.endFill()
		return
	}
	p.fill, p.filled, p.fillCards = f, true, cards
}

/*
planShare works out a column in a strip. A fixed drawer that needs no more
than an equal part of the room has what it needs, and the rest is divided
again among the others, until every one left takes an equal part: the ones
that grow, and any fixed one that needs more than there is. With only fixed
drawers that fit, the column ends before the strip does.

The pixels a division leaves over go one each to the first drawers.
*/
func planShare(scale, cards, gap, strip float32, own []float32, fixed []bool) (filling, bool) {
	n := len(own)
	if n == 0 || scale <= 0 {
		return filling{}, false
	}
	f := filling{
		scale:  scale,
		cards:  int(math.Ceil(float64(cards*scale) - 1e-3)),
		gap:    int(math.Round(float64(gap * scale))),
		widths: make([]int, n),
	}
	room := int(math.Floor(float64(strip*scale)+1e-3)) - f.cards - n*f.gap
	if room < n {
		return filling{}, false
	}
	left := n
	for again := true; again; {
		again = false
		for i := range own {
			need := int(math.Ceil(float64(own[i]*scale) - 1e-3))
			if !fixed[i] || f.widths[i] > 0 || need > room/left {
				continue
			}
			f.widths[i] = max(1, need)
			room -= f.widths[i]
			left--
			again = left > 0
			if left == 0 {
				break
			}
		}
	}
	if left > 0 {
		each, over := room/left, room%left
		for i := range f.widths {
			if f.widths[i] > 0 {
				continue
			}
			f.widths[i] = each
			if over > 0 {
				f.widths[i]++
				over--
			}
		}
	}
	for _, w := range f.widths {
		if w < 1 {
			return filling{}, false
		}
		f.drawers += w
	}
	f.window = f.cards + n*f.gap + f.drawers
	return f, true
}

/*
SetColumns stands the cards of a Grid in n columns whatever the window's
width, and makes the window as wide as they need: a panel along the top or
bottom of a screen. Zero goes back to as many columns as the width fits.

Never more columns than there are cards, and none is left empty, so the
cards may stand in fewer.
*/
func (p *Panel) SetColumns(n int) {
	n = max(0, n)
	if p.columns == n {
		return
	}
	p.columns = n
	p.stack.Refresh()
	if p.win != nil {
		p.Resize()
	}
}

// ColumnsIn is how many columns of cards stand in a width and leave a drawer
// of the usual width room beside them: at least one.
func (p *Panel) ColumnsIn(width float32) int {
	gap := p.gap()
	room := width - p.textSize()*DrawerWidthInEms - gap
	return max(1, int((room+gap)/(p.layout.columnWidth(visible(p.stack.Objects))+gap)))
}

// columnWidth is the width of one of SetColumns's columns: the widest card's
// least, and no less than the grid's own or the panel's floor.
func (l *cardsLayout) columnWidth(shown []fyne.CanvasObject) float32 {
	w := max(l.minCard(), l.panel.minWidth)
	for _, o := range shown {
		w = max(w, o.MinSize().Width)
	}
	return w
}
