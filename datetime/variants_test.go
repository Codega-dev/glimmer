package datetime

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestCalendarVariantsPinTheirShape(t *testing.T) {
	apply := func(name string) *Calendar {
		t.Helper()
		c := NewCalendar("c")
		if err := catalog.ApplyVariant(c, "Calendar", name); err != nil {
			t.Fatalf("ApplyVariant %s: %v", name, err)
		}
		return c
	}

	if c := apply("Standard"); c.DisplayWeekNumber || c.RangeMode {
		t.Errorf("Standard: week numbers=%v range=%v, want both off", c.DisplayWeekNumber, c.RangeMode)
	}
	if c := apply("WeekNumbers"); !c.DisplayWeekNumber || c.RangeMode {
		t.Errorf("WeekNumbers: week numbers=%v range=%v, want on/off", c.DisplayWeekNumber, c.RangeMode)
	}
	if c := apply("Range"); !c.RangeMode {
		t.Error("Range: RangeMode should be on")
	}

	// A variant pins its look, so leaving Range for Standard turns the
	// selection model back off.
	c := apply("Range")
	if err := catalog.ApplyVariant(c, "Calendar", "Standard"); err != nil || c.RangeMode {
		t.Errorf("Range -> Standard: err=%v RangeMode=%v", err, c.RangeMode)
	}
}

func TestMultiSectionDigitalClockVariantsRebuildColumns(t *testing.T) {
	apply := func(name string) *MultiSectionDigitalClock {
		t.Helper()
		c := NewMultiSectionDigitalClock("c")
		if err := catalog.ApplyVariant(c, "MultiSectionDigitalClock", name); err != nil {
			t.Fatalf("ApplyVariant %s: %v", name, err)
		}
		return c
	}

	if c := apply("Hour24"); c.AMPM || c.WithSeconds || len(c.hourValues) != 24 {
		t.Errorf("Hour24: ampm=%v seconds=%v hours=%d", c.AMPM, c.WithSeconds, len(c.hourValues))
	}
	// Hour12 must rebuild the hour column, not only flip the flag: the column
	// is what the designer sees.
	if c := apply("Hour12"); !c.AMPM || len(c.hourValues) != 12 {
		t.Errorf("Hour12: ampm=%v hours=%d, want true/12", c.AMPM, len(c.hourValues))
	}
	if c := apply("WithSeconds"); !c.WithSeconds || c.AMPM {
		t.Errorf("WithSeconds: seconds=%v ampm=%v", c.WithSeconds, c.AMPM)
	}

	c := apply("Hour12")
	if err := catalog.ApplyVariant(c, "MultiSectionDigitalClock", "Hour24"); err != nil || c.AMPM || len(c.hourValues) != 24 {
		t.Errorf("Hour12 -> Hour24: err=%v ampm=%v hours=%d", err, c.AMPM, len(c.hourValues))
	}
}

