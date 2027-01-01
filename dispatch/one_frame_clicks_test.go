package dispatch

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// slowFrames is a mouse whose button changes more than once between two frames. As
// Ebiten does, it says of a frame that the button was pressed, that it was let go,
// or both, in no order, and that it is down in a frame it was pressed in.
type slowFrames struct {
	noopInput
	down, pressed, released bool
}

func (s *slowFrames) CursorPosition() (int, int) { return 10, 10 }
func (s *slowFrames) IsMouseButtonPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && (s.down || s.pressed)
}
func (s *slowFrames) IsMouseButtonJustPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.pressed
}
func (s *slowFrames) IsMouseButtonJustReleased(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.released
}

// Each frame below is what the button did since the one before: d for down, u for
// up. Whatever falls into one frame is delivered in the order it happened.
func TestPressesAndReleasesThatShareAFrame(t *testing.T) {
	for _, c := range []struct {
		name   string
		frames []string
		want   []string
	}{
		{"a double click, each in its frame", []string{"d", "u", "d", "u"},
			[]string{"down", "up", "click", "down", "up", "click", "double"}},
		{"the second press with the first release", []string{"d", "ud", "u"},
			[]string{"down", "up", "click", "down", "up", "click", "double"}},
		{"all after the first press", []string{"d", "udu", ""},
			[]string{"down", "up", "click", "down", "up", "click", "double"}},
		{"one short click", []string{"du", ""}, []string{"down", "up", "click"}},
		{"a press that is held", []string{"d", "ud", "", ""}, []string{"down", "up", "click", "down"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := core.NewBaseWidget("root")
			root.SetBounds(render.Rect{W: 100, H: 100})
			var got []string
			note := func(s string) func(*core.MouseEvent) {
				return func(*core.MouseEvent) { got = append(got, s) }
			}
			root.OnMouseDown, root.OnMouseUp = note("down"), note("up")
			root.OnClick, root.OnDoubleClick = note("click"), note("double")

			in := &slowFrames{}
			prev := SetInputSource(in)
			t.Cleanup(func() { SetInputSource(prev) })
			d := NewDispatcher()
			d.DispatchFrame(root)
			for _, f := range c.frames {
				in.pressed, in.released = false, false
				for _, what := range f {
					in.down = what == 'd'
					in.pressed = in.pressed || what == 'd'
					in.released = in.released || what == 'u'
				}
				d.DispatchFrame(root)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("delivered %v,\nwant %v", got, c.want)
			}
		})
	}
}
