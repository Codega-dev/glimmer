package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fiveSlotCard builds a card with every slot filled, ids prefixed by id.
func fiveSlotCard(id string) *Card {
	c := NewCard(id)
	c.SetMedia(NewLabel(id+"-media", "Media"))
	c.SetHeadline("Headline")
	c.SetSupporting("Supporting text that explains the card.")
	c.AddChild(NewLabel(id+"-free", "Body"))
	c.SetActions(NewButton(id+"-ok", "OK"))
	return c
}

// slotRects lays c out at r and answers each slot's bounds, in slot order.
func slotRects(c *Card, r render.Rect) []render.Rect {
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)
	return []render.Rect{
		core.FindByID(c, c.ID()+"-media").Bounds(),
		core.FindByID(c, c.ID()+"-headline").Bounds(),
		core.FindByID(c, c.ID()+"-supporting").Bounds(),
		c.Body().Bounds(),
		core.FindByID(c, c.ID()+"-actions").Bounds(),
	}
}

// A card with no leading widget keeps its slots as its own children and lays
// them out exactly like a card that never had one; one whose leading widget
// was set and cleared matches it rect for rect.
func TestCardWithoutLeadingLaysOutAsBefore(t *testing.T) {
	r := render.Rect{X: 10, Y: 20, W: 320, H: 400}
	plain := fiveSlotCard("a")
	if got := len(plain.Children()); got != 5 {
		t.Fatalf("a card with five slots and no leading widget has %d children, want the 5 slots", got)
	}
	if plain.Leading() != nil {
		t.Fatal("a new card has a leading widget")
	}
	want := slotRects(plain, r)

	cleared := fiveSlotCard("a")
	cleared.SetLeading(NewContainer("stripe"))
	slotRects(cleared, r)
	cleared.SetLeading(nil)
	got := slotRects(cleared, r)
	if len(cleared.Children()) != 5 {
		t.Fatalf("after clearing the leading widget the card has %d children, want the 5 slots", len(cleared.Children()))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("slot %d at %v after a cleared leading widget, want %v", i, got[i], want[i])
		}
	}
}

// With a leading widget the slot stack sits beside it, and the leading widget
// spans the stack's height.
func TestCardLeadingSpansTheStack(t *testing.T) {
	c := fiveSlotCard("b")
	stripe := NewContainer("stripe")
	w := theme.Active().Tokens.Space(1)
	stripe.SetMinSize(w, 0)
	c.SetLeading(stripe)
	if c.Leading() != stripe {
		t.Fatal("Leading does not report the widget SetLeading put there")
	}
	rects := slotRects(c, render.Rect{X: 0, Y: 0, W: 320, H: 400})
	sb := stripe.Bounds()
	stack := core.FindByID(c, "b-stack")
	if stack == nil {
		t.Fatal("no slot stack beside the leading widget")
	}
	kb := stack.Bounds()
	if sb.W != w {
		t.Errorf("leading widget is %d wide, want its own %d", sb.W, w)
	}
	if kb.X < sb.X+sb.W {
		t.Errorf("stack starts at x=%d, inside the leading widget ending at %d", kb.X, sb.X+sb.W)
	}
	if sb.Y != kb.Y || sb.H != kb.H || sb.H == 0 {
		t.Errorf("leading widget spans y=%d h=%d, want the stack's y=%d h=%d", sb.Y, sb.H, kb.Y, kb.H)
	}
	for i, r := range rects {
		if r.X < kb.X || r.X+r.W > kb.X+kb.W {
			t.Errorf("slot %d at %v is outside the stack %v", i, r, kb)
		}
	}
	// The leading widget is not a slot: the slots stay in their order
	// inside the stack.
	kids := stack.Children()
	if len(kids) != 5 || kids[3] != c.Body() {
		t.Fatalf("stack holds %d children, want the 5 slots in order", len(kids))
	}
}

// AddChild still reaches the body while a leading widget is set.
func TestCardLeadingAddChildReachesBody(t *testing.T) {
	c := NewCard("c")
	c.SetLeading(NewContainer("stripe"))
	lbl := NewLabel("free", "x")
	c.AddChild(lbl)
	c.SetHeadline("Spec")
	if !cardHasChild(c.Body(), lbl) {
		t.Fatal("AddChild with a leading widget did not land in the body")
	}
	if core.FindByID(c, "free") != lbl {
		t.Fatal("FindByID cannot reach a body child through a card with a leading widget")
	}
	c.RemoveChild(lbl)
	if cardHasChild(c.Body(), lbl) {
		t.Fatal("RemoveChild left the child in the body")
	}
}
