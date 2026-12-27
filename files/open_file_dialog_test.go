package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// errReadBoom is the canned ReadDir failure for the read-error test.
var errReadBoom = errors.New("boom")

// newDialogWithTempTree builds a configured OpenFileDialog rooted at a fresh
// temp directory containing a known fixture tree:
//
//	root/
//	  sub/
//	    nested.txt
//	  a.go
//	  b.txt
//	  .hidden
func newDialogWithTempTree(t *testing.T) (*OpenFileDialog, string) {
	t.Helper()
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "a.go"), "")
	mustWriteFile(t, filepath.Join(root, "b.txt"), "")
	mustWriteFile(t, filepath.Join(root, ".hidden"), "")
	mustMkdirAll(t, filepath.Join(root, "sub"))
	mustWriteFile(t, filepath.Join(root, "sub", "nested.txt"), "")

	d := NewOpenFileDialog("ofd")
	d.InitialDir = root
	d.Show(900, 700)
	t.Cleanup(d.Dispose)
	return d, root
}

func mustWriteFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestOpenFileDialog_ConstructorDefaults(t *testing.T) {
	d := NewOpenFileDialog("d")
	if d.Dialog == nil {
		t.Fatal("embedded *Dialog is nil")
	}
	if d.Title != "Open" {
		t.Errorf("Title default: got %q want %q", d.Title, "Open")
	}
	if d.Mode != DialogFilesOnly {
		t.Errorf("Mode default: got %v want DialogFilesOnly", d.Mode)
	}
	if d.Selection != inputs.SelectionSingle {
		t.Errorf("Selection default: got %v want SelectionSingle", d.Selection)
	}
	if d.ReadDir == nil {
		t.Error("ReadDir should default to non-nil")
	}
}

func TestOpenFileDialog_InitialDirPopulates(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	if d.CurrentDir() != root {
		t.Errorf("CurrentDir: got %q want %q", d.CurrentDir(), root)
	}
	// Hidden default off → 3 visible (sub, a.go, b.txt).
	if got, want := len(d.fileEntries), 3; got != want {
		t.Errorf("file entries: got %d want %d", got, want)
	}
}

func TestOpenFileDialog_NavigateForwardViaDoubleClick(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	// Find "sub" row and select it.
	idx := indexByName(d, "sub")
	if idx < 0 {
		t.Fatal("could not find 'sub' row")
	}
	d.fileList.ClearSelection()
	d.fileList.Select(mustFileNode(t, d, idx))
	d.activateFile(idx)

	if got, want := d.CurrentDir(), filepath.Join(root, "sub"); got != want {
		t.Errorf("after dive into sub, CurrentDir: got %q want %q", got, want)
	}
	if d.historyIdx <= 0 {
		t.Errorf("historyIdx after navigate: got %d, want > 0", d.historyIdx)
	}
}

func TestOpenFileDialog_BackForwardRoundtrip(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	subPath := filepath.Join(root, "sub")
	d.Navigate(subPath)
	if d.CurrentDir() != subPath {
		t.Fatalf("setup: CurrentDir %q != %q", d.CurrentDir(), subPath)
	}
	d.goBack()
	if d.CurrentDir() != root {
		t.Errorf("after Back: CurrentDir %q want %q", d.CurrentDir(), root)
	}
	d.goForward()
	if d.CurrentDir() != subPath {
		t.Errorf("after Forward: CurrentDir %q want %q", d.CurrentDir(), subPath)
	}
}

func TestOpenFileDialog_UpReturnsToParent(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	d.Navigate(filepath.Join(root, "sub"))
	d.goUp()
	if d.CurrentDir() != root {
		t.Errorf("after Up: CurrentDir %q want %q", d.CurrentDir(), root)
	}
}

func TestOpenFileDialog_FilterApplies(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Filters = []FileFilter{{Label: "Go", Patterns: []string{"*.go"}}}
	d.filterIdx = 0
	d.applyFilterAndHidden()
	// Expect "sub" (dirs always pass) + "a.go". b.txt filtered out.
	names := visibleNames(d)
	if !equalStringSlices(names, []string{"sub", "a.go"}) {
		t.Errorf("filter visible: got %v want [sub a.go]", names)
	}
}

func TestOpenFileDialog_FilterIgnoresCase(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	mustWriteFile(t, filepath.Join(root, "PHOTO.JPG"), "x")
	d.refreshCurrentDir()
	d.Filters = []FileFilter{{Label: "Images", Patterns: []string{"*.jpg"}}}
	d.applyFilterAndHidden()
	if !hasName(d, "PHOTO.JPG") {
		t.Errorf("filter visible: got %v, want PHOTO.JPG in it", visibleNames(d))
	}
}

