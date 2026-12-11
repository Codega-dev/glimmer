package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSkeletonUnitsSizeInSpaceMultiples: WidthUnits / HeightUnits size the
// axes as Space multiples, and a positive unit value wins over the pixel
// field on that axis.
func TestSkeletonUnitsSizeInSpaceMultiples(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	want := theme.Active().Tokens.Space(6)

	s := NewSkeleton("sk")
	s.WidthUnits = 6
	s.HeightUnits = 6
	sz := s.Measure(render.Constraints{})
	if sz.W != want || sz.H != want {
		t.Fatalf("units size: got %dx%d, want %dx%d", sz.W, sz.H, want, want)
	}

	s = NewSkeleton("sk")
	s.Width = 50
	if sz := s.Measure(render.Constraints{}); sz.W != 50 {
		t.Errorf("pixel width in charge: got %d, want 50", sz.W)
	}

	s = NewSkeleton("sk")
	s.Width = 50
	s.WidthUnits = 6
	if sz := s.Measure(render.Constraints{}); sz.W != want {
		t.Errorf("units win: got %d, want %d", sz.W, want)
	}
}
