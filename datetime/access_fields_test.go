package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func readParent(t *testing.T, w core.Widget) *inputs.Container {
	t.Helper()
	p := inputs.NewContainer("access-parent")
	p.AddChild(w)
	p.SetAccess(core.AccessRead)
	return p
}

func datetimeAccessClipboard(t *testing.T, s string) {
	t.Helper()
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	if err := clipboard.SetClipboard(s); err != nil {
		t.Fatalf("SetClipboard: %v", err)
	}
}

func datetimePasteEvent() *core.KeyEvent {
	return &core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl}
}

// exerciseReadSegmented drives every user interaction a segmented field
// accepts — typing, pasting, Enter, arrow cycling, Backspace/Delete clearing
// and clicks on a segment and the trailing clear position — while read.
func exerciseReadSegmented(t *testing.T, f *segmentedField) {
	t.Helper()
	f.focused = 0
	f.OnTextInput('9')
	f.OnKeyDown(datetimePasteEvent())
	f.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	f.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	f.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	f.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	f.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	vb := f.view.Bounds()
	if vb.W > 0 && vb.H > 0 {
		f.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: vb.X + 2, Y: vb.Y + vb.H/2}})
	}
	fb := f.frame.Bounds()
	if fb.W > 0 && fb.H > 0 {
		// The trailing clear/stepper position has no control to act on read.
		f.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: fb.X + fb.W - 4, Y: fb.Y + fb.H/2}})
	}
	f.focused = 0
}

func TestAccessRead_DateField(t *testing.T) {
	datetimeAccessClipboard(t, "12")
	due := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	f := NewDateField("df")
	f.SetValue(due)
	changed := 0
	f.SubscribeChanged(func(time.Time) { changed++ })
	readParent(t, f)
	f.Layout(render.Rect{W: 240, H: 40})
	exerciseReadSegmented(t, f.segmentedField)
	if !f.Value().Equal(due) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	// own access
	f2 := NewDateField("df2")
	f2.SetValue(due)
	c2 := 0
	f2.SubscribeChanged(func(time.Time) { c2++ })
	f2.SetAccess(core.AccessRead)
	f2.Layout(render.Rect{W: 240, H: 40})
	exerciseReadSegmented(t, f2.segmentedField)
	if !f2.Value().Equal(due) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", f2.Value(), c2)
	}
}

func TestAccessRead_DateFieldEditsAgain(t *testing.T) {
	f := NewDateField("df")
	due := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	f.SetValue(due)
	changed := 0
	f.SubscribeChanged(func(time.Time) { changed++ })
	p := readParent(t, f)
	f.Layout(render.Rect{W: 240, H: 40})
	exerciseReadSegmented(t, f.segmentedField)
	if !f.Value().Equal(due) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	p.SetAccess(core.AccessWrite)
	f.focused = 0
	f.OnTextInput('9')
	if f.Value().Equal(due) || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", f.Value(), changed)
	}
}

func TestAccessRead_TimeField(t *testing.T) {
	datetimeAccessClipboard(t, "9")
	due := TimeOnly(time.Date(2026, time.January, 1, 11, 15, 0, 0, time.UTC))
	f := NewTimeField("tf")
	f.SetValue(due)
	changed := 0
	f.SubscribeChanged(func(time.Time) { changed++ })
	p := readParent(t, f)
	f.Layout(render.Rect{W: 240, H: 40})
	exerciseReadSegmented(t, f.segmentedField)
	if !f.Value().Equal(due) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	// own access
	f2 := NewTimeField("tf2")
	f2.SetValue(due)
	c2 := 0
	f2.SubscribeChanged(func(time.Time) { c2++ })
	f2.SetAccess(core.AccessRead)
	f2.Layout(render.Rect{W: 240, H: 40})
	exerciseReadSegmented(t, f2.segmentedField)
	if !f2.Value().Equal(due) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", f2.Value(), c2)
	}
	p.SetAccess(core.AccessWrite)
	f.focused = 0
	f.OnTextInput('5')
	if f.Value().Equal(due) || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", f.Value(), changed)
	}
}

func TestAccessRead_DateTimeField(t *testing.T) {
	datetimeAccessClipboard(t, "12")
	due := time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC)
	f := NewDateTimeField("dtf")
	f.SetValue(due)
	changed := 0
	f.SubscribeChanged(func(time.Time) { changed++ })
	p := readParent(t, f)
	f.Layout(render.Rect{W: 320, H: 40})
	exerciseReadSegmented(t, f.segmentedField)
	if !f.Value().Equal(due) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	// own access
	f2 := NewDateTimeField("dtf2")
	f2.SetValue(due)
	c2 := 0
	f2.SubscribeChanged(func(time.Time) { c2++ })
	f2.SetAccess(core.AccessRead)
	f2.Layout(render.Rect{W: 320, H: 40})
	exerciseReadSegmented(t, f2.segmentedField)
	if !f2.Value().Equal(due) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", f2.Value(), c2)
	}
	p.SetAccess(core.AccessWrite)
	f.focused = 0
	f.OnTextInput('9')
	if f.Value().Equal(due) || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", f.Value(), changed)
	}
}

