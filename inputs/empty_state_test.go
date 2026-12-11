package inputs_test

// EmptyState tests for Plan 703: the four-sided pad (the space above the
// icon equals the space below the action), the 3 / 1 / 4 unit gaps, hidden
// parts taking no space and no gap, the action signal, the Tree's owned
// empty state (when it shows, where it sits, how it grows a content-sized
// Tree, its signal), and the rendered tones. Pixel tests run in Light and
// Dark on a CPU surface pre-filled with the theme's Surface.

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// emptyStateTheme activates th for the rest of the test and restores the
// theme that was active before when it ends, so no later test in the
// package inherits it.
func emptyStateTheme(t *testing.T, th *theme.Theme) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

// emptyStateThemes runs fn once per built-in theme, restoring the previous
// theme after each.
func emptyStateThemes(t *testing.T, fn func(t *testing.T, tok theme.Tokens)) {
	t.Helper()
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{
		{"light", themes.Light()},
		{"dark", themes.Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn(t, emptyStateTheme(t, tc.th))
		})
	}
}

// emptyStateParts resolves the four parts of e by their Build ids.
func emptyStateParts(t *testing.T, e core.Widget) (icon, title, hint *inputs.Label, action *inputs.Button) {
	t.Helper()
	id := e.ID()
	var ok bool
	if icon, ok = core.FindByID(e, id+"-icon").(*inputs.Label); !ok {
		t.Fatalf("%s-icon is not a Label", id)
	}
	if title, ok = core.FindByID(e, id+"-title").(*inputs.Label); !ok {
		t.Fatalf("%s-title is not a Label", id)
	}
	if hint, ok = core.FindByID(e, id+"-hint").(*inputs.Label); !ok {
		t.Fatalf("%s-hint is not a Label", id)
	}
	if action, ok = core.FindByID(e, id+"-action").(*inputs.Button); !ok {
		t.Fatalf("%s-action is not a Button", id)
	}
	return icon, title, hint, action
}

// newFullEmptyState builds the mock's empty state: inbox icon, title, hint
// and a "Create issue" action.
func newFullEmptyState(id string) *inputs.EmptyState {
	e := inputs.NewEmptyState(id)
	e.SetTitle("No issues yet")
	e.SetHint("Issues you create will show up here")
	e.SetAction("Create issue", theme.IconAdd)
	return e
}

// layoutAtMeasure lays e out at its own unconstrained measure, at (x, y).
func layoutAtMeasure(e *inputs.EmptyState, x, y int) render.Size {
	sz := e.Measure(render.Constraints{})
	e.Layout(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
	return sz
}

func TestEmptyStateSymmetricPadding(t *testing.T) {
	tok := emptyStateTheme(t, themes.Light())
	for _, units := range []float64{6, 4} {
		e := newFullEmptyState("es")
		if units != 6 {
			e.PadUnits = units
		} else if e.PadUnits != 6 {
			t.Fatalf("default PadUnits = %v, want 6", e.PadUnits)
		}
		layoutAtMeasure(e, 10, 20)
		icon, _, _, action := emptyStateParts(t, e)
		b := e.Bounds()
		top := icon.Bounds().Y - b.Y
		bottom := b.Bottom() - action.Bounds().Bottom()
		want := tok.Space(units)
		if top != want || bottom != want {
			t.Errorf("PadUnits %v: space above icon %d, below action %d, want both Space(%v) = %d", units, top, bottom, units, want)
		}
		// The side pad is the same multiple: the widest part sits exactly
		// one pad in from each side.
		left, right := b.W, b.W
		for _, ch := range e.Children() {
			if !ch.Base().IsVisible() {
				continue
			}
			cb := ch.Bounds()
			left = min(left, cb.X-b.X)
			right = min(right, b.Right()-cb.Right())
		}
		if left != want || right != want {
			t.Errorf("PadUnits %v: side pad left %d right %d, want %d", units, left, right, want)
		}
		// Laid out taller than its measure, the block centres: the space
		// above the icon still equals the space below the action (±1).
		e.Layout(render.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H + 41})
		b = e.Bounds()
		top = icon.Bounds().Y - b.Y
		bottom = b.Bottom() - action.Bounds().Bottom()
		if d := top - bottom; d < -1 || d > 1 {
			t.Errorf("PadUnits %v, 41px taller: above icon %d, below action %d, want equal (±1)", units, top, bottom)
		}
	}
}

