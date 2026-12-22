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
	// Each base registers here and the helper that ships its variants is called
	// right after, so base and variants are one registration order in one
	// function and never depend on file-name order.
	register(calendarSpec())
	registerCalendarVariants()
	register(analogClockSpec())
	registerAnalogClockVariants()
	register(digitalClockSpec())
	registerDigitalClockVariants()
	register(multiSectionDigitalClockSpec())
	registerMultiSectionDigitalClockVariants()
	register(durationFieldSpec())
	registerDurationFieldVariants()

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
	registerDatePickerVariants()
	register(timePickerSpec())
	registerTimePickerVariants()
	register(dateTimePickerSpec())
	registerDateTimePickerVariants()
	register(dateRangePickerSpec())
	registerDateRangePickerVariants()
	register(timeRangePickerSpec())
	registerTimeRangePickerVariants()
	register(dateTimeRangePickerSpec())
	registerDateTimeRangePickerVariants()
	register(durationPickerSpec())
	registerDurationPickerVariants()
}

func calendarSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "Calendar",
		Summary: "Month grid with year/month navigation — the date-selection surface the pickers embed. MUI X DateCalendar.",
		New:     func(id string) core.Widget { return NewCalendar(id) },
		Features: append([]catalog.FieldSpec{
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
			calendarVariantFieldSpec(),
			calendarViewsFieldSpec(),
			calendarOpenToFieldSpec(),
		}, limitSpecs(func(w core.Widget) { w.(*Calendar).Repaint() }, "")...),
	}
}

func analogClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "AnalogClock",
		Summary: "Clock-face time selection — drag the hands to pick hours and minutes. MUI X TimeClock.",
		New:     func(id string) core.Widget { return NewAnalogClock(id) },
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
		Features: append([]catalog.FieldSpec{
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
			analogClockViewsFieldSpec(),
			minutesStepFieldSpec(),
			secondsStepFieldSpec(),
		}, limitSpecs(func(w core.Widget) { w.(*AnalogClock).Repaint() }, "")...),
	}
}

func digitalClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DigitalClock",
		Summary: "Single scrollable list of times at a fixed step. MUI X DigitalClock.",
		New:     func(id string) core.Widget { return NewDigitalClock(id) },
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
		Features: append([]catalog.FieldSpec{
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
		}, limitSpecs(func(w core.Widget) { w.(*DigitalClock).Rebuild() }, " A time-only clock ignores it: there is no anchor for today.")...),
	}
}

func multiSectionDigitalClockSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "MultiSectionDigitalClock",
		Summary: "Hour / minute / meridiem columns scrolled independently. MUI X MultiSectionDigitalClock.",
		New:     func(id string) core.Widget { return NewMultiSectionDigitalClock(id) },
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
		Features: append([]catalog.FieldSpec{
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
			stepsFieldSpec(),
		}, limitSpecs(func(w core.Widget) { w.(*MultiSectionDigitalClock).Repaint() }, "")...),
	}
}

func durationFieldSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "DurationField",
		Summary:  "Segmented duration input over time.Duration (h/m/s sections). No direct MUI X counterpart.",
		New:      func(id string) core.Widget { return NewDurationField(id) },
		Fields:   []catalog.FieldSpec{durationValueFieldSpec()},
		Features: []catalog.FieldSpec{unitsFieldSpec()},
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
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
	}
}

func timePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "TimePicker",
		Summary: "Time field with a clock popup; responsive Desktop/Mobile flavor. MUI X TimePicker.",
		New:     func(id string) core.Widget { return NewTimePicker(id) },
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
	}
}

func dateTimePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DateTimePicker",
		Summary: "Combined date+time field and popup; responsive Desktop/Mobile flavor. MUI X DateTimePicker.",
		New:     func(id string) core.Widget { return NewDateTimePicker(id) },
		Fields:  []catalog.FieldSpec{valueFieldSpec()},
	}
}

func dateRangePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "DateRangePicker",
		Summary:  "Start/end date pair with a two-month calendar; responsive flavor. MUI X DateRangePicker.",
		New:      func(id string) core.Widget { return NewDateRangePicker(id) },
		Fields:   []catalog.FieldSpec{rangeValueFieldSpec()},
		Features: append(rangeFieldFeatures(), dateRangeModeFeature(), calendarsFieldSpec()),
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
		Fields:   []catalog.FieldSpec{rangeValueFieldSpec()},
		Features: rangeFieldFeatures(),
	}
}

func dateTimeRangePickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:     "DateTimeRangePicker",
		Summary:  "Start/end moment pair for spans that cross days. MUI X DateTimeRangePicker.",
		New:      func(id string) core.Widget { return NewDateTimeRangePicker(id) },
		Fields:   []catalog.FieldSpec{rangeValueFieldSpec()},
		Features: rangeFieldFeatures(),
	}
}

func durationPickerSpec() catalog.Widget {
	return catalog.Widget{
		Name:    "DurationPicker",
		Summary: "Duration field with a stepper popup over time.Duration. No direct MUI X counterpart.",
		New:     func(id string) core.Widget { return NewDurationPicker(id) },
		Fields:  []catalog.FieldSpec{durationValueFieldSpec()},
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
		Fields:   append(fields, valueFieldSpec()),
		Features: append(features, constraintsFieldSpec()),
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

// timeValuer is the Value/SetValue pair every time.Time datetime widget
// carries — directly on the clocks and the segmented fields, promoted from the
// picker shells onto the pickers.
type timeValuer interface {
	Value() time.Time
	SetValue(time.Time)
}

// durationValuer is the Value/SetValue pair DurationField and DurationPicker
// carry over time.Duration.
type durationValuer interface {
	Value() time.Duration
	SetValue(time.Duration)
}

// rangeValuer is the Value/SetValue pair the three range pickers carry over
// datetime.Range.
type rangeValuer interface {
	Value() Range
	SetValue(Range)
}

// constraintsEditor is the Constraints/SetConstraints pair the segmented
// fields carry.
type constraintsEditor interface {
	Constraints() Constraints
	SetConstraints(Constraints)
}

// valueFieldSpec is the Value output every time.Time datetime widget carries:
// the moment currently held, zero when nothing has been picked.
func valueFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Value", Label: "Value", Type: catalog.FieldString, Default: time.Time{},
		Doc: "The moment currently held; zero when nothing has been picked.",
		Get: func(w core.Widget) any { return w.(timeValuer).Value() },
		Set: func(w core.Widget, v any) { w.(timeValuer).SetValue(v.(time.Time)) },
	}
}

// durationValueFieldSpec is the Value output of the duration widgets.
func durationValueFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Value", Label: "Value", Type: catalog.FieldString, Default: time.Duration(0),
		Doc: "The duration currently held; zero when nothing has been entered.",
		Get: func(w core.Widget) any { return w.(durationValuer).Value() },
		Set: func(w core.Widget, v any) { w.(durationValuer).SetValue(v.(time.Duration)) },
	}
}

// rangeValueFieldSpec is the Value output of the range pickers.
func rangeValueFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Value", Label: "Value", Type: catalog.FieldString, Default: Range{},
		Doc: "The selected start/end pair.",
		Get: func(w core.Widget) any { return w.(rangeValuer).Value() },
		Set: func(w core.Widget, v any) { w.(rangeValuer).SetValue(v.(Range)) },
	}
}

// constraintsFieldSpec is the Constraints surface of the segmented fields:
// the whole validation rule set as one value.
func constraintsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Constraints", Label: "Constraints", Type: catalog.FieldString, Default: Constraints{},
		Doc: "The validation rule set: min/max bounds, past/future disabling and the per-day/month/year/time predicates.",
		Get: func(w core.Widget) any { return w.(constraintsEditor).Constraints() },
		Set: func(w core.Widget, v any) { w.(constraintsEditor).SetConstraints(v.(Constraints)) },
	}
}

