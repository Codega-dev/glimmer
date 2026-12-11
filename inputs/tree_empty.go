package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
)

// treeEmptyIconDefault is the EmptyIcon NewTree sets: the same inbox glyph
// a standalone EmptyState shows.
const treeEmptyIconDefault = material.Inbox

// SubscribeEmptyAction registers fn to run each time the action button of
// the Tree's empty state is clicked (shown only while EmptyAction is set).
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeEmptyAction(fn func()) func() {
	return tt.empty.subscribe(fn)
}

// emptyStateShown reports whether the owned EmptyState fills the body now:
// EmptyTitle is set, the Tree lists zero rows, loading is finished (a static
// root has no children; a bound source's root level is complete and empty),
// no column rule is active (a filter that matches nothing is not empty data,
// so that body stays blank) and no insert draft is open. Children, Measure,
// Layout and Draw all read this one predicate.
func (tt *Tree) emptyStateShown() bool {
	if tt.EmptyTitle == "" || len(tt.visible) > 0 || tt.drafting {
		return false
	}
	if len(tt.RuleColumns()) > 0 {
		return false
	}
	return tt.rootLoadedEmpty()
}

// rootLoadedEmpty reports whether the Tree has finished loading and holds no
// top-level rows.
func (tt *Tree) rootLoadedEmpty() bool {
	if tt.source == nil {
		return tt.root == nil || len(tt.root.Children) == 0
	}
	kids, ok := tt.srcKids[""]
	if !ok || !tt.levelComplete(kids) {
		return false
	}
	return tt.rowCountFor(kids) == 0
}

// emptyStateFor returns the owned EmptyState, built on first use and
// parented to the Tree (listed by AllChildren from then on), configured from
// the Empty* fields. Its action re-publishes as the Tree's EmptyAction.
func (tt *Tree) emptyStateFor() *EmptyState {
	return tt.empty.widget(tt, tt.EmptyIcon, tt.EmptyTitle, tt.EmptyHint, tt.EmptyAction)
}

// emptyStateSize is the EmptyState's measure against maxW (0 = unbounded):
// what Measure grows a content-sized Tree's body and width to.
func (tt *Tree) emptyStateSize(maxW int) render.Size {
	return tt.emptyStateFor().Measure(render.Constraints{MaxW: maxW})
}

// emptyStateRect places the EmptyState centred in bodyViewport: at its
// measure against the body width (capped to it), with any free height split
// equally above and below.
func (tt *Tree) emptyStateRect() render.Rect {
	tt.emptyStateFor()
	return tt.empty.rect(tt.bodyViewport())
}

// layoutEmptyState lays the EmptyState out in its slot while it is shown.
func (tt *Tree) layoutEmptyState() {
	if !tt.emptyStateShown() {
		return
	}
	tt.emptyStateFor().Layout(tt.emptyStateRect())
}

// drawEmptyState paints the EmptyState into the body-clipped surface while
// it is shown, over the body background and under the body chrome. It lays
// the EmptyState out first, as Draw re-measures rows first: a host may
// repaint without re-laying the Tree out after the data settled.
func (tt *Tree) drawEmptyState(body canvas.Surface) {
	if !tt.emptyStateShown() {
		return
	}
	tt.layoutEmptyState()
	tt.emptyStateFor().Draw(body)
}