func TestEmptyStateGaps(t *testing.T) {
	tok := emptyStateTheme(t, themes.Light())
	e := newFullEmptyState("es")
	layoutAtMeasure(e, 0, 0)
	icon, title, hint, action := emptyStateParts(t, e)
	for _, g := range []struct {
		name         string
		above, below render.Rect
		units        float64
	}{
		{"icon → title", icon.Bounds(), title.Bounds(), 3},
		{"title → hint", title.Bounds(), hint.Bounds(), 1},
		{"hint → action", hint.Bounds(), action.Bounds(), 4},
	} {
		if got, want := g.below.Y-g.above.Bottom(), tok.Space(g.units); got != want {
			t.Errorf("%s gap = %d, want Space(%v) = %d", g.name, got, g.units, want)
		}
	}
	// Every part is centred on the cross axis (±1 for an odd leftover).
	mid := e.Bounds().X + e.Bounds().W/2
	for _, ch := range e.Children() {
		cb := ch.Bounds()
		if d := cb.X + cb.W/2 - mid; d < -1 || d > 1 {
			t.Errorf("%s centre x %d, want %d (±1)", ch.ID(), cb.X+cb.W/2, mid)
		}
	}
}

func TestEmptyStateHidesEmptyParts(t *testing.T) {
	tok := emptyStateTheme(t, themes.Light())
	full := newFullEmptyState("full")
	fullSz := layoutAtMeasure(full, 0, 0)
	_, _, fullHint, fullAction := emptyStateParts(t, full)

	bare := inputs.NewEmptyState("bare")
	bare.SetTitle("No issues yet")
	bareSz := layoutAtMeasure(bare, 0, 0)
	icon, title, hint, action := emptyStateParts(t, bare)
	if !icon.IsVisible() || !title.IsVisible() {
		t.Fatalf("icon visible %v, title visible %v, want both shown", icon.IsVisible(), title.IsVisible())
	}
	if hint.IsVisible() || action.IsVisible() {
		t.Fatalf("hint visible %v, action visible %v with no Hint and no ActionText, want both hidden", hint.IsVisible(), action.IsVisible())
	}
	dropped := fullHint.Bounds().H + fullAction.Bounds().H + tok.Space(1) + tok.Space(4)
	if got, want := bareSz.H, fullSz.H-dropped; got != want {
		t.Errorf("height without hint and action = %d, want %d (full %d less hint, action and their gaps %d)", got, want, fullSz.H, dropped)
	}
	b := bare.Bounds()
	pad := tok.Space(6)
	if top, bottom := icon.Bounds().Y-b.Y, b.Bottom()-title.Bounds().Bottom(); top != pad || bottom != pad {
		t.Errorf("no hint/action: space above icon %d, below title %d, want both %d", top, bottom, pad)
	}

	// No icon either: the title is first and carries no gap above it.
	bare.SetIcon("")
	layoutAtMeasure(bare, 0, 0)
	if icon.IsVisible() {
		t.Fatalf("icon visible with Icon empty, want hidden")
	}
	b = bare.Bounds()
	if top, bottom := title.Bounds().Y-b.Y, b.Bottom()-title.Bounds().Bottom(); top != pad || bottom != pad {
		t.Errorf("title only: space above %d, below %d, want both %d", top, bottom, pad)
	}
	if got, want := b.H, title.Bounds().H+2*pad; got != want {
		t.Errorf("title-only height = %d, want title %d + 2 pads = %d", got, title.Bounds().H, want)
	}
}

// emptyStateClick clicks the centre of w through a real dispatcher rooted
// at root, so the press is routed the way a user's is.
func emptyStateClick(t *testing.T, root, w core.Widget) {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	b := w.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("%s not laid out: %+v", w.ID(), b)
	}
	pt := render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
	dispatch.ActiveDispatcher().SimulateClick(root, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())
}

func TestEmptyStateActionPublishes(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	e := newFullEmptyState("es")
	layoutAtMeasure(e, 0, 0)
	n := 0
	e.SubscribeActionClicked(func() { n++ })
	_, _, _, action := emptyStateParts(t, e)
	emptyStateClick(t, e, action)
	if n != 1 {
		t.Fatalf("ActionClicked fired %d times on one click, want 1", n)
	}
}

