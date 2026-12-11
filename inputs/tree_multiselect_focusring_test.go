package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ringTree builds a small static Multi tree for the focus-ring tests.
func ringTree(t *testing.T) *Tree {
	t.Helper()
	tt := NewTree("ring")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	root := &TreeNode{Label: "root", Expanded: true}
	for _, label := range []string{"a", "b", "c"} {
		root.Children = append(root.Children, &TreeNode{Label: label, Expanded: true})
	}
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	return tt
}

func focusTree(tt *Tree, gained bool) {
	tt.OnFocus(&core.FocusEvent{Gained: gained})
}

// TestFocusRing_ShowsOnlyWhenFocusedAndKeyboardDriven pins the
// focus-visible contract: the ring paints only while the Tree holds
// keyboard focus and the cursor last moved by keyboard.
func TestFocusRing_ShowsOnlyWhenFocusedAndKeyboardDriven(t *testing.T) {
	gridTheme(t)
	t.Run("keyboard while focused", func(t *testing.T) {
		tt := ringTree(t)
		focusTree(tt, true)
		tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
		if !tt.cursorRingVisible() {
			t.Fatal("focused + keyboard move: ring must show")
		}
	})
	t.Run("keyboard without focus", func(t *testing.T) {
		tt := ringTree(t)
		tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
		if tt.cursorRingVisible() {
			t.Fatal("unfocused keyboard move: ring must not show")
		}
	})
	t.Run("mouse clears it", func(t *testing.T) {
		tt := ringTree(t)
		focusTree(tt, true)
		tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
		if !tt.cursorRingVisible() {
			t.Fatal("setup: ring must show before the click")
		}
		tt.OnMouseDown(mouseAt(tt, 0))
		if tt.cursorRingVisible() {
			t.Fatal("mouse click: ring must hide (mouse use shows no ring)")
		}
	})
	t.Run("focus loss hides it", func(t *testing.T) {
		tt := ringTree(t)
		focusTree(tt, true)
		tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
		focusTree(tt, false)
		if tt.cursorRingVisible() {
			t.Fatal("focus loss: ring must hide")
		}
	})
	t.Run("keyboard leaves hot alone", func(t *testing.T) {
		tt := ringTree(t)
		focusTree(tt, true)
		tt.OnKeyDown(keyEv(core.KeyEnd, 0))
		if tt.hot != nil {
			t.Fatalf("keyboard nav set hot to %q; hot stays hover-only", tt.hot.Label)
		}
	})
}

// TestFocusRing_PaintsPrimaryOutline renders the ring and verifies it
// paints the theme Primary on the cursor row — and nothing when the same
// tree is unfocused or mouse-driven.
func TestFocusRing_PaintsPrimaryOutline(t *testing.T) {
	applyDefaultTheme(t)
	primary := theme.Active().Tokens.Primary
	setup := func() *Tree {
		tt := ringTree(t)
		focusTree(tt, true)
		tt.OnKeyDown(keyEv(core.KeyHome, 0)) // cursor=a, sel={a}
		tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl))
		return tt // cursor=b (unselected, so no accent bar), sel={a}
	}
	draw := func(tt *Tree) *canvas.CPUSurface {
		s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
		tt.Draw(s)
		return s
	}
	tt := setup()
	if got := cursorLabel(tt); got != "b" {
		t.Fatalf("setup: cursor = %q, want b", got)
	}
	if !tt.cursorRingVisible() {
		t.Fatal("setup: ring must be visible")
	}
	s := draw(tt)
	img := s.Image()
	// Ring geometry mirrors drawBodyChrome: inset by Space(0.5) with a
	// Space(0.5) stroke, so the straight left edge centers one stroke
	// half-width inside the rect edge.
	gap := theme.Active().Tokens.Space(0.5)
	row := tt.indexOf(tt.keyCursor)
	rowY := tt.bodyTop() + tt.rowYOf(row)
	rowH := tt.rowHOf(row)
	seen := false
	for x := tt.Bounds().X + gap; x <= tt.Bounds().X+gap+1; x++ {
		for y := rowY + rowH/3; y < rowY+2*rowH/3; y++ {
			if img.RGBAAt(x, y) == primary {
				seen = true
				break
			}
		}
	}
	if !seen {
		t.Fatal("focused keyboard cursor: no Primary pixel on the ring's left edge")
	}
	// Same tree unfocused: the ring (and its Primary pixels) must go.
	focusTree(tt, false)
	img2 := draw(tt).Image()
	for x := tt.Bounds().X + gap; x <= tt.Bounds().X+gap+1; x++ {
		for y := rowY + rowH/3; y < rowY+2*rowH/3; y++ {
			if img2.RGBAAt(x, y) == primary {
				t.Fatalf("unfocused tree paints Primary at (%d,%d): the ring must hide", x, y)
			}
		}
	}
	// Mouse-driven cursor: no ring either. Click row b (selects it, with
	// its solid accent bar), then Primary+click it (deselects, clearing
	// the bar) so any Primary pixel left in the band could only be a ring.
	tt2 := setup()
	tt2.OnMouseDown(mouseAt(tt2, 1))
	off := mouseAt(tt2, 1)
	off.Modifiers = core.ModCtrl
	tt2.OnMouseDown(off)
	if tt2.SelectionCount() != 0 {
		t.Fatalf("setup: SelectionCount = %d, want 0 (accent bar cleared)", tt2.SelectionCount())
	}
	img3 := draw(tt2).Image()
	for x := tt2.Bounds().X + gap; x <= tt2.Bounds().X+gap+1; x++ {
		for y := rowY + rowH/3; y < rowY+2*rowH/3; y++ {
			if img3.RGBAAt(x, y) == primary {
				t.Fatalf("mouse-driven cursor paints Primary at (%d,%d): mouse use shows no ring", x, y)
			}
		}
	}
}
