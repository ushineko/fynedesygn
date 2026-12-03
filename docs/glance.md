# Glance windows

A glance window is a small panel on the desktop. It has no frame, it stays
above other windows, and a person reads it without touching it. It has no
header, no navigation, no status bar and no window scroller. The window is its
content: a stack of cards. Each card is one measurement that is worth a look,
or the card is absent.

[design-system.md](design-system.md) holds the rules for an application
window, which is the shell with its header, navigation, content scroller and
status bar. This page holds the rules for the other shape.

The two shapes share `Status`, the palette, the fonts, the threading rules and
the voice of the copy. They differ in almost all of their structure, and this
page lists the differences below so that you do not have to find them.

The shape comes from `ag-scripts/peripheral-battery-monitor`, which the same
author wrote in PyQt6. That program has used the shape through its 1.x
releases, for peripheral battery, network bandwidth, liquid-cooler
temperatures and Claude Code usage. Where a rule below has a reason, the
reason comes from the use of that program.

Package `glance` implements this: the window, the card stack, the rows, the
fixed-width formatters and the sparkline. Package `glance/kwin` installs the
KDE Plasma window rule the desktop half needs. `examples/glance-monitor` is a
working panel in this shape, and its tests are where most of the rules below
are pinned.

The package is smaller than that program, by design. Where this page
describes something that the package does not contain, the text says so at
that point.

![A small frameless panel on a desktop, four cards stacked, each a rounded surface a step lighter than the panel behind it, with its title in a grey a step below the rows under it. "Peripherals" shows a mouse at 87 % in green. "Bandwidth" shows two interface rows with rates right-aligned in a monospace column. "AIO" shows CPU 90.6 °C in blue, Coolant 49.6 °C in green and Fans 1352 rpm, over a sparkline whose two traces are drawn in the colours of the rows they came from. "Usage" shows two meters, each a label, a monospace caption and a bar: a green one at 42 % of a five-hour window, an orange one at 82 % of a monthly budget. No titlebar, no buttons, no scrollbar.](img/glance-monitor.png)

This is `examples/glance-monitor` with the KDE window rule installed. Without
the rule, KWin draws a titlebar on the window. `glance/kwin` exists to remove
that titlebar: a splash window asks GLFW for no decoration, and the compositor
decorates it anyway.

## Contents

