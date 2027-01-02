package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// timelineEmptyIconDefault is the EmptyIcon NewTimeline sets: the same inbox
// glyph a standalone EmptyState shows.
const timelineEmptyIconDefault = material.Inbox

// SubscribeEmptyAction registers fn to run each time the action button of
// the Timeline's empty state is clicked (shown only while EmptyAction is
// set). Returns a handle that unsubscribes fn when called.
func (t *Timeline) SubscribeEmptyAction(fn func()) func() {
	return t.empty.subscribe(fn)
}

// emptyStateShown reports whether the owned EmptyState fills the body now:
// EmptyTitle is set, the Timeline holds no events and loading has finished
// (no bound source fetch is in flight; a Timeline with no source shows it at
// once). Children, Measure, Layout and Draw all read this one predicate.
func (t *Timeline) emptyStateShown() bool {
	if t.EmptyTitle == "" || len(t.events) > 0 || t.loading {
		return false
	}
	return true
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the Timeline (listed by AllChildren from then on), configured
// from the Empty* fields. Its action re-publishes as the Timeline's
// EmptyAction.
func (t *Timeline) emptyStateFor() *EmptyState {
	return t.empty.widget(t, t.EmptyIcon, t.EmptyTitle, t.EmptyHint, t.EmptyAction)
}

// emptyStateSize is the EmptyState's measure against maxW (0 = unbounded):
// what Measure grows a content-sized Timeline to while it is shown.
func (t *Timeline) emptyStateSize(maxW int) render.Size {
	return t.emptyStateFor().Measure(render.Constraints{MaxW: maxW})
}

// emptyStateRect places the EmptyState centred in the Timeline's bounds: at
// its measure against the bounds width (capped to it), with any free height
// split equally above and below.
func (t *Timeline) emptyStateRect() render.Rect {
	t.emptyStateFor()
	return t.empty.rect(t.Bounds())
}

// layoutEmptyState lays the EmptyState out in its slot while it is shown.
func (t *Timeline) layoutEmptyState() {
	if !t.emptyStateShown() {
		return
	}
	t.emptyStateFor().Layout(t.emptyStateRect())
}

// drawEmptyState paints the EmptyState while it is shown. It lays the
// EmptyState out first, as Draw re-measures rows first: a host may repaint
// without re-laying the Timeline out after the data settled.
func (t *Timeline) drawEmptyState(s canvas.Surface) {
	if !t.emptyStateShown() {
		return
	}
	t.layoutEmptyState()
	t.emptyStateFor().Draw(s)
}

// Children reports the event rows (and Feed day-group headers) plus, only
// while it fills the body (emptyStateShown, the predicate Layout and Draw
// read), the owned EmptyState — so its action button is clickable and
// focusable then and unreachable otherwise.
func (t *Timeline) Children() []core.Widget {
	base := t.BaseWidget.Children()
	if t.failedData() {
		return []core.Widget{t.dataErrorFor()}
	}
	if !t.emptyStateShown() {
		return base
	}
	out := make([]core.Widget, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, t.emptyStateFor())
	return out
}

// AllChildren returns every widget the Timeline owns, whether or not it is
// on screen now: Children lists what the dispatcher should route to, and a
// subtree walk that stopped there would never unmount the rest. Each of
// those widgets points back at the Timeline as its parent, so one of them
// left holding a theme hook keeps the Timeline reachable.
//
// **invariant:** every widget the Timeline builds with SetParent(t) and keeps
// in a field is returned here. A new one that is left out is never unmounted.
func (t *Timeline) AllChildren() []core.Widget {
	children := t.Children()
	if t.dataErr != nil {
		found := false
		for _, w := range children {
			if w == core.Widget(t.dataErr) {
				found = true
			}
		}
		if !found {
			children = append(append([]core.Widget(nil), children...), core.Widget(t.dataErr))
		}
	}
	if t.empty.state == nil {
		return children
	}
	for _, w := range children {
		if w == t.empty.state {
			return children
		}
	}
	return append(append([]core.Widget(nil), children...), t.empty.state)
}

// Measure returns the rows' natural size, or the shown empty state's size
// while it fills the body (emptyStateShown).
func (t *Timeline) Measure(c render.Constraints) render.Size {
	if t.waitingData() || t.failedData() {
		return t.BaseWidget.ClampToHints(render.Size{W: c.MaxW, H: 5 * theme.Active().Tokens.Space(8)}, c)
	}
	if !t.emptyStateShown() {
		return t.BaseWidget.Measure(c)
	}
	es := t.emptyStateSize(c.MaxW)
	base := t.BaseWidget.Measure(c)
	w, h := base.W, base.H
	if es.W > w {
		w = es.W
	}
	if es.H > h {
		h = es.H
	}
	return t.BaseWidget.ClampToHints(render.Size{W: w, H: h}, c)
}

// Layout stores bounds, lays out the rows through the vertical layout, then
// centres the shown empty state in them.
func (t *Timeline) Layout(r render.Rect) {
	t.BaseWidget.Layout(r)
	t.layoutDataError()
	t.layoutEmptyState()
}
