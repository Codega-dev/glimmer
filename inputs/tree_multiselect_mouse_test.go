package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// multiKindTree builds a static six-row Multi tree mixing selectable and
// non-selectable rows: a normal, b Disabled, c Subheader, d Separator
// (deliberately NOT Disabled, so the range skip cannot hide behind the
// Disabled guard), e/f normal.
func multiKindTree(t *testing.T) (*Tree, map[string]*TreeNode) {
	t.Helper()
	tt := NewTree("m")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	byLabel := map[string]*TreeNode{}
	mk := func(label string, mod func(*TreeNode)) *TreeNode {
		n := &TreeNode{Label: label, Expanded: true}
		if mod != nil {
			mod(n)
		}
		byLabel[label] = n
		return n
	}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		mk("a", nil),
		mk("b", func(n *TreeNode) { n.Disabled = true }),
		mk("c", func(n *TreeNode) { n.IsSubheader = true }),
		mk("d", func(n *TreeNode) { n.IsSeparator = true }),
		mk("e", nil),
		mk("f", nil),
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	return tt, byLabel
}

func selectedLabels(tt *Tree) []string {
	out := []string{}
	for _, n := range tt.SelectedNodes() {
		out = append(out, n.Label)
	}
	return out
}

func multiEqualLabels(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func anchorLabel(tt *Tree) string {
	if tt.anchor == nil {
		return "<nil>"
	}
	return tt.anchor.Label
}

// TestMultiMouse_PlainClickSelectsOnlyAndAnchors: Click a row body selects
// only that row; anchor = row.
func TestMultiMouse_PlainClickSelectsOnlyAndAnchors(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.Select(rows["a"])
	tt.Select(rows["f"])
	tt.selectNode(rows["e"], 0)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"e"}) {
		t.Fatalf("plain click: selected = %v, want [e]", got)
	}
	if got := anchorLabel(tt); got != "e" {
		t.Fatalf("plain click: anchor = %q, want e", got)
	}
}

// TestMultiMouse_PrimaryClickToggles: Primary+click toggles the row,
// keeping the others; anchor = row. Both Ctrl and Cmd (Meta) are Primary.
func TestMultiMouse_PrimaryClickToggles(t *testing.T) {
	gridTheme(t)
	for _, mods := range []core.Modifiers{core.ModCtrl, core.ModMeta} {
		restore := core.SetPlatformForTest(core.PlatformOther)
		if mods == core.ModMeta {
			restore()
			restore = core.SetPlatformForTest(core.PlatformMac)
		}
		defer restore()
		tt, rows := multiKindTree(t)
		tt.Select(rows["a"])
		tt.selectNode(rows["e"], mods)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
			t.Fatalf("primary+click unselected (mods=%v): selected = %v, want [a e]", mods, got)
		}
		if got := anchorLabel(tt); got != "e" {
			t.Fatalf("primary+click (mods=%v): anchor = %q, want e", mods, got)
		}
		tt.selectNode(rows["e"], mods)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
			t.Fatalf("primary+click selected (mods=%v): selected = %v, want [a]", mods, got)
		}
		if got := anchorLabel(tt); got != "e" {
			t.Fatalf("primary+click deselect (mods=%v): anchor = %q, want e", mods, got)
		}
	}
}

// TestMultiMouse_ShiftClickReplacesRange: Shift+click replaces the
// selection with the anchor..row range, skipping non-selectable rows.
// The anchor does not move.
func TestMultiMouse_ShiftClickReplacesRange(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.selectNode(rows["a"], 0) // anchor = a
	tt.selectNode(rows["f"], core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
		t.Fatalf("shift+click: selected = %v, want [a e f] (b/c/d skipped)", got)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("shift+click: anchor = %q, want a (range grows from it)", got)
	}
	// A second Shift+click regrows from the same anchor.
	tt.selectNode(rows["e"], core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("second shift+click: selected = %v, want [a e]", got)
	}
}

