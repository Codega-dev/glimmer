package files

import "testing"

// The base files package ships the no-op watcher: without the
// files/watch leaf, directory watching is inert. The fsnotify-backed
// behavior lives in the leaf and is tested there (watch/watch_test.go).

func TestDirWatcher_NoopNeverWatches(t *testing.T) {
	if watcherFactory != nil {
		t.Skip("watch leaf registered in this binary; noop semantics covered without it")
	}
	w := newDirWatcher(func(string) {
		t.Error("noop watcher must never call dirty")
	})
	t.Cleanup(w.Stop)
	dirA, dirB := t.TempDir(), t.TempDir()
	w.Start(dirA)
	w.Start(dirB)
	w.SwitchTo(dirA)
	w.RemoveSubtree(dirA)
	w.Stop()
	// Second Stop is idempotent; methods after Stop are safe no-ops.
	w.Stop()
	w.Start(dirA)
	if w.Watching() {
		t.Error("noop watcher Watching() = true, want false")
	}
}

func TestDirWatcher_NoopSwitchToCollapsesSet(t *testing.T) {
	if watcherFactory != nil {
		t.Skip("watch leaf registered in this binary; noop semantics covered without it")
	}
	w := newDirWatcher(func(string) {})
	t.Cleanup(w.Stop)
	n, ok := w.(*noopDirWatcher)
	if !ok {
		t.Fatalf("without the leaf newDirWatcher = %T, want *noopDirWatcher", w)
	}
	dirA, dirB, dirC := t.TempDir(), t.TempDir(), t.TempDir()
	w.Start(dirA)
	w.Start(dirB)
	w.SwitchTo(dirC)
	if len(n.watched) != 1 || !n.watched[dirC] {
		t.Fatalf("watch set after SwitchTo = %v, want [%s]", n.watched, dirC)
	}
	w.RemoveSubtree(dirC)
	if len(n.watched) != 0 {
		t.Fatalf("watch set after RemoveSubtree = %v, want empty", n.watched)
	}
}
