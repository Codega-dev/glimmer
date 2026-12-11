package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTabView_ContainerRadiusMatchesTreeRule pins the agreement this widget
// owes the Tree on its active page: both resolve the outer corner radius
// from the same shape role, so tab frame and tree frame carry the identical
// curve from the same project Shape token.
func TestTabView_ContainerRadiusMatchesTreeRule(t *testing.T) {
	shape := theme.Active().Tokens.Shape
	want := theme.ShapeRadius(shape, 900, 900)
	if want > 800/2 {
		want = 800 / 2
	}
	if got := tabViewContainerRadius(render.ShapeInherit, 900, 800); got != want {
		t.Errorf("container radius = %d, want %d (the Tree rule for the same bounds)", got, want)
	}
}

// TestTabView_ContainerRadiusClampsShortWidgets ensures a widget too short
// to hold the fixed Soft curve gets half its height (a smaller circle, never
// an ellipse) — the same physical clamp Tree.Draw applies.
func TestTabView_ContainerRadiusClampsShortWidgets(t *testing.T) {
	if got := tabViewContainerRadius(render.Soft, 900, 30); got != 8 {
		t.Errorf("container radius = %d, want 8 (fixed Soft fits)", got)
	}
	if got := tabViewContainerRadius(render.Soft, 900, 10); got != 5 {
		t.Errorf("short container radius = %d, want 5 (half the height)", got)
	}
	if got := tabViewContainerRadius(render.Sharp, 900, 800); got != 0 {
		t.Errorf("sharp container radius = %d, want 0", got)
	}
}

// TestTabView_WithCornersPreservesPinnedRadius ensures a designer-pinned
// radius always wins over the shape role, and that a Sharp widget gets its
// style back untouched (no per-frame garbage, pixel-identical paint).
func TestTabView_WithCornersPreservesPinnedRadius(t *testing.T) {
	pinned := &render.Style{BorderRadius: 6}
	if got := withTabViewCorners(pinned, 16, 16, 0, 0); got != pinned {
		t.Error("uniform pinned radius was overridden by the shape role")
	}
	perCorner := &render.Style{BorderRadiusTL: 3}
	if got := withTabViewCorners(perCorner, 16, 16, 0, 0); got != perCorner {
		t.Error("per-corner pinned radius was overridden by the shape role")
	}
	sharp := &render.Style{}
	if got := withTabViewCorners(sharp, 0, 0, 0, 0); got != sharp {
		t.Error("zero radius should return the style itself")
	}
	rounded := withTabViewCorners(sharp, 15, 15, 0, 0)
	if rounded == sharp {
		t.Fatal("expected a copy carrying the new corners")
	}
	if rounded.BorderRadiusTL != 15 || rounded.BorderRadiusTR != 15 || rounded.BorderRadiusBL != 0 || rounded.BorderRadiusBR != 0 {
		t.Errorf("got corners TL=%d TR=%d BL=%d BR=%d, want 15/15/0/0",
			rounded.BorderRadiusTL, rounded.BorderRadiusTR, rounded.BorderRadiusBL, rounded.BorderRadiusBR)
	}
	if sharp.BorderRadiusTL|sharp.BorderRadiusTR|sharp.BorderRadiusBL|sharp.BorderRadiusBR != 0 {
		t.Error("the shared style was mutated")
	}
}
