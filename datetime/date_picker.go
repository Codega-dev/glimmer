package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
)

// DatePicker is the date picker in every presentation. Mode selects Static (the
// Calendar and shared picker chrome in place, MUI's StaticDatePicker), Desktop
// (a DateField with a Calendar popup, DesktopDatePicker), Mobile (a DateField
// with a modal Calendar dialog, MobileDatePicker) or Auto (Mobile below 600dp,
// Desktop above; what [NewDatePicker] builds).
//
// **invariant:** the value, the Calendar's Selected and Field.Value stay in
// sync across the popup / dialog lifecycle. Calendar clicks publish through
// SubscribeChanged (Mobile only after OK); field edits forward into the
// calendar without re-opening it.
type DatePicker struct {
	*pickerShell[time.Time]

	Field *DateField // Desktop / Mobile; nil in Static and Auto
	cal   *Calendar  // nil in Auto
}

// NewDatePicker builds the responsive date picker (Auto). Pin a presentation
// with WithMode; the per-mode constructors below are the long form of
// NewDatePicker(id).WithMode(mode).
func NewDatePicker(id string) *DatePicker { return newDatePicker(id, Auto) }

// NewDatePickerStatic constructs a static date picker.
func NewDatePickerStatic(id string) *DatePicker { return newDatePicker(id, Static) }

// NewDatePickerDesktop constructs a desktop-flavor date picker. Click the
// field's calendar icon (or press Enter while focused) to open the popup;
// click outside to dismiss.
func NewDatePickerDesktop(id string) *DatePicker { return newDatePicker(id, Desktop) }

// NewDatePickerMobile constructs a mobile-flavor date picker.
func NewDatePickerMobile(id string) *DatePicker { return newDatePicker(id, Mobile) }

// WithMode rebuilds the picker in mode and returns it. Call it straight after
// construction, before placing the picker or subscribing: the rebuild
// discards any wiring done in the previous mode.
func (p *DatePicker) WithMode(mode Mode) *DatePicker {
	core.FireUnmount(p) // the parts of the mode it leaves
	p.init(p.ID(), mode)
	return p
}

func newDatePicker(id string, mode Mode) *DatePicker {
	p := &DatePicker{}
	p.init(id, mode)
	return p
}

func (p *DatePicker) init(id string, mode Mode) {
	if mode == Toolbar { // Toolbar is the DateRangePicker's presentation only
		mode = Desktop
	}
	p.pickerShell = newPickerShell[time.Time](id, nil)
	p.SetSelf(p)
	p.Field, p.cal = nil, nil
	if mode == Auto {
		p.configureAuto(func(id string, m Mode) pickerPart[time.Time] { return newDatePicker(id, m) })
		return
	}
	p.cal = NewCalendar(id + "-cal")
	h := pickerHooks[time.Time]{
		norm:   DateOnly,
		isZero: time.Time.IsZero,
		toBody: func(t time.Time) {
			p.cal.SetSelected(t)
			if !t.IsZero() {
				p.cal.SetDisplay(t)
			}
		},
		constrain:   func(c Constraints) { p.cal.Constraints = c },
		closeOnPick: true,
	}
	p.cal.SubscribeChanged(p.onBody)
	if mode == Static {
		h.setTitle = func(t time.Time) { p.SetTitleFromTime(t, LayoutLongDate) }
		p.configure(Static, p.cal, nil, h)
		return
	}
	p.Field = NewDateField(id + "-field")
	h.toFace = p.Field.SetValue
	h.constrain = func(c Constraints) {
		p.cal.Constraints = c
		p.Field.SetConstraints(c)
	}
	p.configure(mode, p.cal, p.Field, h)
	if mode == Desktop {
		p.Field.SubscribeChanged(p.onFace)
	}
	p.Field.OnMouseDown = p.openOnClick
}
