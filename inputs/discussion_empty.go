package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// SubscribeEmptyAction registers fn to run each time the action button of
// the Discussion's empty state is clicked (shown only while EmptyAction is
// set). Returns a handle that unsubscribes fn when called.
func (d *Discussion) SubscribeEmptyAction(fn func()) func() {
	return d.emptyState.subscribe(fn)
}

// emptyStateShown reports whether the owned EmptyState takes the empty slot
// now: EmptyTitle is set and the rule that shows the "No comments yet" label
// holds (zero comments, finished loading, no source error). Children,
// Measure and Layout all read this one predicate.
func (d *Discussion) emptyStateShown() bool {
	return d.EmptyTitle != "" && !d.loading && d.errMsg == "" && len(d.comments) == 0
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the Discussion (listed by AllChildren from then on), configured
// from the Empty* fields. Its action re-publishes as the Discussion's
// EmptyAction.
func (d *Discussion) emptyStateFor() *EmptyState {
	return d.emptyState.widget(d, d.EmptyIcon, d.EmptyTitle, d.EmptyHint, d.EmptyAction)
}

// emptyStateSize is the owned EmptyState's measure against maxW.
func (d *Discussion) emptyStateSize(maxW int) render.Size {
	return d.emptyStateFor().Measure(render.Constraints{MaxW: maxW})
}

// syncEmptyState syncs the empty slot to the Empty* fields: the "No comments
// yet" label shows under its rule only while the owned EmptyState does not,
// and the state is configured and visible only while it does. refresh calls
// it, and so do Measure and Layout, so assigning the exported fields on a
// live Discussion takes effect on the next pass without another refresh.
func (d *Discussion) syncEmptyState() {
	shown := d.emptyStateShown()
	d.empty.SetVisible(!d.loading && d.errMsg == "" && len(d.comments) == 0 && !shown)
	if shown {
		d.emptyStateFor().SetVisible(true)
	} else if d.emptyState.state != nil {
		d.emptyState.state.SetVisible(false)
	}
}

// Children reports the declared parts plus the owned EmptyState, but only
// while it fills the empty slot (emptyStateShown, the predicate Measure,
// Layout and Draw read), so its action button is clickable and focusable then and
// unreachable otherwise.
func (d *Discussion) Children() []core.Widget {
	base := d.BaseWidget.Children()
	if !d.emptyStateShown() {
		return base
	}
	out := make([]core.Widget, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, d.emptyStateFor())
	return out
}

// AllChildren returns the declared parts plus the owned EmptyState once it
// is built, whether or not it is shown, so FindByID resolves it and unmount
// tears it down.
func (d *Discussion) AllChildren() []core.Widget {
	base := d.BaseWidget.Children()
	if d.emptyState.state == nil {
		return base
	}
	out := make([]core.Widget, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, d.emptyState.state)
	return out
}

// Draw paints the declared parts, then the owned EmptyState while it fills
// the empty slot (emptyStateShown, the predicate Children reads). Go has no
// virtual dispatch through the embedded BaseWidget: its Draw paints
// BaseWidget.Children, not the override above, so without this the state
// would be laid out and clickable but never painted. Invariant: Draw paints
// exactly the set Children returns. It paints the state at the bounds
// Layout gave it and does not lay out again: layoutEmptyState moves the
// composer relative to its current bounds, so it is not idempotent.
func (d *Discussion) Draw(s canvas.Surface) {
	d.BaseWidget.Draw(s)
	if !d.emptyStateShown() {
		return
	}
	core.DrawChildrenClipped(s, d.Bounds(), []core.Widget{d.emptyStateFor()})
}

// layoutEmptyState places the owned EmptyState in the slot the "No comments
// yet" label vacated: between the timeline and the composer, one row gap
// below the timeline and one above the composer. Absorbing: the timeline is
// empty, so it gives up the strip and the composer stays pinned at the
// bottom. Visible: the composer shifts down into the slack Measure reserved
// and the state takes its old slot. The block stays inside the widget even
// at degenerate heights.
func (d *Discussion) layoutEmptyState(r render.Rect) {
	st := d.emptyStateFor()
	gap := d.rowGap()
	es := st.Measure(render.Constraints{MaxW: r.W})
	w := min(es.W, r.W)
	if w <= 0 {
		w = r.W
	}
	x := r.X + (r.W-w)/2
	tb, cb := d.timeline.Bounds(), d.composer.Bounds()
	if d.OverflowY.absorbs() {
		nh := tb.H - (es.H + gap)
		if nh < 0 {
			nh = 0
		}
		d.timeline.Layout(render.Rect{X: tb.X, Y: tb.Y, W: tb.W, H: nh})
		y := d.timeline.Bounds().Bottom() + gap
		if y+es.H > r.Bottom() {
			y = r.Bottom() - es.H
		}
		if y < r.Y {
			y = r.Y
		}
		st.Layout(render.Rect{X: x, Y: y, W: w, H: es.H})
		return
	}
	st.Layout(render.Rect{X: x, Y: cb.Y, W: w, H: es.H})
	d.composer.Layout(render.Rect{X: cb.X, Y: cb.Y + es.H + gap, W: cb.W, H: cb.H})
}

// discussionEmptyCatalog returns the Discussion's four empty-state
// FieldSpecs and the EmptyAction signal entry through the shared
// emptySlotCatalog, so every empty-state owner meets the same names, labels,
// defaults and order. The signal fires when the action button of the
// Discussion's empty state is clicked (the state shows only while EmptyTitle
// is set and the Discussion lists no comments; the button only while
// EmptyAction is set). Nullary, backed by SubscribeEmptyAction.
func discussionEmptyCatalog() ([]catalog.FieldSpec, catalog.SignalEntry) {
	return emptySlotCatalog(treeEmptyIconDefault,
		func(w core.Widget) any { return w.(*Discussion).EmptyIcon },
		func(w core.Widget, v any) { d := w.(*Discussion); d.EmptyIcon = v.(string); d.refresh() },
		func(w core.Widget) any { return w.(*Discussion).EmptyTitle },
		func(w core.Widget, v any) { d := w.(*Discussion); d.EmptyTitle = v.(string); d.refresh() },
		func(w core.Widget) any { return w.(*Discussion).EmptyHint },
		func(w core.Widget, v any) { d := w.(*Discussion); d.EmptyHint = v.(string); d.refresh() },
		func(w core.Widget) any { return w.(*Discussion).EmptyAction },
		func(w core.Widget, v any) { d := w.(*Discussion); d.EmptyAction = v.(string); d.refresh() },
	)
}
