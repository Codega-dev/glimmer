package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A variant can give an editor that shows already its longest line.
func TestAVariantSetsMaxContentWidth(t *testing.T) {
	const name = "test: a readable column"
	catalog.RegisterVariant(catalog.Variant{
		Base: "Editor", Name: name,
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: theme.EditorPage},
			{Field: "MaxContentWidth", Value: 300},
		},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("Editor", name) })
	e := NewEditorFromSource("e", "Some words about the harbour and the boats that are moored in it.", MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.Layout(render.Rect{W: 900, H: 300})
	line := e.layoutCache[e.Doc.Children()[0].NodeID()].Size.H
	if err := catalog.ApplyVariant(e, "Editor", name); err != nil {
		t.Fatal(err)
	}
	if got := e.contentWidth(); got != 300 {
		t.Errorf("the text is %d wide, want 300", got)
	}
	if got := e.layoutCache[e.Doc.Children()[0].NodeID()].Size.H; got <= line {
		t.Errorf("the paragraph is %d high, want more than the %d it had as one line", got, line)
	}
}
