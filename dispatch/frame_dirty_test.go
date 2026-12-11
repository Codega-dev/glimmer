package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Input is a frame change by itself — hover highlights, drag ghosts and
// pointer-tracking widgets paint from it without necessarily repainting — so
// a frame with input must invalidate, and a frame without any must not.
func TestDispatchFrame_InvalidatesOnInputOnly(t *testing.T) {
	in := NewScriptInput()
	prev := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prev) })

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 100, H: 100})
	d := NewDispatcher()

	frame := func(setup func()) bool {
		setup()
		gen := core.FrameGeneration()
		d.DispatchFrame(root)
		in.NextFrame()
		return core.FrameGeneration() != gen
	}

	frame(func() { in.MoveTo(10, 10) }) // first frame establishes the cursor
	if frame(func() {}) {
		t.Error("a frame with no input invalidated")
	}
	if !frame(func() { in.MoveTo(20, 10) }) {
		t.Error("a cursor move did not invalidate")
	}
	if !frame(func() { in.SetButton(core.MouseButtonLeft, true) }) {
		t.Error("a mouse press did not invalidate")
	}
	if !frame(func() { in.SetButton(core.MouseButtonLeft, false) }) {
		t.Error("a mouse release did not invalidate")
	}
	if !frame(func() { in.SetWheel(0, -1) }) {
		t.Error("a wheel tick did not invalidate")
	}
	in.SetWheel(0, 0)
	if !frame(func() { in.SetKey(core.KeyA, true) }) {
		t.Error("a key press did not invalidate")
	}
	if !frame(func() { in.SetKey(core.KeyA, false) }) {
		t.Error("a key release did not invalidate")
	}
	if !frame(func() { in.Type("x") }) {
		t.Error("typed text did not invalidate")
	}
	if frame(func() {}) {
		t.Error("an idle frame after input invalidated")
	}

	gen := core.FrameGeneration()
	d.SetFocus(root)
	if core.FrameGeneration() == gen {
		t.Error("a focus change did not invalidate")
	}
}
