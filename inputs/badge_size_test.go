package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestBadgeCountIs16Tall(t *testing.T) {
	space4 := theme.Active().Tokens.Space(4)
	if space4 != 16 {
		t.Fatalf("Space(4) = %d, want 16 at the default 4px spacing base", space4)
	}

	dot := NewBadge("dot")
	if got := dot.NaturalSize(); got != (render.Size{W: 6, H: 6}) {
		t.Errorf("dot natural size = %+v, want {W:6 H:6}", got)
	}

	count := NewBadge("count")
	count.SetCount(3)
	if got := count.NaturalSize(); got != (render.Size{W: 16, H: 16}) {
		t.Errorf("count 3 natural size = %+v, want {W:16 H:16}", got)
	}
	if h := count.NaturalSize().H; h != space4 {
		t.Errorf("count 3 height = %d, want Space(4) = %d", h, space4)
	}

	count.SetCount(42)
	sz := count.NaturalSize()
	if sz.H != 16 {
		t.Errorf("count 42 height = %d, want 16", sz.H)
	}
	if sz.H != space4 {
		t.Errorf("count 42 height = %d, want Space(4) = %d", sz.H, space4)
	}
	if sz.W <= 16 {
		t.Errorf("count 42 width = %d, want > 16 (two digits widen the pill)", sz.W)
	}

	count.SetCount(120)
	if h := count.NaturalSize().H; h != 16 || h != space4 {
		t.Errorf("count 120 height = %d, want 16 == Space(4) = %d", h, space4)
	}

	overridden := NewBadge("over")
	overridden.SetSize(0, 20)
	overridden.SetCount(3)
	if got := overridden.NaturalSize(); got != (render.Size{W: 20, H: 20}) {
		t.Errorf("SetSize(0, 20) with count 3 = %+v, want {W:20 H:20} (override still wins)", got)
	}
}
