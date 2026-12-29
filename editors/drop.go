package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

// DropSource says what something that is dragged in the window becomes when it is
// dropped into the text: a file of the explorer a link to it, a person of a list
// their name. Files from outside the window go to OnInsertImage instead.
type DropSource struct {
	// Types are the payload types taken (dnd.Payload.Type), such as files.DragPayloadType.
	Types []string
	// Source answers what to put in, written in the editor's flavor, or "" to refuse
	// the payload. It is asked while the payload is over the text, so it must not wait.
	Source func(payload any) string
}

var _ dnd.DropTarget = (*Editor)(nil)

// AcceptedTypes implements dnd.DropTarget.
func (e *Editor) AcceptedTypes() []string {
	if e.Drop.Source == nil || !e.effectiveEditable() {
		return nil
	}
	return e.Drop.Types
}

// OnDragEnter implements dnd.DropTarget.
func (e *Editor) OnDragEnter(*core.DragEvent) {}

// OnDragOver implements dnd.DropTarget: a caret shows where a drop would go.
func (e *Editor) OnDragOver(ev *core.DragEvent) {
	ev.Accept = len(e.AcceptedTypes()) > 0 && e.Drop.Source(ev.Payload) != ""
	if !ev.Accept {
		e.endDrag()
		return
	}
	if !e.dropping {
		e.dropping, e.beforeDrag = true, e.Selection
	}
	e.Selection = collapsedSelection(e.dropPosition(ev.Pos))
	e.Repaint()
}

// OnDragLeave implements dnd.DropTarget: the caret goes back to where it was.
func (e *Editor) OnDragLeave(*core.DragEvent) { e.endDrag() }

func (e *Editor) endDrag() {
	if !e.dropping {
		return
	}
	e.dropping = false
	e.Selection = e.beforeDrag
	e.clampSelectionToDoc()
	e.Repaint()
}

// OnDrop implements dnd.DropTarget: what the host makes of the payload goes in at the
// pointer, as one step to undo, and writing goes on behind it.
func (e *Editor) OnDrop(ev *core.DropEvent) bool {
	e.endDrag()
	if len(e.AcceptedTypes()) == 0 {
		return false
	}
	src := e.Drop.Source(ev.Payload)
	if src == "" {
		return false
	}
	e.Selection = collapsedSelection(e.dropPosition(ev.Pos))
	if isMarkdownFamilyFlavor(e.Flavor) && !e.inCodeBlock(e.Selection.Focus.NodeID) {
		e.InsertBlocks(e.Flavor.Parse(src).Children())
	} else {
		e.beginUndoGroup()
		at := e.Selection.Focus
		for i, line := range strings.Split(src, "\n") {
			if i > 0 {
				e.SplitNode(e.Selection.Focus)
				at = e.Selection.Focus
			}
			e.InsertText(at, line)
		}
		e.endUndoGroup()
	}
	e.AcceptFocus()
	return true
}

func (e *Editor) dropPosition(at render.Point) Position {
	return e.caretFromPoint(render.Point{X: at.X - e.Bounds().X, Y: at.Y - e.Bounds().Y})
}
