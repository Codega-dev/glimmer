package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// paneArea is the splitter rect the pane-slot tests lay out into.
var paneArea = render.Rect{X: 10, Y: 20, W: 800, H: 600}

func newPaneSplitter(t *testing.T, o SplitterOrientation) *Splitter {
	t.Helper()
	sp := NewSplitter("sp", o)
	sp.HandleMult = float64(6) / 4
	sp.Layout(paneArea)
	return sp
}

// TestSplitter_UnderFilledKeepsEmptyPaneOpen is the regression for "the second
// slot has nowhere to aim." With one pane filled, the auto ratio used to be
// derived as preferred(First)/(preferred(First)+0) == 1.0, so the lone pane
// swallowed the whole splitter and the empty pane was zero-sized — invisible on
// screen and impossible to hit-test or drop into.
func TestSplitter_UnderFilledKeepsEmptyPaneOpen(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first bool // which pane holds the widget
	}{
		{"only-first", true},
		{"only-second", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sp := newPaneSplitter(t, SplitterVertical)
			leaf := testutil.NewFakeLeaf("leaf", 120, 40)
			if tc.first {
				sp.SetChildren(leaf, nil)
			} else {
				sp.SetChildren(nil, leaf)
			}
			sp.Layout(paneArea)

			first, second := sp.PaneRects()
			if first.W <= 0 || second.W <= 0 {
				t.Fatalf("pane widths = %d / %d, want both > 0 — an empty pane must stay open to aim at", first.W, second.W)
			}
			avail := paneArea.W - sp.handleExtent()
			if first.W != avail/2 && first.W != avail-avail/2 {
				t.Errorf("first pane W = %d, want an even share of %d", first.W, avail)
			}
			if got := sp.CurrentRatio(); got < 0.4 || got > 0.6 {
				t.Errorf("CurrentRatio = %.2f, want ~0.5 while a pane is empty", got)
			}
		})
	}
}

// TestSplitter_FilledPanesStillContentSized guards the other half of that
// change: once BOTH panes hold a widget, auto sizing is still content-driven,
// not forced to 50/50.
func TestSplitter_FilledPanesStillContentSized(t *testing.T) {
	sp := newPaneSplitter(t, SplitterVertical)
	sp.SetChildren(testutil.NewFakeLeaf("a", 300, 40), testutil.NewFakeLeaf("b", 100, 40))
	sp.Layout(paneArea)
	if got := sp.CurrentRatio(); got < 0.7 || got > 0.8 {
		t.Errorf("CurrentRatio = %.2f, want ~0.75 (300 vs 100 preferred) — auto must stay content-driven", got)
	}
}

// TestSplitter_PaneRectsTilePartitionBounds pins the geometry contract the
// designer's drop hit-test leans on: the two pane rects plus the handle exactly
// cover the splitter's bounds, in both orientations, at every fill level.
func TestSplitter_PaneRectsTilePartitionBounds(t *testing.T) {
	for _, o := range []struct {
		name string
		o    SplitterOrientation
	}{{"vertical", SplitterVertical}, {"horizontal", SplitterHorizontal}} {
		for _, fill := range []struct {
			name          string
			first, second bool
		}{
			{"empty", false, false},
			{"first-only", true, false},
			{"both", true, true},
		} {
			t.Run(o.name+"/"+fill.name, func(t *testing.T) {
				sp := newPaneSplitter(t, o.o)
				var a, b *testutil.FakeLeaf
				if fill.first {
					a = testutil.NewFakeLeaf("a", 120, 40)
				}
				if fill.second {
					b = testutil.NewFakeLeaf("b", 120, 40)
				}
				// SetChildren takes core.Widget; a typed nil would not be nil.
				switch {
				case a != nil && b != nil:
					sp.SetChildren(a, b)
				case a != nil:
					sp.SetChildren(a, nil)
				case b != nil:
					sp.SetChildren(nil, b)
				}
				sp.Layout(paneArea)

				first, second := sp.PaneRects()
				if o.o == SplitterVertical {
					if first.X != paneArea.X || second.Right() != paneArea.Right() {
						t.Errorf("panes = %v / %v, want them flush with bounds %v", first, second, paneArea)
					}
					if got := first.W + sp.handleExtent() + second.W; got != paneArea.W {
						t.Errorf("first.W + handle + second.W = %d, want %d (the panes must tile the bounds)", got, paneArea.W)
					}
					if second.X != first.Right()+sp.handleExtent() {
						t.Errorf("second pane starts at %d, want %d (handle gap belongs to neither)", second.X, first.Right()+sp.handleExtent())
					}
				} else {
					if first.Y != paneArea.Y || second.Bottom() != paneArea.Bottom() {
						t.Errorf("panes = %v / %v, want them flush with bounds %v", first, second, paneArea)
					}
					if got := first.H + sp.handleExtent() + second.H; got != paneArea.H {
						t.Errorf("first.H + handle + second.H = %d, want %d (the panes must tile the bounds)", got, paneArea.H)
					}
				}
			})
		}
	}
}

