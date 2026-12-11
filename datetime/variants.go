package datetime

import "github.com/ricochet2200/glimmer/catalog"

// Built-in variants for the datetime family, registered from this file so the
// bases in catalog_register.go are Get-able first (the go tool runs init() in
// file-name order).
//
// The family shares one vocabulary. Surfaces that edit in place (Calendar,
// the clocks) are named for the shape they show; the segmented fields
// (DateField, TimeField, DateTimeField) ship the shared field set — Outlined,
// Filled, Bare — registered beside their bases in catalog_register.go;
// composite pickers are `Picker`. A responsive picker registers the wrapper
// that chooses Desktop or Mobile from the environment, so it has no scalar
// field of its own to pin: its variant names the resting form and anchors
// descendant styling.
func init() {
	registerCalendarVariants()
	registerMultiSectionDigitalClockVariants()
	registerAnalogClockVariants()
	registerDurationPickerVariants()
	registerDateTimeRangePickerVariants()
	registerTimeRangePickerVariants()
	registerDurationFieldVariants()
	registerDigitalClockVariants()
	registerDatePickerVariants()
	registerTimePickerVariants()
	registerDateTimePickerVariants()
	registerDateRangePickerVariants()
}

// registerCalendarVariants ships Standard, WeekNumbers and Range. The last two
// name shapes (an extra column, a two-click selection model), which is why they
// pin Features fields; FixedWeekRows stays on every property panel.
func registerCalendarVariants() {
	calendarInspector := []string{"FixedWeekRows"}
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Calendar",
		Name:    "Standard",
		Summary: "Single-date day grid under a month/year header with prev/next chevrons (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "DisplayWeekNumber", Value: false},
			{Field: "RangeMode", Value: false},
		},
		InspectorFields: calendarInspector,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Calendar",
		Name:    "WeekNumbers",
		Summary: "Day grid with an ISO week-number column on the left. Pins DisplayWeekNumber because the column is part of the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "DisplayWeekNumber", Value: true},
			{Field: "RangeMode", Value: false},
		},
		InspectorFields: calendarInspector,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Calendar",
		Name:    "Range",
		Summary: "Day grid that picks a start and an end date, tinting the days between. Pins RangeMode because it is a selection model, not a look.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "RangeMode", Value: true},
		},
		InspectorFields: []string{"DisplayWeekNumber", "FixedWeekRows"},
	})
}

// registerMultiSectionDigitalClockVariants ships Hour24, Hour12 and
// WithSeconds. Which columns exist is the widget's shape, so each pins the
// column toggles it decides (Features): Hour24 is the default and shows every
// field, Hour12 leaves WithSeconds to the instance, WithSeconds leaves AMPM.
func registerMultiSectionDigitalClockVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "MultiSectionDigitalClock",
		Name:    "Hour24",
		Summary: "Hour and minute columns on a 24-hour day (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "AMPM", Value: false},
			{Field: "WithSeconds", Value: false},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "MultiSectionDigitalClock",
		Name:    "Hour12",
		Summary: "Hours 1-12 with an AM/PM column. Pins AMPM because the extra column is part of the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "AMPM", Value: true},
		},
		InspectorFields: []string{"WithSeconds"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "MultiSectionDigitalClock",
		Name:    "WithSeconds",
		Summary: "Hour, minute and second columns. Pins WithSeconds because the extra column is part of the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "WithSeconds", Value: true},
		},
		InspectorFields: []string{"AMPM"},
	})
}

// registerAnalogClockVariants lifts the ClockView enum into Hours, Minutes and
// Seconds, the three components the hand can edit. Variant is the enum
// selector, which the gate's rule for pinning allows; AMPM stays an instance
// setting.
func registerAnalogClockVariants() {
	for _, v := range []struct {
		name    string
		view    ClockView
		summary string
	}{
		{"Hours", ClockHours, "The hand edits the hour (the resting look)."},
		{"Minutes", ClockMinutes, "The hand edits the minute."},
		{"Seconds", ClockSeconds, "The hand edits the second."},
	} {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:            "AnalogClock",
			Name:            v.name,
			Summary:         v.summary,
			FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: v.view}},
			InspectorFields: []string{"AMPM"},
		})
	}
}

