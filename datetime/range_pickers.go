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
)

// RangeFieldKind selects whether a range picker presents a single
// combined input ("01/14/2026 – 01/20/2026") or two separate inputs.
// Mirrors MUI's SingleInputDateRangeField vs. MultiInputDateRangeField.
type RangeFieldKind int

const (
	RangeFieldMulti  RangeFieldKind = iota // two fields side-by-side
	RangeFieldSingle                       // one field with " – " separator
)

// ── Field look shared by the range pickers ──────────────────────────────

// rangeFieldLook is the field-level look a range picker applies to every
// field it holds: the shared field Variant and Size, and the enabled and
// read-only states. The zero Variant is Filled, so a picker starts from
// newRangeFieldLook (the field defaults: Outlined, Medium, enabled,
// editable).
type rangeFieldLook struct {
	variant  theme.TextInputVariant
	size     theme.TextInputSize
	disabled bool
	readOnly bool
}

func newRangeFieldLook() rangeFieldLook {
	return rangeFieldLook{variant: theme.TextInputOutlined, size: theme.TextInputSizeMedium}
}

// apply writes the look to each field.
func (l rangeFieldLook) apply(fs ...*segmentedField) {
	for _, f := range fs {
		f.SetVariant(l.variant)
		f.SetSize(l.size)
		f.SetEnabled(!l.disabled)
		f.SetReadOnly(l.readOnly)
	}
}

// rangeFieldHost is the field-level API every range picker shares; the
// catalog's Variant, Size, Enabled and ReadOnly features reach it.
type rangeFieldHost interface {
	SetVariant(theme.TextInputVariant)
	Variant() theme.TextInputVariant
	SetSize(theme.TextInputSize)
	Size() theme.TextInputSize
	SetEnabled(bool)
	Enabled() bool
	SetReadOnly(bool)
	ReadOnly() bool
}

var (
	_ rangeFieldHost = (*DateRangePicker)(nil)
	_ rangeFieldHost = (*TimeRangePicker)(nil)
	_ rangeFieldHost = (*DateTimeRangePicker)(nil)
)

// ── DateRangePicker ─────────────────────────────────────────────────────

// DateRangePicker is the date-range picker in every presentation: Static (one to
// three side-by-side Calendars sharing a range, MUI's StaticDateRangePicker),
// Desktop (separate Start and End DateFields), Mobile (one summary DateField
// opening a modal one-calendar dialog) or Auto (what [NewDateRangePicker]
// builds), or Toolbar (a button opening a popover; see below).
//
// SetVariant, SetSize, SetEnabled and SetReadOnly apply to every field the
// picker holds (both Desktop fields, the Mobile summary field, both flavours
// of Auto); a Static picker holds none. Each field keeps its own Label.
//
// Toolbar mode shows an Outlined Small Button (calendar_today, the matching
// shortcut's label or the dates, a trailing expand_more) and opens a popover
// with a preset rail ([DateRangePicker.Shortcuts]), the two-month calendars
// and Cancel / Apply. There Enabled disables the trigger and ReadOnly stops it
// opening (it still shows the value); Variant and Size do not apply, the
// trigger is always the toolbar look.
//
// **invariant:** the range is normalised through [DateOnly] before storage and
// emit; SubscribeChanged callbacks receive the same form. In Mobile mode only
// OK commits the dialog's draft.
type DateRangePicker struct {
	*pickerShell[Range]

	StartField *DateField       // Desktop
	EndField   *DateField       // Desktop
	Field      *DateField       // Mobile summary field
	Static     *DateRangePicker // Mobile: the in-dialog calendar; Toolbar: the popover's calendars while it is open
	Calendars  int              // Static: how many calendars
	cals       []*Calendar
	row        *inputs.Container // Static: the calendars; Desktop: the two fields
	look       rangeFieldLook    // applied to every field the picker holds

	// Shortcuts is the Toolbar mode's preset rail; nil means
	// [ToolbarShortcuts]. Other modes do not read it. Set it before the
	// first open: the rail is built from it each time the popover opens.
	Shortcuts []PickerShortcut
	tb        *rangeToolbar // Toolbar: the trigger and the open popover's widgets
}

