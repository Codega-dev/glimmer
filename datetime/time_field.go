package datetime

import (
	"github.com/ricochet2200/glimmer/core"
)

// TimeField is a segmented time-of-day editor — MUI's TimeField. Type
// each part of the time; the clock popup is opt-in via
// [TimePickerDesktop] / [TimePickerMobile].
//
// Variants supported (mirrors https://mui.com/x/react-date-pickers/time-field/):
//   - Format — Go reference-time layout (default [LayoutTime12]).
//   - AMPM — whether the field carries an AM/PM segment (auto-derived
//     from Format; toggle [LayoutTime24] for 24-hour).
//   - Clearable — adds a clear end-adornment.
//   - Constraints embedded — Min, Max, ShouldDisableTime.
//
// **invariant:** Value carries the year-2 UTC sentinel form ([TimeOnly])
// whenever IsSet(Value) returns true. OnChange emits the same form so
// consumers can read clock parts via [TimeParts] without re-normalising.
type TimeField struct {
	*segmentedField
}

// NewTimeField constructs a TimeField with the locale's 12-hour layout
// (with AM/PM). At read access it behaves and paints as read-only (no typing, cycling or clearing).
func NewTimeField(id string) *TimeField {
	t := &TimeField{
		segmentedField: newSegmentedField(id, LayoutTime12, kindTime),
	}
	t.own(t)
	return t
}

// SetFormat updates the layout and re-parses segments.
func (t *TimeField) SetFormat(layout string) {
	v := t.Value()
	t.layoutStr = layout
	t.segments = parseLayout(layout)
	t.buf = make([]string, len(t.segments))
	t.val = make([]int, len(t.segments))
	for i := range t.val {
		t.val[i] = -1
	}
	t.focused = t.firstSelectable()
	if !v.IsZero() {
		t.SetValue(v)
	}
	t.RepaintSelf()
}

// SetConstraints replaces the validation rules.
func (t *TimeField) SetConstraints(c Constraints) {
	t.constraints = c
	t.composeAndPublish()
	t.RepaintSelf()
}

// Constraints returns the current validation rules.
func (t *TimeField) Constraints() Constraints { return t.constraints }

// Compile-time guard.
var _ core.Widget = (*TimeField)(nil)
