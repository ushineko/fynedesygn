package glance

import (
	"errors"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"github.com/ushineko/fynedesygn/widgets"
)

// MinWidth is the default floor for a glance window's width. Without a floor,
// a window with one card showing one short value is a chip. 260 is the
// monitor's, chosen so two device cells stay wide enough not to cut their
// names.
const MinWidth float32 = 260

/*
NoMinWidth asks for no floor at all: the panel is exactly as wide as the widest
thing in it.

The default floor is a guard against a panel of one short reading looking like
a chip, and it costs nothing while the content is wider than it. A panel whose
cards have been made narrow pays for it in dead space -- a consumer measured
its widest card at 218 and got a 260-pixel window, forty-two pixels of panel
with nothing in it down the right-hand side.

A consumer that has looked at what its own cards measure, and would rather the
window fitted them, asks for this.
*/
const NoMinWidth float32 = -1

// Panel is the stack of cards that makes up a glance window's content, and the
// thing that keeps the window the size of what it is drawing.
//
// The window has no scroller: it is the height of its cards, and content that
// does not fit is content that should have been hidden. A run of rows in a
// card may scroll inside a height that does not change (Scroller), and so may
// a drawer's content (Drawer.SetScrolling).
type Panel struct {
	themed

	cards []*Card
	stack *fyne.Container
	bg    *canvas.Rectangle
	root  *fyne.Container

	// body is the cards and the drawers side by side. drawer is the first,
	// drawers every one made, row those open in the order they opened, and
	// keyed the one the keys go to (spec 079).
	body    *fyne.Container
	drawer  *Drawer
	drawers []*Drawer
	row     []*Drawer
	keyed   *Drawer

	// side is the side of the cards the drawers open on. sideFixed is set
	// once a side has been asked for by name; until then the row opens on
	// whichever side the screen has room on, beside the cards or, with
	// vertical set, above or below them (spec 089). edgeHeld says the
	// compositor keeps the window's right edge where it is when the window
	// is made wider, which is what a left drawer needs where a window cannot
	// move itself, and bottomHeld the same of the bottom edge for a column
	// above the cards. See Drawer.SetEdgeHeld and Drawer.SetBottomHeld.
	side       Side
	sideFixed  bool
	vertical   bool
	edgeHeld   bool
	bottomHeld bool
	// widensLeft is whether a column wider than the cards widens leftwards,
	// settled when the first drawer opens (spec 089).
	widensLeft bool

	// fill is the row's widths while filled is set, worked out for cards
	// fillCards wide; fillable and fillToggle are the program's Fill button.
	// See Fill.
	fill       filling
	filled     bool
	fillCards  float32
	fillable   bool
	fillToggle func()

	// strip is the length of the strip a docked panel's column shares, and
	// columns how many columns a docked panel's Grid stands in; 0 for a
	// floating panel. See SetStrip and SetColumns.
	strip   float32
	columns int

	// tuck is the square the panel tucks into and the glyph that asks for
	// it (spec 081). See Tuck.
	tuck tucking

	// OnTapped is called, on the UI thread, for a primary click on a card
	// that is drawn, with what the click landed on. See Tap. A press that
	// moves before its release is a drag and is not reported.
	OnTapped func(Tap)

	// stale is how far the window's content has moved under a pointer that
	// was not told, and staleAt where that pointer last clicked. See
	// tapped.
	stale   fyne.Delta
	staleAt fyne.Position

	// pointer is what the panel remembers to tell Fyne where the pointer is
	// after such a move. See repoint.
	pointer pointer

	// selfMoving is whether the window can move itself (movesItself). It is
	// a field so that both answers are tested on one system.
	selfMoving bool

	// hook is run after each resize, for the window to do what needs a
	// native window to exist. Nil for a panel with no glance window.
	hook func()

	win      fyne.Window
	minWidth float32

	// arrangement is how the cards are laid out: one column or several.
	arrangement Arrangement

	// layout is the cards' layout, kept so the arrangement can change while
	// the panel is on screen.
	layout *cardsLayout

	// translucent draws the panel's own background clear, for a window that
	// got a transparent framebuffer.
	translucent bool

	// override is the panel's own theme, when it has been given one. Nil
	// until SetTheme is called, so a panel that never asks carries no extra
	// widget and behaves exactly as it always did.
	override *widgets.ThemeOverride

	// resizable is set from the window's Options. A resizable panel never
	// pulls the window narrower than the user has made it; see Resize.
	resizable bool

	// asked is the width this panel last requested, and sized says whether it
	// has ever requested one. Together they are how Resize tells a width the
	// user chose from a width nobody chose; see Resize.
	asked float32
	sized bool

	// chosen is the width the user last set, kept because the panel resizes on
	// every reading and has to hand that width back each time. Comparing
	// against asked alone only survives one pass: the moment the user's width
	// was honoured it *became* asked, so the next resize read it as this
	// panel's own request and dropped it -- a window that could be dragged
	// wider and snapped back a second later.
	chosen float32

	// drawerShown is the drawer's share of the width last asked for.
	drawerShown float32

	// before is the whole width asked for before the one asked for now,
	// drawer and all: the size a window is put back to by an answer from the
	// compositor that was already on its way. See resize.
	before float32

	// reasked is set once the panel has asked for its width again after the
	// window was put back to before, so that a compositor that keeps putting
	// it back is asked once and not at every layout. See putBack.
	reasked bool

	// later runs a function after the layout pass that asked for it. It is
	// fyne.Do; a test sets its own to look at the panel in between.
	later func(func())

	// shifted says whether Shift is held at a click. It is shiftHeld; a test
	// sets its own, having no keyboard.
	shifted func() bool
}

