package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

// A radio bound to a data.Strings takes its labels from the source and rebuilds
// when the source changes — the "widgets observe shared data, don't own it"
// primitive.
func TestSelectableList_SourceDrivesOptions(t *testing.T) {
	src := data.NewStrings("Bugs", "Features", "Chores")
	r := NewRadioButton("r", nil)
	r.SetSource(src)

	if got := r.Options; len(got) != 3 || got[0] != "Bugs" || got[2] != "Chores" {
		t.Fatalf("bound options = %v, want [Bugs Features Chores]", got)
	}
	// A source edit reactively rebuilds the option list.
	src.Append("Docs")
	if len(r.Options) != 4 || r.Options[3] != "Docs" {
		t.Fatalf("after Append, options = %v, want …Docs", r.Options)
	}
}

// Two widgets bound to the SAME source stay identical with no copy — the shared
// list has one owner (the source), and both observe it.
func TestSelectableList_TwoWidgetsShareOneSource(t *testing.T) {
	src := data.NewStrings("A", "B")
	r1 := NewRadioButton("r1", nil)
	r2 := NewRadioButton("r2", nil)
	r1.SetSource(src)
	r2.SetSource(src)

	src.Insert(0, "Z")
	for _, r := range []*SelectableList{r1.SelectableList, r2.SelectableList} {
		if len(r.Options) != 3 || r.Options[0] != "Z" {
			t.Fatalf("shared option list not mirrored: %v", r.Options)
		}
	}
}

// Selection is widget state, preserved across a source rebuild by matching the
// label — so the user's choice survives an insert that shifts indices.
func TestSelectableList_SelectionPreservedByLabelAcrossRebuild(t *testing.T) {
	src := data.NewStrings("Low", "Medium", "High")
	r := NewRadioButton("r", nil)
	r.SetSource(src)
	r.Selected = map[int]bool{2: true} // High
	r.SelectedIndex = 2

	src.Insert(0, "None") // indices shift: High moves 2→3
	if r.SelectedIndex != 3 || r.Options[3] != "High" {
		t.Fatalf("selection didn't track label: idx=%d options=%v", r.SelectedIndex, r.Options)
	}
}

// When the selected label is removed, a RequireSelection radio re-clamps to the
// first option rather than sitting empty.
func TestSelectableList_RequireSelectionReclampsWhenLabelGone(t *testing.T) {
	src := data.NewStrings("Left", "Center", "Right")
	r := NewRadioButton("r", nil) // NewRadioButton sets RequireSelection
	r.SetSource(src)
	r.Selected = map[int]bool{1: true} // Center
	r.SelectedIndex = 1

	src.Remove(1) // drop Center
	if r.SelectedIndex != 0 || !r.Selected[0] {
		t.Fatalf("RequireSelection radio should reclamp to first: idx=%d selected=%v", r.SelectedIndex, r.Selected)
	}
}

// Detaching the source (nil) drops the subscription: later source edits no
// longer touch the widget.
func TestSelectableList_DetachStopsUpdates(t *testing.T) {
	src := data.NewStrings("a", "b")
	r := NewRadioButton("r", nil)
	r.SetSource(src)
	r.SetSource(nil)
	src.Append("c")
	if len(r.Options) != 2 {
		t.Fatalf("detached widget still updated: %v", r.Options)
	}
}
