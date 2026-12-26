package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// A trackpad sends a small part of a notch at a time. A widget that moves by
// lines, rows or tabs adds them up instead of dropping each one.
func TestSmallWheelStepsAddUp(t *testing.T) {
	small := func(w core.Widget, n int) {
		for range n {
			w.Base().OnWheel(&core.WheelEvent{Pos: render.Point{X: 5, Y: 5}, DY: -0.25})
		}
	}

	field := NewTextInput("field")
	field.Multiline, field.MaxRows = true, 3
	field.SetText(strings.Repeat("line\n", 30))
	field.Layout(render.Rect{W: 200, H: 80})
	field.scrollLine = 0
	small(field, 8)
	if field.scrollLine != 2 {
		t.Errorf("text field: line %d on top after 8 quarter notches, want 2", field.scrollLine)
	}

	list := newDropdownList("list")
	setRowsFor(list.list, 40)
	list.Layout(render.Rect{W: 200, H: 120})
	small(list.list, 8)
	if want := 2 * list.rowHeight(); list.scrollY != want {
		t.Errorf("dropdown: at %d after 8 quarter notches, want two rows, %d", list.scrollY, want)
	}
}

// The scroll around a list takes over at the list's end, and not before: a part
// of a pixel the inner one keeps must not move the outer one as well.
func TestSubPixelWheelMovesOneScroll(t *testing.T) {
	s := ScrollState{}
	s.SetMetrics(render.Rect{W: 100, H: 100}, render.Size{W: 100, H: 110}, 0, false, true)
	for i := range 5 {
		if !s.Wheel(0, -0.0125, 32) { // 0.4 px
			t.Fatalf("event %d fell through to the outer scroll", i)
		}
	}
	if s.OffsetY != 2 {
		t.Errorf("five times 0.4 px moved %d, want 2", s.OffsetY)
	}
	s.Wheel(0, -5, 32)
	if s.Wheel(0, -0.0125, 32) {
		t.Error("a list at its end kept the wheel from the scroll around it")
	}
}
