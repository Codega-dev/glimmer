package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// StackedWidget shows exactly one of its pages at a time, like Qt's
// QStackedWidget. Only the active page is laid out, drawn, and hit-tested;
// the others retain their parent link but are otherwise inert. Use Select
// to swap pages programmatically — typically driven by a TabView strip or
// a sidebar list.
//
// **invariant:** Active is in [0, len(pages)-1] when pages is non-empty;
// only pages[Active] is drawn and hit-tested each frame; every inactive
// page carries empty bounds so raw-bounds walks never resolve it.
type StackedWidget struct {
	*core.BaseWidget
	pages       []core.Widget
	Active      int
	pageChanged core.Publisher[int]
}

// SubscribePageChanged registers fn to be called whenever the active page index changes.
// Returns a handle that unsubscribes fn when called.
func (sw *StackedWidget) SubscribePageChanged(fn func(int)) func() {
	return sw.pageChanged.Subscribe(fn)
}

func NewStackedWidget(id string) *StackedWidget {
	sw := &StackedWidget{BaseWidget: core.NewBaseWidget(id)}
	sw.SetStretch(1, 1)
	return sw
}

// AddPage appends w to the stack. The first page added becomes theme.Active. A
// nil page is allowed (useful as a placeholder) and is skipped during draw.
func (sw *StackedWidget) AddPage(w core.Widget) {
	if w != nil {
		w.SetParent(sw)
	}
	sw.pages = append(sw.pages, w)
	sw.Repaint()
}

// AddChild forwards to AddPage so drag-drop tooling that calls the generic
// core.Widget.AddChild ends up registering a new page rather than dumping the
// widget into core.BaseWidget.Children() where the stack would never see it.
func (sw *StackedWidget) AddChild(w core.Widget) { sw.AddPage(w) }

// InsertPage inserts w as the page at idx, shifting the pages after it along.
// idx is clamped to [0, Count()]. The active page follows its content rather
// than its index, so inserting ahead of the shown page does not switch pages.
func (sw *StackedWidget) InsertPage(idx int, w core.Widget) {
	if idx < 0 {
		idx = 0
	}
	if idx > len(sw.pages) {
		idx = len(sw.pages)
	}
	sw.pages = append(sw.pages, nil)
	copy(sw.pages[idx+1:], sw.pages[idx:])
	sw.pages[idx] = w
	if w != nil {
		w.SetParent(sw)
	}
	if idx <= sw.Active && len(sw.pages) > 1 {
		sw.Active++
	}
	sw.Repaint()
}

// InsertChild places w at page index, the indexed counterpart of AddChild.
// Overriding it matters: BaseWidget's promoted InsertChild would put the child
// in a list that is not the page list, so it would never be shown or found.
func (sw *StackedWidget) InsertChild(w core.Widget, index int) { sw.InsertPage(index, w) }

// HonorsChildIndex reports true: pages are an ordered list addressed by index.
// Satisfies [core.ChildHost].
func (sw *StackedWidget) HonorsChildIndex() bool { return true }

// RemoveChild detaches w if it appears in the page list.
func (sw *StackedWidget) RemoveChild(w core.Widget) {
	for i, p := range sw.pages {
		if p == w {
			sw.RemovePage(i)
			return
		}
	}
}

// RemovePage drops the page at idx terminally. theme.Active is clamped to the
// new range.
func (sw *StackedWidget) RemovePage(idx int) {
	if idx < 0 || idx >= len(sw.pages) {
		return
	}
	if p := sw.pages[idx]; p != nil {
		core.FireUnmount(p)
		p.SetParent(nil)
	}
	sw.DetachPage(idx)
}

// DetachPage removes the page at idx from the slice without unmounting it,
// clamping theme.Active the way RemovePage does. The caller re-inserts the
// same live page elsewhere (a tab move, a dock panel move).
func (sw *StackedWidget) DetachPage(idx int) core.Widget {
	if idx < 0 || idx >= len(sw.pages) {
		return nil
	}
	page := sw.pages[idx]
	sw.pages = append(sw.pages[:idx], sw.pages[idx+1:]...)
	if sw.Active >= len(sw.pages) {
		sw.Active = len(sw.pages) - 1
	}
	if sw.Active < 0 {
		sw.Active = 0
	}
	sw.Repaint()
	return page
}

