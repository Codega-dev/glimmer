package tests

import (
	"os"
	"testing"

	// Every package with per-widget <name>_catalog.go files, so catalog.All()
	// is the whole catalogue. The list is spelled out rather than left to whatever another
	// test in this package happens to pull in: a widget family that drops off it
	// stops being smoke-tested silently, and the only symptom is a number of
	// subtests nobody counts.
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/menus"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestMain(m *testing.M) {
	theme.SetTheme(themes.Light())
	os.Exit(m.Run())
}

// TestSmoke_LifecycleAllWidgets exercises every registered widget through the
// Measure → Layout → AddChild/RemoveChild → SetField lifecycle. Asserts no
// panic and no negative dimensions — the broadest possible coverage with the
// least per-widget knowledge.
func TestSmoke_LifecycleAllWidgets(t *testing.T) {
	widgets := catalog.All()
	if len(widgets) == 0 {
		t.Fatal("catalog.All() returned nothing — widget package imports failed")
	}

	constraints := []render.Constraints{
		{MaxW: 0, MaxH: 0},
		{MaxW: 1, MaxH: 1},
		{MaxW: 100, MaxH: 100},
		{MaxW: 10000, MaxH: 10000},
	}
	rects := []render.Rect{
		{W: 0, H: 0},
		{X: 10, Y: 10, W: 50, H: 50},
		{W: 400, H: 300},
	}

	for _, entry := range widgets {
		entry := entry
		t.Run(entry.Name, func(t *testing.T) {
			w := entry.New("smoke-" + entry.Name)
			if w == nil {
				t.Fatalf("New returned nil")
			}

			// Phase 1: Measure — no panic, no negative size.
			for _, c := range constraints {
				s := w.Measure(c)
				if s.W < 0 || s.H < 0 {
					t.Errorf("Measure(%+v) returned negative size %+v", c, s)
				}
			}

			// Phase 2: Layout — no panic, no negative widget or child bounds.
			for _, r := range rects {
				w.Layout(r)
				b := w.Bounds()
				if b.W < 0 || b.H < 0 {
					t.Errorf("Layout(%+v) gave widget negative bounds %+v", r, b)
				}
				checkNonNegativeChildBounds(t, w)
			}

			// Phase 3: AddChild + RemoveChild for containers — tree shape restored.
			if entry.AcceptsChildren {
				before := len(w.Children())
				leaf := testutil.NewFakeLeaf("smoke-child", 30, 30)
				w.AddChild(leaf)
				w.Layout(render.Rect{W: 200, H: 200})
				w.RemoveChild(leaf)
				if after := len(w.Children()); after != before {
					t.Errorf("AddChild+RemoveChild: children count changed from %d to %d", before, after)
				}
			}

			// Phase 4: Exercise each FieldSpec — no panic.
			for _, f := range entry.AllFields() {
				applyFieldSpecSample(t, w, f)
			}
			w.Layout(render.Rect{W: 300, H: 200})
		})
	}
}

// applyFieldSpecSample calls f.Set on w with the field's Default value, which is
// always the correct concrete type for the Set closure. For bool fields, also
// tests the flipped value. Skips FieldFunc to avoid nil-closure panics.
func applyFieldSpecSample(t *testing.T, w core.Widget, f catalog.FieldSpec) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic in Set field %q: %v", f.Name, r)
		}
	}()

	if f.Type == catalog.FieldFunc {
		return
	}
	if f.Default == nil {
		return
	}
	f.Set(w, f.Default)
	// For bool scalars, also test the flipped value.
	if b, ok := f.Default.(bool); ok {
		f.Set(w, !b)
	}
}

// checkNonNegativeChildBounds verifies every direct child of w has non-negative
// Bounds dimensions. Does not assert containment — scroll containers
// legitimately position content outside their viewport.
func checkNonNegativeChildBounds(t *testing.T, w core.Widget) {
	t.Helper()
	for _, child := range w.Children() {
		if child == nil {
			continue
		}
		b := child.Bounds()
		if b.W < 0 || b.H < 0 {
			t.Errorf("child %q has negative bounds %+v after Layout", child.ID(), b)
		}
	}
}
