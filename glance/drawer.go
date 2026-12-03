package glance

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

// Side is the side of the card stack a drawer opens on.
type Side int

const (
	// Right opens the drawer to the right of the cards. The window's origin
	// stays where it is and the window grows.
	Right Side = iota
	// Left opens it to the left: the window grows leftwards, so its right
	// edge stays where it is and the cards do not move on the screen.
	Left
	// Below opens the drawers under the cards, in a column (spec 089). The
	// window's top edge stays where it is and the window grows downwards.
	Below
	// Above opens them over the cards: the window grows upwards, so its
	// bottom edge stays where it is and the cards do not move on the screen.
	Above
)

// Vertical reports whether the side is above or below the cards: the
// drawers stand in a column and not in a row.
func (s Side) Vertical() bool { return s == Below || s == Above }

/*
Room is the room between a window and each edge of its screen's work area,
in Fyne's units (spec 089): what a drawer chooses its side by and what Fill
fills. On Windows the window reads it itself (RoomHere); elsewhere a program
asks the compositor, on Plasma with kwin.ReportRoomAroundScript.
*/
type Room struct {
	Left, Right, Above, Below float32
}

// DrawerWidthInEms is the drawer's width in text sizes: a name, a figure and
// something between them, a little wider than a card's least
// (CardWidthInEms).
const DrawerWidthInEms = 32

// DrawerHeightInEms is a drawer's height in text sizes in a column above or
// below the cards (spec 089): about a dozen lines of a list under a heading.
// Beside the cards a drawer is the cards' height instead.
const DrawerHeightInEms = 20

// leastHeightInEms is the lowest a drawer in a column may be made: a heading
// and a few lines.
const leastHeightInEms = 6

/*
Drawer is a surface beside the card stack, in the same window and as tall as
the stack, for what a card has no room to say (spec 068): the processes
behind a rate, a quota in full.

**It is part of the window, not a second one.** A second window would have to
be placed beside the first and kept there through a drag, which on Wayland
only the compositor can do. One window moves as one, and the drawer lines up
with the cards because it is laid out with them.

**It never sets the window's height.** It is given the cards' and draws what
fits: ask Fit how many lines that is. A list is cut to the height; a
breakdown that has to be read whole may scroll inside it (SetScrolling).

**Opening and closing is a change of shape**, like a card appearing: the
window is resized once, in the same call. The cards do not move on the
screen, on either side.

A panel has one, closed until asked; see Panel.Drawer. Panel.AddDrawer makes
more, which open in a row beyond it (spec 079). What a click means is the
program's: Panel.OnTapped says what was clicked and the program decides what
each drawer shows.
*/
type Drawer struct {
	themed

	panel *Panel
	open  bool
	// ems is the drawer's own width in text sizes (SetWidthInEms), and
	// hems its height in a column (SetHeightInEms).
	ems, hems float32
	// fixed is whether it keeps its height in a strip (SetShare).
	fixed bool

	// yield gives the keyboard back where the window cannot. See SetYield.
	yield func()

	title   *canvas.Text
	body    *fyne.Container
	pieces  []Piece
	filter  *Filter
	sw      *Switch
	onRow   func(*Row)
	taprows []*Row
	onCell  func(*HeatStrip, int)
	strips  []*HeatStrip

	// button is the drawer's own control, at the right of its heading, and
	// hovered is the row a pointer is over while highlighting is on.
	buttons []*drawerButton
	lead    *drawerButton

	// fill is the panel's Fill button, right-most in the heading while this
	// is the outermost drawer of a full row (Panel.SetFillable).
	fill      *drawerButton
	hovered   *Row
	highlight bool

	// scroll holds the content when the drawer scrolls (SetScrolling), and
	// holder is where the content stands, in the scroller or by itself.
	// titled and bodied keep the heading and the content off the right edge.
	scroll *container.Scroll
	holder *fyne.Container
	titled *fyne.Container
	bodied *fyne.Container

	face  *canvas.Rectangle
	inner *fyne.Container
	frame *fyne.Container
}

func newDrawer(p *Panel) *Drawer {
	d := &Drawer{panel: p, ems: DrawerWidthInEms, hems: DrawerHeightInEms, title: canvas.NewText("", nil)}
	d.title.TextStyle = fyne.TextStyle{Bold: true}
	d.title.Color = d.colour(theme.ColorNamePlaceHolder)
	d.title.TextSize = d.textSize()
	d.body = container.NewVBox()

	// A card's surface: the same fill, border, radius and margins, so the
	// drawer reads as one more card and not as another kind of thing.
	d.face = canvas.NewRectangle(d.colour(theme.ColorNameButton))
	d.face.StrokeColor = d.colour(theme.ColorNameSeparator)
	d.face.StrokeWidth = 1
	d.face.CornerRadius = CardRadius
	// The right margin is the heading's and the content's own, not the
	// drawer's, so that a scroller reaches the drawer's edge and draws its
	// bar in the margin and not over a figure.
	d.titled = container.New(d.rightPad(), d.title)
	d.bodied = container.New(d.rightPad(), d.body)
	d.holder = container.NewStack(d.bodied)
	d.inner = container.New(d.padding(), container.NewBorder(d.titled, nil, nil, nil, d.holder))
	d.frame = container.NewStack(d.face, d.inner)
	d.frame.Hide()
	return d
}

func (d *Drawer) padding() fyne.Layout {
	return layout.NewCustomPaddedLayout(d.padTop(), d.padBottom(), d.padH(), 0)
}

func (d *Drawer) rightPad() fyne.Layout {
	return layout.NewCustomPaddedLayout(0, 0, 0, d.padH())
}

