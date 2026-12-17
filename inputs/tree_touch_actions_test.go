package inputs

import (
	"strconv"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// The touch rule: a finger cannot hover, so a row's actions and its Deletable
// trash show on the SELECTED row instead of the hovered one — while every
// other row still hides them, because showing them all would cost table
// width. See docs/kb/widgets/inputs/tree/index.md "Revealing row actions".
//
// These tests are internal (package inputs) so they can read the per-row
// predicates the rule lives in (rowShowsTrash / rowDeleteRect /
// rowActionsShown / shownActionRows). A headless render needs a theme, and
// themes.Light() cannot be imported here — themes imports inputs — so the
// render test installs cellTemplateTheme, the same hand-built themed
// environment the sibling internal tree tests use (chat_test.go records the
// same cycle).

// touchTree builds a Deletable Table with two data columns and the three
// action columns every touch test folds (actionLabels), laid out 640 wide
// under mode. It is themed, refreshed and laid out; the caller selects and
// re-layouts to exercise a reveal. The rows DeleteNode reports back are
// appended to t.deleted.
func touchTree(t *testing.T, mode ActionsRevealMode, rows int) (*Tree, *[]*TreeNode) {
	t.Helper()
	deleted := new([]*TreeNode)
	cellTemplateTheme(t)
	tt := NewTree("touch")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	tt.ActionsReveal = mode
	cols := []TreeColumn{
		{Title: "Name", Field: "name", Sizing: ColumnStretch},
		{Title: "State", Field: "state", Sizing: ColumnContent},
	}
	for _, l := range actionLabels {
		cols = append(cols, TreeColumn{Title: l, CellType: "action", Sizing: ColumnFixed, Width: 72})
	}
	tt.SetColumns(cols)
	tt.Designer.CellFromType = func(n *TreeNode, col int, typeName string) core.Widget {
		b := NewButton(tt.cellID(n, col), actionLabels[col-2])
		b.SubscribeClicked(func() { tt.FireRowAction(col, n) })
		return b
	}
	items := make([]Row, rows)
	for i := range items {
		name := "row" + strconv.Itoa(i)
		items[i] = Row{Key: RowKey(name), Label: name,
			Texts:  []string{name, "open"},
			Record: map[string]any{"name": name, "state": "open"}}
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	// A source-backed Tree never detaches a row itself: DeleteNode asks the
	// backend, and the RowsChanged subscriber is that backend. Recording the
	// deletes here is how a tap test sees its row leave.
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			*deleted = append(*deleted, ev.Node)
		}
	})
	tt.SetActionsReveal(mode)
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 240})
	return tt, deleted
}

// noHover makes core.HoverAvailable report false for the rest of the test:
// the way a touch pointer reads. Saved and restored with t.Cleanup, the
// discipline every replaced seam follows (core.HoverReporter's own contract).
func noHover(t *testing.T) {
	t.Helper()
	prev := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prev })
}

