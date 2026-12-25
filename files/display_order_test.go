package files

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// listedFS serves hand-written listings, in the order written.
type listedFS struct {
	*MemFS
	dirs map[string][]FileEntry
}

func (l *listedFS) ReadDir(p string, _ Ref, done func([]FileEntry, error)) {
	done(slices.Clone(l.dirs[p]), nil)
}

// orderedFS declares the listings under the paths in ordered as display order.
type orderedFS struct {
	*listedFS
	ordered map[string]bool
}

func (o orderedFS) Ordered(p string) bool { return o.ordered[p] }

func entry(p, name, label string, isDir bool) FileEntry {
	return FileEntry{Path: p, Name: name, Label: label, IsDir: isDir}
}

// displayFS lists, under each of /a and /b, a file sorting last by name ahead
// of a folder and a file sorting first.
func displayFS() *listedFS {
	l := &listedFS{MemFS: NewMemFS(), dirs: map[string][]FileEntry{}}
	for _, r := range []string{"/a", "/b"} {
		l.dirs[r] = []FileEntry{
			entry(r+"/z.md", "z.md", "Zebra", false),
			entry(r+"/sub", "sub", "Chapters", true),
			entry(r+"/c.md", "c.md", "", false),
		}
		l.dirs[r+"/sub"] = []FileEntry{entry(r+"/sub/n.md", "n.md", "Note", false)}
	}
	return l
}

func shownLabels(nodes []*inputs.TreeNode) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, n.Label)
	}
	return out
}

func explorerOn(t *testing.T, fsys FS, roots ...string) *FileExplorer {
	t.Helper()
	fe := NewFileExplorer("fe-display")
	fe.SetFS(fsys)
	var rs []Root
	for _, r := range roots {
		rs = append(rs, Root{Path: r, Label: r})
	}
	fe.SetRoots(rs)
	fe.Layout(render.Rect{W: 300, H: 400})
	t.Cleanup(fe.Close)
	return fe
}

func TestEntryLabelsAreShownAndNamesKept(t *testing.T) {
	l := displayFS()
	fe := explorerOn(t, l, "/a")
	want := []string{"/a", "Zebra", "Chapters", "c.md"}
	if got := shownLabels(fe.VisibleNodes()); !slices.Equal(got, want) {
		t.Fatalf("explorer rows = %v, want %v", got, want)
	}
	fe.Select(fe.findNode("/a/z.md"))
	if e := fe.SelectedEntries()[0]; e.Name != "z.md" || e.Path != "/a/z.md" {
		t.Fatalf("selected entry = %+v", e)
	}
	fe.beginRename()
	if got := fe.renameInput.Text(); got != "z.md" {
		t.Fatalf("rename starts from %q, want the Name", got)
	}

	s := NewFSTreeSource(l)
	t.Cleanup(s.Close)
	rows, err := collectPage(s, "/a")
	if err != nil || rows[0].Label != "Zebra" || rows[2].Label != "c.md" {
		t.Fatalf("source rows = %+v, %v", rows, err)
	}
}

func TestEntryLabelChangeRefreshesRow(t *testing.T) {
	l := displayFS()
	fe := explorerOn(t, l, "/a")
	node := fe.findNode("/a/z.md")
	l.dirs["/a"][0].Label, l.dirs["/a"][0].Dimmed = "Zed", true
	l.Changes().Publish(FSChange{Kind: FSChangeReload, Path: "/a"})
	if node.Label != "Zed" || !node.Dimmed || fe.findNode("/a/z.md") != node {
		t.Fatalf("row = %q dimmed=%v", node.Label, node.Dimmed)
	}
}

func TestExplorerFollowsOrderedReorderPerRoot(t *testing.T) {
	l := displayFS()
	fe := explorerOn(t, orderedFS{l, map[string]bool{"/a": true}}, "/a", "/b")
	fe.ToggleExpand(fe.findNode("/a/sub"))
	fe.Select(fe.findNode("/a/c.md"))
	for _, r := range []string{"/a", "/b"} {
		slices.Reverse(l.dirs[r])
		l.Changes().Publish(FSChange{Kind: FSChangeReload, Path: r})
	}
	// /a is ordered and follows the new listing with its folder still open;
	// /b keeps its rows where they were, as before.
	want := []string{"/a", "c.md", "Chapters", "Note", "Zebra", "/b", "Zebra", "Chapters", "c.md"}
	if got := shownLabels(fe.VisibleNodes()); !slices.Equal(got, want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	if sel := fe.SelectedEntries(); len(sel) != 1 || sel[0].Path != "/a/c.md" {
		t.Fatalf("selection = %+v", sel)
	}
}

func dialogOn(t *testing.T, fsys FS) *OpenFileDialog {
	t.Helper()
	d := NewOpenFileDialog("ofd-display")
	d.SetFS(fsys)
	d.InitialDir = "/a"
	d.Show(900, 700)
	t.Cleanup(d.Dispose)
	return d
}

func TestOpenFileDialogOrderAndLabels(t *testing.T) {
	l := displayFS()

	sorted := dialogOn(t, l)
	// Without Ordered: folders first, then by the shown name.
	if got := sorted.fileEntries; got[0].Name != "sub" || got[1].Name != "c.md" || got[2].Name != "z.md" {
		t.Fatalf("sorted entries = %+v", got)
	}

	kept := dialogOn(t, orderedFS{l, map[string]bool{"/a": true}})
	want := []string{"Zebra", "Chapters/", "c.md"}
	if got := shownLabels(kept.fileList.VisibleNodes()); !slices.Equal(got, want) {
		t.Fatalf("ordered rows = %v, want %v", got, want)
	}
	kept.searchInput.SetText("zeb")
	kept.searchQuery = "zeb"
	kept.applyFilterAndHidden()
	if got := shownLabels(kept.fileList.VisibleNodes()); !slices.Equal(got, []string{"Zebra"}) {
		t.Fatalf("search by label = %v", got)
	}
	kept.searchQuery = ""
	kept.applyFilterAndHidden()
	kept.handleFileSelect(0)
	if got := kept.nameInput.Text(); got != "z.md" {
		t.Fatalf("filename field = %q, want the Name", got)
	}
	// A picked column sort applies over the served order.
	kept.toggleSort(sortByName)
	if got := kept.fileEntries; got[0].Name != "sub" || got[1].Name != "c.md" || !kept.sortAsc {
		t.Fatalf("after picking a sort = %+v", got)
	}
}
