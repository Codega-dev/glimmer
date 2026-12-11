package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

// Compile-time: FSTreeSource is a valid Tree data source.
var _ inputs.DataSource = (*FSTreeSource)(nil)

func collectPage(s *FSTreeSource, parent inputs.RowKey) ([]inputs.Row, error) {
	var rows []inputs.Row
	var perr error
	s.Page(parent, 0, 100, func(p inputs.Page, err error) { rows, perr = p.Items, err })
	return rows, perr
}

func treeLabels(tt *inputs.Tree) []string {
	var out []string
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func hasStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func TestFSTreeSource_PageMapsEntries(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/a.txt": "1", "/sub/nested.txt": "2"})
	s := NewFSTreeSource(m)
	t.Cleanup(s.Close)

	root, err := collectPage(s, "")
	if err != nil {
		t.Fatalf("Page(root): %v", err)
	}
	// Directories first: "sub" (HasKids), then the file "a.txt".
	if len(root) != 2 ||
		string(root[0].Key) != "/sub" || !root[0].HasKids ||
		string(root[1].Key) != "/a.txt" || root[1].HasKids {
		t.Fatalf("root page = %+v", root)
	}
	sub, _ := collectPage(s, "/sub")
	if len(sub) != 1 || sub[0].Label != "nested.txt" || string(sub[0].Key) != "/sub/nested.txt" {
		t.Fatalf("/sub page = %+v", sub)
	}
}

func TestFSTreeSource_FilterHidesFiles(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/keep.md": "1", "/hide.bin": "2", "/sub/x": "3"})
	s := NewFSTreeSource(m)
	t.Cleanup(s.Close)
	s.SetFilter(func(e FileEntry) bool { return e.Name != "hide.bin" })

	root, _ := collectPage(s, "")
	for _, r := range root {
		if r.Label == "hide.bin" {
			t.Fatalf("filtered file should be hidden; got %+v", root)
		}
	}
	// The directory is still shown regardless of the file filter.
	if !func() bool {
		for _, r := range root {
			if r.Label == "sub" && r.HasKids {
				return true
			}
		}
		return false
	}() {
		t.Fatalf("dir 'sub' should remain visible; got %+v", root)
	}
}

func TestFSTreeSource_ChangesReloadParent(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/docs/x.md": "x"})
	s := NewFSTreeSource(m)
	t.Cleanup(s.Close)
	var got []inputs.Change
	s.Changes().Subscribe(func(c inputs.Change) { got = append(got, c) })

	m.WriteFile("/docs/new.md", []byte("n"), func(error) {})
	if len(got) != 1 || got[0].Kind != inputs.ChangeReload || string(got[0].Parent) != "/docs" {
		t.Fatalf("write change = %+v, want Reload parent /docs", got)
	}
	// A write at the root reloads the tree's root key ("").
	got = nil
	m.WriteFile("/top.md", []byte("t"), func(error) {})
	if len(got) != 1 || string(got[0].Parent) != "" {
		t.Fatalf("root write change = %+v, want Reload parent \"\"", got)
	}
}

func TestFSTreeSource_DrivesTree(t *testing.T) {
	m := NewMemFS()
	m.Seed(map[string]string{"/a.txt": "1", "/b.txt": "2", "/sub/nested.txt": "3"})
	tree := inputs.NewTree("files")
	tree.SetSource(NewFSTreeSource(m)) // MemFS is synchronous → root page materialises now

	labels := treeLabels(tree)
	if !hasStr(labels, "a.txt") || !hasStr(labels, "b.txt") || !hasStr(labels, "sub") {
		t.Fatalf("tree root = %v, want a.txt b.txt sub", labels)
	}
	if hasStr(labels, "nested.txt") {
		t.Fatalf("nested.txt should be hidden until sub expands; got %v", labels)
	}
}
