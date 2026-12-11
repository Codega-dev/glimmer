package files

import (
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func visibleLabelSet(fe *FileExplorer) map[string]bool {
	out := map[string]bool{}
	for _, n := range fe.VisibleNodes() {
		out[n.Label] = true
	}
	return out
}

// TestFileExplorer_MultiRoot: SetRoots shows several folders as sibling top-level
// roots (hidden super-root), each labelled by the caller and each expanded to its
// children.
func TestFileExplorer_MultiRoot(t *testing.T) {
	rootA := t.TempDir()
	mustWrite(t, filepath.Join(rootA, "a.txt"), "")
	rootB := t.TempDir()
	mustWrite(t, filepath.Join(rootB, "b.txt"), "")

	fe := NewFileExplorer("fe")
	fe.SetRoots([]Root{{Path: rootA, Label: "Alpha"}, {Path: rootB, Label: "Beta"}})
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})
	t.Cleanup(fe.Close)

	labels := visibleLabelSet(fe)
	for _, want := range []string{"Alpha", "Beta", "a.txt", "b.txt"} {
		if !labels[want] {
			t.Errorf("expected %q visible in the multi-root tree; got %v", want, labels)
		}
	}
}

// TestFileExplorer_SetRootsSingle: one root behaves like SetRoot — the root
// row is drawn with the caller's label, and its children show. Roots are
// rows now (HideRoot flows them into the visible list), so the flag reads
// true while the visible shape is unchanged: labelled root first,
// children beneath.
func TestFileExplorer_SetRootsSingle(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "only.txt"), "")

	fe := NewFileExplorer("fe")
	fe.SetRoots([]Root{{Path: root, Label: "Solo"}})
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})
	t.Cleanup(fe.Close)

	labels := visibleLabelSet(fe)
	if !labels["Solo"] || !labels["only.txt"] {
		t.Errorf("expected the labelled root and its child visible, got %v", labels)
	}
}

// TestFileExplorer_SetRootsEmptyLabelFallsBackToBase: an empty Label uses the
// directory basename.
func TestFileExplorer_SetRootsEmptyLabelFallsBackToBase(t *testing.T) {
	root := t.TempDir()
	fe := NewFileExplorer("fe")
	fe.SetRoots([]Root{{Path: root}})
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})
	t.Cleanup(fe.Close)

	if !visibleLabelSet(fe)[filepath.Base(root)] {
		t.Errorf("empty label should fall back to the path basename %q", filepath.Base(root))
	}
}
