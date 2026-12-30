package datetime

import (
	"github.com/ricochet2200/glimmer/clock"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// dateTimeBody bundles a Calendar + clock for the combined picker.
type dateTimeBody struct {
	*core.BaseWidget
	cal     *Calendar
	clock   clockBody
	row     *inputs.Container
	value   time.Time
	loc     *time.Location
	changed core.Publisher[time.Time]
}

func newDateTimeBody(id string, kind ClockKind) *dateTimeBody {
	b := &dateTimeBody{
		BaseWidget: core.NewBaseWidget(id),
		cal:        NewCalendar(id + "-cal"),
		clock:      makeClock(id+"-clock", kind).(clockBody),
		loc:        time.Local,
	}
	b.SetSelf(b)
	b.row = inputs.NewContainer(id + "-row")
	// Plain host: the shell's card is the picker's only surface, and the
	// row keeps the Filled variant's InsetUnitLg padding as its own style,
	// so the body's size is unchanged.
	b.row.SetVariant(theme.ContainerPlain)
	rowPad := theme.Active().Tokens.Space(theme.InsetUnitLg)
	b.row.SetStyle(&render.Style{Padding: render.Box{Left: rowPad, Top: rowPad, Right: rowPad, Bottom: rowPad}})
	b.row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(2)))
	b.row.AddChild(b.cal)
	b.row.AddChild(b.clock)
	b.AddChild(b.row)
	b.cal.SubscribeChanged(func(t time.Time) {
		_, hh, mm := b.timeParts()
		_ = hh
		_ = mm
		// Combine the picked date with the existing time-of-day (or
		// midnight if no time picked yet).
		h, m, s := 0, 0, 0
		if !b.value.IsZero() {
			h, m, s = b.value.Clock()
		}
		b.value = time.Date(t.Year(), t.Month(), t.Day(), h, m, s, 0, b.loc)
		b.changed.Publish(b.value)
	})
	b.clock.SubscribeChanged(func(t time.Time) {
		y, mo, d := 0, time.January, 1
		if !b.value.IsZero() {
			y, mo, d = b.value.Date()
		} else {
			now := clock.Now().In(b.loc)
			y, mo, d = now.Date()
		}
		h, m, s := t.Clock()
		b.value = time.Date(y, mo, d, h, m, s, 0, b.loc)
		b.changed.Publish(b.value)
	})
	return b
}

func (b *dateTimeBody) timeParts() (int, int, int) {
	if b.value.IsZero() {
		return 0, 0, 0
	}
	h, m, s := b.value.Clock()
	return h, m, s
}

func (b *dateTimeBody) SetValue(t time.Time) {
	b.value = t
	if !t.IsZero() {
		b.cal.SetSelected(DateOnly(t))
		b.cal.SetDisplay(t)
		b.clock.SetValue(TimeOnly(t))
	}
}
func (b *dateTimeBody) Value() time.Time { return b.value }

func (b *dateTimeBody) Measure(c render.Constraints) render.Size { return b.row.Measure(c) }
func (b *dateTimeBody) Layout(r render.Rect) {
	b.SetBounds(r)
	b.row.Layout(r)
}
func (b *dateTimeBody) Draw(s canvas.Surface) { b.row.Draw(s) }

// DateTimePicker is the combined date + time picker in every presentation:
// Static (Calendar and clock side by side in the shared chrome), Desktop (a
// DateTimeField with a popup body), Mobile (a DateTimeField with a modal body
// dialog) or Auto (what [NewDateTimePicker] builds).
//
// **invariant:** the value preserves the caller's Location; the Static toolbar
// title is regenerated from the value on every commit so it reads the same
// zone-anchored date the consumer receives. The Desktop popup stays open
// across picks, since a date and a time are chosen in turn.
type DateTimePicker struct {
	*pickerShell[time.Time]

	Field *DateTimeField // Desktop / Mobile; nil in Static and Auto
	body  *dateTimeBody  // nil in Auto
}

// NewDateTimePicker builds the responsive date-time picker (Auto).
func NewDateTimePicker(id string) *DateTimePicker { return newDateTimePicker(id, Auto, ClockAnalog) }

// NewDateTimePickerStatic constructs a static picker with the analog clock.
func NewDateTimePickerStatic(id string) *DateTimePicker {
	return NewDateTimePickerStaticKind(id, ClockAnalog)
}

func NewDateTimePickerStaticKind(id string, kind ClockKind) *DateTimePicker {
	return newDateTimePicker(id, Static, kind)
}

// NewDateTimePickerDesktop constructs a desktop-flavor picker (digital clock).
func NewDateTimePickerDesktop(id string) *DateTimePicker {
	return NewDateTimePickerDesktopKind(id, ClockDigital)
}

func NewDateTimePickerDesktopKind(id string, kind ClockKind) *DateTimePicker {
	return newDateTimePicker(id, Desktop, kind)
}

// NewDateTimePickerMobile constructs a mobile-flavor picker (analog clock).
func NewDateTimePickerMobile(id string) *DateTimePicker {
	return NewDateTimePickerMobileKind(id, ClockAnalog)
}

func NewDateTimePickerMobileKind(id string, kind ClockKind) *DateTimePicker {
	return newDateTimePicker(id, Mobile, kind)
}

// WithMode rebuilds the picker in mode with that mode's default clock and
// returns it. Call it straight after construction; the rebuild discards any
// wiring done in the previous mode.
func (p *DateTimePicker) WithMode(mode Mode) *DateTimePicker {
	core.FireUnmount(p) // the parts of the mode it leaves
	p.init(p.ID(), mode, defaultClockKind(mode))
	return p
}

func newDateTimePicker(id string, mode Mode, kind ClockKind) *DateTimePicker {
	p := &DateTimePicker{}
	p.init(id, mode, kind)
	return p
}

func (p *DateTimePicker) init(id string, mode Mode, kind ClockKind) {
	if mode == Toolbar { // Toolbar is the DateRangePicker's presentation only
		mode = Desktop
	}
	p.pickerShell = newPickerShell[time.Time](id, nil)
	p.SetSelf(p)
	p.Field, p.body = nil, nil
	if mode == Auto {
		p.configureAuto(func(id string, m Mode) pickerPart[time.Time] {
			return newDateTimePicker(id, m, defaultClockKind(m))
		})
		return
	}
	p.body = newDateTimeBody(id+"-body", kind)
	h := pickerHooks[time.Time]{
		isZero:    time.Time.IsZero,
		toBody:    p.body.SetValue,
		constrain: func(c Constraints) { p.body.cal.Constraints = c },
	}
	p.body.changed.Subscribe(p.onBody)
	if mode == Static {
		// body.changed only fires on user interaction, so a programmatic
		// SetValue would leave the toolbar band blank; the hook sets the title
		// for both paths. The layout is resolved from the active locale at
		// each title update, so a locale swap shows on the next commit.
		h.setTitle = func(t time.Time) {
			if !t.IsZero() {
				p.SetTitleFromTime(t, timefmt.DateTimeHeaderLayout())
			}
		}
		p.configure(Static, p.body, nil, h)
		return
	}
	p.Field = NewDateTimeField(id + "-field")
	h.toFace = p.Field.SetValue
	h.constrain = func(c Constraints) {
		p.body.cal.Constraints = c
		p.Field.SetConstraints(c)
	}
	p.configure(mode, p.body, p.Field, h)
	if mode == Desktop {
		p.Field.SubscribeChanged(p.onFace)
	}
	p.Field.OnMouseDown = p.openOnClick
}
