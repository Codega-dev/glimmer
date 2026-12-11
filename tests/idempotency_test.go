package tests

import (
	"fmt"
	"strings"
	"testing"

	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/menus"
	_ "github.com/ricochet2200/glimmer/uml"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestIdempotency_AllWidgets verifies that repeated Measure and Layout calls
// produce the same result, and that AddChild+RemoveChild restores the tree shape.
func TestIdempotency_AllWidgets(t *testing.T) {
	r := render.Rect{W: 300, H: 200}
	c := render.Constraints{MaxW: 300, MaxH: 200}

	for _, entry := range catalog.All() {
		entry := entry
		t.Run(entry.Name, func(t *testing.T) {
			w := entry.New("idem-" + entry.Name)

			// (a) Measure idempotency.
			s1 := w.Measure(c)
			s2 := w.Measure(c)
			if s1 != s2 {
				t.Errorf("Measure not idempotent: first=%+v second=%+v", s1, s2)
			}

			// (b) Layout idempotency — bounds tree must be identical on second call.
			w.Layout(r)
			snap1 := snapshotBoundsTree(w)
			w.Layout(r)
			snap2 := snapshotBoundsTree(w)
			if snap1 != snap2 {
				t.Errorf("Layout not idempotent:\n  first:  %s\n  second: %s", snap1, snap2)
			}

			// (c) AddChild + RemoveChild restores tree shape for inputs.
			if entry.AcceptsChildren {
				shape0 := treeShape(w)
				leaf := testutil.NewFakeLeaf("idem-leaf", 20, 20)
				w.AddChild(leaf)
				w.RemoveChild(leaf)
				shape1 := treeShape(w)
				if shape0 != shape1 {
					t.Errorf("AddChild+RemoveChild changed tree shape:\n  before: %s\n  after:  %s", shape0, shape1)
				}
			}
		})
	}
}

// snapshotBoundsTree encodes the full subtree bounds into a single string.
func snapshotBoundsTree(w core.Widget) string {
	if w == nil {
		return "nil"
	}
	var sb strings.Builder
	var walk func(w core.Widget, depth int)
	walk = func(w core.Widget, depth int) {
		b := w.Bounds()
		fmt.Fprintf(&sb, "%s%s{%d,%d,%d,%d}\n", strings.Repeat(" ", depth*2), w.ID(), b.X, b.Y, b.W, b.H)
		for _, ch := range w.Children() {
			if ch != nil {
				walk(ch, depth+1)
			}
		}
	}
	walk(w, 0)
	return sb.String()
}

// treeShape encodes the structural shape (IDs only, no bounds) for shape comparison.
func treeShape(w core.Widget) string {
	if w == nil {
		return "nil"
	}
	children := w.Children()
	if len(children) == 0 {
		return w.ID()
	}
	parts := make([]string, len(children))
	for i, ch := range children {
		if ch != nil {
			parts[i] = treeShape(ch)
		}
	}
	return w.ID() + "[" + strings.Join(parts, ",") + "]"
}