func TestAccessRead_TimeRangePicker(t *testing.T) {
	datetimeAccessClipboard(t, "5")
	want := Range{Start: TimeOnly(time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)), End: TimeOnly(time.Date(2026, time.January, 1, 17, 0, 0, 0, time.UTC))}
	p := NewTimeRangePicker("tr")
	p.SetValue(want)
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	parent := readParent(t, p)
	p.Layout(render.Rect{W: 400, H: 60})
	exerciseReadSegmented(t, p.StartField.segmentedField)
	if !p.Value().Start.Equal(want.Start) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", p.Value(), changed)
	}
	// own access
	p2 := NewTimeRangePicker("tr2")
	p2.SetValue(want)
	c2 := 0
	p2.SubscribeChanged(func(Range) { c2++ })
	p2.SetAccess(core.AccessRead)
	p2.Layout(render.Rect{W: 400, H: 60})
	exerciseReadSegmented(t, p2.StartField.segmentedField)
	if !p2.Value().Start.Equal(want.Start) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", p2.Value(), c2)
	}
	parent.SetAccess(core.AccessWrite)
	p.StartField.focused = 0
	p.StartField.OnTextInput('5')
	if p.Value().Start.Hour() != 5 || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", p.Value(), changed)
	}
}

func TestAccessRead_DateRangePickerDesktop(t *testing.T) {
	datetimeAccessClipboard(t, "12")
	start := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 2, 0, 0, 0, 0, time.UTC)
	want := Range{Start: start, End: end}
	p := NewDateRangePickerDesktop("dr")
	p.SetValue(want)
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	parent := readParent(t, p)
	p.Layout(render.Rect{W: 400, H: 60})
	exerciseReadSegmented(t, p.StartField.segmentedField)
	if !p.Value().Start.Equal(start) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", p.Value(), changed)
	}
	// own access
	p2 := NewDateRangePickerDesktop("dr2")
	p2.SetValue(want)
	c2 := 0
	p2.SubscribeChanged(func(Range) { c2++ })
	p2.SetAccess(core.AccessRead)
	p2.Layout(render.Rect{W: 400, H: 60})
	exerciseReadSegmented(t, p2.StartField.segmentedField)
	if !p2.Value().Start.Equal(start) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", p2.Value(), c2)
	}
	parent.SetAccess(core.AccessWrite)
	p.StartField.focused = 0
	p.StartField.OnTextInput('9')
	if p.Value().Start.Equal(start) || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", p.Value(), changed)
	}
}

func TestAccessRead_DateRangePickerToolbarClosesPopover(t *testing.T) {
	datetimeAccessClipboard(t, "12")
	want := Range{
		Start: time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.June, 2, 0, 0, 0, 0, time.UTC),
	}
	p := NewDateRangePicker("drt").WithMode(Toolbar)
	p.SetValue(want)
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	parent := inputs.NewContainer("parent")
	parent.AddChild(p)
	p.Open()
	if p.pop == nil {
		t.Fatal("precondition: toolbar popover did not open")
	}
	parent.SetAccess(core.AccessRead)
	p.Layout(render.Rect{W: 300, H: 200})
	if p.pop != nil {
		t.Fatal("open toolbar popover stayed open after parent became read")
	}
	if !sameRange(p.Value(), want) || changed != 0 {
		t.Fatalf("closing published: value=%v changed=%d", p.Value(), changed)
	}
	// The chevron/trigger position must not reopen it while read.
	b := p.tb.trigger.Bounds()
	p.tb.trigger.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b.X + b.W - 8, Y: b.Y + b.H/2}})
	if p.pop != nil {
		t.Fatal("read toolbar reopened from the chevron click")
	}
	// Own access closes an already-open popover too.
	p2 := NewDateRangePicker("drt2").WithMode(Toolbar)
	p2.SetValue(want)
	c2 := 0
	p2.SubscribeChanged(func(Range) { c2++ })
	p2.Open()
	if p2.pop == nil {
		t.Fatal("precondition: own-access toolbar popover did not open")
	}
	p2.SetAccess(core.AccessRead)
	p2.Layout(render.Rect{W: 300, H: 200})
	if p2.pop != nil {
		t.Fatal("own read: toolbar popover stayed open")
	}
	if !sameRange(p2.Value(), want) || c2 != 0 {
		t.Fatalf("own read closing published: value=%v changed=%d", p2.Value(), c2)
	}
	// After the parent returns to write, the trigger opens it again.
	parent.SetAccess(core.AccessWrite)
	p.Layout(render.Rect{W: 300, H: 48})
	p.tb.trigger.TriggerClick()
	if p.pop == nil {
		t.Fatal("toolbar did not open after write was restored")
	}
	p.closeToolbar()
}

