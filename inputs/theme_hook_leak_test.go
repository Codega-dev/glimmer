package inputs

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// Widgets removed from the tree leave no theme-change subscription behind.
// Before Plan 123 every Button, Stepper and ButtonGroup registered a hook
// for the life of the process, so a page rebuilt a thousand times held a
// thousand dead widgets reachable from the theme package. A thousand of
// each are added and removed here; after a GC the live hook count is back
// where it started.
func TestThemeChangeHooks_RemovedWidgetsLeaveNone(t *testing.T) {
	before := theme.LiveThemeChangeHooks()
	parent := core.NewBaseWidget("parent")
	var kids []core.Widget
	for i := 0; i < 1000; i++ {
		for _, w := range []core.Widget{
			NewButton(fmt.Sprintf("button-%d", i), "x"),
			NewStepper(fmt.Sprintf("stepper-%d", i)),
			NewButtonGroup(fmt.Sprintf("group-%d", i), theme.ButtonVariant(0)),
		} {
			parent.AddChild(w)
			kids = append(kids, w)
		}
	}
	if theme.LiveThemeChangeHooks() <= before {
		t.Fatalf("live hooks = %d with 3000 widgets mounted, want more than %d: the test is not exercising any subscription",
			theme.LiveThemeChangeHooks(), before)
	}

	for _, w := range kids {
		parent.RemoveChild(w)
	}
	kids = nil
	runtime.GC()

	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Errorf("live theme-change hooks = %d after removing every widget, want %d: removed widgets still subscribe", got, before)
	}
}
