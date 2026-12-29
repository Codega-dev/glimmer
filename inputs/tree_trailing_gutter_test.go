package inputs

import (
	"image"
	"image/color"
	"strconv"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var gutterTreeBounds = render.Rect{X: 10, Y: 10, W: 400, H: 200}

// gutterTree builds a Deletable Tree with three columns and 40 rows. With
// overflow it scrolls itself (OverflowAuto), so its vertical bar claims a
// gutter inside Bounds(); without it the Tree has no gutter.
func gutterTree(t *testing.T, overflow bool) *Tree {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
			OnSurface:        color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
			OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
			SurfaceDim:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
			OutlineVariant:   color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
			SpacingBase:      4,
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
	tt := NewTree("gt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}, {Title: "C"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	if overflow {
		tt.OverflowY = OverflowAuto
	}
	items := make([]Row, 0, 40)
	for i := 0; i < 40; i++ {
		items = append(items, Row{Key: RowKey("r" + strconv.Itoa(i)), Label: "row " + strconv.Itoa(i)})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.Layout(gutterTreeBounds)
	if overflow && tt.gutterW() == 0 {
		t.Fatal("OverflowAuto Tree with 40 rows shows no vertical bar")
	}
	return tt
}

// hoverRow moves the pointer onto the middle of row's cells and returns the
// pointer position.
func hoverRow(tt *Tree, row int) render.Point {
	y := tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2
	p := render.Point{X: tt.Bounds().X + 20, Y: y}
	tt.OnMouseMove(&core.MouseMoveEvent{Pos: p})
	return p
}

func TestTree_TrailingSlot_EndsAtScrollbarGutter(t *testing.T) {
	tt := gutterTree(t, true)
	hoverRow(tt, 2)

	slot := tt.rowDeleteRect(2)
	if slot.IsEmpty() {
		t.Fatal("hovered row has no delete slot")
	}
	view := tt.bodyViewport()
	if want := tt.Bounds().Right() - tt.gutterW(); slot.Right() != want {
		t.Errorf("slot right = %d, want Bounds().Right()-gutterW() = %d", slot.Right(), want)
	}
	if slot.Right() != view.Right() {
		t.Errorf("slot right = %d, want row viewport right %d", slot.Right(), view.Right())
	}
	btn := tt.deleteBtnFor(tt.visible[2]).Bounds()
	if btn.IsEmpty() || btn.X < view.X || btn.Right() > view.Right() {
		t.Errorf("delete button %+v not wholly inside row viewport %+v", btn, view)
	}
	last := tt.columnRectInRow(len(tt.columns)-1, 2)
	if slot.X != last.Right() {
		t.Errorf("slot left = %d, last column cell right = %d; want equal", slot.X, last.Right())
	}
}

// renderHovered hovers row, lays tt out and renders it on a CPU surface.
func renderHovered(tt *Tree, row int) *image.RGBA {
	hoverRow(tt, row)
	tt.Layout(tt.Bounds())
	s := canvas.NewCPUSurface(tt.Bounds().Right()+8, tt.Bounds().Bottom()+8)
	tt.Draw(s)
	return s.Image()
}

// glyphBox is the deleteIconSize square layoutDeleteBtn centres in the
// hovered row's delete button: where the trash glyph is painted.
func glyphBox(tt *Tree, row int) render.Rect {
	b := tt.deleteBtnFor(tt.visible[row]).Bounds()
	return render.Rect{
		X: b.X + (b.W-deleteIconSize())/2,
		Y: b.Y + (b.H-deleteIconSize())/2,
		W: deleteIconSize(),
		H: deleteIconSize(),
	}
}

func TestTree_TrailingSlot_GlyphWholeAndOutOfGutter(t *testing.T) {
	scrolling := gutterTree(t, true)
	plain := gutterTree(t, false)

	imgS := renderHovered(scrolling, 2)
	imgP := renderHovered(plain, 2)
	boxS, boxP := glyphBox(scrolling, 2), glyphBox(plain, 2)

	// The glyph on the scrolling Tree is pixel-for-pixel the glyph on the
	// Tree with no gutter: nothing of it is clipped away.
	ink := 0
	for dy := 0; dy < deleteIconSize(); dy++ {
		for dx := 0; dx < deleteIconSize(); dx++ {
			cs := imgS.RGBAAt(boxS.X+dx, boxS.Y+dy)
			cp := imgP.RGBAAt(boxP.X+dx, boxP.Y+dy)
			if cp != imgP.RGBAAt(boxP.X, boxP.Y) {
				ink++
			}
			if cs != cp {
				t.Fatalf("glyph pixel (%d,%d) = %v on the scrolling Tree, %v without a gutter", dx, dy, cs, cp)
			}
		}
	}
	if ink == 0 {
		t.Fatal("reference Tree drew no glyph pixels")
	}

	// None of the glyph lies in the gutter: the glyph box ends left of it,
	// and hovering changes no gutter pixel on the hovered row.
	gx := scrolling.Bounds().Right() - scrolling.gutterW()
	if boxS.Right() > gx {
		t.Errorf("glyph box right %d reaches into the gutter at x=%d", boxS.Right(), gx)
	}
	slot := scrolling.rowDeleteRect(2)
	scrolling.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: -50, Y: -50}})
	s0 := canvas.NewCPUSurface(scrolling.Bounds().Right()+8, scrolling.Bounds().Bottom()+8)
	scrolling.Layout(scrolling.Bounds())
	scrolling.Draw(s0)
	base := s0.Image()
	for y := slot.Y; y < slot.Bottom(); y++ {
		for x := gx; x < scrolling.Bounds().Right(); x++ {
			if imgS.RGBAAt(x, y) != base.RGBAAt(x, y) {
				t.Fatalf("hover changed gutter pixel (%d,%d)", x, y)
			}
		}
	}
}