// constraintsOf reaches the embedded Constraints of the four widgets sharing
// the limit set.
func constraintsOf(w core.Widget) *Constraints {
	switch c := w.(type) {
	case *AnalogClock:
		return &c.Constraints
	case *Calendar:
		return &c.Constraints
	case *DigitalClock:
		return &c.Constraints
	case *MultiSectionDigitalClock:
		return &c.Constraints
	}
	return nil
}

// limitSpecs is the Min/Max/DisablePast/DisableFuture limit set the clocks
// and Calendar share. sync runs after each write so the widget can rebuild
// or repaint around the new limits; clockNote, when non-empty, is appended to
// the disable docs (DigitalClock ignores both flags).
func limitSpecs(sync func(core.Widget), clockNote string) []catalog.FieldSpec {
	pastDoc := "Rejects values before today."
	futureDoc := "Rejects values after today."
	if clockNote != "" {
		pastDoc += clockNote
		futureDoc += clockNote
	}
	return []catalog.FieldSpec{
		{
			Name: "Min", Label: "Earliest", Type: catalog.FieldString, Default: time.Time{},
			Doc: "Earliest selectable value; zero means no lower bound.",
			Get: func(w core.Widget) any { return constraintsOf(w).Min },
			Set: func(w core.Widget, v any) { constraintsOf(w).Min = v.(time.Time); sync(w) },
		},
		{
			Name: "Max", Label: "Latest", Type: catalog.FieldString, Default: time.Time{},
			Doc: "Latest selectable value; zero means no upper bound.",
			Get: func(w core.Widget) any { return constraintsOf(w).Max },
			Set: func(w core.Widget, v any) { constraintsOf(w).Max = v.(time.Time); sync(w) },
		},
		{
			Name: "DisablePast", Label: "Disable past", Type: catalog.FieldBool, Default: false,
			Doc: pastDoc,
			Get: func(w core.Widget) any { return constraintsOf(w).DisablePast },
			Set: func(w core.Widget, v any) { constraintsOf(w).DisablePast = v.(bool); sync(w) },
		},
		{
			Name: "DisableFuture", Label: "Disable future", Type: catalog.FieldBool, Default: false,
			Doc: futureDoc,
			Get: func(w core.Widget) any { return constraintsOf(w).DisableFuture },
			Set: func(w core.Widget, v any) { constraintsOf(w).DisableFuture = v.(bool); sync(w) },
		},
	}
}

// calendarViewsOptions lists the sub-view options the Calendar's Views and
// OpenTo fields share.
var calendarViewsOptions = []catalog.FieldOption{
	{Value: ViewDay, Label: "Day"},
	{Value: ViewMonth, Label: "Month"},
	{Value: ViewYear, Label: "Year"},
}

// calendarVariantFieldSpec is the Calendar's own sub-view selector.
func calendarVariantFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Variant", Label: "View", Type: catalog.FieldEnum, Default: ViewDay,
		Doc:     "Which sub-view the calendar shows: the day grid, the month grid or the year grid.",
		Options: calendarViewsOptions,
		Get:     func(w core.Widget) any { return w.(*Calendar).Variant() },
		Set:     func(w core.Widget, v any) { w.(*Calendar).SetVariant(v.(CalendarView)) },
	}
}

// calendarViewsFieldSpec is the Calendar's sub-view cycle list.
func calendarViewsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Views", Label: "Views", Type: catalog.FieldString, Default: []CalendarView{ViewDay},
		Doc: "Which sub-views the header cycles through, in order; empty falls back to day, month and year.",
		Get: func(w core.Widget) any { return w.(*Calendar).Views },
		Set: func(w core.Widget, v any) {
			c := w.(*Calendar)
			c.Views = v.([]CalendarView)
			c.Repaint()
		},
	}
}