/*
SetScrolling makes the content under the heading scroll when it is taller than
the room (spec 069), for a breakdown that has to be read whole: several
accounts' quotas. Content that fits is drawn exactly as without it.

**The drawer is still the cards' height and still never sets the window's.**
A list sorted by a reading should not scroll: it reorders under the eye. Cut
it to the height (Fit) and give it a Filter. A list in an order that does not
follow its readings may (spec 086).

The wheel scrolls it while the pointer is over the drawer, and with the drawer
open and no filter being typed so do Up, Down, Page Up, Page Down, Home and
End. The bar is drawn in the content's right margin, takes no width, and is
not dragged: a press on a panel is the catcher's.

SetContent and closing the drawer go back to the top. Setting a piece in
place keeps the offset.
*/
func (d *Drawer) SetScrolling(on bool) {
	if on == (d.scroll != nil) {
		return
	}
	if on {
		d.scroll = container.NewVScroll(d.bodied)
		d.holder.Objects = []fyne.CanvasObject{d.scroll}
	} else {
		d.scroll = nil
		d.holder.Objects = []fyne.CanvasObject{d.bodied}
	}
	d.holder.Refresh()
}

// Scrolling reports whether the content scrolls when it is taller than the
// room.
func (d *Drawer) Scrolling() bool { return d.scroll != nil }

// Offset is how far the content is scrolled from its top.
func (d *Drawer) Offset() float32 {
	if d.scroll == nil {
		return 0
	}
	return d.scroll.Offset.Y
}

// scrollTo puts the content's top that far above the room's, within what
// there is to scroll.
func (d *Drawer) scrollTo(y float32) {
	if d.scroll == nil {
		return
	}
	most := d.bodied.MinSize().Height - d.scroll.Size().Height
	d.scroll.ScrollToOffset(fyne.NewPos(0, max(0, min(y, most))))
}

/*
SetOffset puts the content back to where it was scrolled to.

A drawer whose content is rebuilt -- a breakdown that gained a row, a list
whose shape changed -- starts again at the top, which for a live list is a
list that cannot be scrolled at all: every reading takes the reader back.
The caller reads Offset before it rebuilds and gives it back afterwards.

The offset is clamped to what there is to scroll, so a rebuild that made the
content shorter settles at its end rather than past it.
*/
func (d *Drawer) SetOffset(y float32) { d.scrollTo(y) }

// scrollKey scrolls for a key, and reports whether the key was one that
// scrolls.
func (d *Drawer) scrollKey(e *fyne.KeyEvent) bool {
	if d.scroll == nil || e == nil {
		return false
	}
	line, page := 2*d.textSize(), d.scroll.Size().Height
	switch e.Name {
	case fyne.KeyUp:
		d.scrollTo(d.Offset() - line)
	case fyne.KeyDown:
		d.scrollTo(d.Offset() + line)
	case fyne.KeyPageUp:
		d.scrollTo(d.Offset() - page)
	case fyne.KeyPageDown:
		d.scrollTo(d.Offset() + page)
	case fyne.KeyHome:
		d.scrollTo(0)
	case fyne.KeyEnd:
		d.scrollTo(d.bodied.MinSize().Height)
	default:
		return false
	}
	return true
}

// width is the drawer's own width.
func (d *Drawer) width() float32 { return d.textSize() * d.ems }

/*
SetWidthInEms sets the drawer's own width in text sizes (spec 082). A new
drawer is DrawerWidthInEms; less than CardWidthInEms is taken as that.

**The width is the program's, decided when the drawer is drawn**: when it
opens, or when the person gives it a new subject. Nothing the drawer is given
changes it, and a reading must not: a drawer resized by what it shows is the
reflow the glance rule forbids.

Set on a closed drawer, it is the width the drawer opens at. Set on an open
one, it is a change of shape: the window is resized once, here, and a filled
row goes back to its own widths.
*/
func (d *Drawer) SetWidthInEms(ems float32) {
	ems = max(ems, CardWidthInEms)
	if d.ems == ems {
		return
	}
	if !d.open {
		d.ems = ems
		return
	}
	p := d.panel
	before := p.extent()
	p.endFill()
	d.ems = ems
	p.reshape(before)
	p.placeFill()
}

// WidthInEms is the drawer's own width in text sizes.
func (d *Drawer) WidthInEms() float32 { return d.ems }

// height is the drawer's own height in a column, in Fyne's units.
func (d *Drawer) height() float32 { return d.textSize() * d.hems }

/*
SetHeightInEms sets the drawer's height in text sizes in a column above or
below the cards (spec 089). A new drawer is DrawerHeightInEms; less than a
heading and a few lines is taken as that least.

It follows SetWidthInEms's rule: the height is the program's, set when the
drawer opens or is given a new subject and never by a reading. Set on an open
drawer in a column it is one change of shape. Beside the cards it has no
effect: a drawer there is the cards' height.
*/
func (d *Drawer) SetHeightInEms(ems float32) {
	ems = max(ems, leastHeightInEms)
	if d.hems == ems {
		return
	}
	p := d.panel
	if !d.open || !p.side.Vertical() {
		d.hems = ems
		return
	}
	before := p.extent()
	p.endFill()
	d.hems = ems
	p.reshape(before)
	p.placeFill()
}

// HeightInEms is the drawer's own height in a column, in text sizes.
func (d *Drawer) HeightInEms() float32 { return d.hems }

// needDown is what the drawer adds to the window's height in a column: its
// height and the gap between it and what is before it.
func (d *Drawer) needDown() float32 { return d.height() + d.panel.gap() }

// shownDown is the drawer's height as drawn in a column: its own, or its
// pixels in a filled column.
func (d *Drawer) shownDown() float32 {
	if p := d.panel; p.filled && d.open {
		if i := p.place(d); i >= 0 && i < len(p.fill.widths) {
			return p.fill.unit(p.fill.widths[i])
		}
	}
	return d.height()
}

// need is what the drawer adds to the window when it is open: its width and
// the gap between it and the cards. extra is what it adds now.
func (d *Drawer) need() float32 { return d.width() + d.panel.gap() }