// TestMultiMouse_PrimaryShiftClickAddsRange: Primary+Shift+click adds the
// anchor..row range to the selection.
func TestMultiMouse_PrimaryShiftClickAddsRange(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.selectNode(rows["a"], 0) // sel={a}, anchor=a
	tt.selectNode(rows["a"], core.ModCtrl|core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("primary+shift on the anchor: selected = %v, want [a]", got)
	}
	tt.selectNode(rows["e"], core.ModCtrl|core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("primary+shift+click: selected = %v, want [a e]", got)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("primary+shift+click: anchor = %q, want a", got)
	}
}

// TestMultiMouse_ShiftWithoutAnchorFallsBack: Shift+click with no usable
// anchor behaves as the same click without Shift.
func TestMultiMouse_ShiftWithoutAnchorFallsBack(t *testing.T) {
	gridTheme(t)
	t.Run("shift", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.selectNode(rows["e"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"e"}) {
			t.Fatalf("shift with no anchor: selected = %v, want [e]", got)
		}
		if got := anchorLabel(tt); got != "e" {
			t.Fatalf("shift with no anchor: anchor = %q, want e", got)
		}
	})
	t.Run("primary+shift", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.selectNode(rows["e"], core.ModCtrl|core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"e"}) {
			t.Fatalf("primary+shift with no anchor: selected = %v, want [e]", got)
		}
	})
	t.Run("stale anchor", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.selectNode(rows["a"], 0)
		// Removing the anchor row leaves Shift with nowhere to grow from.
		tt.DeleteNode(rows["a"])
		tt.selectNode(rows["f"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"f"}) {
			t.Fatalf("shift with stale anchor: selected = %v, want [f]", got)
		}
	})
}

// TestMultiMouse_RangeSkipsUnselectable is the regression test for the old
// range loop, which selected every row between the endpoints — including
// subheaders, separators, disabled rows and loading sentinels.
func TestMultiMouse_RangeSkipsUnselectable(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.selectNode(rows["a"], 0)
	tt.selectNode(rows["f"], core.ModShift)
	for _, label := range []string{"b", "c", "d"} {
		if tt.IsSelected(rows[label]) {
			t.Errorf("range selected non-selectable row %q", label)
		}
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
		t.Errorf("range: selected = %v, want [a e f]", got)
	}
}

// TestMultiMouse_SingleModeIgnoresModifiers: Single keeps today's
// behaviour — any click (including Primary+click) selects the row.
func TestMultiMouse_SingleModeIgnoresModifiers(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.Selection = SelectionSingle
	tt.selectNode(rows["a"], core.ModCtrl)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("single primary+click: selected = %v, want [a]", got)
	}
	tt.selectNode(rows["f"], core.ModCtrl|core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"f"}) {
		t.Fatalf("single primary+shift+click: selected = %v, want [f]", got)
	}
}

// TestMultiMouse_NoneModeIgnoresClicks: SelectionNone never selects.
func TestMultiMouse_NoneModeIgnoresClicks(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.Selection = SelectionNone
	tt.selectNode(rows["a"], 0)
	tt.selectNode(rows["e"], core.ModCtrl)
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Fatalf("none mode: %d rows selected, want 0", got)
	}
}

// TestMultiMouse_ClickingUnselectableIsNoOp: clicking a subheader,
// separator, disabled row or sentinel changes nothing and moves no anchor.
func TestMultiMouse_ClickingUnselectableIsNoOp(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.selectNode(rows["a"], 0)
	for _, label := range []string{"b", "c", "d"} {
		tt.selectNode(rows[label], 0)
		tt.selectNode(rows[label], core.ModCtrl)
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("clicking unselectable rows changed selection to %v, want [a]", got)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("clicking unselectable rows moved anchor to %q, want a", got)
	}
}

// TestMultiMouse_PublishesOncePerGesture: a Shift range is one gesture —
// one publish, as selectNode has always done.
func TestMultiMouse_PublishesOncePerGesture(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	events := 0
	tt.SubscribeSelectionChanged(func(*TreeNode) { events++ })
	tt.selectNode(rows["a"], 0)
	tt.selectNode(rows["f"], core.ModShift)
	if events != 2 {
		t.Fatalf("two gestures published %d events, want 2", events)
	}
}

