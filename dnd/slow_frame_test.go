package dnd

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// slowMouse is a left button that may change more than once between two frames.
type slowMouse struct {
	dispatch.InputSource
	x                       int
	down, pressed, released bool
}

func (s *slowMouse) CursorPosition() (int, int) { return s.x, 10 }
func (s *slowMouse) IsMouseButtonPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && (s.down || s.pressed)
}
func (s *slowMouse) IsMouseButtonJustPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.pressed
}
func (s *slowMouse) IsMouseButtonJustReleased(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.released
}

// A frame that took long can hold the release of a click on one thing, the way to
// the next and the press there. That is no drag from the one to the other. A drag
// that was under way before the frame ends in it with a drop.
func TestTwoClicksInASlowFrameAreNoDrag(t *testing.T) {
	type frame struct {
		x      int
		button string // what it did: d for down, u for up
	}
	for _, c := range []struct {
		name   string
		frames []frame
		drops  int
		clicks []string
	}{
		{"two clicks", []frame{{10, ""}, {10, "d"}, {210, "ud"}, {210, "u"}}, 0, []string{"target"}},
		{"a drag and a click", []frame{{10, ""}, {10, "d"}, {100, ""}, {210, "ud"}, {210, "u"}}, 1, []string{"target"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := dispatch.NewDispatcher()
			d.AttachDragLayer(NewController())
			src := newFakeSource("source", render.Rect{W: 50, H: 50}, &Payload{Type: "x"})
			dst := newFakeTarget("target", render.Rect{X: 200, W: 50, H: 50}, []string{"x"}, true)
			var clicks []string
			src.OnClick = func(*core.MouseEvent) { clicks = append(clicks, "source") }
			dst.OnClick = func(*core.MouseEvent) { clicks = append(clicks, "target") }
			in := &slowMouse{InputSource: dispatch.NewScriptInput()}
			prev := dispatch.SetInputSource(in)
			t.Cleanup(func() { dispatch.SetInputSource(prev) })
			root := makeRootWith(src, dst)
			for _, f := range c.frames {
				in.x, in.pressed, in.released = f.x, false, false
				for _, what := range f.button {
					in.down = what == 'd'
					in.pressed = in.pressed || what == 'd'
					in.released = in.released || what == 'u'
				}
				d.DispatchFrame(root)
			}
			if dst.drops != c.drops || !slices.Equal(clicks, c.clicks) {
				t.Errorf("%d drops and clicks on %v, want %d and %v", dst.drops, clicks, c.drops, c.clicks)
			}
		})
	}
}
