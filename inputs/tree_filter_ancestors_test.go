package inputs

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
)

// Ancestor-keeping regression suite (Plan 330): a filter on a hierarchy
// keeps every matching row plus every ancestor of a match. Rows kept only
// as the path to a match are context rows — listed like matches, excluded
// from the match count.

// ancestorStatusTree builds the plan's programs/plans/tasks shape: a root,
// programs p1/p2, plans planA/planB under p1, and tasks t1..t4 carrying
// Status text in column 1. t1 is "Blocked", everything else "Active"/"Done".
func ancestorStatusTree(t *testing.T) (*Tree, map[string]*TreeNode) {
	t.Helper()
	gridTheme(t)
	tt := NewTree("anc")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	by := map[string]*TreeNode{}
	mk := func(label, status string, kids ...*TreeNode) *TreeNode {
		n := &TreeNode{Label: label, Texts: []string{"", status}, Expanded: true, Children: kids}
		by[label] = n
		return n
	}
	t1 := mk("t1", "Blocked")
	t2 := mk("t2", "Done")
	t3 := mk("t3", "Done")
	t4 := mk("t4", "Done")
	planA := mk("planA", "Active", t1, t2)
	planB := mk("planB", "Active", t3)
	p1 := mk("p1", "Active", planA, planB)
	p2 := mk("p2", "Active", t4)
	tt.SetRoot(mk("root", "", p1, p2))
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	return tt, by
}

func ancestorLabels(tt *Tree) []string {
	out := make([]string, 0, len(tt.VisibleNodes()))
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func assertAncestorLabels(t *testing.T, tt *Tree, want []string) {
	t.Helper()
	if got := ancestorLabels(tt); !reflect.DeepEqual(got, want) {
		t.Errorf("visible = %v, want %v", got, want)
	}
}

func filterBlocked(tt *Tree) {
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "Blocked"})
}

// A leaf match keeps its parent and grandparent: only t1 matches, so the
// visible rows are the match plus its ancestor chain.
func TestFilterAncestors_LeafMatchKeepsPath(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	filterBlocked(tt)
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "t1"})
	for _, label := range []string{"root", "p1", "planA"} {
		if !tt.isContextRow(by[label]) {
			t.Errorf("%s should be a context row (kept only as t1's path)", label)
		}
	}
	if tt.isContextRow(by["t1"]) {
		t.Error("t1 matches itself and must not read as a context row")
	}
}

// The non-matching siblings of a match stay hidden: planB, t2, p2 (and
// their subtrees) have no Blocked row below them.
func TestFilterAncestors_NonMatchingSiblingsHidden(t *testing.T) {
	tt, _ := ancestorStatusTree(t)
	filterBlocked(tt)
	for _, n := range tt.VisibleNodes() {
		switch n.Label {
		case "planB", "t2", "t3", "t4", "p2":
			t.Errorf("%s has no match below and must stay hidden, but is listed", n.Label)
		}
	}
}

// A matching parent's non-matching children are hidden: under an "Active"
// filter p1/planA/planB/p2 match, but none of the tasks do.
func TestFilterAncestors_MatchingParentHidesNonMatchingChildren(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "Active"})
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "planB", "p2"})
	for _, label := range []string{"t1", "t2", "t3", "t4"} {
		for _, n := range tt.VisibleNodes() {
			if n == by[label] {
				t.Errorf("%s does not match and must stay hidden, but is listed", label)
			}
		}
	}
	if got := tt.FilteredCount(); got != 4 {
		t.Errorf("FilteredCount = %d, want 4 matching rows (not the root context row)", got)
	}
}

// A collapsed context row shows its matches: p1 is collapsed in its own
// state, but the reveal draws it expanded so t1 lists without the user
// opening each folder. Expanded itself is never written.
func TestFilterAncestors_CollapsedContextRevealsMatches(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	by["p1"].Expanded = false
	tt.Refresh()
	filterBlocked(tt)
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "t1"})
	if by["p1"].Expanded {
		t.Error("reveal must not write Expanded: p1 should still be collapsed in its own state")
	}
}

// A collapsed matching row with a match below reveals too: p1 itself
// matches "1" and hides the matching t1 while collapsed.
func TestFilterAncestors_CollapsedMatchRevealsMatches(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	by["p1"].Expanded = false
	tt.Refresh()
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "1"})
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "t1"})
	if by["p1"].Expanded {
		t.Error("reveal must not write Expanded: p1 should still be collapsed in its own state")
	}
}

// Collapsing a context row during filtering works, and clearing the filter
// restores the user's own expansion state untouched.
func TestFilterAncestors_CollapseRevealAndClearRestores(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	by["p1"].Expanded = false
	tt.Refresh()
	filterBlocked(tt)
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "t1"})

	tt.ToggleExpand(by["p1"])
	assertAncestorLabels(t, tt, []string{"root", "p1"})
	if by["p1"].Expanded {
		t.Error("collapsing the reveal must not flip Expanded (already false)")
	}

	tt.ClearColumnFilter(1)
	assertAncestorLabels(t, tt, []string{"root", "p1", "p2", "t4"})
	if by["p1"].Expanded {
		t.Error("clearing the filter must restore the user's own expansion: p1 stays collapsed")
	}
}