// NewPanel builds an empty panel. minWidth of 0 means MinWidth.
func NewPanel(minWidth float32) *Panel {
	switch {
	case minWidth < 0:
		// NoMinWidth: the content decides, and Size clamps nothing.
		minWidth = 0
	case minWidth == 0:
		minWidth = MinWidth
	}
	p := &Panel{
		bg:         canvas.NewRectangle(nil),
		minWidth:   minWidth,
		selfMoving: movesItself,
		later:      fyne.Do,
		shifted:    shiftHeld,
	}
	// One layout for both arrangements rather than two containers swapped
	// under the window: the arrangement is a setting and can change while the
	// panel is on screen, and a container swapped mid-run loses the objects'
	// sizes and makes the panel jump.
	p.layout = &cardsLayout{panel: p}
	p.stack = container.New(p.layout)
	// The background is an explicit rectangle rather than the window's own
	// fill because a glance window is designed opaque and its separation from
	// the desktop is contrast, not alpha (quirk 32). A nil fill colour is
	// invisible under the GL painter and a nil dereference under the software
	// one (quirk 25), so it is always set.
	// The stack is not padded away from the window's edge. In the monitor a
	// card runs to the edge and the window *is* the cards; a ring of window
	// background around them reads as a frame the panel does not have. The
	// space between one card and the next is CardGap, which is the only place
	// the background shows.
	p.bg.FillColor = p.BackgroundColour()
	// The tip layer is last, so a card's note is drawn over the cards rather
	// than as an overlay -- an overlay takes every pointer event in the
	// window while it is up (quirk 26), which on a panel means the context
	// menu stops opening whenever a note is showing. See Card.SetTip.
	p.drawer = newDrawer(p)
	p.drawers = []*Drawer{p.drawer}
	p.body = container.New(&drawerLayout{panel: p}, p.stack, p.drawer.frame)
	p.buildTuck()
	p.root = container.NewStack(p.bg, p.body, p.tuck.square, p.tuck.layer, widgets.NewTipLayer())
	return p
}

// Add appends cards in the order they will be stacked, top to bottom. Each one
// is wired to resize the window when it appears or disappears.
func (p *Panel) Add(cards ...*Card) {
	for _, c := range cards {
		c.SetTheme(p.th)
		c.SetArrangement(p.arrangement)
		p.cards = append(p.cards, c)
		p.stack.Add(c.Object())

		prev := c.OnDrawnChanged
		c.OnDrawnChanged = func(drawn bool) {
			if prev != nil {
				prev(drawn)
			}
			p.Resize()
		}
	}

	// A card added after the override was built keeps the default theme until
	// the override is reapplied. Fyne's own documentation for it says so, and
	// every consumer adds its cards after the window exists, so this is the
	// ordinary path rather than an edge of it.
	if p.override != nil {
		p.override.Reapply()
	}
}

/*
SetArrangement chooses one column, several, or one line per reading.

Grid reflows the cards into as many columns as the width fits, and a width
that fits one is Stack -- so a panel nobody widens never looks any different,
and a caller does not have to decide which it wants at each size. Lines is
one column whose cards draw a line per reading; the panel hands it to each
card, so a card added later draws the same way.

The objects stay where they are and only their layout changes, so a
consumer holding rows by ID (Card.RowByID) keeps the same handles across a
switch, and the switch is a change of shape: the window is resized once,
here, not on the next reading.
*/
func (p *Panel) SetArrangement(a Arrangement) {
	if p.arrangement == a {
		return
	}
	p.arrangement = a
	for _, c := range p.cards {
		c.SetArrangement(a)
	}
	p.stack.Refresh()
	if p.win != nil {
		p.Resize()
	}
}

