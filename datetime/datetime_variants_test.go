package datetime_test

import (
	"github.com/ricochet2200/glimmer/core"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/cmd/widget-shots/datetimeshots"
	"github.com/ricochet2200/glimmer/datetime"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestDateTimeVariants exercises every datetime shot factory from
// cmd/widget-shots/datetimeshots and asserts the widget's observable
// state matches the variant's intent. State-only; visual verification
// is handled by the widget-shots binary + docs/datetime-verification.md.
//
// Lives in datetime_test (external) so it can import datetimeshots,
// which imports datetime. Each case picks the assertions that
// distinguish that variant — view selection, configured Constraints,
// the value set on the embedded body, etc.
func TestDateTimeVariants(t *testing.T) {
	// Calendar geometry depends on theme tokens; install MUI light
	// once so Measure / Layout reads stable values.
	theme.SetTheme(themes.Light())

	for _, shot := range datetimeshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			w := shot.Make()
			w.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			checkDateTimeVariantState(t, shot.Name, w)
		})
	}
}

func checkDateTimeVariantState(t *testing.T, name string, w interface{}) {
	t.Helper()
	switch name {

	// ── Calendar variants ─────────────────────────────────────────
	case "calendar-day":
		c := w.(*datetime.Calendar)
		if c.View() != datetime.ViewDay {
			t.Errorf("View: want ViewDay, got %v", c.View())
		}
		if len(c.Selected()) != 0 {
			t.Errorf("Selected: want empty (no value seeded), got %d entries", len(c.Selected()))
		}

	case "calendar-day-selected":
		c := w.(*datetime.Calendar)
		sel := c.Selected()
		if len(sel) != 1 {
			t.Fatalf("Selected: want 1, got %d", len(sel))
		}
		want := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
		if !datetime.DateEqual(sel[0], want) {
			t.Errorf("Selected[0]: want %v, got %v", want, sel[0])
		}

	case "calendar-week-numbers":
		c := w.(*datetime.Calendar)
		if !c.DisplayWeekNumber {
			t.Errorf("DisplayWeekNumber: want true, got false")
		}

	case "calendar-decorations":
		c := w.(*datetime.Calendar)
		if len(c.Decorations) != 2 {
			t.Errorf("Decorations: want 2 entries, got %d", len(c.Decorations))
		}

	case "calendar-constrained":
		c := w.(*datetime.Calendar)
		if c.Constraints.Min.IsZero() {
			t.Errorf("Constraints.Min: want non-zero, got zero")
		}

	case "calendar-range":
		c := w.(*datetime.Calendar)
		if !c.RangeMode {
			t.Errorf("RangeMode: want true, got false")
		}
		r := c.Range()
		if r.Start.IsZero() || r.End.IsZero() {
			t.Errorf("Range: want both endpoints set, got %+v", r)
		}

	// ── Clock variants ────────────────────────────────────────────
	case "analog-clock-hours-12":
		c := w.(*datetime.AnalogClock)
		if !c.AMPM {
			t.Errorf("AMPM: want true, got false")
		}
		if c.View() != datetime.ClockHours {
			t.Errorf("View: want ClockHours, got %v", c.View())
		}
		if h, _, _ := c.Value().Clock(); h != 3 {
			t.Errorf("Value hour: want 3, got %d", h)
		}

	case "analog-clock-hours-pm":
		c := w.(*datetime.AnalogClock)
		if !c.AMPM {
			t.Errorf("AMPM: want true (PM shot needs the toggle row), got false")
		}
		if h, _, _ := c.Value().Clock(); h != 15 {
			t.Errorf("Value hour: want 15, got %d", h)
		}

	case "analog-clock-dragging":
		c := w.(*datetime.AnalogClock)
		if !c.Dragging() {
			t.Errorf("Dragging: want true, got false")
		}
		if h, _, _ := c.Value().Clock(); h != 2 {
			t.Errorf("Value hour: want 2, got %d", h)
		}

	case "analog-clock-minutes":
		c := w.(*datetime.AnalogClock)
		if c.View() != datetime.ClockMinutes {
			t.Errorf("View: want ClockMinutes, got %v", c.View())
		}
		if _, m, _ := c.Value().Clock(); m != 30 {
			t.Errorf("Value minute: want 30, got %d", m)
		}

	case "digital-clock-30min":
		c := w.(*datetime.DigitalClock)
		if c.Step != 30*time.Minute {
			t.Errorf("Step: want 30m, got %v", c.Step)
		}

	case "digital-clock-15min":
		c := w.(*datetime.DigitalClock)
		if c.Step != 15*time.Minute {
			t.Errorf("Step: want 15m, got %v", c.Step)
		}

	case "digital-clock-business-hours":
		c := w.(*datetime.DigitalClock)
		if c.Constraints.Min.IsZero() || c.Constraints.Max.IsZero() {
			t.Errorf("Constraints: want Min+Max set, got %+v", c.Constraints)
		}

	case "multisection-default":
		c := w.(*datetime.MultiSectionDigitalClock)
		if c.AMPM {
			t.Errorf("AMPM: want false (24h default), got true")
		}
		if c.WithSeconds {
			t.Errorf("WithSeconds: want false, got true")
		}

	case "multisection-ampm":
		c := w.(*datetime.MultiSectionDigitalClock)
		if !c.AMPM {
			t.Errorf("AMPM: want true, got false")
		}

	case "multisection-with-seconds":
		c := w.(*datetime.MultiSectionDigitalClock)
		if !c.WithSeconds {
			t.Errorf("WithSeconds: want true, got false")
		}

	// ── Field variants ────────────────────────────────────────────
	case "datefield-empty":
		f := w.(*datetime.DateField)
		if !f.Value().IsZero() {
			t.Errorf("Value: want zero (empty), got %v", f.Value())
		}
		if f.Label() != "Birthday" {
			t.Errorf("Label: want %q, got %q", "Birthday", f.Label())
		}

	case "datefield-valued":
		f := w.(*datetime.DateField)
		if f.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	case "datefield-iso", "datefield-long":
		f := w.(*datetime.DateField)
		if f.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	case "datefield-error":
		f := w.(*datetime.DateField)
		if !f.Error() {
			t.Errorf("Error: want true, got false")
		}
		if f.ErrorText() == "" {
			t.Errorf("ErrorText: want non-empty, got empty")
		}

	case "timefield-12h":
		f := w.(*datetime.TimeField)
		if h, _, _ := f.Value().Clock(); h != 14 {
			t.Errorf("Value hour: want 14, got %d", h)
		}

	case "timefield-24h":
		f := w.(*datetime.TimeField)
		// LayoutTime24 has no AM/PM segment; just check value carried.
		if _, m, _ := f.Value().Clock(); m != 30 {
			t.Errorf("Value minute: want 30, got %d", m)
		}

	case "datetimefield":
		f := w.(*datetime.DateTimeField)
		if f.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	// ── Static composite pickers ─────────────────────────────────
	case "datepicker-static":
		p := w.(*datetime.DatePicker)
		if p.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	case "timepicker-static-analog", "timepicker-static-digital":
		p := w.(*datetime.TimePicker)
		if p.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	case "datetimepicker-static":
		p := w.(*datetime.DateTimePicker)
		if p.Value().IsZero() {
			t.Errorf("Value: want non-zero, got zero")
		}

	// ── Range + duration ─────────────────────────────────────────
	case "daterange-static-2cals":
		p := w.(*datetime.DateRangePicker)
		if p.Calendars != 2 {
			t.Errorf("Calendars: want 2, got %d", p.Calendars)
		}
		if !p.Value().IsComplete() {
			t.Errorf("Value: want complete range, got %+v", p.Value())
		}

	case "daterange-static-1cal":
		p := w.(*datetime.DateRangePicker)
		if p.Calendars != 1 {
			t.Errorf("Calendars: want 1, got %d", p.Calendars)
		}

	case "daterange-toolbar", "daterange-toolbar-open", "daterange-toolbar-custom":
		p := w.(interface{ Children() []core.Widget }).Children()[0].(*datetime.DateRangePicker) // the scene hosts the picker
		if p.Mode != datetime.Toolbar {
			t.Errorf("Mode: want Toolbar, got %v", p.Mode)
		}
		if !p.Value().IsComplete() {
			t.Errorf("Value: want complete range, got %+v", p.Value())
		}

	case "durationfield":
		f := w.(*datetime.DurationField)
		want := 1*time.Hour + 30*time.Minute + 15*time.Second
		if f.Value() != want {
			t.Errorf("Value: want %v, got %v", want, f.Value())
		}

	default:
		t.Fatalf("no state assertion defined for shot %q — add a case to checkDateTimeVariantState", name)
	}
}
