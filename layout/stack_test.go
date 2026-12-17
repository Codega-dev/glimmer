package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestStackContainmentAndHits(t *testing.T) {
	block := testutil.NewFakeLeaf("block", 200, 100)
	card := testutil.NewFakeLeaf("card", 150, 80)
	badge := testutil.NewFakeLeaf("badge", 80, 50)

	// block is stretched on both axes (the zero alignment), card is centred,
	// badge is aligned to the end on both axes.
	block.Base().SetStackAlignH(core.StackAlignStretch)
	block.Base().SetStackAlignV(core.StackAlignStretch)
	card.Base().SetStackAlignH(core.StackAlignCenter)
	card.Base().SetStackAlignV(core.StackAlignCenter)
	badge.Base().SetStackAlignH(core.StackAlignEnd)
	badge.Base().SetStackAlignV(core.StackAlignEnd)

	host := core.NewBaseWidget("host")
	host.SetLayout(NewStackLayout())
	host.SetChildren([]core.Widget{block, card, badge})

	area := render.Rect{X: 0, Y: 0, W: 300, H: 300}
	host.Measure(render.Constraints{MaxW: area.W, MaxH: area.H})
	host.Layout(area)

	if got := block.Bounds(); got != area {
		t.Fatalf("stretched block bounds = %+v, want %+v", got, area)
	}
	if got := card.Bounds(); got != (render.Rect{X: 75, Y: 110, W: 150, H: 80}) {
		t.Fatalf("centred card bounds = %+v, want {75 110 150 80}", got)
	}
	if got := badge.Bounds(); got != (render.Rect{X: 220, Y: 250, W: 80, H: 50}) {
		t.Fatalf("end-aligned badge bounds = %+v, want {220 250 80 50}", got)
	}

	testutil.AssertBoundsContainment(t, host)

	blockPoint := render.Point{X: 50, Y: 50}
	cardPoint := render.Point{X: 100, Y: 120}
	badgePoint := render.Point{X: 250, Y: 270}
	points := []render.Point{blockPoint, cardPoint, badgePoint}
	testutil.AssertHitTestProperty(t, host, points, dispatch.HitTest)

	if hit := dispatch.HitTest(host, cardPoint); hit == nil || hit.ID() != "card" {
		t.Errorf("HitTest over card = %v, want card", hitID(hit))
	}
	if hit := dispatch.HitTest(host, blockPoint); hit == nil || hit.ID() != "block" {
		t.Errorf("HitTest outside card = %v, want block", hitID(hit))
	}
	if hit := dispatch.HitTest(host, badgePoint); hit == nil || hit.ID() != "badge" {
		t.Errorf("HitTest over badge = %v, want badge", hitID(hit))
	}

	// An Inert stretched layer added last covers the whole area but is
	// hit-transparent, so the card underneath still takes the hit.
	scrim := testutil.NewFakeLeaf("scrim", 100, 100)
	scrim.Base().SetStackAlignH(core.StackAlignStretch)
	scrim.Base().SetStackAlignV(core.StackAlignStretch)
	scrim.Base().Inert = true
	host.AddChild(scrim)
	host.Layout(area)

	if got := scrim.Bounds(); got != area {
		t.Fatalf("stretched inert layer bounds = %+v, want %+v", got, area)
	}
	testutil.AssertBoundsContainment(t, host)
	testutil.AssertHitTestProperty(t, host, points, dispatch.HitTest)
	if hit := dispatch.HitTest(host, cardPoint); hit == nil || hit.ID() != "card" {
		t.Errorf("HitTest over card through inert layer = %v, want card", hitID(hit))
	}
	if hit := dispatch.HitTest(host, blockPoint); hit == nil || hit.ID() != "block" {
		t.Errorf("HitTest outside card through inert layer = %v, want block", hitID(hit))
	}
}

func hitID(w core.Widget) string {
	if w == nil {
		return "nil"
	}
	return w.ID()
}

