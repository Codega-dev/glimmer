package datetime

import (
	"testing"
	"time"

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

func TestAccessRead_DateField(t *testing.T) {
	f := NewDateField("df")
	f.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	changed := 0
	f.SubscribeChanged(func(time.Time) { changed++ })
	f.focused = 0
	readParent(t, f)
	f.handleTextInput('9')
	f.handleKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	f.handleKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if !f.Value().Equal(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)) || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
	// own access
	f2 := NewDateField("df2")
	f2.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	f2.SetAccess(core.AccessRead)
	f2.focused = 0
	f2.handleTextInput('9')
	if f2.val[0] != 5 {
		t.Fatalf("own read changed month to %d", f2.val[0])
	}
}

func TestAccessRead_DateFieldEditsAgain(t *testing.T) {
	f := NewDateField("df")
	f.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	p := readParent(t, f)
	f.focused = 0
	f.handleTextInput('9')
	if f.val[0] != 5 {
		t.Fatalf("read changed month to %d", f.val[0])
	}
	p.SetAccess(core.AccessWrite)
	f.handleTextInput('9')
	if f.val[0] != 9 {
		t.Fatalf("after write month=%d want 9", f.val[0])
	}
}

func TestAccessRead_TimeRangePicker(t *testing.T) {
	p := NewTimeRangePicker("tr")
	p.SetValue(Range{Start: TimeOnly(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)), End: TimeOnly(time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC))})
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	readParent(t, p)
	sf := p.StartField
	sf.focused = 0
	sf.handleTextInput('5')
	if p.Value().Start.Hour() != 9 || changed != 0 {
		t.Fatalf("read: start=%v changed=%d", p.Value().Start, changed)
	}
	p.Layout(render.Rect{W: 300, H: 40})
}

func TestAccessRead_TimeRangePickerEditsAgain(t *testing.T) {
	p := NewTimeRangePicker("tr")
	p.SetValue(Range{Start: TimeOnly(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)), End: TimeOnly(time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC))})
	parent := readParent(t, p)
	p.StartField.focused = 0
	p.StartField.handleTextInput('5')
	if p.Value().Start.Hour() != 9 {
		t.Fatalf("read changed start to %v", p.Value().Start)
	}
	parent.SetAccess(core.AccessWrite)
	p.StartField.handleTextInput('5')
	if p.Value().Start.Hour() != 5 {
		t.Fatalf("after write start=%v want hour 5", p.Value().Start)
	}
}

func TestAccessRead_DateRangePickerDesktop(t *testing.T) {
	p := NewDateRangePickerDesktop("dr")
	start := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.June, 2, 0, 0, 0, 0, time.UTC)
	p.SetValue(Range{Start: start, End: end})
	changed := 0
	p.SubscribeChanged(func(Range) { changed++ })
	readParent(t, p)
	if p.StartField == nil {
		t.Fatal("desktop picker has no start field")
	}
	p.StartField.focused = 0
	p.StartField.handleTextInput('9')
	if !p.Value().Start.Equal(start) || changed != 0 {
		t.Fatalf("read: start=%v changed=%d", p.Value().Start, changed)
	}
	// own access
	p2 := NewDateRangePickerDesktop("dr2")
	p2.SetValue(Range{Start: start, End: end})
	p2.SetAccess(core.AccessRead)
	p2.StartField.focused = 0
	p2.StartField.handleTextInput('9')
	if !p2.Value().Start.Equal(start) {
		t.Fatalf("own read changed start to %v", p2.Value().Start)
	}
}

func TestAccessRead_DurationField(t *testing.T) {
	f := NewDurationField("dur")
	f.SetValue(2*time.Hour + 30*time.Minute)
	changed := 0
	f.SubscribeChanged(func(time.Duration) { changed++ })
	readParent(t, f)
	h := f.inputs[UnitHour]
	h.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	h.Input().OnTextInput('9')
	if f.Value() != 2*time.Hour+30*time.Minute || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", f.Value(), changed)
	}
}

func TestAccessRead_DurationPicker(t *testing.T) {
	p := NewDurationPicker("dp")
	p.SetValue(time.Hour + 30*time.Minute)
	changed := 0
	p.SubscribeChanged(func(time.Duration) { changed++ })
	readParent(t, p)
	col := p.cols[UnitHour]
	col.Selected = map[int]bool{5: true}
	col.SelectedIndex = 5
	// Simulate a column change through its handler path by publishing via list change is
	// internal; instead drive the field input and assert read blocks it.
	p.Field.inputs[UnitHour].OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if p.Value() != time.Hour+30*time.Minute || changed != 0 {
		t.Fatalf("read: value=%v changed=%d", p.Value(), changed)
	}
}
