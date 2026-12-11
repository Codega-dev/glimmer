package files

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// listFailFS is an async FS (completions drain through Poll, like the omni
// backend) whose every directory listing fails.
type listFailFS struct {
	failFS
	reads   int
	pending []func()
}

func (f *listFailFS) ReadDir(_ string, _ Ref, done func([]FileEntry, error)) {
	f.reads++
	f.pending = append(f.pending, func() { done(nil, f.err) })
}

func (f *listFailFS) Poll() {
	q := f.pending
	f.pending = nil
	for _, fn := range q {
		fn()
	}
}

// A failed listing is reported once and then left alone until something asks
// again. It used to re-fetch from its own failure: the completion re-read the
// directory, a cold read fetched it, and the fetch failed again — one round
// trip to the backend and one fresh error banner per frame, which also kept
// the window from ever going idle.
func TestFileExplorer_FailedListingIsNotRetriedEveryFrame(t *testing.T) {
	fe := NewFileExplorer("retry")
	t.Cleanup(fe.Close)
	fs := &listFailFS{failFS: failFS{err: errors.New("connection refused")}}
	fe.SetFS(fs)
	fe.SetRoot("/")
	errs := 0
	fe.SubscribeError(func(error) { errs++ })
	r := render.Rect{W: 300, H: 400}
	frame := func() { // the window's order: layout, then update
		fe.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		fe.Layout(r)
		fe.Update()
	}

	for i := 0; i < 5; i++ {
		frame()
	}
	settled, settledErrs := fs.reads, errs
	if settled == 0 {
		t.Fatal("premise: the explorer never listed its root")
	}
	gen := core.FrameGeneration()
	for i := 0; i < 30; i++ {
		frame()
	}
	if fs.reads != settled || errs != settledErrs {
		t.Errorf("a failed listing kept retrying: %d reads and %d errors after 30 more frames (settled at %d, %d)",
			fs.reads, errs, settled, settledErrs)
	}
	if core.FrameGeneration() != gen {
		t.Error("an explorer with a failed listing kept invalidating idle frames")
	}

	// An explicit refresh still retries.
	fe.onFSChange(FSChange{Kind: FSChangeReload, Path: "/"})
	if fs.reads == settled {
		t.Error("an explicit reload did not retry the failed listing")
	}
}