// Changing the rule set discards the collapse override: after collapsing
// p1's reveal, a new rule re-reveals p1 when matches hide below it again.
func TestFilterAncestors_RuleChangeDiscardsCollapseOverride(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	by["p1"].Expanded = false
	tt.Refresh()
	filterBlocked(tt)
	tt.ToggleExpand(by["p1"])
	assertAncestorLabels(t, tt, []string{"root", "p1"})

	tt.SetColumnFilter(1, ColumnFilter{Op: FilterContains, Value: "Done"})
	got := ancestorLabels(tt)
	found := false
	for _, l := range got {
		if l == "t2" {
			found = true
		}
	}
	if !found {
		t.Errorf("after the rule change p1 must re-reveal (t2 listed), got %v", got)
	}
}

// Row-state rules follow the same ancestor rule: selecting t1 and ruling
// on state.selected keeps t1 plus its path.
func TestFilterAncestors_StateRuleKeepsAncestors(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	tt.Select(by["t1"])
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"})
	assertAncestorLabels(t, tt, []string{"root", "p1", "planA", "t1"})
	if got := tt.FilteredCount(); got != 1 {
		t.Errorf("FilteredCount = %d, want 1 (only t1 matches; ancestors are context)", got)
	}
}

// A flat tree behaves exactly as before: no children, no context rows, and
// the match count equals the listed rows.
func TestFilterAncestors_FlatDatagridUnchanged(t *testing.T) {
	gridTheme(t)
	tt := NewTree("flat")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "Apple"},
		{Label: "Banana"},
		{Label: "Apricot"},
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	assertAncestorLabels(t, tt, []string{"Apple", "Apricot"})
	if got := tt.FilteredCount(); got != 2 {
		t.Errorf("FilteredCount = %d, want 2 (flat: every listed row matches)", got)
	}
	for _, n := range tt.VisibleNodes() {
		if tt.isContextRow(n) {
			t.Errorf("%s is listed in a flat tree and must not be a context row", n.Label)
		}
	}
}

// Selection, the cell cursor and row activation work on context rows as on
// any listed row.
func TestFilterAncestors_ContextRowsBehaveLikeRows(t *testing.T) {
	tt, by := ancestorStatusTree(t)
	tt.Selection = SelectionMulti
	filterBlocked(tt) // root, p1, planA, t1

	tt.Select(by["p1"])
	if !tt.IsSelected(by["p1"]) {
		t.Fatal("a context row must be selectable")
	}
	for _, n := range tt.SelectedNodes() {
		if tt.indexOf(n) < 0 {
			t.Fatalf("selected %s is not listed", n.Label)
		}
	}

	tt.SetCellCursor(1, 0) // p1's listed row
	if tt.cursorRow != 1 {
		t.Errorf("cursorRow = %d, want 1 (the context row's listed index)", tt.cursorRow)
	}

	fired := false
	var got RowActivated
	tt.SubscribeActivated(func(ev RowActivated) { fired, got = true, ev })
	tt.activate(by["planA"])
	if !fired || got.Node != by["planA"] {
		t.Error("row activation must fire on a context row as on any row")
	}
}

// The footer count counts matches, not context rows.
func TestFilterAncestors_FooterCountMatchesOnly(t *testing.T) {
	tt, _ := ancestorStatusTree(t)
	filterBlocked(tt)
	if got, want := len(tt.VisibleNodes()), 4; got != want {
		t.Fatalf("listed rows = %d, want %d (1 match + 3 context rows)", got, want)
	}
	if got := tt.FilteredCount(); got != 1 {
		t.Errorf("FilteredCount = %d, want 1 (context rows excluded)", got)
	}
	tt.ClearColumnFilter(1)
	if got, want := tt.FilteredCount(), len(tt.VisibleNodes()); got != want {
		t.Errorf("FilteredCount with no rules = %d, want listed rows %d", got, want)
	}
}

// A source-backed tree reports -1: its match count pages on the server
// (PageLabel), never in memory.
func TestFilterAncestors_SourceFilteredCountUnknown(t *testing.T) {
	gridTheme(t)
	tt := NewTable("src")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "a", Label: "apple"}, {Key: "b", Label: "banana"}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	if got := tt.FilteredCount(); got != -1 {
		t.Errorf("FilteredCount on a source-backed tree = %d, want -1 (see PageLabel)", got)
	}
}

// A 10 000-node tree filters with one predicate evaluation per node: the
// verdicts come from a single post-order pass, never from per-row
// descendant walks during the flatten.
func TestFilterAncestors_LinearSinglePass(t *testing.T) {
	gridTheme(t)
	tt := NewTree("big")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	groups := 100
	if testing.Short() {
		groups = 20
	}
	total := 1 // the root
	root := &TreeNode{Label: "root", Expanded: true}
	for g := 0; g < groups; g++ {
		p := &TreeNode{Label: "g" + strconv.Itoa(g), Expanded: true}
		for i := 0; i < 99; i++ {
			p.Children = append(p.Children, &TreeNode{Label: "g" + strconv.Itoa(g) + "-l" + strconv.Itoa(i)})
			total++
		}
		root.Children = append(root.Children, p)
		total++
	}
	tt.SetRoot(root)
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "5"})
	tt.filterEvals = 0
	tt.Refresh()
	if tt.filterEvals != total {
		t.Errorf("match predicate ran %d times for %d nodes, want exactly once per node", tt.filterEvals, total)
	}
	found := false
	for _, n := range tt.VisibleNodes() {
		if n.Label == "g5-l5" {
			found = true
		}
	}
	if !found {
		t.Error("expected match g5-l5 is not listed")
	}
}
