package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
)

// DateTimeField is a segmented date+time editor — MUI's DateTimeField.
// Combines DateField + TimeField segments under one outlined chrome.
//
// **invariant:** Value preserves the caller's Location. Comparisons
// against Constraints.Min/Max use full identity (no normalisation —
// the field is a "moment in time," not a date-only or time-only
// shape).
type DateTimeField struct {
	*segmentedField
}

// NewDateTimeField constructs a DateTimeField with the default
// [LayoutDateTime] layout — DateField's short date joined with TimeField's
// 12-hour time ("1/2/2006 3:04 PM", e.g. "5/28/2026 2:30 PM"). At read access it behaves and paints as read-only (no typing, cycling or clearing).
func NewDateTimeField(id string) *DateTimeField {
	d := &DateTimeField{
		segmentedField: newSegmentedField(id, LayoutDateTime, kindDateTime),
	}
	d.own(d)
	return d
}

// SetFormat updates the layout and re-parses segments.
func (d *DateTimeField) SetFormat(layout string) {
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
func (d *DateTimeField) SetConstraints(c Constraints) {
	d.constraints = c
	d.composeAndPublish()
	d.RepaintSelf()
}

// Constraints returns the current validation rules.
func (d *DateTimeField) Constraints() Constraints { return d.constraints }

// SetLocation sets the location used for compose.
func (d *DateTimeField) SetLocation(loc *time.Location) { d.loc = loc }

// Compile-time guard.
var _ core.Widget = (*DateTimeField)(nil)