// TestMultiMouse_CheckboxClickToggles: Click a row checkbox toggles that
// row, keeping the others; anchor = row.
func TestMultiMouse_CheckboxClickToggles(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.SelectionStyle = SelectionCheckbox
	tt.checkboxClick(rows["a"], 0)
	tt.checkboxClick(rows["e"], 0)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("checkbox clicks: selected = %v, want [a e]", got)
	}
	if got := anchorLabel(tt); got != "e" {
		t.Fatalf("checkbox click: anchor = %q, want e", got)
	}
	tt.checkboxClick(rows["e"], 0)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("checkbox re-click: selected = %v, want [a]", got)
	}
	if got := anchorLabel(tt); got != "e" {
		t.Fatalf("checkbox deselect: anchor = %q, want e", got)
	}
}

// TestMultiMouse_CheckboxShiftRange: Shift+click on a checkbox gives every
// selectable row in the anchor..row range the clicked box's new state,
// without touching rows outside the range (Gmail); anchor = row.
func TestMultiMouse_CheckboxShiftRange(t *testing.T) {
	gridTheme(t)
	t.Run("check", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.SelectionStyle = SelectionCheckbox
		tt.checkboxClick(rows["a"], 0) // anchor = a
		tt.checkboxClick(rows["e"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
			t.Fatalf("checkbox shift: selected = %v, want [a e]", got)
		}
		if got := anchorLabel(tt); got != "e" {
			t.Fatalf("checkbox shift: anchor = %q, want e", got)
		}
	})
	t.Run("uncheck clears range, outside untouched", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.SelectionStyle = SelectionCheckbox
		// Anchor e with a and f selected: Primary+Shift ranges add without
		// moving the anchor.
		tt.selectNode(rows["e"], 0)
		tt.selectNode(rows["a"], core.ModCtrl|core.ModShift)
		tt.selectNode(rows["f"], core.ModCtrl|core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
			t.Fatalf("setup: selected = %v, want [a e f]", got)
		}
		// Shift+click the selected row a: its new state is unchecked, so
		// the e..a range clears while f outside the range keeps its state.
		tt.checkboxClick(rows["a"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"f"}) {
			t.Fatalf("checkbox shift-off: selected = %v, want [f]", got)
		}
		if got := anchorLabel(tt); got != "a" {
			t.Errorf("checkbox shift: anchor = %q, want a", got)
		}
	})
	t.Run("check sets range, outside untouched", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.SelectionStyle = SelectionCheckbox
		tt.selectNode(rows["e"], 0) // sel={e}, anchor=e
		// Primary+Shift adds the e..f range without moving the anchor.
		tt.selectNode(rows["f"], core.ModCtrl|core.ModShift) // sel={e,f}
		// Shift+click the unselected row a: its new state is checked, so
		// the e..a range checks while f outside the range keeps its state.
		tt.checkboxClick(rows["a"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
			t.Fatalf("checkbox shift: selected = %v, want [a e f]", got)
		}
		if got := anchorLabel(tt); got != "a" {
			t.Errorf("checkbox shift: anchor = %q, want a", got)
		}
	})
	t.Run("no anchor falls back to toggle", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.SelectionStyle = SelectionCheckbox
		tt.checkboxClick(rows["e"], core.ModShift)
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"e"}) {
			t.Fatalf("checkbox shift with no anchor: selected = %v, want [e]", got)
		}
	})
}