// NewDateRangePicker is the responsive top-level constructor (Auto). At read access it behaves and paints as read-only (no field edits, no toolbar opening).
func NewDateRangePicker(id string) *DateRangePicker { return newDateRangePicker(id, Auto, 2) }

// NewDateRangePickerStatic constructs a static range picker with the MUI
// default of 2 calendars. At read access it behaves and paints as read-only
// (no calendar or range edits).
func NewDateRangePickerStatic(id string) *DateRangePicker { return NewDateRangePickerStaticN(id, 2) }

// NewDateRangePickerStaticN builds with n side-by-side calendars (1, 2, or 3).
// At read access it behaves and paints as read-only (no calendar or range edits).
func NewDateRangePickerStaticN(id string, n int) *DateRangePicker {
	return newDateRangePicker(id, Static, n)
}

// NewDateRangePickerDesktop constructs a Desktop range picker with two separate
// input fields (MUI's MultiInputDateRangeField default). At read access it
// behaves and paints as read-only (no field edits).
func NewDateRangePickerDesktop(id string) *DateRangePicker { return newDateRangePicker(id, Desktop, 2) }

// NewDateRangePickerMobile builds a mobile range picker with a single summary
// field and a modal calendar dialog. At read access it behaves and paints as
// read-only (no field edit or dialog opening).
func NewDateRangePickerMobile(id string) *DateRangePicker { return newDateRangePicker(id, Mobile, 1) }

// WithMode rebuilds the picker in mode and returns it. Call it straight after
// construction; the rebuild discards any wiring done in the previous mode.
func (p *DateRangePicker) WithMode(mode Mode) *DateRangePicker {
	core.FireUnmount(p) // the parts of the mode it leaves
	p.init(p.ID(), mode, 2)
	return p
}

// PickerMode returns how the picker presents its body: responsive (Auto),
// Static, Desktop, Mobile or Toolbar. It reads the embedded shell's Mode so
// the designer can save the presentation by name.
func (p *DateRangePicker) PickerMode() Mode { return p.Mode }

// SetPickerMode rebuilds the picker in mode through WithMode, keeping the
// picker-level settings. Companion to PickerMode.
func (p *DateRangePicker) SetPickerMode(mode Mode) { p.WithMode(mode) }

func newDateRangePicker(id string, mode Mode, n int) *DateRangePicker {
	p := &DateRangePicker{look: newRangeFieldLook()}
	p.init(id, mode, n)
	return p
}

func rangeDateOnly(r Range) Range { return Range{Start: DateOnly(r.Start), End: DateOnly(r.End)} }

func (p *DateRangePicker) init(id string, mode Mode, n int) {
	p.pickerShell = newPickerShell[Range](id, nil)
	p.SetSelf(p)
	p.StartField, p.EndField, p.Field, p.Static, p.cals, p.row, p.tb = nil, nil, nil, nil, nil, nil, nil
	p.Calendars = 0
	h := pickerHooks[Range]{norm: rangeDateOnly}
	switch mode {
	case Auto:
		p.configureAuto(func(id string, m Mode) pickerPart[Range] { return newDateRangePicker(id, m, 2) })
	case Static:
		p.initStatic(id, n, h)
	case Toolbar:
		p.initToolbar(id, h)
	case Desktop:
		p.row = inputs.NewContainer(id + "-row")
		p.row.SetVariant(theme.ContainerPlain)
		p.row.SetLayout(newRangeRowLayout())
		p.StartField = NewDateField(id + "-start")
		p.EndField = NewDateField(id + "-end")
		p.StartField.SetLabel("Start")
		p.EndField.SetLabel("End")
		p.row.AddChild(p.StartField)
		p.row.AddChild(p.EndField)
		h.toFace = func(r Range) {
			p.StartField.SetValue(r.Start)
			p.EndField.SetValue(r.End)
		}
		h.constrain = func(c Constraints) {
			p.StartField.SetConstraints(c)
			p.EndField.SetConstraints(c)
		}
		p.configure(Desktop, nil, p.row, h)
		p.StartField.SubscribeChanged(func(t time.Time) {
			if !t.IsZero() {
				p.value.Start = DateOnly(t)
				p.changed.Publish(p.value)
			}
		})
		p.EndField.SubscribeChanged(func(t time.Time) {
			if !t.IsZero() {
				p.value.End = DateOnly(t)
				p.changed.Publish(p.value)
			}
		})
	case Mobile:
		p.Static = newDateRangePicker(id+"-static", Static, 1)
		p.Field = NewDateField(id + "-field")
		h.toFace = func(r Range) { p.Field.SetValue(r.Start) }
		h.toBody = p.Static.SetValue
		h.constrain = func(c Constraints) {
			p.Field.SetConstraints(c)
			p.Static.SetConstraints(c)
		}
		p.configure(Mobile, p.Static, p.Field, h)
		p.Static.SubscribeChanged(p.onBody)
		// The summary field edits through the dialog, so a disabled or
		// read-only field does not open it.
		p.Field.OnMouseDown = func(ev *core.MouseEvent) {
			if p.Field.editable() {
				p.openOnClick(ev)
			}
		}
	}
	p.applyLook()
}

