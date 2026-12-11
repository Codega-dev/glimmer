package inputs

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/selection"
	"github.com/ricochet2200/glimmer/theme"
)

// The Tree is the framework's largest widget and almost every field interacts
// with every other: hierarchy, filters, scrolling, drop gaps, sticky headers,
// insert drafts and per-row affordances all feed one geometry pipeline. Testing
// those combinations one hand-written case at a time does not scale, so this
// file states the PROPERTIES that must hold for any configuration and drives
// them over generated trees. A failure prints the config, which is the
// reproduction.

// gridTheme installs a deterministic theme so geometry assertions don't move
// with whatever ambient theme a sibling test happened to leave installed.
func gridTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// treeConfig is one generated Tree shape. Every field is something that has, at
// some point, moved row geometry.
type treeConfig struct {
	Cols          int
	Rows          int
	Depth         int
	Expanded      bool
	HideRoot      bool
	SuppressHier  bool
	SuppressHead  bool
	StickyHeader  bool
	Deletable     bool
	Insertable    bool
	ShowSort      bool
	ShowFilter    bool
	SelectionMode selection.Mode
	SelStyle      selection.Style
	RowPadV       int
	Indent        int
	OverflowY     Overflow
	OverflowX     Overflow
	W, H          int
	LongText      bool // wrapping cells: rows stop being uniform height
}

func (c treeConfig) String() string {
	return fmt.Sprintf("cols=%d rows=%d depth=%d exp=%v hideRoot=%v supHier=%v supHead=%v sticky=%v del=%v ins=%v sort=%v filt=%v sel=%v selStyle=%v padV=%d indent=%d ovY=%v ovX=%v size=%dx%d long=%v",
		c.Cols, c.Rows, c.Depth, c.Expanded, c.HideRoot, c.SuppressHier, c.SuppressHead,
		c.StickyHeader, c.Deletable, c.Insertable, c.ShowSort, c.ShowFilter, c.SelectionMode,
		c.SelStyle, c.RowPadV, c.Indent, c.OverflowY, c.OverflowX, c.W, c.H, c.LongText)
}

func randomTreeConfig(rng *rand.Rand) treeConfig {
	pick := func(opts ...int) int { return opts[rng.Intn(len(opts))] }
	return treeConfig{
		Cols:          1 + rng.Intn(5),
		Rows:          rng.Intn(12),
		Depth:         rng.Intn(4),
		Expanded:      rng.Intn(2) == 0,
		HideRoot:      rng.Intn(2) == 0,
		SuppressHier:  rng.Intn(2) == 0,
		SuppressHead:  rng.Intn(4) == 0,
		StickyHeader:  rng.Intn(3) == 0,
		Deletable:     rng.Intn(3) == 0,
		Insertable:    rng.Intn(4) == 0,
		ShowSort:      rng.Intn(3) == 0,
		ShowFilter:    rng.Intn(3) == 0,
		SelectionMode: []selection.Mode{selection.Single, selection.Multi, selection.None}[rng.Intn(3)],
		SelStyle:      []selection.Style{SelectionFill, SelectionCheckbox, SelectionCheckboxOnHover}[rng.Intn(3)],
		RowPadV:       pick(0, 1, 2, 3),
		Indent:        pick(0, 1, 2, 4),
		OverflowY:     []Overflow{OverflowVisible, OverflowHidden, OverflowAuto, OverflowScroll}[rng.Intn(4)],
		OverflowX:     []Overflow{OverflowVisible, OverflowAuto}[rng.Intn(2)],
		W:             pick(40, 120, 300, 640, 1200),
		H:             pick(0, 30, 90, 240, 700),
		LongText:      rng.Intn(3) == 0,
	}
}

