package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// ClockSteps controls the per-column granularity of
// MultiSectionDigitalClock. Zero values fall back to 1.
type ClockSteps struct {
	Hours, Minutes, Seconds int
}

// MultiSectionDigitalClock renders 2-4 side-by-side scrollable columns
// for hours / minutes / (optional seconds) / (optional AM-PM). Mirrors
// MUI's MultiSectionDigitalClock.
//
// Variants supported:
//   - AMPM (bool) — adds an AM/PM column at the right.
//   - WithSeconds (bool) — adds a seconds column between minutes and
//     AM-PM.
//   - Steps — independent per-column step sizes.
//
// **invariant:** at any time, the value held by the widget is the
// composition of (hour from hours column) + (minute from minutes
// column) + (second from seconds column, zero when WithSeconds is
// false) + (12-hour wrap from the AM/PM column, when AMPM is true).
type MultiSectionDigitalClock struct {
	*core.BaseWidget

	AMPM        bool
	WithSeconds bool
	Steps       ClockSteps

	Constraints

	value time.Time

	hours    *inputs.ButtonGroup
	minutes  *inputs.ButtonGroup
	seconds  *inputs.ButtonGroup
	meridian *inputs.ButtonGroup

	hScroller *inputs.Container
	mScroller *inputs.Container
	sScroller *inputs.Container

	// revealPending requests centring the selected row of each visible
	// column in its scroller on the next Layout. Set by syncSelection,
	// never by the user-click path.
	revealPending bool

	hourValues   []int
	minuteValues []int
	secondValues []int

	changed core.Publisher[time.Time]
}

// NewMultiSectionDigitalClock builds a 24-hour clock with 1-hour and
// 5-minute defaults. Toggle AMPM / WithSeconds to add columns.
func NewMultiSectionDigitalClock(id string) *MultiSectionDigitalClock {
	c := &MultiSectionDigitalClock{
		BaseWidget: core.NewBaseWidget(id),
		Steps:      ClockSteps{Hours: 1, Minutes: 5, Seconds: 5},
	}
	c.SetSelf(c)
	c.hours = c.newColumn(id+"-h", func(i int) {
		c.value = c.recompose(c.hourValues[i], -1, -1, -1)
		c.changed.Publish(c.value)
	})
	c.minutes = c.newColumn(id+"-m", func(i int) {
		c.value = c.recompose(-1, c.minuteValues[i], -1, -1)
		c.changed.Publish(c.value)
	})
	c.seconds = c.newColumn(id+"-s", func(i int) {
		c.value = c.recompose(-1, -1, c.secondValues[i], -1)
		c.changed.Publish(c.value)
	})
	c.meridian = c.newColumn(id+"-ap", func(i int) {
		c.value = c.recompose(-1, -1, -1, i)
		c.changed.Publish(c.value)
	})
	c.hScroller = c.wrapColumn(id+"-h-scroll", c.hours)
	c.mScroller = c.wrapColumn(id+"-m-scroll", c.minutes)
	c.sScroller = c.wrapColumn(id+"-s-scroll", c.seconds)
	c.AddChild(c.hScroller)
	c.AddChild(c.mScroller)
	c.AddChild(c.sScroller)
	c.AddChild(c.meridian)
	c.Rebuild()
	return c
}

func (c *MultiSectionDigitalClock) wrapColumn(id string, g *inputs.ButtonGroup) *inputs.Container {
	sc := inputs.NewContainer(id)
	sc.SetVariant(theme.ContainerPlain)
	sc.OverflowY = inputs.OverflowAuto
	sc.AddChild(g)
	return sc
}

// newColumn builds one vertical Segmented column. Members come from
// SetSource in Rebuild; Changed drives the column's commit. AllowNone
// stays false (NewSegmentedGroup's default) so re-clicking the selected
// row keeps it selected instead of clearing the highlight.
func (c *MultiSectionDigitalClock) newColumn(id string, on func(int)) *inputs.ButtonGroup {
	g := inputs.NewSegmentedGroup(id)
	g.Vertical = true
	g.SetSize(theme.ButtonSizeMedium)
	g.SubscribeChanged(func(i int) {
		if i >= 0 {
			on(i)
		}
	})
	return g
}

// SetValue updates the widget value (time-only); columns sync.
func (c *MultiSectionDigitalClock) SetValue(t time.Time) {
	if t.IsZero() {
		c.value = time.Time{}
	} else {
		c.value = TimeOnly(t)
	}
	c.syncSelection()
	c.RepaintSelf()
}

