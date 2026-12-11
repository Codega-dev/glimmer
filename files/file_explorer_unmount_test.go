package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// spyDirWatcher records Stop calls and whether anything is still watched,
// standing in for the fsnotify-backed leaf so the test needs no real
// goroutine to observe.
type spyDirWatcher struct {
	watched map[string]bool
	stops   int
}

func (w *spyDirWatcher) Start(dir string)     { w.watched[dir] = true }
func (w *spyDirWatcher) SwitchTo(dir string)  { w.watched = map[string]bool{dir: true} }
func (w *spyDirWatcher) RemoveSubtree(string) {}
func (w *spyDirWatcher) Stop()                { w.stops++; w.watched = map[string]bool{} }
func (w *spyDirWatcher) Watching() bool       { return len(w.watched) > 0 }

// TestFileExplorer_UnmountClosesIt is the regression for explorers that
// outlived their tree: a host that removed (or tore down) the widget the
// explorer sat in left the directory watcher's goroutine running, and that
// goroutine kept the explorer and everything reachable from it alive. garnish
// met it as a test binary that grew by a whole app shell per test.
//
// Unmount is terminal, so it must do what Close does — through an ancestor,
// which is how a host actually removes it, and without a consumer's own
// OnUnmount being able to displace it.
func TestFileExplorer_UnmountClosesIt(t *testing.T) {
	prev := watcherFactory
	t.Cleanup(func() { watcherFactory = prev })
	var spy *spyDirWatcher
	RegisterWatcherFactory(func(func(string)) DirWatcher {
		spy = &spyDirWatcher{watched: map[string]bool{}}
		return spy
	})

	fe := NewFileExplorer("fx")
	if spy == nil {
		t.Fatal("NewFileExplorer did not build its watcher through the registered factory")
	}
	consumerUnmounts := 0
	fe.OnUnmount = func() { consumerUnmounts++ }
	fe.SetRoot(t.TempDir())
	if !spy.Watching() {
		t.Fatal("SetRoot did not start the watcher; the test would prove nothing")
	}

	parent := inputs.NewContainer("parent")
	parent.AddChild(fe)
	core.FireUnmount(parent)

	if spy.stops == 0 || spy.Watching() {
		t.Errorf("after unmounting the parent: watcher stops = %d, still watching = %v; want it stopped",
			spy.stops, spy.Watching())
	}
	if consumerUnmounts != 1 {
		t.Errorf("the consumer's OnUnmount ran %d times, want 1", consumerUnmounts)
	}

	// Close stays idempotent, and a second unmount does not close again.
	stops := spy.stops
	fe.Close()
	core.FireUnmount(parent)
	if spy.stops != stops+1 {
		t.Errorf("watcher stops went %d -> %d after one explicit Close and a second unmount, want +1",
			stops, spy.stops)
	}
}

// TestFileExplorer_UnmountDropsFSSubscription covers the other thing Close
// releases: with an FS attached, the FS's Changes publisher holds the
// explorer through its subscription.
func TestFileExplorer_UnmountDropsFSSubscription(t *testing.T) {
	fe := NewFileExplorer("fx")
	fe.SetFS(NewMemFS())
	if fe.unsubFSChanges == nil {
		t.Fatal("SetFS left no Changes subscription; the test would prove nothing")
	}
	core.FireUnmount(fe)
	if fe.unsubFSChanges != nil {
		t.Error("unmount left the FS Changes subscription in place")
	}
}
