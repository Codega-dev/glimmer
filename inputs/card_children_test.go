package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// A child added to a Card lands in its body and survives the slot rebuild
// every setter triggers; before, it was filed on the card's own slot list,
// after the actions row, and the next SetHeadline dropped it.
func TestCardAddChildLandsInTheBody(t *testing.T) {
	c := NewCard("card")
	grid := NewLabel("grid", "rows")
	c.AddChild(grid)
	c.SetHeadline("Spec")
	c.SetActions(NewButton("accept", "Accept"))

	if !cardHasChild(c.Body(), grid) {
		t.Fatal("the child is not in the body after a rebuild")
	}
	for _, ch := range c.Children() {
		if ch == grid {
			t.Fatal("the child sits on the card's slot list, not in the body")
		}
	}
	if core.FindByID(c, "grid") != grid {
		t.Fatal("FindByID cannot reach a body child through the card")
	}
	c.RemoveChild(grid)
	if cardHasChild(c.Body(), grid) {
		t.Fatal("RemoveChild left the child in the body")
	}
}

func cardHasChild(parent core.Widget, w core.Widget) bool {
	for _, ch := range parent.Children() {
		if ch == w {
			return true
		}
	}
	return false
}