func TestAnalogClockVariantsSelectTheEditedComponent(t *testing.T) {
	want := map[string]ClockView{"Hours": ClockHours, "Minutes": ClockMinutes, "Seconds": ClockSeconds}
	for name, view := range want {
		c := NewAnalogClock("c")
		c.SetView(ClockSeconds)
		if name == "Seconds" {
			c.SetView(ClockHours)
		}
		if err := catalog.ApplyVariant(c, "AnalogClock", name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if c.View() != view {
			t.Errorf("%s: View=%v, want %v", name, c.View(), view)
		}
	}
}

// TestFieldAndPickerVariantsRegister covers the widgets whose variant names a
// resting form but pins nothing: each must resolve as a built-in and apply
// cleanly to a fresh instance of its catalog constructor.
func TestFieldAndPickerVariantsRegister(t *testing.T) {
	for _, c := range []struct{ base, variant string }{
		{"DurationPicker", "Picker"},
		{"DateTimeRangePicker", "Picker"},
		{"TimeRangePicker", "Picker"},
		{"DurationField", "Field"},
		{"DatePicker", "Picker"},
		{"TimePicker", "Picker"},
		{"DateTimePicker", "Picker"},
		{"DateRangePicker", "Picker"},
	} {
		v, ok := catalog.LookupVariant(c.base, c.variant)
		if !ok || !v.BuiltIn {
			t.Errorf("%s/%s: registered=%v builtin=%v", c.base, c.variant, ok, v.BuiltIn)
			continue
		}
		w, ok := catalog.Get(c.base)
		if !ok {
			t.Errorf("%s: not in the catalog", c.base)
			continue
		}
		if err := catalog.ApplyVariant(w.New("x"), c.base, c.variant); err != nil {
			t.Errorf("%s/%s: %v", c.base, c.variant, err)
		}
	}
}

func TestDigitalClockVariantsRebuildTheList(t *testing.T) {
	c := NewDigitalClock("c")
	if err := catalog.ApplyVariant(c, "DigitalClock", "Hour24"); err != nil {
		t.Fatal(err)
	}
	if c.AMPM {
		t.Fatal("Hour24: AMPM should be off")
	}
	if got := c.list.Button(1).Text; got != "00:30" {
		t.Errorf("Hour24 second entry = %q, want 00:30 (the list must rebuild with the format)", got)
	}
	if err := catalog.ApplyVariant(c, "DigitalClock", "Hour12"); err != nil {
		t.Fatal(err)
	}
	if !c.AMPM || c.list.Button(1).Text == "00:30" {
		t.Errorf("Hour12 -> AMPM=%v second entry %q", c.AMPM, c.list.Button(1).Text)
	}

	spec, _ := catalog.Get("DigitalClock")
	step, ok := spec.LookupField("StepMinutes")
	if !ok {
		t.Fatal("StepMinutes is not registered")
	}
	step.Set(c, 60)
	if len(c.options) != 24 {
		t.Errorf("a 60-minute step should list 24 entries, got %d", len(c.options))
	}
	step.Set(c, 0)
	if c.Step != time.Minute {
		t.Errorf("a step under 1 minute clamps to 1, got %v", c.Step)
	}
}

// TestSegmentedFieldVariantsSwitchTheFace: the segmented fields ship the
// shared field variant set and each variant pins the frame's Variant: Bare
// is the one-row cell face (shorter than the labelled Outlined field), and
// Outlined after Bare restores the outlined face — a variant pins its look,
// it does not leave the previous one behind. Field and Compact are gone.
func TestSegmentedFieldVariantsSwitchTheFace(t *testing.T) {
	for _, base := range []string{"DateField", "TimeField", "DateTimeField"} {
		for _, gone := range []string{"Field", "Compact"} {
			if _, ok := catalog.LookupVariant(base, gone); ok {
				t.Errorf("%s: retired variant %q still registered", base, gone)
			}
		}
		spec, _ := catalog.Get(base)
		w := spec.New("f")
		seg := segmentedOf(w)
		seg.SetLabel("Due")
		full := seg.Measure(render.Constraints{MaxW: 400, MaxH: 400})

		for _, c := range []struct {
			name string
			want theme.TextInputVariant
		}{{"Filled", theme.TextInputFilled}, {"Bare", theme.TextInputBare}, {"Outlined", theme.TextInputOutlined}} {
			if err := catalog.ApplyVariant(w, base, c.name); err != nil {
				t.Fatalf("%s %s: %v", base, c.name, err)
			}
			if got := seg.Variant(); got != c.want {
				t.Errorf("%s %s: Variant = %v, want %v", base, c.name, got, c.want)
			}
			got := seg.Measure(render.Constraints{MaxW: 400, MaxH: 400})
			switch c.name {
			case "Bare":
				if got.H >= full.H {
					t.Errorf("%s Bare: height %d should be under the outlined %d", base, got.H, full.H)
				}
			case "Outlined":
				if got.H != full.H {
					t.Errorf("%s Outlined after Bare: height %d, want the outlined %d", base, got.H, full.H)
				}
			}
		}
	}
}