// Reach is how much wider the window is with the drawer out than without:
// the drawer's width and the gap between it and the cards. It is the same
// whether the drawer is open or not, and changes with the text size and
// SetWidthInEms.
func (d *Drawer) Reach() float32 { return d.need() }

// shown is the drawer's width as drawn: its own, or its pixels in a filled
// row (spec 080, 082).
func (d *Drawer) shown() float32 {
	if p := d.panel; p.filled && d.open {
		if i := p.place(d); i >= 0 && i < len(p.fill.widths) {
			return p.fill.unit(p.fill.widths[i])
		}
	}
	return d.width()
}

func (d *Drawer) extra() float32 {
	if !d.open {
		return 0
	}
	return d.need()
}

// SetTitle names what the drawer is showing, in a card's heading.
func (d *Drawer) SetTitle(s string) {
	if d.title.Text == s {
		return
	}
	d.title.Text = s
	d.title.Refresh()
	d.refit(d.title)
}

// Title is the drawer's heading.
func (d *Drawer) Title() string { return d.title.Text }

// SetContent replaces what the drawer draws under its heading: rows, meters,
// a Filter, in the order given. Each takes the panel's theme and keeps it in
// step, as a card's pieces do.
//
// Replace the content when its shape changes, a list for a set of meters,
// and not when a number does: set the rows in place for that.
func (d *Drawer) SetContent(pieces ...Piece) {
	d.pieces = pieces
	objects := make([]fyne.CanvasObject, len(pieces))
	for i, p := range pieces {
		p.SetTheme(d.th)
		objects[i] = p.Object()
	}
	d.body.Objects = objects
	d.body.Refresh()
	if d.scroll != nil {
		// The scroller measured the content it had. Without this it goes on
		// believing that height, and content set while the drawer is open
		// has nowhere to scroll to.
		d.scroll.Refresh()
	}
	d.scrollTo(0)
}

// Available is the room under the heading, inside the drawer's margins: at
// the height the cards have now beside them, and in a column at the drawer's
// own height and the column's width, this drawer's own included.
func (d *Drawer) Available() fyne.Size {
	p := d.panel
	width, height := d.shown(), p.cardsSize().Height
	if p.side.Vertical() {
		width = max(p.CardsSize().Width, p.columnWidth(), d.width())
		height = d.shownDown()
	}
	return fyne.NewSize(width-2*d.padH(), max(0, height-d.frameHeight()))
}

// frameHeight is what the drawer's height has that its content's does not:
// its margins, its heading and the space under it. The heading's height, not
// its title's: a button in the heading is taller than the title, and the
// content is laid out under it.
func (d *Drawer) frameHeight() float32 {
	return d.padTop() + d.padBottom() + d.titled.MinSize().Height + d.size(theme.SizeNamePadding)
}

// Margins is how much wider the drawer is than its Available: its margins on
// both sides, in the panel's face. A program that works out the width a list
// wants (SetWidthInEms) adds them to the list's own; in a column a drawer is
// drawn wider than its own width, so the two cannot be told apart from it.
func (d *Drawer) Margins() float32 { return 2 * d.padH() }

/*
Fit is how many lines like line fit in the drawer under the pieces named,
which are the ones always shown above the list: a Filter, a note.

It is what a list asks before it draws, because the drawer is the cards'
height and not its own: a list longer than this would run off the bottom of
the window. Ask again when the cards change height, which is when a card
appears or goes.
*/
func (d *Drawer) Fit(line Piece, above ...Piece) int {
	gap := d.size(theme.SizeNamePadding)
	room := d.Available().Height
	for _, p := range above {
		// A piece that is not drawn takes no room: a switch with nothing to
		// choose.
		if !p.Object().Visible() {
			continue
		}
		room -= p.Object().MinSize().Height + gap
	}
	each := line.Object().MinSize().Height + gap
	if each <= 0 || room <= 0 {
		return 0
	}
	// The last line has no gap under it.
	return int((room + gap) / each)
}

// Open reports whether the drawer is out.
func (d *Drawer) Open() bool { return d.open }

// Side is the side the drawers are on, or were last on. The side is the
// panel's and not a drawer's: every drawer answers the same (spec 079 R5).
func (d *Drawer) Side() Side { return d.panel.side }

// Auto reports whether the side is chosen by the room on the screen.
func (d *Drawer) Auto() bool { return !d.panel.sideFixed }

// SetAuto goes back to choosing the side beside the cards by the room on the
// screen, each time a drawer opens with none open. It is what a new panel
// does.
func (d *Drawer) SetAuto() { d.setAuto(false) }

// SetAutoVertical chooses the side above or below the cards by the room on
// the screen instead, each time a drawer opens with none open (spec 089).
func (d *Drawer) SetAutoVertical() { d.setAuto(true) }

// AutoVertical reports whether the side is chosen by the room above and
// below the cards.
func (d *Drawer) AutoVertical() bool { return d.Auto() && d.panel.vertical }

// setAuto chooses by the room on one axis. Drawers open on the other axis
// move to this one's first side.
func (d *Drawer) setAuto(vertical bool) {
	p := d.panel
	p.sideFixed, p.vertical = false, vertical
	if p.side.Vertical() == vertical {
		return
	}
	if vertical {
		p.setSide(Below)
	} else {
		p.setSide(Right)
	}
}

// SetSide puts the drawers on a side of the cards and keeps them there.
func (d *Drawer) SetSide(s Side) {
	d.panel.sideFixed = true
	d.panel.vertical = s.Vertical()
	d.panel.setSide(s)
}

