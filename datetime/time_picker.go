package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
)

// ClockKind selects which clock body a Time / DateTime picker renders.
type ClockKind int

const (
	ClockDigital      ClockKind = iota // single scroll column
	ClockAnalog                        // circular face
	ClockDigitalMulti                  // multi-column scroll
)

// makeClock builds the body widget for the given kind.
func makeClock(id string, kind ClockKind) core.Widget {
	switch kind {
	case ClockAnalog:
		return NewAnalogClock(id)
	case ClockDigitalMulti:
		return NewMultiSectionDigitalClock(id)
	default:
		return NewDigitalClock(id)
	}
}

// clockBody is the union of clock-widget surfaces used by composite
// time pickers. Each backing widget implements these methods.
type clockBody interface {
	core.Widget
	Value() time.Time
	SetValue(time.Time)
	SubscribeChanged(func(time.Time)) func()
}

// defaultClockKind is the clock a mode uses unless the caller names one:
// analog for Static and Mobile (MUI's defaults), digital for Desktop.
func defaultClockKind(mode Mode) ClockKind {
	if mode == Desktop {
		return ClockDigital
	}
	return ClockAnalog
}

// TimePicker is the time picker in every presentation: Static (a clock body in
// the shared chrome, MUI's StaticTimePicker), Desktop (a TimeField with a clock
// popup), Mobile (a TimeField with a modal clock dialog) or Auto (what
// [NewTimePicker] builds). The clock defaults per [defaultClockKind].
//
// **invariant:** value carries the time-only sentinel form ([TimeOnly])
// whenever IsSet(value) returns true. The clock body's SubscribeChanged feeds
// writes through the same normalisation as SetValue.
type TimePicker struct {
	*pickerShell[time.Time]

	Field *TimeField // Desktop / Mobile; nil in Static and Auto
	clock clockBody  // nil in Auto
}

// NewTimePicker builds the responsive time picker (Auto): Mobile below 600dp
// with the analog clock, Desktop at or above with the digital clock.
func NewTimePicker(id string) *TimePicker { return newTimePicker(id, Auto, ClockAnalog) }

// NewTimePickerStatic constructs a static time picker with the analog clock.
func NewTimePickerStatic(id string) *TimePicker { return NewTimePickerStaticKind(id, ClockAnalog) }

// NewTimePickerStaticKind constructs a static time picker with an explicit clock.
func NewTimePickerStaticKind(id string, kind ClockKind) *TimePicker {
	return newTimePicker(id, Static, kind)
}

// NewTimePickerDesktop constructs a desktop-flavor time picker (digital clock).
func NewTimePickerDesktop(id string) *TimePicker { return NewTimePickerDesktopKind(id, ClockDigital) }

// NewTimePickerDesktopKind builds a desktop-flavor picker with an explicit clock.
func NewTimePickerDesktopKind(id string, kind ClockKind) *TimePicker {
	return newTimePicker(id, Desktop, kind)
}

// NewTimePickerMobile builds a mobile-flavor time picker (analog clock).
func NewTimePickerMobile(id string) *TimePicker { return NewTimePickerMobileKind(id, ClockAnalog) }

// NewTimePickerMobileKind builds a mobile-flavor picker with an explicit clock.
func NewTimePickerMobileKind(id string, kind ClockKind) *TimePicker {
	return newTimePicker(id, Mobile, kind)
}

// WithMode rebuilds the picker in mode with that mode's default clock and
// returns it. Call it straight after construction; the rebuild discards any
// wiring done in the previous mode.
func (p *TimePicker) WithMode(mode Mode) *TimePicker {
	core.FireUnmount(p) // the parts of the mode it leaves
	p.init(p.ID(), mode, defaultClockKind(mode))
	return p
}

func newTimePicker(id string, mode Mode, kind ClockKind) *TimePicker {
	p := &TimePicker{}
	p.init(id, mode, kind)
	return p
}

func timeOnlyOrZero(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return TimeOnly(t)
}

func (p *TimePicker) init(id string, mode Mode, kind ClockKind) {
	if mode == Toolbar { // Toolbar is the DateRangePicker's presentation only
		mode = Desktop
	}
	p.pickerShell = newPickerShell[time.Time](id, nil)
	p.SetSelf(p)
	p.Field, p.clock = nil, nil
	if mode == Auto {
		p.configureAuto(func(id string, m Mode) pickerPart[time.Time] {
			return newTimePicker(id, m, defaultClockKind(m))
		})
		return
	}
	p.clock = makeClock(id+"-clock", kind).(clockBody)
	h := pickerHooks[time.Time]{
		norm:        timeOnlyOrZero,
		isZero:      time.Time.IsZero,
		toBody:      p.clock.SetValue,
		closeOnPick: true,
	}
	p.clock.SubscribeChanged(p.onBody)
	if mode == Static {
		h.setTitle = func(t time.Time) { p.SetTitleFromTime(t, LayoutTime12) }
		p.configure(Static, p.clock, nil, h)
		return
	}
	p.Field = NewTimeField(id + "-field")
	h.toFace = p.Field.SetValue
	h.constrain = p.Field.SetConstraints
	p.configure(mode, p.clock, p.Field, h)
	if mode == Desktop {
		p.Field.SubscribeChanged(p.onFace)
	}
	p.Field.OnMouseDown = p.openOnClick
}
