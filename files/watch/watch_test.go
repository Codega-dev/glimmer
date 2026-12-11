package watch

import (
	"path/filepath"
	"sort"
	"testing"
)

// watchedPaths returns the Watcher's own watch set and the paths the
// underlying fsnotify watcher reports, both sorted, so a test can check that
// the two agree.
func watchedPaths(w *Watcher) (own, fsn []string) {
	for p := range w.watched {
		own = append(own, p)
	}
	sort.Strings(own)
	for _, p := range w.WatchList() {
		fsn = append(fsn, filepath.Clean(p))
	}
	sort.Strings(fsn)
	return own, fsn
}

func TestDirWatcher_SwitchToWatchesOnlyTheNewDir(t *testing.T) {
	dirA, dirB, dirC := t.TempDir(), t.TempDir(), t.TempDir()

	w := New(func(string) {})
	t.Cleanup(w.Stop)
	w.Start(dirA)
	w.Start(dirB)
	if !w.Watching() {
		t.Skip("fsnotify watcher unavailable on this platform")
	}

	// Two independently started dirs collapse to the one switched to.
	w.SwitchTo(dirC)
	own, fsn := watchedPaths(w)
	if len(own) != 1 || own[0] != dirC {
		t.Fatalf("watch set after SwitchTo = %v, want [%s]", own, dirC)
	}
	if len(fsn) != 1 || fsn[0] != dirC {
		t.Fatalf("fsnotify watch list after SwitchTo = %v, want [%s]", fsn, dirC)
	}

	// Switching again drops the previous current directory.
	w.SwitchTo(dirA)
	own, fsn = watchedPaths(w)
	if len(own) != 1 || own[0] != dirA {
		t.Fatalf("watch set after second SwitchTo = %v, want [%s]", own, dirA)
	}
	if len(fsn) != 1 || fsn[0] != dirA {
		t.Fatalf("fsnotify watch list after second SwitchTo = %v, want [%s]", fsn, dirA)
	}
}

func TestDirWatcher_SwitchToRecreatesAfterStop(t *testing.T) {
	dir := t.TempDir()

	w := New(func(string) {})
	t.Cleanup(w.Stop)
	w.Start(dir)
	w.Stop()

	// A stopped watcher has torn down its fsnotify handle; SwitchTo brings a
	// fresh one up rather than calling Add on nil.
	w.SwitchTo(dir)
	if !w.Watching() {
		t.Skip("fsnotify watcher unavailable on this platform")
	}
	own, fsn := watchedPaths(w)
	if len(own) != 1 || own[0] != dir || len(fsn) != 1 || fsn[0] != dir {
		t.Fatalf("after Stop+SwitchTo watch set = %v, fsnotify = %v, want [%s]", own, fsn, dir)
	}
}