func (p *Panel) setSide(s Side) {
	if p.side == s {
		return
	}
	if len(p.row) == 0 {
		p.side = s
		return
	}
	// As far as the window's place is concerned the drawers are closed on
	// one side and opened on the other: what drawers on the left or above
	// added there comes off, then goes on where the drawers now are.
	before := p.extent()
	if s.Vertical() != p.side.Vertical() {
		// A row becomes a column or the other way (spec 089 R14): a fill
		// was for the other axis, and the window changes shape once.
		p.endFill()
		p.shift(before, extent{})
		p.side = p.possible(s)
		p.reshape(extent{})
		p.placeFill()
		return
	}
	p.shift(before, extent{})
	p.side = p.possible(s)
	p.shift(extent{}, before)
	p.body.Refresh()
}

// possible is the side asked for, or the one on its axis the window can grow
// towards: drawers that cannot grow leftwards or upwards open on the right or
// below.
func (p *Panel) possible(s Side) Side {
	switch {
	case s == Left && !p.growsLeft():
		return Right
	case s == Above && !p.growsUp():
		return Below
	}
	return s
}

/*
Choose picks the side for a drawer that chooses by room, from the room
between the window and each edge of its screen's work area, and returns the
side the drawer will open on. A drawer with a named side keeps it.

The right if the drawer fits there, the left if it fits only there, and the
side with more room if it fits on neither.

On Windows the drawer reads the room itself at each opening and a program has
no need of this. Elsewhere a program cannot read its window's place (quirk
33) and asks the compositor: on Plasma kwin.ReportRoomScript answers in a
millisecond or two. Call it with the answer, then SetOpen. A drawer nobody
told opens on the right.
*/
func (d *Drawer) Choose(left, right float32) Side {
	return d.ChooseIn(Room{Left: left, Right: right})
}

/*
ChooseIn is Choose given the room on all four sides (spec 089). A drawer
that chooses above or below (SetAutoVertical) opens below if it fits there,
above if it fits only there, and on the side with more room if it fits on
neither; one that chooses beside reads only the room left and right.

Whether the window can grow that way is settled when the drawer opens, not
here: a program on Plasma chooses first, then loads the script that holds the
edge for the side chosen (SetEdgeHeld, SetBottomHeld), then opens.
*/
func (d *Drawer) ChooseIn(r Room) Side {
	p := d.panel
	if p.sideFixed || len(p.row) > 0 {
		// A row that is out keeps its side: the next drawer goes beyond the
		// last one, not across the cards from it.
		return p.side
	}
	p.setSide(d.roomiestIn(r))
	return p.side
}

// roomiestIn is the side by the room, on the axis the panel chooses on.
func (d *Drawer) roomiestIn(r Room) Side {
	if !d.panel.vertical {
		return d.roomiest(r.Left, r.Right)
	}
	need := d.needDown()
	switch {
	case r.Below >= need:
		return Below
	case r.Above >= need, r.Above > r.Below:
		return Above
	default:
		return Below
	}
}

func (d *Drawer) roomiest(left, right float32) Side {
	need := d.need()
	switch {
	case right >= need:
		return Right
	case left >= need, left > right:
		return Left
	default:
		return Right
	}
}

/*
SetEdgeHeld says the compositor keeps the window's right edge where it is
when the window is made wider or narrower.

A left drawer needs it: the window has to grow leftwards for the cards to
stay where they are. On Windows the window moves itself and this is not
needed. On Wayland only the compositor moves a window; on Plasma
kwin.HoldRightEdgeScript, loaded while the drawer is on the left, is what
holds the edge, and the program says so here.

**A drawer that cannot grow leftwards opens on the right**, whatever side was
asked for. The other choice is cards that jump sideways by the drawer's width
under the pointer that clicked them.

In a column (spec 089) the same call says the window keeps its right edge as
the column widens past the cards, so it widens leftwards: what a panel nearer
the screen's right edge needs. On Plasma kwin.HoldTopCornerScript or
kwin.HoldCornerScript with the right corner holds it.
*/
func (d *Drawer) SetEdgeHeld(held bool) { d.panel.edgeHeld = held }

/*
SetBottomHeld says the compositor keeps the window's bottom edge where it is
when the window is made taller or shorter, which a column above the cards
needs for the cards to stay where they are (spec 089). On Plasma
kwin.HoldCornerScript holds a bottom corner; on Windows the window moves
itself and this is not needed.

**A column that cannot grow upwards opens below**, as a row that cannot grow
leftwards opens on the right.
*/
func (d *Drawer) SetBottomHeld(held bool) { d.panel.bottomHeld = held }

// growsLeft reports whether a left drawer can be opened without the cards
// moving.
func (p *Panel) growsLeft() bool { return p.selfMoving || p.edgeHeld }

// growsUp reports whether a column above can be opened without the cards
// moving.
func (p *Panel) growsUp() bool { return p.selfMoving || p.bottomHeld }

// SetOpen pulls the drawer out or pushes it back. It is a change of shape:
// the window is resized once, here.
//
// A drawer that opens goes to the end of the row, furthest from the cards,
// and takes the keys. One that closes leaves the row, and those beyond it
// move in (spec 079 R2).
//
// Closing ends a filter that was being typed, and closing the last drawer
// open gives the keyboard back (YieldFocus).
func (d *Drawer) SetOpen(open bool) {
	if d.open == open {
		return
	}
	p := d.panel
	before := p.extent()
	// A row that changes is no longer the row that was filled (spec 080 R7,
	// R9): it goes back to its own widths in the same change of shape.
	p.endFill()
	if open {
		if len(p.row) == 0 {
			d.settle()
		}
		d.frame.Show()
		p.row = append(p.row, d)
		p.keyed = d
	} else {
		d.shut()
	}
	d.open = open
	p.reshape(before)
	p.placeFill()
	if !open && len(p.row) == 0 {
		d.YieldFocus()
	}
}

// shut takes a drawer off the window and out of the row, and leaves the
// window's size to the caller.
func (d *Drawer) shut() {
	d.frame.Hide()
	if d.filter != nil {
		d.filter.stop()
	}
	d.scrollTo(0)
	d.hoverAway()
	d.panel.leave(d)
	d.open = false
}