func TestOpenFileDialog_HiddenToggle(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	if hasName(d, ".hidden") {
		t.Fatal(".hidden should be filtered when ShowHidden=false")
	}
	d.ShowHidden = true
	d.applyFilterAndHidden()
	if !hasName(d, ".hidden") {
		t.Error(".hidden should appear when ShowHidden=true")
	}
}

func TestOpenFileDialog_SortBySize(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	mustWriteFile(t, filepath.Join(root, "big.bin"), "0123456789")
	d.refreshCurrentDir()
	d.toggleSort(sortBySize) // ascending
	files := nonDirNames(d)
	// big.bin (10 bytes) must sort after the empty files.
	if got, want := files[len(files)-1], "big.bin"; got != want {
		t.Errorf("after size-asc sort, last file: got %q want %q", got, want)
	}
	d.toggleSort(sortBySize) // flip to descending
	files = nonDirNames(d)
	if got, want := files[0], "big.bin"; got != want {
		t.Errorf("after size-desc sort, first file: got %q want %q", got, want)
	}
}

func TestOpenFileDialog_AcceptFiresOnAccept(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	var got []FileEntry
	d.OnAccept = func(es []FileEntry) { got = es }

	idx := indexByName(d, "a.go")
	if idx < 0 {
		t.Fatal("a.go missing")
	}
	d.fileList.ClearSelection()
	d.fileList.Select(mustFileNode(t, d, idx))
	d.handleFileSelect(idx)
	d.accept()

	if len(got) != 1 {
		t.Fatalf("OnAccept entries: got %d want 1", len(got))
	}
	if got[0].Name != "a.go" {
		t.Errorf("OnAccept entry name: got %q want %q", got[0].Name, "a.go")
	}
}

func TestOpenFileDialog_CancelFiresOnCancelNotOnAccept(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	var canceled, accepted bool
	d.OnAccept = func(_ []FileEntry) { accepted = true }
	d.OnCancel = func() { canceled = true }

	d.cancelBtn.TriggerClick()
	if !canceled {
		t.Error("OnCancel did not fire")
	}
	if accepted {
		t.Error("OnAccept fired on cancel")
	}
}

func TestOpenFileDialog_NoDeadControls_NewFolderHidden(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	// OnCreateDir is nil by default → newFolderBtn must not be parented.
	if hasChild(d.toolRow, d.newFolderBtn) {
		t.Error("newFolderBtn parented despite nil OnCreateDir")
	}
	d.OnCreateDir = func(_, _ string) error { return nil }
	d.refreshChrome()
	if !hasChild(d.toolRow, d.newFolderBtn) {
		t.Error("newFolderBtn not parented after OnCreateDir wired")
	}
}

func TestOpenFileDialog_NoDeadControls_FilterHidden(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	if hasChild(d.filterRow, d.filterCombo) {
		t.Error("filterCombo parented despite empty Filters")
	}
	d.Filters = []FileFilter{{Label: "All", Patterns: nil}}
	d.rebuildFilters()
	d.refreshChrome()
	if !hasChild(d.filterRow, d.filterCombo) {
		t.Error("filterCombo not parented after Filters set")
	}
}

func TestOpenFileDialog_NoDeadControls_PlacesHidden(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	if hasChild(d.leftPane, d.placesList) {
		t.Error("placesList parented despite empty Places")
	}
	d.Places = []Place{{Label: "Home", Path: "/"}}
	d.rebuildPlaces()
	d.refreshChrome()
	if !hasChild(d.leftPane, d.placesList) {
		t.Error("placesList not parented after Places set")
	}
}

func TestOpenFileDialog_NoDeadControls_BackHiddenAtRoot(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	// historyIdx==0 means single entry, no Back available.
	if hasChild(d.toolRow, d.backBtn) {
		t.Error("backBtn parented at history root")
	}
	d.Navigate(filepath.Join(d.CurrentDir(), "sub"))
	if !hasChild(d.toolRow, d.backBtn) {
		t.Error("backBtn not parented after first Navigate")
	}
}

func TestOpenFileDialog_DirsOnlyMode(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Mode = DialogDirsOnly

	// Selecting a regular file → Open disabled.
	if idx := indexByName(d, "a.go"); idx >= 0 {
		d.fileList.ClearSelection()
		d.fileList.Select(mustFileNode(t, d, idx))
		d.handleFileSelect(idx)
		if d.openBtn.Enabled {
			t.Error("Open enabled for file selection in DirsOnly mode")
		}
	}

	// Selecting a directory → Open enabled.
	if idx := indexByName(d, "sub"); idx >= 0 {
		d.fileList.ClearSelection()
		d.fileList.Select(mustFileNode(t, d, idx))
		d.handleFileSelect(idx)
		if !d.openBtn.Enabled {
			t.Error("Open disabled for directory selection in DirsOnly mode")
		}
	}
}

