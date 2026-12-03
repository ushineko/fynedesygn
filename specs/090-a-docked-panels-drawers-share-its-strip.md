# Spec 090: a docked panel's drawers share its strip

**Issue**: [#268](https://github.com/ushineko/fynedesygn/issues/268)

## Status: COMPLETE

## Executive Summary

A glance panel that is told the length of the strip it is docked in shares it
among its open drawers: down a side the column reaches the strip's end, and
along the top or bottom the row does. The compositor scripts can target a
window with no caption, which a docked window is, and one more reports which
screen a window is on. A floating panel is unchanged. A reviewer should look
first at `planShare` and `Panel.share` in `glance/strip.go`, and at where
`resize` and `reshape` call it.

## Context

hayami (ushineko/hayami#436, its spec 121) docks its panel to an edge of the
screen on Plasma. The docking itself is a layer surface, made by a fork of
GLFW that hayami alone takes; nothing of it is in this library. What the
library lacks is the layout.

The first build used spec 089's column as it is: each drawer
`DrawerHeightInEms` tall. On the operator's portrait screen over half of the
strip stayed empty, and the process lists had no room for their history. The
operator asked that docked drawers fill the strip, always and without a press
(2026-12-02). `Fill` is not that: it is a press, it ends at every change of
the row, and the program has to ask the compositor for the room each time.

Along the top and bottom the operator asked for the floating panel's own
layout with its row filled. Standing the cards side by side in a given number
of columns was built first and dropped: the columns were uneven.

## Requirements

### The strip

- R1 **`Panel.SetStrip(length)`** gives the panel the length of its strip,
  from the cards' start to the far end, in Fyne's units. Zero, the default, is
  no strip. `Panel.Strip` reads it. Set with drawers open it is one change of
  shape.
- R2 **A column in a strip reaches its end.** A drawer that grows takes an
  equal part of what the others leave. One that does not is its own height, or
  an equal part where that is less. With only drawers of their own height that
  fit, the column ends before the strip does.
- R3 **`Drawer.SetShare(grows, ems)`** says which a drawer is, and its own
  height. A new drawer grows. It follows `SetHeightInEms`'s rule: the
  program's, set when the drawer is given a subject or its content changes
  shape, never on a reading.
- R4 **`Drawer.ContentHeightInEms`** is the height at which a drawer shows all
  of its content, for a program that gives a drawer its content's height.
- R5 **A row in a strip reaches its end**: every drawer wider by the same
  number of device pixels, as `Fill` makes them. `SetShare` has no effect on a
  row.
- R6 **The parts are worked out again at every change** of the cards or the
  drawers, in the same resize, so the panel does not stop short of the strip
  or run past it. They are whole device pixels, drawn as a filled row's are.
  Where the cards leave less than a pixel for each drawer, the drawers are
  their own size.
- R7 **`FitsIn` and `RoomIn` in a strip** do not read the room beyond the
  window, which is nothing once the drawers reach the end. Another drawer fits
  in a column while an equal part for each would still be
  `DrawerHeightInEms`, and in a row while drawers of their own widths would
  leave `DrawerWidthInEms`.

### Plasma scripts

- R8 **`kwin.Target.Untitled`** matches the window of a class that has no
  caption, and not the program's titled windows. A layer surface has no title.
  KWin gives it the name of the program's file as its class, not the app ID it
  was made with (found on Plasma 6.8).
- R9 **`kwin.ReportScreenScript`** reports the connector name of the screen
  the target is on, as one string.

### Everything else is unchanged

- R10 With no strip and no untitled target, every size, script and method is
  what it was. Existing tests pass unchanged.

## Acceptance Criteria

- [x] A column of one and two growing drawers reaches the strip's end in equal
      parts, shares it again as one closes, and leaves the cards' own window
      when the last closes (`TestTheColumnFillsItsStrip`).
- [x] A drawer of its own height takes that and the list the rest; one that
      needs more than its part is held to it; alone, the column ends before
      the strip (`TestAFixedDrawerTakesWhatItNeeds`).
- [x] A row reaches the strip's end at the cards' height, survives a reading's
      resize, and closes to the cards' width (`TestARowFillsItsStrip`).
- [x] `FitsIn` in a strip, column and row (the same tests and
      `TestAnotherDrawerFitsWhileTheStripHasAPartForIt`).
- [x] An untitled target matches only a window with no caption, and the screen
      script reports the output's name (`glance/kwin/dock_test.go`).
- [x] The existing drawer, fill, column and tuck tests pass unchanged (R10).
- [x] Real window on Plasma, through hayami: the panel reaches the end of the
      screen's work area docked right, top and bottom, with one drawer and
      with several (below).
- [x] `docs/glance.md`, the example and the README say what it does.

## Risks & Assumptions

- **The program says how long the strip is.** A length that is stale, after
  the panel moved to another screen, leaves the panel short of the edge or
  past it until the program sets it again. hayami asks the compositor after
  each change of its drawers.
- **`SetShare` from a reading** would move every drawer at each one. hayami's
  first build did this with a list of peers, and the operator saw the heights
  change constantly. The rule is in the doc comment and the guide; the library
  cannot tell a reading from a subject.
- Rollback: a release that adds only API. A consumer that sets no strip is
  unaffected.

## Alternatives Considered

- `Fill` kept on by the program: rejected. It ends at every change of the row,
  so the panel would be resized twice at each opening.
- A number of columns for the cards of a panel along the top or bottom
  (`SetColumns`): built and dropped, for the reason in the Context.

## Threat model delta

No boundary touched. One KWin script is added, loaded by the consuming program
over the session bus as the present ones are.

## Found on the desk

Through hayami, on a second Plasma 6.8.2 desktop with one screen of 2560 by
1440 at a scale of 1.5 and a top bar of 46 units. Geometry from KWin.

| Docked | Drawers | Panel |
|---|---|---|
| Right | none | 2320,46 240x508 |
| Right | one, then three | 2199,46 361x1394, to the bottom of the screen |
| Right | closed again | 2320,46 240x508 |
| Top | one, then three | 0,46 2560x508, the whole width |
| Bottom | one | 0,932 2560x508 |

On the operator's portrait screen, 1440 by 2560, a row of three docked at the
top was 1440 by 624.

## E2E Test Plan

1. `go run ./examples/glance-monitor -drawer below -strip 1000`, and click
   the cards: the column reaches 1000 units at each opening (R2, R6).
2. The same with `-drawer right -strip 1400`: the row does (R5).
3. hayami built on the release, docked right and top, as in hayami spec 121.

### Prod visibility

A library with no telemetry: checked through its tests, its example and
hayami.
