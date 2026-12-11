package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// clickListOption presses the first point that hit-tests to option idx,
// scanning both axes so vertical (radio) and horizontal layouts resolve.
func clickListOption(t *testing.T, s *SelectableList, idx int) {
	t.Helper()
	b := s.Bounds()
	for y := b.Y; y < b.Y+b.H; y += 4 {
		for x := b.X; x < b.X+b.W; x += 4 {
			if s.optionAt(x, y) == idx {
				s.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: y}})
				return
			}
		}
	}
	t.Fatalf("no point hit-tests to option %d", idx)
}

// TestRadio_ReclickKeepsSelectionAndFiresNothing is the regression for the
// configure-data wizard losing its function-source binding: deselect-on-
// reclick made a same-option radio click publish Changed with Index -1, and
// the wizard's kind handler read that as "no source kind" and deleted the
// dataset. A radio (Ring indicator) is not deselectable, and a click that
// changes nothing must not publish.
func TestRadio_ReclickKeepsSelectionAndFiresNothing(t *testing.T) {
	r := NewRadioButton("kind", []string{"table", "standalone", "function"})
	r.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	fired := 0
	r.SubscribeChanged(func(RadioChangeEvent) { fired++ })

	clickListOption(t, r.SelectableList, 2)
	if r.SelectedIndex != 2 || fired != 1 {
		t.Fatalf("first click: SelectedIndex=%d fired=%d, want 2/1", r.SelectedIndex, fired)
	}
	clickListOption(t, r.SelectableList, 2)
	if r.SelectedIndex != 2 {
		t.Fatalf("re-click deselected the radio: SelectedIndex=%d, want 2", r.SelectedIndex)
	}
	if fired != 1 {
		t.Fatalf("re-click published Changed (%d events) — a no-change click must be silent", fired)
	}
}
