package files

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// fileRowPoint returns the screen-space centre of a file row.
func fileRowPoint(fe *FileExplorer, row int) render.ScreenPoint {
	return render.ScreenPoint{
		X: fe.Bounds().X + 100,
		Y: fe.Bounds().Y + fe.RowOffset - fe.ScrollY + row*fe.RowHeightPx() + fe.RowHeightPx()/2,
	}
}

// TestDoubleClickThroughDispatcher_OpensFile is the baseline: two rapid clicks
// on a file row, routed through the real Dispatcher (with the drag layer
// attached, as the live app runs), fire OnNodeActivate → openFile.
func TestDoubleClickThroughDispatcher_OpensFile(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	var opened []FileEntry
	fe.SubscribeOpenFile(func(e FileEntry) { opened = append(opened, e) })

	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.AttachDragLayer(dnd.NewController())

	p := fileRowPoint(fe, 2) // a.txt
	now := time.Now()
	d.SimulateMouseDown(fe, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(fe, core.MouseButtonLeft, p, 0, now)
	now = now.Add(120 * time.Millisecond)
	d.SimulateMouseDown(fe, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(fe, core.MouseButtonLeft, p, 0, now)

	if len(opened) != 1 {
		t.Fatalf("double-click a.txt: want 1 openFile, got %d", len(opened))
	}
}

// TestDoubleClickThroughDispatcher_RefreshBetweenClicks is the regression test
// for "clicking a file sometimes does nothing". The FileExplorer's filesystem
// watcher refreshes a directory (a keyed source reload) whenever anything
// touches it. If that lands between the two clicks of a double-click and the
// row's TreeNode — and therefore its cell widget — is recreated, the
// dispatcher's double-click detection (keyed on the hit widget instance) sees a
// different target on the second click and never fires the open gesture.
//
// Reloads reuse the TreeNode for an unchanged key, so the cell identity (and
// the selection) survive a background refresh and the double click still
// opens the file.
func TestDoubleClickThroughDispatcher_RefreshBetweenClicks(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	var opened []FileEntry
	fe.SubscribeOpenFile(func(e FileEntry) { opened = append(opened, e) })

	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.AttachDragLayer(dnd.NewController())

	p := fileRowPoint(fe, 2) // a.txt
	now := time.Now()
	d.SimulateMouseDown(fe, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(fe, core.MouseButtonLeft, p, 0, now)

	// A filesystem event lands between the two clicks: the watcher's Update
	// drains the pending dir and reloads it by key.
	fe.reloadAll()
	fe.Layout(fe.Bounds())

	now = now.Add(120 * time.Millisecond)
	d.SimulateMouseDown(fe, core.MouseButtonLeft, p, 0, now)
	d.SimulateMouseUp(fe, core.MouseButtonLeft, p, 0, now)

	if len(opened) != 1 {
		t.Fatalf("double-click with a refresh between clicks: want 1 openFile, got %d", len(opened))
	}
}

// TestRefreshPreservesNodeIdentity locks in the mechanism the regression above
// depends on: refreshing an unchanged tree keeps each row's *TreeNode pointer,
// so node-keyed state (cell cache, selection, the dispatcher's click target)
// stays valid across a background FS refresh.
func TestRefreshPreservesNodeIdentity(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	before := map[string]*inputs.TreeNode{}
	for _, n := range fe.VisibleNodes() {
		if e, ok := fe.entryFor(n); ok {
			before[e.Path] = n
		}
	}

	fe.reloadAll()

	for _, n := range fe.VisibleNodes() {
		e, ok := fe.entryFor(n)
		if !ok {
			continue
		}
		prior, seen := before[e.Path]
		if !seen {
			continue // a newly appeared path is allowed a fresh node
		}
		if prior != n {
			t.Fatalf("refresh recreated the node for %s; identity must be preserved", e.Path)
		}
	}
}
