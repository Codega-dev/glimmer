package datetime

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/selection"
	"github.com/ricochet2200/glimmer/theme"
)

// DurationUnit names a column of DurationField / DurationPicker.
type DurationUnit int

const (
	UnitDay DurationUnit = iota
	UnitHour
	UnitMinute
	UnitSecond
)

// DurationField is a simple multi-NumberInput durational editor.
// Mirrors the gap in MUI X — they don't ship one, but the user
// explicitly asked for it. The implementation composes a NumberInput
// per [DurationUnit] and computes the total from their values.
//
// **invariant:** Value is always the sum of (each unit's numeric
// value × its multiplier); SetValue and the inputs' OnChange listeners
// keep the columns in sync. Negative durations are rejected by
// individual NumberInputs (Min = 0 per column).
type DurationField struct {
	*core.BaseWidget

	Units       []DurationUnit
	Constraints DurationConstraints

	inputs map[DurationUnit]*inputs.NumberInput
	row    *inputs.Container

	value   time.Duration
	changed core.Publisher[time.Duration]
}

// NewDurationField builds a duration field for the given unit list. An
// empty units list defaults to [Hour, Minute]. At read access it behaves as read-only (no typing, wheel, arrow keys or steppers).
func NewDurationField(id string, units ...DurationUnit) *DurationField {
	if len(units) == 0 {
		units = []DurationUnit{UnitHour, UnitMinute}
	}
	f := &DurationField{
		BaseWidget: core.NewBaseWidget(id),
		Units:      units,
		inputs:     map[DurationUnit]*inputs.NumberInput{},
		row:        inputs.NewContainer(id + "-row"),
	}
	f.SetSelf(f)
	f.row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(1)))
	for _, u := range units {
		ni := inputs.NewNumberInput(id + "-" + unitLabel(u))
		ni.Min = 0
		ni.Max = float64(unitMax(u))
		ni.Step = 1
		ni.SetLabel(unitLabel(u))
		// Centre each value under its own floated label — NumberInput defaults
		// to right-align, which leaves the number drifting off its column here.
		ni.SetAlign(inputs.TextAlignCenter)
		unit := u
		ni.SubscribeChanged(func(v float64) {
			f.recompute()
			f.changed.Publish(f.value)
		})
		f.inputs[unit] = ni
		f.row.AddChild(ni)
	}
	f.AddChild(f.row)
	return f
}

// SetValue updates the duration; columns sync.
func (f *DurationField) SetValue(d time.Duration) {
	f.value = d
	rest := d
	for _, u := range f.Units {
		mul := unitMul(u)
		v := int(rest / mul)
		rest -= time.Duration(v) * mul
		f.inputs[u].SetValue(float64(v))
	}
	f.RepaintSelf()
}

// Value returns the current duration.
func (f *DurationField) Value() time.Duration { return f.value }

// SubscribeChanged registers fn for value notifications.
func (f *DurationField) SubscribeChanged(fn func(time.Duration)) func() {
	return f.changed.Subscribe(fn)
}

func (f *DurationField) recompute() {
	var total time.Duration
	for _, u := range f.Units {
		v := f.inputs[u].Value()
		total += time.Duration(v) * unitMul(u)
	}
	f.value = total
}

func (f *DurationField) Measure(c render.Constraints) render.Size {
	return f.row.Measure(c)
}
func (f *DurationField) Layout(r render.Rect) {
	f.SetBounds(r)
	f.row.Layout(r)
}
func (f *DurationField) Draw(s canvas.Surface) { f.row.Draw(s) }

// DurationPicker pairs a DurationField with a SelectableList-per-unit
// for the "scroll to pick" affordance. Mirrors MUI Time Picker's
// multi-section feel but for arbitrary durations.
//
// **invariant:** the Field and the per-unit scroll columns stay in
// sync — a column click updates Field.Value via the column's
// SubscribeChanged callback, and Field.SubscribeChanged calls
// syncCols so a direct SetValue propagates the other way.
type DurationPicker struct {
	*core.BaseWidget

	Field *DurationField
	cols  map[DurationUnit]*inputs.SelectableList
	row   *inputs.Container

	value   time.Duration
	changed core.Publisher[time.Duration]
}

// NewDurationPicker builds a duration picker with scroll columns per
// unit. At read access it behaves as read-only (no column or field edits).
func NewDurationPicker(id string, units ...DurationUnit) *DurationPicker {
	if len(units) == 0 {
		units = []DurationUnit{UnitHour, UnitMinute}
	}
	p := &DurationPicker{
		BaseWidget: core.NewBaseWidget(id),
		Field:      NewDurationField(id+"-field", units...),
		cols:       map[DurationUnit]*inputs.SelectableList{},
		row:        inputs.NewContainer(id + "-row"),
	}
	p.SetSelf(p)
	p.row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(2)))
	for _, u := range units {
		l := inputs.NewSelectableList(id+"-col-"+unitLabel(u), nil)
		l.Mode = selection.Single
		l.RowHeightMult = digitalClockRowMult()
		opts := make([]string, unitMax(u)+1)
		for i := range opts {
			opts[i] = fmt.Sprintf("%02d", i)
		}
		l.Options = opts
		unit := u
		l.SubscribeChanged(func(sel []int) {
			if core.EffectiveAccess(p) == core.AccessRead || len(sel) == 0 {
				return
			}
			p.Field.inputs[unit].SetValue(float64(sel[0]))
			p.recompute()
			p.changed.Publish(p.value)
		})
		p.cols[unit] = l
		// Each column scrolls inside its own scroller, the way DigitalClock
		// hosts its list: the picker states a fixed natural height and the
		// options beyond the visible rows scroll rather than stretching it.
		sc := inputs.NewContainer(id + "-colscroll-" + unitLabel(u))
		sc.SetVariant(theme.ContainerPlain)
		sc.OverflowY = inputs.OverflowAuto
		sc.AddChild(l)
		p.row.AddChild(sc)
	}
	p.AddChild(p.Field)
	p.AddChild(p.row)
	p.Field.SubscribeChanged(func(d time.Duration) {
		p.value = d
		p.syncCols()
	})
	return p
}

