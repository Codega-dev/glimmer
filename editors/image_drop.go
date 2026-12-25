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
	if !e.effectiveEditable() {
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
	inserted := ""
	insertCount := 0
	for _, f := range ev.Files {
		if f.Err != nil || len(f.Data) == 0 {
			continue
		}
		ext := strings.TrimPrefix(filepath.Ext(f.Name), ".")
		if !isImageFileExt(ext) {
			continue
		}
		if eb, err := e.insertImageBytes(f.Data, ext, "", "", insertIdx); err == nil && eb != nil {
			insertCount++
			inserted = eb.NodeID()
			insertIdx++
		}
	}
	e.endUndoGroup()
	// Exactly one image landed from the drop: open the dialog so the writer
	// names the file and fills the alt text. Several images open nothing.
	if insertCount == 1 {
		e.maybeAutoOpenImageDialog(inserted)
	}
	ev.Handled = true
}

var _ core.FileDropTarget = (*Editor)(nil)
