package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// The datetime family registers mostly constructor-only, like charts: each
// widget's configurable surface (formats, locales, min/max, shortcuts) is set
// in code. The segmented fields and the range pickers are the exception: they
// carry the shared field specs (inputs.FieldSpecs), because they are fields
// drawn through TextInput's frame. Registering is what makes them
// exist outside this package — placeable in a host palette, nameable on a
// ticket, resolvable to a badge. Before this init the whole family was
// invisible to all three: built, themed, tested, and unreachable.
//
// The composite pickers register their RESPONSIVE constructor (the one that
// picks Desktop or Mobile from the environment), not the per-flavor ones:
// Desktop/Mobile/Static are the same widget answering different pointers, and
// tripling the palette with flavor entries would make a person choose what the
// runtime already knows.
func init() {
	register(calendarSpec())
	register(analogClockSpec())
	register(digitalClockSpec())
	register(multiSectionDigitalClockSpec())
	register(durationFieldSpec())

	// The three segmented fields share one spec set (segmentedOf reaches their
	// common base); only the name, summary and constructor differ. Each ships
	// the shared field variant set (Outlined default, Filled, Bare), from this
	// init so the order never depends on file names. Literal bases so the
	// static variant-audit sees the registrations.
	register(dateFieldSpec())
	catalog.RegisterEnumVariants("DateField", "Variant", inputs.FieldVariantPairs())
	register(timeFieldSpec())
	catalog.RegisterEnumVariants("TimeField", "Variant", inputs.FieldVariantPairs())
	register(dateTimeFieldSpec())
	catalog.RegisterEnumVariants("DateTimeField", "Variant", inputs.FieldVariantPairs())

	// The composite pickers register their responsive (Auto) constructor, not the
	// per-mode ones: see the note on init.
	register(datePickerSpec())
	register(timePickerSpec())
	register(dateTimePickerSpec())
	register(dateRangePickerSpec())
	register(timeRangePickerSpec())
	register(dateTimeRangePickerSpec())
	register(durationPickerSpec())
}

func calendarSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "Calendar",
		Summary: "Month grid with year/month navigation — the date-selection surface the pickers embed. MUI X DateCalendar.",
		New:     func(id string) core.Widget { return NewCalendar(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "DisplayWeekNumber", Label: "Week numbers", Type: catalog.FieldBool, Default: false,
				Doc: "Adds an ISO week-number column to the left of the day grid.",
				Get: func(w core.Widget) any { return w.(*Calendar).DisplayWeekNumber },
				Set: func(w core.Widget, v any) { c := w.(*Calendar); c.DisplayWeekNumber = v.(bool); c.Repaint() },
			},
			{
				Name: "FixedWeekRows", Label: "Week rows", Type: catalog.FieldInt, Default: 6,
				Doc: "Minimum week rows in the day grid; 6 keeps the grid height stable across months, 0 lets short months collapse.",
				Get: func(w core.Widget) any { return w.(*Calendar).FixedWeekRows },
				Set: func(w core.Widget, v any) { c := w.(*Calendar); c.FixedWeekRows = v.(int); c.Repaint() },
			},
			{
				Name: "RangeMode", Label: "Range selection", Type: catalog.FieldBool, Default: false,
				Doc: "Two clicks pick a start and an end; the days between are tinted.",
				Get: func(w core.Widget) any { return w.(*Calendar).RangeMode },
				Set: func(w core.Widget, v any) { c := w.(*Calendar); c.RangeMode = v.(bool); c.Repaint() },
			},
		},
	}
}

func analogClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "AnalogClock",
		Summary: "Clock-face time selection — drag the hands to pick hours and minutes. MUI X TimeClock.",
		New:     func(id string) core.Widget { return NewAnalogClock(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Component", Type: catalog.FieldEnum, Default: ClockHours,
				Doc: "Which component the hand edits: hours, minutes or seconds. A picker cycles it after each commit.",
				Options: []catalog.FieldOption{
					{Value: ClockHours, Label: "Hours"},
					{Value: ClockMinutes, Label: "Minutes"},
					{Value: ClockSeconds, Label: "Seconds"},
				},
				Get: func(w core.Widget) any { return w.(*AnalogClock).Variant() },
				Set: func(w core.Widget, v any) { w.(*AnalogClock).SetVariant(v.(ClockVariant)) },
			},
			{
				Name: "AMPM", Label: "AM/PM toggle", Type: catalog.FieldBool, Default: true,
				Doc: "Adds a small AM/PM toggle below the face.",
				Get: func(w core.Widget) any { return w.(*AnalogClock).AMPM },
				Set: func(w core.Widget, v any) { c := w.(*AnalogClock); c.AMPM = v.(bool); c.Repaint() },
			},
		},
	}
}

func digitalClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DigitalClock",
		Summary: "Single scrollable list of times at a fixed step. MUI X DigitalClock.",
		New:     func(id string) core.Widget { return NewDigitalClock(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "AMPM", Label: "12-hour", Type: catalog.FieldBool, Default: true,
				Doc: "Entries read 12-hour with an AM/PM suffix; off reads 24-hour.",
				Get: func(w core.Widget) any { return w.(*DigitalClock).AMPM },
				Set: func(w core.Widget, v any) { c := w.(*DigitalClock); c.AMPM = v.(bool); c.Rebuild() },
			},
			{
				Name: "StepMinutes", Label: "Step (minutes)", Type: catalog.FieldInt, Default: 30,
				Doc: "Minutes between entries; anything under 1 reads as 1.",
				Get: func(w core.Widget) any { return int(w.(*DigitalClock).Step / time.Minute) },
				Set: func(w core.Widget, v any) {
					c := w.(*DigitalClock)
					c.Step = time.Duration(max(v.(int), 1)) * time.Minute
					c.Rebuild()
				},
			},
			{
				Name: "SkipDisabled", Label: "Hide disabled", Type: catalog.FieldBool, Default: false,
				Doc: "Leaves out entries that fail validation instead of painting them disabled.",
				Get: func(w core.Widget) any { return w.(*DigitalClock).SkipDisabled },
				Set: func(w core.Widget, v any) { c := w.(*DigitalClock); c.SkipDisabled = v.(bool); c.Rebuild() },
			},
		},
	}
}

func multiSectionDigitalClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "MultiSectionDigitalClock",
		Summary: "Hour / minute / meridiem columns scrolled independently. MUI X MultiSectionDigitalClock.",
		New:     func(id string) core.Widget { return NewMultiSectionDigitalClock(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "AMPM", Label: "12-hour", Type: catalog.FieldBool, Default: false,
				Doc: "Adds an AM/PM column and limits the hour column to 12 entries.",
				Get: func(w core.Widget) any { return w.(*MultiSectionDigitalClock).AMPM },
				Set: func(w core.Widget, v any) {
					c := w.(*MultiSectionDigitalClock)
					c.AMPM = v.(bool)
					c.Rebuild()
					c.Repaint()
				},
			},
			{
				Name: "WithSeconds", Label: "Seconds column", Type: catalog.FieldBool, Default: false,
				Doc: "Adds a seconds column between minutes and AM/PM.",
				Get: func(w core.Widget) any { return w.(*MultiSectionDigitalClock).WithSeconds },
				Set: func(w core.Widget, v any) {
					c := w.(*MultiSectionDigitalClock)
					c.WithSeconds = v.(bool)
					c.Rebuild()
					c.Repaint()
				},
			},
		},
	}
}

func durationFieldSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DurationField",
		Summary: "Segmented duration input over time.Duration (h/m/s sections). No direct MUI X counterpart.",
		New:     func(id string) core.Widget { return NewDurationField(id) },
	}
}

func dateFieldSpec() catalog.Widget {
	w := segmentedFieldWidget()
	w.Name = "DateField"
	w.Summary = "Keyboard-first segmented date input (DD/MM/YYYY sections). MUI X DateField."
	w.New = func(id string) core.Widget { return NewDateField(id) }
	return w
}

func timeFieldSpec() catalog.Widget {
	w := segmentedFieldWidget()
	w.Name = "TimeField"
	w.Summary = "Keyboard-first segmented time input. MUI X TimeField."
	w.New = func(id string) core.Widget { return NewTimeField(id) }
	return w
}

func dateTimeFieldSpec() catalog.Widget {
	w := segmentedFieldWidget()
	w.Name = "DateTimeField"
	w.Summary = "Keyboard-first segmented date+time input. MUI X DateTimeField."
	w.New = func(id string) core.Widget { return NewDateTimeField(id) }
	return w
}

func datePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DatePicker",
		Summary: "Date field with a calendar popup; responsive Desktop/Mobile flavor. MUI X DatePicker.",
		New:     func(id string) core.Widget { return NewDatePicker(id) },
	}
}

func timePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "TimePicker",
		Summary: "Time field with a clock popup; responsive Desktop/Mobile flavor. MUI X TimePicker.",
		New:     func(id string) core.Widget { return NewTimePicker(id) },
	}
}

func dateTimePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DateTimePicker",
		Summary: "Combined date+time field and popup; responsive Desktop/Mobile flavor. MUI X DateTimePicker.",
		New:     func(id string) core.Widget { return NewDateTimePicker(id) },
	}
}

func dateRangePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "DateRangePicker",
		Summary:  "Start/end date pair with a two-month calendar; responsive flavor. MUI X DateRangePicker.",
		New:      func(id string) core.Widget { return NewDateRangePicker(id) },
		Features: append(rangeFieldFeatures(), dateRangeModeFeature()),
	}
}

