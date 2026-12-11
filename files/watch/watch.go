package watch

import (
	"path/filepath"
	"strings"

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

	watcher *fsnotify.Watcher
	stopCh  chan struct{}
	watched map[string]bool
}

// New returns a Watcher reporting directory changes to dirty.
func New(dirty func(dir string)) *Watcher {
	return &Watcher{dirty: dirty, watched: map[string]bool{}}
}

// ensure lazily creates the underlying watcher and goroutine. Best-effort:
// on fsnotify init failure the caller keeps working without live refresh.
func (w *Watcher) ensure() {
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
	w.ensure()
	if w.watcher == nil || w.watched[dir] {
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
	w.ensure()
	if w.watcher == nil {
		return
	}
	for p := range w.watched {
		_ = w.watcher.Remove(p)
		delete(w.watched, p)
	}
	if err := w.watcher.Add(dir); err == nil {
		w.watched[dir] = true
	}
}

// RemoveSubtree drops dir and every watched path nested under it.
func (w *Watcher) RemoveSubtree(dir string) {
	if w.watcher == nil {
		return
	}
	sep := string(filepath.Separator)
	for p := range w.watched {
		if p == dir || strings.HasPrefix(p, dir+sep) {
			_ = w.watcher.Remove(p)
			delete(w.watched, p)
		}
	}
}

// Stop tears down the goroutine and the watcher. Idempotent.
func (w *Watcher) Stop() {
	if w.stopCh != nil {
		close(w.stopCh)
		w.stopCh = nil
	}
	if w.watcher != nil {
		_ = w.watcher.Close()
		w.watcher = nil
	}
	w.watched = map[string]bool{}
}

// Watching reports whether the fsnotify handle is up.
func (w *Watcher) Watching() bool { return w.watcher != nil }

// WatchList exposes the underlying fsnotify watch list for tests.
func (w *Watcher) WatchList() []string {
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
			w.dirty(filepath.Dir(ev.Name))
		case _, ok := <-wch.Errors:
			if !ok {
				return
			}
		}
	}
}
