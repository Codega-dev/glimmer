package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fakeRowSource is a synchronous in-memory PagedSource[data.Row] for
// exercising Container's source mode without importing inputs (which
// would cycle: inputs → containers).
type fakeRowSource struct {
	rows    []data.Row
	changes core.Publisher[data.Change[data.Row]]
	pageErr error
	pages   int
}

func (s *fakeRowSource) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }

func (s *fakeRowSource) Page(parent data.Key, offset, limit int, done func(data.Page[data.Row], error)) {
	s.pages++
	if s.pageErr != nil {
		done(data.Page[data.Row]{}, s.pageErr)
		return
	}
	total := len(s.rows)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[data.Row]{Items: append([]data.Row{}, s.rows[offset:end]...), Total: total}, nil)
}

func makeRows(n int) []data.Row {
	rows := make([]data.Row, n)
	for i := range rows {
		rows[i] = data.Row{
			Key:    data.Key(fmt.Sprintf("k%03d", i)),
			Label:  fmt.Sprintf("row %d", i),
			Record: map[string]any{"title": fmt.Sprintf("title %d", i)},
		}
	}
	return rows
}

// trackingTemplate stamps a plain BaseWidget per row and records the last
// Row applied to each instance.
func trackingTemplate(stamped map[core.Widget]data.Row) ItemTemplate {
	return func() (core.Widget, func(data.Row)) {
		w := core.NewBaseWidget("")
		return w, func(r data.Row) { stamped[w] = r }
	}
}

func TestContainerSetSourceLoadsAllPagesInOrder(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(150)}
	stamped := map[core.Widget]data.Row{}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(stamped))

	kids := c.Children()
	if len(kids) != 150 {
		t.Fatalf("children = %d, want 150", len(kids))
	}
	if src.pages != 3 {
		t.Fatalf("page fetches = %d, want 3 (64+64+22)", src.pages)
	}
	for i, ch := range kids {
		r, ok := stamped[ch]
		if !ok {
			t.Fatalf("child %d was never bound", i)
		}
		if want := src.rows[i].Key; r.Key != want {
			t.Fatalf("child %d bound to %q, want %q", i, r.Key, want)
		}
	}
	if got := stamped[kids[7]].Record["title"]; got != "title 7" {
		t.Fatalf("Record not passed through: got %v", got)
	}
}

func TestContainerSourceCapsAtMaxRows(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(maxSourceRows + 100)}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))
	if got := len(c.Children()); got != maxSourceRows {
		t.Fatalf("children = %d, want cap %d", got, maxSourceRows)
	}
}

func TestContainerSourceInsertDelta(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	stamped := map[core.Widget]data.Row{}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(stamped))

	row := data.Row{Key: "new", Label: "inserted"}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 1, Key: row.Key, Item: &row})

	kids := c.Children()
	if len(kids) != 4 {
		t.Fatalf("children = %d, want 4", len(kids))
	}
	if stamped[kids[1]].Key != "new" {
		t.Fatalf("child 1 = %q, want the inserted row", stamped[kids[1]].Key)
	}
	if stamped[kids[2]].Key != "k001" {
		t.Fatalf("child 2 = %q, want shifted k001", stamped[kids[2]].Key)
	}
}

func TestContainerSourceUpdateDeltaPreservesIdentity(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	stamped := map[core.Widget]data.Row{}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(stamped))

	before := c.Children()[1]
	row := data.Row{Key: "k001", Label: "updated"}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: row.Key, Item: &row})

	after := c.Children()[1]
	if before != after {
		t.Fatal("update replaced the widget instance; must rebind in place")
	}
	if stamped[after].Label != "updated" {
		t.Fatalf("label = %q, want %q", stamped[after].Label, "updated")
	}
}