// TestSplitter_PaneIndexAt covers the slot hit-test in both orientations,
// including the empty splitter (where the children have no bounds of their own
// to fall back on) and the handle gap.
func TestSplitter_PaneIndexAt(t *testing.T) {
	t.Run("vertical", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		first, second := sp.PaneRects()
		cases := []struct {
			name string
			pos  render.Point
			want int
		}{
			{"left edge", render.Point{X: first.X + 1, Y: 100}, 0},
			{"left middle", render.Point{X: first.X + first.W/2, Y: 100}, 0},
			{"just before handle", render.Point{X: first.Right() - 1, Y: 100}, 0},
			{"on the handle", render.Point{X: first.Right() + 2, Y: 100}, 1},
			{"right middle", render.Point{X: second.X + second.W/2, Y: 100}, 1},
			{"right edge", render.Point{X: second.Right() - 1, Y: 100}, 1},
		}
		for _, tc := range cases {
			if got := sp.PaneIndexAt(tc.pos); got != tc.want {
				t.Errorf("%s: PaneIndexAt(%v) = %d, want %d", tc.name, tc.pos, got, tc.want)
			}
		}
	})
	t.Run("horizontal", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterHorizontal)
		first, second := sp.PaneRects()
		if got := sp.PaneIndexAt(render.Point{X: 100, Y: first.Y + first.H/2}); got != 0 {
			t.Errorf("top half = pane %d, want 0", got)
		}
		if got := sp.PaneIndexAt(render.Point{X: 100, Y: second.Y + second.H/2}); got != 1 {
			t.Errorf("bottom half = pane %d, want 1", got)
		}
	})
}

// TestSplitter_InsertChild covers the indexed pane insert: slot 0 while First
// is occupied shifts the sitting pane across ("insert before"), which is what
// lets a designer drop land in the pane the cursor picked rather than always in
// the next empty one.
func TestSplitter_InsertChild(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 50, 50)
	b := testutil.NewFakeLeaf("b", 50, 50)

	t.Run("into empty at 0", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(a, 0)
		if sp.First != a || sp.Second != nil {
			t.Errorf("panes = %v / %v, want a / nil", sp.First, sp.Second)
		}
	})
	t.Run("into empty at 1 fills First", func(t *testing.T) {
		// The slot model has no hole: a widget in Second with First empty is
		// not expressible in document order, so slot 1 on an empty splitter
		// falls to First rather than silently dropping the child.
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(a, 1)
		if sp.First != a || sp.Second != nil {
			t.Errorf("panes = %v / %v, want a / nil", sp.First, sp.Second)
		}
	})
	t.Run("at 1 appends", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(a, 0)
		sp.InsertChild(b, 1)
		if sp.First != a || sp.Second != b {
			t.Errorf("panes = %v / %v, want a / b", sp.First, sp.Second)
		}
	})
	t.Run("at 0 shifts the sitting pane across", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(a, 0)
		sp.InsertChild(b, 0)
		if sp.First != b || sp.Second != a {
			t.Errorf("panes = %v / %v, want b / a (insert-before pushes a across)", sp.First, sp.Second)
		}
	})
	t.Run("parents the child", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(a, 0)
		if a.Parent() != core.Widget(sp) {
			t.Errorf("child parent = %v, want the splitter", a.Parent())
		}
	})
	t.Run("nil is a no-op", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.InsertChild(nil, 0)
		if sp.First != nil {
			t.Errorf("First = %v, want nil", sp.First)
		}
	})
}