// Value returns the current time-only value.
func (c *MultiSectionDigitalClock) Value() time.Time { return c.value }

// SubscribeChanged registers fn for value-change notifications.
func (c *MultiSectionDigitalClock) SubscribeChanged(fn func(time.Time)) func() {
	return c.changed.Subscribe(fn)
}

// Rebuild repopulates each column from the current Steps + Constraints.
func (c *MultiSectionDigitalClock) Rebuild() {
	stepH := c.Steps.Hours
	if stepH < 1 {
		stepH = 1
	}
	stepM := c.Steps.Minutes
	if stepM < 1 {
		stepM = 1
	}
	stepS := c.Steps.Seconds
	if stepS < 1 {
		stepS = 1
	}
	c.hourValues = c.hourValues[:0]
	c.minuteValues = c.minuteValues[:0]
	c.secondValues = c.secondValues[:0]
	loc := timefmt.ActiveLocale()

	maxHour := 23
	if c.AMPM {
		maxHour = 11
	}
	for h := 0; h <= maxHour; h += stepH {
		c.hourValues = append(c.hourValues, h)
	}
	for m := 0; m < 60; m += stepM {
		c.minuteValues = append(c.minuteValues, m)
	}
	for s := 0; s < 60; s += stepS {
		c.secondValues = append(c.secondValues, s)
	}

	hourLabels := make([]string, len(c.hourValues))
	for i, h := range c.hourValues {
		hh := h
		if c.AMPM && hh == 0 {
			hh = 12
		}
		hourLabels[i] = fmt.Sprintf("%02d", hh)
	}
	minLabels := make([]string, len(c.minuteValues))
	for i, m := range c.minuteValues {
		minLabels[i] = fmt.Sprintf("%02d", m)
	}
	secLabels := make([]string, len(c.secondValues))
	for i, s := range c.secondValues {
		secLabels[i] = fmt.Sprintf("%02d", s)
	}
	c.hours.SetSource(data.NewStrings(hourLabels...))
	c.minutes.SetSource(data.NewStrings(minLabels...))
	c.seconds.SetSource(data.NewStrings(secLabels...))
	c.meridian.SetSource(data.NewStrings(loc.AMText, loc.PMText))

	c.syncSelection()
}

