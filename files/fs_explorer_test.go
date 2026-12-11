package files

import (
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// newExplorerOnMemFS builds an FS-backed FileExplorer over a seeded MemFS,
// rooted at "/". MemFS serves synchronously, so the root listing has loaded
// by the time this returns.
func newExplorerOnMemFS(t *testing.T, seed map[string]string) (*FileExplorer, *MemFS) {
	t.Helper()
	m := NewMemFS()
	m.Seed(seed)
	fe := NewFileExplorer("fe-fs")
	fe.SetFS(m)
	fe.SetRoot("/")
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})
	t.Cleanup(fe.Close)
	return fe, m
}

func visibleLabels(fe *FileExplorer) []string {
	var out []string
	for _, n := range fe.VisibleNodes() {
		out = append(out, n.Label)
	}
	sort.Strings(out)
	return out
}

func treeHasLabel(fe *FileExplorer, label string) bool {
	for _, n := range fe.VisibleNodes() {
		if n.Label == label {
			return true
		}
	}
	return false
}

func nodeByLabel(fe *FileExplorer, label string) *inputs.TreeNode {
	for _, n := range fe.VisibleNodes() {
		if n.Label == label {
			return n
		}
	}
	return nil
}

func TestSetFS_LoadsRootChildren(t *testing.T) {
	fe, _ := newExplorerOnMemFS(t, map[string]string{
		"/a.txt":          "1",
		"/b.txt":          "2",
		"/sub/nested.txt": "3",
	})
	if !treeHasLabel(fe, "a.txt") || !treeHasLabel(fe, "b.txt") || !treeHasLabel(fe, "sub") {
		t.Fatalf("root children missing; visible = %v", visibleLabels(fe))
	}
	// nested.txt lives under the collapsed "sub" — not visible yet.
	if treeHasLabel(fe, "nested.txt") {
		t.Fatalf("nested.txt should be hidden until sub expands; visible = %v", visibleLabels(fe))
	}
}

func TestSetFS_ExpandLoadsSubdirLazily(t *testing.T) {
	fe, _ := newExplorerOnMemFS(t, map[string]string{"/sub/nested.txt": "x"})
	sub := nodeByLabel(fe, "sub")
	if sub == nil {
		t.Fatalf("sub dir not visible; visible = %v", visibleLabels(fe))
	}
	fe.ToggleExpand(sub)
	if !treeHasLabel(fe, "nested.txt") {
		t.Fatalf("nested.txt should load on expand; visible = %v", visibleLabels(fe))
	}
}

func TestSetFS_WiresMutationHooks(t *testing.T) {
	fe, _ := newExplorerOnMemFS(t, nil)
	// SetFS must wire the mutation hooks so the toolbar / context-menu
	// controls render (no dead controls): a bound FS is assumed writable.
	if fe.OnNewFile == nil || fe.OnNewFolder == nil || fe.OnRename == nil ||
		fe.OnDelete == nil || fe.OnMove == nil {
		t.Fatal("SetFS should wire all mutation hooks")
	}
}

func TestSetFS_NewFileWritesThroughAndAppears(t *testing.T) {
	fe, m := newExplorerOnMemFS(t, nil)
	fe.OnNewFile("/", "new.txt")

	var got []byte
	m.ReadFile("/new.txt", "", func(b []byte, err error) {
		if err != nil {
			t.Fatalf("file not written to FS: %v", err)
		}
		got = b
	})
	if got == nil {
		// empty file is fine — assert it exists (non-error) via the read above.
	}
	if !treeHasLabel(fe, "new.txt") {
		t.Fatalf("new file should appear in the tree; visible = %v", visibleLabels(fe))
	}
}

func TestSetFS_DeleteRemovesFromTree(t *testing.T) {
	fe, _ := newExplorerOnMemFS(t, map[string]string{"/gone.txt": "x", "/keep.txt": "y"})
	fe.OnDelete([]FileEntry{{Path: "/gone.txt", Name: "gone.txt"}})
	if treeHasLabel(fe, "gone.txt") {
		t.Fatalf("deleted file should be gone; visible = %v", visibleLabels(fe))
	}
	if !treeHasLabel(fe, "keep.txt") {
		t.Fatalf("sibling should remain; visible = %v", visibleLabels(fe))
	}
}

func TestSetFS_ExternalChangeRefreshes(t *testing.T) {
	fe, m := newExplorerOnMemFS(t, map[string]string{"/a.txt": "1"})
	// An out-of-band write (another client / server push) publishes a Change
	// the explorer is subscribed to; the affected directory refreshes.
	m.WriteFile("/external.txt", []byte("z"), func(error) {})
	if !treeHasLabel(fe, "external.txt") {
		t.Fatalf("external write should appear via Changes; visible = %v", visibleLabels(fe))
	}
}