// TestTreeActionsShowOnSelectedRowWithoutHover: under ActionsRevealOnHover
// with hover unavailable and no hot row, the selected row's action widgets
// are laid out with non-empty bounds and draw ink inside them on a CPU
// render; an unselected row's are not shown at all.
func TestTreeActionsShowOnSelectedRowWithoutHover(t *testing.T) {
	noHover(t)
	tt, _ := touchTree(t, ActionsRevealOnHover, 3)
	nodes := tt.VisibleNodes()
	if len(nodes) != 3 {
		t.Fatalf("visible rows = %d, want 3", len(nodes))
	}
	if tt.hot != nil {
		t.Fatal("premise: no row may be hot — a finger cannot hover")
	}
	if core.HoverAvailable() {
		t.Fatal("premise: hover must read as unavailable")
	}

	tt.Select(nodes[1])
	tt.Layout(tt.Bounds())

	// Only the selected row's group is shown.
	shown := tt.shownActionRows()
	if len(shown) != 1 || shown[0] != nodes[1] {
		t.Fatalf("shownActionRows = %v, want only the selected row %v", shown, nodes[1])
	}
	if !tt.rowActionsShown(nodes[1]) {
		t.Error("the selected row's actions are not shown")
	}
	for _, row := range []int{0, 2} {
		if tt.rowActionsShown(nodes[row]) {
			t.Errorf("unselected row %d's actions are shown without hover", row)
		}
		if got := tt.layoutRowActions(nodes[row]); !got.IsEmpty() {
			t.Errorf("unselected row %d got a non-empty floating group %+v", row, got)
		}
		// Hidden means no controls: a hidden row's actions must not keep a
		// tap target (the "no dead controls" rule). A full re-layout is the
		// path that clears them, so the tree is laid out again and checked.
		tt.Layout(tt.Bounds())
		for i, w := range tt.rowActionGroup(nodes[row]) {
			if b := w.Bounds(); !b.IsEmpty() {
				t.Errorf("hidden row %d's action %d kept bounds %+v", row, i, b)
			}
		}
	}

	// The selected row's group: three action buttons + the trash, each laid
	// out with non-empty bounds inside the group rect.
	group := tt.layoutRowActions(nodes[1])
	if group.IsEmpty() {
		t.Fatal("the selected row's floating group has no rect")
	}
	members := tt.rowActionGroup(nodes[1])
	if len(members) != len(actionLabels)+1 {
		t.Fatalf("group has %d widgets, want %d (three actions + the trash)", len(members), len(actionLabels)+1)
	}
	for i, w := range members {
		b := w.Bounds()
		if b.IsEmpty() {
			t.Fatalf("group widget %d has empty bounds", i)
		}
		if !rectInside(b, group) {
			t.Errorf("group widget %d bounds %+v not inside the group %+v", i, b, group)
		}
	}

	// A CPU render under a theme paints ink inside every shown widget.
	surf := canvas.NewCPUSurface(tt.Bounds().Right(), tt.Bounds().Bottom())
	tt.Draw(surf)
	for i, w := range members {
		if !surfaceHasInk(surf, w.Bounds()) {
			t.Errorf("group widget %d painted nothing inside %+v", i, w.Bounds())
		}
	}
	testutil.AssertBoundsContainment(t, tt)
}

// TestTreeTrashOnSelectedRowWithoutHover: a Deletable Tree under
// ActionsRevealAlways with hover unavailable returns a non-empty
// rowDeleteRect for the selected row and an empty one for an unselected row.
func TestTreeTrashOnSelectedRowWithoutHover(t *testing.T) {
	noHover(t)
	tt, _ := touchTree(t, ActionsRevealAlways, 3)
	nodes := tt.VisibleNodes()

	// Nothing selected: no row shows its trash.
	for row := range nodes {
		if got := tt.rowDeleteRect(row); !got.IsEmpty() {
			t.Errorf("unselected row %d has trash slot %+v, want empty", row, got)
		}
	}

	tt.Select(nodes[1])
	tt.Layout(tt.Bounds())

	slot := tt.rowDeleteRect(1)
	if slot.IsEmpty() {
		t.Fatal("the selected row has no trash slot without hover")
	}
	if slot.X < tt.Bounds().X || slot.Right() > tt.Bounds().Right()-tt.gutterW() {
		t.Errorf("trash slot %+v is not inside the row viewport %+v", slot, tt.Bounds())
	}
	// The unselected rows still own no slot.
	for _, row := range []int{0, 2} {
		if got := tt.rowDeleteRect(row); !got.IsEmpty() {
			t.Errorf("unselected row %d gained a trash slot %+v once row 1 was selected", row, got)
		}
	}
	// The button is laid out inside the slot, so a tap has a target.
	b := tt.deleteBtnFor(nodes[1]).Bounds()
	if b.IsEmpty() || !rectInside(b, slot) {
		t.Errorf("trash button %+v not inside its slot %+v", b, slot)
	}
}