func TestOpenFileDialog_PathSubmitInvalidShowsError(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	d.pathInput.SetText(filepath.Join(root, "no-such-dir"))
	d.handlePathSubmit()
	if !d.pathInput.Error() {
		t.Error("pathInput.Error not set on invalid path Submit")
	}
	if d.CurrentDir() != root {
		t.Errorf("CurrentDir mutated by invalid Submit: %q", d.CurrentDir())
	}
}

func TestOpenFileDialog_LiveRefreshAddsNewFile(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	mustWriteFile(t, filepath.Join(root, "fresh.txt"), "")
	// Simulate fsnotify firing without depending on real events.
	d.pendingMu.Lock()
	d.pendingDirty = true
	d.pendingMu.Unlock()
	d.Update()
	if !hasName(d, "fresh.txt") {
		t.Error("live-refresh did not surface fresh.txt")
	}
}

func TestOpenFileDialog_CloseIdempotent(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Dispose()
	d.Dispose() // must not panic
}

func TestOpenFileDialog_BareConstructionShowsStaticChrome(t *testing.T) {
	// No Show, no Navigate: a freshly constructed dialog (designer document
	// view, canvas preview) must still render its full structure — toolbar
	// search, panes, filter row — rather than bare headers.
	d := NewOpenFileDialog("bare")
	if !hasChild(d.toolRow, d.searchInput) {
		t.Error("toolRow should contain the search input before any Navigate")
	}
	if hasChild(d.toolRow, d.upBtn) {
		t.Error("toolRow should not offer Up before any Navigate (no currentDir)")
	}
	if !hasChild(d.leftPane, d.dirTree) {
		t.Error("leftPane should contain the directory tree before any Navigate")
	}
	if !hasChild(d.filterRow, d.hiddenChk) {
		t.Error("filterRow should contain the hidden checkbox before any Navigate")
	}
}

func TestOpenFileDialog_PopulateFillsListedChrome(t *testing.T) {
	d := NewOpenFileDialog("pop")
	d.Places = []Place{{Label: "Project", Path: "/proj"}, {Label: "Home", Path: "/home"}}
	d.Filters = []FileFilter{{Label: "All files (*)"}, {Label: "Go files", Patterns: []string{"*.go"}}}
	// No Show: Populate must fill the listed chrome from config alone, so a
	// DesignMode preview renders places and filters without opening.
	d.Populate()
	if got := len(d.placesList.VisibleNodes()); got != 2 {
		t.Errorf("places rows = %d, want 2", got)
	}
	if got := len(d.filterCombo.Options()); got != 2 {
		t.Errorf("filter options = %d, want 2", got)
	}
}

func TestOpenFileDialog_DuplicatePlacePathsStayDistinct(t *testing.T) {
	d := NewOpenFileDialog("dup")
	// Two shortcuts may point at the same directory under different names.
	// Row identity is label+path: both rows must render, and each must
	// route to its own index rather than the first match.
	d.Places = []Place{{Label: "Project", Path: "x"}, {Label: "Work", Path: "x"}}
	d.Populate()
	nodes := d.placesList.VisibleNodes()
	if len(nodes) != 2 {
		t.Fatalf("places rows = %d, want 2", len(nodes))
	}
	if nodes[0].Label != "Project" || nodes[1].Label != "Work" {
		t.Fatalf("places labels = %q, %q; want Project, Work", nodes[0].Label, nodes[1].Label)
	}
	if got := d.indexOfPlace(nodes[0]); got != 0 {
		t.Errorf("indexOfPlace(first) = %d, want 0", got)
	}
	if got := d.indexOfPlace(nodes[1]); got != 1 {
		t.Errorf("indexOfPlace(second) = %d, want 1", got)
	}
}

func TestOpenFileDialog_ShowRerootsDirTreeOnInitialDirChange(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	sub := filepath.Join(root, "sub")
	d.Show(900, 700)
	if d.dirTree.RootPath != root {
		t.Fatalf("dirTree root = %q, want %q", d.dirTree.RootPath, root)
	}
	// Reusing a dialog for another directory must move the left tree along;
	// the old root is stale the moment InitialDir changes.
	d.InitialDir = sub
	d.Show(900, 700)
	if d.dirTree.RootPath != sub {
		t.Errorf("dirTree root after re-Show = %q, want %q", d.dirTree.RootPath, sub)
	}
}

func TestOpenFileDialog_ShowSameDirPreservesTreeSelection(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Show(900, 700)
	// Select the first directory row in the left tree.
	var target *inputs.TreeNode
	for _, n := range d.dirTree.VisibleNodes() {
		if e, ok := d.dirTree.entryFor(n); ok && e.IsDir {
			target = n
			break
		}
	}
	if target == nil {
		t.Fatal("no directory row to select in dirTree")
	}
	d.dirTree.Select(target)
	// Reopening over the same directory must not reset the tree (no
	// re-root), so the selection survives.
	d.Show(900, 700)
	if !d.dirTree.IsSelected(target) {
		t.Error("dirTree selection lost on same-dir re-Show; tree was reset")
	}
}