// TestMultiMouse_CheckboxShiftViaWidget: a Shift press landing on the
// composed per-row Checkbox itself takes the range path (the interceptor
// in selectionCheckboxFor), not the single-row mirror.
func TestMultiMouse_CheckboxShiftViaWidget(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	tt.Selection = SelectionMulti
	tt.SelectionStyle = SelectionCheckbox
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	tt.checkboxClick(rows["a"], 0) // anchor = a
	cb := tt.selectionCheckboxFor(rows["e"])
	b := cb.Bounds()
	ev := &core.MouseEvent{
		Button:    core.MouseButtonLeft,
		Pos:       render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2},
		Modifiers: core.ModShift,
	}
	cb.Base().OnMouseDown(ev)
	if !ev.Handled {
		t.Fatal("shift+click on the row checkbox was not consumed")
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("widget shift+click: selected = %v, want [a e]", got)
	}
}

// TestMultiMouse_CheckboxClickTogglesListShift: in a checkboxClickToggles
// list a Shift body-click behaves as Shift+click on a checkbox.
func TestMultiMouse_CheckboxClickTogglesListShift(t *testing.T) {
	gridTheme(t)
	tt, src, keys := selSourceTree(t, SelectionMulti)
	_ = src
	tt.checkboxClickToggles = true
	nodes := tt.VisibleNodes()
	if len(nodes) != 4 {
		t.Fatalf("fixture rows = %d, want 4", len(nodes))
	}
	byKey := map[RowKey]*TreeNode{}
	for _, n := range nodes {
		byKey[tt.RowKeyOf(n)] = n
	}
	_ = keys
	// Plain body click toggles, keeping the others.
	tt.OnMouseDown(mouseAt(tt, 0))
	if got := len(tt.SelectedNodes()); got != 1 {
		t.Fatalf("body click: %d selected, want 1", got)
	}
	tt.OnMouseDown(mouseAt(tt, 2))
	if got := len(tt.SelectedNodes()); got != 2 {
		t.Fatalf("second body click: %d selected, want 2", got)
	}
	// Shift body-click extends the Gmail range from the anchor.
	tt.ClearSelection()
	tt.OnMouseDown(mouseAt(tt, 0)) // anchor = row 0
	down := mouseAt(tt, 3)
	down.Modifiers = core.ModShift
	tt.OnMouseDown(down)
	if got := len(tt.SelectedNodes()); got != 4 {
		t.Fatalf("shift body click: %d selected, want 4 (rows 0..3)", got)
	}
}

// TestMultiMouse_SentinelSkipped covers source loading sentinels: the old
// range loop selected whatever pointer sat in the range, including the
// skeleton placeholders for rows that have not arrived yet.
func TestMultiMouse_SentinelSkipped(t *testing.T) {
	gridTheme(t)
	src := &streamSource{page0: []Row{
		{Key: "a", Label: "a"},
		{Key: "b", Label: "b"},
		{Key: "c", Label: "c"},
		{Key: "d", Label: "d"},
	}}
	tt := NewTree("m-src")
	tt.Selection = SelectionMulti
	tt.SetSource(src)
	visible := tt.VisibleNodes()
	if len(visible) != 5 {
		t.Fatalf("fixture rows = %d, want 4 loaded + 1 sentinel", len(visible))
	}
	sentinel := visible[4]
	if !tt.isSourceSentinel(sentinel) {
		t.Fatal("fixture row 4 should be a loading sentinel")
	}
	// Clicking the sentinel itself is a no-op, even with Primary.
	tt.selectNode(sentinel, 0)
	tt.selectNode(sentinel, core.ModCtrl)
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Fatalf("sentinel click selected %d rows, want 0", got)
	}
	// A range ending on a loaded row never absorbs the sentinel.
	tt.selectNode(visible[0], 0)
	tt.selectNode(visible[3], core.ModShift)
	if tt.IsSelected(sentinel) {
		t.Error("shift range absorbed the loading sentinel")
	}
	if got := len(tt.SelectedNodes()); got != 4 {
		t.Errorf("shift range: %d selected, want the 4 loaded rows", got)
	}
	if got := tt.SelectionCount(); got != len(tt.SelectedNodes()) {
		t.Errorf("SelectionCount() = %d, want len(SelectedNodes()) = %d", got, len(tt.SelectedNodes()))
	}
}