// newEmptyIssuesTable is the mock's Issue / Owner / Status table with the
// Empty* fields set and no rows.
func newEmptyIssuesTable(id string) *inputs.Tree {
	tt := inputs.NewTable(id)
	tt.SetColumns([]inputs.TreeColumn{{Title: "Issue"}, {Title: "Owner"}, {Title: "Status"}})
	tt.EmptyTitle = "No issues yet"
	tt.EmptyHint = "Issues you create will show up here"
	tt.EmptyAction = "Create issue"
	tt.SetRoot(&inputs.TreeNode{})
	return tt
}

// treeBody is the Tree's body viewport, from its exported geometry: below
// the header (and any top band) down to the bottom edge, full width. The
// trees below scroll nothing and reserve no footer band.
func treeBody(tt *inputs.Tree) render.Rect {
	b := tt.Bounds()
	top := tt.HeaderTop() + tt.HeaderHeightPx()
	return render.Rect{X: b.X, Y: top, W: b.W, H: b.Bottom() - top}
}

// treeEmptyState returns the Tree's owned EmptyState (nil before it was
// first needed) and whether Children lists it now.
func treeEmptyState(tt *inputs.Tree) (*inputs.EmptyState, bool) {
	e, _ := core.FindByID(tt, tt.ID()+"-empty").(*inputs.EmptyState)
	if e == nil {
		return nil, false
	}
	for _, ch := range tt.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

func TestTreeEmptyStateCentredInBody(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	tt := newEmptyIssuesTable("t")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	e, listed := treeEmptyState(tt)
	if e == nil || !listed {
		t.Fatalf("empty Table with EmptyTitle: empty state %v, in Children %v, want built and listed", e != nil, listed)
	}
	body, eb := treeBody(tt), e.Bounds()
	above, below := eb.Y-body.Y, body.Bottom()-eb.Bottom()
	if above <= 0 || below <= 0 {
		t.Fatalf("empty state %+v not inside the 300px body %+v with room to spare", eb, body)
	}
	if d := above - below; d < -1 || d > 1 {
		t.Errorf("space above the empty state %d, below %d, want equal (±1)", above, below)
	}
	if l, r := eb.X-body.X, body.Right()-eb.Right(); l-r < -1 || l-r > 1 {
		t.Errorf("space left of the empty state %d, right %d, want equal (±1)", l, r)
	}

	// A row is data: the empty state hides and drops out of Children, but
	// the Tree still owns it.
	tt.SetRoot(&inputs.TreeNode{Children: []*inputs.TreeNode{{Label: "Checkout times out"}}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	if _, listed := treeEmptyState(tt); listed {
		t.Errorf("Table with a row still lists its empty state in Children")
	}
	owned := false
	for _, w := range tt.AllChildren() {
		owned = owned || w == core.Widget(e)
	}
	if !owned {
		t.Errorf("AllChildren no longer lists the owned empty state")
	}
}

// emptyHeldSource is a DataSource whose pages are answered only when the
// test releases them, so a Tree can be held mid-load.
type emptyHeldSource struct {
	changes core.Publisher[data.Change[inputs.Row]]
	pending []func(data.Page[inputs.Row], error)
}

func (s *emptyHeldSource) Changes() *core.Publisher[data.Change[inputs.Row]] { return &s.changes }

func (s *emptyHeldSource) Page(_ data.Key, _, _ int, done func(data.Page[inputs.Row], error)) {
	s.pending = append(s.pending, done)
}

func (s *emptyHeldSource) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Title: "Issue"}, {Title: "Owner"}, {Title: "Status"}}
}

// release answers every held page with an empty level.
func (s *emptyHeldSource) release() {
	held := s.pending
	s.pending = nil
	for _, done := range held {
		done(data.Page[inputs.Row]{Total: 0}, nil)
	}
}

// emptyRuleSource is a FilteringSource over one row that applies every rule
// itself and matches nothing with any rule set: the filtered level it
// serves is empty, so only the active rule tells it from empty data.
type emptyRuleSource struct {
	changes core.Publisher[data.Change[inputs.Row]]
	rules   map[int]predicate.Node
}

func (s *emptyRuleSource) Changes() *core.Publisher[data.Change[inputs.Row]] { return &s.changes }