func TestOpenFileDialog_MultiSelectAcceptPassesAll(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	d.Selection = inputs.SelectionMulti
	d.fileList.Selection = inputs.SelectionMulti

	// Add a second file alongside a.go and b.txt to give us two file rows
	// to select. (sub is a dir; selecting it would be filtered by the
	// FilesOnly mode default.)
	mustWriteFile(t, filepath.Join(root, "c.go"), "")
	d.refreshCurrentDir()

	idxA := indexByName(d, "a.go")
	idxC := indexByName(d, "c.go")
	if idxA < 0 || idxC < 0 {
		t.Fatalf("missing entries: a.go=%d c.go=%d", idxA, idxC)
	}
	d.fileList.ClearSelection()
	d.fileList.Select(mustFileNode(t, d, idxA))
	d.fileList.Select(mustFileNode(t, d, idxC))

	var got []FileEntry
	d.OnAccept = func(es []FileEntry) { got = es }
	d.accept()
	if len(got) != 2 {
		t.Fatalf("OnAccept entries: got %d want 2", len(got))
	}
}

func TestOpenFileDialog_PopulateFillsBothTables(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Places = []Place{{Label: "Root", Path: "/root"}, {Label: "Home", Path: "/home"}}
	d.Filters = []FileFilter{{Label: "Go", Patterns: []string{"*.go"}}}
	d.filterIdx = -1 // force rebuildFilters to reseed the selection
	d.Populate()

	// Places table: source republished from Places.
	if got, want := len(d.placesSrc.Items), 2; got != want {
		t.Errorf("places source items: got %d want %d", got, want)
	}
	// Files table: re-filtered through the new filter (dirs always pass).
	names := visibleNames(d)
	if !equalStringSlices(names, []string{"sub", "a.go"}) {
		t.Errorf("files after Populate with Go filter: got %v want [sub a.go]", names)
	}
	if got, want := len(d.fileSrc.Items), len(d.fileEntries); got != want {
		t.Errorf("files source items: got %d want %d (fileEntries)", got, want)
	}
}

func TestOpenFileDialog_RowSourcesServeBothTables(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Places = []Place{{Label: "Root", Path: "/root"}}
	d.Populate()

	// Both sources are the live table sources the configure-data Function
	// Call picker discovers (nullary func() inputs.DataSource on
	// OpenFileDialog).
	ps := d.PlacesSource()
	if ps == nil {
		t.Fatal("PlacesSource() is nil")
	}
	fs := d.FilesSource()
	if fs == nil {
		t.Fatal("FilesSource() is nil")
	}
	// Places source pages the configured shortcut.
	ps.Page("", 0, 0, func(p inputs.Page, err error) {
		if err != nil {
			t.Errorf("places Page: %v", err)
			return
		}
		if p.Total != 1 {
			t.Errorf("places Total = %d, want 1", p.Total)
		}
	})
	// Files source pages the filtered directory view.
	fs.Page("", 0, 0, func(p inputs.Page, err error) {
		if err != nil {
			t.Errorf("files Page: %v", err)
			return
		}
		if p.Total != len(d.fileEntries) {
			t.Errorf("files Total = %d, want %d (fileEntries)", p.Total, len(d.fileEntries))
		}
	})

	// Design-time column schemas for the wizard's Columns step.
	if cols := d.PlacesSourceColumns(); len(cols) != 1 || cols[0].Title != "Place" {
		t.Errorf("PlacesSourceColumns() = %+v, want one Place column", cols)
	}
	if cols := d.FilesSourceColumns(); len(cols) != 3 ||
		cols[0].Title != "Name" || cols[1].Title != "Size" || cols[2].Title != "Modified" {
		t.Errorf("FilesSourceColumns() = %+v, want Name/Size/Modified columns", cols)
	}
}

func TestOpenFileDialog_TablesBoundViaFunctionSources(t *testing.T) {
	d := NewOpenFileDialog("ofd")
	// Build's // Data section binds both tables through the same functions
	// the configure-data dialog offers — a single owner, so selecting the
	// Function Call binding resolves to the identical source instead of
	// being overridden by construction.
	if d.placesList.Source() != d.PlacesSource() {
		t.Errorf("places table not bound via PlacesSource()")
	}
	if d.fileList.Source() != d.FilesSource() {
		t.Errorf("files table not bound via FilesSource()")
	}
}

