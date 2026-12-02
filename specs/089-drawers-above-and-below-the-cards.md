# Spec 089: drawers above and below the cards

**Issue**: [#266](https://github.com/ushineko/fynedesygn/issues/266)

## Status: COMPLETE

## Executive Summary

A panel's drawers can stand in a column below or above the cards, chosen by
the room above and below, as wide as the widest drawer and each its own fixed
height; Fill reaches the top or bottom of the work area. The row beside the
cards and its methods are unchanged. Tried through hayami on Plasma 6.8 and
Windows 11, which found that a column must hold a corner, not an edge: Plasma
keeps a window's centre as its height changes, and a column at the right edge
widens leftwards. A reviewer should look first at `drawerLayout.column` and
`Panel.shift` in `glance/drawer.go`, and `holdCornerScript` in
`glance/kwin/corner.go`.

## Context

A glance panel's drawers open beside the card stack, on the right or the left
(`Side`, spec 068), in a row (spec 079), each as wide as it wants (spec 082),
and Fill widens the row to the screen's edge (spec 080). The window is the
height of its cards, and a drawer never sets it.

hayami (ushineko/hayami#435, hayami spec 120) wants a panel that is a strip
down one side of the screen. Its drawers open in a column under the cards, or
over them when the panel sits at the bottom of the screen, and the direction
is chosen by the room above and below, as the beside sides are chosen by the
room to the left and right. The same shape is what a docked panel needs
(hayami#436).

Decided with hayami's operator (2026-12-01):

- **One column.** The window is as wide as the widest of the cards and the
  open drawers, and the cards and every drawer are drawn at that width.
- **A drawer has a fixed height of its own** in the column, so a reading never
  resizes the window.
- The setting offers both autos (beside and above/below); the library gives
  both.

The present code is written along one axis: `drawerLayout`, `drawersExtra`,
`shift`, `moveWindowBy`, `repoint`, `planFill`, the put-back handling of
`putBack` and `sameWidth`, `roomBeside` and `kwin.ReportRoomScript` are all
about widths and x. This spec adds the vertical axis beside them and leaves
the horizontal path as it is.

## Requirements

### Sides and the axis

- R1 **`Side` gains `Below` and `Above`.** `Right` and `Left` are beside
  sides (the horizontal axis) and `Below` and `Above` are vertical ones.
  `Side.Vertical() bool` reports which.
- R2 **Two automatic choices.** `Drawer.SetAuto()` keeps its meaning: the
  side is chosen beside the cards. `Drawer.SetAutoVertical()` chooses below or
  above instead. `Drawer.Auto()` is true for both, and
  `Drawer.AutoVertical()` tells them apart. `SetSide` names any of the four
  sides and keeps it.
- R3 **`Room`** is a struct of the room between the window and each edge of
  its screen's work area: `Left`, `Right`, `Above`, `Below`, in Fyne's units.
  Where nothing can read it the methods that read it themselves (`RoomHere`)
  say so with `known`, as now. New methods take it:
  `Drawer.ChooseIn(Room)`, `Panel.FitsIn(Room)`, `Panel.RoomIn(Room)` and
  `Panel.FillIn(Room)`. The two-number methods (`Choose`, `Fits`, `Room`,
  `Fill`) stay and mean the beside sides, so a program written for them is
  unchanged.
- R4 **The vertical auto choice**, at the first drawer's opening: below if a
  drawer of `DrawerHeightInEms` fits there, above if it fits only there,
  otherwise the side with more room. A column that is open keeps its side,
  as a row does.
- R5 **Above needs the bottom edge held.** The window grows upwards, so the
  cards stay where they are on the screen. On Windows the window moves itself
  (`selfMoving`). Elsewhere the program says the compositor holds the edge
  (`Drawer.SetBottomHeld`, as `SetEdgeHeld` for the right edge). **A column
  that cannot grow upwards opens below**, as a row that cannot grow leftwards
  opens on the right.

### The column

- R6 **Drawers stand one under another**, the first next to the cards and
  each later one beyond it, with the panel's gap between each pair: below the
  cards for `Below`, above them for `Above`.
- R7 **Width.** In the column the window's width is the largest of the cards'
  own width (`CardsSize`, a width the person dragged included) and each open
  drawer's `SetWidthInEms` width. The cards and each drawer are laid out at
  that width. Closing the widest drawer narrows the window back, in the same
  change of shape. `CardsSize` still reports the cards' own size, so a
  program that remembers its place is unaffected. **The column widens
  towards the room beside it**: rightwards, or leftwards for a panel nearer
  the screen's right edge, so the cards' far edge stays where it is. On
  Windows the window reads the room and moves itself; elsewhere it widens
  leftwards while the program says the right edge is held (`SetEdgeHeld`,
  which keeps its meaning for a row).
- R8 **Height.** A drawer in the column is `DrawerHeightInEms` text sizes
  tall (proposed: 20; tuned on the desk with hayami and recorded here), set
  per drawer with `Drawer.SetHeightInEms` under the same rules as
  `SetWidthInEms`: the program's, set when the drawer opens or is given a new
  subject, never by a reading. `Available` and `Fit` answer for that height.
- R9 **A change of shape is one resize**, as now: opening, closing,
  `CloseDrawers`, a change of width or height. For `Above` the window's origin
  moves up by what the column adds and down by what it loses, and the pointer
  is told (`repoint`, quirk 48) as it is for a left row.
- R10 **The window grows by height in the column** as a row grows it by
  width: the cards' height plus the column's. Cards appearing or disappearing
  change the window's height as now, and the column stays under or over
  them.

### Fits, Room and Fill

- R11 `FitsIn` is true with none open, and otherwise whether the column's
  side has `DrawerHeightInEms` and a gap to spare. `RoomIn` is that room in
  text sizes. On the vertical axis these answer for height.
- R12 `FillIn` heightens every open drawer in the column by the same whole
  number of device pixels until the window reaches the edge of the work area
  on the column's side, with any remainder going to the outermost drawer.
  This is spec 080's plan on the other axis; `planFill` is shared, not
  copied. `Unfill`, `Filled`, `SetFillable` and the end of a fill on any
  change are as now.
- R13 `RoomHere`, `FitsHere` and `FillHere` read all four sides on Windows
  (the monitor's work area, as `roomBeside` reads two now).

### Changing side

- R14 `SetSide` between axes with drawers open closes nothing: the window
  changes shape once, from the row to the column or back. A fill ends.

### Tucking

- R15 Tucking (spec 081) is unchanged for a row: a tucked panel shows no
  drawers, and `TuckCorner` takes the corner away from a row that is open. A
  column has no side away from it across the screen, so with a column open
  the corner is the one a panel with none open takes: the side with less
  room, the screen's edge the panel stands against.

### Plasma scripts

- R16 **`kwin.ReportRoomAroundScript`** reports four ints: the room to the
  left, right, above and below, in the compositor's logical pixels. It is a
  separate script, because the D-Bus method a program exports for
  `ReportRoomScript` takes two ints and changing it would break that program.
- R17 **A column holds a corner of the window on Plasma**, in place of the
  hold-edge script: above the cards a bottom corner, with
  `kwin.HoldCornerScript` (spec 081), which keeps it with the put-back undo of
  spec 071 and #236; below them a top corner, with
  `kwin.HoldTopCornerScript`, the same script with the top edge held. The
  right corner for a panel nearer the screen's right edge, the left one
  otherwise. The program says which with `SetBottomHeld` and `SetEdgeHeld`.
  A top corner is needed because Plasma 6.8 keeps a window's centre when its
  height changes, as it does for its width (found on the desk, below).

### Documentation and the example

- R18 `docs/glance.md`'s "A drawer beside the cards" section describes the
  column and the two autos. The rule that a drawer never sets the window's
  height is restated: it holds on the beside sides, and a vertical drawer sets
  height only through its own fixed height.
- R19 The glance-monitor example takes a flag for the vertical sides so the
  column can be tried without hayami.

## Acceptance Criteria

- [x] `Side.Vertical`, `SetAutoVertical`, `AutoVertical` and `SetSide` with
      `Below`/`Above`: unit tests, including that `SetAuto` still chooses
      beside.
- [x] `ChooseIn` picks below, then above, then the roomier side (R4); a
      column that is open keeps its side; `Above` without the bottom edge held
      opens below (R5), settled at the opening and not at the choice, so a
      program can hold the edge between the two. Unit tests.
- [x] Layout tests with a panel built headless: a column of one, two and
      three drawers below and above, at the stated positions and sizes (R6,
      R8, R10); the window as wide as the widest drawer and the cards at that
      width, narrowing when it closes (R7).
- [x] Every change of shape in the column is exactly one window resize (R9),
      counted with the test window.
- [x] `FitsIn` and `RoomIn` on both axes (R11); `FillIn` on a column, below
      and above, reaching the edge with every drawer the same height and
      `Unfill` putting the window back (R12). `planFill` is the one spec 080
      tests at fractional scales.
- [x] Changing the side between axes with drawers open is one resize, and
      the drawers stay open (R14).
- [x] With `Right` and `Left` the existing drawer, fill and tuck tests pass
      unchanged (R3, R15).
- [x] `ReportRoomAroundScript` and `HoldTopCornerScript` are covered by the
      script tests, quoting included, and `ReportRoomScript` and
      `HoldCornerScript` are unchanged in what they hold (R16, R17).
- [x] Real window on Plasma, through hayami: a column below and above, at
      both edges of the screen; the window's place the same before and after
      opening drawers and closing them; the first build, which held an edge
      and not a corner, is the falsification (below).
- [x] Real window on Windows 11 (VM), through hayami: the same for `Above`
      with the window moving itself, and a column of four filled to the top;
      the column widened leftwards at the right edge, which only the room on
      four sides (`roomAround`) can have told it.
- [x] `docs/glance.md` and the example updated (R18, R19).

## Risks & Assumptions

- **The put-back problems on the width axis** (spec 079, #238: a compositor
  answering a resize with a stale size, and pixels lost to rounding) are
  assumed to have height twins. The width code's fixes (`putBack`,
  `sameWidth`, `pixelsMoved`) are made per axis only where the desk shows the
  same fault on height, and each such finding is recorded under "Found on the
  desk".
- **A column of wide drawers** makes the cards as wide as the widest list.
  hayami spec 120 accepted this and names its fallback.
- `DrawerHeightInEms` of 20 is a starting value.
- The real-window checks run through hayami, which builds on the Fyne fork
  (`github.com/ushineko/fyne`). This module's own `go.mod` requires upstream
  Fyne. The fork is what the panel ships on, so a behaviour found only on
  the fork is recorded as such.
- Rollback: a release that adds only API. A consumer that does not ask for a
  vertical side gets the present behaviour; reverting the release is safe for
  any consumer that has not adopted the new names.

## Threat model delta

No boundary touched. Two KWin scripts are added and loaded the way the
present ones are, by the consuming program over the session bus.

## Found on the desk

Through hayami (its spec 120), on a second Plasma 6.8.2 desktop with one
screen of 2560 by 1440 at a scale of 1.5, built on the Fyne fork's
v2.9.0-ushineko.5. Geometry read with `kdotool getwindowgeometry`, pictures
with `spectacle`, clicks with `ydotool`.

- **Plasma 6.8 keeps a window's centre when its height changes.** The first
  build held the left edge for a column below, as for a row on the right.
  A column opened at the top of the screen looked right only because the work
  area stopped the window going higher; closing it put the window at y 150.7
  from 46, half the column's 209 lower. `HoldTopCornerScript` was written
  for it (R17), and with it the window stayed at (40, 46) through two
  openings and closings.
- **A column wider than the cards, on a panel against the right edge**, was
  pushed left by the corner script's hold inside the work area, and the
  left corner it held kept it there: closed, the panel stood at x 2198.7 and
  not 2320. The column now widens towards the room (R7) with the right corner
  held, and the panel came back to (2320, 932) after a column of four above
  it, Fill and Unfill, and a column below it at the top of the screen.
- **`ChooseIn` settled `possible` at the choice**, so on Plasma, where the
  program loads the corner script after choosing, a column never opened
  above. It is now settled at the opening, as `Choose` leaves it.
- A drawer showing a process list for 18 seconds, a reading every few,
  left the window at 361.3 by 717.3 throughout.
- No put-back on the height axis was seen (Risks): no window came back at a
  height it had just left.
- **On Windows 11**, through hayami at 150 %, the window moved itself for
  a column above at the bottom right (3470,1524 to 3296,1210 and back), filled
  a column of four to the top of the screen and put it back, and kept
  100,100 for a column below at the top left.
- **A click with the pointer already over a panel that has just started is
  not seen** until the pointer moves: Fyne has had no motion event. Not this
  spec's, and how a panel started under a still pointer has always been.