func (p *DurationPicker) recompute() {
	p.Field.recompute()
	p.value = p.Field.Value()
}

func (p *DurationPicker) syncCols() {
	rest := p.value
	for _, u := range p.Field.Units {
		mul := unitMul(u)
		v := int(rest / mul)
		rest -= time.Duration(v) * mul
		if l, ok := p.cols[u]; ok {
			l.Selected = map[int]bool{v: true}
			l.SelectedIndex = v
		}
	}
}

// SetValue updates the picker.
func (p *DurationPicker) SetValue(d time.Duration) {
	p.value = d
	p.Field.SetValue(d)
	p.syncCols()
}

// Value returns the current duration.
func (p *DurationPicker) Value() time.Duration { return p.value }

// SubscribeChanged registers fn for value notifications.
func (p *DurationPicker) SubscribeChanged(fn func(time.Duration)) func() {
	return p.changed.Subscribe(fn)
}

func (p *DurationPicker) Measure(c render.Constraints) render.Size {
	tok := theme.Active().Tokens
	fw := p.Field.Measure(c)
	rw := p.row.Measure(c)
	// The columns state the same visible-row bound DigitalClock's column
	// uses: whatever is offered, the scrolling viewport reports at most the
	// picker surface max, and the options beyond it scroll inside each
	// column's scroller.
	if rw.H > tok.PickerSurfaceMaxHeight {
		rw.H = tok.PickerSurfaceMaxHeight
	}
	return render.Size{
		W: max(fw.W, rw.W, 0),
		H: fw.H + rw.H,
	}
}
func (p *DurationPicker) Layout(r render.Rect) {
	p.SetBounds(r)
	fieldSize := p.Field.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	p.Field.Layout(render.Rect{X: r.X, Y: r.Y, W: r.W, H: fieldSize.H})
	// Floored at zero: squeezed shorter than the field above it, the remainder
	// goes negative and the preset row lays out inverted — no panic, no
	// warning, just a row that isn't there.
	p.row.Layout(render.Rect{X: r.X, Y: r.Y + fieldSize.H, W: r.W, H: max(0, r.H-fieldSize.H)})
}
func (p *DurationPicker) Draw(s canvas.Surface) {
	p.Field.Draw(s)
	p.row.Draw(s)
}

// ── Unit helpers ───────────────────────────────────────────────────────

func unitMul(u DurationUnit) time.Duration {
	switch u {
	case UnitDay:
		return 24 * time.Hour
	case UnitHour:
		return time.Hour
	case UnitMinute:
		return time.Minute
	case UnitSecond:
		return time.Second
	}
	return 0
}

func unitMax(u DurationUnit) int {
	switch u {
	case UnitDay:
		return 365
	case UnitHour:
		return 23
	case UnitMinute, UnitSecond:
		return 59
	}
	return 0
}

func unitLabel(u DurationUnit) string {
	switch u {
	case UnitDay:
		return "d"
	case UnitHour:
		return "h"
	case UnitMinute:
		return "m"
	case UnitSecond:
		return "s"
	}
	return ""
}

// FormatDuration renders d as "1d 04h 30m". Skips zero leading
// components but always keeps the smallest enabled unit.
func FormatDuration(d time.Duration, units []DurationUnit) string {
	parts := []string{}
	rest := d
	for i, u := range units {
		mul := unitMul(u)
		v := int(rest / mul)
		rest -= time.Duration(v) * mul
		if v != 0 || i == len(units)-1 {
			parts = append(parts, fmt.Sprintf("%d%s", v, unitLabel(u)))
		}
	}
	if len(parts) == 0 {
		return "0" + unitLabel(units[len(units)-1])
	}
	return strings.Join(parts, " ")
}

// ParseDuration is the inverse of FormatDuration. Accepts the same
// "1d 04h 30m" format; unknown tokens return ErrInvalid.
func ParseDuration(s string) (time.Duration, TemporalError) {
	var total time.Duration
	for _, p := range strings.Fields(s) {
		if len(p) < 2 {
			return 0, ErrInvalid
		}
		suffix := p[len(p)-1:]
		nStr := p[:len(p)-1]
		n, err := strconv.Atoi(nStr)
		if err != nil {
			return 0, ErrInvalid
		}
		switch suffix {
		case "d":
			total += time.Duration(n) * 24 * time.Hour
		case "h":
			total += time.Duration(n) * time.Hour
		case "m":
			total += time.Duration(n) * time.Minute
		case "s":
			total += time.Duration(n) * time.Second
		default:
			return 0, ErrInvalid
		}
	}
	return total, ErrNone
}