func TestOpenFileDialog_FileTableHasSortableColumns(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	// The sort headers are the table's own column headers, not a button
	// strip above it: Table variant, visible header, three sortable columns.
	if d.fileList.Variant() != inputs.TreeTable {
		t.Errorf("file table variant = %v, want TreeTable", d.fileList.Variant())
	}
	if d.fileList.SuppressHeader {
		t.Error("file table SuppressHeader = true; headers would not paint")
	}
	cols := d.fileList.Columns()
	want := []string{"Name", "Size", "Modified"}
	if len(cols) != len(want) {
		t.Fatalf("file table columns = %d, want %d (Name/Size/Modified)", len(cols), len(want))
	}
	for i, w := range want {
		if cols[i].Title != w {
			t.Errorf("column %d title = %q, want %q", i, cols[i].Title, w)
		}
		if !cols[i].Sortable {
			t.Errorf("column %d (%s) is not Sortable", i, w)
		}
	}
	// The table keeps its granted height and scrolls internally: without
	// OverflowAuto it reports its full content height and long folders
	// clip with no scrollbar.
	if d.fileList.OverflowY != inputs.OverflowAuto {
		t.Errorf("file table OverflowY = %v, want OverflowAuto", d.fileList.OverflowY)
	}
}

func TestOpenFileDialog_FileTableScrollsLongFolders(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	for i := 0; i < 40; i++ {
		mustWriteFile(t, filepath.Join(root, fmt.Sprintf("extra%02d.txt", i)), "x")
	}
	d.refreshCurrentDir()
	d.Layout(d.Bounds())
	if got := d.fileList.TotalRowsHeight(); got <= d.fileList.Bounds().H {
		t.Fatalf("content height too small for scroll premise")
	}
	before := d.fileList.ScrollY
	d.fileList.SetScrollOffset(0, 100000)
	if d.fileList.ScrollY <= before {
		t.Errorf("ScrollY stuck at %d after scrolling a long folder", d.fileList.ScrollY)
	}
}

func TestOpenFileDialog_HeaderSortOrdersEntries(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	mustWriteFile(t, filepath.Join(root, "big.bin"), "0123456789")
	d.refreshCurrentDir()
	// Sort by Size (column 1), ascending — the same state a header click
	// publishes through SubscribeSortChanged.
	d.toggleSort(sortBySize)
	files := nonDirNames(d)
	if got, want := files[len(files)-1], "big.bin"; got != want {
		t.Errorf("after size-asc header sort, last file = %q, want %q", got, want)
	}
	// A second sort on Size flips to descending.
	d.toggleSort(sortBySize)
	files = nonDirNames(d)
	if got, want := files[0], "big.bin"; got != want {
		t.Errorf("after size-desc header sort, first file = %q, want %q", got, want)
	}
	// A programmatic sort still drives the header caret.
	d.toggleSort(sortByModified)
	if d.fileList.SortColumn != 2 || d.fileList.SortDir != inputs.SortAsc {
		t.Errorf("after toggleSort(modified): header = (%d, %v), want (2, Asc)",
			d.fileList.SortColumn, d.fileList.SortDir)
	}
}

func TestOpenFileDialog_PlaceClickRefreshesFiles(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	mustWriteFile(t, filepath.Join(dirA, "a.txt"), "")
	mustWriteFile(t, filepath.Join(dirB, "b.txt"), "")

	d := NewOpenFileDialog("placeclick")
	d.Places = []Place{{Label: "DirA", Path: dirA}, {Label: "DirB", Path: dirB}}
	d.InitialDir = dirA
	d.Show(900, 700)
	t.Cleanup(d.Dispose)
	d.Layout(d.Bounds())

	if !hasName(d, "a.txt") {
		t.Fatalf("setup: a.txt missing, got %v", visibleNames(d))
	}
	// Click the DirB row through the Tree's own mouse path (hit-test,
	// select, OnSelect) rather than calling the handler directly.
	cy, ok := d.placesList.RowCenterY(1)
	if !ok {
		t.Fatal("RowCenterY(1) failed on the places list")
	}
	pt := render.Point{X: d.placesList.Bounds().X + 10, Y: cy}
	if got := d.placesList.RowAt(pt); got != 1 {
		t.Fatalf("RowAt(click point) = %d, want 1", got)
	}
	d.placesList.OnMouseDown(&core.MouseEvent{Pos: pt, ScreenPos: pt, Button: core.MouseButtonLeft})
	d.Layout(d.Bounds())

	if d.CurrentDir() != dirB {
		t.Errorf("after clicking DirB: CurrentDir = %q, want %q", d.CurrentDir(), dirB)
	}
	if !hasName(d, "b.txt") {
		t.Errorf("after clicking DirB: b.txt missing; files=%v", visibleNames(d))
	}
	if got := len(d.fileList.VisibleNodes()); got != 1 {
		t.Errorf("visible file rows = %d, want 1", got)
	}
}

