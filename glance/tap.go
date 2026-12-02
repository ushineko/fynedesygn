package glance

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

/*
Tap is what a primary click on a panel landed on: the card, and the row or the
meter under the pointer when there was one.

A glance window is read and not operated, and almost nothing in one is a
control. A click is the exception a drawer needs: it says which reading the
person wants more of. The library reports it and decides nothing; whether a
click opens a drawer, changes what it shows or closes it is the program's.
*/
type Tap struct {
	// Card is the card clicked. Never nil.
	Card *Card
	// Row is the row under the pointer, or nil: a click on the card's
	// heading, its plot or its margin.
	Row *Row
	// Meter is the meter under the pointer, or nil.
	Meter *Meter
	// Shift is whether Shift was held at the click (spec 079 R10). It is
	// how a person asks for a drawer beside the ones open rather than in
	// their place; what it means is the program's.
	Shift bool
}

// shiftHeld reports whether Shift is down, from the keyboard state the
// driver keeps. A driver that keeps none, a test's, says no.
func shiftHeld() bool {
	d, ok := fyne.CurrentApp().Driver().(desktop.Driver)
	return ok && d.CurrentKeyModifiers()&fyne.KeyModifierShift != 0
}

// tapped finds what a primary tap at a canvas position landed on and tells
// the program.
func (p *Panel) tapped(at fyne.Position) {
	// The tucked square and the tuck glyph come before anything under them
	// (spec 081).
	if p.tuckTapped(at) {
		return
	}
	// A click that arrives where the last one did, after the compositor
	// moved the window under a pointer that has not moved, is read at the old
	// place (quirk 48). The window's content has moved under it by stale.
	// This is the fallback: where Fyne's own idea of the pointer can be put
	// right (repoint), stale stays at nothing.
	if at != p.staleAt {
		p.stale = fyne.Delta{}
	}
	p.staleAt = at
	at = at.Add(p.stale)

	shift := p.shifted()

	// A click in a drawer is that drawer's: its buttons, its switch, its
	// rows, or nothing.
	for _, d := range p.row {
		if d.tapped(at, shift) {
			return
		}
	}
	if p.OnTapped == nil {
		return
	}
	drv := fyne.CurrentApp().Driver()
	inside := func(o fyne.CanvasObject) bool {
		if !o.Visible() {
			return false
		}
		pos, size := drv.AbsolutePositionForObject(o), o.Size()
		return at.X >= pos.X && at.X < pos.X+size.Width && at.Y >= pos.Y && at.Y < pos.Y+size.Height
	}
	for _, c := range p.cards {
		if !inside(c.Object()) {
			continue
		}
		tap := Tap{Card: c, Shift: shift}
		for _, r := range c.rows {
			if r.Shown() && inside(r.Object()) {
				tap.Row = r
				break
			}
		}
		for _, s := range c.scrollers {
			if tap.Row != nil {
				break
			}
			tap.Row = s.rowAt(at)
		}
		for _, m := range c.meters {
			if tap.Row == nil && inside(m.Object()) {
				tap.Meter = m
				break
			}
		}
		p.OnTapped(tap)
		return
	}
}
