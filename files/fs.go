package files

import "github.com/ricochet2200/glimmer/core"

// Ref identifies a snapshot within a versioned backend (a git worktree, a
// content-addressed version, a named branch). The empty string always means
// "the current or default view" and is the correct value for single-snapshot
// backends (MemFS) and for callers that have not selected a draft.
//
// Refs are backend-specific opaque strings. Code that does not need to
// distinguish versions passes "" and works against every FS implementation.
type Ref string

// Refser is an optional interface implemented by FS backends that can
// enumerate available refs for a path (branches, worktrees, versions). Callers
// type-assert to Refser before calling Refs; backends that don't support refs
// (MemFS) need not implement it.
//
// **invariant:** none — see individual exported symbols.
type Refser interface {
	// Refs lists the refs available for path. The empty path returns the refs
	// for the whole tree.
	Refs(path string, done func([]Ref, error))
}

// FSChangeKind classifies a mutation an FS broadcasts on its Changes
// publisher.
type FSChangeKind int

const (
	// FSChangeWrite: the file at Path was created or its contents changed.
	FSChangeWrite FSChangeKind = iota
	// FSChangeRemove: the file or directory at Path was removed.
	FSChangeRemove
	// FSChangeReload: coarse fallback — re-list the directory at Path
	// ("" = the whole tree). Backends that can't compute a precise delta
	// (or that learn about external edits in bulk) publish this.
	FSChangeReload
)

// FSChange is one change an FS reports after a mutation it performed or an
// external edit it observed. Path is slash-separated (see FS).
type FSChange struct {
	Kind FSChangeKind
	Path string
}

// FS is glimmer's async, backend-agnostic file-system contract. A widget
// binds to an FS for a directory tree it can list, read, and write without
// caring whether the bytes live on local disk, in memory, behind an HTTP
// API, or in object storage.
//
// The shape mirrors data.Source: every operation is asynchronous — it
// returns immediately and invokes done later, possibly from a background
// goroutine. Consumers that own a per-frame tick call Poll() (if the FS
// also implements data.Poller) on the UI goroutine to drain results
// without racing the draw path.
//
// Paths are slash-separated and rooted at "/" regardless of host OS, so the
// same tree addresses identically across backends (the io/fs convention,
// which also maps cleanly onto object-storage keys). The FS owns all path
// interpretation; callers never assemble backend-specific paths.
//
// Writes target whatever namespace the concrete FS was constructed for — a
// local directory, a bucket prefix, or a server-side "draft" overlay. That
// coordinate is baked into the handle, never passed per call, so a single
// FS instance always reads and writes one consistent view. Selecting a
// different view (e.g. switching drafts) means binding to a different FS.
//
// **invariant:** done is invoked exactly once per call, even on error.
// **invariant:** every Path an FS reports on Changes, and every Path it
// returns in a FileEntry, is addressable by a subsequent call on the same
// FS (the namespace a handle reads is the namespace it writes).
type FS interface {
	// ReadDir lists the directory at path at the given ref. Entry Paths are
	// absolute within this FS (suitable to pass straight back to
	// ReadDir/ReadFile). Pass "" for the current/default view; backends that
	// don't support versioning ignore ref.
	ReadDir(path string, ref Ref, done func([]FileEntry, error))
	// ReadFile returns the contents of the file at path at the given ref.
	// Pass "" for the current/default view; backends that don't support
	// versioning ignore ref.
	ReadFile(path string, ref Ref, done func([]byte, error))
	// WriteFile creates or overwrites the file at path. Intermediate
	// directories are created as needed. On a versioned backend this writes
	// the working view, not a commit — publishing is a separate concern.
	WriteFile(path string, data []byte, done func(error))
	// Mkdir creates an empty directory at path. Backends that cannot
	// represent an empty directory (object stores, git) may treat this as a
	// no-op until a file is written beneath it; document the choice on the
	// implementation.
	Mkdir(path string, done func(error))
	// Remove deletes the file or (recursively) the directory at path.
	Remove(path string, done func(error))
	// Rename moves oldPath to newPath within this FS.
	Rename(oldPath, newPath string, done func(error))
	// Changes broadcasts mutations so bound widgets refresh the affected
	// subtree. The publisher fires on the UI goroutine (drained via Poll on
	// async backends).
	Changes() *core.Publisher[FSChange]
}

// Ordered is an optional interface implemented by FS backends whose ReadDir
// already returns display order. OpenFileDialog then does not sort it until a
// column sort is picked, and FileExplorer moves its rows when a re-read
// returns a different order.
//
// **invariant:** Ordered answers for one directory, so an FS can order some
// roots and not others, and answers without blocking.
type Ordered interface {
	// Ordered reports whether ReadDir(path) returns display order.
	Ordered(path string) bool
}

// listingOrdered reports whether fsys declares the listing of p ordered.
func listingOrdered(fsys FS, p string) bool {
	o, ok := fsys.(Ordered)
	return ok && o.Ordered(p)
}
