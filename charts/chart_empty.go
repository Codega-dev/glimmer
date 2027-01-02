package charts

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file owns the chart's empty state: the EmptyState widget the chart
// shows in place of its plot when a bound query returns nothing. The four
// Empty* fields carry the same meaning they have on Tree, but the slot
// itself is not shared: emptySlot is unexported in inputs, so the chart
// owns an inputs.EmptyState directly (id "<id>-empty") and re-publishes its
// action through its own publisher.

// SubscribeEmptyAction registers fn to run each time the action button of
// the chart's empty state is clicked (shown only while EmptyAction is set).
// Returns a handle that unsubscribes fn when called.
func (c *Chart) SubscribeEmptyAction(fn func()) func() {
	return c.emptyAction.Subscribe(func(struct{}) { fn() })
}

// emptyStateShown reports whether the owned EmptyState fills the chart now:
// EmptyTitle is set, the chart is bound to a source, no query is in flight
// and the plot holds no data. An unbound chart keeps "Not connected to
// data"; a chart still waiting on its source keeps whatever it painted
// before. Children, Layout and Draw all read this one predicate.
func (c *Chart) emptyStateShown() bool {
	if c.EmptyTitle == "" {
		return false
	}
	if c.source == nil {
		return false
	}
	if c.loading {
		return false
	}
	return c.plotEmpty()
}

// plotHasContent reports whether the plot has anything to draw. For an arc
// chart it is the test paintArc makes: any sector, any legend item, or the
// Outline option. The keep-empty-plot opt-out counts as content for every
// chart: the caller wants the empty grid and axes drawn instead of an
// empty message.
// For every other chart it is !plotEmpty(), except that a resolved rule
// counts as content to paint: a threshold alone does not fill the plot for
// the EmptyState, but its line still draws over the axes.
func (c *Chart) plotHasContent() bool {
	if c.KeepEmptyPlot {
		return true
	}
	if c.arcOnly() {
		m := c.arcBuild()
		return len(m.sectors) > 0 || len(m.items) > 0 || c.arcOpts().Outline
	}
	if !c.plotEmpty() {
		return true
	}
	for i := range c.resolved {
		if c.resolved[i].layer.Mark == MarkRule && c.resolved[i].len() > 0 {
			return true
		}
	}
	return false
}

// emptyMessage is the only place that decides the text painted for an empty
// plot. It is "" when the configured EmptyState owns the chart, while a
// query is in flight, or when the plot has content; otherwise it says which
// kind of empty the chart is: unbound, or bound with no data.
func (c *Chart) emptyMessage() string {
	if c.emptyStateShown() || c.loading || c.plotHasContent() {
		return ""
	}
	if c.source == nil {
		return "Not connected to data"
	}
	return "No data"
}

// plotReplaced reports whether the plot is not drawn: the configured
// EmptyState owns the chart, or the plot has nothing to draw.
//
// **invariant:** paintStatic, paintOverlay and the gesture handlers read
// this predicate and none of them tests frames or source itself.
func (c *Chart) plotReplaced() bool {
	return c.emptyStateShown() || !c.plotHasContent()
}

// plotEmpty reports whether the plot holds no data: no resolved series
// carries a sample. Rules are chrome rather than data, so a threshold
// alone does not fill the plot; hidden series still hold their samples,
// so hiding every series through the legend is not empty data.
func (c *Chart) plotEmpty() bool {
	for i := range c.resolved {
		if c.resolved[i].layer.Mark == MarkRule {
			continue
		}
		if c.resolved[i].len() > 0 {
			return false
		}
	}
	return true
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the chart (listed by AllChildren from then on), configured
// from the Empty* fields. Its action re-publishes as the chart's
// EmptyAction.
func (c *Chart) emptyStateFor() *inputs.EmptyState {
	if c.empty == nil {
		e := inputs.NewEmptyState(c.ID() + "-empty")
		e.SetParent(c)
		e.SubscribeActionClicked(func() { c.emptyAction.Publish(struct{}{}) })
		c.empty = e
	}
	e := c.empty
	if e.Icon != c.EmptyIcon {
		e.SetIcon(c.EmptyIcon)
	}
	if e.Title != c.EmptyTitle {
		e.SetTitle(c.EmptyTitle)
	}
	if e.Hint != c.EmptyHint {
		e.SetHint(c.EmptyHint)
	}
	if e.ActionText != c.EmptyAction || e.ActionIcon != theme.IconAdd {
		e.SetAction(c.EmptyAction, theme.IconAdd)
	}
	return e
}

// emptyStateRect places the EmptyState centred in the chart's bounds: at
// its measure against the bounds width (capped to it), with any free
// height split equally above and below.
func (c *Chart) emptyStateRect() render.Rect {
	e := c.emptyStateFor()
	body := c.Bounds()
	sz := e.Measure(render.Constraints{MaxW: body.W})
	w := min(sz.W, body.W)
	return render.Rect{
		X: body.X + (body.W-w)/2,
		Y: body.Y + max(0, body.H-sz.H)/2,
		W: w,
		H: sz.H,
	}
}

// layoutEmptyState lays the EmptyState out in its slot while it is shown.
func (c *Chart) layoutEmptyState() {
	if !c.emptyStateShown() {
		return
	}
	c.emptyStateFor().Layout(c.emptyStateRect())
}

// drawEmptyState paints the EmptyState while it is shown. It lays the
// EmptyState out first: a host may repaint without re-laying the chart out
// after the data settled.
func (c *Chart) drawEmptyState(s canvas.Surface) {
	if !c.emptyStateShown() {
		return
	}
	c.layoutEmptyState()
	c.emptyStateFor().Draw(s)
}

// Children reports the owned EmptyState, but only while it fills the chart
// (emptyStateShown, the predicate Layout and Draw read) — so its action
// button is clickable and focusable then and unreachable otherwise. The
// owned DataError is likewise listed only while it fills the chart
// (failedData), so its retry button is clickable then and unreachable
// otherwise.
func (c *Chart) Children() []core.Widget {
	base := c.BaseWidget.Children()
	if !c.emptyStateShown() && !c.failedData() {
		return base
	}
	out := make([]core.Widget, 0, len(base)+2)
	out = append(out, base...)
	if c.emptyStateShown() {
		out = append(out, c.emptyStateFor())
	}
	if c.failedData() {
		out = append(out, c.dataErrorFor())
	}
	return out
}

// AllChildren returns every widget the chart owns, whether or not it is on
// screen now: Children lists what the dispatcher should route to, and a
// subtree walk that stopped there would never unmount the rest. The owned
// empty state points back at the chart as its parent, so one of those left
// holding a theme hook keeps the chart reachable.
//
// **invariant:** every widget the chart builds with SetParent(c) and keeps
// in a field is returned here. A new one that is left out is never
// unmounted.
func (c *Chart) AllChildren() []core.Widget {
	children := c.Children()
	out := children
	seen := func(w core.Widget) bool {
		for _, ch := range out {
			if ch == w {
				return true
			}
		}
		return false
	}
	if c.empty != nil && !seen(c.empty) {
		out = append(append([]core.Widget(nil), out...), core.Widget(c.empty))
	}
	if c.dataErr != nil && !seen(c.dataErr) {
		out = append(append([]core.Widget(nil), out...), core.Widget(c.dataErr))
	}
	return out
}