/*
CloseDrawers pushes every drawer back in one change of shape: the window is
resized once, and the keyboard given back once.

Closing them one at a time is a resize for each, in the same moment. A
compositor answers each with the size it last knew, and the answers that
cross the next request put the window back to widths in between: on Plasma
three drawers closed by SetOpen left the window three drawers wide with the
cards stretched across it, read as a width the person had dragged (spec 079).
*/
func (p *Panel) CloseDrawers() {
	if len(p.row) == 0 {
		return
	}
	before := p.extent()
	p.endFill()
	last := p.row[len(p.row)-1]
	for _, d := range append([]*Drawer(nil), p.row...) {
		d.shut()
	}
	p.reshape(before)
	p.placeFill()
	last.YieldFocus()
}

// leave takes a drawer out of the row and hands the keys on when it had them.
func (p *Panel) leave(d *Drawer) {
	for i, o := range p.row {
		if o == d {
			p.row = append(p.row[:i], p.row[i+1:]...)
			break
		}
	}
	if p.keyed == d {
		p.keyed = nil
		if n := len(p.row); n > 0 {
			p.keyed = p.row[n-1]
		}
	}
}

// settle decides the side the row is about to open on.
func (d *Drawer) settle() {
	p := d.panel
	r, known := Room{}, false
	if p.win != nil {
		r, known = roomAround(p.win)
	}
	if !p.sideFixed && known {
		p.side = d.roomiestIn(r)
	}
	if s := p.possible(p.side); s != p.side {
		p.side = s
	}
	// A column wider than the cards widens towards the room beside it: the
	// window moves itself where it can and reads the room, and elsewhere
	// widens leftwards only while the compositor holds its right edge.
	p.widensLeft = p.edgeHeld
	if p.selfMoving {
		p.widensLeft = known && r.Right < r.Left
	}
}

/*
SetYield is what gives the keyboard back where the window cannot do it
itself.

On Windows the drawer hands the foreground to the window that had it when the
panel was clicked. A Wayland client cannot activate another program's window:
hiding and showing the panel gives the keyboard away for three milliseconds
and takes it back, and loses the window's place (quirk 49); a request for
the focus is refused. The compositor can, and on Plasma kwin.YieldFocusScript
is the asking. The function given here runs it; it is called on the UI thread
and must not block.
*/
func (d *Drawer) SetYield(yield func()) { d.yield = yield }

/*
YieldFocus gives the keyboard back to the window the person was in before a
click on the panel took it.

A panel is read and not typed into, and the click that opens the drawer makes
the panel the active window: what the person types next goes to it and
nowhere else. Closing the drawer does this, and a Filter does it when Return
or Escape ends it.

It acts only when the panel holds the keyboard, and never brings another
window forward otherwise.
*/
func (d *Drawer) YieldFocus() {
	if d.panel.win == nil {
		return
	}
	if yieldFocus(d.panel.win) {
		return
	}
	if d.yield != nil {
		d.yield()
	}
}

/*
SetFilter gives the drawer a filter and the keys to work it: while the drawer
is open and the panel holds the keyboard, the filter's key starts it, what is
typed narrows the list, Return keeps it and Escape clears it, and either gives
the keyboard back.

The filter is drawn where the program put it in SetContent; this is only the
wiring. It takes the canvas's typed-key and typed-rune handlers, which a
glance window has no other use for: nothing in one holds the focus.

A program whose window rule refuses the focus (kwin.Rule.NoFocus) cannot have
a filter: the panel is never the active window and no key reaches it.
*/
func (d *Drawer) SetFilter(f *Filter) {
	d.filter = f
	if f == nil {
		return
	}
	f.done = d.YieldFocus
}

/*
SetSwitch gives the drawer a switch and the clicks and keys to work it: while
the drawer is open a primary click on a choice selects it, and so does the
choice's key while the panel holds the keyboard and no filter is being typed.

The switch is drawn where the program put it in SetContent; this is only the
wiring. A click in the drawer that is not on a choice does nothing and is not
reported: Panel.OnTapped is about cards.

A filter takes its keys first. A choice whose key is the filter's key is
never reached, so give it another.
*/
func (d *Drawer) SetSwitch(s *Switch) { d.sw = s }

// tapped takes a primary click at a canvas position when it landed in the
// drawer, and reports whether it did. A click in a drawer gives it the keys.
func (d *Drawer) tapped(at fyne.Position, shift bool) bool {
	if !d.open {
		return false
	}
	pos, size := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.frame), d.frame.Size()
	if at.X < pos.X || at.X >= pos.X+size.Width || at.Y < pos.Y || at.Y >= pos.Y+size.Height {
		return false
	}
	d.panel.keyed = d
	if d.buttonAt(at) {
		return true
	}
	if d.sw != nil {
		d.sw.tappedAt(at, shift)
	}
	if d.onCell != nil {
		for _, h := range d.strips {
			if i := h.CellAt(at); i >= 0 {
				d.onCell(h, i)
				return true
			}
		}
	}
	if d.onRow != nil {
		for _, r := range d.taprows {
			if rowAt(r, at) {
				d.onRow(r)
				break
			}
		}
	}
	return true
}

/*
SetRowTapped makes the drawer's rows clickable and says which were clicked.

A drawer used to be a page to read: its clicks were the switch's and nothing
else was reported. A list a person navigates needs more than that -- a row
opened for what is behind it, a trail clicked to come back -- so the program
names the rows that answer to a click and is told which one it was.

rows are the pieces SetContent was given, in any order; a click lands on at
most one. Passing no rows, or a nil function, makes the drawer a page to
read again.
*/
func (d *Drawer) SetRowTapped(on func(*Row), rows ...*Row) {
	d.onRow, d.taprows = on, rows
}

