// Package files provides file-system UI over one async contract, FS.
//
// FS is the backend-agnostic interface (ReadDir, ReadFile, WriteFile, Mkdir,
// Remove, Rename, Changes) with slash-separated paths rooted at "/". MemFS is
// the in-memory implementation; disk and network backends live in the host. A
// Ref names a snapshot within a versioned backend ("" is the current view).
// A backend may also implement Refser, Ordered (its listings are already in
// display order) and Batcher (all-or-nothing changes; ApplyBatch falls back to
// single calls).
//
// FileExplorer is the tree browser; bind it to an FS with SetFS.
// FSTreeSource adapts an FS to the tree's data source. OpenFileDialog is the
// modal picker built on dialogs.Dialog: it reads the host disk by default
// (DefaultReadDir) and browses any synchronous FS after SetFS. Disk-backed
// widgets share one directory watcher (see DirWatcher); without the
// files/watch leaf there is no live refresh — Close hides a dialog
// and Dispose releases its watchers.
//
// **invariant:** none — see individual exported symbols.
package files
