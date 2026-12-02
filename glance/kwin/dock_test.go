package kwin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ushineko/fynedesygn/glance/kwin"
)

// A docked window has no title, and a target for it must not take the same
// program's titled windows with it.
func TestAnUntitledTargetMatchesOnlyAWindowWithNoCaption(t *testing.T) {
	js := kwin.YieldFocusScript(kwin.Target{Class: "io.example.panel", Caption: "ignored", Untitled: true})
	assert.Contains(t, js, `w.resourceClass == target.class && !w.caption`)
	assert.NotContains(t, js, "ignored")
}

func TestTheScreenScriptReportsTheTargetsOutputByName(t *testing.T) {
	js := kwin.ReportScreenScript(kwin.Target{Class: "io.example.panel", Caption: "panel"},
		":1.7", "/Room", "io.example.Room", "Screen")
	assert.Contains(t, js, `callDBus(":1.7", "/Room", "io.example.Room", "Screen", w.output.name);`)
	assert.Contains(t, js, `"panel"`)
}
