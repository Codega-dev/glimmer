package datetime

import (
	"fmt"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// DigitalClock is a single scrollable column of time-of-day options
// rendered at Step intervals between Constraints.Min and Constraints.Max
// (or the full 24-hour day when those bounds are zero). Mirrors MUI's
// DigitalClock — a menu-list look that reads naturally on desktop.
//
// **invariant:** value carries the time-only sentinel form ([TimeOnly])
// whenever IsSet(value) returns true. SetValue and the click handler
// normalise their inputs before writing.
type DigitalClock struct {
	*core.BaseWidget

	// Step is the spacing between selectable entries. Default 30
	// minutes (matches MUI). Values smaller than 1 minute clamp to 1.
	Step time.Duration

	// AMPM controls the displayed format: 12-hour with AM/PM suffix
	// (default for English locales) or 24-hour.
	AMPM bool

	// SkipDisabled hides options that fail validation instead of
	// painting them disabled. Useful for short business-hours lists.
	SkipDisabled bool

	// Constraints embeds Min/Max/ShouldDisableTime. DisablePast and
	// DisableFuture are ignored — they're a date concept and a time-
	// only widget has no anchor for "now."
	Constraints

	value time.Time

	list     *inputs.ButtonGroup
	scroller *inputs.Container
	options  []time.Time

	// revealPending requests centring the selected row in the scroller on
	// the next Layout. Set by syncSelection (so SetValue and Rebuild both
	// trigger it), never by the user-click path.
	revealPending bool

	changed core.Publisher[time.Time]
}

// NewDigitalClock constructs a digital clock with 30-minute Step and
// 12-hour AMPM inputs.
func NewDigitalClock(id string) *DigitalClock {
	c := &DigitalClock{
		BaseWidget: core.NewBaseWidget(id),
		Step:       30 * time.Minute,
		AMPM:       true,
	}
	c.SetSelf(c)
	// One vertical Segmented column: each time is a segment at Medium
	// density (40px rows). AllowNone stays false so re-clicking the
	// selected time keeps it selected instead of clearing the highlight.
	c.list = inputs.NewSegmentedGroup(id + "-list")
	c.list.Vertical = true
	c.list.SetSize(theme.ButtonSizeMedium)
	c.list.SubscribeChanged(func(i int) {
		if i < 0 || i >= len(c.options) {
			return
		}
		c.value = c.options[i]
		c.changed.Publish(c.value)
	})
	c.scroller = inputs.NewContainer(id + "-scroll")
	c.scroller.SetVariant(theme.ContainerPlain)
	c.scroller.OverflowY = inputs.OverflowAuto
	c.scroller.AddChild(c.list)
	c.AddChild(c.scroller)
	c.rebuild()
	return c
}

// SetValue updates the selected time and re-syncs the underlying list.
// Accepts any time.Time; the date part is stripped via TimeOnly.
func (c *DigitalClock) SetValue(t time.Time) {
	if t.IsZero() {
		c.value = time.Time{}
	} else {
		c.value = TimeOnly(t)
	}
	c.syncSelection()
	c.RepaintSelf()
}

// Value returns the current selection (zero when unset).
func (c *DigitalClock) Value() time.Time { return c.value }

// SubscribeChanged registers fn for selection-change notifications.
func (c *DigitalClock) SubscribeChanged(fn func(time.Time)) func() {
	return c.changed.Subscribe(fn)
}

// Rebuild re-populates the option list from the current Step / bounds.
// Called automatically by NewDigitalClock and SetValue; consumers
// invoke it when they mutate Step or Constraints at runtime.
func (c *DigitalClock) Rebuild() { c.rebuild(); c.RepaintSelf() }

func (c *DigitalClock) rebuild() {
	step := c.Step
	if step < time.Minute {
		step = time.Minute
	}
	// Default range: 00:00 to just-before 24:00.
	startH, startM, startS := 0, 0, 0
	endH := 24
	if !c.Constraints.Min.IsZero() {
		mh, mm, ms := c.Constraints.Min.Clock()
		startH, startM, startS = mh, mm, ms
	}
	if !c.Constraints.Max.IsZero() {
		endH = c.Constraints.Max.Hour() + 1
	}
	c.options = c.options[:0]
	labels := make([]string, 0, 48)
	startD := time.Duration(startH)*time.Hour + time.Duration(startM)*time.Minute + time.Duration(startS)*time.Second
	endD := time.Duration(endH) * time.Hour
	if !c.Constraints.Max.IsZero() {
		mh, mm, ms := c.Constraints.Max.Clock()
		endD = time.Duration(mh)*time.Hour + time.Duration(mm)*time.Minute + time.Duration(ms)*time.Second
	}
	for d := startD; d <= endD; d += step {
		h := int(d / time.Hour)
		m := int((d % time.Hour) / time.Minute)
		s := int((d % time.Minute) / time.Second)
		if h >= 24 {
			break
		}
		t := time.Date(timeOnlySentinelYear, 1, 1, h, m, s, 0, time.UTC)
		if c.SkipDisabled && c.isDisabled(t) {
			continue
		}
		c.options = append(c.options, t)
		labels = append(labels, formatClockLabel(t, c.AMPM))
	}
	c.list.SetSource(data.NewStrings(labels...))
	c.syncSelection()
}

func (c *DigitalClock) isDisabled(t time.Time) bool {
	return ValidateTime(t, c.Constraints) != ErrNone
}

func (c *DigitalClock) syncSelection() {
	if c.value.IsZero() {
		c.list.SetActive(-1)
		return
	}
	for i, t := range c.options {
		if t.Hour() == c.value.Hour() && t.Minute() == c.value.Minute() && t.Second() == c.value.Second() {
			c.list.SetActive(i)
			c.revealPending = true
			return
		}
	}
	c.list.SetActive(-1)
}

// scrolledColumnWidth is the width a vertical Segmented column needs inside a
// vertically scrolling Container: the group's natural width (its widest
// member) plus the scrollbar gutter the scroller reserves beside it — the bar
// plus its tight gap, through Tokens.ScrollbarGutter.
func scrolledColumnWidth(g *inputs.ButtonGroup) int {
	if g.Len() == 0 {
		return 0
	}
	tok := theme.Active().Tokens
	return g.Measure(render.Constraints{}).W + tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits))
}