/*
SetCellTapped makes the cells of heat strips clickable and says which was
clicked (spec 085): the strip and the cell's index. A strip of days a person
opens one of is a list of choices drawn as colour.

strips are pieces SetContent was given. A click on a cell is the cell's and
reaches nothing else; a click anywhere else in the drawer is what it was.
Passing no strips, or a nil function, makes the cells a thing to read again.
*/
func (d *Drawer) SetCellTapped(on func(*HeatStrip, int), strips ...*HeatStrip) {
	d.onCell, d.strips = on, strips
}

// rowAt reports whether a canvas position is within a row.
func rowAt(r *Row, at fyne.Position) bool {
	if r == nil || !r.Shown() {
		return false
	}
	o := r.Object()
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
	size := o.Size()
	return at.X >= pos.X && at.X < pos.X+size.Width &&
		at.Y >= pos.Y && at.Y < pos.Y+size.Height
}

// wireKeys points the window's keys at the keyed drawer's filter, switch and
// scroller, in that order (spec 079 R13). The panel calls it once, when it is
// attached to a window.
func (p *Panel) wireKeys() {
	if p.win == nil {
		return
	}
	cv := p.win.Canvas()
	cv.SetOnTypedRune(func(r rune) {
		if d := p.keyed; d != nil && d.open {
			d.typedRune(r)
		}
	})
	cv.SetOnTypedKey(func(e *fyne.KeyEvent) {
		if d := p.keyed; d != nil && d.open {
			d.typedKey(e)
		}
	})
}

func (d *Drawer) typedRune(r rune) {
	if d.filter != nil && d.filter.TypedRune(r) {
		return
	}
	if d.sw != nil {
		d.sw.TypedRune(r)
	}
}

func (d *Drawer) typedKey(e *fyne.KeyEvent) {
	if d.filter != nil && d.filter.TypedKey(e) {
		return
	}
	d.scrollKey(e)
}

// SetTheme gives the drawer and what it holds a theme of its own. A panel
// calls it; there is nothing for a consumer to do.
func (d *Drawer) SetTheme(th fyne.Theme) {
	d.themed.SetTheme(th)
	for _, p := range d.pieces {
		p.SetTheme(th)
	}
	d.Restyle()
}

// Restyle repaints the drawer's surface and heading in the current theme. Its
// width is a factor of the text size, so the panel resizes after it.
func (d *Drawer) Restyle() {
	d.face.FillColor = d.colour(theme.ColorNameButton)
	d.face.StrokeColor = d.colour(theme.ColorNameSeparator)
	d.face.CornerRadius = CardRadius
	d.face.Refresh()
	d.title.TextSize = d.textSize()
	d.title.Color = d.colour(theme.ColorNamePlaceHolder)
	d.title.Refresh()
	d.refit(d.title)
	for _, b := range append([]*drawerButton{d.lead, d.fill}, d.buttons...) {
		if b != nil {
			b.restyle(d)
		}
	}
	d.inner.Layout = d.padding()
	d.titled.Layout = d.rightPad()
	d.bodied.Layout = d.rightPad()
	d.inner.Refresh()
}

// drawerLayout puts the card stack and the drawer side by side. The height is
// the cards' alone.
type drawerLayout struct{ panel *Panel }

func (l *drawerLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	p := l.panel
	s := p.stack.MinSize()
	if p.side.Vertical() {
		s.Width = max(s.Width, p.columnWidth())
		s.Height += p.drawersHeight()
		return s
	}
	s.Width += p.drawersExtra()
	return s
}

func (l *drawerLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	p := l.panel
	if p.side.Vertical() {
		l.column(size)
		return
	}
	extra := p.drawersExtra()

	// A window put back to the width it just left is laid out as the window
	// the panel asked for, standing where the cards stood: against the right
	// edge when the drawer is on the left, where the compositor holds that
	// edge, and against the left otherwise. See Panel.putBack.
	shift := float32(0)
	stale := p.putBack(size.Width)
	if stale {
		asked := p.asked + p.drawerShown
		if p.side == Left {
			shift = size.Width - asked
		}
		size.Width = asked
	}

	cards := fyne.NewSize(size.Width-extra, size.Height)
	origin := fyne.NewPos(shift, 0)
	if p.side == Left {
		origin.X += extra
	}
	// A filled row stands the cards on the pixels it planned for them, as
	// it does the drawers, so that the cards do not move by the fraction
	// the units leave (spec 080 R5).
	if p.filled {
		f := p.fill
		cards.Width = f.unit(f.cards)
		if p.side == Left {
			origin.X = shift + f.unit(f.window-f.cards)
		}
	}
	// The row: the first opened next to the cards, each later one the reach
	// of the one before it further out.
	gap := p.gap()
	out := float32(0)
	for i, d := range p.row {
		dw := d.width()
		if i > 0 {
			out += p.row[i-1].need()
		}
		if p.filled {
			p.placeFilled(d, i, shift, size.Height)
			continue
		}
		if p.side == Left {
			d.frame.Move(fyne.NewPos(origin.X-gap-dw-out, 0))
		} else {
			d.frame.Move(fyne.NewPos(origin.X+cards.Width+gap+out, 0))
		}
		d.frame.Resize(fyne.NewSize(dw, size.Height))
	}
	p.stack.Move(origin)
	p.stack.Resize(cards)
	if stale {
		p.askAgain()
	}
}

