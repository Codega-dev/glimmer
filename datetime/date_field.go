package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
)

// DateField is a segmented date editor (no popup). MUI's DateField
// equivalent — type each part of the date directly; the calendar popup
// is opt-in via [DatePickerDesktop] / [DatePickerMobile].
//
// Variants supported (mirrors https://mui.com/x/react-date-pickers/date-field/):
//   - Format — Go reference-time layout (default [LayoutShortDate]).
//   - Clearable — adds a clear end-adornment.
//   - Constraints embedded — Min, Max, DisablePast, DisableFuture,
//     ShouldDisableDay/Month/Year.
//
// **invariant:** Value is normalised to midnight in the caller's
// Location before being stored — see [DateOnly]. OnChange emits the
// same form, so a downstream consumer can read date parts via
// [DateParts] without re-normalising.
type DateField struct {
	*segmentedField
}

// NewDateField constructs a DateField with the active locale's
// short-date layout. At read access it behaves and paints as read-only (no typing, cycling or clearing).
func NewDateField(id string) *DateField {
	d := &DateField{
		segmentedField: newSegmentedField(id, LayoutShortDate, kindDate),
	}
	d.own(d)
	return d
}

// SetFormat updates the layout and re-parses segments. Existing value
// is preserved (re-sliced into the new segments).
func (d *DateField) SetFormat(layout string) {
	v := d.Value()
	d.layoutStr = layout
	d.segments = parseLayout(layout)
	d.buf = make([]string, len(d.segments))
	d.val = make([]int, len(d.segments))
	for i := range d.val {
		d.val[i] = -1
	}
	d.focused = d.firstSelectable()
	if !v.IsZero() {
		d.SetValue(v)
	}
	d.RepaintSelf()
}

// SetConstraints replaces the validation rules.
func (d *DateField) SetConstraints(c Constraints) {
	d.constraints = c
	d.composeAndPublish()
	d.RepaintSelf()
}

// Constraints returns the current validation rules.
func (d *DateField) Constraints() Constraints { return d.constraints }

// SetLocation sets the location used when composing the date. Defaults
// to time.Local.
func (d *DateField) SetLocation(loc *time.Location) {
	d.loc = loc
}

// Compile-time guard.
var _ core.Widget = (*DateField)(nil)