// fields returns the date fields this picker holds in its own mode: Start and
// End (Desktop) or the summary field (Mobile); none in Static or Auto (Auto
// holds its flavours' fields through them).
func (p *DateRangePicker) fields() []*segmentedField {
	var out []*segmentedField
	for _, f := range []*DateField{p.StartField, p.EndField, p.Field} {
		if f != nil {
			out = append(out, f.segmentedField)
		}
	}
	return out
}

// applyLook writes the picker's field look to every field it holds, through
// both flavours in Auto.
func (p *DateRangePicker) applyLook() {
	p.look.apply(p.fields()...)
	if p.tb != nil {
		p.tb.trigger.SetEnabled(!p.look.disabled)
	}
	for _, part := range p.parts {
		if rp, ok := part.(*DateRangePicker); ok {
			rp.look = p.look
			rp.applyLook()
		}
	}
	p.Repaint()
}

// SetVariant sets the Variant of every field the picker holds.
func (p *DateRangePicker) SetVariant(v theme.TextInputVariant) { p.look.variant = v; p.applyLook() }

// Variant returns the fields' Variant (Outlined by default).
func (p *DateRangePicker) Variant() theme.TextInputVariant { return p.look.variant }

// SetSize sets the Size of every field the picker holds.
func (p *DateRangePicker) SetSize(sz theme.TextInputSize) { p.look.size = sz; p.applyLook() }

// Size returns the fields' Size (Medium by default).
func (p *DateRangePicker) Size() theme.TextInputSize { return p.look.size }

// SetEnabled enables or disables every field the picker holds.
func (p *DateRangePicker) SetEnabled(v bool) { p.look.disabled = !v; p.applyLook() }

// Enabled reports whether the fields are enabled (true by default).
func (p *DateRangePicker) Enabled() bool { return !p.look.disabled }

// SetReadOnly makes every field the picker holds read-only.
func (p *DateRangePicker) SetReadOnly(v bool) { p.look.readOnly = v; p.applyLook() }

// ReadOnly reports whether the fields are read-only.
func (p *DateRangePicker) ReadOnly() bool { return p.look.readOnly }

// initStatic builds n staggered calendars that share one range: when one
// updates, all paint in sync. SetValue moves the calendars to the range's
// start month, staggered one month per calendar; user picks never move the view.
func (p *DateRangePicker) initStatic(id string, n int, h pickerHooks[Range]) {
	n = min(max(n, 1), 3)
	p.Calendars = n
	p.row = inputs.NewContainer(id + "-row")
	p.row.SetVariant(theme.ContainerPlain)
	// CalendarMonthGap (24dp) separates adjacent months into clean, self-
	// contained cards instead of butting them into one seam.
	p.row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.CalendarMonthGap))
	now := clock.Now()
	for i := 0; i < n; i++ {
		c := NewCalendar(id + "-cal" + string(rune('0'+i)))
		c.RangeMode = true
		c.SetDisplay(monthOffset(now, i)) // staggered months
		idx := i
		c.SubscribeRangeChanged(func(r Range) {
			p.value = r
			for j, other := range p.cals {
				if j != idx {
					other.SetRange(r.Start, r.End)
				}
			}
			p.changed.Publish(r)
		})
		p.cals = append(p.cals, c)
		p.row.AddChild(c)
	}
	h.toBody = func(r Range) {
		for _, c := range p.cals {
			c.SetRange(r.Start, r.End)
		}
		anchor := r.Start
		if anchor.IsZero() {
			anchor = r.End
		}
		if !anchor.IsZero() {
			for i, c := range p.cals {
				c.SetDisplay(monthOffset(anchor, i))
			}
		}
	}
	h.constrain = func(c Constraints) {
		for _, cal := range p.cals {
			cal.Constraints = c
		}
	}
	p.configure(Static, p.row, nil, h)
	p.bare = true
}

