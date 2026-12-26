package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTabView_AddButtonIsAChildButton pins the composed "+" step: the
// strip-end affordance is a real child Button (Icon variant, add glyph,
// "Add tab" tooltip) that is part of Children() only while ShowAddButton
// and an add subscriber are present, is laid out centred inside its
// reservation, and publishes SubscribeAddTab through its own click path.
func TestTabView_AddButtonIsAChildButton(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	fired := 0
	tv.SubscribeAddTab(func() { fired++ })
	tv.ShowAddButton = true
	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	if tv.addButton == nil {
		t.Fatal("addButton must exist for every TabView")
	}
	found := false
	for _, c := range tv.Children() {
		if c == core.Widget(tv.addButton) {
			found = true
			break
		}
	}
	if !found {
		t.Error("add Button must be part of Children() while ShowAddButton and an add subscriber are present")
	}
	rect := tv.addButtonRect()
	bb := tv.addButton.Bounds()
	if bb.X < rect.X || bb.Y < rect.Y || bb.Right() > rect.Right() || bb.Bottom() > rect.Bottom() {
		t.Errorf("add button bounds %+v must lie inside addButtonRect %+v", bb, rect)
	}
	if got, want := bb.X+bb.W/2, rect.X+rect.W/2; got < want-1 || got > want+1 {
		t.Errorf("add button centre X = %d, want reservation centre %d (within 1px)", got, want)
	}
	if got, want := bb.Y+bb.H/2, rect.Y+rect.H/2; got < want-1 || got > want+1 {
		t.Errorf("add button centre Y = %d, want reservation centre %d (within 1px)", got, want)
	}
	if tv.addButton.Variant != theme.ButtonIcon {
		t.Errorf("add button Variant = %v, want ButtonIcon", tv.addButton.Variant)
	}
	if tv.addButton.Label.IconName != theme.IconAdd {
		t.Errorf("add button IconName = %q, want %q (theme.IconAdd)", tv.addButton.Label.IconName, theme.IconAdd)
	}
	if tv.addButton.Tooltip != "Add tab" {
		t.Errorf("add button Tooltip = %q, want %q", tv.addButton.Tooltip, "Add tab")
	}
	tv.addButton.TriggerClick()
	if fired != 1 {
		t.Errorf("add published %d times, want 1", fired)
	}

	// Opted out: the reservation collapses and the button leaves Children.
	tv.ShowAddButton = false
	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	for _, c := range tv.Children() {
		if c == core.Widget(tv.addButton) {
			t.Error("add Button must be absent from Children() with ShowAddButton=false")
		}
	}
}

// TestTabView_AddCellPaintsNothingSquare pins that the strip-end "+" is
// not a painted square: a laid-out TabView with the add button draws
// nothing outside the rounded container frame, so the container's
// top-right corner pixel is still untouched ground.
func TestTabView_AddCellPaintsNothingSquare(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.ShowAddButton = true
	tv.SubscribeAddTab(func() {})
	const W, H = 300, 200
	tv.Layout(render.Rect{X: 0, Y: 0, W: W, H: H})
	s := canvas.NewCPUSurface(W, H)
	tv.Draw(s)

	b := tv.Bounds()
	got := s.Image().RGBAAt(b.X+b.W-1, b.Y)
	if got.A != 0 {
		t.Errorf("container top-right corner pixel = %#v, want transparent ground (nothing square outside the rounded frame)", got)
	}
}

// TestTabView_CloseButtonVerticallyCentred pins the close-slot alignment:
// each close button's centre Y equals the strip's centre Y (within 1px),
// in both the FullWidth and Standard variants.
func TestTabView_CloseButtonVerticallyCentred(t *testing.T) {
	for _, variant := range []TabVariant{TabVariantStandard, TabVariantFullWidth} {
		tv := NewTabView("tv")
		tv.Closable = true
		tv.AddTab("Home", core.NewBaseWidget("a"))
		tv.AddTab("Search", core.NewBaseWidget("b"))
		tv.AddTab("Settings", core.NewBaseWidget("c"))
		tv.SetVariant(variant)
		tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})

		stripCY := tv.Bounds().Y + tv.StripHeight/2
		for i, cb := range tv.closeButtons {
			if cb == nil {
				t.Fatalf("variant %v: closeButtons[%d] is nil", variant, i)
			}
			ccy := cb.Bounds().Y + cb.Bounds().H/2
			if d := ccy - stripCY; d < -1 || d > 1 {
				t.Errorf("variant %v: close button %d centre Y = %d, want strip centre %d (within 1px)", variant, i, ccy, stripCY)
			}
		}
	}
}

// TestTabView_BadgeSitsAfterItsLabel pins the badge anchor: for a tab with
// a count badge and a tab after it, the gap from the label's text end
// (button right edge minus its own right padding) to the badge left edge
// is Space(theme.GapUnitTight), the gap from the badge right edge to the
// next tab button's left edge is Space(GapUnitTight), and the last tab's
// badge right edge sits at least Space(GapUnitTight) inside the container.
func TestTabView_BadgeSitsAfterItsLabel(t *testing.T) {
	tok := theme.Active().Tokens
	tv := NewTabView("tv")
	tv.AddTab("Inbox", core.NewBaseWidget("a"))
	tv.AddTab("Sent", core.NewBaseWidget("b"))
	b := NewBadge("b0")
	b.SetCount(5)
	tv.SetTabBadge(0, b)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})
	tv.Draw(canvas.NewCPUSurface(1000, 200))

	btn := tv.HeaderButton(0)
	padR := tabLabelPadRight(btn)
	textEnd := btn.Bounds().Right() - padR
	bb := tv.TabBadge(0).Bounds()
	if got, want := bb.X-textEnd, tok.Space(theme.GapUnitTight); got != want {
		t.Errorf("badge left gap = %d, want Space(GapUnitTight) = %d", got, want)
	}
	next := tv.HeaderButton(1)
	if got, want := next.Bounds().X-bb.Right(), tok.Space(theme.GapUnitTight); got != want {
		t.Errorf("badge-to-next-tab gap = %d, want Space(GapUnitTight) = %d", got, want)
	}

	// Last tab: lay out at exactly the strip's natural width so the tail
	// tab ends at the container edge, and the badge must still clear it.
	last := NewBadge("b1")
	last.SetCount(42)
	tv.SetTabBadge(1, last)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})
	natW := tv.stripNaturalW
	tv.Layout(render.Rect{X: 0, Y: 0, W: natW, H: 200})
	tv.Draw(canvas.NewCPUSurface(natW, 200))
	lbb := tv.TabBadge(1).Bounds()
	if got, want := tv.Bounds().Right()-lbb.Right(), tok.Space(theme.GapUnitTight); got < want {
		t.Errorf("last badge to container-edge gap = %d, want at least Space(GapUnitTight) = %d", got, want)
	}
}