// Count returns the number of pages currently registered.
func (sw *StackedWidget) Count() int { return len(sw.pages) }

// Pages returns a copy of the page slice — useful for callers that want to
// iterate without holding a reference to internal state.
func (sw *StackedWidget) Pages() []core.Widget {
	out := make([]core.Widget, len(sw.pages))
	copy(out, sw.pages)
	return out
}

// PageAt returns the page at idx, or nil if out of range.
func (sw *StackedWidget) PageAt(idx int) core.Widget {
	if idx < 0 || idx >= len(sw.pages) {
		return nil
	}
	return sw.pages[idx]
}

// Select activates the page at idx. No-op if out of range or already active.
// Fires OnChange with the new index when it transitions, then re-runs
// core.Layout on the new active page so it inherits the stack's current bounds
// without waiting for the next top-level layout pass.
func (sw *StackedWidget) Select(idx int) {
	if idx < 0 || idx >= len(sw.pages) || idx == sw.Active {
		return
	}
	outgoing := sw.pages[sw.Active]
	sw.Active = idx
	if outgoing != nil && outgoing != sw.pages[idx] {
		// The page just hidden must not keep its bounds until the next
		// parent layout pass — drop them now so no frame in between
		// resolves the hidden page by raw bounds.
		outgoing.Base().SetBounds(render.Rect{})
	}
	if p := sw.pages[idx]; p != nil && !sw.Bounds().IsEmpty() {
		p.Layout(sw.Bounds())
	}
	core.FireDisappear(outgoing)
	core.FireAppear(sw.pages[idx])
	sw.pageChanged.Publish(idx)
	sw.Repaint()
}

// ActivePage returns the page currently shown, or nil if the stack is empty.
func (sw *StackedWidget) ActivePage() core.Widget {
	if sw.Active < 0 || sw.Active >= len(sw.pages) {
		return nil
	}
	return sw.pages[sw.Active]
}

// Children exposes only the active page so the dispatcher routes events to
// the visible page. Inactive pages stay parented for layout integrity but
// are deliberately invisible to hit-testing.
func (sw *StackedWidget) Children() []core.Widget {
	if p := sw.ActivePage(); p != nil {
		return []core.Widget{p}
	}
	return nil
}

// AllChildren returns every page, active or not. Used by core.FindByID so a
// named slot inside an inactive tab is still resolvable at boot time.
// Distinct from Children(), which intentionally hides inactive pages
// from the dispatcher.
func (sw *StackedWidget) AllChildren() []core.Widget {
	out := make([]core.Widget, 0, len(sw.pages))
	for _, p := range sw.pages {
		if p != nil {
			out = append(out, p)
		}
	}
	return out
}

// Measure returns the maximum natural size across all pages so the parent
// reserves enough room for any of them. That keeps the stack from
// reflowing siblings each time the user switches pages.
func (sw *StackedWidget) Measure(c render.Constraints) render.Size {
	var natural render.Size
	for _, p := range sw.pages {
		if p == nil {
			continue
		}
		sz := p.Measure(c)
		if sz.W > natural.W {
			natural.W = sz.W
		}
		if sz.H > natural.H {
			natural.H = sz.H
		}
	}
	return sw.ClampToHints(natural, c)
}

// core.Layout sizes the active page to the full bounds and zeroes every
// inactive page's bounds, so a raw-bounds walk never resolves a hidden
// page (selecting page 1 then page 0 used to leave page 1 sized as the
// whole stack). We deliberately skip laying out inactive pages — Select
// re-runs core.Layout on the new active page when it transitions in.
func (sw *StackedWidget) Layout(r render.Rect) {
	// No blanket repaint: SetBounds dirties on geometry change, page
	// switches repaint via Select, and children dirty themselves. An
	// unconditional repaint here re-rasterised every stacked page host
	// at the frame rate.
	sw.SetBounds(r)
	for i, p := range sw.pages {
		if p == nil {
			continue
		}
		if i == sw.Active {
			p.Layout(r)
		} else {
			p.Base().SetBounds(render.Rect{})
		}
	}
}

func (sw *StackedWidget) Draw(s canvas.Surface) {
	if p := sw.ActivePage(); p != nil {
		p.Draw(s)
	}
}
