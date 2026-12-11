package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroupCollapseKeepsWholeButtons locks the whole-button collapse
// contract: a CollapseToMenu rail never narrows a visible button below its
// unconstrained width. It reproduces the cut-label case with three Outlined
// buttons laid out between only-⋮-fits and all-fit, with widths computed
// from real measures plus Gap joints.
func TestButtonGroupCollapseKeepsWholeButtons(t *testing.T) {
	applyDefaultTheme(t)

	newReportedGroup := func() *ButtonGroup {
		bg := NewButtonGroup("bg", theme.ButtonOutlined)
		bg.Gap = 4
		bg.CollapseToMenu = true
		bg.SetStretch(1, 0)
		bg.AddButton("start", "Start")
		bg.AddButton("stop", "Stop")
		bg.AddButton("restart", "Restart")
		return bg
	}

	measureWidths := func(bg *ButtonGroup) (rowH int, widths []int, ovW int) {
		nat := bg.Measure(render.Constraints{})
		if nat.H <= 0 {
			t.Fatalf("natural height = %d, want > 0", nat.H)
		}
		rowH = nat.H
		widths = make([]int, 3)
		for i := range widths {
			widths[i] = bg.Button(i).Measure(render.Constraints{MaxH: rowH}).W
			if widths[i] <= 0 {
				t.Fatalf("button %d unconstrained width = %d, want > 0", i, widths[i])
			}
		}
		ovW = bg.overflowSize().W
		if ovW <= 0 {
			t.Fatalf("overflow width = %d, want > 0", ovW)
		}
		return rowH, widths, ovW
	}

	checkVisibleWidths := func(t *testing.T, bg *ButtonGroup, widths []int, visible []int) {
		t.Helper()
		for _, idx := range visible {
			want := widths[idx]
			if got := bg.Button(idx).Bounds().W; got < want {
				t.Errorf("visible button %d width = %d, want >= unconstrained %d", idx, got, want)
			}
			if got := bg.EntryBounds(idx).W; got < want {
				t.Errorf("visible entry %d slot width = %d, want >= unconstrained %d", idx, got, want)
			}
		}
	}

	checkMenuOrder := func(t *testing.T, bg *ButtonGroup, want []string) {
		t.Helper()
		items := bg.overflowMenuItems()
		if len(items) != len(want) {
			t.Fatalf("overflow menu has %d items, want %d (%q)", len(items), len(want), want)
		}
		for i, label := range want {
			if items[i].Label != label {
				t.Errorf("menu item %d = %q, want %q (rail order)", i, items[i].Label, label)
			}
		}
	}

	t.Run("only-overflow-fits", func(t *testing.T) {
		bg := newReportedGroup()
		rowH, widths, ovW := measureWidths(bg)
		// One joint between the first button and ⋮.
		needFirst := widths[0] + ovW + bg.Gap
		avail := needFirst - 1
		bg.Layout(render.Rect{X: 0, Y: 0, W: avail, H: rowH})

		if !bg.IsOverflowing() {
			t.Fatal("group narrower than first+⋮+joint must overflow")
		}
		if bg.OverflowCount() == 0 {
			t.Fatal("OverflowCount = 0 while overflowing")
		}
		kids := bg.Children()
		if len(kids) != 1 {
			t.Fatalf("Children = %d, want only ⋮ when even first+⋮ does not fit", len(kids))
		}
		if kids[0] != bg.overflowBtn {
			t.Error("the lone child must be the ⋮ button")
		}
		// No foldable button stays visible: every entry folded.
		if got := 3 - bg.OverflowCount(); got != 0 {
			t.Errorf("%d buttons stayed visible, want 0", got)
		}
		checkVisibleWidths(t, bg, widths, nil)
		checkMenuOrder(t, bg, []string{"Start", "Stop", "Restart"})
	})

	t.Run("exactly-one-whole-button-fits", func(t *testing.T) {
		bg := newReportedGroup()
		rowH, widths, ovW := measureWidths(bg)
		// Exactly the head plus ⋮ plus the one joint between them; the
		// second button plus its joint cannot fit.
		avail := widths[0] + ovW + bg.Gap
		if avail >= widths[0]+widths[1]+ovW+bg.Gap+bg.Gap {
			t.Fatalf("avail %d fits two buttons, want only one to fit", avail)
		}
		bg.Layout(render.Rect{X: 0, Y: 0, W: avail, H: rowH})

		if !bg.IsOverflowing() {
			t.Fatal("group fitting only head+⋮ must overflow")
		}
		kids := bg.Children()
		if len(kids) != 2 {
			t.Fatalf("Children = %d, want head + ⋮", len(kids))
		}
		if kids[len(kids)-1] != bg.overflowBtn {
			t.Error("the ⋮ button is not the last child while overflowing")
		}
		if got := len(kids) - 1 + bg.OverflowCount(); got != 3 {
			t.Errorf("visible %d + folded %d = %d, want all 3 entries accounted for",
				len(kids)-1, bg.OverflowCount(), got)
		}
		checkVisibleWidths(t, bg, widths, []int{0})
		checkMenuOrder(t, bg, []string{"Stop", "Restart"})
	})
}