/*
column lays the cards and a column of drawers out (spec 089): every one at
the window's width, the cards at the top with the drawers under them, or at
the bottom with the drawers over them, the first drawer next to the cards.
*/
func (l *drawerLayout) column(size fyne.Size) {
	p := l.panel
	down := p.drawersHeight()
	cards := fyne.NewSize(size.Width, max(0, size.Height-down))
	if p.filled {
		cards.Height = p.fill.unit(p.fill.cards)
	}
	origin := fyne.NewPos(0, 0)
	if p.side == Above {
		origin.Y = size.Height - cards.Height
		if p.filled {
			origin.Y = p.fill.unit(p.fill.window - p.fill.cards)
		}
	}
	gap := p.gap()
	out := float32(0)
	for i, d := range p.row {
		if i > 0 {
			out += p.row[i-1].needDown()
		}
		y, h := float32(0), d.height()
		switch {
		case p.filled:
			f := p.fill
			y, h = f.unit(f.cards+f.gap+f.before(i)), f.unit(f.widths[i])
			if p.side == Above {
				y = f.unit(f.window - f.cards - f.before(i+1))
			}
		case p.side == Above:
			y = origin.Y - gap - h - out
		default:
			y = cards.Height + gap + out
		}
		d.frame.Move(fyne.NewPos(0, y))
		d.frame.Resize(fyne.NewSize(size.Width, h))
	}
	p.stack.Move(origin)
	p.stack.Resize(cards)
}

// Drawer is the panel's first drawer. It is there from the start, closed and
// empty.
func (p *Panel) Drawer() *Drawer { return p.drawer }

/*
AddDrawer makes another drawer, closed and empty, in the panel's theme (spec
079). Opened, it stands beyond the drawers already open, on their side.

Ask Fits before opening one: a drawer that does not fit runs the window off
its screen.
*/
func (p *Panel) AddDrawer() *Drawer {
	d := newDrawer(p)
	d.SetTheme(p.th)
	p.drawers = append(p.drawers, d)
	p.body.Objects = append(p.body.Objects, d.frame)
	p.body.Refresh()
	return d
}

// Drawers is every drawer the panel has made, the first first.
func (p *Panel) Drawers() []*Drawer { return append([]*Drawer(nil), p.drawers...) }

// Outermost is the open drawer furthest from the cards, which is the one
// opened last, or nil when none is open.
func (p *Panel) Outermost() *Drawer {
	if len(p.row) == 0 {
		return nil
	}
	return p.row[len(p.row)-1]
}

// DrawersWithoutRoom is how many drawers a program opens at most where
// nothing can say how much room there is beside the window (spec 079 R8).
const DrawersWithoutRoom = 2

/*
Fits reports whether one more drawer fits beside the window, given the room
between the window and each edge of its screen's work area.

With none open it is true: the first drawer chooses its side by the room and
opens whatever it is (spec 068). With some open it is whether the side they
are on has a drawer's Reach to spare, so that the window never runs off the
screen.
*/
func (p *Panel) Fits(left, right float32) bool {
	return p.FitsIn(Room{Left: left, Right: right})
}

// FitsIn is Fits given the room on all four sides (spec 089): for a column,
// whether its side has a drawer's height and a gap to spare.
func (p *Panel) FitsIn(r Room) bool {
	if len(p.row) == 0 {
		return true
	}
	if p.side.Vertical() {
		// In a strip the drawers make room for another: it fits while an
		// equal part for each is still a drawer's usual height.
		if n := float32(len(p.row) + 1); p.strip > 0 {
			return (p.strip-p.cardsSize().Height)/n-p.gap() >= p.textSize()*DrawerHeightInEms
		}
		return p.RoomIn(r) >= DrawerHeightInEms
	}
	return p.RoomIn(r) >= DrawerWidthInEms
}

/*
Room is the widest drawer, in text sizes, that fits beside the window now,
given the room between the window and each edge of its screen's work area as
Fits takes it (spec 082): the room on the drawers' side less a gap, or with
none open the larger side's. Zero or less is no room.

A program that sets drawers' widths asks it before opening one and opens it
at most this wide; Fits is whether a drawer of DrawerWidthInEms fits.
*/
func (p *Panel) Room(left, right float32) float32 {
	return p.RoomIn(Room{Left: left, Right: right})
}

// RoomIn is Room given the room on all four sides (spec 089). For a column it
// is the tallest drawer that fits on its side, or with none open on the
// larger of above and below.
func (p *Panel) RoomIn(r Room) float32 {
	// In a strip it is what drawers of their own width would leave, whatever
	// they have been filled to.
	if p.strip > 0 && !p.side.Vertical() {
		return (p.strip - p.CardsSize().Width - p.ownExtra() - p.gap()) / p.textSize()
	}
	room := r.Right
	switch {
	case p.side.Vertical() && len(p.row) == 0:
		room = max(r.Above, r.Below)
	case p.side == Below:
		room = r.Below
	case p.side == Above:
		room = r.Above
	case len(p.row) == 0:
		room = max(r.Left, r.Right)
	case p.side == Left:
		room = r.Left
	}
	return (room - p.gap()) / p.textSize()
}

// RoomHere is Room with the room read by the window itself, where it can
// (Windows). Where it cannot, known is false: ask the compositor and call
// Room.
func (p *Panel) RoomHere() (ems float32, known bool) {
	if p.win == nil {
		return 0, false
	}
	r, ok := roomAround(p.win)
	if !ok {
		return 0, false
	}
	return p.RoomIn(r), true
}

// place is the drawer's index in the row, or -1 when it is not out.
func (p *Panel) place(d *Drawer) int {
	for i, o := range p.row {
		if o == d {
			return i
		}
	}
	return -1
}

// FitsHere is Fits with the room read by the window itself, where it can
// (Windows). Where it cannot, known is false: ask the compositor and call
// Fits, or hold the row to DrawersWithoutRoom.
func (p *Panel) FitsHere() (fits, known bool) {
	if len(p.row) == 0 {
		return true, true
	}
	if p.win == nil {
		return false, false
	}
	r, ok := roomAround(p.win)
	if !ok {
		return false, false
	}
	return p.FitsIn(r), true
}

// Opened is how many drawers are open.
func (p *Panel) Opened() int { return len(p.row) }

