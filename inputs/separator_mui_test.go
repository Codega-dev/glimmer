package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestSeparator_MiddleVariantInsetsBothEnds(t *testing.T) {
	s := NewSeparator("s")
	left, right := s.dividerInset()
	if left != 0 || right != 0 {
		t.Errorf("FullWidth (default) should have zero inset, got (%d,%d)", left, right)
	}
	s.Variant = DividerMiddle
	left, right = s.dividerInset()
	if left == 0 || right == 0 {
		t.Errorf("Middle variant should inset both ends, got (%d,%d)", left, right)
	}
	if left != right {
		t.Errorf("Middle variant should inset symmetrically, got (%d,%d)", left, right)
	}
}

func TestSeparator_InsetVariantInsetsLeadingOnly(t *testing.T) {
	s := NewSeparator("s")
	s.Variant = DividerInset
	left, right := s.dividerInset()
	if left == 0 {
		t.Errorf("Inset variant should have leading inset, got %d", left)
	}
	if right != 0 {
		t.Errorf("Inset variant should not have trailing inset, got %d", right)
	}
}

func TestSeparator_TextRowGrowsHeight(t *testing.T) {
	bare := NewSeparator("s")
	withText := NewSeparator("s2")
	withText.Text = "Section"
	bareSz := bare.Measure(render.Constraints{MaxW: 200})
	textSz := withText.Measure(render.Constraints{MaxW: 200})
	if textSz.H <= bareSz.H {
		t.Errorf("text-bearing divider should grow height, bare=%d text=%d", bareSz.H, textSz.H)
	}
}
