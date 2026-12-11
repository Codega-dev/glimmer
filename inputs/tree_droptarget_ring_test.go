package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/theme"
)

// dropTargetEdgePrimaries counts fully-opaque Primary pixels along the top
// edge of visible row's band: the reparent-drop outline strokes the band
// perimeter in solid Primary, while the wash is translucent and never matches
// Primary exactly.
func dropTargetEdgePrimaries(s *canvas.CPUSurface, tt *Tree, row int) int {
	b := tt.Bounds()
	top := tt.bodyTop() + tt.rowYOf(row)
	prim := theme.Active().Tokens.Primary
	pr, pg, pb, pa := prim.RGBA()
	n := 0
	img := s.Image()
	for y := top - 2; y <= top+2; y++ {
		for x := b.X; x < b.X+b.W; x++ {
			if r, g, bl, a := img.At(x, y).RGBA(); r == pr && g == pg && bl == pb && a == pa {
				n++
			}
		}
	}
	return n
}

// dropTargetMidWash samples the interior of visible row's band: the drop wash
// paints here whether or not the outline is suppressed.
func dropTargetMidWash(s *canvas.CPUSurface, tt *Tree, row int) [4]uint32 {
	b := tt.Bounds()
	top := tt.bodyTop() + tt.rowYOf(row)
	r, g, bl, a := s.Image().At(b.X+b.W/2, top+tt.rowHOf(row)/2).RGBA()
	return [4]uint32{r, g, bl, a}
}

// armIntoDrop points the tree's row-drop indicator at visible row as a
// reparent (Into) target and paints it onto a fresh CPU surface.
func armIntoDrop(t *testing.T, tt *Tree, row int) *canvas.CPUSurface {
	t.Helper()
	tt.dropTargetRow = row
	tt.dropZone = RowDropInto
	s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.drawRowDropIndicator(s, theme.Active().Tokens)
	return s
}

// TestTree_DropTargetSelectedPaintsFillWithoutRing pins the single-active-signal
// rule for the reparent-drop indicator: a drop-targeted ("focused") row that is
// also selected already carries its selection fill, so the indicator paints the
// drop wash only — no outline ring — while the wash itself is unchanged.
func TestTree_DropTargetSelectedPaintsFillWithoutRing(t *testing.T) {
	installSelectionTheme(t)
	tt := reorderTree(RowReorderFlat, "A", "B", "C")

	plain := armIntoDrop(t, tt, 1)
	if n := dropTargetEdgePrimaries(plain, tt, 1); n == 0 {
		t.Fatal("unselected drop target should paint its outline ring (control case)")
	}
	plainWash := dropTargetMidWash(plain, tt, 1)

	tt.selected[tt.visible[1]] = true
	sel := armIntoDrop(t, tt, 1)
	if n := dropTargetEdgePrimaries(sel, tt, 1); n != 0 {
		t.Errorf("selected drop target painted %d outline pixels, want 0 (fill without ring)", n)
	}
	if got := dropTargetMidWash(sel, tt, 1); got != plainWash {
		t.Errorf("selected drop target wash = %v, want the unselected wash %v (fill is kept)", got, plainWash)
	}
	if got := dropTargetMidWash(sel, tt, 1); got[3] == 0 {
		t.Error("selected drop target painted no wash at all — suppressing the ring must not drop the fill")
	}
}

// TestTree_DropTargetUnselectedKeepsRing is the other half of the rule: a
// drop-targeted row that is NOT selected carries no selection fill, so it
// keeps both the wash and the outline ring.
func TestTree_DropTargetUnselectedKeepsRing(t *testing.T) {
	installSelectionTheme(t)
	tt := reorderTree(RowReorderFlat, "A", "B", "C")

	s := armIntoDrop(t, tt, 1)
	if n := dropTargetEdgePrimaries(s, tt, 1); n == 0 {
		t.Error("unselected drop target painted no outline ring, want wash + ring")
	}
	if got := dropTargetMidWash(s, tt, 1); got[3] == 0 {
		t.Error("unselected drop target painted no wash, want wash + ring")
	}
}

// TestTree_DropGapSlotPaintsWashWithoutOutline pins the gap-slot half of the
// same rule: the inline insert preview is a fill-only band (wash plus the
// dragged row's label), with no outline around it.
func TestTree_DropGapSlotPaintsWashWithoutOutline(t *testing.T) {
	installSelectionTheme(t)
	tt := reorderTree(RowReorderFlat, "A", "B", "C")
	tt.dropGapRow = 1
	tt.dropGapH = tt.rowHOf(1)

	s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.drawDropGapSlot(s, theme.Active().Tokens)

	rect, ok := tt.dropGapSlotRect()
	if !ok {
		t.Fatal("no visible slot rect")
	}
	prim := theme.Active().Tokens.Primary
	pr, pg, pb, pa := prim.RGBA()
	img := s.Image()
	outline := 0
	for y := rect.Y - 2; y <= rect.Y+2; y++ {
		for x := rect.X; x < rect.X+rect.W; x++ {
			if r, g, bl, a := img.At(x, y).RGBA(); r == pr && g == pg && bl == pb && a == pa {
				outline++
			}
		}
	}
	if outline != 0 {
		t.Errorf("drop gap slot painted %d outline pixels, want 0 (fill only)", outline)
	}
	if r, g, bl, a := img.At(rect.X+rect.W/2, rect.Y+rect.H/2).RGBA(); a == 0 || (r == 0 && g == 0 && bl == 0) {
		t.Error("drop gap slot painted no wash — removing the outline must keep the fill")
	}
}
