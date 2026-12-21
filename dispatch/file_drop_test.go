package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

type dropRecorder struct {
	*core.BaseWidget
	events []*core.FileDropEvent
	handle bool
}

func newDropRecorder(id string, r render.Rect) *dropRecorder {
	w := &dropRecorder{BaseWidget: core.NewBaseWidget(id)}
	w.SetSelf(w)
	w.SetBounds(r)
	return w
}

func (r *dropRecorder) DropFiles(ev *core.FileDropEvent) {
	r.events = append(r.events, ev)
	if r.handle {
		ev.Handled = true
	}
}

func installDropInput(t *testing.T, si *ScriptInput) *Dispatcher {
	t.Helper()
	prevIn := SetInputSource(si)
	t.Cleanup(func() { SetInputSource(prevIn) })
	d := NewDispatcher()
	prevD := SetActiveDispatcher(d)
	t.Cleanup(func() { SetActiveDispatcher(prevD) })
	return d
}

func TestFileDropReachesWidgetUnderCursor(t *testing.T) {
	leaf := newDropRecorder("leaf", render.Rect{X: 0, Y: 0, W: 50, H: 50})
	root := testutil.NewFakeContainer("root", leaf)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	si := NewScriptInput()
	si.MoveTo(10, 20)
	si.Drops = []core.DroppedFile{{Name: "a.png", Data: []byte("img")}}
	d := installDropInput(t, si)
	d.DispatchFrame(root)

	if len(leaf.events) != 1 {
		t.Fatalf("leaf got %d drop events, want 1", len(leaf.events))
	}
	ev := leaf.events[0]
	if ev.Pos != (render.Point{X: 10, Y: 20}) {
		t.Errorf("Pos = %v, want {10 20}", ev.Pos)
	}
	if len(ev.Files) != 1 || ev.Files[0].Name != "a.png" || string(ev.Files[0].Data) != "img" {
		t.Errorf("Files = %+v, want a.png with img", ev.Files)
	}
}

func TestFileDropBubblesToParent(t *testing.T) {
	leaf := testutil.NewFakeLeaf("leaf", 40, 40)
	leaf.SetBounds(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	parent := newDropRecorder("parent", render.Rect{X: 0, Y: 0, W: 80, H: 80})
	parent.AddChild(leaf)
	root := testutil.NewFakeContainer("root", parent)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	si := NewScriptInput()
	si.MoveTo(10, 10)
	si.Drops = []core.DroppedFile{{Name: "a.png", Data: []byte("img")}}
	d := installDropInput(t, si)
	d.DispatchFrame(root)

	if len(parent.events) != 1 {
		t.Fatalf("parent got %d drop events, want 1", len(parent.events))
	}
	if parent.events[0].Pos != (render.Point{X: 10, Y: 10}) {
		t.Errorf("Pos = %v, want {10 10}", parent.events[0].Pos)
	}
}

func TestFileDropHandledStopsBubbling(t *testing.T) {
	leaf := newDropRecorder("leaf", render.Rect{X: 0, Y: 0, W: 40, H: 40})
	leaf.handle = true
	parent := newDropRecorder("parent", render.Rect{X: 0, Y: 0, W: 80, H: 80})
	parent.AddChild(leaf)
	root := testutil.NewFakeContainer("root", parent)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	si := NewScriptInput()
	si.MoveTo(10, 10)
	si.Drops = []core.DroppedFile{{Name: "a.png", Data: []byte("img")}}
	d := installDropInput(t, si)
	d.DispatchFrame(root)

	if len(leaf.events) != 1 {
		t.Fatalf("leaf got %d drop events, want 1", len(leaf.events))
	}
	if len(parent.events) != 0 {
		t.Errorf("parent got %d drop events after leaf handled, want 0", len(parent.events))
	}
}

func TestFileDropWithNoTargetIsDiscarded(t *testing.T) {
	outside := newDropRecorder("outside", render.Rect{X: 50, Y: 50, W: 40, H: 40})
	root := testutil.NewFakeContainer("root", outside)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	si := NewScriptInput()
	si.MoveTo(10, 10)
	si.Drops = []core.DroppedFile{{Name: "a.png", Data: []byte("img")}}
	d := installDropInput(t, si)
	d.DispatchFrame(root)

	if len(outside.events) != 0 {
		t.Errorf("outside target got %d drop events, want 0", len(outside.events))
	}
}

func TestFileDropClearedNextFrame(t *testing.T) {
	leaf := newDropRecorder("leaf", render.Rect{X: 0, Y: 0, W: 50, H: 50})
	root := testutil.NewFakeContainer("root", leaf)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	si := NewScriptInput()
	si.MoveTo(10, 10)
	si.Drops = []core.DroppedFile{{Name: "a.png", Data: []byte("img")}}
	si.NextFrame()
	d := installDropInput(t, si)
	d.DispatchFrame(root)

	if len(leaf.events) != 0 {
		t.Errorf("leaf got %d drop events after NextFrame cleared Drops, want 0", len(leaf.events))
	}
}