func (s *emptyRuleSource) Page(_ data.Key, _, _ int, done func(data.Page[inputs.Row], error)) {
	if len(s.rules) > 0 {
		done(data.Page[inputs.Row]{Total: 0}, nil)
		return
	}
	done(data.Page[inputs.Row]{Items: []inputs.Row{{Key: "ISS-1", Label: "Checkout times out"}}, Total: 1}, nil)
}

func (s *emptyRuleSource) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Title: "Issue"}, {Title: "Owner"}, {Title: "Status"}}
}

func (s *emptyRuleSource) SupportsRule(int, predicate.Node) bool { return true }

func (s *emptyRuleSource) SetRules(rules map[int]predicate.Node, _ inputs.FilterLogic) {
	s.rules = rules
	s.changes.Publish(data.Change[inputs.Row]{Kind: data.ChangeReload})
}

func TestTreeEmptyStateNotWhileLoadingOrFiltered(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	rect := render.Rect{X: 0, Y: 0, W: 560, H: 300}

	// Loading: a source still answering its first page is not empty yet.
	src := &emptyHeldSource{}
	tt := inputs.NewTable("loading")
	tt.EmptyTitle = "No issues yet"
	tt.SetSource(src)
	tt.Layout(rect)
	if len(src.pending) == 0 {
		t.Fatalf("SetSource requested no first page")
	}
	if _, listed := treeEmptyState(tt); listed {
		t.Errorf("empty state shown while the first page is still loading")
	}
	src.release()
	tt.Layout(rect)
	if _, listed := treeEmptyState(tt); !listed {
		t.Errorf("empty state not shown once the first page landed empty")
	}

	// Filtered: rows that a rule hides are not empty data.
	ft := newEmptyIssuesTable("filtered")
	ft.SetRoot(&inputs.TreeNode{Children: []*inputs.TreeNode{{Label: "Checkout times out"}}})
	ft.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "no such issue"})
	ft.Layout(rect)
	if n := len(ft.VisibleNodes()); n != 0 {
		t.Fatalf("filter matching nothing still lists %d rows", n)
	}
	if _, listed := treeEmptyState(ft); listed {
		t.Errorf("empty state shown for a filter that matches nothing")
	}
	// The same through a source that filters itself: the level it serves
	// is empty and complete, and only the rule says it is not empty data.
	rt := inputs.NewTable("rules")
	rt.EmptyTitle = "No issues yet"
	rt.SetSource(&emptyRuleSource{})
	rt.Layout(rect)
	if n := len(rt.VisibleNodes()); n != 1 {
		t.Fatalf("filtering source lists %d rows before the rule, want 1", n)
	}
	rt.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "no such issue"})
	rt.Layout(rect)
	if n := len(rt.VisibleNodes()); n != 0 {
		t.Fatalf("filtering source still lists %d rows under a rule matching nothing", n)
	}
	if _, listed := treeEmptyState(rt); listed {
		t.Errorf("empty state shown for a source-applied filter that matches nothing")
	}

	// Drafting: an open insert draft hides it.
	dt := newEmptyIssuesTable("draft")
	dt.Insertable = true
	dt.Layout(rect)
	if _, listed := treeEmptyState(dt); !listed {
		t.Fatalf("empty Insertable Table shows no empty state before the draft")
	}
	add, ok := core.FindByID(dt, "draft-add-row").(*inputs.Button)
	if !ok {
		t.Fatalf("no Add row button on an Insertable Table")
	}
	add.TriggerClick()
	dt.Layout(rect)
	if _, listed := treeEmptyState(dt); listed {
		t.Errorf("empty state still shown with the insert draft open")
	}
}

func TestTreeEmptyStateGrowsContentSizedTree(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	tt := newEmptyIssuesTable("t")
	sz := tt.Measure(render.Constraints{})
	tt.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	e, listed := treeEmptyState(tt)
	if e == nil || !listed {
		t.Fatalf("content-sized empty Table shows no empty state")
	}
	es := e.Measure(render.Constraints{})
	if want := tt.HeaderHeightPx() + es.H; sz.H < want {
		t.Errorf("unconstrained Table measures %d tall, want at least header %d + empty state %d = %d", sz.H, tt.HeaderHeightPx(), es.H, want)
	}
	if sz.W < es.W {
		t.Errorf("unconstrained Table measures %d wide, narrower than its empty state %d", sz.W, es.W)
	}
	// The body is exactly the block: it starts at the body's top and ends
	// at the Tree's bottom, nothing clipped.
	body, eb := treeBody(tt), e.Bounds()
	if eb.Y != body.Y || eb.Bottom() != body.Bottom() || eb.H != es.H {
		t.Errorf("empty state %+v in body %+v, want it to fill the body exactly at its measure %d", eb, body, es.H)
	}
}