// drawersExtra is what the open drawers add to the window's width: in a
// column, what the widest is wider than the cards.
func (p *Panel) drawersExtra() float32 {
	if p.side.Vertical() {
		return p.columnExtra(p.CardsSize().Width)
	}
	if p.filled && len(p.row) > 0 {
		return p.fill.extra(p.fillCards)
	}
	var w float32
	for _, d := range p.row {
		w += d.extra()
	}
	return w
}

// columnWidth is the widest open drawer's own width.
func (p *Panel) columnWidth() float32 {
	var w float32
	for _, d := range p.row {
		w = max(w, d.width())
	}
	return w
}

// columnExtra is what a column adds to the width of cards that wide.
func (p *Panel) columnExtra(cards float32) float32 {
	return max(0, p.columnWidth()-cards)
}

// drawersHeight is what the open drawers add to the window's height: nothing
// beside the cards, and a column's height above or below them.
func (p *Panel) drawersHeight() float32 {
	if !p.side.Vertical() || len(p.row) == 0 {
		return 0
	}
	if p.filled {
		return p.fill.extra(p.fillCards)
	}
	var h float32
	for _, d := range p.row {
		h += d.needDown()
	}
	return h
}

// extent is what the open drawers add to the window, across and down.
type extent struct{ w, h float32 }

func (p *Panel) extent() extent { return extent{p.drawersExtra(), p.drawersHeight()} }

// lead is the part of an extent that moves the window's origin: the width
// for a row on the left, the height for a column above, and nothing
// otherwise.
func (p *Panel) lead(e extent) float32 {
	var v float32
	if p.movesAcross() {
		v += e.w
	}
	if p.side == Above {
		v += e.h
	}
	return v
}

// movesAcross reports whether a change of the drawers' width moves the
// window's left edge: a row on the left, or a column that widens leftwards.
func (p *Panel) movesAcross() bool {
	return p.side == Left || (p.side.Vertical() && p.widensLeft)
}

/*
CardsSize is the size of the cards alone, without the drawer: what Size is
while the drawer is closed, and the width a user dragged where they have.

It is for a program that remembers where its panel is. A drawer on the left
moves the window's corner by its own width, so the corner of an open window
is not where the cards are; the difference between the window's width and
this one is how far.
*/
func (p *Panel) CardsSize() fyne.Size {
	s := p.cardsSize()
	if p.sized {
		s.Width = p.asked
	}
	return s
}

// cardsSize is the size of the card stack alone: the content's minimum,
// widened to the panel's floor.
func (p *Panel) cardsSize() fyne.Size {
	s := p.stack.MinSize()
	if s.Width < p.minWidth {
		s.Width = p.minWidth
	}
	return s
}

/*
reshape resizes the window after the drawers' width changed from before,
moving the window's origin when they are on the left.

**The window is resized before the body is laid out again.** Laid out first,
at the size the window still had, the cards were given what was left after
the drawer: a few units, in a window not yet widened for it. A card whose
height depends on its width, cells that wrap to the next row, measured itself
at that width, and the window was resized to that height: a peripherals card
of four cells, two to a row, was measured four rows tall, and the window
stood 141 px too tall under its cards until the next reading resized it.
Resize measures the cards as they are, which is at the width they have had
all along, and Fyne lays the body out at the new size.
*/
func (p *Panel) reshape(before extent) {
	p.share(p.along())
	after := p.extent()
	if p.win == nil || p.tuck.tucked {
		// Tucked, the drawers change out of sight and the window stays the
		// square (spec 081 R7).
		p.body.Refresh()
		return
	}
	// Growing leftwards or upwards moves before it grows and shrinking moves
	// after, so the cards are never drawn outside the window.
	if p.lead(after) > p.lead(before) {
		p.shift(before, after)
		p.Resize()
	} else {
		p.Resize()
		p.shift(before, after)
	}
	p.body.Refresh()
}

// shift moves the window's origin for drawers on the left whose width, or a
// column above whose height, went from before to after.
func (p *Panel) shift(before, after extent) {
	if p.win == nil {
		return
	}
	var dx, dy float32
	if p.movesAcross() {
		dx = after.w - before.w
	}
	if p.side == Above {
		dy = after.h - before.h
	}
	if dx == 0 && dy == 0 {
		return
	}
	if p.selfMoving {
		if dx != 0 {
			moveWindowBy(p.win, p.asked+before.w, p.asked+after.w)
		}
		if dy != 0 {
			cards := p.cardsSize().Height
			moveWindowUp(p.win, cards+before.h, cards+after.h)
		}
		return
	}
	// The compositor moved the window, and the pointer was not told (quirk
	// 48): the cards are now further from the window's left or top edge by
	// this much, under a pointer Fyne believes is where it was. Fyne is told
	// where it is; where it cannot be told, the next click is read with the
	// difference added (Panel.tapped).
	if !repoint(p.win, &p.pointer, dx, dy) {
		p.stale.DX += dx
		p.stale.DY += dy
	}
}

/*
pixelsMoved is how far, in device pixels, a window's origin moves for its
right edge to stay where it is while its width goes from before to after, in
Fyne's units at scale.

It is the difference of the two widths as Fyne makes them, the width times
the scale rounded up (scale.ToScreenCoordinate), and not the difference of
the drawers' widths rounded on its own. Rounded on its own, a drawer 493.5
pixels wide moved the window 494 at each opening while the window grew by
493 and then 494; closing both at once (CloseDrawers) moved it back by 987,
and the panel crept a pixel to the left each time (#238).
*/
func pixelsMoved(scale, before, after float32) int32 {
	px := func(v float32) int32 { return int32(math.Ceil(float64(v * scale))) }
	return px(before) - px(after)
}

// pointer is what repoint remembers between two moves of the window: where
// GLFW last said the pointer was, and how far the window has moved under it
// since.
type pointer struct {
	x, y  float64
	heard bool
	// moved and movedY are how far the window has moved under it, across
	// and down.
	moved, movedY float32

	// watched is set once the window's focus is being watched, to say the
	// place again when Fyne forgets it.
	watched bool
}
