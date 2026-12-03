package glance_test

import (
	"os"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
)

var (
	rwRegisterWindowMessage = rwUser32.NewProc("RegisterWindowMessageW")
	rwShowWindowAsync       = rwUser32.NewProc("ShowWindowAsync")
)

const (
	rwNoSize     = 0x0001
	rwNoMove     = 0x0002
	rwNoZOrder   = 0x0004
	rwNoActivate = 0x0010
	rwClose      = 0x0010

	rwDisplayChange = 0x007E

	rwHide           = 0
	rwShowNoActivate = 4
	rwMinimize       = 6
)

/*
Spec 091. A docked glance window takes its strip out of the work area, stands
in it whatever moves or resizes it, and gives the strip back when it goes.

The window is the glance-monitor example, and the moves are made from this
process, as the shell makes its own: after ABM_SETPOS it moves a window lying
outside the new work area back inside, which put the spike's window beside its
strip.
*/
func TestADockedGlanceWindowHoldsItsStripOnWindows(t *testing.T) {
	if os.Getenv(realWindowEnv) == "" {
		t.Skip("docks a real window; set " + realWindowEnv + "=1 to run it")
	}
	_, _, _ = rwSetDpiAwareness.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)

	for _, edge := range []string{"left", "right", "top", "bottom"} {
		t.Run(edge, func(t *testing.T) {
			before := workArea(0)
			hwnd := runGlanceMonitor(t, "-dock", edge)

			inStrip := func(what string) {
				t.Helper()
				var r, work, want rwRect
				require.Eventually(t, func() bool {
					r, work, want = windowRect(hwnd), workArea(hwnd), before
					switch edge {
					case "left":
						want.L = r.R
					case "right":
						want.R = r.L
					case "top":
						want.T = r.B
					case "bottom":
						want.B = r.T
					}
					corner := r.L == before.L && r.T == before.T
					switch edge {
					case "right":
						corner = r.R == before.R && r.T == before.T
					case "bottom":
						corner = r.L == before.L && r.B == before.B
					}
					return corner && work == want
				}, 5*time.Second, 100*time.Millisecond,
					"%s: the window is in its corner and the work area ends at it", what)
				t.Logf("%s: window %+v, work area %+v", what, r, work)
			}
			inStrip("docked")

			mid := (before.L + before.R) / 2
			_, _, _ = rwSetWindowPos.Call(hwnd, 0, uintptr(mid), uintptr(before.T+100), 0, 0,
				rwNoSize|rwNoZOrder|rwNoActivate)
			inStrip("moved away")

			r := windowRect(hwnd)
			_, _, _ = rwSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(r.R-r.L+90), uintptr(r.B-r.T+60),
				rwNoMove|rwNoZOrder|rwNoActivate)
			inStrip("resized")

			// Windows minimises the windows of a screen that goes away.
			_, _, _ = rwShowWindowAsync.Call(hwnd, rwMinimize)
			time.Sleep(time.Second)
			inStrip("minimised")

			// The screens change while a full-screen window has this one hidden.
			_, _, _ = rwShowWindowAsync.Call(hwnd, rwHide)
			held := workArea(0)
			_, _, _ = rwPostMessage.Call(hwnd, rwDisplayChange, 0, 0)
			time.Sleep(time.Second)
			require.Equal(t, held, workArea(0), "hidden, the window keeps its strip")
			_, _, _ = rwShowWindowAsync.Call(hwnd, rwShowNoActivate)
			inStrip("shown again")

			// What Windows sends when its taskbar starts again, or has only
			// changed its scale and still knows the window.
			name, err := syscall.UTF16PtrFromString("TaskbarCreated")
			require.NoError(t, err)
			created, _, _ := rwRegisterWindowMessage.Call(uintptr(unsafe.Pointer(name)))
			_, _, _ = rwPostMessage.Call(hwnd, created, 0, 0)
			time.Sleep(time.Second)
			r = windowRect(hwnd)
			_, _, _ = rwSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(r.R-r.L+30), uintptr(r.B-r.T+30),
				rwNoMove|rwNoZOrder|rwNoActivate)
			inStrip("resized after a new taskbar")

			_, _, _ = rwPostMessage.Call(hwnd, rwClose, 0, 0)
			require.Eventually(t, func() bool { return workArea(0) == before }, 5*time.Second, 100*time.Millisecond,
				"closed, the window gives its strip back")
		})
	}
}

// Killed, a docked window gives its strip back too.
func TestAKilledDockedWindowGivesItsStripBackOnWindows(t *testing.T) {
	if os.Getenv(realWindowEnv) == "" {
		t.Skip("docks a real window; set " + realWindowEnv + "=1 to run it")
	}
	_, _, _ = rwSetDpiAwareness.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)

	before := workArea(0)
	t.Run("docked", func(t *testing.T) { // its end kills the program
		hwnd := runGlanceMonitor(t, "-dock", "right")
		require.NotEqual(t, before, workArea(hwnd))
	})
	require.Eventually(t, func() bool { return workArea(0) == before }, 10*time.Second, 200*time.Millisecond,
		"killed, the window gives its strip back")
}
