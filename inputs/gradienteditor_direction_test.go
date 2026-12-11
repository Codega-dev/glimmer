package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestGradientDirectionIsSegmented pins the one-segmented-control contract
// for the gradient direction: two members, Vertical active by default, and
// choosing Horizontal sets the gradient direction.
func TestGradientDirectionIsSegmented(t *testing.T) {
	ge := NewGradientEditor("ge")
	if ge.dir.Look != ButtonGroupSegmented {
		t.Errorf("direction Look = %v, want Segmented", ge.dir.Look)
	}
	if ge.dir.Len() != 2 {
		t.Fatalf("direction members = %d, want 2 (Vertical, Horizontal)", ge.dir.Len())
	}
	if got := ge.Gradient().Direction; got != "vertical" {
		t.Fatalf("default direction = %q, want vertical", got)
	}
	if got := ge.dir.Active(); got != 0 {
		t.Fatalf("direction Active() = %d, want 0 (Vertical)", got)
	}

	ge.dir.Button(1).TriggerClick()
	if got := ge.Gradient().Direction; got != "horizontal" {
		t.Errorf("direction = %q after choosing Horizontal, want horizontal", got)
	}

	ge.SetGradient(render.Gradient{Direction: "vertical"})
	if got := ge.dir.Active(); got != 0 {
		t.Errorf("direction Active() = %d after loading vertical, want 0", got)
	}
	if got := ge.Gradient().Direction; got != "vertical" {
		t.Errorf("direction = %q after loading vertical, want vertical", got)
	}
}
