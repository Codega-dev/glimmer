package dispatch

import (
	"slices"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// slowFrames is a mouse whose button changes more than once between two frames. As
// Ebiten does, it says of a frame that the button was pressed, that it was let go,
// or both, in no order, and that it is down in a frame it was pressed in.
type slowFrames struct {
	noopInput
	at                      render.ScreenPoint
	down, pressed, released bool
}

func (s *slowFrames) CursorPosition() (int, int) { return s.at.X, s.at.Y }
func (s *slowFrames) IsMouseButtonPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && (s.down || s.pressed)
}
func (s *slowFrames) IsMouseButtonJustPressed(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.pressed
}
func (s *slowFrames) IsMouseButtonJustReleased(b core.MouseButton) bool {
	return b == core.MouseButtonLeft && s.released
}

// since says what the button did since the last frame: d for down, u for up.
func (s *slowFrames) since(f string) {
	s.pressed, s.released = false, false
	for _, what := range f {
		s.down = what == 'd'
		s.pressed = s.pressed || what == 'd'
		s.released = s.released || what == 'u'
	}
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
		{"a third press in the next frame", []string{"d", "udu", "d", "u"},
			[]string{"down", "up", "click", "down", "up", "click", "double", "down", "up", "click"}},
		{"two short clicks after the first press", []string{"d", "udu", "du", ""},
			[]string{"down", "up", "click", "down", "up", "click", "double", "down", "up", "click"}},
		{"two slow frames and a press that is held", []string{"d", "ud", "ud", "", "u", ""},
			[]string{"down", "up", "click", "down", "up", "click", "double", "down", "up", "click"}},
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

			in := &slowFrames{at: render.ScreenPoint{X: 10, Y: 10}}
			prev := SetInputSource(in)
			t.Cleanup(func() { SetInputSource(prev) })
			d := NewDispatcher()
			d.DispatchFrame(root)
			for _, f := range c.frames {
				in.since(f)
				d.DispatchFrame(root)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("delivered %v,\nwant %v", got, c.want)
			}
		})
	}
}

// A release that was not reported belongs to the frame before, and to where the
// mouse was then: the way it has gone since is no drag, and the click is not lost.
func TestAnUnreportedReleaseIsWhereThePressWas(t *testing.T) {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 400, H: 100})
	a := core.NewBaseWidget("a")
	a.SetBounds(render.Rect{W: 100, H: 100})
	root.AddChild(a)
	var got []string
	a.OnMouseUp = func(*core.MouseEvent) { got = append(got, "up") }
	a.OnClick = func(*core.MouseEvent) { got = append(got, "click") }
	a.OnMouseMove = func(*core.MouseMoveEvent) { got = append(got, "move") }
	in := &slowFrames{at: render.ScreenPoint{X: 10, Y: 10}}
	prev := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prev) })
	d := NewDispatcher()
	for _, f := range []string{"", "d", "udu"} {
		in.since(f)
		d.DispatchFrame(root)
	}
	in.at.X = 300
	in.since("")
	d.DispatchFrame(root)
	if want := []string{"up", "click", "up", "click"}; !slices.Equal(got, want) {
		t.Errorf("delivered %v,\nwant %v", got, want)
	}
	if d.mousePresses[core.MouseButtonLeft].active {
		t.Error("the press is still outstanding")
	}
}

// A button let go outside a browser's window is never reported up. The tap that
// comes back, whose press and release share a frame, is one click: the press of
// before is not the first half of a double click.
func TestATapAfterALostReleaseIsOneClick(t *testing.T) {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 100, H: 100})
	var got []string
	note := func(s string) func(*core.MouseEvent) {
		return func(*core.MouseEvent) { got = append(got, s) }
	}
	root.OnMouseDown, root.OnMouseUp = note("down"), note("up")
	root.OnClick, root.OnDoubleClick = note("click"), note("double")
	in := &slowFrames{at: render.ScreenPoint{X: 10, Y: 10}}
	prev := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prev) })
	for name, frames := range map[string][]string{
		"a press":                          {"", "d", ""},
		"a press that came with a release": {"", "d", "ud", ""},
	} {
		got = nil
		d := NewDispatcher()
		for _, f := range frames {
			in.since(f)
			d.DispatchFrame(root)
		}
		if d.mousePresses[core.MouseButtonLeft].again {
			t.Errorf("%s: held for a frame, and its release still counts as not reported", name)
		}
		// It was all a second ago.
		d.mousePresses[core.MouseButtonLeft].when = time.Now().Add(-time.Second)
		d.lastClicks[core.MouseButtonLeft].when = time.Time{}
		got = nil
		for _, f := range []string{"du", "", ""} {
			in.since(f)
			d.DispatchFrame(root)
		}
		if want := []string{"down", "up", "click"}; !slices.Equal(got, want) {
			t.Errorf("%s: delivered %v, want %v", name, got, want)
		}
		in.down = false
	}
}