func TestTreeEmptyActionSignal(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	tt := newEmptyIssuesTable("t")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	n := 0
	tt.SubscribeEmptyAction(func() { n++ })
	btn, ok := core.FindByID(tt, "t-empty-action").(*inputs.Button)
	if !ok || !btn.IsVisible() {
		t.Fatalf("empty state has no visible action button")
	}
	if btn.Text != "Create issue" {
		t.Errorf("action text %q, want the Tree's EmptyAction %q", btn.Text, "Create issue")
	}
	emptyStateClick(t, tt, btn)
	if n != 1 {
		t.Fatalf("EmptyAction fired %d times on one click of the empty state's button, want 1", n)
	}
}

// emptyStateSurface is a w x h CPU surface filled with the theme's Surface.
func emptyStateSurface(tok theme.Tokens, w, h int) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), tok.Surface)
	return s
}

// emptyStateDist is the largest per-channel difference between a and b.
func emptyStateDist(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
}

// emptyStateInk returns the pixel in r farthest from bg: the core of a
// glyph, where the text colour paints at full coverage.
func emptyStateInk(img *image.RGBA, r render.Rect, bg color.RGBA) color.RGBA {
	best, bestD := bg, -1
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			c := img.RGBAAt(x, y)
			if d := emptyStateDist(c, bg); d > bestD {
				best, bestD = c, d
			}
		}
	}
	return best
}

func TestEmptyStateRender(t *testing.T) {
	emptyStateThemes(t, func(t *testing.T, tok theme.Tokens) {
		e := newFullEmptyState("es")
		sz := layoutAtMeasure(e, 0, 0)
		s := emptyStateSurface(tok, sz.W, sz.H)
		e.Draw(s)
		img := s.Image()
		_, title, hint, action := emptyStateParts(t, e)
		const tol = 8
		if ink := emptyStateInk(img, title.Bounds(), tok.Surface); emptyStateDist(ink, tok.OnSurface) > tol {
			t.Errorf("title ink %v, want OnSurface %v (±%d)", ink, tok.OnSurface, tol)
		}
		if ink := emptyStateInk(img, hint.Bounds(), tok.Surface); emptyStateDist(ink, tok.OnSurfaceVariant) > tol {
			t.Errorf("hint ink %v, want OnSurfaceVariant %v (±%d)", ink, tok.OnSurfaceVariant, tol)
		}
		if emptyStateDist(tok.OnSurface, tok.OnSurfaceVariant) <= 2*tol {
			t.Fatalf("OnSurface %v and OnSurfaceVariant %v too close for the ink check", tok.OnSurface, tok.OnSurfaceVariant)
		}
		ab := action.Bounds()
		if fill := img.RGBAAt(ab.X+ab.W/2, ab.Y+3); emptyStateDist(fill, tok.Primary) > 2 {
			t.Errorf("action fill %v, want Primary %v (±2)", fill, tok.Primary)
		}
	})
}

// TestEmptyStateTitleIsBold: the title Label reads the Strong role —
// Body size at the bold weight — rather than a hand-set font weight.
func TestEmptyStateTitleIsBold(t *testing.T) {
	emptyStateTheme(t, themes.Light())
	e := inputs.NewEmptyState("es")
	title := core.FindByID(e, "es-title").(*inputs.Label)
	if title.Typography != theme.UITextStyleStrong {
		t.Fatalf("title Typography = %d, want Strong (%d)", title.Typography, theme.UITextStyleStrong)
	}
	attr := theme.UIText(theme.UITextStyleStrong)
	if attr.FontSize != theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize {
		t.Errorf("Strong FontSize = %d, want Body's %d", attr.FontSize, theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize)
	}
	if attr.Weight != render.WeightBold {
		t.Errorf("Strong Weight = %d, want %d", attr.Weight, render.WeightBold)
	}
}
