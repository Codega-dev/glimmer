package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// TestEditorToolbar_BarFoundByID pins the .glimmer.go contract: Build
// declares the bar with a fixed id, wire() resolves that same widget into
// the field, and the toolbar still mirrors the flavor's commands.
func TestEditorToolbar_BarFoundByID(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)

	got, ok := core.FindByID(tb, tb.ID()+"_toolbar_bar").(*inputs.Toolbar)
	if !ok || got == nil {
		t.Fatal("bar is not findable by its fixed id after construction")
	}
	if got != tb.Bar() {
		t.Error("the field and the id-resolved bar are different widgets")
	}
	if n := len(tb.Children()); n != 1 || tb.Children()[0] != core.Widget(got) {
		t.Errorf("toolbar children = %d, want exactly the declared bar", n)
	}
	if len(tb.cmds) == 0 || len(tb.rails) == 0 {
		t.Fatalf("toolbar did not mirror the flavor: %d cmds, %d rails", len(tb.cmds), len(tb.rails))
	}
	if len(got.AuthoredChildren()) == 0 {
		t.Error("bar holds no sections after Refresh")
	}
}
