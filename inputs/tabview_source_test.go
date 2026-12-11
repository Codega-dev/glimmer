package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

func tabTestSource(labels ...string) *data.StringsRows {
	return data.NewStringsRows(data.NewStrings(labels...))
}

// TestTabView_SetSourcePopulates checks the outer binding: one
// destination tab per source row, label from the row, stable non-empty
// keys.
func TestTabView_SetSourcePopulates(t *testing.T) {
	tv := NewTabView("tv")
	tv.SetSource(tabTestSource("One", "Two"))
	if got := tv.group.Len(); got != 2 {
		t.Fatalf("group.Len() = %d, want 2", got)
	}
	for i, want := range []string{"One", "Two"} {
		if got := tv.labels[i]; got != want {
			t.Errorf("tab %d label = %q, want %q", i, got, want)
		}
		if k := tv.TabKey(i); k == "" {
			t.Errorf("tab %d has no key", i)
		}
	}
	if tv.TabKey(0) == tv.TabKey(1) {
		t.Errorf("keys must be distinct, got %q twice", tv.TabKey(0))
	}
}

// TestTabView_SourceAppendRemove checks live deltas: appending rows adds
// tabs, removing drops them.
func TestTabView_SourceAppendRemove(t *testing.T) {
	str := data.NewStrings("One", "Two")
	tv := NewTabView("tv")
	tv.SetSource(data.NewStringsRows(str))
	str.Append("Three")
	if got := tv.group.Len(); got != 3 {
		t.Fatalf("group.Len() after append = %d, want 3", got)
	}
	if got := tv.labels[2]; got != "Three" {
		t.Errorf("appended tab label = %q, want Three", got)
	}
	str.Remove(0)
	if got := tv.group.Len(); got != 2 {
		t.Fatalf("group.Len() after remove = %d, want 2", got)
	}
	if got := tv.labels[0]; got != "Two" {
		t.Errorf("tab 0 label after remove = %q, want Two", got)
	}
}

// TestTabView_SourceAdoptsKeyedManualTab checks the inner/outer split: a
// manually added tab carrying a source key keeps its content page across
// syncs; only labels converge.
func TestTabView_SourceAdoptsKeyedManualTab(t *testing.T) {
	str := data.NewStrings("Alpha")
	rows := data.NewStringsRows(str)
	tv := NewTabView("tv")
	page := core.NewBaseWidget("page")
	tv.AddTab("Alpha", page)
	tv.setTabKey(0, string(str.KeyAt(0)))
	tv.SetSource(rows)
	if got := tv.stack.Count(); got != 1 {
		t.Fatalf("stack.Count() = %d, want 1", got)
	}
	if p := tv.stack.PageAt(0); p != page {
		t.Errorf("content page was rebuilt instead of preserved")
	}
	str.SetAt(0, "Alpha2")
	if got := tv.labels[0]; got != "Alpha2" {
		t.Errorf("label after SetAt = %q, want Alpha2", got)
	}
	if p := tv.stack.PageAt(0); p != page {
		t.Errorf("relabel rebuilt the content page instead of updating in place")
	}
}

// TestTabView_SetSourceNilLeavesTabs checks detach: unsubscribing leaves
// the strip at its current tabs for manual driving.
func TestTabView_SetSourceNilLeavesTabs(t *testing.T) {
	str := data.NewStrings("One", "Two")
	tv := NewTabView("tv")
	tv.SetSource(data.NewStringsRows(str))
	tv.SetSource(nil)
	if got := tv.group.Len(); got != 2 {
		t.Fatalf("group.Len() after detach = %d, want 2", got)
	}
	str.Append("Three")
	if got := tv.group.Len(); got != 2 {
		t.Errorf("group.Len() after append post-detach = %d, want 2 (unsubscribed)", got)
	}
}

// TestTabView_SourceBindsStepperMode checks the merged pattern: a rail in
// Stepper mode takes membership from the same source path (one tab per
// row, keyed, each key mirrored onto its step), and a source reorder
// carries per-step state with the tab instead of dropping it.
func TestTabView_SourceBindsStepperMode(t *testing.T) {
	str := data.NewStrings("One", "Two", "Three")
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	tv.Steps().SetNonLinear(true)
	tv.SetSource(data.NewStringsRows(str))
	if got := tv.group.Len(); got != 3 {
		t.Fatalf("group.Len() = %d, want 3", got)
	}
	if got := tv.Steps().Count(); got != 3 {
		t.Fatalf("step rail holds %d steps, want 3", got)
	}
	for i := 0; i < 3; i++ {
		k := tv.TabKey(i)
		if k == "" {
			t.Errorf("step %d has no key", i)
		}
		if got := tv.Steps().StepKey(i); got != k {
			t.Errorf("step %d key = %q, want the tab key %q", i, got, k)
		}
		if tv.Steps().node(i).onActivate == nil && i != tv.Steps().ActiveStep() {
			t.Errorf("non-linear step %d should stay clickable", i)
		}
	}
	tv.Steps().SetStepCompleted(0, true)
	str.Move(0, 2)
	if got := tv.labels[2]; got != "One" {
		t.Fatalf("tab 2 after move = %q, want One", got)
	}
	if got := tv.Steps().StepLabel(2); got != "One" {
		t.Fatalf("step 2 after move = %q, want One", got)
	}
	if !tv.Steps().node(2).completed {
		t.Errorf("completed flag did not travel with the moved step")
	}
	if tv.Steps().node(0).completed {
		t.Errorf("completed flag leaked onto the wrong step")
	}
}
