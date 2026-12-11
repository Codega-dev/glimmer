package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestButtonGroup_SpacerSparseIndices(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonOutlined)
	bg.AddButton("a", "A")  // rail idx 0
	spIdx := bg.AddSpacer() // rail idx 1
	bg.AddButton("c", "C")  // rail idx 2

	if spIdx != 1 {
		t.Fatalf("AddSpacer returned %d, want 1", spIdx)
	}
	if bg.Len() != 3 {
		t.Errorf("Len after add+spacer+add: got %d, want 3 (sparse)", bg.Len())
	}
	if bg.DestinationCount() != 2 {
		t.Errorf("DestinationCount: got %d, want 2", bg.DestinationCount())
	}
	if !bg.IsSpacer(1) {
		t.Errorf("IsSpacer(1) should be true")
	}
	if bg.IsSpacer(0) || bg.IsSpacer(2) {
		t.Errorf("IsSpacer should be false for real-button slots")
	}
	if bg.Button(1) != nil {
		t.Errorf("Button(spacerIdx) should be nil")
	}
	if bg.Button(2) == nil {
		t.Errorf("Button(2) should be the second real button, got nil")
	}

	// StackIndex / RailIndex round-trip
	if got := bg.StackIndex(0); got != 0 {
		t.Errorf("StackIndex(0): got %d, want 0", got)
	}
	if got := bg.StackIndex(1); got != -1 {
		t.Errorf("StackIndex(spacer): got %d, want -1", got)
	}
	if got := bg.StackIndex(2); got != 1 {
		t.Errorf("StackIndex(2): got %d, want 1", got)
	}
	if got := bg.RailIndex(0); got != 0 {
		t.Errorf("RailIndex(0): got %d, want 0", got)
	}
	if got := bg.RailIndex(1); got != 2 {
		t.Errorf("RailIndex(1): got %d, want 2 (skips spacer)", got)
	}
}

func TestButtonGroup_SpacerNotSelectable(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonOutlined)
	a := bg.AddButton("a", "A")
	bg.AddSpacer()
	c := bg.AddButton("c", "C")

	bg.Select(1) // spacer
	if bg.Active() != -1 {
		t.Errorf("Select(spacer) should be a no-op, Active = %d, want -1", bg.Active())
	}
	if a.Checked() || c.Checked() {
		t.Errorf("no button should be checked after Select(spacer)")
	}

	bg.Select(2)
	if bg.Active() != 2 {
		t.Errorf("Active after Select(2): got %d, want 2", bg.Active())
	}
	if !c.Checked() || a.Checked() {
		t.Errorf("only button c should be checked")
	}
}

func TestButtonGroup_SpacerConsumesLeftoverInLayout(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonOutlined)
	bg.Vertical = true
	a := bg.AddButton("a", "A")
	bg.AddSpacer()
	c := bg.AddButton("c", "C")

	// Lay out into a tall rail so a's bounds are at the top and c's are
	// pushed to the bottom by the spacer.
	rail := render.Rect{X: 0, Y: 0, W: 80, H: 400}
	bg.Layout(rail)

	if a.Bounds().Y != rail.Y {
		t.Errorf("button a should be at the top, Y = %d, want %d", a.Bounds().Y, rail.Y)
	}
	wantBottom := rail.Bottom()
	if got := c.Bounds().Bottom(); got < wantBottom-2 {
		// Allow off-by-1 from integer division on leftover.
		t.Errorf("button c should be pushed to the bottom, Bottom = %d, want ~%d", got, wantBottom)
	}
	if c.Bounds().Y <= a.Bounds().Bottom()+10 {
		t.Errorf("spacer should leave a gap between a and c; got a.Bottom=%d c.Y=%d",
			a.Bounds().Bottom(), c.Bounds().Y)
	}
}