- [What inverts](#what-inverts)
- [What Fyne 2.8.1 gives and withholds](#what-fyne-281-gives-and-withholds)
- [The window](#the-window)
- [Desktop integration](#desktop-integration)
- [Opacity, and alpha](#opacity-and-alpha)
- [The card stack](#the-card-stack)
- [Sizing](#sizing)
- [Numbers that do not jitter](#numbers-that-do-not-jitter)
- [Meters](#meters)
- [Cells](#cells)
- [A panel's face is its own](#a-panels-face-is-its-own)
- [Colour is the legend](#colour-is-the-legend)
- [Trend plots](#trend-plots)
- [The context menu is the whole interface](#the-context-menu-is-the-whole-interface)
- [A drawer beside the cards](#a-drawer-beside-the-cards)
- [A panel that tucks into its corner](#a-panel-that-tucks-into-its-corner)
- [Degradation](#degradation)
- [Alerting is not the window's job](#alerting-is-not-the-windows-job)
- [Cadence](#cadence)
- [Copy](#copy)
- [Testing](#testing)
- [Numbers](#numbers)

## What inverts

| design-system.md says | A glance window says | Why |
|---|---|---|
| Default window 1180 x 760, `SetMaster()` | The window is whatever its content measures, and never larger | There is no content to page through. A glance window that needed sizing would be an application window |
| One scroll per section; the shell owns a scroller | **No window scroller.** The window is the height of its cards. A run of rows in a card (`Scroller`) or a drawer's content may scroll inside a height that does not change | The window is what is read at a glance and never pages. A list that grows with what is read is held to a height, so it does not push the cards under it. The rest is a turn of the wheel away |
| Header carries the app name and a few actions | No header, no app name, no buttons | The name is knowledge the reader already has. Chrome is the majority of a 260 px window |
| Nav is a list of section titles | No nav. Every card is visible at once | Four cards do not need an index |
| Nothing transient may reflow the interface | Still binding, and harder: the window itself resizes, so a card appearing moves the whole panel | See [Sizing](#sizing) |
| A control says what it is in its label; guidance goes in a hover tip | Almost nothing is a control. Configuration is in the context menu, and a click on a reading opens its detail | See [The context menu](#the-context-menu-is-the-whole-interface) and [A drawer beside the cards](#a-drawer-beside-the-cards) |
| A button that cannot be used is disabled, never hidden | A card with no data is **hidden**, not disabled or blanked | A disabled row still occupies a row. An absent sensor should cost nothing |
| Every long call gets a busy indicator | Polls are silent. A stale value is dimmed, never replaced by a spinner | A busy popup over a 260 px window covers the window. See [Degradation](#degradation) |
| Loaded data carries an explicit loaded flag | Unchanged, and load-bearing: "not read yet", "read and absent" and "was read, source has gone" are three different renderings |

Everything that the table does not list is the same in both shapes. `Status`
names the four levels, colour comes from the active scheme, `fyne.Do` is the
only way onto the UI thread, and copy is sentence case that names the
consequence.

## What Fyne 2.8.1 gives and withholds

Verified against `fyne.io/fyne/v2 v2.8.1`, the module's pin.

| Need | Available | Where |
|---|---|---|
| A frameless window | Yes: `desktop.Driver.CreateSplashWindow()` — undecorated, `SetPadded(false)`, centred on screen | `internal/driver/glfw/window.go` |
| Always on top | Yes: `desktop.Window.RequestAlwaysOnTop()`, **before `Show`**; sets the GLFW `Floating` hint | `driver/desktop/window.go` |
| Position the window | **No**, on Plasma 6 on Wayland: `desktop.Window.RequestPosition(x, y)` moved a window by nothing, measured. A KWin rule places it at creation, and `kwin.PositionScript` places it at any time; see Desktop integration | `driver/desktop/window.go` |
| Read the window's position back | **No.** GLFW's position callback is wired internally; nothing on `fyne.Window` exposes a position | quirk 33 |
| A translucent window background | Not offered, but reachable: the painter already clears with the `Background` role's alpha, and the desktop backend never requests `glfw.TransparentFramebuffer`. Setting the hint ourselves between GLFW init and window creation works. `glance.Options.Translucent` | quirk 32 |
| Size to content | Yes, in one direction only: a `SetFixedSize(true)` window grows to its content's minimum size on its own, and shrinks only when the program calls `Resize` explicitly | quirk 34 |
| Know the window was resized | No — quirk 14, already recorded. It does not bite here: a glance window is fixed-size and the program is the only thing that resizes it |
| Show the window without taking the focus | **No.** A splash window takes the focus when it is shown, on Plasma 6 (quirk 36). A KWin rule with `acceptfocus=false` stops it | `glance/kwin` |

Two of these decide the design, and you cannot correct either one inside the
process. They are why this page exists before the code does. A third —
translucency — was in that list for the same reason until it was measured
rather than read; see [Opacity, and alpha](#opacity-and-alpha) for what that
cost.

## The window

- One splash window, `SetFixedSize(true)`, `RequestAlwaysOnTop()` called before
  `Show`. `SetMaster()` as usual: closing it ends the program.
- **The desktop moves the window, not the window itself.** Qt has
  `startSystemMove()` and the monitor uses it, which is what makes its
  frameless panel draggable anywhere on its surface. Fyne has no equivalent,
  so a plain drag on a glance window does nothing.

  **A person still moves it: Meta and drag**, which is the compositor's own
  fallback and goes around the client entirely. It works on KDE and on GNOME,
  and it is the answer to give a user who asks. `Options.Decorated` is for a
  desktop that offers no such gesture, and not for these two.

  **On Windows the window moves itself.** There is no Meta-drag there, so a
  frameless glance window hands a primary press anywhere on it to Windows as
  a press on the caption (`WM_NCLBUTTONDOWN`, `HTCAPTION`) -- the system's
  own move loop, which is what `startSystemMove()` is on Qt. The press is
  taken by the window's catcher, which every glance window has
  whether or not it has a menu. Spec 052, `glance/move_windows.go`.

  The move starts at the first movement of a press, not at the press
  (spec 068). A press that does not move is therefore a click, and the panel
  reports it; see [A drawer beside the cards](#a-drawer-beside-the-cards). A
  control placed in a glance window still does not work on any desktop: the
  catcher is above it and receives the click.

  **A drag snaps to the screen's edges on both desktops.** On KDE the
  compositor does it: its border snap zone, 10 px by default, pulls a window
  it is moving onto an edge. Windows' move loop has no such pull, so a glance
  window there answers the loop's `WM_MOVING`. It works out where the pointer
  puts the window (the pointer less the point it was grabbed by; not the
  rectangle Windows proposes, which is built from the last one and made a
  snapped window stick), and pulls that onto an edge of the monitor's work
  area (the taskbar left out) when an edge comes within 10 px of it from
  inside, scaled for the monitor's DPI. Pushed on past an edge, the window
  goes with the pointer: part way off the screen, or on to the next monitor.
  Near a corner it snaps on both axes; anywhere else it follows the pointer
  exactly. Spec 058, `glance/snap_windows.go`.
- **A full-screen window in front can hide it.** `SetHideForFullscreen(true)`
  (spec 059) hides the window while the window in front covers the whole of
  the monitor it is on, taskbar included: a browser after F11 or a web
  player's full-screen button, a game in windowed or borderless full screen.
  The window comes back, without the focus and in the same place, when that
  stops. Covering means containing the monitor's rectangle, not equalling it
  (a full-screen window is often a few pixels larger), by its window
  rectangle or by the frame DWM draws. A maximised window with a titlebar is
  not full screen, even where a hidden taskbar lets it cover the monitor;
  hiding for maximised windows could be a later option. A full-screen window
  on another monitor, this program's own windows, the desktop and the
  taskbar do not count, and two looks in a row (a second at the 500 ms
  interval) are needed either way, so a window passing through full screen
  does not flicker the panel. Hidden and shown by the system
  (`ShowWindowAsync`), not by Fyne, which still counts the window as shown.
  Windows only: on KWin an active full-screen window already covers a
  keep-above one (to be confirmed on a KWin desk).
- **`RequestPosition` does nothing here.** Measured on Plasma 6 on Wayland:
  `desktop.Window.RequestPosition(900, 400)` left the window at the pixel it
  was already on. Fyne's doc comment hedges — the request "may be ignored (for
  example Linux Wayland)" — and on this compositor it is not ignored
  sometimes, it is ignored.
- **A program positions its window by asking the compositor.**
  `kwin.PositionScript` sets `frameGeometry` on a window that is already on
  screen, which is the one route that works: measured, the same window that
  `RequestPosition` could not move went to 900,400. Use it for the screen the
  pointer is on. Every window script takes a `kwin.Target`: the class, and
  the caption when the program has more than one window of that class, which
  on Wayland it does as soon as it has a preferences window, since every
  window of an app carries the app's ID. For putting a window back where it
  was, `kwin.PlaceScript`:
  it places the window if it is there and otherwise the first one of the class
  that appears, loaded and left like the watch script, because a program
  cannot know how long its own window takes to come up (2.15 s, measured, for
  a cold Fyne window) and a script that ran before it found nothing to move.

  A rule's `position` also works and is a different tool: it is applied at the
  window's creation and pins to one screen, so it says "always open here" and
  nothing more.
- **A program cannot read its window position without asking either.** Nothing
  in Fyne exposes it (quirk 33), and on Wayland every move is the compositor's
  — the user's own Meta-drag included — so no event fires that a toolkit can
  see. The monitor found this from the Qt side, where `moveEvent` does not
  fire, and answers it with the scripting API from outside Qt.
  `kwin.ReportGeometryScript` is that round trip: the script reads
  `frameGeometry` and `callDBus`es the four numbers back to a method the
  program exports, which is what makes "reopen where I left it" possible.
- **A splash window takes the focus when it is shown** (quirk 36). A panel that
  a person reads and never touches does not want it, and an indicator that
  took the focus from a game at every key press would be a defect. The KWin
  rule below has `NoFocus` for this.
- The desktop file basename must equal the app ID, as for any window, or
  Wayland cannot match the window to its icon (design-system.md, Platform).
- No menu bar, no tabs, no `CenterOnScreen` after the first run.

## Desktop integration

A glance window needs three things: to stay above other windows, to lose its
border, and to be translucent. The compositor grants all three, and Fyne
reaches only the first two. The rest is specific to the desktop, so it is
behind a build tag, like every other platform difference in this module. See
design-system.md, Platform.

This module already does this. `theme.ApplyCursorTheme` reads the Plasma
`kcminputrc` file directly and does not call `kreadconfig`, because a cursor
theme is not a sufficient reason for a library to start a subprocess. Desktop
integration follows the same rule: read and write the configuration of the
desktop, and use its D-Bus interface where one exists.

**The library never writes the compositor configuration of the user by
itself.** The program offers an installation step, in the same way that it
installs a desktop entry, and the step is reversible. A glance window that
edited `kwinrulesrc` at its first run, with no message, would be a program
that changed the desktop without permission.

### KDE Plasma

Package `glance/kwin` contains this. It comes from `install_kwin_rule.py` and
`kwin_window_position.py` in the monitor, which are the tested versions. The
package writes the rule file. It does not use the Scripting D-Bus API for
position; the text below describes that for the specification that adds it.

**How KWin finds the window.** KWin matches the window class. On Wayland that
is the `app_id`, which Fyne sets from `fyne.CurrentApp().UniqueID()`; the
driver gives it to GLFW as the `WaylandAppID` hint. The unique ID of the
program, the base name of the desktop file and the `wmclass` of the rule are
therefore the same string. The icon rule in design-system.md is this same
rule.

**The rule file** is `~/.config/kwinrulesrc`. It has the shape of an INI file
and **its keys are case sensitive**. A `[General]` section holds `rules=`,
which is a list of section names separated by commas, and `count=`. Each rule
is a numbered section.

To install a rule, find the section whose `wmclass` is that of the program, or
add a new section at the end. Never write the file again from the start,
because it holds every other rule that the user has.

| Key | Value | Effect |
|---|---|---|
| `wmclass` / `wmclassmatch` | the app ID / `1` | exact match |
| `above` / `aboverule` | `true` / `2` | keep above, forced |
| `noborder` / `noborderrule` | `true` / `2` | no titlebar, forced |
| `opacityactive` / `opacityactiverule` | 0–100 / `2` | **this is the translucency**, forced |
| `opacityinactive` / `opacityinactiverule` | 0–100 / `2` | same when unfocused |
| `title` / `titlematch` | the window title / `1` | exact; for a second window of a program whose main window shares the app ID |
| `skiptaskbar`, `skipswitcher`, `skippager` (each with `…rule`) | `true` / `2` | out of the taskbar, the switcher and the pager, forced |
| `acceptfocus` / `acceptfocusrule` | `false` / `2` | never takes the focus, forced |

In the KWin rule vocabulary the `…rule` value is `SetRule`: `1` DontAffect,
`2` Force, `3` Apply — the GUI's "apply initially" — and `4` Remember.

**The opacity is forced, and this was measured rather than reasoned.** This
page said to use "apply initially" so that the user could still change it from
the window menu, and the package wrote `4`, which is Remember and not that.
Neither value applies an opacity: a window under a rule at 100, 95, 80 and
50 % was opaque at every one of them. At `2` the same window tracked the blend
against the desktop behind it exactly, at every percentage. If a reader finds
a rule type that applies the opacity *and* leaves the window menu free, it is
worth having; `3` is not it.

Note what the opacity is applied *to*. It is the whole window, after the
toolkit has drawn it. On an opaque glance window the rule therefore fades the
gaps between the cards as well: at 80 % the space between two cards is 80 % of
the window's background over the wallpaper, not the wallpaper. Only
`Translucent` gives the gaps themselves away. The two compose — a translucent
window under an opacity rule fades its cards and keeps its gaps clear — and
they answer different questions. See [Opacity, and alpha](#opacity-and-alpha).

**`noborder` is necessary, not an additional precaution.** A splash window
sets the GLFW `Decorated` hint to false, and KWin draws a titlebar on it
anyway. The window in the screenshot at the top of this page has no frame only
because the rule is installed.

`above` is close to a duplicate of `RequestAlwaysOnTop`, and it is still worth
setting. The rule continues after a restart of the compositor, and the
documentation of `RequestAlwaysOnTop` warns that the window manager can decide
that other windows stay above yours.

**A `position` rule does place the window, and this package still does not
write one.** On Plasma 6 on Wayland, measured on 2026-09-24, a rule with
`position=500,1300` forced put a splash window at 500,1300. An earlier version
of this page said that the rule moved the window to the origin of a screen;
that was not measured, and it is wrong for this version of KWin. The package
does not write a position, because a position in a rule is fixed to one
screen. An indicator should appear on the screen the pointer is on, and that
is a move the program makes at each show, by the Scripting API below. The
package removes the old `position`, `size` and `screen` keys of a rule it
rewrites, as before.

**Set the position with the Scripting D-Bus API.** `org.kde.KWin` at
`/Scripting` loads a small KWin script in JavaScript, runs it, and unloads it.
The script finds the window by `resourceClass`. It then sets `frameGeometry`
to move the window, or reads `frameGeometry` and reports the value back over
D-Bus. A loaded KWin script runs one time, so each operation is a new cycle of
load, run and unload.

This answers quirk 33. Fyne cannot read the position, and the compositor gives
it to you if you ask in the language of the compositor.

**To apply a rule change**, call `reconfigure` on `org.kde.KWin` at `/KWin`.
The monitor tries `qdbus6`, then `qdbus`, then `dbus-send`, and writes a
warning rather than failing when none of them works. A Go program makes the
call directly.

`github.com/godbus/dbus/v5` is already in the module graph as a dependency of
Fyne, so you can reach the session bus without a new dependency. To make it a
direct dependency of a library package is a decision for the specification
that does it, because Fyne is the only runtime dependency that the core
packages require.

**All of this is optional at run time.** On a machine with no KWin, a glance
window has no frame, stays above other windows, is opaque, and is where the
compositor put it. That is a program that works, and not a program that has
lost a function.

### Other desktops

These are not written yet, and this page does not guess at them. Each desktop
needs the same three answers, from what that desktop offers: how to stay above
other windows, how to lose the border, and how to be translucent.

- **GNOME and Mutter** have no equivalent window rule for the user. The
  correct answer can be that only the part that Fyne supplies is available.
- **Windows** has `SetWindowPos` with `HWND_TOPMOST`, and layered windows with
  `SetLayeredWindowAttributes` for the alpha of a whole window. Both work on an
  HWND, and Fyne gives you no window handle, so to reach them is a separate
  problem.
- **macOS** has `NSWindow.level` and `alphaValue`, and has the same problem.

Until somebody writes and tests each one on that desktop, a glance window there
has only the functions that Fyne supplies.

## A panel that comes and goes

An indicator is a glance window shown for a moment: the volume after a key
press, a switch of output, a mode that changed. `glance.Transient` holds one.
`Show` shows the window and starts a hold, `DefaultHold` of 1.5 s; a `Show`
during the hold restarts it, so changes that arrive close together keep the
window up rather than making it blink. When the hold runs out the window
hides on its own. `Hide` takes it down now. `ShowFor` takes a hold of its
own, for a change worth a longer look than the usual one.

The window cannot fade in or out. Fyne draws no translucent window
(quirk 32), so the contents could fade and the window behind them would
still appear at once as an opaque rectangle. Hold and hide are what there
is.

- **It is a second window.** The program has a main window, so the indicator
  is made with `Options.Secondary`, which leaves it out of the master role:
  closing or hiding it does not end the program.
- **Its rule matches the title.** The main window and the indicator share
  the app ID, so a rule on the app ID alone would strip the main window's
  titlebar too. Give the indicator a `Title` of its own, and give `kwin.Rule`
  the same `Title`. Set `NoBorder`, `AlwaysOnTop`, the three skips and
  `NoFocus`.
- **Move it before it shows.** `Transient.OnShow` runs before the window is
  shown, once for each run. That is the moment to place the window on the
  screen the pointer is on, which on Wayland is the compositor's to do.
- **Draw a snapshot, as a card does.** An indicator draws one value: a
  `Meter` for a level, a `Row` for a state. The program sets the value and
  calls `Show`; the window does not read anything itself.

## Opacity, and alpha

The monitor sets `WA_TranslucentBackground` and offers 100, 95, 90, 80 and
70 %, and the desktop is visible through the panel. This page said for a long
time that Fyne could not draw it and that a program waiting for it would wait
without end. That was wrong, and it was wrong in a way worth recording: the
claim came from reading the driver, not from trying it.

Fyne's GL painter clears each frame with `theme.Color(ColorNameBackground)`,
*including that colour's alpha*. It has always done so. What is missing is the
window: the desktop backends ask for no alpha bits and never set
`glfw.TransparentFramebuffer`, so the alpha has nowhere to land. That hint is
sticky global state and Fyne never calls `glfw.DefaultWindowHints`, so setting
it on the main thread between GLFW's initialisation and the window's creation
is enough, with no fork and no patch. Upstream has the same thing in draft
(fyne#6338), stalled on whether it belongs on `fyne.Window` or on the
`desktop.Window` interface 2.8 introduced.

`glance.Options.Translucent` does this, and `Window.Translucent()` reports
whether it worked. Measured on Plasma 6 on Wayland: the gap between two cards
comes back byte-identical to the desktop pixel behind it, and the cards stay
opaque.

**The hint is a request, and a refusal is worse than not asking.** A window
with an alpha-zero background and no alpha channel clears to *black*, not to
the desktop — measured, not reasoned. Refusal is real: some AMD drivers on
Windows (glfw#2731) and dedicated laptop GPUs (glfw#1288). So the grant is
probed for with a one-pixel throwaway window before the theme commits, and an
opaque window is what a refusal gives.

**Only the `Background` role goes transparent**, through
`theme.WithTransparentBackground`. `OverlayBackground` does not, because it is
the fill of a popup menu, and a glance window whose context menu is invisible
has no interface at all.

There are therefore two separate mechanisms, and they compose:

- **Per-pixel alpha** is the shape: the panel is not drawn and the cards are,
  so the desktop shows between them, which is what the monitor looks like.
- **The opacity of a whole window** is applied over whatever the toolkit drew,
  and there are three ways to set it, which are not interchangeable:

  | | when | where |
  |---|---|---|
  | A KWin rule's `opacityactive` | at the window's creation | Plasma; the rule file has to be written and KWin told to re-read it |
  | `_NET_WM_WINDOW_OPACITY` on the window | live | X11 and XWayland, under any compositing window manager |
  | KWin scripting, `w.opacity` | live | Plasma, on Wayland and on X11 |

  `glance.Window.SetOpacity` writes the property, which is the whole of GLFW's
  own X11 implementation. On Wayland it returns `ErrOpacityNeedsCompositor`,
  because there is no protocol for a client's own opacity — GLFW's Wayland
  backend answers `GLFW_FEATURE_UNAVAILABLE` to the same request — and
  `kwin.OpacityScript` is what to ask the compositor with. Only the live kinds
  can carry the opacity menu the monitor has; a rule cannot change a window
  that is already on screen.

  Measured on Plasma 6, translucency and opacity are independent. Opacity moves
  the card and leaves the gap; translucency moves the gap and leaves the card;
  with both, the gap is the desktop and the card is faded over it.

The design still does not *depend* on either:

- **Contrast separates the cards, not alpha.** The cards of the monitor are
  `rgba(43,43,43,α)` on the desktop, with a thin `rgba(255,255,255,20)` border.
  When the window is opaque, that is a card surface one step from the surface
  of the window, with a thin border. The palette already has these three
  colours: the window is `WindowBG`, the card is `ButtonBG` and the border is
  `Separator`. Reach them through the Fyne roles `Background`, `Button` and
  `Separator`.

  Use `ButtonBG` and not `ViewAltBG`. `ViewAltBG` is the token for alternating
  rows, and in the dark schemes it is *darker* than the window, so a card drawn
  in it disappears into the panel. `Card` draws all of this.
- **A card takes a surface radius and not the control radius of the scheme.**
  The radius token of the palette is for entries and buttons, and it is 2 in
  the Breeze, Oxygen and Adwaita schemes. A card with that radius looks square,
  and none of those desktops draws a square floating panel. `glance.CardRadius`
  is 8, between the 8 that the monitor uses for a section and the 12 it uses
  for the window around them.
- **The panel behind the cards is square.** A round corner on the panel is a
  corner cut out of the window. On an opaque window it shows the window's own
  background and reads as a notch; on a translucent one it shows the desktop,
  which is right, but the window is opaque wherever the hint was refused. A
  square panel is correct in both.
- **No rule may depend on a view through the window.** Do not position, size
  or colour anything on the assumption that the wallpaper is legible behind
  it. This holds with translucency, not despite it: the panel is see-through
  where the cards are not, so nothing may rely on what is behind them. The
  design is a glance window, opaque, at 100 %. Translucency and a lower opacity
  are both the preference of the user, applied above the design.

## The card stack

A card is the unit of a glance window, and it is closer to a section than to a
widget. It is complete in itself, it owns its own timer and its own drawing,
and it declares a small public API instead of exposing its labels.

Each of the three cards in the monitor declares four to six methods. Keep this
shape:

- **Construct** the card with the settings it needs, and with a callback for
  the settings it changes. The card then never learns where the file is.
- **`SetVisible(bool)`** is the switch that the user operates. It is *not* the
  same as availability. Draw a card when the user permits it **and** it has
  something to report.
- **Draw a snapshot** with one method that takes a plain value read somewhere
  else. All parsing is outside the card, and the card holds the interface and
  the state only. The monitor keeps this division so completely that its
  readers run as command-line programs for debugging, such as
  `python3 aio_reader.py --json`. Keep that: a data layer you can run without a
  display is a data layer you can test without one.
- **Apply the style again** when the scheme or the text size changes.

**A card that is hidden costs nothing.** Its timer stops. A glance window on a
machine without the sensor that a card watches must look the same as a window
built without that card.

Each card takes the width of the widest card, and the cards stack from top to
bottom in an order that the program sets. The monitor makes each section take
the full width for a reason it records: without that, the narrow battery card
left a space beside the wider bandwidth card. In a translucent window that
space was a hole in the panel. In an opaque window it is an uneven right edge,
which is the same fault and less visible.

### A panel whose cards change order

`Panel.SetOrder(cards ...)` puts the cards in a new order while the panel is
shown (spec 060): the cards named first, the rest after them in their own
order. Nothing is rebuilt; every card keeps its rows, state and arrangement,
and the window is resized once. A card the panel does not hold, or one named
twice, is `ErrCardOrder`.

### A card whose rows follow what is read

Most cards have rows fixed when they are built: a bandwidth card has a row per
interface the user chose. Some cannot: a machine has one graphics card or two,
a cooler or none, and a source gives a reason for a gap at the first poll or an
hour later. Name those rows with `Row.SetID`, then add and take them out as
what is read changes: `Card.InsertRow(at, row)`, `Card.RemoveRow(id)`,
`Card.RowByID(id)`.

`InsertRow` places among the rows, never under what follows them. A card's
pieces go into one column in the order they were added, so a row *appended*
after a plot lands under the plot. An inserted row goes where the rows are,
and the plot stays at the bottom. That is what lets a card be built without
spare hidden rows kept in reserve for whatever might arrive later.

A row going in or out is a change of shape, like a row shown or hidden: call
the panel's `Resize` after it, in the same call, and never on a timer. A row's
ID is its name within the card, so a row that moves keeps its label column, its
pin (`NewRowWidth`) and its meaning; a consumer that found rows by their
position had to keep the rows in a fixed order to keep those.

### A line per reading

A panel arranges its cards one of three ways, as a setting the user can change
while the window is up (`Panel.SetArrangement`): `Stack`, one card above
another; `Grid`, columns that reflow to the width; and `Lines`, one line per
reading across the whole width (spec 057). `Lines` is the shape of a session
manager's pane and of a terminal's one-line-per-reading layout, so a program
whose terminal draws that can draw it in its window too.

In `Lines` a card leaves out its heading and everything that is not a reading:
a plot, and anything added with `AddObject`. Rows stay as they are. A meter is
one line: its label, a bar taking the slack, its caption and its trailing
value; its stats row is left out. A grid of cells is one cell per line: the
name and the state at the left, the bar, the reading at the right at the
name's size. **The lines of one card share their columns**: the meters of a
card, and the cells of a grid, each take the widest label, caption, state and
reading among them, so every bar starts and ends at the same x and a figure is
in the same place on every line, as it is in a terminal's columns.

The panel hands the arrangement to every card, including one added later, and
resizes the window once, at the switch: a change of arrangement is a change of
shape. Nothing is rebuilt: rows keep their IDs (above) and the consumer's
handles, a value set in one arrangement is the value drawn in the next, and
leaving `Lines` puts back exactly what it hid. A card outside a panel, as in the
gallery, is told directly with `Card.SetArrangement`.

The heading carries `GoneMarker`, so in `Lines` a stale card says it by its
dimmed rows alone.

### A run of rows held to a height

`glance.NewScroller(n)` is a run of rows that is never taller than `n` of them
(spec 086). It is for a list whose length follows what is read and whose
order does not: the VPNs that are up, under a card's interfaces. A card that
grew a line for each would push every card under it down whenever one came
up.

- **Its height is the rows it shows**: `n` rows when it holds more, all of
  them when it holds fewer. A row added past `n` changes nothing outside it,
  so it needs no `Resize`; one added while it holds fewer than `n` is a change
  of shape like any other row.
- **Add it with `Card.Add`**, between what is above and what is below. A plot
  added after it stays under it and does not scroll. Its rows are added with
  its own `AddRow`, `InsertRow`, `RemoveRow` and `RowByID`, which work as the
  card's do.
- **The wheel moves it by whole rows** while the pointer is over it. A notch
  is a row; a touchpad's travel makes a row a quarter of a row's height at a
  time. The bar is the drawer's: in the card's right margin, no width of its
  own, not dragged.
- **A reading set in place does not move it.** A row added or taken away
  leaves the row at the top where it is while that row is still there.
- **A click lands on the row under the pointer** (`Tap.Row`), and a row
  scrolled out of sight is never the one clicked.
- **In `Lines` its rows are lines**, still held to `n`.
- **Not for a list sorted by a reading**: its order moves under the eye. Cut
  that to the height and filter it, as a drawer does (`Drawer.Fit`).

![Two glance cards captured from examples/glance-monitor run with -clock and -tunnels. Above, a card whose heading is a clock, in the bold grey of a title: a clock-face icon and "18:25:04" at the left, where the other cards start their titles, and a calendar icon and "Sat 2026/11/21" at the right, where their figures end. Below, the Bandwidth card twice, before and after two turns of the wheel. Each has its title, "eno2 down" and "eno2 up", then three tunnel rows and a green plot at the bottom. On the left the three rows are wg0, wg1 and wg2, with a short scroll bar in the right margin at the top of its track; on the right, after scrolling, they are wg2, wg3 and wg4, the bar is at the bottom of its track, and the card, the interface rows and the plot have not moved.](img/glance-scroller.png)

### A heading that is the reading

A card whose reading is a line on its own -- a clock -- draws it as its
heading, with no rows under it (spec 086). The heading is where the eye
starts a card, and a line of figures under an empty one would be a title
with nothing in it.

- **`Card.SetTitle(text)` changes the title**, for a title that ticks.
- **`Card.SetTitleEnd(text, icon)` puts a second title at the heading's
  right end**, with an icon before it, in the title's face: the date across
  from the time. The icon is drawn as given, as `SetIcon`'s is.
- **Both are held at the widest they have been.** The title's face is not
  monospace, so `18:01:18` and `11:11:11` are different widths; held, a
  narrower one leaves the card's width alone. A change of face measures them
  again.
- **In `Lines` a card that is only its heading keeps it.** `Lines` leaves
  headings out because rows carry the readings; here the heading is the
  reading, and leaving it out would leave an empty line.
- **`Card.SetTitleSize(name)` draws the heading at a theme size of its own**
  (spec 088): `theme.SizeNameSubHeadingText` for a heading that is read
  from across the room, a clock. The margins and rows keep the ordinary size.
- **A title end stops short of the tuck glyph.** The glyph stands over the
  top card's right end; a card with a title end keeps room after it, in
  every place in the stack, so the date neither hides under the glyph nor
  moves when its card is moved.

### A card that has more to say than it can draw

`Card.SetTip` is what a card says when the pointer rests on it. A glance card
is small on purpose and grows with what it holds, so a section with more to
report than fits has two bad choices: widen the card, and everything beside it
moves; or drop the detail. The note is the third. The card keeps its size and
what did not fit is a hover away.

Use it for detail, never for the reading. A note is not on screen until
somebody hovers, and a panel is read at a glance by somebody who is not
hovering — anything that has to be seen belongs in a row or a cell. The case
it was built for is hayami's peripherals section, which draws two devices and
names the rest in a note rather than growing a cell wider every time a pair of
headphones connects.

An empty note says nothing and leaves the card unchanged, so a note that comes
and goes needs no branch around it. `NewPanel` puts a tip layer in the panel's
content, which is what keeps a note from being drawn as an overlay — an
overlay takes every pointer event in the window while it is up (quirk 26), so
a panel without the layer would stop opening its context menu whenever a note
was showing.

A terminal panel has no pointer and draws no notes. That is the right answer
rather than a gap: the note is what did not fit, and a reader who cannot see
it is no worse off than before there was one.

## Sizing

The window measures its content and takes that size. A fixed-size window in
Fyne grows by itself and becomes smaller only when you ask (quirk 34). After
you hide a card you must therefore call `Resize(content.MinSize())`. This is
the `adjustSize()` that the monitor calls after each change of visibility,
each change of font scale, and the first data of each card.

- **Resize when the cause is complete, and not at the next frame.** The
  sections of the monitor call `updateGeometry()`, then call `adjustSize()` on
  the top-level widget in the same call. They do not wait for a paint. A window
  that resizes one frame late resizes where the reader can see it.
- **Set a minimum width one time.** The monitor uses 260, which "keeps the two
  slot cells wide enough to avoid cutoff names". Without a minimum, a window
  with one card and one short value is very small.
- **Nothing temporary resizes the window.** The rule in design-system.md is
  stricter here, because the thing that moves is the whole panel and not one
  row. A value that arrives must not change the size of the window, which is
  what [Numbers that do not jitter](#numbers-that-do-not-jitter) prevents. Only
  a *card* that appears or disappears may resize the window, and that is a real
  event and not a repaint.
- **A resizable panel keeps a width the user dragged, and a restyle forgets
  it.** `Options.Resizable` lets the user widen the window; the panel remembers
  that width and hands it back on every later resize, because it resizes on
  every reading. **A restyle fits the content and forgets a dragged width.** A
  font or scheme change re-measures everything, and the width the window has
  at that moment is Fyne's own fit to the new face (quirk 34), not anyone's
  choice -- read as one, a wide face followed by a narrow one kept the wide
  window. A drag after the restyle is remembered as before.
- Padding and spacing follow the text size; do not keep them at a fixed number
  of pixels. At a scale of 0.8, a margin set for a scale of 1.0 is too large in
  proportion. The monitor multiplies each margin by the scale, with a small
  minimum so that nothing becomes zero. design-system.md makes the same point
  about the `48` and `18` of the applications, which were set for size 12
  only.
- **A card carries a surface's margin and not the scheme's control padding.**
  `glance.CardPadH`, `CardPadTop` and `CardPadBottom` are the margins inside a
  card, and `CardGap` is the space between one card and the next. Each is a
  factor of the text size, for the reason in the bullet above. The factors give
  15, 8, 10 and 11 px at a 12 px face, which are the monitor's own numbers at
  its 11 px one.

  The scheme's padding token is 3 px in Breeze, and a card padded with it sits
  its rows against its own border. This was the single largest difference
  between a panel drawn by this package and the program the archetype comes
  from, found by screenshotting the two side by side; the radius, the fill and
  the border were already right.
- **The card stack runs to the window's edge.** In the monitor a section is
  flush with the panel and `CardGap` is the only place the background shows. A
  ring of window background around the stack reads as a frame the panel does
  not have.
- **The card's title is drawn in the inactive foreground** (`PlaceHolder`), not
  the full one. It names the section; the readings under it are what the eye is
  meant to land on, and a title at full brightness competes with them. The
  monitor draws it `#aaaaaa` against `#cccccc` rows for the same reason.

## Numbers that do not jitter

This is where the module applies the rule against movement, and it applies it
at the glyph. `glance.Rate`, `Size`, `Percent`, `Quantity` and `Count` do this.
Each one has an empty form of the same width, such as `NoRate` and
`NoPercent`, for a reading that has not arrived.

- **Use monospace for every value that changes.** design-system.md forbids the
  use of a proportional family in place of a monospace face for this reason: a
  place that asks for monospace asks because the alignment is important.
- **Fix the column width for the widest value that can occur, not the value
  you have now.** The monitor draws bandwidth as a number of 5 characters
  aligned right, and a unit aligned left and padded to the longest unit and
  suffix. `999.9 KiB/s` therefore becomes `1.0 MiB/s` and nothing moves. Below
  1 KiB the number is an integer, and above it the number has one decimal.
- **Choose the unit from the size of the value, then pad the result.** Do not
  let the unit set the width. `B`, `KiB`, `MiB`, `GiB` and `TiB` have different
  widths, and the column does not.
- Do the same for temperatures, percentages and durations. Write `53.0 °C` and
  never `53 °C`. A value that sometimes removes its decimal is a value that
  sometimes moves the label beside it.
- Put labels on the left and values on the right, and let the space between
  them take the change in width. See also design-system.md, "An `HBox` hands a
  truncating label its minimum size" (quirk 17), and fix the width.

### A value in parts

A row's value is one reading, painted in one colour, except where it is two.
A bandwidth row shows the download and the upload together, and each has its
own band: coloured by the stronger, a 2 KiB/s download was painted orange
because the upload beside it was 40 MiB/s (hayami spec 031).

- **`glance.Parted(parts...)` is a value in pieces.** Each `glance.Part` has
  its text, its `Status` or an explicit `Colour`, and `Bold`. The row draws
  them end to end in the monospace face, each in its own colour; an Info part
  is the foreground, as an ungraded value is. `Stale` on the reading dims
  every part.
- **The parts are a way of painting the text, not another text.** The
  reading's `Text` is the parts end to end, and the row is measured by it in
  the plain face, so a parted value is the width of the same text unparted
  and a row can switch between the two without moving. Pad each part through
  the formatters, as any value; the whole is then a fixed width because each
  piece is.
- **A part is bold only where the theme has a bold monospace face** (quirk
  35). The design system's mono families keep one advance across weights; a
  family that does not would make a bold part overhang its slot by the
  difference.
- A new reading with as many parts repaints the texts the row has. Nothing is
  laid out unless a part changed width.

### A heading and the lines under it

A list in a drawer that has levels -- a day, the repositories worked in it,
the things worked on in each -- is told apart by weight and indent, not by
more rules (spec 087). `Row.SetLabelBold(true)` draws a heading's label bold,
where the theme has the face. `Row.SetIndent(n)` sets a label in by `n`
steps of `IndentStep` text sizes; the value stays against the right edge, so
figures stay in one column at every level. Both follow the face.

### A pinned label

`glance.NewRowWidth(label, blank, labelWidth)` is a row whose label column is
`labelWidth` px whatever it says. It is for a label that arrives after the card
is drawn: a cooler row relabelled with the device's own name ("Kraken Elite
V2", "i7-13700K") widened its card from 194 to 230 px on one desk (hayami spec
031).

- **It is a pin, not a floor.** A longer label is given the width to draw in
  and clipped there (quirk 39), and `SetLabel` never changes the row's size.
  Truncate a label that can be long with an ellipsis before handing it over;
  a clipped letter reads as a fault.
- `widgets.FixedWidth`, which `NewMeter`'s `labelWidth` uses, is a floor: a
  stack under the label that is as wide as its widest child. That suits
  meters, whose labels are short and fixed; it is not what a name read from a
  device needs.

## Meters

A **meter** is the one shape here that is a bar. It shows a proportion of
something that has a limit: a quota that is used, a budget that is spent, or a
period of time that has passed. `glance.Meter` draws a short label, a caption
with the detail, and a bar whose colour follows how near the value is to the
limit.

- **A reading with no limit is a row and not a meter.** A temperature, a rate
  and a fan speed have nothing to fill, and a bar for one of them invents a
  maximum. This is also why the busy indicator of the design system has no
  value; see design-system.md, Progress and results. A bar that filled at a
  constant rate would invent a number. The number of a quota is real, and that
  is what permits a bar.
- **A quota is one of the few things that has a true threshold**, so its
  colour is a signal and not decoration. A CPU temperature is different,
  because it is high in normal use; see [Colour is the
  legend](#colour-is-the-legend).
- **The caption is not decoration.** A bar reports "most of it". The caption
  reports which period, how much of it, and when it starts again, and that is
  what a person who looks at the panel needs. A meter with no caption is a bar
  that nobody can act on.
- **The caption is a value that changes, and it obeys the width rule.** It sets
  the minimum width of the meter. A caption made with
  `fmt.Sprintf("%.0f%%", pct)` grows from "5%" to "100%", and it takes the
  width of the window with it. Format it with `Percent`, `Quantity` or `Pad`.
- **Padding is not sufficient, because the caption draws in the monospace
  face.** In a proportional face a space is narrower than a digit, so a value
  padded to a fixed number of characters still changes width. This caused a
  test failure after the padding was already correct.
- The bar keeps height and no width, so a meter never decides the width of the
  window. **The caption does.** It is the longest object in the card, so the
  panel takes its width. Keep it to the shape that the monitor uses,
  `4 % · resets in 4h 32m`, and do not write a sentence. A caption that
  explains itself in prose makes every other card in the window wider.
- **When there is more to say than fits that shape, spread it rather than
  lengthening it.** `SetTrailing` puts a value at the right-hand end of the
  header and `SetStats` puts one at each end of a row under the bar, and a row
  with a stretch in the middle is as wide as its two ends rather than as wide
  as everything in it laid end to end. That is how the monitor's own Codex
  section fits three figures and a reset into the width of the longest pair:

  ```
  Codex                      in  4h 59m
  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  limit: 34 %       403.51 / 1200.00
  ```

  A consumer that put the same figures in one caption measured 655 px against
  268 px for the rest of its panel — one meter setting the width of a whole
  window. Both slots are empty by default and both obey the width rule above:
  a trailing value that changes width does not merely move itself, it drags
  the caption opposite it.

## Heat strips

A **heat strip** is many proportions of one kind on one line: a processor's
cores, each one's load (spec 083). `glance.HeatStrip` draws a label and a
cell per value, each coloured from the empty track to the primary by how
full it is.

- **Use it when the question is which of many, not how much of each.** A
  meter per core is a line per core; the strip is one line, read at a
  glance. The figures, where they matter, go elsewhere: a meter for the
  whole.
- **A value that is not there is NaN, and keeps its cell.** An offline core
  is an outlined gap in its place; the cells after it do not move.
- **Its size never changes.** The height is `HeatCellHeight` for any number
  of cells, and it asks for no width beyond its label: the cells share what
  the panel gives them.
- **Cells can be choices** (spec 085). A strip of days a person opens one of
  -- a fortnight's activity, each day's page behind its cell -- gives each
  cell its word underneath (`SetCellLabels`: a day's initial), marks the one
  open (`SetSelected`), and hands the drawer its strips
  (`Drawer.SetCellTapped`), as rows are handed over with `SetRowTapped`. A
  click on a cell is the cell's and reaches nothing else. The labels add one
  line, whatever they say, and marking a cell changes no size.

## Cells

A **cell** is a reading drawn as a block rather than as a line: the name
centred, the reading large and centred beneath it, the state quiet beneath
that. `glance.Cell` is one and `glance.CellGrid` lays several out in columns
that wrap to the width they are given.

- **A reading whose name is worth less than its number is a cell; everything
  else is a row.** A rate, a temperature and a fan speed are two facts of equal
  weight, and a row reads down a column properly. A battery is not: the
  percentage is the reading and the device name is only which battery it
  belongs to.
- **The reading is bold as well as large.** `CellValueScale` says it in size;
  weight says it from further away, which is the distance a battery percentage
  is read from. The name and the state stay regular, so the three pieces read
  in the order they matter. It is set through `themed.bold`, which drops the
  weight where the theme has no bold face for the family: quirk 35 means a
  missing face is a panic in the painter rather than a lighter stroke, and a
  reader may pick any mono family they like.
- **The emphasis is the whole of the difference.** Drawn as a row the figure is
  a small number at the right margin in the same weight as the name, so the eye
  reads the name and then hunts for the figure. Drawn as a cell the figure is
  what it lands on. `CellValueScale` is how much larger it is, and it is a
  factor of the text size rather than a pixel count for the reason the card
  margins are.
- **The state is the third of the block and is not optional.** A panel that
  said what the battery was doing only when it was charging left the ordinary
  case looking exactly like a device nobody had heard from, and a blank third
  of a cell reads as one that has not finished loading. Say "Discharging" as
  readily as "Charging".
- **A cell sizes to its reading and truncates its name into it.** A device name
  is as transient as the device — a mouse waking up, a headset changing what it
  calls itself — and the width rule applies to it as much as to a number. A
  cell that sized to its name would reflow the panel when a peripheral
  connected.
- **Every cell in a grid is the same width**, which is the widest one's. A
  column that fitted its own contents would put the readings at a different
  place on every line, and a column of figures that do not line up is what the
  formatters in [Numbers that do not jitter](#numbers-that-do-not-jitter) exist
  to prevent.
- **How many fit on a line follows the width.** The monitor draws two because
  its panel is 260 px wide and it has four fixed slots; a grid fits what it
  can, which is the same answer at that width and a better one at any other.
- **Or every cell on one line, when the consumer asks** (spec 075).
  `CellGrid.SetOneLine(true)` lays every shown cell on one line whatever the
  width, and the grid asks for that line's width, so the card and the window
  grow wider instead of taller as cells arrive. Which way a card grows is the
  consumer's choice; the default stays "as many as fit". Call `Panel.Resize`
  after the switch, in the same call: the grid cannot see the window, and a
  fixed-size window grows on its own but shrinks only when asked (quirk 34).
  `Lines` wins: in that arrangement a grid is one cell per line either way.
- **A grid goes into a card through `AddObject`**, like a sparkline — and like
  a sparkline the card cannot restyle it, because `AddObject` takes a plain
  canvas object. Call `CellGrid.Restyle` when the scheme or the text size
  changes.
- **A level can have a bar under it.** `Cell.SetBar(fraction, status)` draws
  one under the state, the cell's width and a meter's height, by the meter's
  rules: the fraction is clamped to 0..1, the fill is the status colour (the
  scheme's primary when ungraded), and the empty track is the disabled colour.
  A percentage is a number the eye has to read; a bar is a length it compares
  across a card. `Cell.ClearBar` takes it away, and a new cell has none — which
  is right for a reading that already draws its own level, such as a band of
  segments.
- **The bar's row is reserved whether or not a bar is drawn in it.** A cell is
  the same height with a bar, without one and after `ClearBar`, so a device that
  gains or loses a level does not reflow the card. Every cell pays for the row
  once.
- **A stale reading dims its bar** as it dims its figure, and `Restyle` and
  `SetTheme` recolour it.
- **There is no icon.** The monitor draws a battery glyph beside the
  percentage and it is deliberately not carried: an icon per device type means
  this module knowing what a mouse is, which is an application concept. A
  consumer that wants one puts it in the name.

## A panel's face is its own

A program with a glance panel and a settings window usually wants them to look
different: a panel is read from across a desk and a settings window at arm's
length. `Panel.SetTheme` gives the panel its own scheme, family and size, and
the application keeps the settings window's.

**That way round, and not the other.** The deciding fact is overlays. A dialog,
a dropdown and a context menu are added to the canvas's overlay stack rather
than to a window's content, so `shell.Options.OwnAppearance`, which wraps
content, cannot reach them — see quirk 38. They draw in the application's
theme, whatever it is. A panel has no overlays at all. So the window that has
them keeps the application's theme and everything in it is right, and the panel
is the one that carries something of its own.

- **The panel hands its theme to its cards**, each card to its rows, and to
  every `Piece` it was given. Add a meter or a grid of cells with `Card.Add`
  rather than `Card.AddObject`: an object cannot be asked for its theme, and a
  meter handed over as `meter.Object()` is a plain container by the time the
  card sees it.
- **`AddObject` is still there** for a consumer's own object, which is its own
  to style.
- **A nil theme is the application's**, which is what a panel that has not
  asked for anything else does and has always done.
- **A card is a canvas object, so it repaints when it is told and not before.**
  Every `SetTheme` here restyles, because a `canvas.Text` holds a literal size
  and colour rather than asking the theme when it draws.

## Colour is the legend

- `Status` still names the levels, and colour still comes from the scheme.
- **Give a colour only to a value that has a threshold.** The monitor colours
  the coolant temperature: green below 50 °C, amber to 55 °C, and red above
  that. It does *not* colour the CPU temperature, because a high boost
  temperature is normal, and a colour would make every compilation red. A
  colour that is always present is not a signal.
- Take the thresholds from the hardware and do not use round numbers. The bands
  of the monitor come from one cooler, whose over-temperature alarm operated at
  57.1 °C and cleared near 50 °C. Record beside each threshold where it came
  from.
- **Where a value appears two times, use one colour for both.** The monitor
  paints each sparkline trace and the value in its row in the same colour, and
  supplies no legend. A legend in a window of 260 px is a second copy of the
  row labels.

## Trend plots

A sparkline belongs in a glance window, and it does not belong in an
application window. It is the one thing that a reader takes from a panel they
never click. `glance.Sparkline` draws it.

- **Hold a fixed number of samples and put the newest at the right edge.** The
  monitor holds 60 samples at 5 s, which is a period of 5 minutes.
- **Plot what is legible at 26 px, and not what you measured.** A CPU
  temperature goes to 100 °C during any compilation, and at this height that is
  noise. The monitor plots a mean of the last 60 seconds and says so in its
  text. The useful content is the delay between the traces, which a mean keeps
  and noise hides.
- **Scale each trace to its own range, and tell the reader that the heights do
  not compare.** In one recorded session the CPU moved between 65 °C and 98 °C
  while the coolant moved between 45.8 °C and 46.6 °C, a ratio of about 40 to
  1. On one axis the coolant trace would be 2 px tall. Read the shape from the
  plot and the values from the rows. This is `ScaleEach`, the default.
- **Use one scale when the traces are one quantity and the reader compares
  them.** Bandwidth is the case. Two interfaces at 1 KiB/s and 20 MiB/s drawn
  each to its own range have the same amplitude, and the quiet one looks as
  busy as the loaded one. `SetScale(ScaleShared)` draws every trace against
  one range: zero at the bottom, and the greatest sample of any trace in the
  window at the top. The quiet interface is then a line along the floor, which
  is the truth. The rule of thumb: if the traces have different units, or the
  same unit at different levels that are each normal (coolant and CPU), scale
  each; if a trace's height beside another's is the thing to read, share.
- **Give each trace a minimum range**, which is 5 °C in the monitor. An idle
  line then stays flat, and does not make sensor noise into large movements.
  Under `ScaleShared` the scale is widened to the largest of the traces'
  minimum ranges when the peak is below it, so a window where every link is
  idle does not stretch a few bytes a second into the full height.
- **Move between samples; do not poll faster to look smooth** (spec 070). A
  plot that only moves when a sample arrives jumps a step each time: 4.5 px
  every 2 s at 60 samples in 268 px. Polling faster costs reads and makes the
  data worse (a byte counter read faster than its driver updates it is
  noise). Tell the plot the time between samples with `SetDrift` and give it
  each sample's history with `SetSamples`. A trace that gained one sample
  then moves left at a constant speed until the next is due, and its range
  blends from the old one to the new one over the same time. The plot runs up
  to one interval behind the rows above it, which are where the values are
  read. It redraws `SparklineDriftRate` (10) times a second while it moves,
  from a `fyne.Animation`, so a headless test's drift is in place at once.
  Measured on a 2 s and a 5 s feed:

  | Plot | CPU, one core (i9-14900K) |
  |---|---|
  | Stepping (`Clear`, then `Add` per sample) | 0.42–0.51 % |
  | Drifting at 10 frames a second | 1.45–1.5 % |
  | Drifting at 20 | 2.0 % |
  | Drifting at the display's rate | 4.0 % |

  A 350 ms ease-out slide of one step was also tried: it costs 1.1 % and is
  not seen as motion, because the step is a few pixels. A widget wrapped in
  a struct and put in a window draws once and never again: Fyne finds the
  renderer by the pointer `Refresh` is called on. Put the `*Sparkline`
  itself in the window.
- **Take the colours of traces without a row from the design system.** Where
  a trace has a row whose value is coloured, it takes that colour, as above.
  Where it does not (four bandwidth traces under one card) `SeriesColour(th,
  i)` gives it one. Series 0 is the scheme's link colour. Series 1, 2 and 3
  are the design system's categorical violet, teal and magenta, lighter on a
  dark background and darker on a light one. The fifth wraps to the first.
  The palette cannot supply four: its selection accent is the info colour,
  positive is the good colour, and hover or link equals the accent in six of
  the nine schemes. None of the four is a status hue, so a trace never reads
  as a verdict, and a program that chooses its own colours is the copy the
  library exists to remove. A pair of traces for one thing (an interface's
  down and up) is the colour and `Faded` of it: the same hue at half the
  alpha, so the pair reads as one interface and the secondary line as the
  lesser.

## The context menu is the whole interface

A glance window has no space for controls and no reason to show them. The user
changes each setting seldom and reads it never.

- A secondary tap on the window opens one menu. That menu holds everything the
  program configures: the text size, which card is shown, and what each card
  watches.
- **Put the items in submenus and mark the current value.** The reader examines
  the current setting as often as they change it.
- **A submenu that cannot operate is absent, not disabled.** The monitor
  removes its effect menu when the device has not reported its list of effects,
  because nobody can guess the names, and a grey menu of guesses is worse than
  no menu. This is the one place where the rule "disabled, never hidden" from
  design-system.md does not apply. That rule protects a toolbar whose buttons
  must not move below the pointer, and a menu that is not open has no pointer
  above it.
- Anything that opens over the window calls `widgets.HideTips` first
  (quirk 27), as everywhere else.

The menu holds the settings. It does not hold the detail of a reading: a menu
item cannot say which row the person means. A click on the reading does that,
and the next section is its rule.

## A drawer beside the cards

A card draws one reading on each line. It has no room for the detail of that
reading: the processes that make a bandwidth rate, or a quota with all its
parts. `Card.SetTip` shows a short note on hover, but a note cannot hold a
list that changes or receive a key.

A **drawer** is a surface beside the card stack for that detail (spec 068).
`Panel.Drawer()` returns it. Every panel has one, and it is closed until the
program opens it.

![The glance-monitor example with its drawer open on the right: four cards on the left, and beside them a surface of the same height with the heading "Bandwidth by process", a dimmed "f  filter" line, and a list of process names, each with a rate aligned right in a monospace column and the largest rate at the top.](img/glance-drawer.png)

### One window

- **The drawer is in the same window as the cards.** A second window needs a
  position beside the first, and it must keep that position during a drag.
  On Wayland only the compositor can do that.
- **The drawer has the height of the card stack and never sets it.** The
  window stays the height of its cards. `Drawer.Fit` returns the number of
  lines that fit, and the program draws that number. A list does not scroll.
  A breakdown can: see [Content that scrolls](#content-that-scrolls). In a
  column above or below the cards the drawer has a fixed height of its own
  instead, and still nothing it shows sets the height: see
  [A column above or below](#a-column-above-or-below).
- **The drawer has the surface of a card**: the same fill, border, radius and
  margins, `CardGap` away from the cards. Its width is `DrawerWidthInEms`
  text sizes, in the face of the panel, unless the program sets another.
- **The width is the program's, decided when the drawer is drawn** (spec
  082). `Drawer.SetWidthInEms` sets it for what the drawer is about to show:
  call it before `SetOpen`, or when the person gives an open drawer a new
  subject, and never on a reading, which would resize the window as values
  change. The library does not measure content. Work the width out from
  what the content can be, not from what it is now: the widest value its
  formatters make. Ask `Panel.Room` how wide a drawer the screen still takes
  and open it at most that wide. Drawers of different widths stand side by
  side, and Fill widens each by the same number of pixels.
- **To open or close the drawer is a change of shape**, like a card that
  appears. The panel resizes the window one time, in the same call. A reading
  that changes in the drawer must not resize the window, so format each value
  to a fixed width as in a card.
- **A width that the user dragged is a width of the cards.** The panel keeps
  it when the drawer opens and closes.
- **The cards do not reflow in a window that the compositor put back.** On
  Wayland a compositor answers a change of focus with the last size it knew.
  After the drawer closes, the window can have its open width again for a
  moment. The cards keep their width and their position in that window, and
  the panel asks for its own width again. The program does nothing.

### A click says which reading

A glance window is a window that a person reads. A click is the one
exception, and it has one meaning: the person wants more of this reading.

- `Panel.OnTapped` receives a `Tap` for each primary click on a card. The
  `Tap` names the card, and the row or the meter under the pointer.
- **The library does not decide what a click does.** The convention is: a
  click opens the drawer on that reading, a click on another reading changes
  the subject, and a click on the same reading closes the drawer. The
  glance-monitor example does this.
- **A press that moves is a drag and not a click**, on every desktop
  (quirk 50). On Windows the drag moves the window.
- **Do not open the drawer on hover.** The pointer crosses a panel many times
  a day, and a drawer that opens each time is a fault.
- **Prefer one target for each card.** A card whose rows open different
  details makes the person aim at a panel that they only read, and a click
  on the heading then has no clear meaning. Put the choice in the drawer:
  see [A switch between subjects](#a-switch-between-subjects).

### A switch between subjects

`glance.Switch` is one line in the drawer with a small number of named
choices (spec 069). Use it when one card has more than one detail: the
processes by processor, by graphics card and by memory.

- `Switch.SetChoices` gives the choices. Each `Choice` has an ID, a label
  and a key. `Drawer.SetSwitch` connects the clicks and the keys.
- **A click on a choice selects it, and its key selects it too.** The key
  operates while the drawer is open and no filter is being typed. A filter
  that is being typed receives every key.
- **The selection changes and nothing moves.** Each choice has the width of
  its label in bold, selected or not.
- **The switch does not hold the detail.** `Switch.OnChanged` gives the ID,
  and the program changes the content of the drawer. `Switch.Select` sets
  the selection for the program and does not call `OnChanged`.
- **A switch with fewer than two choices is not drawn** and has no height.
  A program can therefore give every drawer the same switch and set its
  choices at each opening.
- Do not give a choice the key of the filter (`f`). The filter receives its
  key first.
- **A click in the drawer that is not on a choice does nothing.**
  `Panel.OnTapped` reports clicks on cards only.

### Content that scrolls

`Drawer.SetScrolling(true)` lets the content scroll when it is higher than
the cards (spec 069). Use it for a breakdown that a person reads as a whole,
the quotas of each account, and for a list in an order that does not follow
its readings: a host's peers, by name.

- **The drawer still has the height of the cards.** Content that fits looks
  the same with scrolling on and off.
- **Scroll a list whose order stands still; cut one sorted by a reading.**
  A list in an order the person chose, or by name, does not move when its
  readings do, and scrolling it is reading further down. A list sorted by a
  reading reorders under the eye: cut it to the height with `Drawer.Fit` and
  give it a `Filter`. (Spec 086 replaced "do not scroll a list of live
  readings", which consumers had already outgrown.)
- **The wheel scrolls the content** while the pointer is on the drawer. The
  keys Up, Down, Page Up, Page Down, Home and End scroll it while the drawer
  is open and no filter is being typed.
- **The scroll bar is in the right margin and has no width of its own.** A
  person cannot drag it: the catcher receives each press.
- `Drawer.SetContent` and a close move the content back to the top. A piece
  that the program sets in place does not move the content, so a new reading
  leaves the person at the same line.

### A rule between groups

`glance.Rule` is a horizontal line for a card or a drawer. Put it between
groups of readings that are about different things, such as the quotas of
one account and the quotas of the next. Do not put it between rows: a line
below each reading makes a table.

### The position of the cards

A program that saves the position of its panel must save the position of
the cards, not of the window. A drawer on the left moves the corner of the
window by the width that the drawer adds.

- `Panel.CardsSize` is the size of the cards without the drawer, and
  includes a width that the user dragged.
- `Drawer.Reach` is the width that the drawer adds to the window, open or
  not.
- When the width of the window is the width of the cards plus the reach,
  and the drawer is on the left, the cards start `Reach` units to the right
  of the corner. This is true while the drawer is open and also for the
  moment after it closes.
- **Do not use a flag for "the drawer is open".** The window changes its
  geometry some milliseconds after the drawer changes its state, and the
  reports of the compositor can arrive out of order. hayami used a flag and
  saved the corner of the open window as the position of the panel.

### The side

- `Drawer.SetSide` sets `Right` or `Left` and keeps it. A new drawer selects
  the side at each opening instead: the right side when the drawer fits
  there, the left side when it fits only there.
- **The cards do not move on the screen on either side.** On the right the
  window keeps its origin. On the left the window keeps its right edge, so it
  must move as it becomes wider.
- **On Windows the window does both itself.** It reads its position against
  the work area of its monitor, and it moves itself.
- **On Wayland the compositor does both.** A program cannot read the position
  of its window (quirk 33) or move it. On Plasma `kwin.ReportRoomScript`
  reports the room on each side in 1 to 2 ms, and the program gives the
  answer to `Drawer.Choose`. `kwin.HoldRightEdgeScript` keeps the right edge
  while it is loaded, and the program then calls `Drawer.SetEdgeHeld(true)`.
- **A drawer on the right needs a script too, on Plasma 6.8.** Plasma 6.7
  left a window's x alone when the window changed its width, so a right
  drawer grew rightwards by itself. Plasma 6.8 keeps the window's centre,
  and the cards moved left by half of each drawer (#236).
  `kwin.HoldLeftEdgeScript` keeps the left edge.
- **Load the script for the side the drawers are on, and only that one.**
  A script cannot know the side. The right edge's, loaded for a drawer on
  the right, makes that drawer open to the left; the left edge's, loaded
  for a drawer on the left, makes it open over the cards' place.
- **A drawer that cannot open to the left opens on the right.** The other
  result is a set of cards that jumps sideways under the pointer.
- After the compositor moves the window, Fyne has the old pointer position
  (quirk 48). The panel gives Fyne the new position, so the next click is on
  the reading under the pointer.

### A filter from the keyboard

`glance.Filter` is one line in the drawer that makes a list shorter, as the
`f` key does in btop.

- `Drawer.SetFilter` connects the keys of the window to the filter while the
  drawer is open. The filter key (`f` by default) starts the filter. Each
  character makes the list shorter immediately. Backspace removes a
  character, Return keeps the filter, and Escape removes it.
- **The line is always in the drawer**, so a filter that starts or stops
  moves no row. The line shows the key as a hint, then the text with a
  cursor, then the filter that is in effect.
- **The text is a regular expression, and the match ignores case.** Text that
  is not a valid expression is matched as plain text, in the warning colour.
  An expression that is half typed therefore does not empty the list.
- **The filter does not hold the list.** The program calls `Filter.Matches`
  for each name, and draws again when `Filter.OnChanged` runs.
- **The filter is not an entry widget.** The catcher receives every click, so
  a person cannot click into an entry. A focused widget also receives the
  keys of the whole canvas.

### The keyboard goes back

The click that opens the drawer makes the panel the active window. The next
keys go to the panel and not to the program the person was in. A panel must
not keep them.

- **`Drawer.YieldFocus` gives the keyboard back** to the window that had it.
  The drawer calls it when it closes, and the filter calls it at Return and
  at Escape. It acts only when the panel has the keyboard.
- **On Windows the system does it.** The window records the foreground window
  when a click activates it (`WM_MOUSEACTIVATE`), and makes that window the
  foreground window again.
- **On Wayland a client cannot do it.** No request gives the focus to another
  program. A window that is hidden and shown again gets the focus back and
  loses its position (quirk 49). The program gives `Drawer.SetYield` a
  function, and on Plasma that function runs `kwin.YieldFocusScript`, which
  needs 1.3 to 1.5 ms.
- **The Plasma script selects the window below the panel in the stacking
  order.** That is the previous window in almost every case, but the stacking
  order is not the focus history.
- **A panel whose rule refuses the focus cannot have a filter.** With
  `kwin.Rule.NoFocus` the panel is never the active window, and no key
  arrives. A click still opens the drawer.
- On a Wayland desktop that is not Plasma, the panel keeps the keyboard after
  a click.

KWin loads a script only from an absolute path. With a relative path
`loadScript` returns an id, `run` returns true, and the script does not run.

### Several drawers

A panel can have more than one drawer open (spec 079), so that a person can
read two details side by side: the processes by processor time beside the
processes by memory.

- `Panel.AddDrawer` makes another drawer, closed and empty.
  `Panel.Drawer` is still the first, and a program that never calls
  `AddDrawer` has one drawer, as before. `Panel.Drawers` lists them all.
- **The open drawers stand in a row**, in the order they opened: the first
  next to the cards, each later one further out. When a drawer closes, the
  drawers beyond it move in. The cards do not move on the screen.
- **The side is the panel's.** `SetSide`, `SetAuto`, `Choose` and
  `SetEdgeHeld` on any drawer set it for all of them. The side is chosen
  when a drawer opens with none open, and kept while any drawer is open.
- **A drawer must not take the window off the screen.** Ask `Panel.Fits`
  with the room on each side before opening another, or `Panel.FitsHere`
  where the window can read the room itself (Windows). Where nothing can
  read it, hold the row to `glance.DrawersWithoutRoom`. With no drawer open
  the answer is always yes.
- **What happens at the limit is the program's.** `Panel.Outermost` is the
  drawer furthest from the cards. hayami shows the new detail there.
- **Shift is the gesture.** `Tap.Shift` says Shift was held at the click,
  and `Switch.OnShifted` is called for a Shift-click on a choice, without a
  change of the selection. The library decides nothing about either.
- **The keys go to one drawer**: the one that opened or was clicked last.
  When it closes, the keys go to the drawer that opened last of the others.
- **Only the last drawer that closes gives the keyboard back.**
- **Close several with `Panel.CloseDrawers`**, not with `SetOpen(false)` on
  each. One call is one resize. A resize for each, in the same moment, is
  answered by the compositor with the widths in between: on Plasma the
  window stayed as wide as the drawers had made it, with the cards
  stretched across it, and the panel read that width as one the person
  dragged.
- The width of each drawer is `Reach`. A window that is wider than its cards
  by a whole number of `Reach` has that many drawers, and on the left the
  cards start that far from the corner. A filled row (below) is wider than
  that: `Panel.DrawersWidth` is what the open drawers add now, filled or not.

### A full row fills the room

A row at its limit stops short of the screen's edge by up to a drawer.
**`Panel.Fill(left, right)`** widens every open drawer by the same amount
until the window reaches the edge on the drawers' side (spec 080), given the
room as `Fits` takes it; `Panel.FillHere` reads the room itself where it can
(Windows). `Panel.Unfill` puts the drawers back to their own width.

- **Every drawer is the same number of device pixels wide.** The widths are
  worked out in pixels at the window's scale, not in Fyne's units, which at
  a scale of 1.5 round to drawers a pixel apart. The pixels the division
  leaves over, fewer than there are drawers, are padding beyond the
  outermost drawer.
- The cards keep their width and place; the height does not change.
- **A change of the row ends it**: a drawer opening or closing,
  `CloseDrawers`, a new text size, or cards that change width. The row goes
  back to its own widths in the same resize. What a drawer shows does not
  end it, so a program that puts the next detail in the outermost drawer at
  the limit keeps the row filled.
- **`Panel.SetFillable(on, toggle)`** shows a Fill button at the right of
  the outermost open drawer's heading, drawn engaged while filled. The
  program says when, because the program is what asks the compositor
  whether the row is at its limit. Where nothing can read the room there is
  no edge to fill to, and the button should not be offered.

### A column above or below

A panel that runs down one side of the screen has no room beside it. Its
drawers can stand in a column instead (spec 089): **`Below`** the cards, or
**`Above`** them. `Side.Vertical` says which axis a side is on.

- **`Drawer.SetAutoVertical`** chooses above or below by the room on the
  screen at each first opening, as `SetAuto` chooses right or left: below
  when a drawer fits there, above when it fits only there, otherwise the
  side with more room. `Drawer.AutoVertical` tells the two automatic choices
  apart. `SetSide` names any of the four sides and keeps it.
- **The room is a `Room`**: the room to the left, right, above and below the
  window. `Drawer.ChooseIn`, `Panel.FitsIn`, `Panel.RoomIn` and
  `Panel.FillIn` take it. The two-number methods (`Choose`, `Fits`, `Room`,
  `Fill`) are these with the room beside the window only, and mean what they
  did. On Plasma `kwin.ReportRoomAroundScript` reports all four sides; it is
  a script of its own because the method a program exports for
  `ReportRoomScript` takes two numbers.
- **The column is one width.** The window is as wide as the widest of the
  cards and the open drawers, and the cards and every drawer are drawn at
  that width. Closing the widest drawer narrows the window back in the same
  resize. `CardsSize` is still the cards' own size.
- **Each drawer has a fixed height**, `DrawerHeightInEms` text sizes unless
  the program sets another with `Drawer.SetHeightInEms`. The height follows
  the width's rule: it is the program's, set when the drawer opens or is
  given a new subject, never on a reading. `Fit` and `Available` answer for
  it, and a list is cut to it.
- **The cards do not move on the screen.** Below, the window keeps its top
  edge and grows downwards. Above, it keeps its bottom edge, so it moves up
  as it grows. A column wider than the cards widens towards the room beside
  it: rightwards, or leftwards for a panel nearer the screen's right edge.
  On Windows the window reads the room and moves itself. On Plasma the
  program holds a corner while the column is out, in place of the hold-edge
  script: `kwin.HoldCornerScript` above the cards, `kwin.HoldTopCornerScript`
  below them, the right corner for a panel nearer the right edge. It then
  calls `Drawer.SetBottomHeld(true)` for a bottom corner and
  `Drawer.SetEdgeHeld(true)` for a right one. A top corner is needed too:
  Plasma 6.8 keeps a window's centre when its height changes, and a column
  below that closed put the cards half its height lower.
  **A column that cannot grow upwards opens below.**
- **Fill** makes every drawer in the column the same number of device pixels
  taller until the window reaches the top or bottom of the work area, as it
  widens a row.
- **Changing the axis with drawers open** turns the row into a column, or
  back, in one resize; the drawers stay open and a fill ends.
- **Tucking** with a column open takes the corner on the side with less
  room, the screen's edge the panel stands against, as a panel with no
  drawer open does.

### A panel docked in a strip

A panel docked to an edge of the screen has a strip of it to itself, and its
drawers use the whole of it (spec 090). On Windows the library docks the
window too (`Window.Dock`, below). On Wayland docking it is the program's: the
window is a layer surface, which Fyne does not make, and the library lays out
what is in it.

- **`Panel.SetStrip(length)`** says how long the strip is, from the cards'
  start to the far end. The open drawers then reach its end, always and with
  no press, and share it again as one opens, closes or the cards change. Zero
  is a floating panel. Do not offer Fill in a strip.
- **Down a side** (`Below`), each drawer takes an equal part of the height.
  `Drawer.SetShare(false, ems)` gives one a height of its own, for a
  breakdown that is read whole: it takes that, or an equal part where that is
  less, and the others share the rest. `Drawer.ContentHeightInEms` is the
  height that shows all of its content.
- **Never call `SetShare` on a reading.** A list whose lines come and go, sized
  to its content, moves every drawer each time it is read. Give a height of its
  own only to content that keeps its shape.
- **Along the top or bottom** (`Right`), every drawer is wider by the same, as
  Fill makes them, and the panel is no taller than its cards.
- **`FitsIn` and `RoomIn` answer for the strip**, not for the room beyond the
  window, which is nothing once the drawers reach the end.
- **`Window.Dock` docks the window on Windows** (spec 091), and `CanDock` says
  whether this system does. Call it before the window is shown, with the edge,
  a gap and the screen's name. The strip is as deep as the window and follows
  it, the window stays in its corner, and the panel is given the strip's
  length, so do not call `SetStrip` as well; `Docking.OnStrip` is told when it
  changes. `Window.ScreenName` names the screen a window is on. Keep the name,
  and a screen that has been away is docked on again when it returns. A docked
  window does not stay minimised.
- **The compositor scripts need another target on Plasma.** A docked window has no
  caption and KWin gives it the name of the program's file as its class:
  `kwin.Target{Class: name, Untitled: true}`. The scripts that hold an edge or
  a corner are not needed, because the compositor keeps a docked window in its
  corner. `kwin.ReportScreenScript` says which screen a window is on, for a
  program that docks its panel where it already is.

## A panel that tucks into its corner

A glance panel stays on top, and sometimes it is on top of the work. Tucked
(spec 081), the window is a small square with the program's icon at the
cards' bottom corner, and a click on the square brings the panel back.

- **`Panel.SetTuckable(on, asked)`** shows a small glyph over the cards'
  top-right corner while the pointer is over the cards. A click on it calls
  `asked`, which tucks.
- **The corner is the cards' bottom corner on the screen-edge side**: with
  drawers open, the one away from them, and with none, the side with less
  room. `Panel.TuckCorner(left, right)` says which, from the room as `Fits`
  takes it. `Panel.Tuck(corner)` tucks; `Panel.TuckHere` does both where the
  window reads the room itself (Windows).
- **The drawers are hidden, not closed.** They come back with the cards, in
  the same order, showing what they showed. Readings that arrive while
  tucked change the hidden content and do not resize the square.
  `Panel.SetOnTuck` says when the panel tucks and untucks, so a program can
  stop its readings while nothing shows them.
- **The corner is held while the window shrinks and grows.** On Windows the
  window moves itself. On Plasma, load `kwin.HoldCornerScript` for the
  corner in place of the hold-edge script before `Tuck`, put the hold-edge
  script back after `Untuck`, and say so with `Panel.SetCornerHeld`. The
  script holds the bottom edge too, which is why it is not left loaded: a
  card that appears would grow the panel upwards. **A panel whose corner
  nobody holds does not tuck** (`Panel.CanTuck`), because the compositor
  would put the square wherever it chose.
- **The square moves as the panel does**, by Meta-drag on Plasma and by a
  drag on Windows. The panel unfolds from wherever the square is, holding
  the same corner, and is kept inside the work area: a square dragged into
  the far corner of the screen does not unfold off it.
- A width the person dragged survives tucking.

## Degradation

Each card decides what it shows when its source fails, and none of them shows
an error dialog. A glance window never opens a dialog, because it is not the
window that the person was looking at when the failure occurred.

There are five states, and the monitor draws each one differently:

| State | Rendering |
|---|---|
| Source absent (never present) | The card is hidden. The window is smaller. Nothing says so |
| Source present, one metric missing | That row is hidden. The card stays for the rows that have data |
| Source was present and has gone | The card stays, **last values dimmed**, a short marker in its header. Recovery clears the marker |
| Source present, value genuinely unknown | The value renders as a placeholder (`--%`) in the dim colour, which is not the same as a zero |
| Nothing at all available | The card is hidden and the window is unchanged from a build without it |

- **An absent reading is never an alarm.** The monitor says this directly: no
  evidence is not a stopped pump. A drawing that cannot separate "0 RPM" from
  "no reading" will report a failure that did not occur, or hide one that did.
  The note for version 1.17.0 records a power-supply probe accepted as a
  coolant sensor, beside a pump reading of `0` that looked the same as a dead
  pump.
- **Continue to poll after a source goes, but poll slowly.** A daemon that
  starts later must bring its card back without a restart of the program. The
  monitor changes to a probe every 30 s, and returns to 5 s when the source
  answers.
- **A dim value means that the value is old.** Do not use a spinner, a line
  through the text, or an empty space. The question of the reader is whether
  the value is still true, and a dim number answers that and moves nothing.

## Alerting is not the window's job

**A glance window must not be the only place where a failure is visible.** The
cooling alert of the monitor exists because a pump failed with no message. The
CPU dropped to 0.20 GHz at 100 °C while the widget showed a reasonable number,
and nobody was looking at the widget. A notification must not depend on a
person who looks.

- Send a desktop notification through the mechanism of the platform, outside
  the window.
- **Wait before you send.** A state must continue for several polls in
  sequence, which is three polls and approximately 15 s in the monitor. One
  incomplete read then cannot send a notification.
- **Send again slowly, and replace the previous notification instead of adding
  to it.** Send at most one notification every 10 minutes while the condition
  continues.
- **Send one notification when the condition clears.** A condition that cleared
  and did not say so leaves the reader with the last thing you told them.

## Cadence

- Each card owns its timer and its interval. There is no shared tick: a
  bandwidth counter at 2 s and a temperature probe at 5 s share only a window.
- **Do not start a poll while the previous poll is still running.** A slow
  source must not make a queue of its own polls.
- **Give every read outside the process a deadline.** The monitor gives HTTP
  2 s and a subprocess 5 s, because a source that stops would otherwise stop
  the panel. Two programs that used one hidraw node caused stops of several
  seconds.
- The threading rules in design-system.md apply without change. Do the work on
  a goroutine, return to the UI thread with `fyne.Do`, never use
  `fyne.DoAndWait`, and run inline when the window is not on screen.
- Stop the timer of a card that is hidden. Do not let it run and discard the
  result.

## Copy

The voice in design-system.md applies. The small window adds two rules:

- **A label is a noun and not a sentence.** Write `Coolant`, `Fans` and
  `Discharging`. The window has space for the value or for prose, and not for
  both.
- **Write the state and not the mechanism.** Write `Disconnected` and not
  `no BlueZ battery property`. The mechanism belongs in the log.
- A unit is part of the value, and you always show it. A `53` with no unit, in
  a panel that carries temperatures and revolutions for each minute, is a
  number that the reader must identify.

## Testing

Everything in the Testing section of design-system.md applies. There are three
additions:

- **Assert the formatter and not the panel.** A fixed-width numeric format is a
  pure function, and the rule against movement is a property of that function:
  the width of the value is the same for every size of number it can take. That
  is the test, and it does not need a canvas.
- **Write two tests: one for availability and one for visibility.** A card that
  the user hid and a card with no data draw the same way and arrive by
  different paths. One test for both will pass while one of the two paths is
  defective.
- **Test that the window becomes smaller.** Hide a card and assert that the
  window is smaller. That is the test for quirk 34, and it is the failure that
  nobody sees in use: a window that grew and never became smaller looks like a
  fault in the layout and not an absent `Resize`.

## Numbers

These come from `peripheral-battery-monitor` as values to start from. They are
not the values of a Fyne layout that somebody has adjusted. A fixed number of
pixels assumes the base text size. Calculate a height that comes from the
minimum size of a card from the text size of the theme, and do not copy the
number. See design-system.md, Numbers.

| Thing | Value |
|---|---|
| Minimum window width | 260 |
| Text scale steps | 0.8, 1.0, 1.3 (small, medium, large) |
| Card outer margin, horizontal / vertical | 15 / 12, scaled, floors 6 / 5 |
| Card inner spacing | 15, scaled, floor 5 |
| Value / label / status text size | 22 / 11 / 10, times the scale |
| Icon | 24, scaled, floor 14 |
| Sparkline samples / cadence / span | 60 / 5 s / 5 minutes |
| Meter bar height / radius | 8 / 4 |
| Sparkline height | 26 |
| Sparkline drift redraws | 10 a second (`glance.SparklineDriftRate`) |
| Sparkline minimum span per trace | 5 units |
| Faded series alpha | half the primary's |
| Trend smoothing | 60 s trailing mean |
| Fast poll / idle poll | 2 s (counters), 5 s (sensors) / 30 s |
| HTTP read deadline / subprocess deadline | 2 s / 5 s |
| Alert confirm / alert repeat | 3 consecutive polls (~15 s) / 10 minutes |
| Bandwidth numeric column | 5 characters, right aligned, monospace |
| Indicator hold after the last change | 1.5 s (`glance.DefaultHold`) |
| Drawer width | 24 text sizes (`glance.DrawerWidthInEms`) |
| Filter key | `f` (`glance.DefaultFilterKey`) |
