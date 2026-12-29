package files

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func (fe *FileExplorer) StartDrag(_ render.Point) *dnd.Payload {
	// No drag when moving is disabled or unhonorable — a drag that could never
	// drop is a dead affordance.
	if !fe.DragToMove || fe.OnMove == nil {
		return nil
	}
	sel := fe.SelectedEntries()
	if len(sel) == 0 {
		return nil
	}
	return &dnd.Payload{Type: DragPayloadType, Data: sel}
}

// DragPayloadType is the payload type of rows dragged out of a FileExplorer; the data is
// a []FileEntry. Another widget that takes files names it among the types it accepts
// (inputs.Tree.AcceptedRowTypes), as an outline of documents does.
const DragPayloadType = "application/x-glimmer-files"

// AcceptedTypes advertises the file payload only when a move could actually
// land — moving is enabled and OnMove is wired — so a disabled explorer is not
// even a phantom drop target.
func (fe *FileExplorer) AcceptedTypes() []string {
	if !fe.DragToMove || fe.OnMove == nil {
		return nil
	}
	return []string{DragPayloadType}
}

func (fe *FileExplorer) OnDragEnter(_ *core.DragEvent) {}

func (fe *FileExplorer) OnDragOver(ev *core.DragEvent) {
	row := fe.RowAt(ev.Pos)
	_, dir := fe.dropTargetFor(row)
	srcs, _ := ev.Payload.([]FileEntry)
	ev.Accept = fe.DragToMove && fe.OnMove != nil && dir != "" && !fe.movingIntoSelf(srcs, dir)
	fe.dropTargetRow = row
	fe.dropTargetDir = dir
	fe.armSpring(row, srcs)
	fe.Repaint()
}

func (fe *FileExplorer) OnDragLeave(_ *core.DragEvent) {
	fe.dropTargetRow = -1
	fe.dropTargetDir = ""
	fe.clearSpring()
	fe.Repaint()
}

// armSpring (re)starts the spring-load dwell timer for the collapsed folder
// under the given visible row. Moving to a different eligible folder — or off
// any folder — restarts the count; staying put lets Update accumulate frames
// toward SpringOpenDelay.
func (fe *FileExplorer) armSpring(row int, srcs []FileEntry) {
	node := fe.springCandidate(row, srcs)
	if node != fe.springNode {
		fe.springNode = node
		fe.springFrames = 0
	}
}

// springCandidate returns the folder a drag hovering the given row could spring
// open: the row's own node when it is a collapsed directory with something to
// reveal and a drop into it wouldn't be a no-op / cycle. Files, the root of an
// already-expanded folder, and out-of-range rows return nil.
func (fe *FileExplorer) springCandidate(row int, srcs []FileEntry) *inputs.TreeNode {
	visible := fe.VisibleNodes()
	if row < 0 || row >= len(visible) {
		return nil
	}
	node := visible[row]
	e, ok := fe.entryFor(node)
	if !ok || !e.IsDir || node.Expanded {
		return nil
	}
	// An already-loaded empty folder still carries HasUnloadedChildren=false
	// and no materialised children; springing it open would reveal nothing,
	// so only folders that may hold something are candidates. (In source
	// mode node.Children is not the child store — HasUnloadedChildren,
	// driven by the row's HasKids, is.)
	if !node.HasUnloadedChildren {
		return nil // an empty folder has nothing to spring open
	}
	if fe.movingIntoSelf(srcs, e.Path) {
		return nil // the drag can't land here anyway
	}
	return node
}

// clearSpring drops any pending spring-load timer.
func (fe *FileExplorer) clearSpring() {
	fe.springNode = nil
	fe.springFrames = 0
}

// tickSpring advances the spring-load dwell counter each frame and expands the
// hovered collapsed folder once the drag has rested on it for SpringOpenDelay
// frames. A no-op unless OnDragOver armed a target during a drag, so it costs
// nothing when nothing is being dragged.
func (fe *FileExplorer) tickSpring() {
	if fe.springNode == nil || fe.SpringOpenDelay <= 0 {
		return
	}
	fe.springFrames++
	if fe.springFrames < fe.SpringOpenDelay {
		return
	}
	node := fe.springNode
	fe.clearSpring()
	if node.Expanded {
		return
	}
	fe.ToggleExpand(node)
	fe.Repaint()
}

func (fe *FileExplorer) OnDrop(ev *core.DropEvent) bool {
	fe.clearSpring()
	row := fe.RowAt(ev.Pos)
	_, dir := fe.dropTargetFor(row)
	srcs, _ := ev.Payload.([]FileEntry)
	fe.dropTargetRow = -1
	fe.dropTargetDir = ""
	if !fe.DragToMove || fe.OnMove == nil || dir == "" || fe.movingIntoSelf(srcs, dir) {
		return false
	}
	if err := fe.OnMove(srcs, dir); err != nil {
		return false
	}
	parents := map[string]bool{dir: true}
	for _, s := range srcs {
		parents[fe.dirOf(s.Path)] = true
	}
	for p := range parents {
		fe.reloadDir(p)
	}
	return true
}

// dropTargetFor resolves the destination directory for a drop on the given
// visible row: a folder row targets the folder itself (drop moves into it); a
// file row targets that file's parent directory (drop lands as a sibling — the
// "between files" case). Returns (nil, "") only for an out-of-range row.
func (fe *FileExplorer) dropTargetFor(row int) (*inputs.TreeNode, string) {
	if row < 0 || row >= len(fe.VisibleNodes()) {
		return nil, ""
	}
	node := fe.VisibleNodes()[row]
	e, ok := fe.entryFor(node)
	if !ok {
		return nil, ""
	}
	if e.IsDir {
		return node, e.Path
	}
	return node, fe.dirOf(e.Path)
}

func (fe *FileExplorer) movingIntoSelf(srcs []FileEntry, dir string) bool {
	cleanDir := fe.cleanPath(dir)
	sep := fe.sep()
	for _, s := range srcs {
		sp := fe.cleanPath(s.Path)
		if sp == cleanDir {
			return true
		}
		if fe.dirOf(sp) == cleanDir {
			return true
		}
		if strings.HasPrefix(cleanDir+sep, sp+sep) {
			return true
		}
	}
	return false
}