// Arrangement is how the cards are currently laid out.
func (p *Panel) Arrangement() Arrangement { return p.arrangement }

// ErrCardOrder is an order SetOrder cannot take: a card the panel does not
// hold, or one card named twice.
var ErrCardOrder = errors.New("glance: an order must name the panel's own cards, each once")

/*
SetOrder puts the panel's cards in a new order while it is shown (spec 060).

The cards named come first, in the order given; any card not named follows
them, in the order it already had, so a caller that orders only the cards it
knows about never loses one. A card the panel does not hold, or a card named
twice, is ErrCardOrder, and the order is left as it was.

The cards themselves are not rebuilt: each keeps its rows (and the handles a
consumer holds by Card.RowByID), its theme, whether it is allowed, available
or stale, and the arrangement, which carries on with the new order in Stack,
Grid and Lines alike. A new order is a change of shape like a card appearing,
so the window is resized once, here; an order that is the one the panel has
already does nothing at all.

Call it on the UI thread, as the panel's other setters are: from a callback
the toolkit runs, or through fyne.Do.
*/
func (p *Panel) SetOrder(cards ...*Card) error {
	held := make(map[*Card]bool, len(p.cards))
	for _, c := range p.cards {
		held[c] = true
	}
	named := make(map[*Card]bool, len(cards))
	for _, c := range cards {
		if !held[c] || named[c] {
			return ErrCardOrder
		}
		named[c] = true
	}

	order := make([]*Card, 0, len(p.cards))
	order = append(order, cards...)
	for _, c := range p.cards {
		if !named[c] {
			order = append(order, c)
		}
	}
	if slices.Equal(order, p.cards) {
		return nil
	}

	p.cards = order
	objects := make([]fyne.CanvasObject, len(order))
	for i, c := range order {
		objects[i] = c.Object()
	}
	p.stack.Objects = objects
	p.stack.Refresh()
	if p.win != nil {
		p.Resize()
	}
	return nil
}

// Cards are the panel's cards in order, for tests and for a context menu
// building a toggle per card.
func (p *Panel) Cards() []*Card { return p.cards }

// Drawn counts the cards currently on screen.
func (p *Panel) Drawn() int {
	n := 0
	for _, c := range p.cards {
		if c.Drawn() {
			n++
		}
	}
	return n
}

// Attach binds the panel to the window it will size. A panel with no window
// still works and still measures; it just has nothing to resize, which is what
// a headless test has.
func (p *Panel) Attach(w fyne.Window) {
	p.win = w
	w.SetContent(p.content())
	p.wireKeys()
	p.Resize()
}

// content is what the window is given: the panel, inside its own theme when it
// has one.
func (p *Panel) content() fyne.CanvasObject {
	if p.override != nil {
		return p.override
	}
	return p.root
}

/*
SetTheme gives the panel a face of its own: its own scheme, its own family,
its own size, independent of the application's.

**This is how a program gives its panel and its settings window different
faces, and it is the panel that takes the separate one.** The application's
theme has to belong to the window that has *overlays* -- a dialog, a
widget.Select's dropdown, a context menu -- because those are added to the
canvas's overlay stack rather than to a window's content, so nothing can
override them. A panel has no overlays. So the panel carries its own theme and
the window keeps the application's, and everything in that window is right,
dialogs included.

This used to say the opposite, and the opposite did not work. It reached
standard widgets through a subtree override and left the cards reading the
application's theme, so the padding changed and the text did not. Both halves
happen here now: every card is handed the theme, and the override stays for
anything inside a panel that is a standard widget.

nil takes the theme away again and the panel follows the application, which is
what it does until this is called and what every panel that has not asked for
anything else wants.

**A panel with a theme of its own must be refreshed when cards are added**, and
Add does that.
*/
func (p *Panel) SetTheme(th fyne.Theme) {
	p.themed.SetTheme(th)

	switch {
	case th == nil:
		p.override = nil
	case p.override == nil:
		p.override = widgets.NewThemeOverride(p.root, th)
	default:
		p.override.SetTheme(th)
	}

	// The cards are the half the override cannot do: they are canvas objects
	// and read the theme they are given rather than the application's.
	for _, c := range p.cards {
		c.SetTheme(th)
	}
	for _, d := range p.drawers {
		d.SetTheme(th)
	}

	if p.win != nil {
		p.win.SetContent(p.content())
	}
	p.Restyle()
}

