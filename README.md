# fynedesygn

[![Go Reference](https://pkg.go.dev/badge/github.com/ushineko/fynedesygn.svg)](https://pkg.go.dev/github.com/ushineko/fynedesygn)

**Version**: 0.1.130

A design system and wrapper library for building desktop user interfaces with
[Fyne](https://fyne.io) in Go. It is the maintained home of the Fyne design
system that [angou](https://github.com/ushineko/angou),
[nmsbonker](https://github.com/ushineko/nmsbonker) and
[clockwork-orange](https://github.com/ushineko/clockwork-orange) carried as
hand-synced copies.

## Contents

- [What is in it](#what-is-in-it)
- [Screenshots](#screenshots)
- [Examples](#examples)
- [Used by](#used-by)
- [Status](#status)
- [Using it](#using-it)
- [Tutorial](#tutorial)
- [Documentation](#documentation)
- [Development](#development)
- [Licence](#licence)
- [Changelog](#changelog)

## What is in it

| Package | Purpose |
|---|---|
| [`fynedesygn`](https://pkg.go.dev/github.com/ushineko/fynedesygn) | Shared vocabulary: `Status`; the embedded README. |
| [`theme`](https://pkg.go.dev/github.com/ushineko/fynedesygn/theme) | Nine colour schemes (Breeze Dark and Light, Oxygen Dark, Adwaita Dark and Light, Windows Dark and Light, macOS Dark and Light), a `fyne.Theme` that applies them, system font discovery, appearance preferences, interface scale, the Linux cursor-theme fix. |
| [`widgets`](https://pkg.go.dev/github.com/ushineko/fynedesygn/widgets) | The small shared primitives: headings, cards, fact rows, status text and markers, fixed-size wrappers, human-readable sizes and ages. |
| [`table`](https://pkg.go.dev/github.com/ushineko/fynedesygn/table) | A read-only detail table with one status per row and measured column widths. |
| [`logpane`](https://pkg.go.dev/github.com/ushineko/fynedesygn/logpane) | A mutex-guarded log model and a fixed-height monospace pane drawn on a timer with follow-tail, Copy and Clear. |
| [`forms`](https://pkg.go.dev/github.com/ushineko/fynedesygn/forms) | A form whose widgets are held apart from the section (Set never fires the change hook, so Revert reverts), the slider-and-entry pair that commits once per gesture, validated numeric entries. |
| [`markdown`](https://pkg.go.dev/github.com/ushineko/fynedesygn/markdown) | A Markdown document pane that renders per block near the viewport, draws code blocks and pipe tables itself, resolves images from an `fs.FS`, and shows pre-rendered mermaid diagrams; `Section` for a document page. |
| [`mermaid`](https://pkg.go.dev/github.com/ushineko/fynedesygn/mermaid) | Hash-keyed lookup of pre-rendered diagram PNGs (light and dark), the widget that draws them, and the `mmdc` renderer and checker behind `go generate`. |
| [`dialogs`](https://pkg.go.dev/github.com/ushineko/fynedesygn/dialogs) | Destructive confirmation, prompt and detail dialogs, file and folder choosers that do not crash, the desktop opener, and a yes-or-no question a worker goroutine can ask. |
| [`imagecache`](https://pkg.go.dev/github.com/ushineko/fynedesygn/imagecache) | A bounded, shared cache of decoded images, so a section rebuilt on every visit does not decode its pictures again. Least-recently-used eviction by decoded bytes. |
| [`profiling`](https://pkg.go.dev/github.com/ushineko/fynedesygn/profiling) | An opt-in pprof endpoint bound to loopback whatever address it is given, and a soft memory ceiling that defers to `GOMEMLIMIT`. See [Performance](docs/performance.md). |
| [`settings`](https://pkg.go.dev/github.com/ushineko/fynedesygn/settings) | A program's settings in one file the user can read: one section per top-level key, each decoded into the caller's own type, written a second after the last change. The file extension chooses the format. |
| [`settings/yamlcodec`](https://pkg.go.dev/github.com/ushineko/fynedesygn/settings/yamlcodec) | YAML for `.yaml` and `.yml`, imported for its effect so a program that writes JSON carries no YAML parser. |
| [`shell`](https://pkg.go.dev/github.com/ushineko/fynedesygn/shell) | The window skeleton: header, section nav and navigation groups, `Tabs` (a section made of sections), content pane, status bar, busy indicator, banners, `Perform`, section lifecycle, plus the standard Appearance and About sections. |
| [`glance`](https://pkg.go.dev/github.com/ushineko/fynedesygn/glance) | The other window archetype: a frameless, always-on-top status panel sized to its content, with cards that hide when their source is silent, fixed-width value formatting, a sparkline and a quota meter, and a drawer beside the cards for the detail of a reading, with a filter typed from the keyboard. |
| [`glance/kwin`](https://pkg.go.dev/github.com/ushineko/fynedesygn/glance/kwin) | The KDE Plasma window rule a glance window needs — above, no border, and the opacity Fyne cannot draw itself — and the KWin scripts for what only the compositor can do: place the window, report where it is, hold its right edge, and give the keyboard back. |
| [`dragout`](https://pkg.go.dev/github.com/ushineko/fynedesygn/dragout) | A wrapper that drags files out of the window into another program — a file manager, a browser's upload field — through the platform's own drag. Wayland and X11; Windows and macOS report it unsupported for now. |
| [`steps`](https://pkg.go.dev/github.com/ushineko/fynedesygn/steps) | The step list a job shows beside its log, updated in place. |
| [`wizard`](https://pkg.go.dev/github.com/ushineko/fynedesygn/wizard) | The third window archetype: pages in a fixed order with Back, Next and Cancel, Next held until a page is valid, a progress page that is the point of no return, and a message line and fixed-width buttons so nothing moves. Standard pages for welcome, licence, directory, options, summary, progress and finish. `RunConfirm` is the smaller shape beside it: one question, the job, the result, for an uninstaller. |
| [`fynetest`](https://pkg.go.dev/github.com/ushineko/fynedesygn/fynetest) | Headless test helpers: tree walking, finders, text extraction, scrollable detection. |
| [`cmd/fynedesygn-gallery`](https://pkg.go.dev/github.com/ushineko/fynedesygn/cmd/fynedesygn-gallery) | The reference program. Every component in every scheme, with `--section` and `--scheme` for screenshots. |
| [`cmd/fynedesygn-mermaid`](https://pkg.go.dev/github.com/ushineko/fynedesygn/cmd/fynedesygn-mermaid) | The `go generate` helper that renders missing diagrams; `-check` in CI fails on stale ones. |
| [`docs`](https://pkg.go.dev/github.com/ushineko/fynedesygn/docs) | The documents in `docs/` and their diagrams, embedded for the gallery. |
| [`internal/glfwwin`](https://pkg.go.dev/github.com/ushineko/fynedesygn/internal/glfwwin) | The GLFW window behind a Fyne window, read where Fyne does not hand it out; shared by `widgets` and `dragout`. Not importable from outside the module. |
| `examples/` | Small programs, one per UI pattern; see [Examples](#examples). |
| `tools/` | The screenshot harness for KDE/Wayland. |

The rules the components follow are in
[docs/design-system.md](docs/design-system.md) for application windows,
[docs/glance.md](docs/glance.md) for glance windows and
[docs/wizard.md](docs/wizard.md) for wizard windows.

## Screenshots

Captured from the gallery in Breeze Dark by `make screenshots`; refresh them
with the same command and check the alt text still matches.

![The Shell section of the gallery: a card with three job buttons, a card with four banner buttons, and a grid of six colour swatches for the active scheme's roles, with the section list on the left and a status bar showing the job state at the bottom.](docs/img/gallery-shell.png)

![The Widgets section: the shared vocabulary drawn one primitive at a time, each captioned with its Go name, including a card of fact rows with status markers and a danger action row.](docs/img/gallery-widgets.png)

![The Table section: a detail table with rows coloured by status, a second table with a 64 px thumbnail column, and three sort header buttons.](docs/img/gallery-table.png)

![The Documents section: docs/markdown.md rendered in the window, with a flowchart of the rendering pipeline drawn from a pre-rendered PNG and a code panel that wraps.](docs/img/gallery-documents.png)

![The Forms section: a form with Save and Revert, a slider with its entry beside it, and a validated numeric field.](docs/img/gallery-forms.png)

![The Appearance section: pickers for the colour scheme, fonts, text size and interface scale over a live sample of regular, bold, monospace and status-coloured text.](docs/img/gallery-appearance.png)

![The Dialogs section: buttons that open a destructive confirmation, a prompt and a detail dialog, each captioned with the call that raises it.](docs/img/gallery-dialogs.png)

![The Log section: a monospace log pane under a divider, with Start, Stop, Copy and Clear affixed above it so they keep their place however far the log is scrolled.](docs/img/gallery-log.png)

![The Fonts section: the system font families the scanner found, each drawn in its own face, with the separate monospace picker beside them.](docs/img/gallery-fonts.png)

![The About section: the program's name and version over a column of notes and a table of facts, the standard shape every program gets from shell.AboutSection.](docs/img/gallery-about.png)

![The Glance section: the always-on-top panel vocabulary drawn at the width a real glance window uses, each piece captioned with its Go name — a live card, a card of four peripheral cells with a bar under each battery level — green, green and red — and none under the keyboard that has no reading, a card whose source has gone with its header marked "(unavailable)" and its values dimmed, a card with a two-trace sparkline under its rows, a bare sparkline of two interfaces' down and up rates on one shared scale, one interface in the scheme's link blue and the other in violet, each with its upload a faded copy of it and the quieter interface a low line along the floor, a card of four quota meters whose bars run green, green, amber and red as they approach their limits, a column of rows in four states, and each value formatter shown at three magnitudes in a monospace column.](docs/img/gallery-glance.png)

![The Wizard section: a heading and a paragraph saying what the third window archetype is, a highlighted "Open a sample wizard" button beside "Open one whose job fails" and "Open a confirm window", a Pages card listing the seven standard pages by Go name, wizard.Welcome to wizard.Finish, each with one line on what it is built from, and a "One question" card with wizard.RunConfirm and wizard.ConfirmStep.](docs/img/gallery-wizard.png)

![The Tabs section: one entry in the navigation and a strip of three buttons above the content — Economy, highlighted, then Movement and Ships — with the Economy page drawn beneath, a heading and one line saying what shell.Tabs is.](docs/img/gallery-tabs.png)

## Examples

Each example is a complete program with a headless test, in `examples/`, on
`shell.Run` unless noted. Build them all with `make build-examples`.

| Example | Pattern |
|---|---|
| `master-detail` | A table with one status per row, a detail card for the selected row, Refresh through `Perform`, a count in the status bar, and the loaded-flag pattern. |
| `settings` | A `forms.Form` over a JSON file, saved a second after the last change through `forms.Saver`, with Revert and the standard Appearance section. |
| `transfer` | A job that measures, run through `PerformCancellable`, giving the busy popup a real value with `BusyProgress`: the bar fills with the bytes copied. |
| `job-runner` | A `steps.List` beside a `logpane.Pane`, a job run through `PerformCancellable` that advances steps and logs, and one banner for the result. |
| `document-viewer` | `markdown.Section` over an embedded guide with a mermaid diagram rendered by `go generate`. |
| `glance-monitor` | Not a shell program: a `glance` panel of four cards — peripherals, bandwidth, a two-trace sparkline over thermals, and two quota meters — with a context menu for its settings, a drawer of processes that a click on a card opens and `f` filters, with a switch between the thermal card's two lists and a scrolling drawer of quotas on the usage card, and the KDE window rule offered behind `-kwin`. `-clock` adds a card whose heading is a clock, `-tunnels` a run of rows that scrolls in the bandwidth card, and `-strip` lays the drawers out as a docked panel's. |
| `installer-wizard` | Not a shell program: a `wizard` through every standard page, installing nothing, with a fake job slow enough to cancel and `-fail` to make it fail at its third step. |

The `transfer` example, mid-copy: the busy popup with a real value, in the dark and the light scheme.

![The transfer example in Breeze Dark with the busy popup over a dimmed window: the text Copying 9 of 64 MiB, a progress bar filled to 14 percent with the percentage on it, and a Cancel button.](docs/img/transfer-busy-progress-dark.png)

![The transfer example in Breeze Light with the busy popup over a dimmed window: the text Copying 6 of 64 MiB, a progress bar filled to 9 percent, and a Cancel button.](docs/img/transfer-busy-progress-light.png)

## Used by

Eight programs, all by the same author and all public. The first three
carried this design system as hand-synced copies before it was extracted,
and are the reason it exists; the others were built on the library.

| Project | What it is | Role here |
|---|---|---|
| [clockwork-orange](https://github.com/ushineko/clockwork-orange) | Cross-platform wallpaper manager (KDE Plasma 6, Windows 10/11, macOS) | First adopter. The extraction was driven by its port, and it is the widest user of the shell |
| [nmsbonker](https://github.com/ushineko/nmsbonker) | No Man's Sky trainer and mod editor | Second adopter. `steps`, the log pane and the cancellable busy popup came from it |
| [angou](https://github.com/ushineko/angou) | Encryption tool for secrets | The origin. The rationale comments in `docs/design-system.md` are transcribed from its `internal/gui` |
| [terrariabonker](https://github.com/ushineko/terrariabonker) | Live-memory trainer for Terraria | Built on the library rather than migrated to it. Reported the table resize cost (spec 015) and asked for hover tips (spec 010) |
| [hayami](https://github.com/ushineko/hayami) | Glance panel for Linux: peripheral batteries, bandwidth, cooler thermals, Claude Code and Codex usage, on the desktop and in a terminal | The `glance` package exists for it (specs 016, 017, 038–048, 051): the frameless always-on-top window, cards, rows in coloured parts with pinned labels, cells with bars, meters, the shared-scale sparkline and series colours, and the restyle fix. Also `settings`, `markdown` and `glance/kwin` |
| [hotaru](https://github.com/ushineko/hotaru) | RGB lighting and AIO cooler control for Linux, with a live dashboard on the cooler's LCD | Drove `settings` (spec 011) and the shell's program-settings, section-arrival and affixed-controls work (specs 019–028); uses `steps`, `logpane` and `dialogs` |
| [ototo](https://github.com/ushineko/ototo) | Audio-output switcher that lives in the tray and follows the best connected output | A shell-and-widgets consumer; spec 035 came from it |
| [fynstall](https://github.com/ushineko/fynstall) | Installer framework for Go and Fyne programs: one self-contained installer per target, a wizard from the desktop or a CLI from a terminal | The `wizard` package exists for it (spec 061) |

A component is done when one of these can delete its copy, which is why their
feedback has its own specs (006, 007) rather than being folded into the
features it changed.

Versions are deliberately not listed: they move independently and nothing here
can check them. `go.mod` in each repository is the answer.

## Status

Pre-release. The module is `v0.x` and the API changes as the three consuming
programs adopt it. Nothing here is stable until `v1.0.0`.

## Using it

```
go get github.com/ushineko/fynedesygn@latest
```

The library pins `fyne.io/fyne/v2 v2.8.3-0.20261103091334-b655332b73c2`, a commit on
Fyne's `develop` branch: it carries a font-cache fix (fyne-io/fyne#6555) that
no tagged release has yet. It moves to the first tag that does. Building a Fyne program needs CGO
and, on Linux, the OpenGL and X11 or Wayland development headers. Running this
module's tests does not: they use the Fyne test driver.

The API reference is on
[pkg.go.dev](https://pkg.go.dev/github.com/ushineko/fynedesygn), and every
package in the table above links to its own page there.

## Tutorial

The whole of a program is a `shell.Options` and a call to `shell.Run`. This is
[`examples/document-viewer/main.go`](examples/document-viewer/main.go) in full
— forty-four lines, built by `make build-examples` and covered by a headless
test, so it is a thing that runs rather than a thing that reads well.

**A window is a list of sections.**

```go
func main() { shell.Run(options()) }
```

`Run` builds the window, restores the appearance the user chose last time, and
blocks until it closes. Everything a program decides, it decides in the
`Options` it hands over.

```go
func options() shell.Options {
	guide, _ := content.ReadFile("guide.md")
	opts := markdown.Options{FS: content, Diagrams: mermaid.NewSet(content, "diagrams")}
	return shell.Options{
		AppID: "io.ushineko.fynedesygn.example.docviewer",
		Name:  "document-viewer",
		Sections: []shell.Section{
			markdown.Section("Guide", fynetheme.DocumentIcon, string(guide), opts, func(*shell.Shell) fyne.CanvasObject {
				return widgets.Heading("Guide", "An embedded document with a diagram rendered at development time.")
			}),
			shell.AboutSection(shell.About{
				Name: "document-viewer", Version: "example",
				Blurb: "One of the fynedesygn examples.",
				Facts: []shell.Fact{{Label: "Document", Value: "guide.md, embedded"}},
			}),
		},
	}
}
```

**`AppID` and `Name`** are the desktop identity: the settings file's location,
the window title, the icon a desktop entry matches.

**`Sections`** is the navigation. Each one is a title, an icon and a function
that builds its content, and the shell draws the chrome around them — header,
navigation, status bar, banners. A section is rebuilt when something it
watches changes, so it is a *function of state* rather than a widget tree
somebody mutates; see [Design system](docs/design-system.md).

**Two of those sections here are free.** `markdown.Section` is a whole page
from a Markdown string, and `shell.AboutSection` is the About page every
program has. Writing a section of your own means implementing `shell.Section`,
which is a `Title`, an `Icon` and a `Build`.

**Work that takes time does not go in `Build`.** It goes through
`Shell.Perform`, which runs it off the UI thread, shows the busy indicator and
reports failure as a banner:

```go
sh.Perform("loading", func(ctx context.Context) error {
	rows, err := fetch(ctx)
	if err != nil {
		return err
	}
	onScreen(func() { section.rows = rows; sh.Invalidate() })
	return nil
})
```

Nothing that draws may be called from inside that function — Fyne is
single-threaded for anything touching the screen — so results are handed back
with `fyne.Do`. That rule, and what happens when it is broken, is in
[Fyne quirks](docs/fyne-quirks.md).

From here, the [Examples](#examples) are one per pattern: a table with a
detail pane, a settings form, a job with a log, and a frameless status panel.

## Documentation

- [Design system](docs/design-system.md): the layout rules and policies for
  application windows.
- [Performance](docs/performance.md): how to measure, how to read a Go heap
  profile, and what costs in a Fyne program. Read it before optimising
  anything: three readings of clockwork-orange's source gave three answers and
  one of them was wrong, where the profile took a minute.
- [Glance windows](docs/glance.md): the rules for frameless, always-on-top
  status panels, and the desktop integration they need.
- [Wizard windows](docs/wizard.md): the rules for a window that goes through
  pages in order, such as an installer.
- [Rendering Markdown](docs/markdown.md).
- [Mermaid diagrams](docs/mermaid.md).
- [Fyne quirks](docs/fyne-quirks.md): what the module works around and the
  canary test for each.
- [How this is written](docs/style.md): the plain technical English these
  documents use, and what a test checks.

## Development

```
make setup     # install the pinned linter
make test      # headless, race detector
make lint
make gallery   # build the reference program for this machine
make generate  # render missing mermaid diagrams (needs mmdc)
make check-diagrams
make build-examples
make screenshots  # refresh docs/img from the gallery (KDE/Wayland)
make coverage
make vuln      # govulncheck, before every tagged release
```

Releasing: date the changelog's `Unreleased` heading, set the **Version** line
to match, run `make vuln`, land that commit on `main`, then push the tag and
publish a GitHub Release whose notes are that changelog entry. The steps are in
`.claude/CLAUDE.md`.

Work is specified in `specs/` and follows the conventions in
`.claude/CLAUDE.md`.

## Licence

MIT. See [LICENSE](LICENSE).

## Changelog

### 0.1.130 (2026-12-19)

- **Fixed**: a sparkline, a meter's bar or a heat strip's cells shown again
  after a while hidden draw at their size, not at none
  ([#272](https://github.com/ushineko/fynedesygn/issues/272)). Fyne drops the
  renderer of a widget not drawn for a minute and makes a new one when the
  widget is shown, without laying it out again at the size it already had. The
  renderers kept a copy of their size from `Layout`, so the new one drew at
  zero: in hayami, a drawer's plot stayed blank until the program restarted.
  They now refresh at the widget's own size.

### 0.1.129 (2026-12-03)

- **Added**: a glance window docks to an edge of the screen on Windows
  (spec 091, [#270](https://github.com/ushineko/fynedesygn/issues/270)).
  `Window.Dock` takes the edge, a gap and a screen: maximized windows fit
  beside the window and make room as it grows, its drawers fill the edge, and
  nothing moves it out of its corner. It goes to the primary screen while its
  own is away, and returns with it. `CanDock` says whether this system docks,
  and `Window.ScreenName` names the screen a window is on.
  `examples/glance-monitor` takes `-dock` and `-gap`. Elsewhere `Dock` reports
  false, and a window that is not docked is unchanged. For hayami's docked
  panel.

### 0.1.128 (2026-12-02)

- **Added**: a docked panel's drawers share its strip (spec 090,
  [#268](https://github.com/ushineko/fynedesygn/issues/268)).
  `Panel.SetStrip` gives the length of the strip a panel is docked in, and the
  open drawers reach its end: a column in equal parts, a row each wider by the
  same. `Drawer.SetShare` gives a drawer that is read whole a height of its
  own, and `Drawer.ContentHeightInEms` is its content's. `kwin.Target` gains
  `Untitled`, for a layer surface, which has no caption, and
  `kwin.ReportScreenScript` reports the screen a window is on.
  `examples/glance-monitor` takes `-strip`. A floating panel is unchanged. For
  hayami's docked panel.

### 0.1.127 (2026-12-01)

- **Added**: drawers in a column above or below the cards (spec 089,
  [#266](https://github.com/ushineko/fynedesygn/issues/266)). `Side` gains
  `Below` and `Above`; `Drawer.SetAutoVertical` chooses between them by the
  room on the screen, and `ChooseIn`, `FitsIn`, `RoomIn` and `FillIn` take a
  `Room` of all four sides. The column is as wide as its widest drawer and
  widens towards the room beside it, each drawer a fixed height
  (`DrawerHeightInEms`, `Drawer.SetHeightInEms`); the cards stay in place, the
  window moving itself on Windows and a corner held on Plasma
  (`kwin.HoldCornerScript` above, the new `kwin.HoldTopCornerScript` below,
  with `Drawer.SetBottomHeld` and `SetEdgeHeld`). `kwin.ReportRoomAroundScript`
  reports the four sides, and `Drawer.Margins` gives a drawer's side margins.
  The row beside the cards and its methods are unchanged. For hayami's
  side-of-the-screen panel.

### 0.1.126 (2026-11-22)

- **Added**: a card's heading can be drawn at a theme size of its own, and a
  title end stops short of the tuck glyph (spec 088,
  [#263](https://github.com/ushineko/fynedesygn/issues/263)).
  `Card.SetTitleSize(theme.SizeNameSubHeadingText)` draws both titles and
  their icons larger, the rows and margins unchanged; a card with a title
  end keeps room after it so the date is not drawn under the glyph. For
  hayami's clock.

### 0.1.125 (2026-11-21)

- **Added**: a row's label can be bold and indented (spec 087,
  [#258](https://github.com/ushineko/fynedesygn/issues/258)).
  `Row.SetLabelBold` draws it bold where the theme has the face, and
  `Row.SetIndent` sets it in by steps of `IndentStep` text sizes with the
  value still against the right edge. For hayami's Development drawer.
- **Fixed**: `Drawer.Available`, and so `Drawer.Fit`, measured the heading
  by its title and not by its buttons, which are taller; a list fitted beside
  a Fill or Kill button was a few pixels too long and scrolled the drawer.

### 0.1.124 (2026-11-21)

- **Added**: a run of rows in a card held to a height, and a heading with a
  title at each end (spec 086,
  [#255](https://github.com/ushineko/fynedesygn/issues/255)).
  `glance.NewScroller(n)` shows at most `n` rows, and the wheel moves it a
  row at a time with the bar in the card's right margin; what is added after
  it, a plot, stays put. `Card.SetTitle` changes a title and
  `Card.SetTitleEnd` puts a second one, with its icon, at the heading's right
  end; both are held at the widest they have been, and a card that is only
  its heading keeps it in `Lines`. For hayami's VPN rows and its clock.
  `examples/glance-monitor` takes `-clock` and `-tunnels`.
- **Change**: `docs/glance.md` no longer forbids scrolling inside a glance
  window. The window still does not scroll; a run of rows or a drawer may,
  within a height that does not change. A list sorted by a reading is still
  cut and filtered rather than scrolled.

### 0.1.123 (2026-11-19)

- **Added**: a heat strip's cells can be choices (spec 085,
  [#252](https://github.com/ushineko/fynedesygn/issues/252)).
  `HeatStrip.SetCellLabels` draws a word under each cell, `SetSelected` marks
  one, `CellAt` finds the cell under a position, and
  `Drawer.SetCellTapped` says which cell of which strip was clicked. For
  hayami's two weeks of repository activity, a day per cell.

### 0.1.122 (2026-11-18)

- **Fix**: `forms.Entry` can be made before there is an app (spec 084,
  [#248](https://github.com/ushineko/fynedesygn/issues/248)). It set its
  placeholder with `SetPlaceHolder`, which measures the text, so a
  `wizard.Form` page with an entry crashed before its window. A test makes
  every `forms` field and every `wizard` page with no app.

### 0.1.121 (2026-11-15)

- **Added**: `glance.HeatStrip`, a row of cells each coloured by how full it
  is, for many proportions of one kind on one line: a processor's cores
  (spec 083, #246). A NaN keeps its cell empty in place, and the strip's
  size never changes with its values.

### 0.1.120 (2026-11-15)

- **Added**: a drawer as wide as what it shows (`Drawer.SetWidthInEms`,
  `WidthInEms`, `Panel.Room`, `RoomHere`; spec 082, #244). The program sets
  the width when the drawer opens or is given a new subject; drawers of
  different widths stand side by side, and Fill widens each by the same
  number of pixels. A drawer whose width is never set is the 32 ems it was.

### 0.1.119 (2026-11-14)

- **Added**: a full row of drawers fills the room left beside it
  (`Panel.Fill`, `FillHere`, `Unfill`, `SetFillable`, `DrawersWidth`;
  spec 080, #240). Every drawer is the same whole number of device pixels wide,
  and what the division leaves over is padding beyond the outermost.
- **Added**: a glance panel tucks into a square with the program's icon at
  the cards' bottom corner (`Panel.Tuck`, `TuckCorner`, `TuckHere`,
  `Untuck`, `SetTuckable`, `SetOnTuck`, `SetCornerHeld`;
  `kwin.HoldCornerScript`; spec 081, #241). The drawers are hidden, not
  closed; the square moves as the panel does and unfolds inside the work
  area.

### 0.1.118 (2026-11-14)

- **Fixed**: on Windows, a panel with drawers on the left moved a pixel to the
  left each time several drawers closed at once (#238). The window was moved
  by each drawer's width rounded on its own, and sized by the whole width
  rounded up; at 150 % a drawer 493.5 pixels wide moved it 494 at each
  opening and `CloseDrawers` moved it back by 987 for two. The window now
  moves by the difference of its widths as Fyne makes them.

### 0.1.117 (2026-11-14)

- **Fixed**: a drawer on the right moved the cards left by half its width at
  each opening on Plasma 6.8 (#236), as a left one did before 0.1.104 (#213).
  Plasma 6.8 keeps a window's centre when it changes its width, and only the
  left side had a script holding an edge. `kwin.HoldLeftEdgeScript` keeps the
  left edge for drawers on the right, with the put-back guard of 0.1.116; a
  program loads it, or `HoldRightEdgeScript`, for the side its drawers are on.

### 0.1.116 (2026-11-14)

- **Fixed**: closing several drawers left the window as wide as they had made
  it, with the cards stretched across it, on Plasma (spec 079). Closing each
  with `SetOpen(false)` resized the window once per drawer in the same moment,
  and the compositor's answers were read as a width the person dragged.
  `Panel.CloseDrawers` closes them all in one resize.
- **Fixed**: `kwin.HoldRightEdgeScript` let KWin put a left drawer's window
  back at its old x after the edge had been held, which moved the cards
  sideways by the width that had closed. KWin answers a change of focus with
  the geometry it knew, and when that crosses a resize it can restore the x
  and keep the new width, a change the script passed by because the width
  had not changed. For 250 ms after a hold it now puts such a change back on
  the edge it held; a drag is never undone.

### 0.1.115 (2026-11-14)

- **Added**: several drawers beside the cards, spec 079 (#233).
  `Panel.AddDrawer` makes another; open drawers stand in a row, the first
  opened next to the cards, and the cards do not move on the screen.
  `Panel.Fits` and `Panel.FitsHere` say whether one more fits beside the
  window, `glance.DrawersWithoutRoom` caps the row where the room cannot be
  read, and `Panel.Outermost` is the drawer furthest out. `Tap.Shift` and
  `Switch.OnShifted` report a Shift-click. The side is now the panel's: any
  drawer's `SetSide` sets it for all. The keys go to the drawer opened or
  clicked last. A program that never calls `AddDrawer` sees no change.
  hayami needed it to show several details at once (hayami#320).

### 0.1.114 (2026-11-12)

- **Added**: `Shell.BusyProgress(fraction, caption)` gives the busy popup a real
  value for a job that knows how far along it is, spec 078 (#230). The bar still
  has no value by default and nothing changes for a caller that does not use it.
  A fraction below zero returns the bar with no end; `BusyWhat` and `BusyReason`
  keep naming the operation. New example: `examples/transfer`. clockwork-orange
  needed it for a model download that takes minutes (clockwork-orange#60).

### 0.1.113 (2026-11-03)

- **Fixed**: `widgets.ThemeOverride` applies its theme again at every
  `Refresh`, as Fyne's own override does (spec 077, #228). 0.1.111 applied
  it only when told to, which stopped a font leak and lost the theme instead.
  Fyne's cache takes a widget out of its override when it expires the
  widget's renderer, and a widget that came back drew in the application's
  theme: jira-viewer showed rows of a Carlito table in the interface font. An
  `OwnAppearance` shell and a themed `glance.Panel` were open to the same.
  The leak is avoided by keeping overrides out of anything refreshed often;
  see quirk 51 and `docs/performance.md`.

### 0.1.112 (2026-11-03)

- **Fixed**: `PlainRow` and `FactRow` no longer shape their values again
  through harfbuzz at every layout (Fyne quirk 30). Each row cuts its own
  value to its width with an ellipsis, and measures only when the width
  changes. Resizing 24 rows costs 0.13 ms instead of 2.3 ms
  (`widgets.BenchmarkRowsResize`), and in nmsbonker a window drag spent half
  its CPU on this before. Rows look the same, and a row's minimum width is
  still zero.

### 0.1.111 (2026-11-03)

- **Changed**: Fyne is pinned to `develop` at `b655332`
  (`v2.8.3-0.20261103091334-b655332b73c2`) for its shared parsed fonts
  (fyne-io/fyne#6555), which cut the memory a theme override leaks by about
  twelve times (spec 076). Quirk 6 is fixed there: a Markdown code block is no
  longer drawn in a scroller. `CodePanel` stays, because it wraps code rather
  than letting it run past the pane.
- **Added**: `widgets.ThemeOverride`, a theme override that does not apply its
  theme again at every refresh (spec 076, quirk 51). Each time Fyne's
  `container.ThemeOverride` applies its theme it makes a new scope, and Fyne
  keeps that scope's fonts for the life of the program. Refreshing any
  container around the override is enough to make one. Call `Reapply` after
  adding to the content.
- **Fixed**: an `OwnAppearance` shell and a `glance.Panel` with a theme of its
  own no longer leak fonts each time they are refreshed. Both now use
  `widgets.ThemeOverride`.
- **Fixed**: a Markdown link no longer leaks fonts each time it is drawn. A
  link was a Fyne Hyperlink inside a theme override that removed its inner
  padding (quirk 47). Every block the pane rendered and every document built
  made new links, and each override kept its own fonts. A link is now drawn
  by a widget whose box is its text's box, with no override. It takes the
  click, the hover underline and the pointing hand as before. It no longer
  takes keyboard focus.

### 0.1.110 (2026-11-03)

- **Fixed**: a long `FactRow` value no longer sets the window's minimum width.
  It is cut with an ellipsis, as `PlainRow` already did. A row now takes the
  width its container gives it, so one laid out by its own minimum, in an
  `HBox` or an unsized dialog, shows less of its value than it did. nmsbonker
  found this when a compiler's stack trace on one row pushed the window past
  the screen.

### 0.1.109 (2026-11-02)

- No changes from 0.1.108. Tagged by mistake from `main` before the fix above
  had merged. The Go checksum database has recorded it, so the tag stays.

### 0.1.108 (2026-10-31)

- **Added**: `CellGrid.SetOneLine` lays every shown cell on one line, whatever
  the width, and asks for that line's width, so a card of cells can grow wider
  instead of taller (spec 075, #222). Off by default. `Lines` still draws one
  cell per line.

### 0.1.107 (2026-10-20)

- **Fixed**: `glance/kwin` no longer deletes the user's other window rules on
  Plasma 6.8 (spec 074, #219). KWin 6.8 lists rules in `Order` and takes a
  `rules=` it finds as the only rules to keep; `Install` wrote `rules=1` into
  such a file, over whatever rule was `[1]`, and on the next reconfigure KWin
  deleted every other rule. Two programs using the package overwrote each
  other's rule in turn. The rule list is now read from and written to the
  format the file is in, a new rule is numbered past every group in the file,
  a stray `rules=` in a 6.8 file is folded into `Order`, and `NoBorder` is
  written and read as `decorationpolicy=none` there. `Lookup` finds a rule
  after KWin 6.8 has rewritten the file, so a settings switch no longer
  unticks itself.

### 0.1.106 (2026-10-19)

- **New**: `theme.FirstDrawable` answers with a glyph the theme's face can
  actually draw, from an ordered list of candidates, and `BackGlyphs` and
  `ForwardGlyphs` are the standard lists for pointing back and on (spec 073,
  #217). A program that picks a character and hopes gets this wrong: U+2190
  drew as a missing-glyph box in Adwaita Sans, the triangle chosen to fix it
  drew as a box on Windows, and in fact **neither** Fyne's bundled face nor
  Adwaita Sans has that triangle -- the Linux desk drew it only because the
  platform substituted another font. The face is asked instead of a desk.

### 0.1.105 (2026-10-19)

- **New**: a drawer can be worked and not only read (spec 072, #215). Its
  heading takes a row of buttons (`Drawer.SetButtons`, `DrawerSpec`) and one
  at the left for a way back (`SetLeadButton`); a spec's `Words` hold a
  button at the width of the widest word it will carry, and `Active` draws
  an engaged toggle filled rather than outlined. `SetRowTapped` reports a
  primary click on a named row, which nothing could do: `Panel.OnTapped` is
  about cards and a click in the drawer was the switch's or nothing.
  `SetHighlight` and `Row.SetHovered` light the row under the pointer --
  the library had no notion of a pointer that was not clicking -- and every
  row carries its ground, so turning the hover on does not change a row's
  height. `SetOffset` puts a rebuilt drawer back where it was scrolled to,
  which `Offset()` could only read: a breakdown whose shape changes as rows
  come and go was dragged to its top on nearly every reading.
- **Changed**: `DrawerWidthInEms` is 32, was 24. A drawer holding a name
  column and two figures had no room for a hostname at 24.
- **Changed**: `Row.Object()` is a stack whose first child is the ground a
  hover is drawn on, not the label column. Nothing in the library indexes
  into it -- `Visible`, `MinSize` and `Hide` only -- but a caller reaching
  into a row's tree by position would be affected.

### 0.1.104 (2026-10-17)

- **Fixed**: a drawer on the left opens and closes with the cards in place
  on Plasma 6.8 (spec 071, #213). KWin 6.8 moves a window's x when the
  client widens it, and `kwin.HoldRightEdgeScript` acted only on a change
  where x had not moved, so it never acted there and the cards moved by half
  the drawer's width. The script now holds the edge whatever x the
  compositor chose, and compares widths and places within half a pixel: its
  own move reports a width a few ulps off, which compared exactly undid the
  move inside its own handler.

### 0.1.103 (2026-10-16)

- **New**: a glance sparkline can drift between samples instead of jumping a
  step when one arrives (spec 070, #211). `Sparkline.SetDrift(every)` says
  how long the program waits between samples, and `Sparkline.SetSamples`
  replaces traces from the program's own history in one refresh. A trace
  that gained one sample moves into place at a constant speed over `every`,
  and its range blends from the old one to the new one. It redraws 10 times
  a second while moving (`SparklineDriftRate`), about one percentage point
  of one core over a stepping plot on an i9-14900K. Off by default.
  `Sparkline.Drift` reads the interval back.
- **Change**: a sparkline's points are spaced by its capacity, not by the
  number of samples it holds, so a plot that is filling grows from the right
  edge instead of re-spacing every point on every sample.

### 0.1.102 (2026-10-16)

- **New**: `dialogs.PromptSized` is `Prompt` at a size the caller chooses
  (#210). `Prompt`'s own 620x340 fits the shape it was named for — a heading
  and one or two fields — and a prompt whose body is a *list* is a different
  shape that could not say so: `Prompt` resized internally and returned
  nothing, so the caller had no handle either. Usually passed
  `dialogs.RoomySize(win, floor)`, so the dialog grows with the window the
  way the detail dialogs already do. `Prompt` is unchanged and delegates.

### 0.1.101 (2026-10-13)

- **Fix**: closing a glance panel's drawer on Plasma no longer reflows the
  cards for a moment (#206). While the window stands at the width it was put
  back to, the cards keep the width and the place they had, and the panel
  asks for its own width again once, without waiting for the consumer's next
  `Resize`. Before, the cards were laid out across the open window's width
  until then: in `Grid`, a second column that came and went.
- **New**: `glance.Switch`, a line of named choices in a drawer, selected by
  a click or by a key (`Drawer.SetSwitch`), for a card with more than one
  detail (spec 069, #207). A click in the drawer is the drawer's and is not
  reported to `Panel.OnTapped`.
- **New**: `Drawer.SetScrolling` lets content taller than the cards scroll
  inside the drawer, by the wheel and by Up, Down, Page Up, Page Down, Home
  and End. The drawer still never sets the window's height. `Drawer.Offset`
  and `Drawer.Scrolling` report it.
- **New**: `glance.Rule`, a line between groups of readings.
- **New**: `Panel.CardsSize` and `Drawer.Reach`, for a program that remembers
  where its panel is: the corner of a window with a drawer out on the left
  is not where the cards are.
- **Change**: `Drawer.Fit` does not count a piece that is not drawn among the
  pieces above a list. A hidden piece used to cost the list a line.
- **Change**: `glance-monitor` opens a drawer from anywhere on a card; its
  thermal card's two lists are a switch in the drawer and its usage card's
  drawer is four accounts of quotas, scrolled.

### 0.1.100 (2026-10-13)

- **Fix**: a glance window put back to the width it just had is not read as a
  width somebody chose. On Wayland a compositor answers a change of focus
  with the size it last knew; when that crossed the resize for a closing
  drawer, the window returned to its open width, the cards took it, and each
  later opening added a drawer's width. `Panel.Resize` asks for its own
  width again.

### 0.1.99 (2026-10-13)

- **Fix**: a tip in a glance panel with a theme of its own no longer takes
  the next click. The panel's content is wrapped in a theme override, the
  search for the window's tip layer did not look inside one, and the tip fell
  back to a popup, which is an overlay that swallows a click to dismiss
  itself. With a drawer, the click after the pointer had rested a second was
  lost, and on Plasma the cards could keep the open window's width.

### 0.1.98 (2026-10-12)

- **Fix**: a glance window no longer grows a pixel wider each time its drawer
  opens and closes. At a display scale that is not a whole number, the width
  a window has differs from the width asked for by a fraction of a pixel,
  and `Panel.Resize` kept that fraction as a width somebody had chosen. A
  difference under one device pixel is now nobody's choice.
- **Fix**: opening or closing a drawer no longer changes the window's height
  when a card's height depends on its width, as a grid of cells does. The
  cards were laid out once at the width left over in a window not yet
  resized, and the window was sized to what they measured there: too tall on
  opening, too short on closing, until the next `Panel.Resize`.

### 0.1.97 (2026-10-12)

- **New**: a drawer beside a glance panel's cards (spec 068, #198).
  `Panel.Drawer()` is a surface in the same window, as tall as the card stack,
  for the detail a card has no room for. The window grows sideways to show it
  and comes back when it closes, and the cards do not move on the screen.
  `Drawer.Fit` says how many lines the cards' height has room for; the drawer
  never sets the height and nothing scrolls. `SetSide(Right | Left)` names a
  side; a new drawer chooses by the room on the screen at each opening. A
  width the user dragged is a width of the cards and survives it.
- **New**: `Panel.OnTapped` reports a primary click on a card as a `Tap`: the
  card, and the row or the meter under the pointer. What a click does is the
  program's.
- **New**: `glance.Filter`, a line in a drawer that narrows a list from the
  keyboard in the manner of btop: `f` starts it, typing narrows, Return keeps
  it, Escape clears it. The text is a regular expression matched without
  regard to case, and text that is not one is matched as written.
  `Drawer.SetFilter` points the window's keys at it.
- **New**: `Drawer.YieldFocus` gives the keyboard back to the window a person
  was in before they clicked the panel: when the drawer closes and when a
  filter ends. Windows does it itself; elsewhere `Drawer.SetYield` takes the
  program's way.
- **New**: `kwin.HoldRightEdgeScript`, `kwin.ReportRoomScript` and
  `kwin.YieldFocusScript`, for the three things a drawer needs that only the
  compositor can do on Wayland: grow a window leftwards, say how much room is
  beside it, and give the keyboard to another window.
- **Change**: on Windows a glance window's move starts on the first movement
  of a press and not on the press, so a press that does not move is a click.
  A drag moves and snaps the window as before.
- **Change**: a press that moves before its release is no longer a tap on a
  glance window, on any desktop (quirk 50). Every glance window now has the
  catcher that reports clicks, with or without a menu.
- **Change**: `glance-monitor` adds its meters with `Card.Add`, has a drawer
  of generated processes with a filter, and takes `-drawer auto|right|left`
  and `-drawer-edge-held`.
- Quirks 48 to 50: a click after the compositor moved the window, a window
  hidden and shown, and a press that moves.

### 0.1.96 (2026-10-09)

- **Fix**: a markdown table's column is never narrower than the longest word
  in it (spec 067, #194). Columns were proportioned by character count, so a
  column of one-word labels beside two of paragraphs could come out narrower
  than a label in bold, and the word was broken: "Sectio n". The floor is
  measured in the face, size and padding the word is drawn with; the weights
  share what is left.

### 0.1.95 (2026-10-09)

- **New**: `ConfirmOptions.Then` and `ConfirmStep` (spec 066, #193). A
  confirm window can ask a second question after its job succeeds, built
  from what the job found, with its own action and job and a button to
  leave without it. fynstall's uninstaller uses it to offer removing the
  files a program left. `examples/installer-wizard -confirm -leftovers`
  shows it.

### 0.1.94 (2026-10-08)

- **Fix**: the log pane's line counter no longer widens the pane (spec 065,
  #190). It said "1000 line(s), 19000 older dropped" by the end of a long
  job, and a fixed-size window around the pane grew with it; it now takes
  the header's spare width and truncates when there is none.

### 0.1.93 (2026-10-08)

- **Fixed**: links in a `markdown.Pane` do what they say (spec 064, #187). A
  `#fragment` link scrolls the pane to the heading with that GitHub slug; an
  absolute `http` or `https` link opens in the browser, through the new
  `Options.OpenURL` when it is set; any other link is drawn as plain text
  instead of a hyperlink that handed a relative path to the desktop and did
  nothing. A click anywhere over a link's text now reaches it: Fyne's link
  boxes overlapped the line below, so in a list of links the lower half of
  each entry but the last did nothing. New: `Pane.ScrollToAnchor`, `Pane.AnchorY`, `Pane.Anchors`,
  `markdown.Slug` and `markdown.Anchors`. The pane now finds its own place in
  the scroller from the canvas, so a pane nested below a header renders the
  right blocks. docs/markdown.md says how to embed a README's images.

### 0.1.92 (2026-10-08)

- **New**: `wizard.RunConfirm`, a window that asks once, runs a job and
  reports (spec 062, #183), for a task with one decision such as an
  uninstaller. It shares the wizard's rules: the job's own error decides the
  outcome, closing during the job asks and waits, and nothing moves.
  `SkipQuestion` serves a caller's `--yes`. `examples/installer-wizard
  -confirm` and a gallery button show it.
- **New**: `ProgressPage.WithBar` and `Reporter.Progress` (spec 063, #185):
  a determinate bar, a status line such as "2,914 of 5,603 files · 61 MB of
  118 MB", and the current item shortened in the middle. A job can report
  once per file; the page draws the latest values every 100 ms, so 10,000
  reports cost a few draws.

### 0.1.91 (2026-10-08)

- **New**: package `wizard`, the third window archetype (spec 061, #172):
  pages in a fixed order with Back, Next and Cancel; optional `Validator`,
  `Enterer`, `Leaver`, `Skipper`, `Labeller`, `PointOfNoReturn` and
  `Changer` interfaces; a message line and fixed-width buttons so nothing
  moves; a progress page whose job reports through a goroutine-safe
  `Reporter` and whose own error decides the outcome; and standard pages for
  welcome, licence, directory, options, summary, progress and finish.
  `docs/wizard.md`, `examples/installer-wizard`, and a Wizard section in the
  gallery. fynstall is its first consumer.

### 0.1.90 (2026-10-08)

- **New**: `Panel.SetOrder(cards ...*Card) error` puts a panel's cards in a new
  order while it is shown (spec 060, #173): the cards named first, the rest
  after in their own order; every card keeps its rows, state and arrangement;
  one resize. `ErrCardOrder` for a card the panel does not hold or one named
  twice.
- **Dependencies**: `golang.org/x/net` v0.60.0 (GO-2026-6612). The lint job
  reads the newest stable Go from go.dev, since setup-go's own list trailed
  go1.27.2 and its standard-library fix.

### 0.1.89 (2026-10-08)

- **New API**: `Window.SetHideForFullscreen` (spec 059, #178). On Windows a
  glance window hides while the window in front covers the whole of its
  monitor (a browser in full screen, a game in windowed or borderless full
  screen) and comes back, without the focus and in the same place, when that
  stops. Geometry decides: the window's rectangle or its DWM frame containing
  the monitor. A maximised window, a window on another monitor and the
  program's own windows do not count. Off unless asked for; a no-op on Linux,
  where KWin already covers a keep-above window with an active full-screen
  one. The glance-monitor example takes `-hide-fullscreen`.

### 0.1.88 (2026-10-08)

- **Fix**: a glance window snapped to an edge on Windows comes off it as soon
  as the drag carries it past the snap distance, under the point it was
  grabbed by; it stuck to the edge until released and dragged again (spec
  058). An edge pushed past the work area goes with the pointer, part way off
  the screen or on to the next monitor.

### 0.1.87 (2026-10-08)

- **Change**: a glance window dragged on Windows snaps to the edges of its
  monitor's work area (spec 058, #175), as KWin's border snap zone does on
  Linux. The window answers the system move loop's `WM_MOVING`: an edge within
  10 px (scaled for the monitor's DPI) of a work-area edge is moved onto it,
  both axes near a corner; anywhere else the window follows the pointer
  exactly. Linux is unchanged.

- **Docs**: design-system.md, Platform: what a windowed program needs on
  Windows. Link it with `-H windowsgui`; test a launch from Explorer, not a
  shell; keep its arguments away from cobra's Explorer check (or clear
  `cobra.MousetrapHelpText`), which exits a program Explorer starts after five
  seconds (hayami #159); and give it an icon resource.

### 0.1.86 (2026-10-07)

- **New**: `glance.Lines`, a third panel arrangement: one line per reading
  across the whole width (spec 057, #170). Card headings, plots and objects
  added with `AddObject` are left out; rows stay as they are; a meter is its
  label, a bar taking the slack, its caption and its trailing value; a grid of
  cells is one cell per line, name and state left, bar, reading right. The
  meters of a card and the cells of a grid share their columns, so every bar
  starts and ends at the same x. `Panel.SetArrangement` hands it to every card,
  including later ones, and resizes once; leaving it puts back exactly what it
  hid. `Card.SetArrangement` tells a card outside a panel.

### 0.1.85 (2026-10-07)

- **New**: a glance card's rows found by their names (spec 056, #168).
  `Row.SetID` names a row; `Card.InsertRow(at, row)` puts it among the rows,
  always above a plot or anything else added after them, where an appended row
  went under it; `Card.RemoveRow(id)` and `Card.RowByID(id)`. A duplicate ID is
  `ErrRowID` from `InsertRow` (a panic from `AddRow`), a position outside the
  rows `ErrRowIndex`. A row inserted into a stale card is dimmed. For cards
  whose rows follow what is read, without spare hidden rows; a consumer that
  sets no IDs sees no change. The gallery's glance section shows it.

### 0.1.84 (2026-10-04)

- **New**: `dragout`, files dragged out of the window into another program
  (spec 055, #166). Fyne receives drops but cannot start one, and GLFW has no
  drag source (quirk 44). `dragout.New(content, paths)` wraps an object; a
  drag past `dragout.Threshold` offers the files as a copy (enforced on
  Wayland; advisory on X11, where a target may move the file). Wayland uses the
  core protocol on GLFW's own connection, with a pointer of its own for the
  press serial GLFW keeps private. X11 uses XDND on a second connection.
  After the drag Fyne is sent the release it never saw, so the next click is
  not swallowed (quirk 45). Windows and macOS follow in phase 2; until then
  `Supported` is false there. The gallery's Widgets section has a picture to
  drag. `internal/glfwwin` now holds the GLFW-window lookup `widgets` used.

### 0.1.83 (2026-10-02)

- **New**: `Shell.VScroll(name, content)`, a scroller whose position survives
  the section being rebuilt (spec 054, #164). A section with affixed controls
  gave its body a scroller of its own, and every operation's rebuild sent it
  back to the top. Ticking a checkbox halfway down nmsbonker's Tweaks page
  threw the page back to the top under the pointer. Navigation still starts
  at the top.

### 0.1.82 (2026-10-02)

- **New**: `shell.Tabs`, a section made of sections (spec 053). One entry in
  the navigation, a strip of buttons above the page showing. Detach reaches
  every part; Arrive and Wide reach the one showing. Choosing a tab is
  arriving: sections detach, the page arrives, the content returns to the
  top, and `OnInvalidate` is not called. The choice survives rebuilds,
  navigation and restarts under `shell.TabsKey`. Lifted from hotaru's Create
  section for nmsbonker #7; the gallery has a Tabs section.

### 0.1.81 (2026-10-01)

- **Fix**: a translucent glance window no longer panics on Windows before it
  draws. `ShowAndRun` applied the transparent theme before `Show`, and on
  Windows Fyne asks every window for its native handle when the theme
  changes, which a window not yet shown does not have (quirk 43, spec 052).
  The theme now goes on after `Show`, still before the first frame, so
  Linux is unchanged.
- **Add**: a frameless glance window on Windows is dragged from anywhere on
  it (spec 052). Windows has no Meta-drag, so the window opened centred, on
  top, and could not be moved. A primary press is handed to Windows as a
  press on the caption; the secondary one still opens the menu. Linux is
  unchanged: there the catcher is not `Mouseable`.

### 0.1.80 (2026-10-01)

- **Add**: a row's value in coloured parts. `glance.Reading` gains `Parts
  []glance.Part` (`Text`, `Status`, `Colour`, `Bold`), and
  `glance.Parted(parts...)` builds one whose `Text` is the parts end to end.
  `glance.Row` draws each part in its own colour in the monospace face, at the
  width of the same text unparted, so a bandwidth row can grade its download
  and its upload separately: hayami's 2 KiB/s download was painted orange
  because the upload beside it was 40 MiB/s.
- **Add**: `glance.NewRowWidth(label, blank, labelWidth)` pins a row's label
  column to a width. A longer label is clipped, not widened into, so a
  hardware name that arrives after the card is drawn cannot grow the window
  (194 → 230 px on one desk). `NewMeter`'s label width is a floor by
  comparison, and is unchanged (spec 051, #158).

### 0.1.79 (2026-10-01)

- **Fix**: a tip no longer appears, or stays, after the pointer leaves the
  window. Fyne sends no `MouseOut` when the pointer leaves the window, so a tip
  waiting on a control the pointer left from appeared a second later and stayed
  until the pointer came back; on a panel at the screen edge that is the usual
  way out. `widgets` now registers GLFW's cursor-enter callback on the window a
  tip belongs to and takes its tips down on leave (quirk 42, #156).

### 0.1.78 (2026-09-30)

- **Breaking**: the four window scripts in `glance/kwin` — `PositionScript`,
  `PlaceScript`, `ReportGeometryScript`, `WatchGeometryScript` — take a
  `kwin.Target{Class, Caption}` in place of an app ID. On Wayland every
  window of an app carries its app ID, so a class matched a program's
  preferences window as much as its panel: hayami saved a drag of the
  preferences window as the panel's position, and `PlaceScript`'s "first
  window" placed the preferences window when the program was started onto a
  preferences page (measured: it appears 140 ms before the panel). A target
  with a caption is one window; an empty caption is the old behaviour
  (spec 050, #154).
### 0.1.77 (2026-09-30)

- **Add**: `kwin.PlaceScript` puts a window at a position as soon as there is
  one: now if it is on screen, otherwise the first window of the class that
  appears, once. `PositionScript` moves a window that is already there, and a
  program restoring its position with it had to guess how long its window
  takes to appear; hayami guessed 600 ms and a cold start took 2.15 s
  (spec 049, #152).
- **Fix**: `TestPerformCancellableCancelsThroughTheContext` raced under the
  race detector, on CI as much as at the desk (#142). `Working` goes false a
  moment before an operation's tail has regated the window; on the test
  driver, where `fyne.Do` runs inline on the job's goroutine, a test that
  stopped the shell on seeing it wrote the split positions at the same time
  as the tail. The shell counts each Perform to the end of its tail and the
  test helper waits for that before `Stop`. Two races in sixty runs before,
  none after. No API change; a real driver serialises both on the Fyne
  thread and never saw it.

- README "Used by" lists every program on the library: hayami, hotaru and
  ototo had been missing. A canary now fails when a spec cites a program
  the table does not name, and the project rules say the table is part of
  every docs change.

### 0.1.76 (2026-09-30)

- **Add**: a cell can draw a bar under its state. `Cell.SetBar(fraction,
  status)` draws one the cell's width and a meter's height, by the meter's
  rules -- the fraction clamped to 0..1, the status colour, the empty track in
  the disabled colour -- and `Cell.ClearBar` takes it away; a new cell has
  none. The bar's row is reserved whether or not a bar is shown, so `MinSize`
  is the same with one and without. **Every cell is taller by that row**, bar
  or not: one reflow for a consumer at upgrade and none afterwards. A stale
  reading dims its bar, and `Restyle` and `SetTheme` recolour it. The
  gallery's peripherals cell card draws bars under three cells and none under
  the one with no reading; `docs/glance.md` covers it under Cells (spec 048,
  #148).

### 0.1.75 (2026-09-30)

- **Add**: a sparkline can draw every series against one scale.
  `Sparkline.SetScale(ScaleShared)` puts zero at the bottom and the greatest
  sample of any series in the window at the top, widened to the largest
  minimum span when the peak is below it, so a 1 KiB/s interface is a flat
  line beside a 20 MiB/s one rather than the same amplitude. `ScaleEach`,
  each series to its own range, stays the default, so the cooler card does
  not change. `glance.SeriesColour(th, i)` is the theme's link colour and then a
  categorical violet, teal and magenta weighted for the background, none of
  them a status colour, wrapping after the fourth; and
  `glance.Faded(c)` is c at half the alpha, for the secondary series of a
  pair; `Sparkline.Scale()` reads the scale back. The gallery's Glance section shows a bandwidth plot of two pairs
  under the shared scale; `docs/glance.md` says when each scale is right
  (spec 047, #143).

### 0.1.74 (2026-09-30)

- `make lint` keeps its cache under the checkout, so git worktrees stop
  reporting findings against each other's deleted files.

### 0.1.73 (2026-09-30)

- **Fix**: a restyle fits the panel's content. `Panel.SetTheme` and
  `Panel.Restyle` resize to the content and forget a width the user dragged;
  before, Fyne's own growth of the window to the new face was recorded as the
  user's width, so switching from a wide face to a narrow one kept the wide
  window for the life of the program (hayami #85). A drag after the restyle is
  kept as before. `Add` and `SetArrangement` are unchanged (spec 046, #140).

### 0.1.72 (2026-09-29)

- **Add**: a cell's reading is bold. `CellValueScale` says it is the point of
  a cell in size; weight says it from further away, which is the distance a
  battery percentage is read from. The name and the state stay regular. Set
  through `themed.bold`, which drops the weight where the theme has no bold
  face for the family -- quirk 35 means a missing face is a panic in the
  painter rather than a lighter stroke (#139).

### 0.1.71 (2026-09-29)

- **Tests**: the markdown pane's height tests assert on the pane's own
  recorded block heights rather than on a rendered document's `MinSize`. A
  number that text shaping produced differs between platforms, which is how a
  test of our virtualisation came to fail on macOS and pass everywhere else.
  They still catch the defect they were written for and now name the block
  that moved. The rules are in `docs/design-system.md` (#138).

### 0.1.70 (2026-09-29)

- **Fix**: a settings store can be stopped. Every `Set` started a goroutine
  that slept out the quiet period and could not be called off, so a window
  that had closed still had a write landing a second later -- and, through the
  shell's error callback, went on to refresh widgets off the UI thread. One
  timer for the store now, reset by each change; `Close` stops it and writes
  what is outstanding, and `Shell.Stop` calls it. This is the data race and
  the harfbuzz panic that had been failing macOS and Windows CI (#134, #137).
- **Docs**: quirk 41. Where the scrollbars auto-hide, `Scroll.Scrolled` starts
  a 500 ms timer that refreshes the bars through `fyne.Do` -- which the test
  driver runs inline, on that timer's goroutine. Linux and Windows never see
  it, because `scrollBarAlwaysVisible` is a constant `true` there.

### 0.1.69 (2026-09-29)

- **Add**: `Card.SetTip`, what a card says when the pointer rests on it. A
  glance card grows with what it holds, so a section with more to report than
  fits either widens -- moving everything beside it -- or drops the detail.
  The note is the third option. `NewPanel` puts a tip layer in the panel's
  content with it, because a note drawn as an overlay would take every pointer
  event in the window while it was up (quirk 26). `widgets.Tipped` is
  `WithTip` for an object whose note changes while it is on screen (#136).

### 0.1.68 (2026-09-29)

- **Fix**: a grid leaves no empty column. The count of columns a width fits is
  not the count the cards occupy: four cards in three columns is two per
  column, and two columns hold all four, so the third was empty while the
  cards had been sized for three. A panel widened to 900 drew three columns of
  292 with a third of the window blank. The columns are counted back from the
  rows now (#135).

### 0.1.67 (2026-09-29)

- **Fix**: the grid arrangement survives a restyle, and a width the user set
  survives the next reading. Two faults that between them made `Grid` look
  unimplemented. `Panel.Restyle` replaced the cards' layout with a VBox --
  the gap is a factor of the text size, but the cards' layout reads it from
  the panel on every pass, so the line only threw that layout away, and every
  panel restyles at startup when its theme is applied. `Panel.Resize` then
  recorded the width it had just honoured as the width it had asked for, so
  the next reading read the user's width back as its own and dropped it: a
  window that could be dragged wider and snapped back a second later (#133).
- **Docs**: quirk 40, a container resized to the size it already has does not
  lay out again -- which is why the restyle test above resizes to a different
  width. Written the obvious way it passed against the bug it was meant to
  catch.

### 0.1.66 (2026-09-29)

- **Fix**: a panel measures its text in its own face. A `canvas.Text`
  measures in the *application's* font unless it carries a font source --
  `MinSize` passes one and it is nil until somebody sets it -- while the
  painter draws it in whatever theme covers it. A panel with a face of its
  own therefore reserved the width of one family and drew another, and where
  the drawn family was wider the last glyph fell off the end: "CPU" as "CPL",
  "tailscale0" as "tailscale". The face is set on the text now, so the two
  agree (#131).

### 0.1.65 (2026-09-29)

- **Add**: `Card.SetIcon` puts a glyph before a card's title. Before it
  rather than after, because the icon is what the eye finds first when it is
  scanning a stack of cards for one of them. Sized from the text rather than
  in pixels -- `IconScale` -- so it follows a panel whose face the user
  changes (#127).
- **Add**: `kwin.WatchGeometryScript` stays loaded and reports a window's
  geometry when it changes, rather than answering once. A loaded KWin script
  keeps its signal handlers -- "a script runs once" is about the body, not
  the script's life, which is worth being exact about -- so a program that
  wants to reopen where the user left its window can be told instead of
  polling for an answer that changes twice a day. Verified on Plasma 6 by
  printing from a handler and reading it out of the journal (#128).

### 0.1.64 (2026-09-29)

- **Fix**: a settings store is not clean until its write has finished.
  `Flush` cleared the pending flag on the way *in*, so for the length of a
  marshal and a rename the store claimed the file held settings it did not,
  and a program that flushed on exit and quit as soon as `Pending` went false
  could lose the change it had just made. It also let a caller's flush and the
  timer's reach the write together: two renames onto one path, harmless on
  Linux and an error on Windows, where a rename over a file another handle
  has open fails. The write is serialised and the flag is cleared after it,
  and only if nothing changed meanwhile (#121).

### 0.1.63 (2026-09-29)

- **Add**: `Panel.SetArrangement` lays the cards out in columns. `Grid`
  reflows them into as many as the width fits and `Stack` is one above
  another, which is the default and what every existing caller keeps. A width
  that fits one column *is* a stack, so a panel nobody widens never looks any
  different and no caller has to decide which it wants at each size.
  Column-major, matching the reading order a terminal panel already uses for
  the same setting (#124).

### 0.1.62 (2026-09-28)

- **Add**: `Card.SetLastKnown` dims a card's rows without marking its header.
  `SetStale` does both, which is right for a source that was answering and has
  stopped, and wrong for values that are simply the last ones heard -- a panel
  showing what it knew when it was last running, before this run's first
  reading lands. Those are as provisional and are dimmed for the same reason,
  but `GoneMarker` would be a lie: nothing is unavailable, nothing has been
  asked yet. A card that said "(unavailable)" two seconds after the program
  started was reporting a fault where there was only a device that had not
  woken up (#122).

### 0.1.61 (2026-09-28)

- **Fix**: a translucent panel's gaps are clear again. They had been filled
  colour since 0.1.57: Fyne clears every window's framebuffer from the
  *application* theme's background, and `6922478` replaced the app-wide
  transparent theme with a rectangle inside the panel's content -- which is
  painted after the clear and can only paint over it. The alpha channel was
  being granted and then immediately filled in. `WithTransparentBackground` is
  called again, behind the grant as before (spec 045, #118).
- **Fix**: a window's background is its own. `shell` paints one rather than
  inheriting the application's clear, and every place the library sets the app
  theme keeps a clear background clear -- without which merely opening a second
  window refilled the panel's gaps.

  **Migration**, for a program with a translucent `glance` window *and* a
  window it builds itself rather than through `shell`: that window now clears
  transparent and must paint its own background, a `canvas.Rectangle` filled
  from its theme's `ColorNameBackground` under its content. A program that sets
  the app theme itself should wrap with `theme.KeepTransparentBackground`.
  Nothing to do for `shell` windows, for dialogs and popup menus, or for any
  program without a translucent window.

### 0.1.60 (2026-09-28)

- **Fix**: the transparent framebuffer hint no longer outlives the window it
  was set for. GLFW hints are sticky global state and `grantTranslucent`
  depends on it -- it leaves the hint set so the window Fyne creates next, the
  panel, inherits it -- but nothing ended the handover: the hint was put back
  only when the probe was *refused*, so on every desktop the feature is for it
  stayed set for the life of the process and every later window was born
  transparent, including the ones this library never made. A consumer with a
  second window had it and its dialogs drawn see-through, the desktop legible
  through a font chooser. Cleared after `Show`, which is where Fyne creates the
  window; clearing any earlier would cost the panel its own translucency
  (spec 044, #114).

### 0.1.59 (2026-09-28)

- **Fix**: a resizable panel opens at the size of its content. `Resize` never
  pulled the window narrower than its current width, which is right for a width
  the user chose and wrong for the one Fyne made before the first layout — so
  that first guess was locked in for the life of the program. A consumer whose
  widest card measured 218 opened at 298 every time. The first resize now takes
  the content, and afterwards a width that is not the one the panel last asked
  for is one something else set (spec 043, #112).
- **Fix**: a card re-measures its text when the size changes. A `canvas.Text`
  draws inside its Size and clips what does not fit, and a `Refresh` does not
  re-run a parent's layout, so a title that grew from 8 pt to 9 kept the width
  it was measured at and lost its last letter — card titles reading
  "Peripheral" and "Bandwidtl", which looks like a font fault and is not
  (quirk 39).
- **Fix**: a grid of cells never lays out more columns than it has cells. Room
  for three and two devices in it put them in the first two thirds and left the
  last third empty.
- **New**: `glance.NoMinWidth` asks for no width floor at all, for a consumer
  that has looked at what its cards measure and would rather the window fitted
  them. The default floor is unchanged.

### 0.1.58 (2026-09-28)

- **A glance panel carries its own theme.** `Panel.SetTheme` now hands a face
  to every card, and each card to its rows, meters and cells, instead of
  wrapping a subtree override that canvas objects never read. The application's
  theme is left to the window that has **overlays** — a dialog, a
  `widget.Select`'s dropdown, a context menu are added to the canvas's overlay
  stack rather than to any window's content, so nothing can override them
  (quirk 38). A panel has none, so the panel is the one that takes a face of
  its own (spec 042, #110).
- It was the other way round, and the hole showed: a consumer's settings window
  opened its font chooser in the panel's face and the panel's card opacity,
  because the panel owned the application's theme and a dialog is not in a
  window's content.
- **New**: `Card.Add` takes a `Piece` — a `Meter`, a `CellGrid`, a `Row` —
  and keeps it in step with the card's face. `AddObject` stays for a
  consumer's own object, which is its own to style.
- **New**: `widgets.StatusColorName` gives the theme role a status takes, for a
  caller resolving it in a theme other than the application's.

### 0.1.57 (2026-09-28)

- **Fix**: a section reached after the window was built draws in the window's
  own theme. `OwnAppearance` wraps a window's content in a theme override, a
  shell builds its sections lazily, and a subtree installed after an override
  was built is not covered by it until the override is refreshed — Fyne's own
  behaviour, now quirk 37. So every section but the one the window opened on
  drew in the *application's* theme, which under `OwnAppearance` is
  deliberately another window's: a settings window looked right until a section
  was clicked and then put on the panel's font and the panel's transparency
  (spec 041, #108).

### 0.1.56 (2026-09-28)

- **A reading can be a block instead of a line.** `glance.Cell` draws a name, a
  reading and a state stacked and centred, with the reading larger than the
  other two, and `glance.CellGrid` lays cells out in columns that wrap to the
  width. A battery is the case it exists for: drawn as a row the percentage is
  a small number at the right margin in the same weight as the device name, so
  the eye reads the name and then hunts for the figure; drawn as a cell the
  figure is what it lands on and the name is only which device it belongs to
  (spec 040, #106).
- The width rule holds: a cell sizes to its reading and truncates its name into
  it, because a device name is as transient as the device and a panel that
  resized itself when a mouse woke up would be the one thing a glance window
  must not do. There is no icon — an icon per device type means this module
  knowing what a mouse is.

### 0.1.55 (2026-09-27)

- **Fix**: prose in a shell section wraps instead of running off the edge. A
  section's content scrolled in both directions, and a label with
  `TextWrapWord` wraps to the width it is given — inside a scroller that can
  grow sideways it is given as much as it asks for, so it never wrapped and was
  clipped at the viewport. Every explanatory line in a settings screen was
  losing its ending. Sections scroll up and down now, and one holding something
  genuinely wide says `WideContent()` and gets the room back (#102).

### 0.1.54 (2026-09-27)

- `shell.Options.OwnAppearance` draws a shell window in the appearance chosen
  for it rather than in whatever theme the application carries. A Fyne theme is
  application-wide, so a program with more than one archetype could not give
  them different faces — and the one that should own the app's theme is the one
  whose widgets cannot be overridden. A glance panel draws with canvas objects
  that read the app's theme directly; a shell is standard widgets, which Fyne
  can theme per subtree. So the panel takes the application's theme and the
  shell takes its own (#97).
- `glance.Panel.SetTheme` is **not** the way to do this and has been corrected
  in its own documentation. A subtree override reaches standard widgets and
  does not reach a panel's cards, which read the app's theme directly.

### 0.1.53 (2026-09-27)

- `glance.Panel.SetTheme` gives a panel a theme of its own. A Fyne theme is
  application-wide, so a program with a glance window and a settings window got
  one text size for both — and they want different ones: a panel read from
  across a desk is legible at nine points and a preferences window is not. It
  is a `container.ThemeOverride` over the panel's subtree, refreshed when cards
  are added, which Fyne's own documentation for the override requires (#97).
- `shell.Options.NoRefresh` leaves the Refresh button out of the header, for a
  program whose screens hold settings rather than a view of something that
  changes elsewhere. Refresh rebuilds the current section, so on those screens
  it is a control that visibly does nothing. F5 and Ctrl+R are unaffected.

### 0.1.52 (2026-09-27)

- `shell.Options.Secondary` marks a shell window that belongs to a program with
  a main window of its own. It is not the application's master, so closing it
  does not end the program. `NewIn` exists for exactly that second window and
  was marking it as the one whose closing exits — reported as *"how do I
  dismiss the preferences window without closing the whole app?"*, to which the
  answer was that you could not. The name and the meaning are
  `glance.Options.Secondary`'s (#94).

### 0.1.51 (2026-09-27)

- `kwin.DecorationScript` sets `noBorder` and `keepAbove` on windows that are
  already open. A rule is only ever applied to windows KWin creates after it
  reads one, so a program offering "frameless and on top" as something the user
  can turn on and off had a control that changed a file and nothing they could
  see. The rule is still what survives a restart; this is what makes the
  control honest in the moment. It matches a title as well as an app ID, for
  the reason `Rule.Title` exists (#91).

### 0.1.50 (2026-09-27)

- **Fix**: a translucent glance window no longer makes every other window in
  the program transparent. It was done by swapping the *app's* theme, and a
  Fyne theme is app-wide — so a program with a second window had that window's
  background turned transparent too, and a window that is not translucent
  draws a transparent background as **black**. It is the panel's own
  background now, which is what it was always painting anyway (#87).
- The text sizes go down to 8. A glance window is read from across a desk and
  its whole argument is that it takes as little room as it can; ten points was
  the floor and nothing in the theme needed one (#88).

### 0.1.49 (2026-09-27)

- `glance.Meter` can spread its figures instead of lengthening its caption.
  `SetTrailing` puts a value at the right-hand end of the header and
  `SetStats` puts one at each end of a row under the bar, each row a widget, a
  stretch and a widget — so a meter is as wide as its widest *pair* rather than
  as wide as everything it carries laid end to end. It is the archetype's own
  layout, and the case that found it measured 655 px against 268 px for the
  rest of the panel, one meter setting the width of a whole window. Both slots
  are empty by default and a meter built without them is unchanged
  (spec 039, #83).
- `glance.Options.Resizable` hands the window's size back to the window
  manager. A fixed-size window tells it the window will not take a resize, so
  the compositor's own Resize — the one in the window menu a frameless window
  still has — is greyed out, and a user who wanted their panel wider had no
  way to say so. The default is unchanged: a glance window is its content
  (#84).

### 0.1.48 (2026-09-27)

- `shell.NewIn(app, options)` builds a shell window over an app the caller
  already has. `New` creates the app, which makes it the wrong way in for a
  program that already has one — and Fyne allows a single app per process, so a
  glance window or a tray-resident program could not open a shell window at
  all. `New` is now `NewIn` over an app it creates (spec 038, #80).

### 0.1.47 (2026-09-26)

- A glance window can be put somewhere. `kwin.PositionScript` moves a window
  that is already on screen and `kwin.ReportGeometryScript` reads its true
  geometry back over the session bus, which is what "reopen where I left it"
  needs. Measured on Plasma 6 on Wayland: `desktop.Window.RequestPosition`
  moves a window by nothing at all, and `docs/glance.md` now says so, along
  with the sentence it was missing — a person moves a frameless window with
  Meta and drag (spec 037, #77).

### 0.1.46 (2026-09-26)

- A glance window looks like the monitor it comes from. A card carries a
  surface's margins instead of the scheme's control padding, the stack runs to
  the window's edge, and a card's title is drawn in the inactive foreground:
  `glance.CardPadH`, `CardPadTop`, `CardPadBottom` and `CardGap`, each a factor
  of the text size (spec 036, #73).
- `glance.Options.Translucent` gives a window the desktop shows through.
  `docs/glance.md` said Fyne could not draw this and that a program waiting for
  it would wait without end; the painter has always cleared with the
  `Background` role's alpha, and only the window creation hint was missing. The
  grant is probed for first, because a window that asks and is refused clears
  to black. `theme.WithTransparentBackground` wraps a theme for it, leaving
  `OverlayBackground` opaque so the context menu survives.
- **Fix**: a `kwin.Rule`'s opacity has never been applied. The package wrote
  `opacityactiverule=4`, which is KWin's *Remember* and not the "apply
  initially" the name claimed; measured at four percentages, only *Force* (`2`)
  applies an opacity.
- `glance.Window.SetOpacity` fades a window that is already on screen, which a
  rule cannot: a rule applies at the window's creation. On X11 the window sets
  its own; on Wayland it returns `ErrOpacityNeedsCompositor` and
  `kwin.OpacityScript` with `LoadScriptCall`, `RunCall` and `UnloadScriptCall`
  is what to ask KWin with.
- `examples/glance-monitor` takes `-translucent`.

### 0.1.45 (2026-09-25)

- `glance.Transient.ShowFor` is Show with a hold of its own, for a change
  worth a longer look than the window's usual hold (#70).

### 0.1.44 (2026-09-24)

- An indicator that comes and goes. `glance.Transient` shows a glance window
  for a hold after each change and hides it on its own; `Options.Secondary`
  makes a glance window that is not the program's master. `kwin.Rule` gains
  `Title`, so a program's second window has a rule of its own, and
  `SkipTaskbar`, `SkipSwitcher`, `SkipPager` and `NoFocus`, which is what an
  indicator needs from the compositor; `LookupTitled` and `RemoveTitled` key
  on the pair. Measured on Plasma 6: a splash window takes the focus when it
  is shown (quirk 36), and a forced `position` rule does place the window,
  which `docs/glance.md` said it could not (spec 035, #63).
- `dialogs.ChooseFontWith` takes the sample from the caller, so a program
  whose surface is not prose shows that surface in each family: an indicator
  with its number and its meter, rather than a pangram (#66).

### 0.1.43 (2026-09-23)

- Every document in `docs/` is rewritten in plain technical English: plain
  verbs with one meaning each, the active voice, the simple present, no idiom
  and no metaphor, and a ceiling of thirty words in a sentence. The rules come
  from ASD-STE100 and are not that specification, which controls its vocabulary
  with a licensed dictionary and allows one idea per sentence. Prose cut that
  short is harder to read, not easier, so the sentence rule is a ceiling and
  not a target (#55).
- [How this is written](docs/style.md) records the rules and says plainly that
  they do not comply with the standard they come from. Three canaries check
  the mechanical half: the sentence ceiling, a short list of words that add
  nothing, and that the style document still disclaims compliance. A document
  opts in by name, so `specs/` and the changelog are untouched — they are a
  record of what was decided and when (#55).
- The Fyne quirks table is a table again. Two blank lines sat in the middle of
  it, a blank line ends a Markdown table, and rows 29 to 35 rendered as
  paragraphs with literal pipes in them — on GitHub and in the gallery, which
  embeds `docs/`. Broken since 2026-09-18 and shipped in eighteen releases,
  because nothing read the document. Row 28 was also out of order, between 14
  and 15 (#59).
- Three canaries now read it: the table has no blank line inside it, the rows
  are numbered in order, and every row names its canary — which the document's
  own closing paragraph already asked for. The same reasoning as the README
  tests: a document nothing builds and no test reads is a document that
  drifts (#59).

### 0.1.42 (2026-09-23)

- The API reference is reachable. A Go Reference badge, and every package in
  the "What is in it" table links to its own page on pkg.go.dev, so the table
  that already said what each package is *for* now also says what is *in* it.
  A test fails when a package is in the table without a link, in the same
  place one fails when a package has no row at all (spec 033, #55).
- A Tutorial section walks through `examples/document-viewer/main.go` — the
  smallest complete program in the repository, forty-four lines, already built
  by `make build-examples` and covered by a headless test, so what the
  tutorial describes cannot quietly stop compiling (spec 033, #55).
- `settings.ParseError` documents its `Error` and `Unwrap`, which were the
  only exported identifiers in the module without a comment.
- A document with bold around a code span no longer crashes. Emphasising an
  identifier parses to a segment that is bold *and* monospace, and a theme
  without that
  face returns nothing that Fyne then dereferences. This library's own theme
  has the face; Fyne's test theme has not, so it took down headless tests --
  which is how every consumer tests their own sections. Each segment's style is
  checked before the painter sees it, and bold is dropped where the theme
  cannot draw it. Quirk 35 (spec 034, #56).

### 0.1.41 (2026-09-23)

- A font can be seen before it is chosen. `dialogs.ChooseFont` shows a sample
  in the highlighted family and commits nothing until Choose, replacing the
  two dropdowns of names in the Appearance section.

  The sample is drawn from the family's own file through
  `canvas.Text.FontSource`. A `container.ThemeOverride` loses the family on the
  way to the painter -- text is measured through a path handed no object, the
  face is cached against a scope the text objects do not reliably carry, and
  monospace text is resolved through a list of faces rather than the one the
  theme named -- which is a preview that reports one face and draws another.

  The pointer previews nothing and chooses nothing: `widget.List.OnHighlighted`
  is fired by hovering as well as by the arrow keys, so a row was picking
  itself as the mouse passed over it on the way to Choose, and reading a font
  file each time it did. The arrow keys move the cursor, Enter accepts, and a
  click is honoured wherever the pointer has been.

  It says when a family has no glyphs for the sample and shows what the family
  does carry instead -- most families on a Linux machine are script fonts with
  no Latin letters, so a Latin sentence in one is another font's glyphs
  standing in. The monospace chooser offers only the families that are
  monospace, measured by advance width rather than filtered by name: "Meslo
  LGLDZ Nerd Font Propo" is the proportional one.

  The list itself is not drawn in the fonts it lists, and that is measured
  rather than assumed: 311 families at 2.5 MB each is 778 MB and 731 ms to
  render one menu, in a cache that never releases. `theme.PreviewFont` reads a
  family without keeping it, so one font is alive at a time and looking
  through every family costs what looking at one costs (spec 032, #53).

### 0.1.40 (2026-09-23)

- The navigation folds. A program may declare groups -- a heading with member
  sections under it, opened and closed from the heading -- for a window whose
  list has grown past the point where it reads as a set of places. A group is
  not a section: it has no page, `Select` does not reach it and `Ctrl+1..9`
  still count sections in the order the program listed them, so folding three
  of them under a heading does not renumber the shortcuts of the ones below.
  Every shape draws it: a disclosure row in the list, a button with its members
  indented beneath it down the left, and along the top a button on the top row
  with its members on a second row (spec 031, #51).
- The header's actions keep their own height and sit against the top of the
  header row. The `Border` they sit in stretched them to the height of the row,
  which was only ever one button tall until a group could add a second (spec
  031, #51).

### 0.1.39 (2026-09-22)

- A navigation along the top is drawn in the header rather than in a strip of
  its own beneath it, where the program's name used to be. The window is a row
  shorter in that shape and the name is not said twice -- the shell already
  puts it in the window title. Down the left nothing changes (spec 030, #48).
- Every dialog closes from its corner. Fyne's dialog draws a title and the
  buttons it is given and nothing else, so a dialog could only be left by
  finding the right button among the others -- fine for a confirmation, where
  choosing is the point, and wrong for a long read-only answer somebody opened
  to look at. The X is a dismissal and never an answer: it does not run a
  destructive action, does not confirm a prompt, and answers `Decide` false
  rather than leaving its caller waiting (spec 029, #47).

### 0.1.38 (2026-09-21)

- `Shell.Select` ignores a title no section has, which is what it always said
  it did: the lookup behind it answered 0 for "not found" as well as for "the
  first one", so a program whose sections had been rearranged jumped to the
  front page every time it asked for a name that had moved. `Options.Section`
  still falls back to the first section, because "open somewhere" and
  "navigate now" are not the same question (spec 028, #44).

Every release has an entry, and the **Version** line at the top of this file
names the latest tag. Both are updated in the same commit as the change they
describe -- see `.claude/CLAUDE.md`.

### 0.1.37 (2026-09-21)

- A Markdown table is ruled down both edges as well as between its columns. A
  table ruled on the inside and open at the sides is one somebody has to infer
  the shape of (spec 027, #35).

### 0.1.36 (2026-09-21)

- A Markdown table has a roof, and a table written without headers does not
  draw a blank row where its header would be. A pipe table always has a first
  row with a `|---|---|` under it, so the headerless form is written with
  empty header cells — both are ordinary Markdown and both now draw as what
  they are (spec 027, #35).

### 0.1.35 (2026-09-21)

- A Markdown table is ruled on every side a reader follows: under the header,
  between the rows, under the last one, and down the column boundaries. And
  the header is emphasised by style rather than by wrapping each cell in
  asterisks — an empty header cell, which is how a table of label and
  description is usually written, became `****` and rendered as a thematic
  break, drawing two short rules above the table (spec 027, #35).

### 0.1.34 (2026-09-21)

- A Markdown table reads like a table. `markdown.Pane` drew one with
  `container.NewGridWithColumns`, which gives every cell the same size — so
  every row was as tall as the tallest row in the table, every column the same
  width whatever it held, and nothing separated the rows. Columns are
  proportioned to their content now, each row is as tall as its own, and there
  is a rule under the header and between the rows (spec 027, #35).

### 0.1.33 (2026-09-21)

- `dialogs.Roomy`: a dialog holding a list is shown at most of the window
  rather than at the size Fyne would choose. A scroller's minimum size is
  almost nothing, so a dialog built around one opens at the size of its
  buttons — found twice in a week by people using it, as a file browser
  showing four names and a chooser offering eighteen keys through a slot
  showing one and a half. Sized from the window with the chooser size as a
  floor; the file choosers go through it now. The rule is in
  [docs/design-system.md](docs/design-system.md) (spec 026, #32).

### 0.1.32 (2026-09-21)

- [docs/performance.md](docs/performance.md) gains an optional section on what
  a task manager shows: the difference between RSS, PSS and private dirty
  pages, where a Fyne process's resident memory actually goes (about 145 MB of
  it is the graphics stack, shared with every other GL program on the machine),
  and the two levers — a memory ceiling and `madvdontneed` — for when the
  visible number matters. Measured on a freshly launched window whose Go live
  heap was 24 MB inside a 291 MB RSS (spec 025).

### 0.1.31 (2026-09-21)

- `imagecache`: decoded images held once, shared, and bounded. `canvas.Image`
  decodes from its resource and decodes again on every refresh, so a section
  rebuilt when somebody navigates to it decodes its pictures once per visit —
  measured in hotaru as 128 MB of `image.NewNRGBA`, twelve copies of one
  diagram, plus 73 MB of paletted frames because handing a GIF to
  `canvas.Image` decodes the whole animation to draw a ninety-six pixel
  thumbnail. `markdown` and `mermaid` decode through it. It is also what makes
  a large picture affordable: one copy of a 10 MB diagram is reasonable and
  twelve are not (spec 025, #24).

- `widgets.Swatch`: a tappable block of colour, one widget where a
  `canvas.Rectangle` under an invisible `widget.Button` is five objects and an
  expensive measurement. A resize profile of hotaru's scene editor put
  `buttonRenderer.MinSize` at 14% of all samples — a theme lookup, a padding
  calculation and a `RichText.MinSize` per block, for blocks whose label is
  the empty string, on every layout of a scroller that lays out everything it
  holds (spec 024, #26).

- `profiling`: an opt-in pprof endpoint bound to loopback whatever address it
  is given, and a soft memory ceiling that defers to `GOMEMLIMIT`, with
  [docs/performance.md](docs/performance.md) as the standard guidance — how to
  measure, how to tell a live heap from churn from resident pages, and what
  costs in a Fyne program. clockwork-orange and terrariabonker had each
  written their own endpoint (spec 023, #24).

- `shell` binds Ctrl+1 to Ctrl+9 to the first nine sections: the third
  shortcut people already try, after reload and the sidebar. It also makes a
  window measurable, since switching sections by hand for a minute to watch
  what memory does is frantic clicking (spec 025, #24).

- `readme_test.go` gains an eighth canary: a completed spec with no changelog
  entry. Three entries were lost in one afternoon because the edits that added
  them looked for `### 0.1.56 (2026-09-28)`, which stopped existing the moment 0.1.30
  was tagged — and a string replace that matches nothing says nothing (spec
  025, #24).

### 0.1.30 (2026-09-21)

- `markdown.Pane` measures a block after giving it its width, not before. A
  paragraph's height is a property of the paragraph *and* the width it is
  given, and a mermaid diagram derives its height from the width it was last
  resized to, so the first measurement of a fresh pane reserved about two
  thirds of the height the document draws as. Everything below a mis-measured
  block sat above where it would be drawn, and the page moved when a width
  change finally measured it properly. Spec 015 removed that second `MinSize`
  as a rider on a performance change (spec 021, #21).

- `shell.AboutSection` no longer wraps its page in a scroller. The shell
  already scrolls what a section builds, so an About page was a scroll inside
  a scroll — and `About.Extra`, whose documented purpose is an embedded README
  that follows the content scroller, was handing that pane the outer scroller
  while sitting in the inner one: one screenful of document over the blank
  height of the rest. Found in hotaru (spec 020, #19).

- `settings` no longer renames a file it cannot parse. An unreadable file is
  reported through a new `*settings.ParseError` carrying the path and the
  codec's own error — which knows the line and column — and is left exactly
  where its owner put it. The store serves reads from defaults so a program
  still runs, and refuses to save until the caller calls `Replace`, because
  overwriting a file nobody could read destroys the thing its owner needs to
  fix. `Unreadable` reports the condition without waiting for a failed `Set`.
  Supersedes spec 011's R6/AC5 (spec 019, #15).

### 0.1.29 (2026-09-19)

`markdown.Options.SettleResize` coalesces the re-measure a width change forces.
Zero, the default, measures on every change as before.

Fyne hands a widget a Resize for every step of a drag, from inside the event
poll, and measuring a document means rendering every block to ask its height.
A profile of clockwork-orange's About section under a drag put 32% of all CPU
in `markdown.(*Pane).measure`, arriving through `glfwPollEvents ->
processResized`: Fyne relays out synchronously inside the event poll, so the
queue cannot drain while it runs and the window moves in bursts. With a settle
set, a drag is waited out and measured once. A change of a quarter or more is a
jump rather than a drag -- a section shown, a window maximised, a first layout
-- and is measured at once, because delaying that would show the document at
the wrong heights for no gain.

Opt-in like `logpane.Pump`, because the work runs on a timer and returns to the
UI thread with `fyne.Do`: a real hop in a real program, an inline call under
the test driver. A pane that scheduled timers by itself ran text shaping on a
timer goroutine in every headless test that resized a window, which the race
detector caught in this module's own gallery.

`measure` also asks each block its `MinSize` once rather than twice; it is the
call that shapes the block's text.

### 0.1.28 (2026-09-19)

A second window archetype: **glance windows**, small frameless always-on-top
panels sized to their content and read without being interacted with. Where
`shell` builds a window someone works in -- header, navigation, content
scroller, status bar -- a glance window has none of that: the window is the
content, a stack of cards each of which is either worth a glance or not drawn
at all. Transcribed from `ag-scripts/peripheral-battery-monitor`, which has
carried the shape through its 1.x series. Specs 016 and 017.

`glance` holds the window, the card stack, the rows, the fixed-width value
formatting, a sparkline and a quota meter. Values go through `Rate`, `Size`,
`Percent`, `Quantity` and `Count` rather than `fmt`, because a window sized to
its content is a window a number can resize by crossing a magnitude; each has a
matching blank of the same width for a reading that has not arrived.
`glance/kwin` writes the KDE Plasma window rule for the three things the
compositor grants and Fyne cannot ask for: staying above, losing the titlebar,
and opacity.

Quirks 32, 33 and 34: no translucent window on the desktop backend, no way to
read a window's own position back, and a fixed-size window that grows to its
content and never shrinks without being told. The first two have no workaround
in the process and shape the design rather than being worked around; the third
is why `Panel.Resize` exists.

`glance.Sparkline` reuses its line segments instead of rebuilding them. A plot
of two traces over sixty samples is 118 segments and `Add` refreshes on every
sample, so the cost of drawing a plot was proportional to how often it was fed.
2397 ns and 118 allocations per refresh before, 357 ns and none after, pinned by
`BenchmarkSparklineRefresh` and `TestRefreshingAPlotAllocatesNothing`.

This README had drifted twenty-four releases: the **Version** line said 0.1.3
against a latest tag of v0.1.27, the `settings` packages had never reached the
package table though they have shipped since 0.1.10, four gallery screenshots
were displayed nowhere so their alt text had never been checked, and two specs'
worth of work had no entry here at all. Nothing builds this file and nothing
read it, so it drifted until a reader found it.

`readme_test.go` holds seven canaries for that now -- a package missing from
the table, a document not linked, a screenshot shown nowhere, a `make` target
undocumented, a Version line behind the changelog, a changelog whose shape has
changed, a section missing from Contents. Each was checked by breaking the
thing it guards, and one was blind on the first attempt. The rule they enforce
is in `.claude/CLAUDE.md`. Spec 018.

A "Used by" section names the programs built on this library, one of
which the project's own record had lost: terrariabonker has been on it since
before v0.1.27 and appeared only in changelog entries.

Additive. Nothing outside `glance` changed behaviour; `docs/design-system.md`,
this README and the root `doc.go` gained cross-references, and the gallery
gained a Glance section.

### 0.1.27 (2026-09-19)

A table no longer re-shapes its text every time it is resized. Fyne resizes
every visible cell on each layout, and a `widget.Label` with wrapping or
truncation on re-shapes its text through harfbuzz when it is resized -- for text
that has not changed, only a width that has. Dragging a window that showed a
table stalled for seconds: profiled on a consumer's 7-column catalog, 42% of the
process's CPU was in `RichText.updateRowBounds` and another 36% in the GC behind
it.

Cells and headers now take the one path in Fyne that returns without measuring
-- wrapping and truncation both off -- and the table cuts its own ellipsis with
the rune metric its column widths have always used. A 300-row table resizes in
27 microseconds where it took 738, pinned by `table.BenchmarkResize`.

Not a breaking change, and no API moved. The visible difference is that a
truncated cell may now cut a character earlier or later than Fyne would have:
the cut is by rune count rather than by measurement, which is the same
approximation that has sized the columns since `Measure` was written.

Quirks 30 and 31 in `docs/fyne-quirks.md`: the re-shaping above, and a second
one a consumer must act on itself -- Fyne asks which goroutine it is on by
taking a stack traceback, on every canvas refresh, unless the app builds with
`-tags migrated_fynedo`. That was 52% of a consumer's CPU during a drag. Every
program on this library already hops to the UI thread with `fyne.Do`, which is
what the tag asserts, so they should all carry it.

### 0.1.26 (2026-09-19)

A control that starts, cancels or commits work is affixed: it keeps its place
however much of its section is scrolled, and what scrolls is the material it
acts on. The design system held both halves of this and never joined them -- the
cause under "One scroll per section" (the wheel goes to the innermost
scrollable under the pointer, so a control you must scroll to may be
unreachable, not merely hidden), the shape under "Sections". Stated as a shape
it only reached an author who had already decided they needed it, and three
sections broke it afterwards: two in clockwork-orange, one of which shipped
with no visible way to stop the service it reported as running, and the Log
section of this module's own gallery.

`fynetest.Scrolled[T]` and `ScrolledButtons` are the check -- a named control
must not appear in them. The library ships the primitive and not the policy,
because only the program knows which of its buttons is a section's action and
which belongs to a row.

Behaviour change: `fynetest.Walk`, and so `All` and `First`, now descend
`container.Split`. A split is a widget with two exported halves, so a
structural walk stopped at it, and since `Shell.VSplit` every section with a
pane under a divider is one. A test that asserted an exact count of objects
under a split will see more of them.

### 0.1.25 (2026-09-18)

`fynetest.All` and `First`: find the widgets a list or a dialog actually drew,
through the cached renderer. A walker that descends through `CreateRenderer`
reads a tree that was never on screen, because `CreateRenderer` builds one
(quirk 29). `widgets`' own tip-layer lookup no longer calls it either.

### 0.1.24 (2026-09-18)

`widgets.PickList` hands out the list itself (`Widget()`) rather than being a
widget wrapping one. A wrapper has to pass on everything its container does, and
a list that is resized but never laid out builds no rows: it draws as an empty
space that lays out correctly.

### 0.1.22 (2026-09-18)

`widgets.PickList`: a list whose rows can be ticked, for an action on several at
once. Fyne's list selects one row, which is right for a list being read and
wrong for one being edited.

### 0.1.21 (2026-09-18)

A refused operation is explained only when the explanation is needed. The busy
popup is modal, so while it is up a click cannot reach a control and there is
nothing to say — the banner was sitting on screen for twelve seconds after the
work it described had finished. `Shell.SayBusy` replaces the direct `Flash`, and
says it as an Info rather than a Warn.

### 0.1.20 (2026-09-18)

A refused operation says what is running. "Something is already running" told
the user nothing they could act on; the banner now names the operation holding
the indicator and offers Cancel only when that operation has one.
`Shell.BusyWhat` and `Shell.BusyReason` are exported for a program that gates
its own buttons.

### 0.1.19 (2026-09-18)

Fix: a log pane did not reflow when the window or the divider above it moved. It
wrapped to whatever width it was first drawn at and stayed there. Two things
were wrong and the second hid the first: the pane had no way to learn its width
had changed, and `widget.List` will not re-run the update for a row index it
already has, so even a correct rewrap left the first row drawn at the old width
while the rest of the line appeared underneath it.

### 0.1.18 (2026-09-18)

A wrapped log line's continuation rows are indented and marked, so where a
message starts is visible without reading it.

### 0.1.17 (2026-09-18)

Fix: the wrapping added in 0.1.16 never ran. It hung off `Draw`, which runs on
the pump's tick, and most panes are never pumped — a section that rebuilds on
its own redraws the log with it. The test that passed called `Draw` itself,
which is a path the caller does not take. The wrapping is in the list's length
function now, which is reached however the pane is driven, and the test builds
the widget and refreshes it the way a section does.

### 0.1.16 (2026-09-18)

`logpane` wraps. A line longer than the pane was drawn past the right edge and
the rest of it could not be read at all. Every row is still one line of
monospace text in a `widget.List` -- that is what makes a long log scroll like a
terminal -- so the wrapping is done in the pane's own terms: a long line becomes
several rows of the same height. Copy still renders the model, so a line broken
for the screen arrives whole on the clipboard.

### 0.1.15 (2026-09-18)

Fix: a result banner was unreadable over a busy section. The status tint is
translucent so text stays legible over it, which was fine while a banner was a
popup drawing an opaque background of its own; moved into a layer of the content
in 0.1.13 it had nothing underneath but the section, and a log behind it read
straight through the message. Banners now bring their own background and a
hairline edge, and every layer fades together.

### 0.1.14 (2026-09-18)

`widgets.TipDelay` is a second, up from half of one. Half a second is about how
long it takes to move the pointer onto a button and press it, so a tip arrived
at the moment of the click on controls nobody was asking about.

### 0.1.13 (2026-09-18)

Fix: a result banner took every click in the window while it was up. Same cause
as the tip in 0.1.12 — a banner was a popup, and a popup is an overlay — but for
six to twelve seconds after every operation, and the first click dismissed the
banner instead of doing what it was aimed at. Banners are drawn in a layer of
the content now; their own dismiss still works. The busy popup stays an overlay,
because blocking input is what it is for.

Fix: a tip stayed up when its control opened a menu or a dialog, because the
pointer never left it. `widgets.HideTips` takes down every tip, shown or
waiting, and the shell's controls and every dialog call it before they open.
Quirk 27.

### 0.1.12 (2026-09-18)

Fix: a hover tip took every click in the window while it was showing. A tip was
a popup, a popup is an overlay, and Fyne routes pointer events to the top
overlay instead of to the content — so a control whose own tip was up needed two
clicks, and the first only took the tip down. Tips are now drawn in a layer at
the top of the window's content (`widgets.NewTipLayer`, which the shell provides
for every window it builds), where the walk that finds what was clicked skips
them. Quirk 26.

### 0.1.11 (2026-09-18)

Fix: the navigation's shape menu opened in the corner of the window rather than
under the button that raises it. A widget's `Position` is measured from its
parent, so the button in the header's row reported a position near the origin of
that row.

### 0.1.10 (2026-09-18)

`settings.Store` and `Shell.Settings()`: a program's settings in one file the
user can read, one section per key, decoded into the caller's own type
(spec 011). The extension chooses the format — JSON in the core,
`settings/yamlcodec` for `.yaml` and `.yml`. Sections a build does not know are
kept rather than dropped. The appearance moves into it, read once from
`fyne.Preferences` for an installation that predates the file.

`Shell.Stop` runs `Options.OnStop` and writes pending settings when the window
closes, not only before a restart, and runs once however many times it is
called.

The navigation's shape (spec 013): icons and labels, icons alone or hidden, down
the left or along the top, with one stock control in the header and `Ctrl+B` to
hide. A program declares which shapes it allows through `Options.NavModes` and
`NavPlacements`; one that declares nothing keeps exactly the window it has, with
no control and no shortcut.

`Shell.VSplit` and `HSplit`: a divider the user can drag whose position outlives
the section that drew it and the run that set it (spec 012). Fyne's split
reports no drag and a section is rebuilt several times a minute, so the shell
reads each live divider before the content holding it is replaced. The
navigation's own divider goes through the same call, so the width of the section
list is now something the user can keep. `logpane.Options.Height` is documented
as a minimum rather than a size.

### 0.1.9 (2026-09-18)

Fix: `widgets.FixedWidth` and `FixedHeight` padded with a nil-coloured
rectangle, which is invisible under the GL painter and a nil dereference under
the software one. Every window built with them worked and could not be rendered
to an image, which is what a headless layout check needs. Quirk 25.

### 0.1.8 (2026-09-18)

Fix: the hover tip's catcher had the same nil fill, with the same effect.

### 0.1.7 (2026-09-18)

Fix: a long hover tip was drawn one line tall with its text outside the box. A
wrapping label reports a minimum width of about one character and does not know
its height until it has a width, so a tip is measured after being resized.

### 0.1.6 (2026-09-18)

`widgets.WithTip` (spec 010): a hover note for the guidance a control cannot
fit in its label. Fyne has no tooltip; this stacks a transparent catcher over
the control, which takes the hover while taps walk past it to the control
underneath. Asked for by terrariabonker's port, whose Qt panel keeps twenty-odd
of these. Additive.

### 0.1.5 (2026-09-17)

`shell.Arriver` (spec 009): the shell now tells a section whether it is being
built because the navigation arrived at it or because it is being rebuilt
where it stands. A section that refetches on arrival needs the difference —
refetching in the builder loops, because the fetch finishing rebuilds the
section that started it. Found in angou's adoption, which had worked around
it by remembering the last section title. Additive; `Section` is unchanged
and `Arriver` is optional.

### 0.1.4 (2026-09-17)

`shell.BusyCancellable` (spec 008): a job that holds the busy indicator itself
can put its Cancel on the popup. The popup is modal, so a Cancel left enabled
in the toolbar behind it could not be clicked — found in nmsbonker's build
section, where it had been unreachable since before the adoption. Additive;
`PerformCancellable` now runs through the same path.

### 0.1.3 (2026-09-18)

Second adopter feedback (spec 007): `steps.Advance` never reopens a finished
step, `steps.NewSteps` with standing notes that `Reset` keeps,
`logpane.Pane.SetFollowing`, `shell.Load`, `shell.About.URLText`. Behaviour
change: `forms.SliderEntry` passes a typed value to `Commit` as typed (the
controls still show it clamped) so a program can clamp and report itself.

### 0.1.2 (2026-09-18)

Fix: the Appearance section's notes were unwrapped labels, so the section's
minimum width was the whole line and the window scrolled sideways (seen on
Windows in clockwork-orange 4.1.0). New `widgets.DimWrapped` for secondary
paragraphs; every long note uses it; a test holds the section to a 500 px
viewport.

### 0.1.1 (2026-09-18)

Hooks the first adopter needed: `shell.Options.OnCreate`, `Theme` and
`OnTypedKey` (spec 006). Additive.

### 0.1.0 (2026-09-18)

First tagged release, for the first adopter (clockwork-orange). Packages
`theme` (nine schemes), `shell`, `widgets`, `table`, `steps`, `markdown`,
`mermaid`, `docs`, `dialogs`, `logpane`, `forms`, `fynetest`; the gallery,
the mermaid command, four examples and the screenshot harness. The API is
`v0` and changes as the three programs adopt it.