// ── TimeRangePicker (lightweight) ───────────────────────────────────────

// TimeRangePicker pairs two TimeFields side-by-side. Mirrors MUI's
// TimeRangePicker; uses the same pattern as DateRangePickerDesktop —
// two inputs are clearer than a single combined string for time
// ranges in practice.
//
// SetVariant, SetSize, SetEnabled and SetReadOnly apply to both fields; each
// keeps its own Label ("Start", "End").
//
// **invariant:** StartField.Value and EndField.Value carry the
// time-only sentinel form ([TimeOnly]) whenever either endpoint is
// set. The two field subscriptions normalise inputs before storing
// into value.
type TimeRangePicker struct {
	*core.BaseWidget

	StartField *TimeField
	EndField   *TimeField

	row     *inputs.Container
	value   Range
	changed core.Publisher[Range]
	look    rangeFieldLook
}

// NewTimeRangePicker builds a time range picker. At read access it behaves and paints as read-only (no field edits).
func NewTimeRangePicker(id string) *TimeRangePicker {
	p := &TimeRangePicker{
		BaseWidget: core.NewBaseWidget(id),
		StartField: NewTimeField(id + "-start"),
		EndField:   NewTimeField(id + "-end"),
		row:        inputs.NewContainer(id + "-row"),
		look:       newRangeFieldLook(),
	}
	p.SetSelf(p)
	p.row.SetLayout(newRangeRowLayout())
	p.row.SetVariant(theme.ContainerPlain)
	p.StartField.SetLabel("Start")
	p.EndField.SetLabel("End")
	p.row.AddChild(p.StartField)
	p.row.AddChild(p.EndField)
	p.AddChild(p.row)
	p.StartField.SubscribeChanged(func(t time.Time) {
		p.value.Start = TimeOnly(t)
		p.changed.Publish(p.value)
	})
	p.EndField.SubscribeChanged(func(t time.Time) {
		p.value.End = TimeOnly(t)
		p.changed.Publish(p.value)
	})
	return p
}

func (p *TimeRangePicker) SetValue(r Range) {
	p.value = Range{Start: TimeOnly(r.Start), End: TimeOnly(r.End)}
	p.StartField.SetValue(p.value.Start)
	p.EndField.SetValue(p.value.End)
}
func (p *TimeRangePicker) Value() Range { return p.value }
func (p *TimeRangePicker) SubscribeChanged(fn func(Range)) func() {
	return p.changed.Subscribe(fn)
}

// applyLook writes the picker's field look to both fields.
func (p *TimeRangePicker) applyLook() {
	p.look.apply(p.StartField.segmentedField, p.EndField.segmentedField)
	p.Repaint()
}

// SetVariant sets both fields' Variant.
func (p *TimeRangePicker) SetVariant(v theme.TextInputVariant) { p.look.variant = v; p.applyLook() }

// Variant returns the fields' Variant (Outlined by default).
func (p *TimeRangePicker) Variant() theme.TextInputVariant { return p.look.variant }

// SetSize sets both fields' Size.
func (p *TimeRangePicker) SetSize(sz theme.TextInputSize) { p.look.size = sz; p.applyLook() }

// Size returns the fields' Size (Medium by default).
func (p *TimeRangePicker) Size() theme.TextInputSize { return p.look.size }

// SetEnabled enables or disables both fields.
func (p *TimeRangePicker) SetEnabled(v bool) { p.look.disabled = !v; p.applyLook() }

// Enabled reports whether the fields are enabled (true by default).
func (p *TimeRangePicker) Enabled() bool { return !p.look.disabled }

