package files

import (
	"path/filepath"
	"strings"
)

// DirWatcher owns the live-refresh subscription for one widget: the
// filesystem changes drained into a dirty(dir) callback. FileExplorer and
// OpenFileDialog each hold one.
//
// The base files package ships a no-op watcher: without the leaf,
// directories never report live changes (the widgets still load, refresh
// on expand/navigation, and react to FS Changes subscriptions — only the
// host-disk live refresh is inert). Importing the leaf
// (github.com/ricochet2200/glimmer/files/watch) opts back into fsnotify-backed
// watching via RegisterWatcherFactory; see the leaf's doc for the pattern.
// This mirrors the editors leaves (editors/golang, editors/docx,
// editors/lsp): the default path stays free of the heavy dependency and
// behaves sensibly, the leaf registers itself.
//
// **invariant:** Stop is idempotent and every other method is safe to call
// on a stopped or never-started watcher; a call can never panic or block
// the UI goroutine.
type DirWatcher interface {
	// Start adds dir to the watch set. Safe to call more than once for
	// the same dir.
	Start(dir string)
	// SwitchTo drops every currently watched directory and watches only
	// dir.
	SwitchTo(dir string)
	// RemoveSubtree drops dir and every watched path nested under it.
	RemoveSubtree(dir string)
	// Stop tears down the watcher. Idempotent.
	Stop()
	// Watching reports whether live refresh is active (the leaf's
	// fsnotify handle is up). The no-op watcher always reports false.
	Watching() bool
}

// watcherFactory, when non-nil, builds the live watcher. Set by the
// files/watch leaf's init (blank import) via
// RegisterWatcherFactory; hosts that prefer an explicit constructor call
// watch.New and pass it to SetWatcherFactory themselves.
var watcherFactory func(dirty func(dir string)) DirWatcher

// RegisterWatcherFactory installs the constructor newDirWatcher uses. Called
// by the watch leaf's init; hosts wiring the leaf explicitly call it with
// watch.New. Passing nil restores the no-op default.
func RegisterWatcherFactory(f func(dirty func(dir string)) DirWatcher) {
	watcherFactory = f
}

// newDirWatcher returns a DirWatcher reporting directory changes to dirty.
// Without the leaf it is the no-op watcher (no fsnotify, never fires);
// with the leaf's blank import it is the fsnotify-backed watcher.
func newDirWatcher(dirty func(dir string)) DirWatcher {
	if watcherFactory != nil {
		return watcherFactory(dirty)
	}
	return &noopDirWatcher{dirty: dirty, watched: map[string]bool{}}
}

// noopDirWatcher is the default DirWatcher: it tracks the watch set so
// SwitchTo/RemoveSubtree/Stop keep their set semantics, but it never
// watches anything and never calls dirty. Best-effort by design: callers
// keep working without live refresh.
type noopDirWatcher struct {
	dirty   func(dir string)
	watched map[string]bool
}

func (w *noopDirWatcher) Start(dir string) { w.watched[dir] = true }

func (w *noopDirWatcher) SwitchTo(dir string) {
	w.watched = map[string]bool{dir: true}
}

func (w *noopDirWatcher) RemoveSubtree(dir string) {
	sep := string(filepath.Separator)
	for p := range w.watched {
		if p == dir || strings.HasPrefix(p, dir+sep) {
			delete(w.watched, p)
		}
	}
}

func (w *noopDirWatcher) Stop() { w.watched = map[string]bool{} }

func (w *noopDirWatcher) Watching() bool { return false }
