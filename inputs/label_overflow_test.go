package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// paintLabel lays l out at w×h (origin 0,0) and draws it headlessly.
func paintLabel(l *Label, w, h int) {
	l.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), labelInk)
	l.Draw(s)
}

// An ellipsized Label shows its full text on hover: no caller wiring, the
// seam from overflow.go carries it.
func TestLabel_EllipsizedShowsFullTextOnHover(t *testing.T) {
	matrixTheme(t)
	full := "conformance finding needs its denial message shown"
	l := NewLabel("l", full)
	l.Truncate = TruncateEllipsis
	paintLabel(l, 60, 30)
	if !l.overflow.droppedNow() {
		t.Fatalf("narrow ellipsis label dropped nothing; want dropped text")
	}
	tip := l.overflow.tip
	if tip == nil {
		t.Fatalf("dropped label created no tooltip")
	}
	if tip.Text != full {
		t.Errorf("tooltip text = %q, want the full %q", tip.Text, full)
	}
	tip.HoverDelay = 1
	l.OnHover(&core.HoverEvent{Entered: true})
	tip.Update()
	if !tip.Visible() {
		t.Fatalf("ellipsized label's tooltip should be visible after hover")
	}
	l.OnHover(&core.HoverEvent{Entered: false})
	tip.Update()
	if tip.Visible() {
		t.Errorf("tooltip should hide on hover leave")
	}
}

// A wrapped Label never ellipsizes, so it hosts no tooltip.
func TestLabel_WrappedShowsNoTooltip(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("l", "a much longer string than sixty pixels can hold, surely")
	l.Wrap = true
	l.Truncate = TruncateEllipsis
	paintLabel(l, 60, 60)
	if l.overflow.tip != nil {
		t.Errorf("wrapped label created a tooltip; want none")
	}
	if l.overflow.droppedNow() {
		t.Errorf("wrapped label reports dropped text; want fitting")
	}
}

// TruncateNone clips silently and stays silent on hover too.
func TestLabel_TruncateNoneShowsNoTooltip(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("l", "a much longer string than sixty pixels can hold, surely")
	l.Truncate = TruncateNone
	paintLabel(l, 60, 30)
	if l.overflow.tip != nil {
		t.Errorf("TruncateNone label created a tooltip; want none")
	}
}

// Retracking a fitting text hides the tooltip again.
func TestLabel_SetTextFittingHidesTooltip(t *testing.T) {
	matrixTheme(t)
	full := "conformance finding needs its denial message shown"
	l := NewLabel("l", full)
	l.Truncate = TruncateEllipsis
	paintLabel(l, 60, 30)
	tip := l.overflow.tip
	if tip == nil {
		t.Fatalf("precondition: dropped label should own a tooltip")
	}
	tip.HoverDelay = 1
	l.OnHover(&core.HoverEvent{Entered: true})
	tip.Update()
	if !tip.Visible() {
		t.Fatalf("precondition: tooltip should be visible after hover")
	}
	l.SetText("hi")
	paintLabel(l, 60, 30)
	if tip.Visible() {
		t.Errorf("SetText(fitting) should hide the tooltip")
	}
}