// Size is the size the window should be: the cards' minimum, widened to the
// panel's floor, and the drawer beside them when it is open. It is exported so a test can assert the window shrank without
// needing a compositor.
func (p *Panel) Size() fyne.Size {
	s := p.cardsSize()
	s.Width += p.drawersExtra()
	s.Height += p.drawersHeight()
	return s
}

// Resize takes the window to the size of what it is drawing.
//
// This is not decoration. A fixed-size Fyne window grows to fit its content on
// its own and never shrinks back: fitContent only ever raises the requested
// size, and Resize is the only thing that lowers it (quirk 34). Without this
// call a card that hides leaves the window at its high-water mark, with an
// empty band where the card was.
//
// It runs now rather than on the next frame. A window that resizes a frame
// after the cause resizes visibly.
func (p *Panel) Resize() { p.resize(false) }

// resize is Resize, and with fit it is a re-measure: the width the window has
// is not read as anyone's choice, and a remembered one is forgotten. See
// Restyle.
func (p *Panel) resize(fit bool) {
	if p.win == nil {
		return
	}
	// A tucked panel is its square whatever the cards measure (spec 081
	// R7): a reading that arrives does not unfold it.
	if p.tuck.tucked {
		p.win.Resize(p.squareSize())
		return
	}
	p.stack.Refresh()

	// The widths below are the cards' alone: the drawer's is added at the end,
	// so a width the user dragged is a width of the cards and survives the
	// drawer opening and closing.
	extra := p.drawersExtra()
	want := p.cardsSize()

	/*
		The user's width is theirs, and the trick is telling it from a width
		nobody chose.

		Comparing against the window's *current* width alone cannot: before
		the first Resize the window is whatever Fyne made it, which is not a
		choice and is usually wider than the content. Honouring it locked that
		first guess in for the life of the program -- a consumer whose widest
		card measured 218 opened at 298 and stayed there, and the only way to
		get the window it wanted was to drag it narrower by hand every time.

		So the first Resize always takes the content, and afterwards a width
		that is not the one this panel last asked for is a width something
		else set: the user, or the compositor on their behalf. That width is
		remembered, because it has to be handed back on every later resize and
		this panel resizes on every reading; see chosen.

		The height follows the content either way, which is what quirk 34 is
		about: a card that hides leaves a band of empty window behind it
		unless something lowers the requested size, and nobody chose that
		band.
	*/
	if p.resizable {
		current := p.win.Canvas().Size().Width - p.drawerShown
		switch {
		case fit:
			p.chosen = 0
		case p.tuck.untucking:
			// The square's width is nobody's choice.
		case p.sized && !p.sameWidth(current, p.asked):
			// The width this panel asked for the time before is not a
			// choice either. A compositor answers a change of focus with
			// the size it last knew, and when that crosses a resize on its
			// way the window is put back to the size it just left: closing
			// a drawer and handing the keyboard back in the same moment
			// left the window at its open width, and read as the user's
			// that width went to the cards. It is asked for again below.
			if !p.sameWidth(p.win.Canvas().Size().Width, p.before) {
				p.chosen = current
			}
		}
		want.Width = max(want.Width, p.chosen)
	}
	// A filled row was worked out for the cards' width (spec 080). Cards
	// that are now wider or narrower would push the window off the screen
	// or short of its edge, so the row goes back to its own widths.
	filledFor := want.Width
	if p.side.Vertical() {
		filledFor = want.Height
	}
	if p.filled && !p.sameWidth(filledFor, p.fillCards) {
		p.endFill()
		extra = p.drawersExtra()
		defer p.placeFill()
	}
	// A column in a strip is shared out again for the cards as they are now.
	p.share(want.Height)
	// A column is as wide as the cards or its widest drawer (spec 089), so
	// what it adds follows the cards' width as it is now.
	if p.side.Vertical() {
		extra = p.columnExtra(want.Width)
	}
	if total := p.asked + p.drawerShown; p.sized && !p.sameWidth(total, want.Width+extra) {
		p.before = total
		p.reasked = false
	}
	p.asked, p.sized = want.Width, true
	p.drawerShown = extra
	want.Width += extra
	want.Height += p.drawersHeight()

	p.win.Resize(want)
	if p.hook != nil {
		p.hook()
	}
}

