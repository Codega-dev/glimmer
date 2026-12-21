package core

import (
	"errors"

	"github.com/ricochet2200/glimmer/render"
)

// MaxDroppedFileBytes caps how much of a single dropped file glimmer reads into
// memory, so a stray multi-gigabyte drop cannot stall the UI frame.
const MaxDroppedFileBytes = 64 << 20

// ErrDroppedFileTooLarge is reported in DroppedFile.Err when a dropped file
// exceeds MaxDroppedFileBytes; its bytes are not read.
var ErrDroppedFileTooLarge = errors.New("core: dropped file is larger than MaxDroppedFileBytes")

// DroppedFile is one file delivered by a drop. Err set means Data is nil.
type DroppedFile struct {
	Name string
	Data []byte
	Err  error
}

// FileDropEvent describes files dropped on the window. Pos is in the receiving
// widget's coordinate space, the same space MouseEvent.Pos uses.
type FileDropEvent struct {
	Pos     render.Point
	Files   []DroppedFile
	Handled bool
}

// FileDropTarget is implemented by widgets that accept files dropped on the
// window. A drop is routed like a mouse press: it starts at the widget under
// the pointer and bubbles up Parent() until a target sets Handled.
//
// **invariant:** DropFiles runs on the UI goroutine.
// **invariant:** setting Handled stops the event bubbling further.
type FileDropTarget interface {
	DropFiles(ev *FileDropEvent)
}
