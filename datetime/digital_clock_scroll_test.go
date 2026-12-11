package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// rowVisibleInScroller reports whether the group's selected member lies fully
// inside the scroller's viewport vertically.
func rowVisibleInScroller(t *testing.T, c *DigitalClock) bool {
	t.Helper()
	rect := c.list.EntryBounds(c.list.Active())
	if rect.IsEmpty() {
		t.Fatalf("EntryBounds(%d) failed", c.list.Active())
	}
	sb := c.scroller.Bounds()
	return rect.Y >= sb.Y && rect.Y+rect.H <= sb.Y+sb.H
}

func TestDigitalClock_OpensScrolledToSelectedValue(t *testing.T) {
	c := NewDigitalClock("dc")
	// 21:30 is well past the visible rows (index 43 of 48).
	c.SetValue(time.Date(2026, 1, 1, 21, 30, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	_, oy := c.scroller.ScrollOffset()
	if oy <= 0 {
		t.Errorf("scroller offset Y = %d; want > 0 (opened scrolled to 21:30)", oy)
	}
	if !rowVisibleInScroller(t, c) {
		rect := c.list.EntryBounds(c.list.Active())
		t.Errorf("selected row rect %+v not inside scroller bounds %+v", rect, c.scroller.Bounds())
	}
}

func TestDigitalClock_FirstAndLastRowsPinToTheEnds(t *testing.T) {
	c := NewDigitalClock("dc")
	c.SetValue(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	if _, oy := c.scroller.ScrollOffset(); oy != 0 {
		t.Errorf("first row offset = %d; want 0 (pinned to the start)", oy)
	}

	c.SetValue(time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	_, oy := c.scroller.ScrollOffset()
	want := c.list.Bounds().H - c.scroller.Bounds().H
	if oy != want {
		t.Errorf("last row offset = %d; want %d (content height − viewport height)", oy, want)
	}
	if !rowVisibleInScroller(t, c) {
		rect := c.list.EntryBounds(c.list.Active())
		t.Errorf("last row rect %+v not inside scroller bounds %+v", rect, c.scroller.Bounds())
	}
}

func TestDigitalClock_WheelScrollsAndClickSelectsRowUnderCursor(t *testing.T) {
	c := NewDigitalClock("dc")
	c.SetValue(time.Date(2026, 1, 1, 21, 30, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	_, before := c.scroller.ScrollOffset()

	c.scroller.OnWheel(&core.WheelEvent{DY: 2})
	_, after := c.scroller.ScrollOffset()
	if after == before {
		t.Fatalf("wheel did not move the scroller (offset stayed %d)", before)
	}

	rect := c.list.EntryBounds(20)
	if rect.IsEmpty() {
		t.Fatalf("EntryBounds(20) failed")
	}
	// Click the member button under the cursor (the user path): the group
	// selects option 20 and publishes, without re-centring the scroller.
	c.list.Button(20).TriggerClick()
	if !c.Value().Equal(c.options[20]) {
		t.Errorf("Value() = %v; want options[20] = %v", c.Value(), c.options[20])
	}
	if _, moved := c.scroller.ScrollOffset(); moved != after {
		t.Errorf("click re-scrolled the list (offset %d → %d); a click must never re-centre", after, moved)
	}
}

func TestDigitalClock_SetValueAfterLayoutScrolls(t *testing.T) {
	c := NewDigitalClock("dc")
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	c.SetValue(time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC))
	c.Layout(render.Rect{X: 0, Y: 0, W: 88, H: 320})
	if !rowVisibleInScroller(t, c) {
		rect := c.list.EntryBounds(c.list.Active())
		t.Errorf("selected row rect %+v not inside scroller bounds %+v after SetValue+Layout", rect, c.scroller.Bounds())
	}
}

func TestMultiSectionDigitalClock_ColumnsOpenOnTheirSelectedValues(t *testing.T) {
	c := NewMultiSectionDigitalClock("ms")
	c.AMPM = true
	c.WithSeconds = true
	c.Rebuild()
	c.SetValue(time.Date(2026, 1, 1, 19, 45, 30, 0, time.UTC)) // 7:45:30 PM
	sz := c.Measure(render.Constraints{})
	c.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})

	check := func(name string, vp render.Rect, rect render.Rect) {
		t.Helper()
		if rect.Y < vp.Y || rect.Y+rect.H > vp.Y+vp.H {
			t.Errorf("%s: selected row rect %+v not inside viewport %+v", name, rect, vp)
		}
	}
	if rect := c.hours.EntryBounds(c.hours.Active()); rect.IsEmpty() {
		t.Fatal("hours EntryBounds failed")
	} else {
		check("hours", c.hScroller.Bounds(), rect)
	}
	if rect := c.minutes.EntryBounds(c.minutes.Active()); rect.IsEmpty() {
		t.Fatal("minutes EntryBounds failed")
	} else {
		check("minutes", c.mScroller.Bounds(), rect)
	}
	if rect := c.seconds.EntryBounds(c.seconds.Active()); rect.IsEmpty() {
		t.Fatal("seconds EntryBounds failed")
	} else {
		check("seconds", c.sScroller.Bounds(), rect)
	}

	// A 24-hour clock at 14:45 has its hours column scrolled so row 14 is visible.
	c2 := NewMultiSectionDigitalClock("ms2")
	c2.SetValue(time.Date(2026, 1, 1, 14, 45, 0, 0, time.UTC))
	sz2 := c2.Measure(render.Constraints{})
	c2.Layout(render.Rect{X: 0, Y: 0, W: sz2.W, H: sz2.H})
	if got := c2.hourValues[c2.hours.Active()]; got != 14 {
		t.Errorf("24h hours selected value = %d; want 14", got)
	}
	if _, oy := c2.hScroller.ScrollOffset(); oy <= 0 {
		t.Errorf("24h hours scroller offset = %d; want > 0 (row 14 scrolled into view)", oy)
	}
	if rect := c2.hours.EntryBounds(c2.hours.Active()); rect.IsEmpty() {
		t.Fatal("24h hours EntryBounds failed")
	} else {
		sb := c2.hScroller.Bounds()
		if rect.Y < sb.Y || rect.Y+rect.H > sb.Y+sb.H {
			t.Errorf("24h hours: row 14 rect %+v not inside viewport %+v", rect, sb)
		}
	}
}
