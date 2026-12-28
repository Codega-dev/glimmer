package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// iconBar is three groups of icon buttons with dividers between them, which fold
// from the right in the given way.
func iconBar(mode ToolbarSectionCollapse) *Toolbar {
	tb := NewToolbar("bar")
	for i, names := range [][]string{{"Save", "Undo"}, {"Cut", "Copy"}, {"Zoom in", "Zoom out"}} {
		if i > 0 {
			tb.AddDivider()
		}
		g := NewButtonGroup("group"+names[0], theme.ButtonText)
		for _, name := range names {
			b := g.AddActionButton("id-"+name, "", nil)
			g.SetButtonVariant(b, theme.ButtonIcon)
			b.SetStartIcon(theme.IconAdd)
			b.SetTooltip(name)
		}
		tb.AddChild(g)
		tb.SetSectionCollapse(g, mode)
	}
	return tb
}

func fitTo(tb *Toolbar, w int) {
	tb.Layout(render.Rect{W: w, H: tb.Measure(render.Constraints{MaxW: w}).H})
}

// An icon button has no text. Where it folds into a menu, the menu calls it by its
// tooltip.
func TestToolbar_AMenuNamesFoldedIconButtons(t *testing.T) {
	tb := iconBar(ToolbarCollapseSpill)
	fitTo(tb, tb.Measure(render.Constraints{}).W-1)
	for i, want := range []string{"Zoom in", "Zoom out"} {
		items := tb.spilledOptions()
		if len(items) != 2 || items[i].Label != want {
			t.Fatalf("⋮ holds %+v, want Zoom in and Zoom out", items)
		}
	}
	tb = iconBar(ToolbarCollapseCompact)
	fitTo(tb, tb.Measure(render.Constraints{}).W-1)
	for _, d := range tb.compacts {
		if o := d.Options(); d.Base().IsVisible() && (o[0].Label != "Zoom in" || o[1].Label != "Zoom out") {
			t.Errorf("the group's menu holds %+v", o)
		}
	}
}

// The button of the overflow menu is an icon button like those beside it, and has a
// name.
func TestToolbar_OverflowIsAnIconButton(t *testing.T) {
	tb := iconBar(ToolbarCollapseSpill)
	fitTo(tb, tb.Measure(render.Constraints{}).W-1)
	more := tb.overflowBtn
	if b := more.Bounds(); b.W != b.H && b.W > 2*b.H {
		t.Errorf("⋮ is %d wide and %d high", b.W, b.H)
	}
	if !more.IsIconOnly() || more.Tooltip == "" {
		t.Errorf("⋮ has the variant %v and the tooltip %q", more.Variant, more.Tooltip)
	}
}

// Whatever has folded away, a divider always has something between it and the next.
func TestToolbar_NoTwoDividersInARow(t *testing.T) {
	whole := iconBar(ToolbarCollapseSpill).Measure(render.Constraints{}).W
	for w := whole; w > whole/3; w-- {
		tb := iconBar(ToolbarCollapseSpill)
		groups := tb.AuthoredChildren()
		tb.SetSectionPriority(groups[0], 1)
		tb.SetSectionPriority(groups[4], 1) // so the group in the middle folds first
		fitTo(tb, w)
		dividers, shown := 0, 0
		for _, ch := range tb.Children() {
			if ch.Base().Bounds().W == 0 {
				continue
			}
			switch g := ch.(type) {
			case *Separator:
				dividers++
			case *ButtonGroup:
				if hasVisibleMember(g) {
					shown++
				}
			}
		}
		if dividers > max(shown-1, 0) {
			t.Fatalf("%d wide: %d dividers between %d groups", w, dividers, shown)
		}
	}
}