// TestTreeTrashTapDeletesSelectedRowWithoutHover: with hover unavailable the
// trash is not only drawn on the selected row — Tree.Children exposes it and
// layoutDeleteBtn lays it out, so a tap on it deletes that row.
func TestTreeTrashTapDeletesSelectedRowWithoutHover(t *testing.T) {
	noHover(t)
	tt, deleted := touchTree(t, ActionsRevealAlways, 3)
	nodes := tt.VisibleNodes()
	tt.Select(nodes[1])
	tt.Layout(tt.Bounds())

	btn := tt.deleteBtnFor(nodes[1])
	if childIndex(tt, core.Widget(btn)) < 0 {
		t.Fatal("the selected row's trash is not a child, so a tap cannot reach it")
	}
	slot := tt.rowDeleteRect(1)
	if bb := btn.Bounds(); bb.IsEmpty() || !rectInside(bb, slot) {
		t.Fatalf("trash button %+v not laid out inside its slot %+v", bb, slot)
	}

	tapAt(t, tt, render.Point{X: slot.X + slot.W/2, Y: slot.Y + slot.H/2})

	// The source stays whole (removing the row is the backend's job), so the
	// tap is seen in the delete the button fired, and in the tree no longer
	// offering that row a trash.
	if len(*deleted) != 1 || (*deleted)[0] != nodes[1] {
		t.Fatalf("trash taps deleted %v, want exactly the selected row %v", *deleted, nodes[1])
	}
}

// TestTreeTapOnHiddenTrashDeletesNothingWithoutHover: with hover unavailable
// under ActionsRevealAlways, the trailing slot of an UNSELECTED row holds no
// trash. A tap there deletes nothing — it only selects the row, as a tap
// anywhere else on it does — even though the row ends up hot (a press lands
// on it, and hover would have made it hot): under no hover a hot row is a
// phantom, so hotness alone reveals no trash.
func TestTreeTapOnHiddenTrashDeletesNothingWithoutHover(t *testing.T) {
	noHover(t)
	tt, deleted := touchTree(t, ActionsRevealAlways, 3)
	nodes := tt.VisibleNodes()
	tt.Select(nodes[0])
	tt.Layout(tt.Bounds())

	target := nodes[2]
	// The unselected row shows no trash and exposes no trash button before the
	// tap, even after a pointer move makes it the hot row.
	if got := tt.rowDeleteRect(2); !got.IsEmpty() {
		t.Fatalf("the unselected row 2 already shows a trash slot %+v", got)
	}
	hoverRow(tt, 2) // a pointer rests over the row: it is now hot
	if tt.hot != target {
		t.Fatalf("premise: hovering row 2 did not make it hot (hot=%v)", tt.hot)
	}
	if got := tt.rowDeleteRect(2); !got.IsEmpty() {
		t.Fatalf("a hot-but-unselected row shows a trash slot %+v under no hover", got)
	}
	if childIndex(tt, core.Widget(tt.deleteBtnFor(target))) >= 0 {
		t.Error("the unselected row's trash is a child before the tap")
	}

	slot := tt.trashSlotRect(2)
	tapAt(t, tt, render.Point{X: slot.X + slot.W/2, Y: slot.Y + slot.H/2})

	if len(*deleted) != 0 {
		t.Fatalf("the tap on an unselected row's trash slot deleted %v, want nothing", *deleted)
	}
	if !tt.IsSelected(target) {
		t.Error("the tap on the unselected row's trailing slot did not select it")
	}
	if tt.IsSelected(nodes[0]) {
		t.Error("the tap cleared the previously selected row (single selection)")
	}
}

// tapAt sends one press-and-release at p through a fresh dispatcher made
// active, the way a click arrives: the Tree hit-tests its children
// last-to-first, so a widget laid out at p wins over the row behind it.
func tapAt(t *testing.T, tt *Tree, p render.Point) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint(p), core.Modifiers(0), time.Now())
}
