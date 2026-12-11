package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
)

// TestTreeSplitPrint_DividesRows: a 50-row table with room for fewer splits
// at a row boundary — head fits, tail carries the rest, header repeats on
// both, and every row lands on exactly one side.
func TestTreeSplitPrint_DividesRows(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	full := tt.Measure(render.Constraints{MaxW: 400}).H
	availH := full / 2 // room for roughly half the rows plus headers
	head, tail, ok := tt.SplitPrint(400, availH)
	if !ok {
		t.Fatal("SplitPrint declined a flat splittable table")
	}
	ht, ok := head.(*Tree)
	if !ok {
		t.Fatalf("head is %T, want *Tree", head)
	}
	tlt, ok := tail.(*Tree)
	if !ok {
		t.Fatalf("tail is %T, want *Tree", tail)
	}
	if got := ht.Measure(render.Constraints{MaxW: 400}).H; got > availH {
		t.Errorf("head height %d exceeds availH %d", got, availH)
	}
	// Row accounting: head rows + tail rows == all rows, in order.
	headLabels := rowLabels(ht)
	tailLabels := rowLabels(tlt)
	if len(headLabels) == 0 || len(tailLabels) == 0 {
		t.Fatalf("empty half: head %d rows, tail %d rows", len(headLabels), len(tailLabels))
	}
	got := append(headLabels, tailLabels...)
	if len(got) != 50 {
		t.Fatalf("rows across split = %d, want 50", len(got))
	}
	for i := range got {
		if got[i] != "row "+strconv.Itoa(i) {
			t.Fatalf("row %d = %q, want %q", i, got[i], "row "+strconv.Itoa(i))
		}
	}
	// The screen tree is untouched: same rows, same root, same offsets.
	if len(tt.visible) != 50 {
		t.Errorf("screen tree visible rows = %d, want 50 (split must not mutate)", len(tt.visible))
	}
}

// rowLabels flattens a split half's visible row labels.
func rowLabels(tt *Tree) []string {
	out := make([]string, 0, len(tt.visible))
	for _, n := range tt.visible {
		out = append(out, n.Label)
	}
	return out
}

// hierTree builds a HideRoot tree with one expanded subtree followed by
// a solo top-level row: [parent, kid1, kid2, solo].
func hierTree() *Tree {
	hier := NewTree("hier")
	hier.SetColumns([]TreeColumn{{Title: "Name"}})
	hier.HideRoot = true
	hier.SuppressHierarchy = false
	kids := map[RowKey][]Row{
		"parent": {
			{Key: "kid1", Label: "kid1"},
			{Key: "kid2", Label: "kid2"},
		},
	}
	hier.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: "parent", Label: "parent", HasKids: true},
			{Key: "solo", Label: "solo"},
		},
		Key:  func(r Row) RowKey { return r.Key },
		Row:  func(r Row) Row { return r },
		Kids: func(r Row) []Row { return kids[r.Key] },
	})
	expandLive(hier, "parent")
	hier.Refresh()
	hier.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	return hier
}

// expandLive expands the live node with the given key, if collapsed. The
// t-taking expandKey helper can't be used from t-less fixtures.
func expandLive(tt *Tree, key RowKey) {
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == key && !n.Expanded {
			tt.ToggleExpand(n)
			return
		}
	}
}

// TestTreeSplitPrint_Declines: single rows, inseparable subtrees, and
// pre-populated cell widgets stay atomic.
func TestTreeSplitPrint_Declines(t *testing.T) {
	solo := bigTree(1)
	if _, _, ok := solo.SplitPrint(400, 300); ok {
		t.Error("single-row tree must decline")
	}
	// A lone expanded subtree with no top-level row after it cannot
	// split: the only cut would separate parent from child.
	lone := NewTree("lone")
	lone.SetColumns([]TreeColumn{{Title: "Name"}})
	lone.HideRoot = true
	lone.SuppressHierarchy = false
	loneKids := map[RowKey][]Row{
		"parent": {{Key: "child", Label: "child"}},
	}
	lone.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "parent", Label: "parent", HasKids: true}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids:  func(r Row) []Row { return loneKids[r.Key] },
	})
	expandLive(lone, "parent")
	lone.Refresh()
	lone.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	if _, _, ok := lone.SplitPrint(400, 60); ok {
		t.Error("inseparable subtree must decline")
	}
	celled := bigTree(5)
	celled.visible[2].Cells = []core.Widget{NewLabel("c", "x")}
	if _, _, ok := celled.SplitPrint(400, 300); ok {
		t.Error("tree with pre-populated cell widgets must decline")
	}
}

// TestTreeSplitPrint_KeepsSubtreesWhole: the cut lands between top-level
// subtrees — the expanded parent keeps both kids on the head side, the
// solo row opens the tail.
func TestTreeSplitPrint_KeepsSubtreesWhole(t *testing.T) {
	tt := hierTree()
	if len(tt.visible) != 4 {
		t.Fatalf("visible rows = %d, want 4 [parent kid1 kid2 solo]", len(tt.visible))
	}
	// Room for the 3-row subtree plus headers, but not the solo row.
	subtreeH := tt.headerH() + tt.rowYOf(3)
	full := tt.Measure(render.Constraints{MaxW: 400}).H
	if full <= subtreeH {
		t.Fatalf("premise: full height %d must exceed subtree height %d", full, subtreeH)
	}
	head, tail, ok := tt.SplitPrint(400, subtreeH)
	if !ok {
		t.Fatal("SplitPrint declined a separable hierarchy")
	}
	ht := head.(*Tree)
	tlt := tail.(*Tree)
	if got := rowLabels(ht); len(got) != 3 || got[0] != "parent" || got[1] != "kid1" || got[2] != "kid2" {
		t.Errorf("head rows = %v, want [parent kid1 kid2]", got)
	}
	if got := rowLabels(tlt); len(got) != 1 || got[0] != "solo" {
		t.Errorf("tail rows = %v, want [solo]", got)
	}
	if got := ht.Measure(render.Constraints{MaxW: 400}).H; got > subtreeH {
		t.Errorf("head height %d exceeds availH %d", got, subtreeH)
	}
	// Screen tree untouched.
	if len(tt.visible) != 4 {
		t.Errorf("screen visible rows = %d, want 4", len(tt.visible))
	}
}

// TestTreeSplitPrint_PaginatesEndToEnd: a table taller than the sheet
// divides across sheets through the real paginator instead of overflowing
// alone.
func TestTreeSplitPrint_PaginatesEndToEnd(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	full := tt.Measure(render.Constraints{MaxW: 400}).H
	if full <= 200 {
		t.Fatalf("premise: table height %d must exceed one 200px sheet", full)
	}
	spec := print.PageSpec{PageW: 400, PageH: 200, DPI: 96}
	res := print.RenderPages(tt, spec, func(w core.Widget) print.BreakHint {
		return print.BreakHint{} // splittable
	})
	if len(res.Images) < 2 {
		t.Fatalf("pages = %d, want >= 2 (table flows across sheets)", len(res.Images))
	}
	if len(res.Overflow) != 0 {
		t.Errorf("overflow = %+v, want none (split, not overflowed)", res.Overflow)
	}
}