// revealRow scrolls scroller so the selected row idx of g is centred in the
// viewport where the range allows (ScrollTo pins the first and last rows to
// the ends). Row offsets are content-relative (rect.Y - g.Bounds().Y), which
// is invariant under the scroll offset.
func revealRow(sc *inputs.Container, g *inputs.ButtonGroup, idx int) {
	rect := g.EntryBounds(idx)
	if rect.IsEmpty() {
		return
	}
	rowTop := rect.Y - g.Bounds().Y
	vh := sc.Bounds().H
	sc.ScrollTo(0, rowTop-(vh-rect.H)/2)
}

func (c *DigitalClock) Measure(cs render.Constraints) render.Size {
	tok := theme.Active().Tokens
	// The widget owns its size hint: the column is at least as wide as the
	// group's widest member plus the scroller's gutter — the bar plus its
	// tight gap, through Tokens.ScrollbarGutter — so no time label is
	// squeezed under the scrollbar at the clock's own measure.
	// DigitalClockMinWidth stays the floor.
	w := max(tok.DigitalClockMinWidth, scrolledColumnWidth(c.list))
	rows := len(c.options)
	if rows == 0 {
		rows = 8 // sensible default before populated
	}
	// Row height comes from a member's measured height (a Medium Button),
	// not the DigitalClockRowHeight token — the token now only caps the
	// visible list height (see MultiSectionDigitalClock.Measure).
	rowH := tok.Space(10)
	if c.list.Len() > 0 {
		if b := c.list.Button(0); b != nil {
			if h := b.Measure(render.Constraints{}).H; h > 0 {
				rowH = h
			}
		}
	}
	h := rows * rowH
	if h > tok.PickerSurfaceMaxHeight {
		h = tok.PickerSurfaceMaxHeight
	}
	return c.ClampToHints(render.Size{W: w, H: h}, cs)
}

func (c *DigitalClock) Layout(r render.Rect) {
	c.SetBounds(r)
	c.scroller.Layout(r)
	if c.revealPending && c.list.Active() >= 0 && c.list.Active() < c.list.Len() {
		revealRow(c.scroller, c.list, c.list.Active())
		c.revealPending = false
	}
}

func (c *DigitalClock) Draw(s canvas.Surface) {
	c.scroller.Draw(s)
}

// Children routes events through the scroller, never the inner group
// directly.
func (c *DigitalClock) Children() []core.Widget {
	return []core.Widget{c.scroller}
}

// formatClockLabel formats t as a digital-clock entry. Uses the active
// locale's AMText/PMText when AMPM is true.
func formatClockLabel(t time.Time, ampm bool) string {
	h, m, s := t.Clock()
	if ampm {
		loc := timefmt.ActiveLocale()
		suffix := loc.AMText
		if h >= 12 {
			suffix = loc.PMText
		}
		hh := h % 12
		if hh == 0 {
			hh = 12
		}
		if s == 0 {
			return fmt.Sprintf("%d:%02d %s", hh, m, suffix)
		}
		return fmt.Sprintf("%d:%02d:%02d %s", hh, m, s, suffix)
	}
	if s == 0 {
		return fmt.Sprintf("%02d:%02d", h, m)
	}
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// digitalClockRowMult expresses the DigitalClockRowHeight token as the Space
// multiple SelectableList.RowHeightMult takes, so the list's rows keep the
// token's pixel height at the active SpacingBase.
func digitalClockRowMult() float64 {
	tk := theme.Active().Tokens
	base := tk.SpacingBase
	if base == 0 {
		base = 4
	}
	return float64(tk.DigitalClockRowHeight) / float64(base)
}