// calendarOpenToFieldSpec is the Calendar's opening sub-view.
func calendarOpenToFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "OpenTo", Label: "Opens to", Type: catalog.FieldEnum, Default: ViewDay,
		Doc:     "Which view the calendar renders on first show; clamped to the day grid when not present in Views.",
		Options: calendarViewsOptions,
		Get:     func(w core.Widget) any { return w.(*Calendar).OpenTo },
		Set: func(w core.Widget, v any) {
			c := w.(*Calendar)
			c.OpenTo = v.(CalendarView)
			c.Repaint()
		},
	}
}

// analogClockViewsFieldSpec is the AnalogClock's component cycle list.
func analogClockViewsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Views", Label: "Views", Type: catalog.FieldString, Default: []ClockView{ClockHours, ClockMinutes},
		Doc: "Which components the picker cycles through after each commit; defaults to hours and minutes.",
		Get: func(w core.Widget) any { return w.(*AnalogClock).Views },
		Set: func(w core.Widget, v any) {
			c := w.(*AnalogClock)
			c.Views = v.([]ClockView)
			c.Repaint()
		},
	}
}

// minutesStepFieldSpec is the AnalogClock's minutes-face tick density.
func minutesStepFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "MinutesStep", Label: "Minutes step", Type: catalog.FieldInt, Default: 1,
		Doc: "Tick density of the minutes face in minutes; anything under 1 reads as 1.",
		Get: func(w core.Widget) any { return w.(*AnalogClock).MinutesStep },
		Set: func(w core.Widget, v any) {
			c := w.(*AnalogClock)
			c.MinutesStep = v.(int)
			c.Repaint()
		},
	}
}

// secondsStepFieldSpec is the AnalogClock's seconds-face tick density.
func secondsStepFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "SecondsStep", Label: "Seconds step", Type: catalog.FieldInt, Default: 1,
		Doc: "Tick density of the seconds face in seconds; anything under 1 reads as 1.",
		Get: func(w core.Widget) any { return w.(*AnalogClock).SecondsStep },
		Set: func(w core.Widget, v any) {
			c := w.(*AnalogClock)
			c.SecondsStep = v.(int)
			c.Repaint()
		},
	}
}

// stepsFieldSpec is the MultiSectionDigitalClock's per-column granularity.
func stepsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Steps", Label: "Steps", Type: catalog.FieldString, Default: ClockSteps{Hours: 1, Minutes: 5, Seconds: 5},
		Doc: "Per-column granularity in hours, minutes and seconds; zero values fall back to 1.",
		Get: func(w core.Widget) any { return w.(*MultiSectionDigitalClock).Steps },
		Set: func(w core.Widget, v any) {
			c := w.(*MultiSectionDigitalClock)
			c.Steps = v.(ClockSteps)
			c.Rebuild()
			c.Repaint()
		},
	}
}

// unitsFieldSpec is the DurationField's unit columns.
func unitsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Units", Label: "Units", Type: catalog.FieldString, Default: []DurationUnit{UnitHour, UnitMinute},
		Doc: "The units the field edits, in order; the input columns are built at construction.",
		Get: func(w core.Widget) any { return w.(*DurationField).Units },
		Set: func(w core.Widget, v any) { w.(*DurationField).Units = v.([]DurationUnit) },
	}
}

// calendarsFieldSpec is the DateRangePicker's Static-mode calendar count.
func calendarsFieldSpec() catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: "Calendars", Label: "Calendars", Type: catalog.FieldInt, Default: 0,
		Doc: "How many side-by-side calendars the Static presentation shows; the responsive picker picks its own.",
		Get: func(w core.Widget) any { return w.(*DateRangePicker).Calendars },
		Set: func(w core.Widget, v any) { w.(*DateRangePicker).Calendars = v.(int) },
	}
}
