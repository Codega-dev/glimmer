package editors

import (
	"path/filepath"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// DropFiles implements core.FileDropTarget: a drop of image files inserts them
// as their own blocks after the block under the pointer, in arrival order, as a
// single undo step. Non-image, errored, or host-refused files are skipped; a
// drop with no usable image file is left unhandled so it can bubble up.
func (e *Editor) DropFiles(ev *core.FileDropEvent) {
	if ev == nil {
		return
	}
	if !e.editable {
		return
	}
	if e.OnInsertImage == nil {
		return
	}
	// A drop is only handled when at least one file is a usable image.
	hasImage := false
	for _, f := range ev.Files {
		if f.Err != nil || len(f.Data) == 0 {
			continue
		}
		if !isImageFileExt(strings.TrimPrefix(filepath.Ext(f.Name), ".")) {
			continue
		}
		hasImage = true
		break
	}
	if !hasImage {
		return
	}

	// Resolve the top-level block under the pointer (caretFromPoint is the
	// same mapping a click uses). An empty or unresolvable position lands
	// after the last block.
	local := render.Point{X: ev.Pos.X - e.Bounds().X, Y: ev.Pos.Y - e.Bounds().Y}
	pos := e.caretFromPoint(local)

	insertIdx := len(e.Doc.Children())
	if pos.NodeID != "" {
		for i, b := range e.Doc.Children() {
			if FindNode(b, pos.NodeID) != nil {
				insertIdx = i + 1
				break
			}
		}
	}

	e.beginUndoGroup()
	for _, f := range ev.Files {
		if f.Err != nil || len(f.Data) == 0 {
			continue
		}
		ext := strings.TrimPrefix(filepath.Ext(f.Name), ".")
		if !isImageFileExt(ext) {
			continue
		}
		if _, err := e.insertImageBytes(f.Data, ext, "", "", insertIdx); err == nil {
			insertIdx++
		}
	}
	e.endUndoGroup()
	ev.Handled = true
}

var _ core.FileDropTarget = (*Editor)(nil)