func TestOpenFileDialog_ReadErrorFlagsPath(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	d.ReadDir = func(string) ([]FileEntry, error) {
		return nil, errReadBoom
	}
	d.Navigate(filepath.Join("no", "such", "dir"))
	if len(d.fileEntries) != 0 {
		t.Errorf("fileEntries on read error = %v, want empty", visibleNames(d))
	}
	// A failed read used to surface as a bare empty pane under a
	// healthy-looking path; the path field must flag it instead.
	if !d.pathInput.Error() {
		t.Error("pathInput.Error not set after a failed Navigate")
	}
	// Recovery clears the flag.
	d.ReadDir = DefaultReadDir
	d.Navigate(root)
	if d.pathInput.Error() {
		t.Error("pathInput.Error stuck after a successful Navigate")
	}
	if !hasName(d, "a.go") {
		t.Errorf("after recovery: a.go missing; files=%v", visibleNames(d))
	}
}

func TestOpenFileDialog_BottomMarginMatchesSides(t *testing.T) {
	d := NewOpenFileDialog("margins")
	// The embedded Dialog reserves no footer for a content-owned action
	// row; the content root carries a bottom-only padding so Cancel / Open
	// sit one side-margin above the dialog's bottom edge.
	root, ok := core.FindByID(d, d.ID()+".root").(*inputs.Container)
	if !ok {
		t.Fatal("content root not found")
	}
	if got := root.EffectivePadding().Bottom; got != d.Padding {
		t.Errorf("content bottom padding = %d, want dialog Padding %d", got, d.Padding)
	}
}

// assertFileCellsLaidOut fails when any of the file table's current cell
// widgets lacks bounds: such a cell paints nothing, so the row reads as a
// blank (but still selectable/hoverable) strip.
func assertFileCellsLaidOut(t *testing.T, d *OpenFileDialog) {
	t.Helper()
	cells := d.fileList.Children()
	if len(cells) == 0 {
		t.Fatal("file table has no cell widgets (rows cannot paint)")
	}
	for _, c := range cells {
		if b := c.Bounds(); b.W <= 0 || b.H <= 0 {
			t.Errorf("cell %v has empty bounds %v (row paints blank)", c.ID(), b)
		}
	}
}

func TestOpenFileDialog_RowsStayPaintableAcrossRefresh(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Layout(d.Bounds())
	assertFileCellsLaidOut(t, d)

	// A background refresh between frames (fsnotify firing on a busy
	// folder) republishes the same entries through a source Reload, which
	// mints fresh nodes and drops the cell cache. The dialog only
	// re-lays-out when the content height changes, so without an
	// in-place layout here the fresh cells keep zero bounds: headers and
	// selection washes (which need no cells) still paint while every row
	// goes blank.
	d.refreshCurrentDir()
	assertFileCellsLaidOut(t, d)

	// Same guarantee across a real navigate with no manual layout.
	d.Navigate(filepath.Join(d.CurrentDir(), "sub"))
	assertFileCellsLaidOut(t, d)
}

func TestOpenFileDialog_NewFolderSelectsAndScrolls(t *testing.T) {
	root := t.TempDir()
	// Enough leading directories that a last-sorted new folder starts
	// below the fold: without a scroll-into-view it stays invisible.
	for i := 0; i < 40; i++ {
		mustMkdirAll(t, filepath.Join(root, fmt.Sprintf("a%02d", i)))
	}

	d := NewOpenFileDialog("newfolder")
	d.InitialDir = root
	d.OnCreateDir = func(parent, name string) error {
		return os.Mkdir(filepath.Join(parent, name), 0o755)
	}
	d.Show(900, 700)
	t.Cleanup(d.Dispose)
	d.Layout(d.Bounds())
	if got := d.fileList.TotalRowsHeight(); got <= d.fileList.Bounds().H {
		t.Fatalf("premise: content height %d fits viewport %d", got, d.fileList.Bounds().H)
	}

	d.nameInput.SetText("zzz")
	d.handleNewFolder()

	idx := indexByName(d, "zzz")
	if idx < 0 {
		t.Fatalf("fresh folder missing after create; files=%v", visibleNames(d))
	}
	n := d.FileNodeAt(idx)
	if n == nil {
		t.Fatal("no live node for the fresh folder")
	}
	if !d.fileList.IsSelected(n) {
		t.Error("fresh folder row not selected after create")
	}
	if got := d.nameInput.Text(); got != "zzz" {
		t.Errorf("filename field = %q, want zzz", got)
	}
	// The row must sit fully inside the viewport now.
	fl := d.fileList
	row := -1
	for i, v := range fl.VisibleNodes() {
		if v == n {
			row = i
			break
		}
	}
	cy, ok := fl.RowCenterY(row)
	if !ok {
		t.Fatal("RowCenterY failed on the fresh folder row")
	}
	top := fl.HeaderTop()
	vh := fl.Bounds().H - (top - fl.Bounds().Y) - fl.HeaderHeightPx() - fl.RowOffset
	content := cy - top - fl.HeaderHeightPx() - fl.RowOffset + fl.ScrollY
	half := fl.RowHeightPx() / 2
	if rowTop, rowBot := content-half, content+half; rowTop < fl.ScrollY || rowBot > fl.ScrollY+vh {
		t.Errorf("fresh folder row [%d,%d] outside viewport [%d,%d]",
			rowTop, rowBot, fl.ScrollY, fl.ScrollY+vh)
	}
}