func TestStackMeasureIsLargestChild(t *testing.T) {
	child1 := testutil.NewFakeLeaf("c1", 100, 80)
	child2 := testutil.NewFakeLeaf("c2", 120, 60)
	child3 := testutil.NewFakeLeaf("c3", 80, 100)

	child1.Base().SetStackAlignH(core.StackAlignStretch)
	child1.Base().SetStackAlignV(core.StackAlignStretch)
	child2.Base().SetStackAlignH(core.StackAlignStart)
	child2.Base().SetStackAlignV(core.StackAlignStart)
	child3.Base().SetStackAlignH(core.StackAlignEnd)
	child3.Base().SetStackAlignV(core.StackAlignEnd)

	host := core.NewBaseWidget("host")
	host.SetLayout(NewStackLayout())
	host.SetChildren([]core.Widget{child1, child2, child3})

	measure := host.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	// Measure should be per-axis maximum of children's measures plus padding.
	// Children's natural sizes: 100x80, 120x60, 80x100. Max W = 120, Max H = 100.
	// Plus padding (0 since no padding set).
	if got := measure.W; got != 120 {
		t.Errorf("Measure W = %d, want 120 (max of children's widths)", got)
	}
	if got := measure.H; got != 100 {
		t.Errorf("Measure H = %d, want 100 (max of children's heights)", got)
	}
}

func TestStackEdgeCases(t *testing.T) {
	// Zero children: Measure and MinSize equal the padding.
	host := core.NewBaseWidget("host")
	host.SetLayout(NewStackLayout())

	measure := host.Measure(render.Constraints{})
	if got := measure.W; got != 0 {
		t.Errorf("zero children Measure W = %d, want 0 (padding only)", got)
	}
	if got := measure.H; got != 0 {
		t.Errorf("zero children Measure H = %d, want 0 (padding only)", got)
	}

	// MinSize is on the layout, not the widget.
	minSize := host.LayoutEngine().MinSize(nil)
	if got := minSize.W; got != 0 {
		t.Errorf("zero children MinSize W = %d, want 0 (padding only)", got)
	}
	if got := minSize.H; got != 0 {
		t.Errorf("zero children MinSize H = %d, want 0 (padding only)", got)
	}

	// A Center-aligned child measuring 500x500 in a 200x100 area gets exactly the area.
	child := testutil.NewFakeLeaf("center", 500, 500)
	child.Base().SetStackAlignH(core.StackAlignCenter)
	child.Base().SetStackAlignV(core.StackAlignCenter)

	host2 := core.NewBaseWidget("host2")
	host2.SetLayout(NewStackLayout())
	host2.SetChildren([]core.Widget{child})

	host2.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	b := child.Bounds()
	if got := b.W; got != 200 {
		t.Errorf("center child width = %d, want 200 (area width)", got)
	}
	if got := b.H; got != 100 {
		t.Errorf("center child height = %d, want 100 (area height)", got)
	}

	// A Stretch child with Hints.Max 50x50 gets 50x50 at the area's top-left.
	stretch := testutil.NewFakeLeaf("stretch", 100, 100)
	stretch.Base().SetStackAlignH(core.StackAlignStretch)
	stretch.Base().SetStackAlignV(core.StackAlignStretch)
	stretch.Base().SetMaxSize(50, 50)

	host3 := core.NewBaseWidget("host3")
	host3.SetLayout(NewStackLayout())
	host3.SetChildren([]core.Widget{stretch})

	host3.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	bs := stretch.Bounds()
	if got := bs.W; got != 50 {
		t.Errorf("stretch child width = %d, want 50 (Hints.Max clamped)", got)
	}
	if got := bs.H; got != 50 {
		t.Errorf("stretch child height = %d, want 50 (Hints.Max clamped)", got)
	}
	if got := bs.X; got != 0 {
		t.Errorf("stretch child X = %d, want 0 (start position)", got)
	}
	if got := bs.Y; got != 0 {
		t.Errorf("stretch child Y = %d, want 0 (start position)", got)
	}

	// A hidden child gets a zero-size slot.
	hidden := testutil.NewFakeLeaf("hidden", 100, 100)
	hidden.SetVisible(false)

	host4 := core.NewBaseWidget("host4")
	host4.SetLayout(NewStackLayout())
	host4.SetChildren([]core.Widget{hidden})

	host4.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	hb := hidden.Bounds()
	if got := hb.W; got != 0 {
		t.Errorf("hidden child width = %d, want 0", got)
	}
	if got := hb.H; got != 0 {
		t.Errorf("hidden child height = %d, want 0", got)
	}
}
