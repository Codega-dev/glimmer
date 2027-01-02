package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ItemTemplate builds one child widget for a row of a bound Container.
// It returns the widget plus an updater that (re)binds the widget's
// contents from a Row; the binding calls the updater once right after
// construction and again on every ChangeUpdate for the row's key. A nil
// updater is allowed for templates with no data-dependent content.
type ItemTemplate func() (core.Widget, func(data.Row))

// containerSourcePageLimit is the per-fetch window for a bound container. Pages
// are requested sequentially, so this only shapes request granularity.
const containerSourcePageLimit = 64

// maxSourceRows caps how many rows a bound container materialises. A
// container stamps a full widget subtree per row (heavier than a Tree
// row) and does not virtualise, so an unbounded query must not translate
// into an unbounded child list. Sources larger than the cap load the
// first maxSourceRows rows.
const maxSourceRows = 500

// boundRow pairs a stamped template instance with its row updater.
type boundRow struct {
	w      core.Widget
	update func(data.Row)
}

// rowBinding is a Container's source-mode state: the subscription, the
// loaded row order, and the per-key template instances. Created by
// SetSource, dropped by SetSource(nil, nil).
//
// **invariant:** order, items, and the container's child list agree —
// child i is items[order[i]].w for every loaded row i.
// **invariant:** a page or a change only sets unplaced and never lays anything out,
// so however many changes come together, the rows are placed once (see placeRows).
type rowBinding struct {
	c         *Container
	src       data.PagedSource[data.Row]
	tmpl      ItemTemplate
	unsub     func()
	order     []data.Key
	items     map[data.Key]*boundRow
	total     int // Page.Total; -1 = unknown / cursor-streaming
	loading   bool
	exhausted bool
	failed    bool
	fetch     data.FetchState
	unplaced  bool // the rows changed since the container was last laid out
	rebinding bool // a ChangeReload refetch is in flight; reconcile on its first answer
}

// changed notes that the rows need placing and marks the frame.
func (rb *rowBinding) changed() {
	rb.unplaced = true
	rb.c.Repaint()
}

// placeRows lays the container out within its bounds when its rows changed since it
// was last laid out. A host lays out before Update and draws after it, so rows that
// changed in between would be drawn without a place, or in their old one, if they
// waited for the window's next layout pass. Update places what changed until then,
// Draw what changed after it, and a scroll clamps to the content as it is now.
func (c *Container) placeRows() {
	if c.rows != nil && c.rows.unplaced {
		c.relayoutScrolled()
	}
}

// SetSource binds the container's children to a paged data source: one
// template instance per row, kept in sync with the source's Changes()
// deltas (insert / update / remove / reload). Rows load sequentially from
// offset 0 up to maxSourceRows; there is no scroll-driven windowing — a
// bound container is for card grids and feeds, not million-row tables
// (use Tree for those).
//
// Any children present at bind time are removed (with unmount) — in
// source mode the binding owns the child list. Pass (nil, nil) to drop
// the binding and return the container to manually-managed children.
// Calling SetSource twice is safe; the previous subscription and its
// stamped children are torn down first.
//
// Rows get their places once for all the changes of a frame, before it is drawn, so a
// source may publish one change for each of its rows. Until then a new row has empty
// Bounds, the others have their old ones, and a widget in a new row that builds its
// parts when it is laid out (a Tree its cells) has none. Code that needs any of these
// right after a change calls c.Layout(c.Bounds()) first. ScrollTo and ScrollBy already
// count the new rows.
//
// Sources that deliver Page results from background goroutines must
// implement data.Poller; the container pumps Poll each frame from Update.
func (c *Container) SetSource(src data.PagedSource[data.Row], tmpl ItemTemplate) {
	if c.rows != nil {
		c.rows.teardown()
		c.rows = nil
	} else {
		c.removeAllChildren()
	}
	if src == nil || tmpl == nil {
		return
	}
	rb := &rowBinding{
		c:     c,
		src:   src,
		tmpl:  tmpl,
		items: map[data.Key]*boundRow{},
		total: -1,
	}
	c.rows = rb
	c.reattachTrailing()
	rb.unsub = src.Changes().Subscribe(rb.onChange)
	rb.requestPage(0)
}

// SetTrailing pins w as the container's LAST child across source rebinds and
// row churn — the inline add-affordance slot of an input-chips field or an
// "add card" tile at the end of a bound feed. In source mode the binding owns
// the child list, so a trailing affordance added as a plain child would be
// swept on every rebind; this slot survives. Pass nil to clear. In manual mode
// it simply keeps w as the last child. The caller still owns w's show/hide
// rule (hide it when nothing can be added — no dead controls).
func (c *Container) SetTrailing(w core.Widget) {
	if c.trailing != nil && c.trailing != w {
		// A replaced trailing widget is discarded, so its removal is
		// terminal; moving the same widget to the end uses DetachChild.
		c.RemoveChild(c.trailing)
	}
	c.trailing = w
	c.reattachTrailing()
}

