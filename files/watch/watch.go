package watch

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	"github.com/ricochet2200/glimmer/files"
)

func init() {
	// Opt the live watcher back in: without this import the base files
	// package degrades to the no-op watcher.
	files.RegisterWatcherFactory(func(dirty func(dir string)) files.DirWatcher {
		return New(dirty)
	})
}

// Watcher owns an fsnotify.Watcher and the single goroutine that drains its
// Events/Errors channels, turning filesystem changes into a dirty(dir)
// callback. FileExplorer and OpenFileDialog each used to hand-roll this
// goroutine; both skip fsnotify.Write (a save shows up as a long run of
// Write events while the OS still holds the file open, so only the other
// ops — create/remove/rename — are treated as "reread this directory").
//
// dirty is called from the watcher's own goroutine, not the caller's update
// loop; callers stage a flag or a dirty-dir set behind their own mutex and
// drain it from Update(), as both OpenFileDialog and FileExplorer do.
//
// **invariant:** Stop closes stopCh before clearing watcher, and the loop
// goroutine selects on stopCh first, so a loop iteration can never read a
// nilled-out watcher.
type Watcher struct {
	dirty func(dir string)

	mu      sync.Mutex // guards watcher, stopCh and watched
	watcher *fsnotify.Watcher
	stopCh  chan struct{}
	watched map[string]bool
}

// New returns a Watcher reporting directory changes to dirty.
func New(dirty func(dir string)) *Watcher {
	return &Watcher{dirty: dirty, watched: map[string]bool{}}
}

// ensureLocked lazily creates the underlying watcher and goroutine. Best-effort:
// on fsnotify init failure the caller keeps working without live refresh.
func (w *Watcher) ensureLocked() {
	if w.watcher != nil {
		return
	}
	wch, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	w.watcher = wch
	w.stopCh = make(chan struct{})
	// Hand the goroutine the watcher and its stop channel rather than
	// letting it read the fields: Stop nils both, and a loop iteration
	// landing after that dereferenced nil and took the process down.
	go w.loop(wch, w.stopCh)
}

// Start adds dir to the watch set, creating the watcher first if needed.
// Safe to call more than once for the same dir.
func (w *Watcher) Start(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ensureLocked()
	w.addLocked(dir)
}

// addLocked makes sure fsnotify is watching dir and records it in watched.
// A path still in watched whose fsnotify watch was dropped is added again.
// w.mu must be held.
func (w *Watcher) addLocked(dir string) {
	if w.watcher == nil {
		return
	}
	if w.fsWatchesLocked(dir) {
		w.watched[dir] = true
		return
	}
	if err := w.watcher.Add(dir); err == nil {
		w.watched[dir] = true
	}
}

// SwitchTo drops every currently watched directory and watches only dir.
// Used by callers that track a single "current directory" (OpenFileDialog)
// rather than a set of independently expanded ones (FileExplorer, which
// uses Start/RemoveSubtree instead).
func (w *Watcher) SwitchTo(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ensureLocked()
	if w.watcher == nil {
		return
	}
	for p := range w.watched {
		_ = w.watcher.Remove(p)
		delete(w.watched, p)
	}
	w.addLocked(dir)
}

// RemoveSubtree drops dir and every watched path nested under it.
func (w *Watcher) RemoveSubtree(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.watcher == nil {
		return
	}
	w.removeSubtreeLocked(dir)
}

// removeSubtreeLocked drops dir and every watched path nested under it from
// both the fsnotify watch set and w.watched. w.mu must be held.
func (w *Watcher) removeSubtreeLocked(dir string) {
	sep := string(filepath.Separator)
	for p := range w.watched {
		if p == dir || strings.HasPrefix(p, dir+sep) {
			if w.watcher != nil {
				_ = w.watcher.Remove(p)
			}
			delete(w.watched, p)
		}
	}
}

// Stop tears down the goroutine and the watcher. Idempotent.
func (w *Watcher) Stop() {
	w.mu.Lock()
	stopCh := w.stopCh
	wch := w.watcher
	w.stopCh = nil
	w.watcher = nil
	w.watched = map[string]bool{}
	w.mu.Unlock()
	if stopCh != nil {
		close(stopCh)
	}
	if wch != nil {
		_ = wch.Close()
	}
}

// Watching reports whether the fsnotify handle is up.
func (w *Watcher) Watching() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.watcher != nil
}

// WatchList exposes the underlying fsnotify watch list for tests.
func (w *Watcher) WatchList() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.watcher == nil {
		return nil
	}
	return w.watcher.WatchList()
}

func (w *Watcher) loop(wch *fsnotify.Watcher, stop chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case ev, ok := <-wch.Events:
			if !ok {
				return
			}
			if ev.Op == fsnotify.Write {
				continue
			}
			if ev.Op&(fsnotify.Remove|fsnotify.Rename) != 0 {
				w.forgetRemovedDir(ev.Name)
			}
			w.dirty(filepath.Dir(ev.Name))
		case _, ok := <-wch.Errors:
			if !ok {
				return
			}
		}
	}
}

// forgetRemovedDir drops a watched directory (and anything watched beneath
// it) once fsnotify reports that it was removed or renamed. A path that is
// already watched again keeps its fresh watch.
func (w *Watcher) forgetRemovedDir(dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.watched[dir] {
		return
	}
	if w.watcher != nil && w.fsWatchesLocked(dir) {
		// The event was queued for an earlier incarnation of dir and a new
		// watch has since been added; keep it.
		return
	}
	w.removeSubtreeLocked(dir)
}

// fsWatchesLocked reports whether fsnotify's own watch list currently
// contains dir. w.mu must be held.
func (w *Watcher) fsWatchesLocked(dir string) bool {
	clean := filepath.Clean(dir)
	for _, p := range w.watcher.WatchList() {
		if filepath.Clean(p) == clean {
			return true
		}
	}
	return false
}
