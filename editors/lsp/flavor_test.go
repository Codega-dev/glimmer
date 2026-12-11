package lsp

import (
	"context"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

func TestFlavor_NilClientYieldsNoLocations(t *testing.T) {
	f := Flavor{}
	e := editors.NewEditorFromSource("e", "package main\n", f)
	defer e.Close()
	leaf := editors.LeavesInOrder(e.Doc)[0]
	if locs := f.Definition(context.Background(), e.Doc, editors.Position{NodeID: leaf.NodeID()}); len(locs) != 0 {
		t.Fatalf("nil client should yield no locations, got %+v", locs)
	}
}

func TestFlavor_NameIsLSP(t *testing.T) {
	if got := (Flavor{}).Name(); got != "lsp" {
		t.Fatalf("Name = %q, want lsp", got)
	}
	if got := editors.FlavorKindFromFlavor(Flavor{}); got != editors.FlavorKindPlain {
		t.Fatalf("LSP flavor maps to kind %d, want Plain", int(got))
	}
}

func TestDocToLSP_MapsLinesAndUTF16(t *testing.T) {
	e := editors.NewEditorFromSource("e", "ab\nx𝄞y", editors.PlainTextFlavor{})
	defer e.Close()
	leaves := editors.LeavesInOrder(e.Doc)
	// Line 0: "ab", caret after 'a' -> (0, 1).
	if line, char := docToLSP(e.Doc, editors.Position{NodeID: leaves[0].NodeID(), Offset: 1}); line != 0 || char != 1 {
		t.Fatalf("line 0 = (%d, %d), want (0, 1)", line, char)
	}
	// Line 1: "x𝄞y" — 𝄞 (U+1D11E) is one rune but two UTF-16 units.
	// Caret after 𝄞 (rune offset 2) -> character 3.
	if line, char := docToLSP(e.Doc, editors.Position{NodeID: leaves[1].NodeID(), Offset: 2}); line != 1 || char != 3 {
		t.Fatalf("line 1 = (%d, %d), want (1, 3)", line, char)
	}
	// Unknown node clamps to the document end.
	end := editors.LastPosition(e.Doc)
	if line, _ := docToLSP(e.Doc, editors.Position{NodeID: "missing"}); line != 1 {
		t.Fatalf("unknown node line = %d, want 1", line)
	}
	_ = end
}
