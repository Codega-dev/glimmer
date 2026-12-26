package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// trailingDividerBar is a bar of three toggle groups whose dividers all come
// after the last group, so none of them is drawn.
func trailingDividerBar() *Toolbar {
	tb := NewToolbar("tb")
	for i := range 3 {
		g := NewButtonGroup(fmt.Sprintf("g%d", i), theme.ButtonText)
		g.MultiToggle = true
		for j := range 4 {
			g.AddButton(fmt.Sprintf("g%d-b%d", i, j), "Item")
		}
		tb.AddSection(g, 0)
	}
	tb.AddDivider()
	tb.AddDivider()
	return tb
}

// A divider that is not drawn takes no room. The editor toolbar's dividers
// all sat behind its last group, hidden but counted, so on 2026-12-21 it
// folded Numbered list, Checkbox, Quote and Code block in a row they fit.
func TestToolbar_HiddenDividersTakeNoRoom(t *testing.T) {
	tb := trailingDividerBar()
	nat := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{W: nat.W, H: nat.H})
	for _, ch := range tb.AuthoredChildren() {
		if g, ok := ch.(*ButtonGroup); ok {
			for _, b := range groupButtons(g) {
				if !b.Base().IsVisible() {
					t.Errorf("at its natural width %d the bar folded %q", nat.W, b.ID())
				}
			}
		}
	}
}

// foldState names every folded button and whether ⋮ holds any. It reads the
// fold itself, not Children: dividers and ⋮ join those only once laid out.
func foldState(tb *Toolbar) string {
	var folded []string
	for _, ch := range tb.AuthoredChildren() {
		if g, ok := ch.(*ButtonGroup); ok {
			for _, b := range groupButtons(g) {
				if !b.Base().IsVisible() {
					folded = append(folded, b.ID())
				}
			}
		}
	}
	return fmt.Sprintf("%v (overflow %v)", folded, tb.IsOverflowing())
}

// Laying a bar out at the width it measured folds nothing more. Hosts measure
// at the width on offer and lay out at the answer.
func TestToolbar_LayoutAtTheMeasuredWidthKeepsTheFold(t *testing.T) {
	for name, build := range map[string]func() *Toolbar{
		"trailing dividers": trailingDividerBar,
		"section bar":       func() *Toolbar { tb, _, _ := sectionBar(); return tb },
	} {
		nat := build().Measure(render.Constraints{})
		for w := nat.W; w > nat.W/3; w -= 7 {
			tb := build()
			got := tb.Measure(render.Constraints{MaxW: w})
			offered := build()
			offered.Layout(render.Rect{W: w, H: got.H})
			want := foldState(offered)
			tb.Layout(render.Rect{W: got.W, H: got.H})
			have := foldState(tb)
			if want != have {
				t.Fatalf("%s: offered %d, measured %d; layout there folds %s, at the offered width %s",
					name, w, got.W, have, want)
			}
		}
	}
}