// TestSplitter_IntrinsicMinFloorsTheSplitAxis is the regression for panes
// crushed to slivers. A Splitter carried no Hints.Min, so a parent short of
// room shrank it without limit — beside two greedy siblings its panes collapsed
// to a few pixels, which on a design surface means there is nothing left to aim
// a drop at. The floor has to exist by construction, because a stretch child is
// sized from the space the parent hands out and never gets measured at all.
func TestSplitter_IntrinsicMinFloorsTheSplitAxis(t *testing.T) {
	want := 2*theme.Active().Tokens.Space(12) + 6 // two panes + handle

	t.Run("vertical floors width", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterVertical)
		if got := sp.Base().Hints.Min.W; got != want {
			t.Errorf("Hints.Min.W = %d straight from the constructor, want %d — a layout never measures a stretch child, so a Measure-time floor would be invisible", got, want)
		}
		if got := sp.Base().Hints.Min.H; got != 0 {
			t.Errorf("Hints.Min.H = %d, want 0 — only the split axis is floored", got)
		}
	})

	t.Run("horizontal floors height", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterHorizontal)
		if got := sp.Base().Hints.Min.H; got != want {
			t.Errorf("Hints.Min.H = %d, want %d", got, want)
		}
		if got := sp.Base().Hints.Min.W; got != 0 {
			t.Errorf("Hints.Min.W = %d, want 0", got)
		}
	})

	t.Run("an orientation change moves the floor", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterVertical)
		sp.Orientation = SplitterHorizontal
		sp.Layout(paneArea)
		if got := sp.Base().Hints.Min.H; got != want {
			t.Errorf("after switching to horizontal, Hints.Min.H = %d, want %d", got, want)
		}
	})

	t.Run("MinPaneMult drives it", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterVertical)
		sp.MinPaneMult = 20
		sp.Layout(paneArea)
		if got, exp := sp.Base().Hints.Min.W, 2*theme.Active().Tokens.Space(20)+6; got != exp {
			t.Errorf("Hints.Min.W = %d, want %d", got, exp)
		}
	})

	t.Run("an explicit fixed size wins", func(t *testing.T) {
		// A hard override is the caller saying they mean it; raising Min would
		// also break the Min == Max pairing that marks the axis fixed.
		sp := NewSplitter("sp", SplitterVertical)
		sp.SetFixedSize(60, 0)
		sp.Layout(paneArea)
		if sp.Base().Hints.Min.W != 60 || sp.Base().Hints.Max.W != 60 {
			t.Errorf("fixed size became Min=%d Max=%d, want 60/60 — the floor must not override it",
				sp.Base().Hints.Min.W, sp.Base().Hints.Max.W)
		}
	})
}

// TestSplitter_AutoSplitNeverCrushesAPane is the other half of "a pane you can
// aim at". The empty-pane case above holds a NIL pane open; this holds open a
// pane whose content is simply narrower than its neighbour's. An auto split is
// derived from the panes' preferred sizes, so a Label beside a Tree used to be
// handed a few pixels — unreadable, unclickable, and too thin to drop into,
// which is the size MinPaneMult exists to rule out.
func TestSplitter_AutoSplitNeverCrushesAPane(t *testing.T) {
	min := theme.Active().Tokens.Space(12) // the constructor's MinPaneMult

	t.Run("a wide neighbour cannot squeeze the small pane away", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.SetChildren(testutil.NewFakeLeaf("tree", 2000, 40), testutil.NewFakeLeaf("label", 20, 40))
		sp.Layout(paneArea)
		first, second := sp.PaneRects()
		if second.W != min {
			t.Errorf("second pane W = %d, want %d — a 20px-preferred pane beside a 2000px one must still be usable", second.W, min)
		}
		if want := paneArea.W - sp.handleExtent() - min; first.W != want {
			t.Errorf("first pane W = %d, want %d — the wide pane keeps everything the floor doesn't need", first.W, want)
		}
	})

	t.Run("and cannot squeeze the leading pane away either", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.SetChildren(testutil.NewFakeLeaf("label", 20, 40), testutil.NewFakeLeaf("tree", 2000, 40))
		sp.Layout(paneArea)
		first, _ := sp.PaneRects()
		if first.W != min {
			t.Errorf("first pane W = %d, want %d", first.W, min)
		}
	})

	t.Run("an explicit Ratio is floored too", func(t *testing.T) {
		sp := newPaneSplitter(t, SplitterVertical)
		sp.SetChildren(testutil.NewFakeLeaf("a", 100, 40), testutil.NewFakeLeaf("b", 100, 40))
		sp.Ratio = 0.99
		sp.Layout(paneArea)
		if _, second := sp.PaneRects(); second.W != min {
			t.Errorf("second pane W = %d at Ratio 0.99, want the %d floor — the handle stops there", second.W, min)
		}
	})

	t.Run("a fixed pane keeps its exact extent", func(t *testing.T) {
		// A hard override is the caller saying they mean it, so the floor stands
		// aside — the same carve-out floorIntrinsicMin makes.
		sp := newPaneSplitter(t, SplitterVertical)
		a := testutil.NewFakeLeaf("a", 100, 40)
		a.SetFixedSize(12, 0)
		sp.SetChildren(a, testutil.NewFakeLeaf("b", 100, 40))
		sp.Layout(paneArea)
		if first, _ := sp.PaneRects(); first.W != 12 {
			t.Errorf("fixed pane W = %d, want exactly 12", first.W)
		}
	})

	t.Run("no room for two floors leaves the split alone", func(t *testing.T) {
		// Below two floors' worth there is nothing to honour; pinning both panes
		// to a size that no longer fits would break the tiling contract instead.
		sp := newPaneSplitter(t, SplitterVertical)
		sp.SetChildren(testutil.NewFakeLeaf("a", 300, 40), testutil.NewFakeLeaf("b", 20, 40))
		narrow := render.Rect{X: 0, Y: 0, W: 2*min - 20, H: 200}
		sp.Layout(narrow)
		first, second := sp.PaneRects()
		if first.W+sp.handleExtent()+second.W != narrow.W {
			t.Errorf("panes %d + handle %d + %d != %d — the panes must still tile the bounds",
				first.W, sp.handleExtent(), second.W, narrow.W)
		}
		if first.W < 0 || second.W < 0 {
			t.Errorf("negative pane: %d / %d", first.W, second.W)
		}
	})
}

