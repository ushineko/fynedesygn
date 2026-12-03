# Spec 091: a glance window docks to an edge of the screen on Windows

**Issue**: [#270](https://github.com/ushineko/fynedesygn/issues/270)

## Status: INCOMPLETE

Built, and checked on one screen. The criterion on a second screen and on a
change of the screens is open.

## Executive Summary

`Window.Dock` docks a glance window to an edge of the screen on Windows, as an
AppBar: maximized windows fit beside it, and its drawers fill the edge. The
window's place is corrected in its own window procedure, so nothing moves it out
of its strip. Elsewhere `Dock` reports false and the window floats. A reviewer
should look first at `appBar.settle` and `appBar.hold` in
`glance/dock_windows.go`.

## Context

hayami docks its panel to an edge of the screen (ushineko/hayami#436, its spec
121). On Plasma the window is a layer surface, which hayami asks its toolkit for,
and spec 090 lays the drawers out. On Windows it has to be an AppBar: registered
with the shell for the window, told the strip at each change of size, and
answering the shell's messages in the window's procedure. This library already
wraps that procedure, for the snap (spec 058) and the focus (spec 068).

A spike on Windows 11 (hayami's spec 121, S3) showed the mechanism works and
found a race: the shell applies the new work area after `ABM_SETPOS` has
returned, and moves windows lying outside it back inside, the AppBar's own with
them. The spike's window ended beside its strip.

## Requirements

- R1 **`Window.Dock(Docking)`**, called before the window is shown, docks it to
  the left, right, top or bottom edge, with a gap from the work area's edge, on a
  named screen. `CanDock` says whether this system docks, and `Dock` reports the
  same.
- R2 **The strip runs the whole edge and is as deep as the window**, with the gap
  where that lies across it, and follows the window's size.
- R3 **The window stands in a corner of the strip**: the top one at the left and
  right, the left one at the top and bottom. It is there whatever moves or
  resizes it, and a window that grows does so away from the corner in one step. A
  drag does not move it.
- R4 **It follows its screen.** A named screen that is not there is the primary
  one until it comes back. The name is the display device's path, which is the
  screen's own when the others change; `Window.ScreenName` gives it.
- R5 **The panel is given the strip's length** (`Panel.SetStrip`), and
  `Docking.OnStrip` is told when it changes.
- R6 **The room a docked window reads takes in its own strip**, which is not in
  the work area.
- R7 **Hidden, it keeps its strip**, so a window hidden for a full-screen one
  (spec 059) does not make maximized windows jump.
- R8 **Closing or killing it gives the strip back.** A new taskbar is registered
  with again.
- R9 A window that is not docked is unchanged, on every platform.

## Acceptance Criteria

- [x] The strip, the corner and the strip's length at each edge with a gap, and a
      window wider than its strip at the right (`TestAWindowStandsInTheCornerOfItsStrip`).
- [x] The named screen while it is there and the primary while it is away
      (`TestTheNamedScreenIsDockedOnAndThePrimaryWhileItIsAway`).
- [x] The room takes in the strip (`TestADockedWindowsStripIsRoomItHas`).
- [x] Where docking is not supported `Dock` is false and the window floats
      (`TestDockingIsRefusedWhereItIsNotSupported`).
- [x] Real window, Windows 11, each edge: the work area ends at the window, the
      window is in its corner when docked, when moved away and when resized, and
      closing it gives the strip back
      (`TestADockedGlanceWindowHoldsItsStripOnWindows`). Falsified by taking out
      the correction of its place.
- [x] The same test, after the message of a new taskbar. Falsified by registering
      again without taking the first registration out.
- [x] Real window, killed: the strip is given back
      (`TestAKilledDockedWindowGivesItsStripBackOnWindows`).
- [x] Through hayami on Windows 11: drawers fill each edge, a gap of 8, and a
      full-screen window hides the panel and leaves the strip (below).
- [ ] Two screens: docked on the secondary one, and on the edge where the two
      meet; the docked screen switched off and on; a change of its resolution.
- [x] `docs/glance.md`, the example (`-dock`, `-gap`) and the README say what it
      does.

## Risks & Assumptions

- **One screen so far.** The second screen and a screen that goes are built from
  the documentation and tested only as geometry.
- **`ABM_ACTIVATE` and `ABM_WINDOWPOSCHANGED` are not sent.** The shell uses them
  to order AppBars that hide themselves, which this one does not.
- **`ABN_FULLSCREENAPP` is not answered.** It is about staying on top, and the
  full-screen watch (spec 059) already decides that from the window in front.
- Rollback: a release that only adds API. A consumer that does not call `Dock`
  is unaffected.

## Alternatives Considered

- Placing the window again on `ABN_POSCHANGED`, as hayami's spec first had it:
  rejected for correcting each move as it is made. The window is then never seen
  outside its strip, and a resize does not need a second move.
- `\\.\DISPLAY1` as the screen's name: rejected. It is an order, and belongs to
  another screen once one has gone.

## Threat model delta

No boundary touched. The messages the window answers can be posted by any program
of the same session at the same integrity level, which can already move the
window; they make it read its own size and ask the shell for its strip.

## Found on the VM

Windows 11, one screen of 3840 by 2160 at 150 %, taskbar at the bottom. The real
hayami panel, with three drawers put back at its start. Device pixels.

| Docked | Panel | Work area |
|---|---|---|
| Right | 3190,0 650x2088 | 0,0-3190,2088 |
| Left | 0,0 650x2088 | 650,0-3840,2088 |
| Top | 0,0 3840x515 | 0,515-3840,2088 |
| Bottom | 0,1573 3840x515 | 0,0-3840,1573 |
| Right, no drawer, gap 8 | 3441,12 399x515 | 0,0-3441,2088 |
| Right, a full-screen window in front | hidden | 0,0-3190,2088 |
| Killed | gone | 0,0-3840,2088 |

**Windows announces a new taskbar when the old one has only changed its scale.**
The shell then still has the AppBar and refuses to register it again. The first
build took that for having none, and stopped following the window. It is taken
out first now.

## E2E Test Plan

1. `glance-monitor -dock right` on Windows with a maximized window: it ends at the
   panel (R2, R3). The same for the other edges, and with `-gap 8`.
2. Drag the panel: it does not move (R3). Press F11 in a browser on its screen
   with `-hide-fullscreen`: the panel hides and no window moves (R7).
3. hayami built on the release, as in its spec 121.

### Prod visibility

A library with no telemetry: checked through its tests, its example and hayami.
