package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

func stepTestSource(labels ...string) *data.StringsRows {
	return data.NewStringsRows(data.NewStrings(labels...))
}

// TestStepper_SetSourcePopulates checks the outer binding: one step per
// source row, label from the row, stable non-empty keys.
func TestStepper_SetSourcePopulates(t *testing.T) {
	s := NewStepper("s")
	s.SetSource(stepTestSource("One", "Two", "Three"))
	if got := s.Count(); got != 3 {
		t.Fatalf("Count() = %d, want 3", got)
	}
	for i, want := range []string{"One", "Two", "Three"} {
		n := s.node(i)
		if n == nil || n.primary.Text != want {
			t.Errorf("step %d label = %q, want %q", i, n.primary.Text, want)
		}
		if k := s.StepKey(i); k == "" {
			t.Errorf("step %d has no key", i)
		}
	}
	if s.StepKey(0) == s.StepKey(1) {
		t.Errorf("keys must be distinct, got %q twice", s.StepKey(0))
	}
}

// TestStepper_SourceAppendRemove checks live deltas: appending/inserting
// rows adds steps, removing drops them.
func TestStepper_SourceAppendRemove(t *testing.T) {
	str := data.NewStrings("One", "Two")
	s := NewStepper("s")
	s.SetSource(data.NewStringsRows(str))
	str.Append("Three")
	if got := s.Count(); got != 3 {
		t.Fatalf("Count() after append = %d, want 3", got)
	}
	if n := s.node(2); n == nil || n.primary.Text != "Three" {
		t.Errorf("appended step label = %q, want Three", n.primary.Text)
	}
	str.Remove(0)
	if got := s.Count(); got != 2 {
		t.Fatalf("Count() after remove = %d, want 2", got)
	}
	if n := s.node(0); n == nil || n.primary.Text != "Two" {
		t.Errorf("step 0 label after remove = %q, want Two", n.primary.Text)
	}
}

// TestStepper_SourceAdoptsKeyedManualStep checks the inner/outer split:
// a manually added step carrying a source key keeps its content page
// across syncs; only labels converge.
func TestStepper_SourceAdoptsKeyedManualStep(t *testing.T) {
	str := data.NewStrings("Alpha")
	rows := data.NewStringsRows(str)
	s := NewStepper("s")
	page := NewContainer("page")
	s.AddStep("Alpha", page)
	s.SetStepKey(0, string(str.KeyAt(0)))
	s.SetSource(rows)
	if got := s.Count(); got != 1 {
		t.Fatalf("Count() = %d, want 1", got)
	}
	if p := s.stack.PageAt(0); p != page {
		t.Errorf("content page was rebuilt instead of preserved")
	}
	str.SetAt(0, "Alpha2")
	if n := s.node(0); n == nil || n.primary.Text != "Alpha2" {
		t.Errorf("label after SetAt = %q, want Alpha2", n.primary.Text)
	}
	if p := s.stack.PageAt(0); p != page {
		t.Errorf("relabel rebuilt the content page instead of updating in place")
	}
}

// TestStepper_SourceMovePreservesActive checks reorder convergence: the
// rail follows source order and the active step follows its key.
func TestStepper_SourceMovePreservesActive(t *testing.T) {
	str := data.NewStrings("One", "Two", "Three")
	s := NewStepper("s")
	s.SetSource(data.NewStringsRows(str))
	s.SetActiveStep(2)
	activeKey := s.ActiveKey()
	str.Move(2, 0)
	if n := s.node(0); n == nil || n.primary.Text != "Three" {
		t.Fatalf("step 0 after move = %q, want Three", n.primary.Text)
	}
	if got := s.ActiveKey(); got != activeKey {
		t.Errorf("ActiveKey() after move = %q, want %q", got, activeKey)
	}
}

// TestStepper_SetSourceNilLeavesSteps checks detach: unsubscribing leaves
// the rail at its current steps for manual driving.
func TestStepper_SetSourceNilLeavesSteps(t *testing.T) {
	str := data.NewStrings("One", "Two")
	s := NewStepper("s")
	s.SetSource(data.NewStringsRows(str))
	s.SetSource(nil)
	if got := s.Count(); got != 2 {
		t.Fatalf("Count() after detach = %d, want 2", got)
	}
	str.Append("Three")
	if got := s.Count(); got != 2 {
		t.Errorf("Count() after append post-detach = %d, want 2 (unsubscribed)", got)
	}
}
