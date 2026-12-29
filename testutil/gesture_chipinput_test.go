package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chipInputHost puts an empty ChipInput above a button in a column, laid out
// at the width of a small dialog body. It returns the host, the field, the
// button, and the field's frame box (the outlined box, not the helper row).
func chipInputHost(t *testing.T) (*inputs.Container, *inputs.ChipInput, *inputs.Button, render.Rect) {
	t.Helper()
	host := inputs.NewContainer("ci-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	c := inputs.NewChipInput("ci")
	c.SetLabel("People")
	host.AddChild(c)
	btn := inputs.NewButton("ci-ok", "Add people")
	host.AddChild(btn)
	_ = host.Measure(render.Constraints{MaxW: chipHostW, MaxH: chipHostH})
	host.Layout(render.Rect{W: chipHostW, H: chipHostH})
	return host, c, btn, c.Bounds()
}

const chipHostW, chipHostH = 286, 300

func clickAt(x, y int) []Step {
	return []Step{
		{Kind: GestureMove, X: x, Y: y},
		{Kind: GesturePress, X: x, Y: y},
		{Kind: GestureRelease, X: x, Y: y},
	}
}

// TestGesture_ChipInputClickAnywhereThenType: a real click anywhere on an
// empty ChipInput, then typing and Enter, makes a chip. The entry of an empty
// field measures only its inset (a few pixels at the leading edge), so the
// frame itself must hand a press to it; and the entry must still hold focus on
// the frames after the click. It lost focus one frame after gaining it while
// the frame's content had no parent link: the dispatcher's stale-focus sweep
// saw a focused widget whose parent chain did not reach the root.
func TestGesture_ChipInputClickAnywhereThenType(t *testing.T) {
	for _, tc := range []struct {
		name   string
		xFrac  float64
		yInset int
	}{
		{"leading edge", 0.08, 0},
		{"middle", 0.5, 0},
		{"trailing edge", 0.92, 0},
		{"near the top of the box", 0.5, -8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, c, _, box := chipInputHost(t)
			x := box.X + int(float64(box.W)*tc.xFrac)
			y := box.Y + box.H/2 + tc.yInset
			d, si := newGestureDispatcher(t)
			steps := clickAt(x, y)
			steps = append(steps,
				Step{Kind: GestureWait, Frames: 3},
				Step{Kind: GestureType, Text: "a@x.com"},
				Step{Kind: GestureKey, Key: core.KeyEnter},
				Step{Kind: GestureKeyUp, Key: core.KeyEnter},
			)
			for _, p := range RunGesture(t, host, chipHostW, chipHostH, Gesture{Steps: steps}, nil, d, si) {
				t.Error(p)
			}
			if got := c.Values(); len(got) != 1 || got[0] != "a@x.com" {
				t.Fatalf("after a click at (%d,%d), typing and Enter: Values() = %v, want [a@x.com]", x, y, got)
			}
			focused := d.Focused()
			if focused == nil || focused.Base().ID() != "ci-text" {
				t.Errorf("focused widget after the gesture = %v, want the entry ci-text", focused)
			}
		})
	}
}

// TestGesture_ChipInputLeavingCommitsTypedText: text typed and left in the
// entry becomes a chip when the pointer presses another control, so a host
// that reads Values() from its own button sees what the person typed.
func TestGesture_ChipInputLeavingCommitsTypedText(t *testing.T) {
	host, c, btn, box := chipInputHost(t)
	d, si := newGestureDispatcher(t)
	steps := clickAt(box.X+box.W/2, box.Y+box.H/2)
	steps = append(steps, Step{Kind: GestureType, Text: "b@x.com"})
	bb := btn.Bounds()
	steps = append(steps, clickAt(bb.X+bb.W/2, bb.Y+bb.H/2)...)
	for _, p := range RunGesture(t, host, chipHostW, chipHostH, Gesture{Steps: steps}, nil, d, si) {
		t.Error(p)
	}
	if got := c.Values(); len(got) != 1 || got[0] != "b@x.com" {
		t.Fatalf("after typing and pressing another control: Values() = %v, want [b@x.com]", got)
	}
}
