package watch

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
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

func waitForDirty(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case got := <-ch:
			if got == want {
				return
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for dirty(%q)", want)
		}
	}
}

func TestWatcherRewatchesRecreatedDir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	dirty := make(chan string, 32)
	w := New(func(dir string) {
		select {
		case dirty <- dir:
		default:
		}
	})
	t.Cleanup(w.Stop)
	w.Start(sub)
	if !w.Watching() {
		t.Skip("fsnotify watcher unavailable on this platform")
	}

	if err := os.Remove(sub); err != nil {
		t.Fatal(err)
	}
	waitForDirty(t, dirty, root)

	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	w.Start(sub)

	count := 0
	for _, p := range w.WatchList() {
		if filepath.Clean(p) == sub {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("WatchList after re-Start = %v, want %s once", w.WatchList(), sub)
	}

	if err := os.WriteFile(filepath.Join(sub, "new.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForDirty(t, dirty, sub)
}
