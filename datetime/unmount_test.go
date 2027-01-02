package datetime

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// unmountCases are the pickers and clocks in each presentation: the ones that
// open their body in a popup or a dialog, and hide a column or a flavour, hold
// widgets that Children leaves out.
var unmountCases = map[string]func() core.Widget{
	"date auto":             func() core.Widget { return NewDatePicker("w") },
	"date static":           func() core.Widget { return NewDatePickerStatic("w") },
	"date desktop":          func() core.Widget { return NewDatePickerDesktop("w") },
	"date mobile":           func() core.Widget { return NewDatePickerMobile("w") },
	"time auto":             func() core.Widget { return NewTimePicker("w") },
	"time static":           func() core.Widget { return NewTimePickerStatic("w") },
	"time static multi":     func() core.Widget { return NewTimePickerStaticKind("w", ClockDigitalMulti) },
	"time desktop":          func() core.Widget { return NewTimePickerDesktop("w") },
	"time mobile":           func() core.Widget { return NewTimePickerMobile("w") },
	"time changed mode":     func() core.Widget { return NewTimePicker("w").WithMode(Desktop) },
	"date and time auto":    func() core.Widget { return NewDateTimePicker("w") },
	"date and time static":  func() core.Widget { return NewDateTimePickerStatic("w") },
	"date and time desktop": func() core.Widget { return NewDateTimePickerDesktop("w") },
	"date and time mobile":  func() core.Widget { return NewDateTimePickerMobile("w") },
	"date and time changed": func() core.Widget { return NewDateTimePicker("w").WithMode(Static) },
	"date range auto":       func() core.Widget { return NewDateRangePicker("w") },
	"date range toolbar":    func() core.Widget { return NewDateRangePicker("w").WithMode(Toolbar) },
	"time range":            func() core.Widget { return NewTimeRangePicker("w") },
	"date time range":       func() core.Widget { return NewDateTimeRangePicker("w") },
	"digital clock":         func() core.Widget { return NewDigitalClock("w") },
	"analog clock":          func() core.Widget { return NewAnalogClock("w") },
	"multi section clock":   func() core.Widget { return NewMultiSectionDigitalClock("w") },
	"multi section with all": func() core.Widget {
		c := NewMultiSectionDigitalClock("w")
		c.AMPM = true
		c.WithSeconds = true
		return c
	},
}

// mountAndUnmount lays the widget out in a page, unmounts the page and returns
// the only thing left of it.
//
//go:noinline
func mountAndUnmount(build func() core.Widget) weak.Pointer[core.BaseWidget] {
	page := core.NewBaseWidget("page")
	w := build()
	page.AddChild(w)
	w.Measure(render.Constraints{MaxW: 800, MaxH: 600})
	w.Layout(render.Rect{W: 800, H: 600})
	core.FireUnmount(page)
	return weak.Make(page)
}

// TestPickers_FreedAfterUnmount: a clock is a ButtonGroup, whose theme hook is
// dropped when it is unmounted. A picker that did not pass the unmount on to a
// clock in a closed popup or dialog kept that hook, and with it the page.
func TestPickers_FreedAfterUnmount(t *testing.T) {
	for name, build := range unmountCases {
		t.Run(name, func(t *testing.T) {
			before := theme.LiveThemeChangeHooks()
			page := mountAndUnmount(build)
			if got := theme.LiveThemeChangeHooks() - before; got != 0 {
				t.Errorf("%d theme hooks left", got)
			}
			for deadline := time.Now().Add(2 * time.Second); page.Value() != nil; {
				if time.Now().After(deadline) {
					t.Fatal("the page around it was not freed")
				}
				runtime.GC()
				time.Sleep(time.Millisecond)
			}
		})
	}
}

// TestToolbarPopover_UnmountsItsBody: the popover's body is built on each open.
func TestToolbarPopover_UnmountsItsBody(t *testing.T) {
	p := newToolbarPicker(t)
	before := theme.LiveThemeChangeHooks()
	for range 3 {
		p.Open()
		if theme.LiveThemeChangeHooks() == before {
			t.Fatal("the open popover holds no theme hook: the test proves nothing")
		}
		p.pop.Dismiss()
		p.Open()
		p.cancelToolbar()
	}
	if got := theme.LiveThemeChangeHooks() - before; got != 0 {
		t.Errorf("%d theme hooks left after closing the popover", got)
	}
}

// TestPicker_BodyIsFoundWhileClosed: a page can wire what is in the popup or the
// dialog before it has been opened.
func TestPicker_BodyIsFoundWhileClosed(t *testing.T) {
	for _, w := range []core.Widget{NewTimePickerDesktop("w"), NewTimePickerMobile("w")} {
		if core.FindByID(w, "w-clock") == nil {
			t.Errorf("%v: the clock is not found", w.(*TimePicker).Mode)
		}
	}
}
