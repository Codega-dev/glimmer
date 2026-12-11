package charts

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// heldFrameSource is a FrameSource whose query answers only when the test
// releases it, so a chart can be held mid-load.
type heldFrameSource struct {
	changes core.Publisher[data.Change[data.Frame]]
	pending []func([]data.Frame, error)
}

func (s *heldFrameSource) Changes() *core.Publisher[data.Change[data.Frame]] {
	return &s.changes
}

func (s *heldFrameSource) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	s.pending = append(s.pending, done)
}

// release answers every held query with frames (nil = an empty result).
func (s *heldFrameSource) release(frames []data.Frame) {
	held := s.pending
	s.pending = nil
	for _, done := range held {
		done(frames, nil)
	}
}

// emptyChart binds c to an empty result: layers naming columns the preview
// frames do not carry, so nothing resolves — the "query returned nothing"
// shape, without depending on any particular frame contents.
func emptyChart(c *Chart) {
	c.Layers[0].X, c.Layers[0].Y = "nope-x", "nope-y"
	c.SetFrames(PreviewFrames()...)
	if len(c.resolved) != 0 {
		panic("emptyChart fixture resolved series")
	}
}

// chartEmptyState returns the chart's owned EmptyState (nil before it was
// first needed) and whether Children lists it now.
func chartEmptyState(c *Chart) (*inputs.EmptyState, bool) {
	e, _ := core.FindByID(c, c.ID()+"-empty").(*inputs.EmptyState)
	if e == nil {
		return nil, false
	}
	for _, ch := range c.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

// Off by default: nothing is owned or listed, and the chart draws as it
// always did — an unbound chart keeps its "Not connected to data" text,
// which the paintEmpty path still produces while no state is shown.
func TestChartEmptyStateOffByDefault(t *testing.T) {
	c := NewChart("c")
	if c.EmptyIcon == "" {
		t.Error("EmptyIcon defaults to empty, want the inbox glyph like Tree")
	}
	if c.EmptyTitle != "" || c.EmptyHint != "" || c.EmptyAction != "" {
		t.Errorf("EmptyTitle/Hint/Action = %q/%q/%q, want all empty (off by default)",
			c.EmptyTitle, c.EmptyHint, c.EmptyAction)
	}
	drawInto(t, c, 300, 200)
	if c.emptyStateShown() {
		t.Error("fresh unbound chart shows its empty state with EmptyTitle unset")
	}
	if e, listed := chartEmptyState(c); e != nil || listed {
		t.Errorf("fresh chart owns an empty state %v listed %v, want neither built nor listed", e != nil, listed)
	}

	// Bound to data with no title: still hidden, still unlisted.
	d := NewChart("d")
	d.SetFrames(PreviewFrames()...)
	drawInto(t, d, 300, 200)
	if d.emptyStateShown() {
		t.Error("chart with data shows its empty state with EmptyTitle unset")
	}
	if _, listed := chartEmptyState(d); listed {
		t.Error("chart with data lists an empty state with EmptyTitle unset")
	}
}

// An empty result with EmptyTitle set shows the owned state, centred in
// the chart; data arriving again hides it without unmounting it.
func TestChartEmptyStateShownOnEmptyResult(t *testing.T) {
	c := NewChart("c")
	c.EmptyTitle = "No data yet"
	c.EmptyHint = "Try a wider range"
	c.EmptyAction = "Retry"
	emptyChart(c)
	if !c.plotEmpty() {
		t.Fatal("fixture with no resolved samples is not plot-empty")
	}
	if !c.emptyStateShown() {
		t.Fatal("empty result with EmptyTitle does not show the empty state")
	}
	c.Layout(render.Rect{X: 40, Y: 30, W: 460, H: 300})
	e, listed := chartEmptyState(c)
	if e == nil || !listed {
		t.Fatalf("empty state %v, in Children %v, want built and listed", e != nil, listed)
	}
	body, eb := c.Bounds(), e.Bounds()
	if eb.X < body.X || eb.Y < body.Y || eb.Right() > body.Right() || eb.Bottom() > body.Bottom() {
		t.Fatalf("empty state %+v escapes the chart %+v", eb, body)
	}
	above, below := eb.Y-body.Y, body.Bottom()-eb.Bottom()
	if d := above - below; d < -1 || d > 1 {
		t.Errorf("space above the empty state %d, below %d, want equal (±1)", above, below)
	}
	if l, r := eb.X-body.X, body.Right()-eb.Right(); l-r < -1 || l-r > 1 {
		t.Errorf("space left of the empty state %d, right %d, want equal (±1)", l, r)
	}
	drawInto(t, c, 460, 300)

	// Data arriving hides it from Children, but the chart still owns it.
	c.Layers[0].X, c.Layers[0].Y = "time", "value"
	c.SetFrames(PreviewFrames()...)
	if len(c.resolved) == 0 {
		t.Fatal("rebinding to the preview frames resolved no series")
	}
	c.Layout(render.Rect{X: 40, Y: 30, W: 460, H: 300})
	if c.emptyStateShown() {
		t.Error("chart with data still shows its empty state")
	}
	if _, listed := chartEmptyState(c); listed {
		t.Error("chart with data still lists its empty state in Children")
	}
	owned := false
	for _, w := range c.AllChildren() {
		owned = owned || w == core.Widget(e)
	}
	if !owned {
		t.Error("AllChildren no longer lists the owned empty state")
	}
}

// Neither an unbound chart nor one still waiting on its source shows the
// state — even with EmptyTitle set. An unbound chart keeps its
// "Not connected to data" text.
func TestChartEmptyStateNotShownUnboundOrLoading(t *testing.T) {
	u := NewChart("u")
	u.EmptyTitle = "No data yet"
	drawInto(t, u, 460, 300)
	if u.emptyStateShown() {
		t.Error("unbound chart shows its empty state")
	}
	if _, listed := chartEmptyState(u); listed {
		t.Error("unbound chart lists an empty state")
	}

	src := &heldFrameSource{}
	l := NewChart("l")
	l.EmptyTitle = "No data yet"
	l.SetSource(src)
	if !l.loading {
		t.Fatal("SetSource did not mark the query in flight")
	}
	l.Layout(render.Rect{W: 460, H: 300})
	if l.emptyStateShown() {
		t.Error("empty state shown while the first query is still loading")
	}
	if _, listed := chartEmptyState(l); listed {
		t.Error("empty state listed while the first query is still loading")
	}
	src.release(nil)
	if l.loading {
		t.Error("release did not clear the in-flight query")
	}
	l.Layout(render.Rect{W: 460, H: 300})
	if !l.emptyStateShown() {
		t.Error("empty state not shown once the query landed empty")
	}
	if _, listed := chartEmptyState(l); !listed {
		t.Error("empty state not listed once the query landed empty")
	}
	drawInto(t, l, 460, 300)
}

// Clicking the action button publishes EmptyAction, routed through the
// chart's Children the way a user's click travels.
func TestChartEmptyStateActionPublishes(t *testing.T) {
	c := NewChart("c")
	c.EmptyTitle = "No data yet"
	c.EmptyAction = "Retry"
	emptyChart(c)
	drawInto(t, c, 460, 300)

	n := 0
	unsub := c.SubscribeEmptyAction(func() { n++ })
	defer unsub()
	btn, ok := core.FindByID(c, "c-empty-action").(*inputs.Button)
	if !ok {
		t.Fatalf("no action button under the shown empty state")
	}
	b := btn.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("action button not laid out: %+v", b)
	}

	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	defer dispatch.SetActiveDispatcher(prev)
	pt := render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
	dispatch.ActiveDispatcher().SimulateClick(c, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())
	if n != 1 {
		t.Fatalf("EmptyAction fired %d times on one click, want 1", n)
	}
}

// The four fields and the signal are registered where the host reads them.
func TestChartEmptyStateCatalog(t *testing.T) {
	spec, ok := catalog.Get("Chart")
	if !ok {
		t.Fatal("Chart not in the catalog")
	}
	for _, name := range []string{"EmptyIcon", "EmptyTitle", "EmptyHint", "EmptyAction"} {
		found := false
		for _, f := range spec.Fields {
			if f.Name == name {
				found = true
			}
		}
		if !found {
			t.Errorf("Chart catalog has no %q field", name)
		}
	}
	found := false
	for _, s := range spec.Signals {
		if s.Name == "EmptyAction" {
			found = true
		}
	}
	if !found {
		t.Error("Chart catalog has no EmptyAction signal")
	}
}