// dateRangeModeOptions lists the DateRangePicker presentations; Auto is the
// responsive default.
var dateRangeModeOptions = []catalog.FieldOption{
	{Value: Auto, Label: "Responsive"},
	{Value: Static, Label: "Static"},
	{Value: Desktop, Label: "Desktop"},
	{Value: Mobile, Label: "Mobile"},
	{Value: Toolbar, Label: "Toolbar"},
}

// dateRangeModeFeature is the Mode selector: its Set rebuilds the picker
// through WithMode, which keeps the picker-level settings.
func dateRangeModeFeature() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "PickerMode", Label: "Mode", Type: catalog.FieldEnum, Default: Auto,
		Doc:     "How the picker presents its body: responsive (Mobile below 600dp, Desktop above), Static (calendars in place), Desktop (two fields, popup), Mobile (summary field, dialog) or Toolbar (a button opening a popover with a preset rail and Apply).",
		Options: dateRangeModeOptions,
		Get:     func(w core.Widget) any { return w.(*DateRangePicker).PickerMode() },
		Set:     func(w core.Widget, v any) { w.(*DateRangePicker).SetPickerMode(v.(Mode)) },
	}
}

func timeRangePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "TimeRangePicker",
		Summary:  "Start/end time pair sharing one popup. MUI X TimeRangePicker.",
		New:      func(id string) core.Widget { return NewTimeRangePicker(id) },
		Features: rangeFieldFeatures(),
	}
}

func dateTimeRangePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "DateTimeRangePicker",
		Summary:  "Start/end moment pair for spans that cross days. MUI X DateTimeRangePicker.",
		New:      func(id string) core.Widget { return NewDateTimeRangePicker(id) },
		Features: rangeFieldFeatures(),
	}
}

func durationPickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DurationPicker",
		Summary: "Duration field with a stepper popup over time.Duration. No direct MUI X counterpart.",
		New:     func(id string) core.Widget { return NewDurationPicker(id) },
	}
}

// register stamps the datetime category and constructor name onto w and
// registers it.
func register(w catalog.Widget) {
	w.Category = "datetime"
	w.Qualifier = "datetime"
	w.Constructor = "New" + w.Name
	catalog.Register(w)
}

// segmentedFieldWidget is the spec set shared by DateField, TimeField and
// DateTimeField: the shared field specs (inputs.FieldSpecs — Label,
// HelperText, ErrorText; Variant, Size, Required, Error, Enabled, ReadOnly),
// which write the frame the field draws through, plus the value signal and
// output. The sync keeps the field a focus stop only while it is enabled.
func segmentedFieldWidget() catalog.Widget {
	fields, features := inputs.FieldSpecs(
		func(w core.Widget) *inputs.TextInput { return segmentedOf(w).frame },
		func(w core.Widget) { segmentedOf(w).syncFromFrame() },
	)
	return catalog.Widget{
		Signals: []catalog.SignalEntry{{Name: "Changed", ParamType: "time.Time"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "time.Time",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "time.Time",
		}},
		Fields:   fields,
		Features: features,
	}
}

// rangeFieldFeatures is the range pickers' field-level surface: the
// Variant, Size, Enabled and ReadOnly features of inputs.FieldSpecs — the
// same names, labels, docs, defaults and option lists — reaching the
// picker, which applies each to every field it holds.
func rangeFieldFeatures() []catalog.FieldSpec {
	host := func(w core.Widget) rangeFieldHost { return w.(rangeFieldHost) }
	// The frame accessor is never called: every Get and Set kept below is
	// replaced with the picker's.
	_, shared := inputs.FieldSpecs(func(core.Widget) *inputs.TextInput { return nil }, nil)
	var out []catalog.FieldSpec
	for _, f := range shared {
		switch f.Name {
		case "Variant":
			f.Get = func(w core.Widget) any { return host(w).Variant() }
			f.Set = func(w core.Widget, v any) { host(w).SetVariant(v.(theme.TextInputVariant)) }
		case "Size":
			f.Get = func(w core.Widget) any { return host(w).Size() }
			f.Set = func(w core.Widget, v any) { host(w).SetSize(v.(theme.TextInputSize)) }
		case "Enabled":
			f.Get = func(w core.Widget) any { return host(w).Enabled() }
			f.Set = func(w core.Widget, v any) { host(w).SetEnabled(v.(bool)) }
		case "ReadOnly":
			f.Get = func(w core.Widget) any { return host(w).ReadOnly() }
			f.Set = func(w core.Widget, v any) { host(w).SetReadOnly(v.(bool)) }
		default:
			continue
		}
		out = append(out, f)
	}
	return out
}

// segmentedOf reaches the shared base of the three segmented fields, so one set
// of specs serves DateField, TimeField and DateTimeField.
func segmentedOf(w core.Widget) *segmentedField {
	switch f := w.(type) {
	case *DateField:
		return f.segmentedField
	case *TimeField:
		return f.segmentedField
	case *DateTimeField:
		return f.segmentedField
	}
	return nil
}