func TestContainerSourceRemoveDeltaUnmounts(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	unmounted := 0
	tmpl := func() (core.Widget, func(data.Row)) {
		w := core.NewBaseWidget("")
		w.OnUnmount = func() { unmounted++ }
		return w, nil
	}
	c := NewContainer("grid")
	c.SetSource(src, tmpl)

	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeRemove, Key: "k001"})

	if got := len(c.Children()); got != 2 {
		t.Fatalf("children = %d, want 2", got)
	}
	if unmounted != 1 {
		t.Fatalf("unmounted = %d, want 1", unmounted)
	}
}

func TestContainerSourceReloadRebuilds(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	stamped := map[core.Widget]data.Row{}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(stamped))

	src.rows = makeRows(5)
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})

	if got := len(c.Children()); got != 5 {
		t.Fatalf("children after reload = %d, want 5", got)
	}
}

// A reload whose answer drops and reorders rows must reconcile on the
// answer: dropped rows leave and the new order wins, while a pending
// refetch keeps the held rows painted.
func TestContainerSourceReloadDropsAndReordersOnAnswer(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)} // k000, k001, k002
	stamped := map[core.Widget]data.Row{}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(stamped))
	if got := len(c.Children()); got != 3 {
		t.Fatalf("initial children = %d, want 3", got)
	}
	// Reorder and drop: answer is k002 then k000; k001 is gone.
	src.rows = []data.Row{src.rows[2], src.rows[0]}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
	kids := c.Children()
	if len(kids) != 2 {
		t.Fatalf("children after reload = %d, want 2 (dropped row reconciled)", len(kids))
	}
	if got := stamped[kids[0]].Key; got != "k002" {
		t.Errorf("first child after reload = %s, want k002 (source order)", got)
	}
	if got := stamped[kids[1]].Key; got != "k000" {
		t.Errorf("second child after reload = %s, want k000", got)
	}
}

func TestContainerSetSourceNilReturnsToManualMode(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))
	c.SetSource(nil, nil)

	if got := len(c.Children()); got != 0 {
		t.Fatalf("children = %d, want 0 after unbind", got)
	}
	// Deltas from the old source must be ignored now.
	row := data.Row{Key: "zombie"}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 0, Key: row.Key, Item: &row})
	if got := len(c.Children()); got != 0 {
		t.Fatalf("stale source delta mutated an unbound container (children = %d)", got)
	}
	manual := core.NewBaseWidget("manual")
	c.AddChild(manual)
	if got := len(c.Children()); got != 1 {
		t.Fatalf("manual child not accepted after unbind (children = %d)", got)
	}
}

func TestContainerSetSourceReplacesAuthoredChildren(t *testing.T) {
	c := NewContainer("grid")
	authored := core.NewBaseWidget("mock-card")
	unmounted := false
	authored.OnUnmount = func() { unmounted = true }
	c.AddChild(authored)

	src := &fakeRowSource{rows: makeRows(2)}
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))

	if got := len(c.Children()); got != 2 {
		t.Fatalf("children = %d, want 2 bound rows only", got)
	}
	if !unmounted {
		t.Fatal("authored child was not unmounted on bind")
	}
}

// pollingSource wraps fakeRowSource with a data.Poller so the test can
// assert Container.Update pumps it each frame.
type pollingSource struct {
	fakeRowSource
	polls int
}

func (s *pollingSource) Poll() { s.polls++ }

func TestContainerUpdatePumpsPoller(t *testing.T) {
	src := &pollingSource{fakeRowSource: fakeRowSource{rows: makeRows(1)}}
	c := NewContainer("grid")
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))

	ranOnUpdate := false
	c.OnUpdate = func() { ranOnUpdate = true }
	c.Update()
	c.Update()

	if src.polls != 2 {
		t.Fatalf("polls = %d, want 2", src.polls)
	}
	if !ranOnUpdate {
		t.Fatal("OnUpdate hook must still run in source mode")
	}
}