/*
putBack reports whether a width the window has been given is the one this
panel asked for the time before, and not the one it asks for now.

It is the compositor's answer to a change of focus arriving after a resize
(see resize): a drawer closes, the keyboard is handed back, and the window is
at its open width again with no drawer in it. Laid out across that width the
cards reflowed, in Grid into a second column, and stayed so until the next
Resize: a panel that flashed sideways at every close. The width is nobody's,
so the cards are not given it. They keep the width and the place they had
(drawerLayout) and the panel asks for its own width again (askAgain).
*/
func (p *Panel) putBack(width float32) bool {
	if p.win == nil || !p.sized || p.before <= 0 {
		return false
	}
	return p.sameWidth(width, p.before) && !p.sameWidth(width, p.asked+p.drawerShown)
}

// askAgain asks for the panel's own width once the layout that found the
// window put back has finished: a window is not resized from inside its own
// layout. Once for each width asked for; a reading's Resize is what asks
// after that.
func (p *Panel) askAgain() {
	if p.reasked {
		return
	}
	p.reasked = true
	p.later(func() {
		if p.win != nil && p.putBack(p.win.Canvas().Size().Width) {
			p.Resize()
		}
	})
}

/*
sameWidth reports whether a width the window has is the one this panel asked
for, to within a device pixel.

A window is a whole number of pixels wide and a width asked for is not: at a
scale of 1.5 a panel that asks for 169.33 gets 254 pixels, which the canvas
reports as 169.33 and a little. Read as a width somebody chose, that little
was kept, and with a drawer it grew: the drawer's width is not a whole number
of pixels either, so each opening rounded the sum up and each closing left the
cards a pixel wider than before. Measured on Windows 11 at 150 %: 254 pixels,
then 255, 256 and 257 after three openings.

A person dragging a window moves it by whole pixels, so a difference under one
is never theirs.
*/
func (p *Panel) sameWidth(have, asked float32) bool {
	pixel := float32(1)
	if scale := p.win.Canvas().Scale(); scale > 0 {
		pixel = 1 / scale
	}
	diff := have - asked
	if diff < 0 {
		diff = -diff
	}
	return diff < pixel
}

// Restyle repaints the panel and every card in the current theme, after a
// scheme or text size change, and resizes: a larger face is a larger window,
// and a smaller one a smaller window.
//
// The resize fits the content and forgets a width the user dragged. The width
// the window has at this point is nobody's choice: SetTheme has just replaced
// the content and Fyne has fitted the window to the new face by itself (quirk
// 34 grows and never shrinks), so reading it the way Resize does recorded that
// growth as the user's width, and a wide face followed by a narrow one kept
// the wide window for the life of the program. A drag after the restyle is
// remembered as before.
func (p *Panel) Restyle() {
	// A filled row's pixels were the old face's (spec 080 R10).
	if p.filled {
		p.endFill()
		defer p.placeFill()
	}
	p.bg.FillColor = p.BackgroundColour()
	p.bg.Refresh()
	p.restyleTuck()
	// The gap is a factor of the text size, and cardsLayout reads it from the
	// panel on every pass, so there is nothing to replace here -- a refresh
	// picks the new face up. Replacing the layout is what this line used to do,
	// and it swapped a VBox in over the cards' own layout: the arrangement was
	// lost the first time the panel restyled, which every panel does at
	// startup when its theme is applied. The grid shipped and never once ran.
	p.stack.Refresh()
	for _, c := range p.cards {
		c.Restyle()
	}
	for _, d := range p.drawers {
		d.Restyle()
	}
	p.body.Refresh()
	p.resize(true)
}

// Overlay stacks an object over the whole panel, for something that has to
// see the panel's full area rather than sit in the card stack: the context
// menu's tap catcher is the one case. It is drawn last, which is what makes
// it win the pointer (quirk 24).
func (p *Panel) Overlay(o fyne.CanvasObject) { p.root.Add(o) }

// Content is the panel's root object, for a caller building its own window.
func (p *Panel) Content() fyne.CanvasObject { return p.root }

/*
BackgroundColour is what the panel paints behind its cards.

Clear when the window got a transparent framebuffer, the scheme's colour
otherwise.

**This is deliberately the panel's own background and not the app's theme.** A
Fyne theme is app-wide, so a program with a second window — a preferences
window, an indicator's settings — had that window's background turned
transparent too, and a window that is not translucent renders a transparent
background as black. It also meant anything that legitimately set a theme
afterwards dropped the transparency with it, and the glance window quietly
stopped being see-through.
*/
func (p *Panel) BackgroundColour() color.Color {
	if p.translucent {
		return color.Transparent
	}
	return p.colour(theme.ColorNameBackground)
}

// SetTranslucent draws the panel's background clear. Window calls it when the
// framebuffer grant comes; there is nothing for a caller to do.
func (p *Panel) SetTranslucent(on bool) {
	p.translucent = on
	p.bg.FillColor = p.BackgroundColour()
	p.bg.Refresh()
}
