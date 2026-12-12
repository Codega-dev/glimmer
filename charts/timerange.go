package charts

import (
	"github.com/ricochet2200/glimmer/clock"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// RangePreset is one offered window: a label and the span behind it.
type RangePreset struct {
	Label string
	Span  time.Duration
}

// DefaultRangePresets is the ladder a monitoring chart opens with — fine
// enough to watch something happening, coarse enough to see a day's shape.
func DefaultRangePresets() []RangePreset {
	return []RangePreset{
		{"15m", 15 * time.Minute},
		{"1h", time.Hour},
		{"6h", 6 * time.Hour},
		{"24h", 24 * time.Hour},
		{"7d", 7 * 24 * time.Hour},
	}
}

// TimeSpanPicker is the segmented control that chooses a chart's window.
//
// It keeps a *relative* span rather than a resolved pair of timestamps, and
// resolves it against the clock on every read. That is the difference between
// a dashboard that still means "the last hour" tomorrow and one that quietly
// freezes at the moment it was configured.
//
// It composes a Segmented ButtonGroup rather than painting a bar of its own,
// so it inherits the segmented control's states, focus ring and theming.
//
// **invariant:** exactly one preset is selected whenever the picker holds any,
// so Range() always has an answer.
type TimeSpanPicker struct {
	*inputs.ButtonGroup

	presets []RangePreset
	// span is the window in force. It is the source of truth rather than the
	// selection index, because the span is what the chart queries in.
	span    time.Duration
	changed core.Publisher[data.Range]
}

// NewTimeSpanPicker returns a picker over the default presets, opening on one
// hour.
func NewTimeSpanPicker(id string) *TimeSpanPicker {
	return NewTimeSpanPickerWith(id, DefaultRangePresets(), time.Hour)
}

// NewTimeSpanPickerWith returns a picker over the given presets, selecting the
// one matching span (or the first, when none does).
func NewTimeSpanPickerWith(id string, presets []RangePreset, span time.Duration) *TimeSpanPicker {
	labels := make([]string, len(presets))
	for i, p := range presets {
		labels[i] = p.Label
	}
	p := &TimeSpanPicker{
		ButtonGroup: inputs.NewSegmentedGroup(id, labels...),
		presets:     presets,
	}
	p.SetSize(theme.ButtonSizeSmall)
	p.selectSpan(span)
	p.SubscribeChanged(func(i int) {
		// The group moved its own selection, so the span has to follow it here
		// — reading the index lazily would let the control show one window
		// while the chart kept querying another.
		if i >= 0 && i < len(p.presets) {
			p.span = p.presets[i].Span
		}
		p.changed.Publish(p.Range())
	})
	return p
}

// selectSpan moves the selection to the preset matching span, defaulting to
// the first.
func (p *TimeSpanPicker) selectSpan(span time.Duration) {
	idx := 0
	for i, pr := range p.presets {
		if pr.Span == span {
			idx = i
			break
		}
	}
	if len(p.presets) == 0 {
		return
	}
	p.span = p.presets[idx].Span
	p.SetActive(idx)
}

// SetSpan selects the preset matching d and notifies subscribers — the entry
// point for restoring a saved window, or for one control driving another.
func (p *TimeSpanPicker) SetSpan(d time.Duration) {
	p.selectSpan(d)
	p.RepaintSelf()
	p.changed.Publish(p.Range())
}

// Span is the selected relative window.
func (p *TimeSpanPicker) Span() time.Duration {
	if p.span > 0 {
		return p.span
	}
	if len(p.presets) > 0 {
		return p.presets[0].Span
	}
	return time.Hour
}

// Range resolves the selected span against the current clock.
func (p *TimeSpanPicker) Range() data.Range {
	now := clock.Now()
	return data.Range{Start: now.Add(-p.Span()), End: now}
}

// SubscribeRange registers fn for each range change, and returns an
// unsubscribe handle.
func (p *TimeSpanPicker) SubscribeRange(fn func(data.Range)) func() {
	return p.changed.Subscribe(fn)
}

// Drive wires the picker to a chart: choosing a window re-queries it at the
// new range, and clears any zoom, since a zoom is a window the reader chose by
// dragging and picking a preset is them choosing a different one.
func (p *TimeSpanPicker) Drive(c *Chart) func() {
	if c == nil {
		return func() {}
	}
	apply := func(r data.Range) {
		c.ResetZoom()
		c.Query.Range = r
		c.Refresh()
		// ResetZoom broadcasts the restored pre-zoom window on its way out;
		// the applied preset is the range in force, so say that too, or a
		// listener ends on the stale intermediate.
		c.zoomChanged.Publish(r)
	}
	apply(p.Range())
	return p.SubscribeRange(apply)
}
