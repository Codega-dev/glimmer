package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestSliderBubblesUndoWhenEmpty(t *testing.T) {
	s := NewSlider("sl")
	s.focused = true
	testutil.AssertUndoBubblesWhenEmpty(t, s)
}

func TestSliderArrowKeyPushesEntry(t *testing.T) {
	s := NewSlider("sl")
	s.Min = 0
	s.Max = 10
	s.Step = 1
	s.SetValue(5)
	s.focused = true
	prev := s.Value()
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if s.Value() <= prev {
		t.Fatalf("ArrowRight did not advance Value: got %v, prev %v", s.Value(), prev)
	}
	if !s.localHistory.CanUndo() {
		t.Fatal("expected undo entry after arrow key")
	}
	s.localHistory.Undo()
	if s.Value() != prev {
		t.Errorf("after Undo: got %v, want %v", s.Value(), prev)
	}
}

func TestSliderDragIsOneEntry(t *testing.T) {
	s := NewSlider("sl")
	s.Min = 0
	s.Max = 100
	s.SetValue(0)
	s.focused = true
	// Slider needs bounds for setValueFromPoint math; lay it out.
	s.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	// Simulate a drag: down at left, move to middle, move to right, up.
	s.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 0, Y: 15},
	})
	s.OnMouseMove(&core.MouseMoveEvent{
		Buttons: 1 << core.MouseButtonLeft,
		Pos:     render.Point{X: 100, Y: 15},
	})
	s.OnMouseMove(&core.MouseMoveEvent{
		Buttons: 1 << core.MouseButtonLeft,
		Pos:     render.Point{X: 200, Y: 15},
	})
	s.OnMouseUp(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 200, Y: 15},
	})
	if s.Value() == 0 {
		t.Fatalf("drag did not change Value: got %v", s.Value())
	}
	// Exactly one undo entry covers the whole drag.
	s.localHistory.Undo()
	if s.Value() != 0 {
		t.Errorf("after Undo: got %v, want 0", s.Value())
	}
	if s.localHistory.CanUndo() {
		t.Error("drag should be a single undo entry; stack should now be empty")
	}
}

func TestSliderRedoReplaysDrag(t *testing.T) {
	s := NewSlider("sl")
	s.Min = 0
	s.Max = 10
	s.Step = 1
	s.SetValue(0)
	s.focused = true
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	post := s.Value()
	s.localHistory.Undo()
	if s.Value() != 0 {
		t.Fatal("setup")
	}
	s.localHistory.Redo()
	if s.Value() != post {
		t.Errorf("after Redo: got %v, want %v", s.Value(), post)
	}
}

func TestSliderCtrlZRouted(t *testing.T) {
	s := NewSlider("sl")
	s.Min = 0
	s.Max = 10
	s.Step = 1
	s.SetValue(0)
	s.focused = true
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	ev := &core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl}
	s.OnKeyDown(ev)
	if !ev.Handled {
		t.Error("Ctrl+Z with non-empty stack should be Handled")
	}
	if s.Value() != 0 {
		t.Errorf("after Ctrl+Z: got %v, want 0", s.Value())
	}
}