// buildConfiguredTree materialises cfg. Rows are a mix of leaves, parents,
// subheaders, separators and disabled rows so the generated trees exercise the
// row kinds the draw and hit-test paths special-case.
func buildConfiguredTree(cfg treeConfig) *Tree {
	tt := NewTree("gen")
	cols := make([]TreeColumn, cfg.Cols)
	for i := range cols {
		cols[i] = TreeColumn{Title: "c" + strconv.Itoa(i)}
	}
	tt.SetColumns(cols)
	tt.HideRoot = cfg.HideRoot
	tt.SuppressHierarchy = cfg.SuppressHier
	tt.SuppressHeader = cfg.SuppressHead
	tt.StickyHeader = cfg.StickyHeader
	tt.Deletable = cfg.Deletable
	tt.Insertable = cfg.Insertable
	tt.ShowSort = cfg.ShowSort
	tt.ShowFilter = cfg.ShowFilter
	tt.Selection = cfg.SelectionMode
	tt.SelectionStyle = cfg.SelStyle
	tt.RowPadV = cfg.RowPadV
	tt.Indent = cfg.Indent
	tt.OverflowY = cfg.OverflowY
	tt.OverflowX = cfg.OverflowX

	long := "a considerably longer cell value that will wrap when the column is narrow enough to force it onto several lines"
	var mk func(path string, depth int) *TreeNode
	mk = func(path string, depth int) *TreeNode {
		n := &TreeNode{Label: "row-" + path, Expanded: cfg.Expanded}
		texts := make([]string, cfg.Cols)
		for c := range texts {
			if cfg.LongText && c%2 == 1 {
				texts[c] = long
			} else {
				texts[c] = path + ":" + strconv.Itoa(c)
			}
		}
		n.Texts = texts
		switch path[len(path)-1] {
		case '3':
			n.IsSubheader = true
		case '5':
			n.IsSeparator, n.Disabled = true, true
		case '7':
			n.Disabled = true
		}
		if depth > 0 {
			for k := 0; k < 2; k++ {
				n.Children = append(n.Children, mk(path+"."+strconv.Itoa(k), depth-1))
			}
		}
		return n
	}
	root := &TreeNode{Label: "root", Expanded: true}
	for i := 0; i < cfg.Rows; i++ {
		root.Children = append(root.Children, mk(strconv.Itoa(i), cfg.Depth))
	}
	// the sweep + mutation driver pin the static
	// engine (RemoveChild/AppendRow drivers, Root-graph reachability);
	// sourced mutation arrives via Changes (tree_lifecycle_test.go).
	tt.SetRoot(root)
	return tt
}

// layoutConfigured lays the tree out at cfg's size. H == 0 means "give it its
// natural height" — the content-sized case, where nothing clips.
func layoutConfigured(tt *Tree, cfg treeConfig) render.Rect {
	h := cfg.H
	if h == 0 {
		h = tt.Measure(render.Constraints{MaxW: cfg.W, MaxH: 100000}).H
	}
	// Non-zero origin on purpose: it catches geometry that assumed (0,0).
	r := render.Rect{X: 7, Y: 11, W: cfg.W, H: h}
	tt.Layout(r)
	return r
}