// SetReadOnly makes both fields read-only.
func (p *TimeRangePicker) SetReadOnly(v bool) { p.look.readOnly = v; p.applyLook() }

// ReadOnly reports whether the fields are read-only.
func (p *TimeRangePicker) ReadOnly() bool { return p.look.readOnly }

// rangePickerMinWidth is one field's minimum: the stacked row is a single
// field wide, so the picker never reports narrower than that.
func rangePickerMinWidth(start, end core.Widget) int {
	return max(rangeFieldMinWidth(start), rangeFieldMinWidth(end))
}

// rangePickerFieldMinHeights measures both fields unbounded, which lets each
// TextInput publish its label and helper reserve into Hints.Min.H, then reads
// the two published heights.
func rangePickerFieldMinHeights(start, end core.Widget) (int, int) {
	start.Measure(render.Constraints{})
	end.Measure(render.Constraints{})
	return start.Base().Hints.Min.H, end.Base().Hints.Min.H
}

// rangePickerSideMinHeight is the minimum when the fields sit side by side:
// the taller field's minimum plus the row's vertical padding.
func rangePickerSideMinHeight(start, end core.Widget, row *inputs.Container) int {
	h0, h1 := rangePickerFieldMinHeights(start, end)
	pad := row.EffectivePadding()
	return max(h0, h1) + pad.Top + pad.Bottom
}

// rangePickerStackedMinHeight is the minimum when End stacks under Start:
// both fields' minimums, the gap between them and the row's vertical padding.
func rangePickerStackedMinHeight(start, end core.Widget, row *inputs.Container, gap int) int {
	h0, h1 := rangePickerFieldMinHeights(start, end)
	pad := row.EffectivePadding()
	return h0 + h1 + gap + pad.Top + pad.Bottom
}

// rangePickerMeasure publishes the picker's minimum (one field wide; one field
// high side by side, both fields and the gap high when the row stacks at the
// grant) and reports the row's size clamped to it.
func rangePickerMeasure(p *core.BaseWidget, row *inputs.Container, start, end core.Widget, c render.Constraints) render.Size {
	minW := rangePickerMinWidth(start, end)
	sideH := rangePickerSideMinHeight(start, end, row)
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	stackedH := rangePickerStackedMinHeight(start, end, row, gap)
	min0, min1 := rangeFieldMinWidth(start), rangeFieldMinWidth(end)
	pad := row.EffectivePadding()
	innerW := 0
	if c.MaxW > 0 {
		innerW = c.MaxW - (pad.Left + pad.Right)
	}
	stacked := innerW > 0 && innerW < min0+min1+gap
	minH := sideH
	if stacked {
		minH = stackedH
	}
	p.SetMinSize(minW, minH)
	return p.ClampToHints(row.Measure(c), c)
}

func (p *TimeRangePicker) Measure(c render.Constraints) render.Size {
	return rangePickerMeasure(p.BaseWidget, p.row, p.StartField, p.EndField, c)
}
func (p *TimeRangePicker) Layout(r render.Rect)  { p.SetBounds(r); p.row.Layout(r) }
func (p *TimeRangePicker) Draw(s canvas.Surface) { p.row.Draw(s) }

// ── DateTimeRangePicker (lightweight) ───────────────────────────────────

// DateTimeRangePicker pairs two DateTimeFields side-by-side.
//
// SetVariant, SetSize, SetEnabled and SetReadOnly apply to both fields; each
// keeps its own Label ("Start", "End").
//
// **invariant:** value preserves the caller's Location on both
// endpoints — DateTime widgets never strip zone, so a caller binding
// to a non-UTC timestamp can read it back in the same zone.
type DateTimeRangePicker struct {
	*core.BaseWidget

	StartField *DateTimeField
	EndField   *DateTimeField

	row     *inputs.Container
	value   Range
	changed core.Publisher[Range]
	look    rangeFieldLook
}

