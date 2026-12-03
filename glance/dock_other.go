//go:build !windows

package glance

import "fyne.io/fyne/v2"

// dockSupported is false: on Wayland a docked window is a layer surface,
// which the program asks its toolkit for, and nothing else here has docking.
const dockSupported = false

// startDock has nothing to dock here.
func startDock(*Window) {}

// screenName cannot answer here; on Plasma kwin.ReportScreenScript does.
func screenName(fyne.Window) string { return "" }