// expectedVisible walks the model the way flatten is specified to: a
// listed row passes RowVisible and either matches or holds a matching
// descendant (context rows); a collapsed row hiding matches draws expanded
// unless the user collapsed it during this filter session; and HideRoot
// starts the walk at the root's children. With no active rules there are
// no verdicts and the walk is the historical one: a RowVisible-failing
// node takes its subtree with it and only Expanded rows descend.
func expectedVisible(tt *Tree) []*TreeNode {
	var out []*TreeNode
	if tt.filterMatch == nil {
		var walk func(n *TreeNode)
		walk = func(n *TreeNode) {
			if n == nil || !tt.passesFilters(n) || !tt.rowShown(n) {
				return
			}
			out = append(out, n)
			if !n.Expanded {
				return
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		if tt.root == nil {
			return nil
		}
		if tt.HideRoot {
			for _, c := range tt.root.Children {
				walk(c)
			}
			return out
		}
		walk(tt.root)
		return out
	}
	var sub func(n *TreeNode) bool
	sub = func(n *TreeNode) bool {
		if n == nil {
			return false
		}
		if tt.passesFilters(n) {
			return true
		}
		for _, c := range n.Children {
			if sub(c) {
				return true
			}
		}
		return false
	}
	below := func(n *TreeNode) bool {
		for _, c := range n.Children {
			if sub(c) {
				return true
			}
		}
		return false
	}
	var walk func(n *TreeNode)
	walk = func(n *TreeNode) {
		if n == nil || !tt.rowShown(n) || !sub(n) {
			return
		}
		out = append(out, n)
		if !n.Expanded && (tt.filterCollapsed[n] || !below(n)) {
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if tt.root == nil {
		return nil
	}
	if tt.HideRoot {
		for _, c := range tt.root.Children {
			walk(c)
		}
		return out
	}
	walk(tt.root)
	return out
}

func nodeLabel(n *TreeNode) string {
	if n == nil {
		return "<nil>"
	}
	return n.Label
}

// checkVisibleMatchesModel: the flattened list is exactly the expansion-plus-
// filter walk of the model. Everything downstream (row geometry, hit-testing,
// selection, the cell cache) indexes into this slice, so a drift here is not
// one wrong row — it is every consumer disagreeing about what row N is.
func checkVisibleMatchesModel(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	want := expectedVisible(tt)
	// Draft rows (Insertable) are synthetic and legitimately absent from the model.
	var real []*TreeNode
	for _, n := range tt.VisibleNodes() {
		if n != nil && !n.IsPlaceholder {
			real = append(real, n)
		}
	}
	if len(real) < len(want) {
		t.Errorf("visible list is missing model rows: got %d, model says %d [%s]", len(real), len(want), cfg)
		return
	}
	for i, w := range want {
		if real[i] != w {
			t.Errorf("visible[%d] = %q, model says %q [%s]", i, nodeLabel(real[i]), nodeLabel(w), cfg)
			return
		}
	}
}

// checkRowYsConsistent: the prefix-sum cache must agree with the per-row heights
// it is built from — monotonic, positive per row, terminator equal to the total.
// Draw positions rows from these sums but paints each at its live measured
// height, so any disagreement slices rows into each other.
func checkRowYsConsistent(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	n := len(tt.VisibleNodes())
	if y := tt.rowYOf(0); y < 0 {
		t.Errorf("rowYOf(0) = %d, must not be negative [%s]", y, cfg)
	}
	for i := 0; i < n; i++ {
		y, next := tt.rowYOf(i), tt.rowYOf(i+1)
		if next < y {
			t.Errorf("rowYs not monotonic at row %d: %d then %d [%s]", i, y, next, cfg)
			return
		}
		if h := tt.rowHOf(i); h <= 0 {
			t.Errorf("row %d has height %d; a visible row must occupy space [%s]", i, h, cfg)
			return
		}
	}
	if got, want := tt.TotalRowsHeight(), tt.rowYOf(n); got != want {
		t.Errorf("TotalRowsHeight = %d but rowYOf(len) = %d [%s]", got, want, cfg)
	}
}

// checkHitTestInvertsGeometry: a point inside a row's own rect must hit-test
// back to that row. This is the property that breaks when scrolling, sticky
// headers or drop gaps shift one of the two sides and not the other.
func checkHitTestInvertsGeometry(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	body := tt.bodyViewport()
	if body.W <= 0 || body.H <= 0 {
		return
	}
	for i := range tt.VisibleNodes() {
		r := tt.columnRectInRow(0, i)
		if r.W <= 0 || r.H <= 0 {
			continue
		}
		mid := render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		if !body.ContainsPoint(mid) {
			continue // row is scrolled or clipped out of the viewport
		}
		if got := tt.RowAt(mid); got != i {
			t.Errorf("row %d center %v hit-tests as row %d [%s]", i, mid, got, cfg)
			return
		}
	}
}

// checkScrollClamped: after a layout pass a scrolling axis must never expose
// blank space past its content, never hold a negative offset, and never let the two representations
// of the offset (the ScrollState and the ScrollX/Y fields the geometry reads)
// drift apart.
func checkScrollClamped(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	x, y := tt.ScrollOffset()
	if x < 0 || y < 0 {
		t.Errorf("negative scroll offset (%d,%d) [%s]", x, y, cfg)
	}
	if tt.OverflowY.scrolls() {
		maxY := tt.TotalRowsHeight() - tt.bodyViewport().H
		if maxY > 0 && y > maxY {
			t.Errorf("ScrollY %d exceeds max %d [%s]", y, maxY, cfg)
		}
		if maxY <= 0 && y != 0 {
			t.Errorf("ScrollY %d with nothing to scroll [%s]", y, cfg)
		}
	}
	if tt.ScrollY != y || tt.ScrollX != x {
		t.Errorf("ScrollX/Y fields (%d,%d) drifted from ScrollOffset (%d,%d) [%s]", tt.ScrollX, tt.ScrollY, x, y, cfg)
	}
}

// checkColumnWidths: one non-negative width per column, and the advertised
// total actually equal to their sum. Column resolution feeds row heights (a
// narrower column wraps more), so a short or negative slice corrupts the whole
// geometry pipeline.
func checkColumnWidths(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	w := tt.columnWidths()
	if len(w) != len(tt.Columns()) {
		t.Errorf("columnWidths returned %d entries for %d columns [%s]", len(w), len(tt.Columns()), cfg)
		return
	}
	total := 0
	for i, cw := range w {
		if cw < 0 {
			t.Errorf("column %d resolved to negative width %d [%s]", i, cw, cfg)
			return
		}
		total += cw
	}
	if got := tt.TotalColumnsWidth(); got != total {
		t.Errorf("TotalColumnsWidth = %d, sum of widths = %d [%s]", got, total, cfg)
	}
}

// checkSelectionReachable: every selected node must still be reachable from the
// root. The selection is a map of raw *TreeNode, so a structural change that
// forgets to prune it leaves the tree holding rows the user cannot see and the
// host cannot act on — and holds them alive for the GC.
func checkSelectionReachable(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	reachable := map[*TreeNode]bool{}
	var walk func(n *TreeNode)
	walk = func(n *TreeNode) {
		if n == nil || reachable[n] {
			return
		}
		reachable[n] = true
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(tt.Root())
	for _, n := range tt.SelectedNodes() {
		if !reachable[n] {
			t.Errorf("selection holds %q, which is no longer in the tree [%s]", nodeLabel(n), cfg)
			return
		}
	}
}

// checkExposedChildrenReachable: nothing the Tree hands the dispatcher may sit
// over its own chrome. Layout positions a widget for every visible row and Draw
// clips them to the body, but dispatch.HitTest walks Children by bounds with no
// clip — so a row scrolled under a sticky header would take the header's clicks.
// Children filters those out (see Tree.rowWidgetReachable); this is the property
// that filter exists to hold.
func checkExposedChildrenReachable(t *testing.T, tt *Tree, cfg treeConfig) {
	t.Helper()
	chromeBottom := tt.bodyViewport().Y
	for _, ch := range tt.Children() {
		if ch == nil || !ch.Base().IsVisible() {
			continue
		}
		b := ch.Bounds()
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		// The top band's own widgets (filter bar, trailing action group)
		// legitimately live above the body — they ARE the chrome.
		if id := ch.Base().ID(); id == tt.ID()+"-filterbar" || id == tt.ID()+"-trailing" || id == tt.ID()+"-add-col" || id == tt.ID()+"-sel-all" {
			continue
		}
		if b.Y < chromeBottom {
			t.Errorf("child %q at %v is exposed to the dispatcher above the body viewport (top %d) — it would take the header's clicks [%s]",
				ch.Base().ID(), b, chromeBottom, cfg)
			return
		}
	}
}

// TestTree_InvariantsHoldAcrossConfigurations is the sweep: generate trees over
// the flag space, lay each out, and assert every property above. Under -short
// it drives a representative 40-configuration subset with the same assertions;
// the full 400-configuration sweep runs in a full test.
func TestTree_InvariantsHoldAcrossConfigurations(t *testing.T) {
	gridTheme(t)
	rng := rand.New(rand.NewSource(0x5EED))
	n := 400
	if testing.Short() {
		n = 40
	}
	for i := 0; i < n; i++ {
		cfg := randomTreeConfig(rng)
		t.Run(fmt.Sprintf("cfg%03d", i), func(t *testing.T) {
			tt := buildConfiguredTree(cfg)
			layoutConfigured(tt, cfg)
			checkVisibleMatchesModel(t, tt, cfg)
			checkRowYsConsistent(t, tt, cfg)
			checkColumnWidths(t, tt, cfg)
			checkHitTestInvertsGeometry(t, tt, cfg)
			checkScrollClamped(t, tt, cfg)
			checkSelectionReachable(t, tt, cfg)
			checkExposedChildrenReachable(t, tt, cfg)
		})
	}
}

// TestTree_InvariantsSurviveMutation drives a random mutation script over each
// generated tree — expand, collapse, select, scroll, filter, resize, delete,
// append — re-checking the invariants after every step. Single mutations are
// covered by the unit tests; what this looks for is state that only goes wrong
// in combination, e.g. a cache that survives one mutation but not two. Under
// -short it drives 20 trees with the same per-step assertions; the full
// 150-tree script runs in a full test.
func TestTree_InvariantsSurviveMutation(t *testing.T) {
	gridTheme(t)
	rng := rand.New(rand.NewSource(0xC0FFEE))
	n := 150
	if testing.Short() {
		n = 20
	}
	for i := 0; i < n; i++ {
		cfg := randomTreeConfig(rng)
		cfg.Rows = 2 + rng.Intn(8) // guarantee something to mutate
		t.Run(fmt.Sprintf("cfg%03d", i), func(t *testing.T) {
			tt := buildConfiguredTree(cfg)
			r := layoutConfigured(tt, cfg)
			for step := 0; step < 12; step++ {
				applyRandomMutation(tt, rng, r)
				// Re-lay-out before checking: scroll clamping is a Layout
				// postcondition (updateScrollMetrics runs there), and a real frame
				// always lays out before it draws or hit-tests. Checking between
				// Refresh and Layout would assert a state the widget never
				// presents.
				tt.Layout(tt.Bounds())
				checkVisibleMatchesModel(t, tt, cfg)
				checkRowYsConsistent(t, tt, cfg)
				checkColumnWidths(t, tt, cfg)
				checkScrollClamped(t, tt, cfg)
				checkSelectionReachable(t, tt, cfg)
				checkExposedChildrenReachable(t, tt, cfg)
				if t.Failed() {
					t.Fatalf("failed at mutation step %d [%s]", step, cfg)
				}
			}
		})
	}
}

// applyRandomMutation performs one arbitrary user-or-host action on tt.
func applyRandomMutation(tt *Tree, rng *rand.Rand, r render.Rect) {
	vis := tt.VisibleNodes()
	pickNode := func() *TreeNode {
		if len(vis) == 0 {
			return nil
		}
		return vis[rng.Intn(len(vis))]
	}
	switch rng.Intn(11) {
	case 0:
		if n := pickNode(); n != nil {
			n.Expanded = !n.Expanded
			tt.Refresh()
		}
	case 1:
		if n := pickNode(); n != nil {
			tt.Select(n)
		}
	case 2:
		if n := pickNode(); n != nil {
			tt.ToggleSelection(n)
		}
	case 3:
		tt.ClearSelection()
	case 4:
		tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, DY: float64(rng.Intn(9) - 4)})
	case 5:
		tt.Layout(render.Rect{X: r.X, Y: r.Y, W: 20 + rng.Intn(900), H: 10 + rng.Intn(500)})
	case 6:
		if len(tt.Columns()) > 0 && tt.ShowFilter {
			col := rng.Intn(len(tt.Columns()))
			val := []string{"row", "zzz", "1", ""}[rng.Intn(4)]
			tt.SetColumnFilter(col, ColumnFilter{Op: FilterContains, Value: val})
		}
	case 7:
		if len(tt.Columns()) > 0 {
			tt.ClearColumnFilter(rng.Intn(len(tt.Columns())))
		}
	case 8:
		if n := pickNode(); n != nil && n.parent != nil {
			n.parent.RemoveChild(n)
		}
	case 9:
		// the mutation driver covers static trees;
		// sourced mutation arrives via Changes, exercised in
		// tree_lifecycle_test.go.
		tt.AppendRow(&TreeNode{Label: "added-" + strconv.Itoa(rng.Intn(1000))})
	case 10:
		tt.SetDense(rng.Intn(2) == 0)
	}
}