// registerDurationPickerVariants ships Picker. A DurationPicker's unit columns
// are fixed when it is constructed, so there is no scalar to pin: the variant
// names the resting form and anchors descendant styling.
func registerDurationPickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DurationPicker",
		Name:    "Picker",
		Summary: "Duration field with a scroll column per unit beside it (the resting look).",
	})
}

// registerDateTimeRangePickerVariants ships Picker. The widget is two
// DateTimeFields in a row, so there is no scalar of its own to pin; the
// variant names the form and anchors descendant styling.
func registerDateTimeRangePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DateTimeRangePicker",
		Name:    "Picker",
		Summary: "Start and end date-time fields side by side (the resting look).",
	})
}

// registerTimeRangePickerVariants ships Picker. The widget is two TimeFields
// in a row, so there is no scalar of its own to pin; the variant names the
// form and anchors descendant styling.
func registerTimeRangePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TimeRangePicker",
		Name:    "Picker",
		Summary: "Start and end time fields side by side (the resting look).",
	})
}

// registerDurationFieldVariants ships Field. The unit list is fixed at
// construction and each unit is its own NumberInput, so there is no scalar of
// its own to pin; the variant names the form and anchors descendant styling.
func registerDurationFieldVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DurationField",
		Name:    "Field",
		Summary: "One numeric input per unit, side by side (the resting look).",
	})
}

// registerDigitalClockVariants ships Hour12 and Hour24. The clock format is
// the list's shape (every entry's label changes), so each pins AMPM; the step
// and the disabled-entry rule stay instance settings.
func registerDigitalClockVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DigitalClock",
		Name:    "Hour12",
		Summary: "One list of times with an AM/PM suffix (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "AMPM", Value: true},
		},
		InspectorFields: []string{"StepMinutes", "SkipDisabled"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DigitalClock",
		Name:    "Hour24",
		Summary: "One list of times on a 24-hour day.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "AMPM", Value: false},
		},
		InspectorFields: []string{"StepMinutes", "SkipDisabled"},
	})
}

// registerDatePickerVariants ships Picker. The registered constructor returns
// the responsive wrapper that chooses Desktop or Mobile from the environment,
// so there is no concrete widget for a field spec to reach; the variant names
// the resting form and anchors descendant styling.
func registerDatePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DatePicker",
		Name:    "Picker",
		Summary: "Date field with a calendar popup on desktop, a modal dialog on narrow widths (the resting look).",
	})
}

// registerTimePickerVariants ships Picker. The registered constructor returns
// the responsive wrapper that chooses Desktop or Mobile from the environment,
// so there is no concrete widget for a field spec to reach; the variant names
// the resting form and anchors descendant styling.
func registerTimePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TimePicker",
		Name:    "Picker",
		Summary: "Time field with a clock popup on desktop, a modal dialog on narrow widths (the resting look).",
	})
}

// registerDateTimePickerVariants ships Picker. The registered constructor
// returns the responsive wrapper that chooses Desktop or Mobile from the
// environment, so there is no concrete widget for a field spec to reach; the
// variant names the resting form and anchors descendant styling.
func registerDateTimePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DateTimePicker",
		Name:    "Picker",
		Summary: "Combined date and time field with a popup on desktop, a modal dialog on narrow widths (the resting look).",
	})
}

// registerDateRangePickerVariants ships Picker and Toolbar. Picker pins the
// responsive presentation (the resting look); Toolbar pins the button-and-
// popover presentation, whose Enabled and ReadOnly are the settings that
// still apply (Variant and Size do not: the trigger is always the toolbar look).
func registerDateRangePickerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DateRangePicker",
		Name:    "Picker",
		Summary: "Start and end date fields with a two-month calendar popup on desktop, a modal dialog on narrow widths (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "PickerMode", Value: Auto},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DateRangePicker",
		Name:    "Toolbar",
		Summary: "A toolbar button with a preset rail and a two-month popover; Apply commits.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "PickerMode", Value: Toolbar},
		},
		InspectorFields: []string{"Enabled", "ReadOnly"},
	})
}
