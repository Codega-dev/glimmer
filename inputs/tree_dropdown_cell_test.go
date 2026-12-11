package inputs

import "testing"

// recordingMutator records UpdateCell commits so a test can assert the value
// (and column) that a widget-driven cell edit committed.
type recordingMutator struct {
	updates []recordedUpdate
}

type recordedUpdate struct {
	node *TreeNode
	col  int
	text string
}

func (m *recordingMutator) InsertRow(cells []string, done func(ok bool)) {
	if done != nil {
		done(true)
	}
}
func (m *recordingMutator) UpdateCell(node *TreeNode, col int, text string) {
	m.updates = append(m.updates, recordedUpdate{node, col, text})
}
func (m *recordingMutator) DeleteRow(node *TreeNode) {}

// dropdownTree builds a one-column source-mode Tree with a recording mutator so
// the dropdown cell has something to commit through, and returns the tree, its
// mutator, and a single field-keyed node.
func dropdownTree(t *testing.T, field, value string) (*Tree, *recordingMutator, *TreeNode) {
	t.Helper()
	tt := NewTree("t")
	rec := &recordingMutator{}
	tt.Mutator = rec
	tt.SetColumns([]TreeColumn{{Title: field, Field: field}})
	node := &TreeNode{Record: map[string]any{field: value}}
	return tt, rec, node
}

// TestDropdownCell_CommitsMachineValue verifies a pick in the in-cell dropdown
// commits the option's machine Value (not its Label) through the active mutator.
func TestDropdownCell_CommitsMachineValue(t *testing.T) {
	tt, rec, node := dropdownTree(t, "severity", "low")
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		return &CellDropdown{
			Options: []ComboOption{{Value: "low", Label: "Low"}, {Value: "high", Label: "High"}},
			Value:   "low",
		}
	}
	w := tt.defaultCellFor(node, 0)
	cb, ok := w.(*ComboBox)
	if !ok {
		t.Fatalf("dropdown cell = %T, want *ComboBox", w)
	}
	cb.commitIndex(1) // pick "High"
	if len(rec.updates) != 1 {
		t.Fatalf("got %d commits, want 1", len(rec.updates))
	}
	if u := rec.updates[0]; u.node != node || u.col != 0 || u.text != "high" {
		t.Errorf("commit = {col:%d text:%q}, want {col:0 text:%q} (machine value, not label)", u.col, u.text, "high")
	}
}

// TestDropdownCell_NoOpOnSameValue verifies re-picking the current value does
// not commit — no redundant mutation / server write.
func TestDropdownCell_NoOpOnSameValue(t *testing.T) {
	tt, rec, node := dropdownTree(t, "severity", "low")
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		return &CellDropdown{
			Options: []ComboOption{{Value: "low", Label: "Low"}, {Value: "high", Label: "High"}},
			Value:   "low",
		}
	}
	cb := tt.defaultCellFor(node, 0).(*ComboBox)
	cb.commitIndex(0) // re-pick "low"
	if len(rec.updates) != 0 {
		t.Errorf("re-picking current value committed %d times, want 0", len(rec.updates))
	}
}

// TestDropdownCell_DisabledRendersLabel verifies a disabled dropdown (options
// still loading) renders a read-only Label showing the current label rather
// than an inert control.
func TestDropdownCell_DisabledRendersLabel(t *testing.T) {
	tt, _, node := dropdownTree(t, "state", "s_detected")
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		return &CellDropdown{Disabled: true, Value: "s_detected", Display: "Detected"}
	}
	w := tt.defaultCellFor(node, 0)
	lbl, ok := w.(*Label)
	if !ok {
		t.Fatalf("disabled dropdown cell = %T, want *Label", w)
	}
	if lbl.Text != "Detected" {
		t.Errorf("disabled dropdown label = %q, want %q", lbl.Text, "Detected")
	}
}

// TestDropdownCell_NoOptionsRendersLabel verifies a dropdown with no options
// (a state with no transitions out, say) renders a read-only Label showing the
// current text rather than a ComboBox that opens empty — a dead control.
func TestDropdownCell_NoOptionsRendersLabel(t *testing.T) {
	t.Run("Display shows", func(t *testing.T) {
		tt, _, node := dropdownTree(t, "state", "s_done")
		tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
			return &CellDropdown{Value: "s_done", Display: "Done"}
		}
		w := tt.defaultCellFor(node, 0)
		lbl, ok := w.(*Label)
		if !ok {
			t.Fatalf("no-options dropdown cell = %T, want *Label", w)
		}
		if lbl.Text != "Done" {
			t.Errorf("no-options dropdown label = %q, want %q", lbl.Text, "Done")
		}
	})
	t.Run("raw Value shows", func(t *testing.T) {
		tt, _, node := dropdownTree(t, "state", "s_done")
		tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
			return &CellDropdown{Value: "s_done"}
		}
		w := tt.defaultCellFor(node, 0)
		lbl, ok := w.(*Label)
		if !ok {
			t.Fatalf("no-options dropdown cell = %T, want *Label", w)
		}
		if lbl.Text != "s_done" {
			t.Errorf("no-options dropdown label = %q, want %q", lbl.Text, "s_done")
		}
	})
}