func TestOpenFileDialog_SortThenClickHitsSortedFile(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	mustWriteFile(t, filepath.Join(root, "big.bin"), "0123456789")
	d.refreshCurrentDir()
	d.toggleSort(sortBySize)
	d.toggleSort(sortBySize)
	idx := indexByName(d, "big.bin")
	if idx < 0 {
		t.Fatal("big.bin missing after sorts")
	}
	n := d.FileNodeAt(idx)
	if n == nil {
		t.Fatal("no live node for big.bin")
	}
	d.fileList.ClearSelection()
	d.fileList.Select(n)
	d.handleFileSelect(d.indexOfFile(n))
	if got := d.nameInput.Text(); got != "big.bin" {
		t.Errorf("click after size-desc sort resolved %q, want big.bin (stale fileIndex)", got)
	}
}

func TestOpenFileDialog_SearchFiltersByName(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.searchQuery = "a.go"
	d.applyFilterAndHidden()
	if names := visibleNames(d); !equalStringSlices(names, []string{"a.go"}) {
		t.Errorf("search visible = %v, want [a.go]", names)
	}
}

// ---- helpers ----

func indexByName(d *OpenFileDialog, name string) int {
	for i, e := range d.fileEntries {
		if e.Name == name {
			return i
		}
	}
	return -1
}

// mustFileNode resolves fileEntries[idx] to its live tree node, failing
// the test when the row hasn't paged in — node pointers churn across
// source reloads, so tests resolve by index on demand instead of holding
// them.
func mustFileNode(t *testing.T, d *OpenFileDialog, idx int) *inputs.TreeNode {
	t.Helper()
	n := d.FileNodeAt(idx)
	if n == nil {
		t.Fatalf("no live node for fileEntries[%d]", idx)
	}
	return n
}

func visibleNames(d *OpenFileDialog) []string {
	out := make([]string, len(d.fileEntries))
	for i, e := range d.fileEntries {
		out[i] = e.Name
	}
	return out
}

func nonDirNames(d *OpenFileDialog) []string {
	out := []string{}
	for _, e := range d.fileEntries {
		if !e.IsDir {
			out = append(out, e.Name)
		}
	}
	return out
}

func hasName(d *OpenFileDialog, name string) bool {
	return indexByName(d, name) >= 0
}