// TestSplitter_InsertChildCountsPanesNotFields is the regression for a drop
// aimed at the trailing pane previewing in the leading one.
//
// A lone child does not always sit in First. The designer's drop preview is
// inserted at slot 0 while the cursor is over the leading pane — which shifts
// the sitting widget across to Second — and removed again when the cursor moves
// on, leaving (nil, sitting). Reading the index as a field name then made
// "insert at 1" fill the empty First, so crossing into the trailing pane put
// the preview back in the leading one and shoved the sitting widget the wrong
// way. Counting occupied panes instead makes the index mean the same thing
// whichever field the lone child happens to be in.
func TestSplitter_InsertChildCountsPanesNotFields(t *testing.T) {
	sitting := testutil.NewFakeLeaf("sitting", 100, 40)
	newcomer := testutil.NewFakeLeaf("new", 100, 40)

	t.Run("a lone Second takes the leading pane when something lands after it", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterVertical)
		sp.SetChildren(nil, sitting)
		sp.InsertChild(newcomer, 1)
		if sp.First != core.Widget(sitting) || sp.Second != core.Widget(newcomer) {
			t.Errorf("panes = (%v, %v), want (sitting, new) — slot 1 is the pane AFTER the sitting one",
				paneID(sp.First), paneID(sp.Second))
		}
	})

	t.Run("and stays trailing when something lands before it", func(t *testing.T) {
		sp := NewSplitter("sp", SplitterVertical)
		sp.SetChildren(nil, sitting)
		sp.InsertChild(newcomer, 0)
		if sp.First != core.Widget(newcomer) || sp.Second != core.Widget(sitting) {
			t.Errorf("panes = (%v, %v), want (new, sitting)", paneID(sp.First), paneID(sp.Second))
		}
	})

	t.Run("a full splitter refuses a third child", func(t *testing.T) {
		// Same answer AddChild gives: there is no third pane, and silently
		// evicting a sitting one would lose the caller's widget.
		sp := NewSplitter("sp", SplitterVertical)
		a, b := testutil.NewFakeLeaf("a", 10, 10), testutil.NewFakeLeaf("b", 10, 10)
		sp.SetChildren(a, b)
		sp.InsertChild(newcomer, 0)
		if sp.First != core.Widget(a) || sp.Second != core.Widget(b) {
			t.Errorf("panes = (%v, %v), want (a, b) untouched", paneID(sp.First), paneID(sp.Second))
		}
	})

	t.Run("the round trip a hovering cursor drives", func(t *testing.T) {
		// Insert at 0, remove, insert at 1 — the exact sequence a drag makes as
		// the cursor crosses from one pane to the other. The sitting widget must
		// end up back in the pane the document puts it in.
		sp := NewSplitter("sp", SplitterVertical)
		sp.SetChildren(sitting, nil)
		ghost := testutil.NewFakeLeaf("ghost", 20, 20)
		sp.InsertChild(ghost, 0)
		sp.RemoveChild(ghost)
		sp.InsertChild(ghost, 1)
		if sp.First != core.Widget(sitting) || sp.Second != core.Widget(ghost) {
			t.Errorf("panes = (%v, %v), want (sitting, ghost) — the preview must follow the cursor across",
				paneID(sp.First), paneID(sp.Second))
		}
	})
}

// paneID names a pane's occupant for a failure message.
func paneID(w core.Widget) string {
	if w == nil {
		return "<empty>"
	}
	return w.ID()
}