// TestDropdownCell_EmptyChoiceEditorRendersLabel verifies a declared Choice
// column with no Options renders a read-only Label, not an empty dropdown.
func TestDropdownCell_EmptyChoiceEditorRendersLabel(t *testing.T) {
	tt := NewTree("t")
	tt.Mutator = &recordingMutator{}
	tt.SetColumns([]TreeColumn{{Title: "state", Field: "state", Editor: CellEditor{Kind: EditChoice}}})
	node := &TreeNode{Record: map[string]any{"state": "x"}}
	w := tt.defaultCellFor(node, 0)
	lbl, ok := w.(*Label)
	if !ok {
		t.Fatalf("empty-choice dropdown cell = %T, want *Label", w)
	}
	if lbl.Text != "x" {
		t.Errorf("empty-choice dropdown label = %q, want %q", lbl.Text, "x")
	}
}

// TestDropdownCell_OneOptionStaysComboBox verifies the read-only rule keys on
// no options at all, not on a count below two: one option is a real choice.
func TestDropdownCell_OneOptionStaysComboBox(t *testing.T) {
	tt, _, node := dropdownTree(t, "state", "a")
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		return &CellDropdown{Options: []ComboOption{{Value: "a", Label: "A"}}, Value: "a"}
	}
	w := tt.defaultCellFor(node, 0)
	if _, ok := w.(*ComboBox); !ok {
		t.Fatalf("one-option dropdown cell = %T, want *ComboBox", w)
	}
}

// TestDropdownCell_DisplayWhenValueOffList verifies that when the current value
// is not among the options (options are "legal next choices", e.g. workflow
// transitions), the trigger still shows the current value's Display label.
func TestDropdownCell_DisplayWhenValueOffList(t *testing.T) {
	tt, _, node := dropdownTree(t, "state", "s_detected")
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		return &CellDropdown{
			// options are the transitions OUT of the current state, so the current
			// state id is deliberately absent from them.
			Options: []ComboOption{{Value: "s_confirmed", Label: "Confirm"}, {Value: "s_dismissed", Label: "Dismiss"}},
			Value:   "s_detected",
			Display: "Detected",
		}
	}
	cb, ok := tt.defaultCellFor(node, 0).(*ComboBox)
	if !ok {
		t.Fatalf("dropdown cell = %T, want *ComboBox", cb)
	}
	if cb.Selected != -1 {
		t.Errorf("Selected = %d, want -1 (current value is off-list)", cb.Selected)
	}
	if got := cb.triggerLabel(); got != "Detected" {
		t.Errorf("trigger label = %q, want %q (Display shows current value)", got, "Detected")
	}
	// A pick still commits the chosen transition's target state id.
	cb.commitIndex(0)
	if got := cb.Value(); got != "s_confirmed" {
		t.Errorf("after pick, Value = %q, want s_confirmed", got)
	}
}

// TestInvalidateColumnCells_RebuildsOnlyThatColumn verifies InvalidateColumnCells
// drops one column's cached cells (so async options rebuild it) while leaving
// other columns' cached cells intact.
func TestInvalidateColumnCells_RebuildsOnlyThatColumn(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "A", Field: "a"}, {Title: "B", Field: "b"}})
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "row", Record: map[string]any{"a": "x", "b": "y"}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	node := selNode(t, tt, "row")

	a0 := tt.cellFor(node, 0)
	b0 := tt.cellFor(node, 1)
	if tt.cellFor(node, 0) != a0 || tt.cellFor(node, 1) != b0 {
		t.Fatal("cells should be cached (stable identity) before invalidation")
	}

	tt.InvalidateColumnCells(1)

	if tt.cellFor(node, 0) != a0 {
		t.Error("column 0 cell was rebuilt, want retained")
	}
	if tt.cellFor(node, 1) == b0 {
		t.Error("column 1 cell was retained, want rebuilt")
	}
}
