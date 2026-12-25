package files

import (
	"errors"
	"fmt"
	"io/fs"
)

// BatchOpKind says what one BatchOp does.
type BatchOpKind int

const (
	BatchWrite  BatchOpKind = iota // write Data to Path, as FS.WriteFile
	BatchRemove                    // remove Path, as FS.Remove
	BatchRename                    // move Path to NewPath, as FS.Rename
)

// BatchOp is one change in a batch.
type BatchOp struct {
	Kind    BatchOpKind
	Path    string
	NewPath string // BatchRename only
	Data    []byte // BatchWrite only
}

// BatchResult reports how a batch ended. Err is nil when every op applied.
// PathErrs, keyed by BatchOp.Path as given, names the refused paths when the
// backend can tell; it may be empty while Err is not.
type BatchResult struct {
	Err      error
	PathErrs map[string]error
}

// Batcher is an optional interface implemented by FS backends that can apply
// writes, removes and renames as one all-or-nothing change.
//
// **invariant:** ops take effect in order, each seeing those before it.
// **invariant:** when BatchResult.Err is non-nil nothing was applied.
// **invariant:** done is invoked exactly once, on the UI goroutine like the
// other FS calls.
// **invariant:** Changes fires after a successful batch, never after a failed
// one.
type Batcher interface {
	WriteBatch(ops []BatchOp, done func(BatchResult))
}

// ErrBatchNotAttempted marks, in BatchResult.PathErrs, the paths ApplyBatch
// left alone because an earlier op failed.
var ErrBatchNotAttempted = errors.New("files: not attempted after an earlier failure")

// ApplyBatch applies ops to fsys: through WriteBatch when fsys is a Batcher,
// else one call at a time.
//
// The one-at-a-time path is NOT atomic. It stops at the first failure, since a
// later op may depend on it (removing the source of a write that failed), and
// the ops before it stay applied even though Err is non-nil. PathErrs then
// holds the failed op's error, and ErrBatchNotAttempted for the other paths of
// the ops after it; every op on a path absent from PathErrs was applied.
//
// done is invoked exactly once, on the UI goroutine.
func ApplyBatch(fsys FS, ops []BatchOp, done func(BatchResult)) {
	if b, ok := fsys.(Batcher); ok {
		b.WriteBatch(ops, done)
		return
	}
	var next func(i int)
	next = func(i int) {
		if i == len(ops) {
			done(BatchResult{})
			return
		}
		op := ops[i]
		then := func(err error) {
			if err == nil {
				next(i + 1)
				return
			}
			pathErrs := map[string]error{op.Path: err}
			for _, rest := range ops[i+1:] {
				if _, seen := pathErrs[rest.Path]; !seen {
					pathErrs[rest.Path] = ErrBatchNotAttempted
				}
			}
			done(BatchResult{Err: err, PathErrs: pathErrs})
		}
		switch op.Kind {
		case BatchWrite:
			fsys.WriteFile(op.Path, op.Data, then)
		case BatchRemove:
			fsys.Remove(op.Path, then)
		case BatchRename:
			fsys.Rename(op.Path, op.NewPath, then)
		default:
			then(unknownBatchOp(op))
		}
	}
	next(0)
}

// unknownBatchOp is the refusal of an op whose Kind names no operation.
func unknownBatchOp(op BatchOp) error {
	return &fs.PathError{Op: fmt.Sprintf("batch op %d", op.Kind), Path: op.Path, Err: fs.ErrInvalid}
}