func TestTree_TrailingSlot_ClickDeletesAndGutterPressScrolls(t *testing.T) {
	pd := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(pd) })
	d := dispatch.ActiveDispatcher()

	tt := gutterTree(t, true)
	deleted := 0
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			deleted++
		}
	})

	hoverRow(tt, 2)
	tt.Layout(tt.Bounds())
	glyph := glyphBox(tt, 2)
	cy := glyph.Y + glyph.H/2

	// A press in the gutter beside the hovered row grabs the scroll bar.
	gutterPt := render.ScreenPoint{X: tt.Bounds().Right() - tt.gutterW()/2, Y: cy}
	d.SimulateMouseDown(tt, core.MouseButtonLeft, gutterPt, core.Modifiers(0), time.Now())
	if !tt.scroll.Dragging() {
		t.Errorf("gutter press did not start a scroll drag")
	}
	d.SimulateMouseUp(tt, core.MouseButtonLeft, gutterPt, core.Modifiers(0), time.Now())
	if deleted != 0 {
		t.Fatalf("gutter press deleted %d rows", deleted)
	}

	// The gutter press may have scrolled; put row 2 back under the pointer.
	tt.SetScrollOffset(0, 0)
	hoverRow(tt, 2)
	tt.Layout(tt.Bounds())
	glyph = glyphBox(tt, 2)
	d.SimulateClick(tt, core.MouseButtonLeft,
		render.ScreenPoint{X: glyph.X + glyph.W/2, Y: glyph.Y + glyph.H/2}, core.Modifiers(0), time.Now())
	if deleted != 1 {
		t.Errorf("click on the glyph deleted %d rows, want 1", deleted)
	}
}

func TestTree_AddColumnSlot_EndsAtScrollbarGutter(t *testing.T) {
	tt := gutterTree(t, true)
	tt.SubscribeAddColumn(func() {})
	tt.Layout(gutterTreeBounds)
	hoverRow(tt, 2)

	add := tt.addColumnRect()
	if add.IsEmpty() {
		t.Fatal("no add-column slot")
	}
	gx := tt.Bounds().Right() - tt.gutterW()
	if add.Right() != gx {
		t.Errorf("add-column slot right = %d, want gutter's left edge %d", add.Right(), gx)
	}
	del := tt.rowDeleteRect(2)
	if add.X != del.X || add.Right() != del.Right() {
		t.Errorf("add-column slot [%d,%d) not aligned with delete slot [%d,%d)", add.X, add.Right(), del.X, del.Right())
	}
	btn := tt.addColBtn.Bounds()
	hdr := render.Rect{X: tt.Bounds().X, Y: tt.headerTop(), W: tt.Bounds().W, H: tt.headerH()}
	if btn.IsEmpty() || btn.Right() > gx || btn.X < add.X || btn.Y < hdr.Y || btn.Bottom() > hdr.Bottom() {
		t.Errorf("add-column button %+v not inside header %+v and left of gutter x=%d", btn, hdr, gx)
	}
}
