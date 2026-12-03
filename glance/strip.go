package glance

import "math"

/*
A panel docked to an edge has a strip of the screen to itself, and its
drawers use the whole of it.

The cards stand at the strip's start and the drawers share what is left
(SetStrip). In a column, down a side, a drawer that shows a list grows, and
one that is read whole is as tall as its content, or an equal share when that
is less. In a row, along the top or bottom, every drawer is made wider by the
same, as Fill makes it.

The shares are worked out in device pixels and drawn as filled drawers are
(Fill), and are worked out again whenever the cards or the drawers change, so
they never run past the strip.
*/

/*
SetStrip gives the panel the length of the strip it is docked in, from the
cards' start to the far end, in Fyne's units, and shares it among the open
drawers: its height for a column, its width for a row. Zero is no strip:
every drawer is its own size, as in a floating panel.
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

// along is the cards' length along a strip: their height for a column, their
// width for a row.
func (p *Panel) along() float32 {
	if p.side.Vertical() {
		return p.cardsSize().Height
	}
	return p.CardsSize().Width
}

// share fills the strip with the open drawers, beside cards that long along
// it. It changes nothing without a strip and an open drawer.
func (p *Panel) share(cards float32) {
	n := len(p.row)
	if p.strip <= 0 || n == 0 {
		return
	}
	if !p.side.Vertical() {
		own := make([]float32, n)
		for i, d := range p.row {
			own[i] = d.width()
		}
		extra := p.ownExtra()
		room := p.strip - cards - extra
		f, ok := planFill(p.scale(), cards, extra, p.gap(), room, own)
		if !ok {
			p.endFill()
			return
		}
		p.fill, p.filled, p.fillCards = f, true, cards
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