func (c *MultiSectionDigitalClock) syncSelection() {
	if c.value.IsZero() {
		c.hours.SetActive(-1)
		c.minutes.SetActive(-1)
		c.seconds.SetActive(-1)
		c.meridian.SetActive(-1)
		return
	}
	h, m, s := c.value.Clock()
	if c.AMPM {
		c.meridian.SetActive(btoi(h >= 12))
		h = h % 12
	}
	c.hours.SetActive(slices.Index(c.hourValues, h))
	c.minutes.SetActive(slices.Index(c.minuteValues, m))
	if c.WithSeconds {
		c.seconds.SetActive(slices.Index(c.secondValues, s))
	}
	c.revealPending = true
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// recompose builds the new value time, substituting only the
// just-changed column. Pass -1 for columns that should retain their
// current selection.
func (c *MultiSectionDigitalClock) recompose(h, m, s, ap int) time.Time {
	ch, cm, cs := 0, 0, 0
	if !c.value.IsZero() {
		ch, cm, cs = c.value.Clock()
	}
	if h >= 0 {
		ch = h
	}
	if m >= 0 {
		cm = m
	}
	if s >= 0 {
		cs = s
	}
	// Apply AM/PM wrap.
	if c.AMPM {
		// ap=-1 keeps existing meridian, derived from existing hour.
		isPM := ch >= 12
		if ap == 0 {
			isPM = false
		} else if ap == 1 {
			isPM = true
		}
		// Strip any existing PM wrap, then re-add when isPM.
		ch = ch % 12
		if isPM {
			ch += 12
		}
	}
	if !c.WithSeconds {
		cs = 0
	}
	return time.Date(timeOnlySentinelYear, 1, 1, ch, cm, cs, 0, time.UTC)
}

func (c *MultiSectionDigitalClock) Measure(cs render.Constraints) render.Size {
	tok := theme.Active().Tokens
	w := 0
	for _, cw := range c.columnWidths() {
		w += cw
	}
	h := 8 * tok.DigitalClockRowHeight // 8 visible rows worth
	if h > tok.PickerSurfaceMaxHeight {
		h = tok.PickerSurfaceMaxHeight
	}
	return c.ClampToHints(render.Size{W: w, H: h}, cs)
}

func (c *MultiSectionDigitalClock) Layout(r render.Rect) {
	c.SetBounds(r)
	widths := fitColumnWidths(c.columnWidths(), r.W)
	x := r.X
	c.hScroller.Layout(render.Rect{X: x, Y: r.Y, W: widths[0], H: r.H})
	x += widths[0]
	c.mScroller.Layout(render.Rect{X: x, Y: r.Y, W: widths[1], H: r.H})
	x += widths[1]
	k := 2
	if c.WithSeconds {
		c.sScroller.Layout(render.Rect{X: x, Y: r.Y, W: widths[k], H: r.H})
		x += widths[k]
		k++
	}
	if c.AMPM {
		colW := widths[k]
		// The meridian strip has only two rows (AM/PM); centre it vertically
		// against the full-height number columns instead of pinning it to the
		// top with a void beneath. Its height is its own measured height
		// (two Medium segments), not a token multiple.
		mh := min(c.meridian.Measure(render.Constraints{MaxW: colW}).H, r.H)
		my := r.Y
		if r.H > mh {
			my = r.Y + (r.H-mh)/2
		}
		c.meridian.Layout(render.Rect{X: x, Y: my, W: colW, H: mh})
	}
	if c.revealPending {
		if c.hours.Active() >= 0 && c.hours.Active() < c.hours.Len() {
			revealRow(c.hScroller, c.hours, c.hours.Active())
		}
		if c.minutes.Active() >= 0 && c.minutes.Active() < c.minutes.Len() {
			revealRow(c.mScroller, c.minutes, c.minutes.Active())
		}
		if c.WithSeconds && c.seconds.Active() >= 0 && c.seconds.Active() < c.seconds.Len() {
			revealRow(c.sScroller, c.seconds, c.seconds.Active())
		}
		c.revealPending = false
	}
	core.CollapseHiddenBounds(c.BaseWidget.Children(), r)
}

// columnWidths returns each visible column's width in order (hours, minutes,
// then seconds and the meridian when shown). The widget owns its size hints:
// a column is DigitalClockSectionWidth or, when wider, what its group needs —
// the widest member plus the scrollbar gutter for the scrolled number
// columns (the bar plus its tight gap, through Tokens.ScrollbarGutter), the
// widest member alone for the unscrolled meridian — so no label
// is squeezed at the clock's own measure.
func (c *MultiSectionDigitalClock) columnWidths() []int {
	floor := theme.Active().Tokens.DigitalClockSectionWidth
	out := []int{
		max(floor, scrolledColumnWidth(c.hours)),
		max(floor, scrolledColumnWidth(c.minutes)),
	}
	if c.WithSeconds {
		out = append(out, max(floor, scrolledColumnWidth(c.seconds)))
	}
	if c.AMPM {
		mw := 0
		if c.meridian.Len() > 0 {
			mw = c.meridian.Measure(render.Constraints{}).W
		}
		out = append(out, max(floor, mw))
	}
	return out
}

// fitColumnWidths returns widths unchanged when they fit avail, and otherwise
// scales them proportionally so they sum to exactly avail (the last column
// takes the rounding remainder), keeping every column inside the grant. The
// Segmented groups squeeze to the narrower columns.
func fitColumnWidths(widths []int, avail int) []int {
	total := 0
	for _, w := range widths {
		total += w
	}
	if total <= avail || total == 0 {
		return widths
	}
	avail = max(0, avail)
	out := make([]int, len(widths))
	used := 0
	for i, w := range widths {
		if i == len(widths)-1 {
			out[i] = avail - used
			break
		}
		out[i] = w * avail / total
		used += out[i]
	}
	return out
}

func (c *MultiSectionDigitalClock) Draw(s canvas.Surface) {
	c.hScroller.Draw(s)
	c.mScroller.Draw(s)
	if c.WithSeconds {
		c.sScroller.Draw(s)
	}
	if c.AMPM {
		c.meridian.Draw(s)
	}
}

// Children routes events through the column scrollers (and the meridian
// group, which needs no scroller), never the inner groups directly. Hidden
// columns are excluded.
func (c *MultiSectionDigitalClock) Children() []core.Widget {
	out := []core.Widget{c.hScroller, c.mScroller}
	if c.WithSeconds {
		out = append(out, c.sScroller)
	}
	if c.AMPM {
		out = append(out, c.meridian)
	}
	return out
}

// AllChildren is every column, the hidden ones too, so that unmount reaches them.
func (c *MultiSectionDigitalClock) AllChildren() []core.Widget {
	return []core.Widget{c.hScroller, c.mScroller, c.sScroller, c.meridian}
}
