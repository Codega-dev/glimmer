package editors

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func toolbarLabels(tb *EditorToolbar) []string {
	var out []string
	for _, c := range tb.cmds {
		out = append(out, c.Label)
	}
	return out
}

func TestUnboundEditorToolbarHasNoCommandsUntilBound(t *testing.T) {
	tb := NewUnboundEditorToolbar("tb")
	if tb.ID() != "tb" {
		t.Fatalf("id = %q, want tb", tb.ID())
	}
	if len(tb.cmds) != 0 || len(tb.btns) != 0 || len(tb.Bar().AuthoredChildren()) != 0 {
		t.Fatalf("unbound toolbar has commands: %d cmds, %d btns", len(tb.cmds), len(tb.btns))
	}

	ed := NewEditorFromSource("ed", "x", MarkdownFlavor{})
	defer ed.Close()
	tb.SetEditor(ed)

	other := NewEditorFromSource("ed", "x", MarkdownFlavor{})
	defer other.Close()
	want := toolbarLabels(NewEditorToolbar(other))
	if got := toolbarLabels(tb); len(got) == 0 || !slices.Equal(got, want) {
		t.Errorf("bound labels = %q, want %q", got, want)
	}
	if len(tb.btns) != len(tb.cmds) {
		t.Errorf("btns = %d, cmds = %d", len(tb.btns), len(tb.cmds))
	}
}

func TestEditorToolbarRebindKeepsPrefixCommands(t *testing.T) {
	tb := NewUnboundEditorToolbar("tb")
	tb.PrefixCommands = []Command{{Label: "Open", Apply: func(*Editor) {}}}

	for _, id := range []string{"first", "second"} {
		ed := NewEditorFromSource(id, "x", MarkdownFlavor{})
		defer ed.Close()
		tb.SetEditor(ed)
		if got := toolbarLabels(tb); len(got) == 0 || got[0] != "Open" {
			t.Fatalf("after binding %s: labels = %q, want Open first", id, got)
		}
	}
}

func TestEditorToolbarInCatalog(t *testing.T) {
	w, ok := catalog.Get("EditorToolbar")
	if !ok {
		t.Fatal("EditorToolbar is not registered")
	}
	if _, ok := w.New("tb").(*EditorToolbar); !ok {
		t.Fatalf("catalog built %T, want *EditorToolbar", w.New("tb"))
	}
}
