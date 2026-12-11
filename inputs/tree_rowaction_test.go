package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// TestFireRowAction_PublishesAndRecordsKey verifies FireRowAction publishes a
// RowActionEvent carrying the column and row snapshot and records the row as
// the ActionRowKey (the data-flow half a record binding reads).
func TestFireRowAction_PublishesAndRecordsKey(t *testing.T) {
	tt := NewTree("t")
	src := &SliceSource[string]{
		Items: []string{"a", "b"},
		Cols:  []TreeColumn{{Title: "Name"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s, Texts: []string{s}} },
	}
	tt.SetSource(src)
	tt.Update()

	var target *TreeNode
	for _, n := range tt.visible {
		if tt.RowKeyOf(n) == "b" {
			target = n
			break
		}
	}
	if target == nil {
		t.Fatal("row b did not page in")
	}

	var got RowActionEvent
	fired := 0
	tt.SubscribeRowAction(func(ev RowActionEvent) { got = ev; fired++ })

	tt.FireRowAction(2, target)

	if fired != 1 {
		t.Fatalf("RowAction fired %d times, want 1", fired)
	}
	if got.Col != 2 {
		t.Errorf("RowActionEvent.Col = %d, want 2", got.Col)
	}
	if got.Row.Node != target || got.Row.Key != "b" {
		t.Errorf("RowActionEvent.Row = {key:%q node:%v}, want {key:b, target}", got.Row.Key, got.Row.Node)
	}
	if tt.ActionRowKey() != "b" {
		t.Errorf("ActionRowKey() = %q, want b", tt.ActionRowKey())
	}

	// A nil node is a no-op (no publish, key unchanged).
	tt.FireRowAction(0, nil)
	if fired != 1 {
		t.Errorf("FireRowAction(nil) published, want no-op")
	}
}

// TestDeleteRow_DropsPayloadNode verifies the wireable DeleteRow(RowActivated)
// removes the payload's node — the pass-through wire an action column uses to
// delete its own row.
func TestDeleteRow_DropsPayloadNode(t *testing.T) {
	tt := NewTree("t")
	child := &TreeNode{Label: "leaf"}
	// DeleteRow detaches from the static graph;
	// sourced rows leave through the backend (ChangeRemove). This pins the
	// static detach contract until the engine goes.
	tt.SetRoot(&TreeNode{Label: "root", Children: []*TreeNode{child}})
	tt.Refresh()

	tt.DeleteRow(RowActivated{Node: child})

	if len(tt.root.Children) != 0 {
		t.Errorf("DeleteRow left %d children, want 0", len(tt.root.Children))
	}
	// A nil-Node payload is a no-op (no panic, nothing removed).
	tt.DeleteRow(RowActivated{})
}

// TestChipCellDoesNotConsumeRowClick is the regression for the intermittent
// wizard drag: a decorative badge Chip embeds *Button and would otherwise
// inherit its unconditional ConsumesCellClick=true, so a press on the badge
// column refused to arm the whole-row drag (only the field-name column worked,
// which read as "drag works sometimes"). A non-interactive chip must NOT consume
// the cell click; a Clickable / Deletable one still does.
func TestChipCellDoesNotConsumeRowClick(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Field", Sizing: ColumnFixed, Width: 120}, {Title: "Type", Sizing: ColumnFixed, Width: 56}})
	badge := NewChip("badge", "rel") // decorative: neither Clickable nor Deletable
	node := &TreeNode{Label: "stateId", Cells: []core.Widget{NewLabel("f", "stateId"), badge}}
	// No tree attach needed: cellConsumesClick reads the node's own cells.
	tt.Refresh()

	if tt.cellConsumesClick(node, 1) {
		t.Error("a decorative badge chip must not consume the row click — it blocks the whole-row drag")
	}
	badge.Clickable = true
	if !tt.cellConsumesClick(node, 1) {
		t.Error("a Clickable chip should own its cell click")
	}
	badge.Clickable, badge.Deletable = false, true
	if !tt.cellConsumesClick(node, 1) {
		t.Error("a Deletable chip should own its cell click")
	}
}

// TestActionButtonClick_FiresRowActionNotSelection is the cross-component
// regression: a Button placed in an action column (via CellFromType) receives
// the click and fires RowAction, and because the button handles the event it
// does NOT bubble to the Tree and select the row.
func TestActionButtonClick_FiresRowActionNotSelection(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 120}, {Title: "Actions", Sizing: ColumnFixed, Width: 100, CellType: "Button", Field: ""}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true

	var actioned *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; actioned = &e })

	node := Row{Key: "Ada", Label: "Ada", Texts: []string{"Ada", ""}}
	tt.Designer.CellFromType = func(n *TreeNode, col int, typeName string) core.Widget {
		b := NewButton(tt.cellID(n, col), "Go")
		b.SubscribeClicked(func() { tt.FireRowAction(col, n) })
		return b
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{node},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 220, H: 200})
	tt.Layout(tt.Bounds())

	live := selNode(t, tt, "Ada")
	btn := tt.cellFor(live, 1)
	bb := btn.Bounds()
	if bb.W <= 0 || bb.H <= 0 {
		t.Fatalf("button cell bounds empty after layout: %+v", bb)
	}
	pt := render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}
	d.SimulateClick(tt, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())

	if actioned == nil {
		t.Fatal("RowAction did not fire on action-button click")
	}
	if actioned.Col != 1 || actioned.Row.Node != live {
		t.Errorf("RowAction = {col:%d node:%v}, want {col:1 node:Ada}", actioned.Col, actioned.Row.Node)
	}
	if tt.SelectionCount() != 0 {
		t.Errorf("action-button click selected %d rows, want 0 (button handled the click)", tt.SelectionCount())
	}
}