// Create is the container's insert seam, the twin of Tree.Create. With no
// subscriber wired it must do nothing rather than panic: a container whose
// composer is drawn but not yet bound is a normal authoring state.
func TestContainerCreateRoutesToOnCreate(t *testing.T) {
	c := NewContainer("cards")
	c.Create() // unwired — must not panic

	inserted := 0
	c.SubscribeCreate(func() { inserted++ })
	c.Create()
	if inserted != 1 {
		t.Fatalf("Create routed to OnCreate %d times, want 1", inserted)
	}
}

// The trailing slot is where a bound container's composer lives — the one child
// a rebuild must not sweep. A reload wipes and re-stamps every row, so if the
// slot did not survive it, posting a comment would delete the box you typed it
// in. It also has to stay LAST, not merely present.
func TestContainerTrailingSurvivesReloadAndStaysLast(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	c := NewContainer("cards")
	composer := core.NewBaseWidget("composer")
	c.SetTrailing(composer)
	c.SetSource(src, trackingTemplate(map[core.Widget]data.Row{}))

	last := func(where string) core.Widget {
		kids := c.Children()
		if len(kids) != 4 {
			t.Fatalf("%s: children = %d, want 4 (3 rows + composer)", where, len(kids))
		}
		return kids[len(kids)-1]
	}
	if got := last("after bind"); got != composer {
		t.Errorf("after bind the last child is %s, want the composer", got.ID())
	}

	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
	if got := last("after reload"); got != composer {
		t.Errorf("after reload the last child is %s, want the composer", got.ID())
	}

	// A row arriving after the reload must land BEFORE the composer, not after.
	row := data.Row{Key: "k099", Label: "new", Record: map[string]any{"title": "new"}}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 0, Key: row.Key, Item: &row})
	kids := c.Children()
	if kids[len(kids)-1] != composer {
		t.Errorf("after an insert the last child is %s, want the composer", kids[len(kids)-1].ID())
	}
}

// laidRow counts how often it is laid out.
type laidRow struct {
	*core.BaseWidget
	times *int
}

func (r *laidRow) Measure(render.Constraints) render.Size { return render.Size{W: 10, H: 10} }

func (r *laidRow) Layout(b render.Rect) {
	*r.times++
	r.BaseWidget.Layout(b)
}

// Changes that come together cost one layout, in the pass that follows them, and
// that pass leaves every row in its place and the scroll offset within the content.
func TestContainerSourceChangesShareOneLayout(t *testing.T) {
	const n = 40
	times := 0
	src := &fakeRowSource{rows: makeRows(n)}
	c := NewContainer("feed")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.OverflowY = OverflowAuto
	c.SetSource(src, func() (core.Widget, func(data.Row)) {
		return &laidRow{core.NewBaseWidget("row"), &times}, nil
	})
	if times != 0 {
		t.Errorf("binding laid rows out %d times, want 0 before the pass", times)
	}
	pass := func() {
		c.Measure(render.Constraints{MaxW: 100, MaxH: 100})
		c.Layout(render.Rect{W: 100, H: 100})
	}
	pass()
	c.ScrollTo(0, n*10)

	times = 0
	for i := range src.rows {
		src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: src.rows[i].Key, Item: &src.rows[i]})
	}
	if times != 0 {
		t.Errorf("%d updates laid rows out %d times, want 0 before the pass", n, times)
	}
	pass()
	if times != n {
		t.Errorf("the pass laid rows out %d times, want each of %d once", times, n)
	}

	for _, r := range src.rows[5:] {
		src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeRemove, Key: r.Key})
	}
	added := data.Row{Key: "new"}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 2, Key: added.Key, Item: &added})
	pass()
	kids := c.Children()
	if len(kids) != 6 {
		t.Fatalf("children = %d, want 6", len(kids))
	}
	for i, k := range kids {
		if got := k.Base().Bounds(); got.Y != i*10 || got.H != 10 {
			t.Errorf("row %d is at %+v, want Y %d H 10", i, got, i*10)
		}
	}
	if _, y := c.ScrollOffset(); y != 0 {
		t.Errorf("scroll offset = %d with content that fits, want 0", y)
	}
}
