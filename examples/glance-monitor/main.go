/*
Command glance-monitor is a fynedesygn example: an always-on-top status panel
in the shape of a peripheral and sensor monitor, with a bandwidth card, a
thermal card carrying a two-trace sparkline, a context menu for its settings,
and a drawer beside the cards that a click on a card opens.

The readings are generated, not measured. The point of the example is the
shape: how cards appear and disappear, how a source that stops answering dims
rather than blanks, how values are formatted so the window never resizes
because a number changed magnitude, and how the KDE window rule is offered
rather than installed. The drawer is in drawer.go: a list of generated
processes as long as the cards are tall, filtered with f.

Run it with -kwin to print the rule it would install, and -kwin-install to
write it.
*/
package main

import (
	"flag"
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	fynetheme "fyne.io/fyne/v2/theme"

	fd "github.com/ushineko/fynedesygn"
	"github.com/ushineko/fynedesygn/glance"
	"github.com/ushineko/fynedesygn/glance/kwin"
	fdtheme "github.com/ushineko/fynedesygn/theme"
	"github.com/ushineko/fynedesygn/widgets"
)

// appID is the window's identity. The same string is the Wayland app_id Fyne
// derives from it, the desktop file's basename, and what the KWin rule matches
// on, so all three stay in step.
const appID = "io.ushineko.fynedesygn.glance-monitor"

// pollInterval is the cadence of the generated readings. The real thing would
// give each card its own: a byte counter at 2 s and a thermal probe at 5 s
// share nothing but a window.
const pollInterval = 500 * time.Millisecond

// The coolant bands. They are the hardware's numbers rather than round ones:
// on the machine these came from, the pump-head over-temperature alarm tripped
// at 57.1 °C and cleared near 50.
const (
	coolantWarm = 50.0
	coolantHot  = 55.0
)