// reattachTrailing (re)appends the trailing widget as the last child.
func (c *Container) reattachTrailing() {
	if c.trailing == nil {
		return
	}
	for _, ch := range c.Base().Children() {
		if ch == c.trailing {
			// Moving the trailing widget to the end is a reorder, not a
			// discard: keep it mounted and its theme bindings live.
			c.DetachChild(c.trailing)
			break
		}
	}
	c.AddChild(c.trailing)
}

// Update pumps a Poller source each frame so background-goroutine Page /
// Changes results are marshalled onto the UI goroutine, places the rows that
// changed, then runs the BaseWidget per-frame hook (OnUpdate).
func (c *Container) Update() {
	if c.rows != nil {
		data.PollIfPoller(c.rows.src)
		if c.waitingData() {
			c.dataTick++
		}
	}
	c.placeRows()
	c.BaseWidget.Update()
}

// waitingData reports whether the bound source has not answered yet.
func (c *Container) waitingData() bool {
	return c.rows != nil && len(c.rows.order) == 0 && fetchWaiting(&c.rows.fetch)
}

// failedData reports whether the bound source's first page failed.
func (c *Container) failedData() bool {
	return c.rows != nil && len(c.rows.order) == 0 && fetchFailed(&c.rows.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (c *Container) dataErrorFor() *DataError {
	if c.dataErr == nil {
		c.dataErr = NewDataError(c.ID() + "-data-error")
		c.dataErr.SetParent(c)
		c.dataErr.SubscribeRetry(func() {
			if c.rows != nil {
				c.rows.failed = false
				c.rows.requestPage(0)
			}
		})
	}
	_, err := c.rows.fetch.Get()
	c.dataErr.SetError(err)
	return c.dataErr
}

// layoutDataError lays the failed-fetch widget out in the body.
func (c *Container) layoutDataError() {
	if !c.failedData() {
		return
	}
	d := c.dataErrorFor()
	b := c.Bounds()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// drawDataWaiting paints skeleton row bars while the first page is
// outstanding.
func (c *Container) drawDataWaiting(s canvas.Surface) {
	b := c.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	rowH := theme.Active().Tokens.Space(8)
	if rowH < 1 {
		rowH = 1
	}
	count := max(1, min(8, b.H/rowH))
	DrawDataSkeletonRows(s, render.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H}, rowH, min(280, max(1, b.W-8)), count, c.dataTick)
}

// drawDataError paints the failed-fetch line and retry button.
func (c *Container) drawDataError(s canvas.Surface) {
	c.layoutDataError()
	if c.dataErr != nil {
		c.dataErr.Draw(s)
	}
}

// removeAllChildren removes every directly-owned child with unmount
// semantics, except the pinned trailing widget: it survives row rebuilds and
// reattachTrailing places it last again. Layout-owned children
// (layoutChildrenOwner) are not in the child slice and are unaffected.
func (c *Container) removeAllChildren() {
	snapshot := append([]core.Widget{}, c.Base().Children()...)
	for _, ch := range snapshot {
		if c.trailing != nil && ch == c.trailing {
			continue
		}
		c.RemoveChild(ch)
	}
}

// teardown unsubscribes from the source and removes every stamped child.
func (rb *rowBinding) teardown() {
	if rb.unsub != nil {
		rb.unsub()
		rb.unsub = nil
	}
	rb.c.removeAllChildren()
	rb.order = nil
	rb.items = map[data.Key]*boundRow{}
}

// resetChildren wipes the stamped rows and restores the trailing slot —
// the ChangeReload path, applied when the refetch's first page answers,
// so the child list rebuilds from scratch against the new answer.
func (rb *rowBinding) resetChildren() {
	rb.c.removeAllChildren()
	rb.c.reattachTrailing()
}

// requestPage fetches the window starting at offset. Pages chain
// sequentially — the next request fires from handlePage — so out-of-order
// arrival can't leave holes in the child list. A failed fetch stops the
// chain until the source publishes ChangeReload (e.g. on reconnect).
func (rb *rowBinding) requestPage(offset int) {
	if rb.loading || rb.exhausted || rb.failed || offset >= maxSourceRows {
		return
	}
	limit := containerSourcePageLimit
	if offset+limit > maxSourceRows {
		limit = maxSourceRows - offset
	}
	rb.loading = true
	if offset == 0 {
		rb.fetch.Begin()
	}
	rb.src.Page("", offset, limit, func(p data.Page[data.Row], err error) {
		rb.handlePage(p, err, offset)
	})
}

// handlePage is requestPage's done callback. Runs on the UI goroutine
// (sources with background fetches marshal via Poll).
func (rb *rowBinding) handlePage(p data.Page[data.Row], err error, offset int) {
	rb.loading = false
	if rb.c.rows != rb {
		return // binding was replaced while the fetch was in flight
	}
	if err != nil {
		rb.failed = true
		rb.rebinding = false
		if offset == 0 {
			rb.fetch.Fail(err)
		}
		rb.c.Repaint()
		return
	}
	if offset == 0 {
		rb.fetch.Succeed()
		if rb.rebinding {
			// The refetch answered: reconcile the held rows against the
			// new answer, dropping rows the source no longer serves and
			// honouring its new order. Until this point the previous
			// fetch's rows stayed painted.
			rb.rebinding = false
			rb.resetChildren()
			rb.order = nil
			rb.items = map[data.Key]*boundRow{}
			rb.total = -1
		}
	}
	if p.Total >= 0 {
		rb.total = p.Total
	}
	for _, r := range p.Items {
		rb.place(len(rb.order), r)
	}
	done := len(rb.order) >= maxSourceRows ||
		(rb.total >= 0 && len(rb.order) >= rb.total) ||
		len(p.Items) < containerSourcePageLimit
	if done {
		rb.exhausted = true
	} else {
		rb.requestPage(len(rb.order))
	}
	rb.changed()
}

// applyAccess sets the stamped instance's root access from the row's
// Access, so every input inside follows through the cascade. A
// whole-row AccessHidden downgrades to read (a source does not serve
// a row the person may not see).
func applyAccess(w core.Widget, r data.Row) {
	if w == nil {
		return
	}
	a := r.Access
	if a == core.AccessHidden {
		a = core.AccessRead
	}
	if b := w.Base(); b != nil {
		b.SetAccess(a)
	}
}

// place stamps a template instance for r and splices it in as child idx.
// A row whose key is already materialised is updated in place instead
// (pointer identity of the instance survives, like Tree's applyRowTo).
func (rb *rowBinding) place(idx int, r data.Row) {
	if existing, ok := rb.items[r.Key]; ok {
		applyAccess(existing.w, r)
		if existing.update != nil {
			existing.update(r)
		}
		return
	}
	w, update := rb.tmpl()
	if w == nil {
		return
	}
	applyAccess(w, r)
	if update != nil {
		update(r)
	}
	if idx < 0 {
		idx = 0
	}
	if idx > len(rb.order) {
		idx = len(rb.order)
	}
	rb.items[r.Key] = &boundRow{w: w, update: update}
	rb.order = append(rb.order, "")
	copy(rb.order[idx+1:], rb.order[idx:])
	rb.order[idx] = r.Key
	rb.c.InsertChild(w, idx)
}

// onChange is the Changes() subscriber: routes row-level deltas into the
// child list. Deltas for non-root parents are ignored — a bound container
// consumes the flat root level only.
func (rb *rowBinding) onChange(ch data.Change[data.Row]) {
	if rb.c.rows != rb {
		return
	}
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Parent != "" || ch.Item == nil {
			return
		}
		rb.place(ch.Index, *ch.Item)
		rb.changed()
	case data.ChangeUpdate:
		item, ok := rb.items[ch.Key]
		if !ok || ch.Item == nil {
			return
		}
		applyAccess(item.w, *ch.Item)
		if item.update != nil {
			item.update(*ch.Item)
		}
		rb.changed()
	case data.ChangeRemove:
		item, ok := rb.items[ch.Key]
		if !ok {
			return
		}
		delete(rb.items, ch.Key)
		for i, k := range rb.order {
			if k == ch.Key {
				rb.order = append(rb.order[:i], rb.order[i+1:]...)
				break
			}
		}
		if rb.total > 0 {
			rb.total--
		}
		rb.c.RemoveChild(item.w)
		rb.changed()
	case data.ChangeReload:
		if ch.Parent != "" {
			return
		}
		// Keep the held rows painted until the refetch answers: the
		// StateReporter invariant requires rows from a previous fetch
		// to stay while a later fetch is in flight. A fetch that
		// never answers leaves the rows as they were, not blank. The
		// first answer reconciles them (handlePage, offset 0).
		rb.rebinding = true
		rb.loading = false
		rb.exhausted = false
		rb.failed = false
		rb.requestPage(0)
	}
}

// Create runs the container's authored insert — the counterpart to a bound
// Tree's Create(). It publishes to SubscribeCreate subscribers (installed by a
// data binding to read the composer's widgets, run the insert, then reload);
// a connector wires a Button's Clicked to it. No-op when nothing is subscribed,
// so a container with no insert authored is simply one whose composer does
// nothing rather than one that panics.
func (c *Container) Create() {
	c.createPub.Publish(struct{}{})
}

// SubscribeCreate registers fn to fire on every Create (the container's insert
// seam). Returns a handle that unsubscribes fn when called.
func (c *Container) SubscribeCreate(fn func()) func() {
	return c.createPub.Subscribe(func(struct{}) { fn() })
}

// Source returns the bound row source, or nil when the container is in
// manually-managed-children mode.
func (c *Container) Source() data.PagedSource[data.Row] {
	if c.rows == nil {
		return nil
	}
	return c.rows.src
}

// DataState reports the bound source's load state.
func (c *Container) DataState() (data.State, error) {
	if c.rows == nil {
		return data.StateWaiting, nil
	}
	return c.rows.fetch.Get()
}
