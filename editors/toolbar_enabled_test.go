package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

// btnForLabel returns the toolbar button built for the command with the
// given label, or nil if absent.
func btnForLabel(t *EditorToolbar, label string) *inputs.Button {
	for i, c := range t.cmds {
		if c.Label == label {
			ib, _ := t.btns[i].(*inputs.Button)
			return ib
		}
	}
	return nil
}

// TestToolbar_ActionButtonsDisabledUntilUsable is the regression for "Save /
// Undo / Redo jump straight to the active (emphasised) style." They are
// action commands, not toggles: unusable → disabled (greyed, unclickable),
// usable → the normal enabled style — never the tonal/selected treatment.
func TestToolbar_ActionButtonsDisabledUntilUsable(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()
	e.OnSave = func(string, string) {} // surface the Save button
	tb := NewEditorToolbar(e)

	save := btnForLabel(tb, "Save")
	undo := btnForLabel(tb, "Undo")
	redo := btnForLabel(tb, "Redo")
	if save == nil || undo == nil || redo == nil {
		t.Fatal("Save/Undo/Redo buttons not built")
	}

	// Fresh doc: nothing to save, undo, or redo → all disabled.
	if save.Enabled || undo.Enabled || redo.Enabled {
		t.Fatalf("initial enabled = save:%v undo:%v redo:%v, want all false",
			save.Enabled, undo.Enabled, redo.Enabled)
	}

	// Type something: the doc is now dirty and has undo history.
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "X")
	tb.Update()
	if !save.Enabled {
		t.Error("Save should enable once the doc is dirty")
	}
	if !undo.Enabled {
		t.Error("Undo should enable once there's history")
	}
	if redo.Enabled {
		t.Error("Redo should stay disabled until an undo creates a redo")
	}

	// Undo: redo becomes available.
	e.Undo()
	tb.Update()
	if !redo.Enabled {
		t.Error("Redo should enable after an undo")
	}
}
