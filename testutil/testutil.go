package testutil

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// FakeLeaf is a minimal core.Widget with a fixed natural size, used for
// tests that need a tree of measure-and-layout-able children without
// pulling in concrete widgets and their dependencies.
//
// **invariant:** Layout(r) sets Bounds() to r exactly. No children, no
// internal state beyond bounds.
type FakeLeaf struct {
	*core.BaseWidget
	natural render.Size
}

// NewFakeLeaf returns a FakeLeaf whose Measure reports (w, h) clamped by the
// supplied SizeHints (set via the embedded BaseWidget's Set* methods).
func NewFakeLeaf(id string, w, h int) *FakeLeaf {
	return &FakeLeaf{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

// Measure returns the leaf's natural size clamped by its hints and the
// supplied constraints.
func (f *FakeLeaf) Measure(c render.Constraints) render.Size {
	return f.ClampToHints(f.natural, c)
}

// Layout records the supplied rect as this leaf's bounds.
func (f *FakeLeaf) Layout(r render.Rect) { f.BaseWidget.SetBounds(r) }

// FakeContainer is a minimal container holding a list of children. It uses
// BaseWidget's default Layout, which stacks children top-to-left at the
// container's origin without spacing.
//
// **invariant:** Children() returns the supplied children in registration order.
type FakeContainer struct {
	*core.BaseWidget
}

// NewFakeContainer returns a FakeContainer with the supplied children
// already attached. Equivalent to creating a BaseWidget and calling AddChild
// for each child.
func NewFakeContainer(id string, children ...core.Widget) *FakeContainer {
	c := &FakeContainer{BaseWidget: core.NewBaseWidget(id)}
	for _, ch := range children {
		c.AddChild(ch)
	}
	return c
}

// AssertBoundsContainment walks the widget tree rooted at root and reports
// any child whose Bounds is not fully contained within its parent's Bounds.
// Empty child Bounds (W<=0 or H<=0) are skipped — they represent unlaid-out
// widgets, not violations.
//
// Use this on trees built from layouts that don't translate their children
// (VerticalLayout, HorizontalLayout, GridLayout). It is NOT universally true:
// ScrollArea legitimately positions its content at Y - offsetY, so the
// content's bounds extend above the scroll area when scrolled. And a layout
// whose area is shorter than its non-stretch children's natural sizes plus
// its stretch children's Hints.Min lets the children run past the area's
// main-axis end: only stretch children give up space, and the overflow is the
// host's to clip or scroll. Don't apply this assertion to trees containing
// scrolled content or to trees laid out shorter than their content.
func AssertBoundsContainment(t *testing.T, root core.Widget) {
	t.Helper()
	if root == nil {
		return
	}
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		wb := w.Bounds()
		for _, child := range w.Children() {
			if child == nil {
				continue
			}
			cb := child.Bounds()
			if !cb.IsEmpty() {
				if cb.X < wb.X || cb.Y < wb.Y || cb.Right() > wb.Right() || cb.Bottom() > wb.Bottom() {
					t.Errorf("bounds containment violated: child %q %v not within parent %q %v",
						child.ID(), cb, w.ID(), wb)
				}
			}
			walk(child)
		}
	}
	walk(root)
}

// AssertHitTestProperty verifies the invariant any hit-test implementation
// must satisfy: when the result is non-nil, every widget on the chain from
// the result up to the root has bounds containing the point. A nil result
// is permitted and not flagged. The hitTest function is supplied by the
// caller so this helper can validate any implementation without importing
// the system package.
func AssertHitTestProperty(t *testing.T, root core.Widget, points []render.Point, hitTest func(core.Widget, render.Point) core.Widget) {
	t.Helper()
	if root == nil || hitTest == nil {
		return
	}
	for _, p := range points {
		result := hitTest(root, p)
		if result == nil {
			continue
		}
		if !result.Bounds().ContainsPoint(p) {
			t.Errorf("hitTest(%+v) returned %q whose bounds %+v do not contain the point",
				p, result.ID(), result.Bounds())
			continue
		}
		for w := result.Parent(); w != nil; w = w.Parent() {
			if !w.Bounds().ContainsPoint(p) {
				t.Errorf("hitTest(%+v) returned %q, but ancestor %q bounds %+v do not contain the point",
					p, result.ID(), w.ID(), w.Bounds())
				break
			}
		}
	}
}

// AssertChildHostContract exercises the [core.ChildHost] invariant on host: a
// child handed to AddChild or InsertChild is reachable afterwards, and gone
// after RemoveChild. newChild builds a child this particular host accepts —
// a ButtonGroup only takes Buttons, a MenuBar only Menus.
//
// The failure this catches is silent. Every widget embedding core.BaseWidget
// answers all three methods through promotion, so a container that overrides
// only AddChild still compiles, still accepts an InsertChild, and writes it
// into a list it never lays out or draws. Nothing errors; the child simply
// isn't there. That is how a drag preview ended up stranded in a Dialog body
// (RemoveChild searched the wrong list) and how an indexed drop into one
// vanished (InsertChild wrote to the wrong list).
//
// host may already hold internal chrome — an Accordion's header, a TabView's
// rail and page stack. Only the children this helper adds are judged, and the
// chrome present at entry must still be present at exit.
func AssertChildHostContract(t *testing.T, host core.ChildHost, newChild func(id string) core.Widget) {
	t.Helper()
	chrome := hostFlatten(host)

	added := newChild("contract_added")
	host.AddChild(added)
	if !hostHolds(host, added) {
		t.Fatalf("AddChild: the child is not reachable from the host afterwards — it went into a list the host never renders")
	}

	host.RemoveChild(added)
	if hostHolds(host, added) {
		t.Fatalf("RemoveChild: the child is still reachable — RemoveChild does not undo AddChild, so the child is stranded for good")
	}

	sitting := newChild("contract_sitting")
	host.AddChild(sitting)
	inserted := newChild("contract_inserted")
	host.InsertChild(inserted, 0)
	if !hostHolds(host, inserted) {
		t.Fatalf("InsertChild: the child is not reachable from the host afterwards — the promoted BaseWidget.InsertChild swallowed it. " +
			"Route InsertChild to the same slots as AddChild (appending is fine; say so with HonorsChildIndex() == false)")
	}
	if host.HonorsChildIndex() {
		order := hostFlatten(host)
		if at, before := indexIn(order, inserted), indexIn(order, sitting); at > before {
			t.Errorf("InsertChild(child, 0) put the child after the sitting one (slots %d and %d), "+
				"but HonorsChildIndex() reports true", at, before)
		}
	}

	host.RemoveChild(inserted)
	host.RemoveChild(sitting)
	for _, w := range []core.Widget{inserted, sitting} {
		if hostHolds(host, w) {
			t.Errorf("%s survived RemoveChild — the host leaks children it was asked to drop", w.ID())
		}
	}
	// The host's own internals must come back: a container that rebuilt its
	// chrome around the test children has changed shape behind the caller's back.
	after := hostFlatten(host)
	for _, w := range chrome {
		if indexIn(after, w) < 0 {
			t.Errorf("the host's own %s disappeared while children came and went", w.ID())
		}
	}
}

// hostChildList returns the host's own child list: AllChildren when the widget
// hides inactive children from Children() (a StackedWidget shows one page at a
// time), otherwise Children.
func hostChildList(w core.Widget) []core.Widget {
	if all, ok := w.(interface{ AllChildren() []core.Widget }); ok {
		return all.AllChildren()
	}
	return w.Children()
}

// hostFlatten walks the host's children depth-first in order. A container can
// keep the children it was handed one level down inside chrome of its own (a
// Dialog's body host, a DockArea's panels), so "is my child there?" is a
// subtree question, not a direct-child one.
func hostFlatten(w core.Widget) []core.Widget {
	var out []core.Widget
	var walk func(core.Widget, int)
	walk = func(n core.Widget, depth int) {
		if depth > 8 {
			return
		}
		for _, k := range hostChildList(n) {
			out = append(out, k)
			walk(k, depth+1)
		}
	}
	walk(w, 0)
	return out
}

func hostHolds(host core.Widget, child core.Widget) bool {
	return indexIn(hostFlatten(host), child) >= 0
}

func indexIn(list []core.Widget, want core.Widget) int {
	for i, w := range list {
		if w == want {
			return i
		}
	}
	return -1
}
