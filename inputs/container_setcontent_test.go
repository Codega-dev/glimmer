package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestContainer_SetContentReplacesEveryChild pins the replace half of the
// SetContent contract: every earlier child is removed (unparented and
// unmounted) and w becomes the only child, parented to the container.
func TestContainer_SetContentReplacesEveryChild(t *testing.T) {
	c := NewContainer("c")
	a, b := core.NewBaseWidget("a"), core.NewBaseWidget("b")
	unmounts := 0
	a.OnUnmount = func() { unmounts++ }
	b.OnUnmount = func() { unmounts++ }
	c.AddChild(a)
	c.AddChild(b)

	w := NewLabel("w", "content")
	c.SetContent(w)
	if kids := c.Children(); len(kids) != 1 || kids[0] != w {
		t.Fatalf("children = %v, want only w", kids)
	}
	if w.Parent() != core.Widget(c) {
		t.Errorf("w.Parent() = %v, want the container", w.Parent())
	}
	if a.Parent() != nil || b.Parent() != nil {
		t.Errorf("old children still parented: a=%v b=%v", a.Parent(), b.Parent())
	}
	if unmounts != 2 {
		t.Errorf("unmounts = %d, want 2", unmounts)
	}

	// A second swap replaces the first content.
	x := NewLabel("x", "other")
	c.SetContent(x)
	if kids := c.Children(); len(kids) != 1 || kids[0] != x {
		t.Fatalf("children after second swap = %v, want only x", kids)
	}
	if w.Parent() != nil {
		t.Errorf("first content still parented after the swap")
	}
}

// TestContainer_SetContentNilEmpties pins SetContent(nil): no children left.
func TestContainer_SetContentNilEmpties(t *testing.T) {
	c := NewContainer("c")
	c.AddChild(NewLabel("a", "a"))
	c.AddChild(NewLabel("b", "b"))
	c.SetContent(nil)
	if n := len(c.Children()); n != 0 {
		t.Fatalf("children = %d, want 0", n)
	}
	c.SetContent(nil) // empty stays empty, and must not panic
	if n := len(c.Children()); n != 0 {
		t.Fatalf("children after second nil = %d, want 0", n)
	}
}

// TestContainer_SetContentSameIsNoOp pins the no-change case: SetContent(w)
// when w is already the only child neither removes nor unmounts it.
func TestContainer_SetContentSameIsNoOp(t *testing.T) {
	c := NewContainer("c")
	w := core.NewBaseWidget("w")
	unmounts := 0
	w.OnUnmount = func() { unmounts++ }
	c.SetContent(w)
	c.SetContent(w)
	if kids := c.Children(); len(kids) != 1 || kids[0] != w {
		t.Fatalf("children = %v, want only w", kids)
	}
	if unmounts != 0 {
		t.Errorf("unmounts = %d, want 0", unmounts)
	}
	if w.Parent() != core.Widget(c) {
		t.Errorf("w lost its parent")
	}
}

// TestContainer_SetContentMeasuresAndLaysOutTheNewChild pins that a swap is
// picked up by the next Measure and Layout: the container measures to the new
// content, and the new content, not the old, receives bounds.
func TestContainer_SetContentMeasuresAndLaysOutTheNewChild(t *testing.T) {
	c := NewContainer("c")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(0))
	small := testutil.NewFakeLeaf("small", 40, 20)
	c.SetContent(small)
	con := render.Constraints{MaxW: 800, MaxH: 600}
	before := c.Measure(con)
	c.Layout(render.Rect{W: before.W, H: before.H})

	big := testutil.NewFakeLeaf("big", 120, 60)
	c.SetContent(big)
	after := c.Measure(con)
	if after.W < 120 || after.H < 60 {
		t.Fatalf("measure after swap = %v, want at least 120x60", after)
	}
	if after == before {
		t.Fatalf("measure unchanged by the swap: %v", after)
	}
	c.Layout(render.Rect{W: after.W, H: after.H})
	if bb := big.Bounds(); bb.H != 60 || bb.W <= 0 {
		t.Errorf("new content bounds = %v, want height 60", bb)
	}
	for _, ch := range c.Children() {
		if ch == core.Widget(small) {
			t.Fatal("old content still in the tree after the swap")
		}
	}
}

// TestCard_SetContentRoutesToBody pins Card's routing: SetContent fills the
// body slot, never the card's own child list.
func TestCard_SetContentRoutesToBody(t *testing.T) {
	card := NewCard("card")
	own := len(card.Container.Children())
	w := NewLabel("w", "content")
	card.SetContent(w)
	if kids := card.Body().Children(); len(kids) != 1 || kids[0] != w {
		t.Fatalf("body children = %v, want only w", kids)
	}
	if got := len(card.Container.Children()); got != own {
		t.Errorf("card's own children = %d, want %d (unchanged)", got, own)
	}
}