// NewDateTimeRangePicker builds a datetime range picker. At read access it behaves and paints as read-only (no field edits).
func NewDateTimeRangePicker(id string) *DateTimeRangePicker {
	p := &DateTimeRangePicker{
		BaseWidget: core.NewBaseWidget(id),
		StartField: NewDateTimeField(id + "-start"),
		EndField:   NewDateTimeField(id + "-end"),
		row:        inputs.NewContainer(id + "-row"),
		look:       newRangeFieldLook(),
	}
	p.SetSelf(p)
	p.row.SetLayout(newRangeRowLayout())
	p.row.SetVariant(theme.ContainerPlain)
	p.StartField.SetLabel("Start")
	p.EndField.SetLabel("End")
	p.row.AddChild(p.StartField)
	p.row.AddChild(p.EndField)
	p.AddChild(p.row)
	p.StartField.SubscribeChanged(func(t time.Time) {
		p.value.Start = t
		p.changed.Publish(p.value)
	})
	p.EndField.SubscribeChanged(func(t time.Time) {
		p.value.End = t
		p.changed.Publish(p.value)
	})
	return p
}

func (p *DateTimeRangePicker) SetValue(r Range) {
	p.value = r
	p.StartField.SetValue(r.Start)
	p.EndField.SetValue(r.End)
}
func (p *DateTimeRangePicker) Value() Range { return p.value }
func (p *DateTimeRangePicker) SubscribeChanged(fn func(Range)) func() {
	return p.changed.Subscribe(fn)
}

// applyLook writes the picker's field look to both fields.
func (p *DateTimeRangePicker) applyLook() {
	p.look.apply(p.StartField.segmentedField, p.EndField.segmentedField)
	p.Repaint()
}

// SetVariant sets both fields' Variant.
func (p *DateTimeRangePicker) SetVariant(v theme.TextInputVariant) {
	p.look.variant = v
	p.applyLook()
}

// Variant returns the fields' Variant (Outlined by default).
func (p *DateTimeRangePicker) Variant() theme.TextInputVariant { return p.look.variant }

// SetSize sets both fields' Size.
func (p *DateTimeRangePicker) SetSize(sz theme.TextInputSize) { p.look.size = sz; p.applyLook() }

// Size returns the fields' Size (Medium by default).
func (p *DateTimeRangePicker) Size() theme.TextInputSize { return p.look.size }

// SetEnabled enables or disables both fields.
func (p *DateTimeRangePicker) SetEnabled(v bool) { p.look.disabled = !v; p.applyLook() }

// Enabled reports whether the fields are enabled (true by default).
func (p *DateTimeRangePicker) Enabled() bool { return !p.look.disabled }

// SetReadOnly makes both fields read-only.
func (p *DateTimeRangePicker) SetReadOnly(v bool) { p.look.readOnly = v; p.applyLook() }

// ReadOnly reports whether the fields are read-only.
func (p *DateTimeRangePicker) ReadOnly() bool { return p.look.readOnly }

func (p *DateTimeRangePicker) Measure(c render.Constraints) render.Size {
	return rangePickerMeasure(p.BaseWidget, p.row, p.StartField, p.EndField, c)
}
func (p *DateTimeRangePicker) Layout(r render.Rect)  { p.SetBounds(r); p.row.Layout(r) }
func (p *DateTimeRangePicker) Draw(s canvas.Surface) { p.row.Draw(s) }

// Measure reports the face, body or chrome size by mode. In Desktop mode the
// row's minimum is one field's minimum, so a tight grant stacks rather than
// clipping the End field past the picker's edge.
func (p *DateRangePicker) Measure(c render.Constraints) render.Size {
	if p.StartField != nil && p.EndField != nil {
		p.Hints.Min.W = rangePickerMinWidth(p.StartField, p.EndField)
	}
	sz := p.pickerShell.Measure(c)
	return p.ClampToHints(sz, c)
}

// Layout closes the Toolbar popover when access becomes read, so an open
// picker does not linger under a read ancestor.
func (p *DateRangePicker) Layout(r render.Rect) {
	if core.EffectiveAccess(p) == core.AccessRead && p.pop != nil {
		p.closeToolbar()
	}
	p.pickerShell.Layout(r)
}

// Draw is the picker shell's, with the same read-access popover close.
func (p *DateRangePicker) Draw(dst canvas.Surface) {
	if core.EffectiveAccess(p) == core.AccessRead && p.pop != nil {
		p.closeToolbar()
	}
	p.pickerShell.Draw(dst)
}