func main() {
	show := flag.Bool("kwin", false, "print the KDE window rule this program would install")
	install := flag.Bool("kwin-install", false, "install the KDE window rule")
	remove := flag.Bool("kwin-remove", false, "remove the KDE window rule")
	translucent := flag.Bool("translucent", false,
		"ask for a window the desktop shows through, where the driver allows it")
	hideFullscreen := flag.Bool("hide-fullscreen", false,
		"hide while a full-screen window is in front on this monitor (Windows)")
	drawerSide := flag.String("drawer", "auto",
		"the side the drawer opens on: auto (beside, where the screen has room), right, left, "+
			"vertical (above or below, where the screen has room), below or above (spec 089)")
	edgeHeld := flag.Bool("drawer-edge-held", false,
		"say the compositor holds the window's right edge (kwin.HoldRightEdgeScript is loaded), "+
			"which a left drawer needs where a window cannot move itself")
	bottomHeld := flag.Bool("drawer-bottom-held", false,
		"say the compositor holds the window's bottom edge (kwin.HoldCornerScript is loaded), "+
			"which drawers above the cards need where a window cannot move itself")
	cornerHeld := flag.Bool("corner-held", false,
		"say the compositor holds the window's bottom corner (kwin.HoldCornerScript is loaded), "+
			"which tucking needs where a window cannot move itself")
	clock := flag.Bool("clock", false, "put a clock with no title at the top (spec 086)")
	tunnels := flag.Bool("tunnels", false,
		"put five tunnels under Bandwidth, scrolled three at a time over a plot (spec 086)")
	strip := flag.Float64("strip", 0,
		"lay the drawers out as in a docked panel's strip this long, from the cards' start (spec 090)")
	dock := flag.String("dock", "",
		"dock to the left, right, top or bottom edge of the screen (Windows, spec 091)")
	gap := flag.Float64("gap", 0, "the gap a docked window keeps from the work area's edge")
	flag.Parse()

	if *show || *install || *remove {
		if err := manageRule(*install, *remove); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	a := app.NewWithID(appID)
	a.Settings().SetTheme(fdtheme.New(fdtheme.BreezeDark, fdtheme.Options{}))

	m := newMonitor()
	m.translucent = *translucent
	m.withClock, m.withTunnels = *clock, *tunnels
	w := m.build(a)
	dr := w.Panel().Drawer()
	dr.SetEdgeHeld(*edgeHeld)
	dr.SetBottomHeld(*bottomHeld)
	w.Panel().SetCornerHeld(*cornerHeld)
	m.offerTuck()
	switch *drawerSide {
	case "left":
		dr.SetSide(glance.Left)
	case "right":
		dr.SetSide(glance.Right)
	case "vertical":
		dr.SetAutoVertical()
	case "below":
		dr.SetSide(glance.Below)
	case "above":
		dr.SetSide(glance.Above)
	}
	w.Panel().SetStrip(float32(*strip))
	w.SetHideForFullscreen(*hideFullscreen)
	dockAt(w, *dock, float32(*gap))
	go m.poll()
	w.ShowAndRun()
}

// dockAt docks the window, its drawers going along the edge.
func dockAt(w *glance.Window, edge string, gap float32) {
	at, ok := map[string]glance.Edge{
		"left": glance.EdgeLeft, "right": glance.EdgeRight, "top": glance.EdgeTop, "bottom": glance.EdgeBottom,
	}[edge]
	if !ok {
		return
	}
	if !w.Dock(glance.Docking{Edge: at, Gap: gap}) {
		fmt.Fprintln(os.Stderr, "this system does not dock a window here; it floats")
		return
	}
	side := glance.Below
	if at == glance.EdgeTop || at == glance.EdgeBottom {
		side = glance.Right
	}
	w.Panel().Drawer().SetSide(side)
}

// rule is the window rule this program offers. Opacity is here and not in the
// window because Fyne cannot draw a translucent window at all: the compositor
// is the only thing that can (quirk 32).
func rule() kwin.Rule {
	return kwin.Rule{
		AppID:       appID,
		Description: "fynedesygn glance monitor",
		AlwaysOnTop: true,
		NoBorder:    true,
		Opacity:     95,
	}
}

// manageRule is the command-line half: the rule is written when the user asks
// for it and never on a plain run.
func manageRule(install, remove bool) error {
	path, err := kwin.Path()
	if err != nil {
		return err
	}

	switch {
	case remove:
		removed, err := kwin.Remove(appID)
		if err != nil {
			return err
		}
		if !removed {
			fmt.Println("No rule for " + appID + " in " + path)
			return nil
		}
		fmt.Println("Removed the rule from " + path)
	case install:
		if err := kwin.Install(rule()); err != nil {
			return err
		}
		fmt.Println("Wrote the rule to " + path)
	default:
		r := rule()
		fmt.Printf("Would write to %s:\n\n", path)
		fmt.Printf("  wmclass=%s (exact)\n  above=true (forced)\n  noborder=true (forced)\n"+
			"  opacityactive=%d, opacityinactive=%d (forced)\n\n",
			r.AppID, r.Opacity, r.Opacity)
		fmt.Println("Run with -kwin-install to write it.")
		return nil
	}

	c := kwin.ReconfigureCall()
	fmt.Printf("KWin re-reads its rules when told: %s %s %s.%s\n"+
		"Logging out and back in has the same effect.\n",
		c.Destination, c.Path, c.Interface, c.Method)
	return nil
}

// monitor is the program's state: the cards and the rows they own.
type monitor struct {
	win *glance.Window

	// translucent asks for a window the desktop shows through. It is off by
	// default: the shot in the README is of the design, and the design is an
	// opaque panel.
	translucent bool

	// Bandwidth.
	bandwidth *glance.Card
	down, up  *glance.Row

	// Thermals.
	thermal      *glance.Card
	cpu, coolant *glance.Row
	fans         *glance.Row
	plot         *glance.Sparkline
	cpuHistory   []float64

	// Battery, which starts absent to show a card arriving.
	battery *glance.Card
	mouse   *glance.Row

	// Usage: two quotas drawn as meters, the one shape in the vocabulary that
	// is a proportion rather than a reading.
	usage   *glance.Card
	session *glance.Meter
	spend   *glance.Meter

	ticks int

	// withClock and withTunnels are the -clock and -tunnels flags, and
	// extras what they added; see extras.go.
	withClock, withTunnels bool
	extras                 extras

	// drawer is what the first drawer beside the cards shows, and drawers
	// every drawer made, the first first; see drawer.go. thermalLast is the
	// thermal card's subject chosen last, which its drawer opens on.
	drawer      *drawer
	drawers     []*drawer
	thermalLast string
}

// unitColumn is the width reserved for a temperature's unit, so the CPU and
// coolant rows line up with each other.
const unitColumn = 2

func newMonitor() *monitor { return &monitor{} }

// build assembles the window. Cards are added before it is shown, so the first
// thing drawn is the real size rather than an empty frame that grows.
func (m *monitor) build(a fyne.App) *glance.Window {
	m.win = glance.NewWindow(a, glance.Options{
		Title:       "Monitor",
		MinWidth:    300,
		OnTop:       true,
		Menu:        m.menu,
		Translucent: m.translucent,
	})

	m.bandwidth = glance.NewCard("Bandwidth")
	m.down = glance.NewRow("eno2 down", glance.NoRate())
	m.up = glance.NewRow("eno2 up", glance.NoRate())
	m.bandwidth.AddRow(m.down, m.up)

	m.thermal = glance.NewCard("AIO")
	m.cpu = glance.NewRow("CPU", glance.NoQuantity("°C", unitColumn))
	m.coolant = glance.NewRow("Coolant", glance.NoQuantity("°C", unitColumn))
	m.fans = glance.NewRow("Fans", glance.NoCount(glance.NumberWidth, "rpm"))
	m.thermal.AddRow(m.cpu, m.coolant, m.fans)

	// 60 samples at the poll interval. Each trace is drawn in the colour of
	// its own row's value, which is the plot's only legend.
	m.plot = glance.NewSparkline(60)
	m.plot.AddSeries("coolant", widgets.StatusColor(fd.StatusGood), 5)
	m.plot.AddSeries("cpu", cpuTraceColour(), 5)
	m.thermal.AddObject(m.plot)

	m.battery = glance.NewCard("Peripherals")
	m.mouse = glance.NewRow("G502 X PLUS", glance.NoPercent())
	m.battery.AddRow(m.mouse)

	// A quota has a limit, so it is a meter: a label, a caption carrying the
	// detail, and a bar graded by how close to the limit it is. A temperature
	// has no limit and is a row, because drawing it as a bar would invent a
	// maximum.
	m.usage = glance.NewCard("Usage")
	m.session = glance.NewMeter("5h", meterLabel)
	m.spend = glance.NewMeter("month", meterLabel)
	m.usage.Add(m.session, m.spend)

	if m.withTunnels {
		m.extras.buildTunnels(m.bandwidth)
	}
	if m.withClock {
		m.win.Panel().Add(m.extras.buildClock())
	}
	m.win.Panel().Add(m.battery, m.bandwidth, m.thermal, m.usage)
	m.buildDrawer()
	return m.win
}

/*
offerTuck shows the tuck glyph where the panel can tuck (spec 081): where the
window moves itself, or where the compositor holds its corner. A click on it
tucks into the corner the room gives, read by the window where it can; where
it cannot, this program asks nobody and tucks into the right corner. A click
on the square brings the panel back.
*/
func (m *monitor) offerTuck() {
	p := m.win.Panel()
	p.SetTuckable(p.CanTuck(), func() {
		if _, known := p.TuckHere(); !known {
			p.Tuck(glance.Right)
		}
	})
}

// meterLabel pins the label column so the two meters' captions start in the
// same place.
const meterLabel float32 = 52

// menu is the whole interface. It is rebuilt on every secondary tap so it can
// tick the current value of what it shows.
func (m *monitor) menu() *fyne.Menu {
	cards := []struct {
		name string
		card *glance.Card
	}{
		{"Peripherals", m.battery},
		{"Bandwidth", m.bandwidth},
		{"AIO", m.thermal},
		{"Usage", m.usage},
	}

	var items []*fyne.MenuItem
	for _, c := range cards {
		item := fyne.NewMenuItem(c.name, nil)
		item.Checked = c.card.Allowed()
		item.Action = func() { c.card.SetAllowed(!c.card.Allowed()) }
		items = append(items, item)
	}

	show := fyne.NewMenuItem("Show", nil)
	show.ChildMenu = fyne.NewMenu("", items...)

	dr := m.win.Panel().Drawer()
	side := func(name string, checked bool, set func()) *fyne.MenuItem {
		item := fyne.NewMenuItem(name, set)
		item.Checked = checked
		return item
	}
	// The current value is ticked: a menu is read as often as it is used.
	left := fyne.NewMenuItem("Drawer", nil)
	left.ChildMenu = fyne.NewMenu("",
		side("Beside, where there is room", dr.Auto() && !dr.AutoVertical(), dr.SetAuto),
		side("Right", !dr.Auto() && dr.Side() == glance.Right, func() { dr.SetSide(glance.Right) }),
		side("Left", !dr.Auto() && dr.Side() == glance.Left, func() { dr.SetSide(glance.Left) }),
		side("Above or below, where there is room", dr.AutoVertical(), dr.SetAutoVertical),
		side("Below", !dr.Auto() && dr.Side() == glance.Below, func() { dr.SetSide(glance.Below) }),
		side("Above", !dr.Auto() && dr.Side() == glance.Above, func() { dr.SetSide(glance.Above) }),
	)

	return fyne.NewMenu("",
		show,
		left,
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", func() { m.win.Window().Close() }),
	)
}

// poll is the fake reader. It runs off the UI thread and hops back with
// fyne.Do, never fyne.DoAndWait, as everything in this module does.
func (m *monitor) poll() {
	for range time.Tick(pollInterval) {
		s := m.sample()
		fyne.Do(func() { m.render(s) })
	}
}

// sample is one reading of everything, as a plain value. The real thing reads
// each source in its own card; generating them together keeps the example
// short without changing the shape.
type sample struct {
	down, up   float64
	cpu        float64
	coolant    float64
	fans       int64
	mouse      float64
	sessionPct float64
	spendUSD   float64
	aioPresent bool
	aioStale   bool
	batteryYet bool
}

func (m *monitor) sample() sample {
	m.ticks++
	t := float64(m.ticks)

	s := sample{
		// A range wide enough to cross magnitudes, which is what the fixed
		// width formatting is for.
		down: math.Abs(math.Sin(t/9)) * 8 * 1024 * 1024,
		up:   math.Abs(math.Cos(t/13)) * 900 * 1024,

		// CPU spikes the way a real one does on any compile.
		cpu:     62 + 30*math.Abs(math.Sin(t/5)) + rand.Float64()*6, // nolint:gosec // not cryptographic
		coolant: 46 + 6*math.Sin(t/40),
		fans:    1200 + int64(200*math.Sin(t/30)),
		mouse:   87,

		// A quota climbing through its bands, so the meter is seen green,
		// amber and red rather than only in one state.
		sessionPct: 100 * math.Abs(math.Sin(t/60)),
		spendUSD:   823.52,

		// The AIO source appears after a moment and drops out for a stretch,
		// so the example shows a card arriving and a card going stale.
		aioPresent: m.ticks > 4,
		aioStale:   m.ticks%80 > 60,

		// The battery card arrives later still.
		batteryYet: m.ticks > 12,
	}
	return s
}

// render draws a sample. It runs on the UI thread.
func (m *monitor) render(s sample) {
	// The drawer's list is a reading like the cards' and is drawn with them.
	// After them, because how many of its rows fit follows the cards' height.
	defer m.renderDrawer()
	m.extras.render(time.Now(), float64(m.ticks))
	m.bandwidth.SetAvailable(true)
	m.down.Set(glance.Measured(glance.Rate(s.down)))
	m.up.Set(glance.Measured(glance.Rate(s.up)))

	m.battery.SetAvailable(s.batteryYet)
	if s.batteryYet {
		m.mouse.Set(glance.Known(glance.Percent(s.mouse), batteryStatus(s.mouse)))
	}

	m.usage.SetAvailable(s.batteryYet)
	if s.batteryYet {
		// The caption is a changing value like any other, so it is formatted
		// to a fixed width. Written with %.0f%% it goes from "5%" to "100%"
		// and takes the card's minimum width with it, which resizes the
		// window — the exact reflow this package exists to prevent, and a
		// test catches it.
		m.session.Set(s.sessionPct/100,
			glance.Percent(s.sessionPct)+" · resets in 4h 32m",
			quotaStatus(s.sessionPct))
		const budget = 1000.0
		m.spend.Set(s.spendUSD/budget,
			fmt.Sprintf("$%7.2f / $%.0f · 1 Oct", s.spendUSD, budget),
			quotaStatus(100*s.spendUSD/budget))
	}

	m.thermal.SetAvailable(s.aioPresent)
	if !s.aioPresent {
		return
	}
	// A source that was answering and has stopped keeps its last values,
	// dimmed. Nothing is blanked and nothing moves.
	m.thermal.SetStale(s.aioStale)
	if s.aioStale {
		return
	}

	st := coolantStatus(s.coolant)
	m.coolant.Set(glance.Known(glance.Quantity(s.coolant, "°C", unitColumn), st))
	m.fans.Set(glance.Measured(glance.Count(s.fans, glance.NumberWidth, "rpm")))

	// CPU is plotted as a trailing mean and is deliberately not colour graded:
	// a high boost temperature is normal, and grading it would paint every
	// compile red. Its colour identifies its trace, not a severity.
	mean := m.cpuMean(s.cpu)
	m.cpu.Set(glance.Measured(glance.Quantity(s.cpu, "°C", unitColumn)).Tinted(cpuTraceColour()))

	m.plot.SetColour("coolant", widgets.StatusColor(st))
	m.plot.Add("coolant", s.coolant)
	m.plot.Add("cpu", mean)
}

// cpuMeanWindow is the trailing mean the CPU trace is plotted as. Raw CPU is
// unreadable at 26 px: it spikes to 100 °C on any compile. Averaged, it is a
// trend line, and the interesting part is that it leads the coolant.
const cpuMeanWindow = 12

func (m *monitor) cpuMean(v float64) float64 {
	m.cpuHistory = append(m.cpuHistory, v)
	if len(m.cpuHistory) > cpuMeanWindow {
		m.cpuHistory = m.cpuHistory[len(m.cpuHistory)-cpuMeanWindow:]
	}
	sum := 0.0
	for _, x := range m.cpuHistory {
		sum += x
	}
	return sum / float64(len(m.cpuHistory))
}

// coolantStatus grades a coolant temperature. Only values with a threshold are
// graded; see the note on CPU in render.
func coolantStatus(c float64) fd.Status {
	switch {
	case c >= coolantHot:
		return fd.StatusBad
	case c >= coolantWarm:
		return fd.StatusWarn
	default:
		return fd.StatusGood
	}
}

// batteryStatus grades a battery percentage.
func batteryStatus(pct float64) fd.Status {
	switch {
	case pct <= 10:
		return fd.StatusBad
	case pct <= 25:
		return fd.StatusWarn
	default:
		return fd.StatusGood
	}
}

// quotaStatus grades a percentage of a quota. A quota is one of the things
// that genuinely has a threshold: the closer to the limit, the more it matters,
// and the bands say so rather than decorating the bar.
func quotaStatus(pct float64) fd.Status {
	switch {
	case pct >= 90:
		return fd.StatusBad
	case pct >= 75:
		return fd.StatusWarn
	default:
		return fd.StatusGood
	}
}

// cpuTraceColour is the colour the CPU trace and its row share. It is not a
// status colour, because the value it draws has no status: the plot carries no
// legend, so the row's colour is what says which trace is which.
//
// It comes from the scheme rather than a literal, so it stays legible when the
// scheme changes — the same rule every colour in this module follows.
func cpuTraceColour() color.Color {
	return fynetheme.Color(fynetheme.ColorNamePrimary)
}
