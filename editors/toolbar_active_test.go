package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// caretInRun parks the caret at offset 1 of the first leaf whose "bold" attr
// equals want, returning false if none exists.
func caretInRun(e *Editor, wantBold bool) bool {
	for _, leaf := range LeavesInOrder(e.Doc) {
		on, _ := leaf.Attr("bold").(bool)
		if on == wantBold {
			p := Position{NodeID: leaf.NodeID(), Offset: 1}
			e.Selection = Range{Anchor: p, Focus: p}
			return true
		}
	}
	return false
}

// TestToolbar_ActiveIconToggleStaysIconVariant is the regression for "after I
// click Bold/Italic the icon becomes garbled." The active treatment used to
// swap an icon-only toggle to the Filled variant, morphing it into a labelled
// button that, squeezed back into the toolbar's fixed icon slot, garbled the
// glyph. The selected state must instead ride the Icon variant's checked flag.
func TestToolbar_ActiveIconToggleStaysIconVariant(t *testing.T) {
	e := NewEditorFromSource("e", "**bold** plain", MarkdownFlavor{})
	defer e.Close()
	tb := NewEditorToolbar(e)

	bold := btnForLabel(tb, "Bold")
	if bold == nil {
		t.Fatal("Bold button not built")
	}
	if bold.Variant != theme.ButtonIcon {
		t.Fatalf("resting Bold variant = %v, want ButtonIcon", bold.Variant)
	}

	if !caretInRun(e, true) {
		t.Fatal("no bold run parsed from '**bold** plain'")
	}
	tb.Update()
	if bold.Variant != theme.ButtonIcon {
		t.Errorf("active Bold variant = %v, want ButtonIcon (no morph to a labelled variant)", bold.Variant)
	}
	if !bold.Checked() {
		t.Error("active Bold should be checked (the M3 selected treatment)")
	}

	// Caret leaves the bold run → toggle deselects, still Icon variant.
	if !caretInRun(e, false) {
		t.Fatal("no plain run to move the caret to")
	}
	tb.Update()
	if bold.Checked() {
		t.Error("Bold should be unchecked once the caret leaves the bold run")
	}
	if bold.Variant != theme.ButtonIcon {
		t.Errorf("inactive Bold variant = %v, want ButtonIcon", bold.Variant)
	}
}