func TestAccessRead_DateTimeRangePicker(t *testing.T) {
	datetimeAccessClipboard(t, "12")
	start := time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 2, 17, 15, 0, 0, time.UTC)
	want := Range{Start: start, End: end}
	p := NewDateTimeRangePicker("dtr")
	p.SetValue(want)
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	parent := readParent(t, p)
	p.Layout(render.Rect{W: 460, H: 60})
	exerciseReadSegmented(t, p.StartField.segmentedField)
	if !p.Value().Start.Equal(start) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", p.Value(), changed)
	}
	// own access
	p2 := NewDateTimeRangePicker("dtr2")
	p2.SetValue(want)
	c2 := 0
	p2.SubscribeChanged(func(Range) { c2++ })
	p2.SetAccess(core.AccessRead)
	p2.Layout(render.Rect{W: 460, H: 60})
	exerciseReadSegmented(t, p2.StartField.segmentedField)
	if !p2.Value().Start.Equal(start) || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", p2.Value(), c2)
	}
	parent.SetAccess(core.AccessWrite)
	p.StartField.focused = 0
	p.StartField.OnTextInput('9')
	if p.Value().Start.Equal(start) || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", p.Value(), changed)
	}
}

func TestAccessRead_DurationField(t *testing.T) {
	datetimeAccessClipboard(t, "9")
	const want = 2*time.Hour + 30*time.Minute
	f := NewDurationField("dur")
	f.SetValue(want)
	changed := 0
	f.SubscribeChanged(func(time.Duration) { changed++ })
	h := f.inputs[UnitHour]
	h.SetSpinnerStyle(inputs.NumberInputSpinner)
	p := readParent(t, f)
	f.Layout(render.Rect{W: 300, H: 60})
	f.exerciseReadDuration(t, h)
	if f.Value() != want || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	// own access
	f2 := NewDurationField("dur2")
	f2.SetValue(want)
	c2 := 0
	f2.SubscribeChanged(func(time.Duration) { c2++ })
	h2 := f2.inputs[UnitHour]
	h2.SetSpinnerStyle(inputs.NumberInputSpinner)
	f2.SetAccess(core.AccessRead)
	f2.Layout(render.Rect{W: 300, H: 60})
	f2.exerciseReadDuration(t, h2)
	if f2.Value() != want || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", f2.Value(), c2)
	}
	p.SetAccess(core.AccessWrite)
	f.Layout(render.Rect{W: 300, H: 60})
	h.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if f.Value() != want+time.Hour || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", f.Value(), changed)
	}
}

func (f *DurationField) exerciseReadDuration(t *testing.T, h *inputs.NumberInput) {
	t.Helper()
	h.Input().OnTextInput('9')
	h.Input().OnKeyDown(datetimePasteEvent())
	h.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	h.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	h.OnWheel(&core.WheelEvent{DY: 1})
	for _, child := range h.Children() {
		if b, ok := child.(*inputs.Button); ok {
			b.TriggerClick()
		}
	}
}

func TestAccessRead_DurationPicker(t *testing.T) {
	datetimeAccessClipboard(t, "9")
	const want = time.Hour + 30*time.Minute
	p := NewDurationPicker("dp")
	p.SetValue(want)
	changed := 0
	p.SubscribeChanged(func(time.Duration) { changed++ })
	parent := readParent(t, p)
	p.Layout(render.Rect{W: 300, H: 400})
	h := p.Field.inputs[UnitHour]
	h.SetSpinnerStyle(inputs.NumberInputSpinner)
	p.Layout(render.Rect{W: 300, H: 400})
	p.Field.exerciseReadDuration(t, h)
	clickDurationOption(t, p.cols[UnitHour], 5)
	if p.Value() != want || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", p.Value(), changed)
	}
	// own access
	p2 := NewDurationPicker("dp2")
	p2.SetValue(want)
	c2 := 0
	p2.SubscribeChanged(func(time.Duration) { c2++ })
	p2.SetAccess(core.AccessRead)
	p2.Layout(render.Rect{W: 300, H: 400})
	clickDurationOption(t, p2.cols[UnitHour], 5)
	if p2.Value() != want || c2 != 0 {
		t.Fatalf("own read: value=%v changed=%d", p2.Value(), c2)
	}
	// After write is restored a column click edits the picker again.
	parent.SetAccess(core.AccessWrite)
	clickDurationOption(t, p.cols[UnitHour], 6)
	if p.Value() != 6*time.Hour+30*time.Minute || changed == 0 {
		t.Fatalf("after write: value=%v changed=%d", p.Value(), changed)
	}
}

func clickDurationOption(t *testing.T, col *inputs.SelectableList, idx int) {
	t.Helper()
	// Give the column its full natural box so every option row has a real
	// hit target; the scroller layout in a picker clips it to the viewport.
	nat := col.Measure(render.Constraints{})
	col.Layout(render.Rect{W: nat.W, H: nat.H})
	r, ok := col.OptionRect(idx)
	if !ok {
		t.Fatalf("duration column has no option %d", idx)
	}
	ev := &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2},
	}
	col.OnMouseDown(ev)
	if !ev.Handled || !col.Selected[idx] || col.SelectedIndex != idx {
		t.Fatalf("click on option %d did not reach the column handler: handled=%v selected=%v index=%d",
			idx, ev.Handled, col.Selected, col.SelectedIndex)
	}
}