func hasChild(parent core.Widget, target core.Widget) bool {
	for _, c := range parent.Children() {
		if c == target {
			return true
		}
	}
	return false
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestOpenFileDialog_DirsOnlyAcceptsCurrentDir is the garnish Open Project
// regression: a dirs-only dialog rooted at InitialDir opens with no
// selection and an empty filename, yet the shown directory is a valid
// choice — Open must be enabled and accept() must yield it.
func TestOpenFileDialog_DirsOnlyAcceptsCurrentDir(t *testing.T) {
	d, root := newDialogWithTempTree(t)
	d.Mode = DialogDirsOnly
	d.fileList.ClearSelection()
	d.nameInput.SetText("")
	d.recomputeAcceptable()
	if !d.openBtn.Enabled {
		t.Fatal("Open disabled with no selection in DirsOnly mode")
	}
	var got []FileEntry
	d.OnAccept = func(es []FileEntry) { got = es }
	d.accept()
	if len(got) != 1 {
		t.Fatalf("OnAccept entries: got %d want 1", len(got))
	}
	if got[0].Path != root {
		t.Errorf("OnAccept path: got %q want %q", got[0].Path, root)
	}
	if !got[0].IsDir {
		t.Error("OnAccept entry is not a directory")
	}
}

// TestOpenFileDialog_FilesOnlyRejectsCurrentDir pins the other half: with
// no selection a files-only dialog still has nothing to accept, so Open
// stays disabled even though a current directory exists.
func TestOpenFileDialog_FilesOnlyRejectsCurrentDir(t *testing.T) {
	d, _ := newDialogWithTempTree(t)
	d.Mode = DialogFilesOnly
	d.fileList.ClearSelection()
	d.nameInput.SetText("")
	d.recomputeAcceptable()
	if d.openBtn.Enabled {
		t.Error("Open enabled with no selection in FilesOnly mode")
	}
}

func TestOpenFileDialog_SetFS_BrowsesMemFS(t *testing.T) {
	m := NewMemFS()
	if err := m.Seed(map[string]string{"/proj/a.txt": "", "/proj/sub/b.txt": ""}); err != nil {
		t.Fatal(err)
	}
	d := NewOpenFileDialog("ofd-mem")
	d.SetFS(m)
	d.InitialDir = "/proj"
	d.Show(900, 700)
	t.Cleanup(d.Dispose)

	names := map[string]bool{}
	for _, e := range d.fileEntries {
		names[e.Name] = true
	}
	if !names["a.txt"] || !names["sub"] || len(names) != 2 {
		t.Fatalf("entries = %v, want a.txt and sub", names)
	}
	if d.dw != nil {
		t.Fatal("disk watcher started for an FS-backed dialog")
	}
}

// TestOpenFileDialog_SetFS_KeepsSlashPaths pins that an FS-backed dialog does
// its path arithmetic with the path package: on Windows filepath would turn
// "/proj" into "\proj", which no fs.FS knows. It must hold on every OS, so the
// assertions are on the slash form itself.
func TestOpenFileDialog_SetFS_KeepsSlashPaths(t *testing.T) {
	m := NewMemFS()
	if err := m.Seed(map[string]string{"/proj/a.txt": "", "/proj/sub/b.txt": ""}); err != nil {
		t.Fatal(err)
	}
	d := NewOpenFileDialog("ofd-mem-slash")
	d.SetFS(m)
	d.InitialDir = "/proj/sub/../"
	d.Show(900, 700)
	t.Cleanup(d.Dispose)

	if d.CurrentDir() != "/proj" {
		t.Fatalf("CurrentDir = %q, want /proj", d.CurrentDir())
	}
	if d.history[d.historyIdx] != "/proj" {
		t.Fatalf("history = %q, want slash paths", d.history)
	}
	if d.treeRoot != "/proj" || d.dirTree.RootPath != "/proj" {
		t.Fatalf("tree rooted at %q (RootPath %q), want /proj", d.treeRoot, d.dirTree.RootPath)
	}

	// Typed relative name resolves inside the FS.
	e, ok := d.resolveTypedName("sub/b.txt")
	if !ok || e.Path != "/proj/sub/b.txt" || e.Name != "b.txt" || e.IsDir {
		t.Fatalf("resolveTypedName(sub/b.txt) = %+v, %v", e, ok)
	}
	if e, ok := d.resolveTypedName("/proj/sub"); !ok || !e.IsDir || e.Path != "/proj/sub" {
		t.Fatalf("resolveTypedName(/proj/sub) = %+v, %v", e, ok)
	}
	if _, ok := d.resolveTypedName("missing.txt"); ok {
		t.Fatal("resolved a name the FS does not hold")
	}

	// Typed path, relative to the current directory.
	d.pathInput.SetText("sub")
	d.handlePathSubmit()
	if d.CurrentDir() != "/proj/sub" {
		t.Fatalf("after typing sub, CurrentDir = %q", d.CurrentDir())
	}
	if len(d.fileEntries) != 1 || d.fileEntries[0].Name != "b.txt" {
		t.Fatalf("entries = %+v, want b.txt", d.fileEntries)
	}
	if e, ok := d.currentDirEntry(); !ok || e.Path != "/proj/sub" || e.Name != "sub" {
		t.Fatalf("currentDirEntry = %+v, %v", e, ok)
	}

	// Up, twice: /proj, then the FS root, then no further.
	d.goUp()
	if d.CurrentDir() != "/proj" {
		t.Fatalf("up from /proj/sub = %q", d.CurrentDir())
	}
	d.goUp()
	if d.CurrentDir() != "/" {
		t.Fatalf("up from /proj = %q", d.CurrentDir())
	}
	d.goUp()
	if d.CurrentDir() != "/" {
		t.Fatalf("up from root = %q", d.CurrentDir())
	}
	for _, h := range d.history {
		if strings.Contains(h, `\`) {
			t.Fatalf("history holds an OS path: %q", d.history)
		}
	}

	// A reused dialog re-seeds inside the FS, and with no InitialDir starts at
	// the FS root rather than the host's home.
	d.InitialDir = "/proj"
	d.Show(900, 700)
	if d.CurrentDir() != "/proj" || len(d.fileEntries) != 2 {
		t.Fatalf("reused: CurrentDir=%q entries=%d", d.CurrentDir(), len(d.fileEntries))
	}
	d.InitialDir = ""
	d.Show(900, 700)
	if d.CurrentDir() != "/" {
		t.Fatalf("reused with no InitialDir: CurrentDir = %q, want /", d.CurrentDir())
	}
}
