package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestDialogCloseRestoresFocus(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := core.NewBaseWidget("root")
	pageWidget := testutil.NewFakeLeaf("page", 60, 20)
	pageWidget.Base().Focusable = true
	root.AddChild(pageWidget)

	d.SetFocus(pageWidget)
	if d.Focused() != pageWidget {
		t.Fatalf("initial focus %v, want page", idOfW(d.Focused()))
	}

	// Basic restore.
	dlg := NewDialog("dlg")
	root.AddChild(dlg)
	dlg.Show(800, 600)
	if d.Focused() != dlg {
		t.Fatalf("after Show focus %v, want dialog", idOfW(d.Focused()))
	}
	dlg.Close()
	if d.Focused() != pageWidget {
		t.Fatalf("after Close focus %v, want page", idOfW(d.Focused()))
	}

	// Removed widget => focus nil.
	page2 := testutil.NewFakeLeaf("page2", 60, 20)
	page2.Base().Focusable = true
	root.AddChild(page2)
	d.SetFocus(page2)
	dlg2 := NewDialog("dlg2")
	root.AddChild(dlg2)
	dlg2.Show(800, 600)
	root.RemoveChild(page2)
	dlg2.Close()
	if d.Focused() != nil {
		t.Fatalf("after Close (removed) focus %v, want nil", idOfW(d.Focused()))
	}

	// Nested dialogs restore in stack order.
	page3 := testutil.NewFakeLeaf("page3", 60, 20)
	page3.Base().Focusable = true
	root.AddChild(page3)
	d.SetFocus(page3)
	outer := NewDialog("outer")
	root.AddChild(outer)
	outer.Show(800, 600)
	inner := NewDialog("inner")
	root.AddChild(inner)
	inner.Show(800, 600)
	inner.Close()
	if d.Focused() != outer {
		t.Fatalf("after inner Close focus %v, want outer", idOfW(d.Focused()))
	}
	outer.Close()
	if d.Focused() != page3 {
		t.Fatalf("after outer Close focus %v, want page3", idOfW(d.Focused()))
	}

	// Non-owner close does not steal focus back.
	page4 := testutil.NewFakeLeaf("page4", 60, 20)
	page4.Base().Focusable = true
	root.AddChild(page4)
	d.SetFocus(page4)
	dlg3 := NewDialog("dlg3")
	root.AddChild(dlg3)
	dlg3.Show(800, 600)
	d.SetFocus(page4) // moved on purpose
	dlg3.Close()
	if d.Focused() != page4 {
		t.Fatalf("non-owner Close changed focus to %v, want page4", idOfW(d.Focused()))
	}
}

func idOfW(w core.Widget) string {
	if w == nil {
		return "<nil>"
	}
	return w.ID()
}
