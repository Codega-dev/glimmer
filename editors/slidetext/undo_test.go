package slidetext

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

const undoDeck = "---\ntitle: Tour\n---\n\n---\ntitle: One\nbackground: images/pier.png\n---\n\n# One\n"

// A value replaced within its line is one step to undo, though the line is
// coloured anew after it.
func TestReplacedValueIsUndone(t *testing.T) {
	ed := editors.NewEditor("ed", Flavor{})
	ed.SetSource(undoDeck)
	for _, line := range ed.Doc.Children() {
		for _, leaf := range editors.LeavesInOrder(line) {
			at := strings.Index(leaf.Text(), "pier")
			if at < 0 {
				continue
			}
			ed.ReplaceRange(editors.Range{Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: at}, Focus: editors.Position{NodeID: leaf.NodeID(), Offset: at + 4}}, "quay")
			if want := strings.Replace(undoDeck, "pier", "quay", 1); ed.Source() != want {
				t.Fatalf("replaced: %q", ed.Source())
			}
			if !ed.Undo() || ed.Source() != undoDeck {
				t.Fatalf("undone: %q", ed.Source())
			}
			return
		}
	}
	t.Fatal("no such value")
}

// The empty lines of a deck are part of its text, and a merge leaves them.
func TestMergeKeepsEmptyLines(t *testing.T) {
	ed := editors.NewEditor("ed", Flavor{})
	ed.SetSource(undoDeck)
	want := undoDeck + "\nMore\n"
	if _, err := ed.ApplyIncoming(undoDeck, want, ""); err != nil || ed.Source() != want {
		t.Fatalf("merged: %v, %q", err, ed.Source())
	}
	if !ed.Undo() || ed.Source() != undoDeck {
		t.Fatalf("undone: %q", ed.Source())
	}
}
