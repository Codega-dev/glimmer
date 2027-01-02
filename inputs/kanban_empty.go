package inputs

import (
	"image"
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// This file owns the Kanban's empty state: the EmptyState it shows in place
// of an empty body, with the meaning the Tree's has (see inputs/tree_empty.go
// and inputs/empty_slot.go). Nothing shows while EmptyTitle is empty: with
// it empty the lanes behave as they do today — every empty lane keeps its
// own "No cards" label. When set, one EmptyState fills the board's body
// while no lane holds a card, loading is finished and no filter is active;
// while it shows, the lanes keep their headers (so a lane stays a drop
// target) but their per-lane "No cards" labels are hidden.

// SubscribeEmptyAction registers fn to run each time the action button of
// the Kanban's empty state is clicked (shown only while EmptyAction is set).
// Returns a handle that unsubscribes fn when called.
func (kb *Kanban) SubscribeEmptyAction(fn func()) func() {
	return kb.empty.subscribe(fn)
}

// emptyStateShown reports whether the owned EmptyState fills the body now:
// EmptyTitle is set, no lane holds a card, loading is finished (static cards
// are complete; a bound source's fetch has answered) and no filter rule is
// active (a filter that matches nothing is not empty data, so that body
// stays blank). Children, Layout and Draw all read this one predicate.
func (kb *Kanban) emptyStateShown() bool {
	if kb.EmptyTitle == "" || !kb.fetchDone {
		return false
	}
	if len(kb.RuleColumns()) > 0 {
		return false
	}
	for _, col := range kb.columns {
		if len(kb.visibleColumnCards(col.Key)) > 0 {
			return false
		}
	}
	return true
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the board (listed by AllChildren from then on), configured
// from the Empty* fields. Its action re-publishes as the board's EmptyAction.
func (kb *Kanban) emptyStateFor() *EmptyState {
	return kb.empty.widget(kb, kb.EmptyIcon, kb.EmptyTitle, kb.EmptyHint, kb.EmptyAction)
}

// emptyBodyRect is the rect the EmptyState centres in: the lanes row's
// bounds (the board's body, below the band), falling back to the board's own
// bounds before the first layout.
func (kb *Kanban) emptyBodyRect() render.Rect {
	if kb.lanesRow != nil {
		if b := kb.lanesRow.Bounds(); b.W > 0 && b.H > 0 {
			return b
		}
	}
	return kb.Bounds()
}

// emptyStateRect places the EmptyState centred in the body: at its measure
// against the body width (capped to it), with any free height split equally
// above and below.
func (kb *Kanban) emptyStateRect() render.Rect {
	kb.emptyStateFor()
	return kb.empty.rect(kb.emptyBodyRect())
}

// layoutEmptyState lays the EmptyState out in its slot while it is shown.
func (kb *Kanban) layoutEmptyState() {
	if !kb.emptyStateShown() {
		return
	}
	kb.emptyStateFor().Layout(kb.emptyStateRect())
}

// drawEmptyState paints the EmptyState over the lanes while it is shown,
// clipped to the body. It lays the EmptyState out first, as Draw re-measures
// rows first: a host may repaint without re-laying the board out after the
// data settled.
func (kb *Kanban) drawEmptyState(s canvas.Surface) {
	if !kb.emptyStateShown() {
		return
	}
	kb.layoutEmptyState()
	body := kb.emptyBodyRect()
	if body.W <= 0 || body.H <= 0 {
		return
	}
	clip := image.Rect(body.X, body.Y, body.X+body.W, body.Y+body.H)
	kb.emptyStateFor().Draw(s.SubSurface(clip))
}

// Children returns the band and the lanes row, plus the owned EmptyState
// only while it fills the body (emptyStateShown, the predicate Layout and
// Draw read), so its action button is clickable and focusable then and
// unreachable otherwise.
func (kb *Kanban) Children() []core.Widget {
	base := kb.BaseWidget.Children()
	if kb.failedData() {
		return []core.Widget{kb.dataErrorFor()}
	}
	if !kb.emptyStateShown() {
		return base
	}
	out := make([]core.Widget, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, kb.emptyStateFor())
	return out
}

// AllChildren returns every widget the board owns, whether or not it is on
// screen now: Children lists only what the dispatcher should route to, and
// a subtree walk that stopped there would never unmount the rest. The owned
// EmptyState is listed from when it is first built, shown or not.
// Satisfies [core.AllChildrenOwner].
func (kb *Kanban) AllChildren() []core.Widget {
	out := kb.Children()
	if kb.dataErr != nil && !kb.failedData() {
		out = append(out, core.Widget(kb.dataErr))
	}
	if kb.empty.state != nil && !kb.emptyStateShown() {
		out = append(out, kb.empty.state)
	}
	return out
}

// Layout arranges the band and the lanes row, syncs the per-lane "No cards"
// labels with the board's empty state, and lays the EmptyState out in its
// slot while it shows.
func (kb *Kanban) Layout(r render.Rect) {
	// Drag gating reads effective access live in the drag path
	// (StartDrag, OnDragOver, OnDrop, requestMove), so Layout never
	// rewrites the exported Movable field.
	kb.syncBoardEmptyLanes()
	kb.BaseWidget.Layout(r)
	kb.layoutDataError()
	kb.layoutEmptyState()
}

// Draw paints the band and the lanes, then the EmptyState over them while
// it is shown.
func (kb *Kanban) Draw(s canvas.Surface) {
	if kb.failedData() {
		kb.layoutDataError()
		if kb.dataErr != nil {
			kb.dataErr.Draw(s)
		}
		return
	}
	kb.BaseWidget.Draw(s)
	kb.drawEmptyState(s)
}

// failedData reports whether the bound source's last fetch failed.
func (kb *Kanban) failedData() bool {
	return kb.source != nil && len(kb.cards) == 0 && fetchFailed(&kb.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (kb *Kanban) dataErrorFor() *DataError {
	if kb.dataErr == nil {
		kb.dataErr = NewDataError(kb.ID() + "-data-error")
		kb.dataErr.SetParent(kb)
		kb.dataErr.SubscribeRetry(func() { kb.refetchFromSource() })
	}
	_, err := kb.fetch.Get()
	kb.dataErr.SetError(err)
	return kb.dataErr
}

// layoutDataError lays the failed-fetch widget out in the body.
func (kb *Kanban) layoutDataError() {
	if !kb.failedData() {
		return
	}
	d := kb.dataErrorFor()
	b := kb.emptyBodyRect()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// laneLoading reports whether a lane holding n cards is a loading lane:
// the board awaits its first answer and the lane holds no card.
func (kb *Kanban) laneLoading(n int) bool {
	return kb.awaitingFirst && n == 0
}

// syncLaneEmpty mounts the lane's "No cards" label while its column holds n
// cards, unless the board's empty state fills the body now — then the label
// stays hidden and the board's state speaks for every lane. A loading lane
// mounts no label either.
func (kb *Kanban) syncLaneEmpty(lane *kanbanLane, n int, loading bool) {
	if kb.emptyStateShown() {
		lane.hideEmpty()
		return
	}
	lane.syncEmpty(n, loading)
}

// syncBoardEmptyLanes brings every lane's "No cards" label in line with the
// board's empty state: hidden on every lane while it shows, mounted or
// removed per lane otherwise. It also syncs the loading placeholders and
// the count chip visibility, so a Layout pass after SetSource converges
// without a reconcile. Reconcile owns the counts while it runs; Layout
// calls this so a direct EmptyTitle write (no reconcile) still converges
// on the next pass.
func (kb *Kanban) syncBoardEmptyLanes() {
	for _, col := range kb.columns {
		lane := kb.laneByKey[col.Key]
		if lane == nil {
			continue
		}
		n := len(kb.visibleColumnCards(col.Key))
		loading := kb.laneLoading(n)
		lane.syncLoading(loading)
		if loading {
			setVisibleIfChanged(lane.count, false)
			loadingKids := make([]core.Widget, len(lane.loading))
			for i, s := range lane.loading {
				loadingKids[i] = s
			}
			if !slices.Equal(lane.body.Children(), loadingKids) {
				lane.body.SetChildren(loadingKids)
			}
		} else if !lane.count.Base().IsVisible() {
			setVisibleIfChanged(lane.count, true)
		}
		kb.syncLaneEmpty(lane, n, loading)
	}
}

// kanbanEmptyCatalog returns the board's four empty-state FieldSpecs and the
// EmptyAction signal entry through the shared emptySlotCatalog, so every
// empty-state owner meets the same names, labels, defaults and order. The
// signal fires when the action button of the board's empty state is clicked
// (the state shows only while EmptyTitle is set and no lane holds a card;
// the button only while EmptyAction is set). Nullary, backed by
// SubscribeEmptyAction: a wire typically opens the create flow.
func kanbanEmptyCatalog() ([]catalog.FieldSpec, catalog.SignalEntry) {
	return emptySlotCatalog(treeEmptyIconDefault,
		func(w core.Widget) any { return w.(*Kanban).EmptyIcon },
		func(w core.Widget, v any) { kb := w.(*Kanban); kb.EmptyIcon = v.(string); kb.Repaint() },
		func(w core.Widget) any { return w.(*Kanban).EmptyTitle },
		func(w core.Widget, v any) { kb := w.(*Kanban); kb.EmptyTitle = v.(string); kb.Repaint() },
		func(w core.Widget) any { return w.(*Kanban).EmptyHint },
		func(w core.Widget, v any) { kb := w.(*Kanban); kb.EmptyHint = v.(string); kb.Repaint() },
		func(w core.Widget) any { return w.(*Kanban).EmptyAction },
		func(w core.Widget, v any) { kb := w.(*Kanban); kb.EmptyAction = v.(string); kb.Repaint() },
	)
}
