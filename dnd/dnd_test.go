package dnd

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

type fakeSource struct {
	*core.BaseWidget
	returnedPayload *Payload
	startCalls      int
	startedAt       render.Point
}

func newFakeSource(id string, bounds render.Rect, payload *Payload) *fakeSource {
	bw := core.NewBaseWidget(id)
	bw.SetBounds(bounds)
	return &fakeSource{BaseWidget: bw, returnedPayload: payload}
}

func (f *fakeSource) StartDrag(at render.Point) *Payload {
	f.startCalls++
	f.startedAt = at
	return f.returnedPayload
}

type fakeTarget struct {
	*core.BaseWidget
	mimes      []string
	enters     int
	overs      int
	leaves     int
	drops      int
	lastEvent  *core.DragEvent
	lastDrop   *core.DropEvent
	autoAccept bool
	dropResult bool
}

func newFakeTarget(id string, bounds render.Rect, mimes []string, autoAccept bool) *fakeTarget {
	bw := core.NewBaseWidget(id)
	bw.SetBounds(bounds)
	return &fakeTarget{BaseWidget: bw, mimes: mimes, autoAccept: autoAccept, dropResult: true}
}

func (f *fakeTarget) AcceptedTypes() []string        { return f.mimes }
func (f *fakeTarget) OnDragEnter(ev *core.DragEvent) { f.enters++; f.lastEvent = ev }
func (f *fakeTarget) OnDragOver(ev *core.DragEvent) {
	f.overs++
	if f.autoAccept {
		ev.Accept = true
	}
	f.lastEvent = ev
}
func (f *fakeTarget) OnDragLeave(ev *core.DragEvent) { f.leaves++; f.lastEvent = ev }
func (f *fakeTarget) OnDrop(ev *core.DropEvent) bool { f.drops++; f.lastDrop = ev; return f.dropResult }

// fakeTransformer is a CursorTransformer that maps screen points into a
// node-local space by subtracting its origin and dividing by scale — the same
// shape graphNodeFrame uses. Lets the dnd tests exercise drops landing inside a
// coordinate-remapping subtree.
type fakeTransformer struct {
	*core.BaseWidget
	scale float64
}

func newFakeTransformer(id string, bounds render.Rect, scale float64) *fakeTransformer {
	bw := core.NewBaseWidget(id)
	bw.SetBounds(bounds)
	return &fakeTransformer{BaseWidget: bw, scale: scale}
}

func (f *fakeTransformer) TransformCursor(p render.ScreenPoint) render.Point {
	b := f.Bounds()
	return render.Point{X: int(float64(p.X-b.X) / f.scale), Y: int(float64(p.Y-b.Y) / f.scale)}
}

func makeRootWith(kids ...core.Widget) *core.BaseWidget {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 1000, H: 1000})
	for _, k := range kids {
		root.AddChild(k)
		k.SetParent(root)
	}
	return root
}

func TestDragController_PressBelowThresholdStaysIdle(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	root := makeRootWith(src)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	if c.State() != dragPressing {
		t.Fatalf("expected pressing after mouse down, got %v", c.State())
	}
	c.OnMouseMove(root, render.Point{X: 13, Y: 10}, time.Now())
	if c.State() != dragPressing {
		t.Fatalf("expected still pressing under threshold, got %v", c.State())
	}
	if src.startCalls != 0 {
		t.Fatalf("StartDrag should not be called under threshold")
	}
}

func TestDragController_PastThresholdStartsDrag(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x", Data: 42})
	root := makeRootWith(src)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	if c.State() != dragActive {
		t.Fatalf("expected active drag past threshold, got %v", c.State())
	}
	if src.startCalls != 1 {
		t.Fatalf("expected StartDrag once, got %d", src.startCalls)
	}
	if c.Source() != core.Widget(src) {
		t.Fatalf("expected Source=src, got %v", c.Source())
	}
}

func TestDragController_NilPayloadCancels(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50}, nil)
	root := makeRootWith(src)
	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	if c.State() != dragIdle {
		t.Fatalf("nil payload should cancel back to idle, got %v", c.State())
	}
}

func TestDragController_NonDragSourceIgnored(t *testing.T) {
	plain := core.NewBaseWidget("plain")
	plain.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
	c := NewController()
	c.OnMouseDown(plain, render.Point{X: 10, Y: 10})
	if c.State() != dragIdle {
		t.Fatalf("press on non-DragSource should stay idle, got %v", c.State())
	}
}

// TestDragController_PressOnChildArmsAncestorSource: the deepest widget under
// a press is usually a child of the draggable widget (a Tree row's cell
// Label), so the controller walks up to the nearest DragSource — mirroring
// findAcceptingTarget on the drop side.
func TestDragController_PressOnChildArmsAncestorSource(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 100, H: 50}, &Payload{Type: "x"})
	cell := core.NewBaseWidget("cell")
	cell.SetBounds(render.Rect{X: 5, Y: 5, W: 90, H: 40})
	src.AddChild(cell)
	cell.SetParent(src)
	root := makeRootWith(src)

	c := NewController()
	c.OnMouseDown(cell, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	if !c.Active() || c.Source() != core.Widget(src) {
		t.Fatalf("press on a source's child should arm the ancestor: active=%v source=%v", c.Active(), c.Source())
	}
}

func TestDragController_EnterOverLeaveOnTargetSwap(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	tgtA := newFakeTarget("a", render.Rect{X: 100, Y: 0, W: 50, H: 50}, []string{"x"}, true)
	tgtB := newFakeTarget("b", render.Rect{X: 200, Y: 0, W: 50, H: 50}, []string{"x"}, true)
	root := makeRootWith(src, tgtA, tgtB)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())

	c.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
	if tgtA.enters != 1 {
		t.Fatalf("expected A.OnDragEnter once, got %d", tgtA.enters)
	}
	if tgtA.overs == 0 {
		t.Fatalf("expected A.OnDragOver at least once")
	}

	prevOvers := tgtA.overs
	c.OnMouseMove(root, render.Point{X: 125, Y: 12}, time.Now())
	if tgtA.enters != 1 || tgtA.overs <= prevOvers {
		t.Fatalf("intra-target move should fire over only, enters=%d overs(prev/now)=%d/%d",
			tgtA.enters, prevOvers, tgtA.overs)
	}

	c.OnMouseMove(root, render.Point{X: 220, Y: 10}, time.Now())
	if tgtA.leaves != 1 {
		t.Fatalf("expected A.OnDragLeave once after switching to B, got %d", tgtA.leaves)
	}
	if tgtB.enters != 1 {
		t.Fatalf("expected B.OnDragEnter once, got %d", tgtB.enters)
	}
}

func TestDragController_DropOnAcceptingTargetFiresOnDrop(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x", Data: "hello"})
	tgt := newFakeTarget("t", render.Rect{X: 100, Y: 0, W: 50, H: 50}, []string{"x"}, true)
	root := makeRootWith(src, tgt)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	c.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
	consumed := c.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())
	if !consumed {
		t.Fatalf("expected drag mouse-up to be consumed")
	}
	if tgt.drops != 1 {
		t.Fatalf("expected OnDrop once, got %d", tgt.drops)
	}
	if c.State() != dragIdle {
		t.Fatalf("expected idle after drop, got %v", c.State())
	}
}

// TestDragController_DropPosLocalizedIntoTransformer is the regression for
// drops landing inside a scaled subtree (a graph node hosting an editable
// canvas): DragEvent/DropEvent.Pos must be in the target's own coordinate
// space, with the raw screen cursor preserved in ScreenPos. Without this a
// drop into a zoomed frame computes its insertion point from screen pixels
// against node-local child bounds and lands in the wrong place (or misses).
func TestDragController_DropPosLocalizedIntoTransformer(t *testing.T) {
	src := newFakeSource("src", render.Rect{}, &Payload{Type: "x", Data: "hello"})
	// Target laid out in node-local space; the transformer halves screen coords.
	tgt := newFakeTarget("t", render.Rect{X: 0, Y: 0, W: 200, H: 200}, []string{"x"}, true)
	tf := newFakeTransformer("tf", render.Rect{X: 0, Y: 0, W: 400, H: 400}, 2)
	tf.AddChild(tgt)
	tgt.SetParent(tf)
	root := makeRootWith(tf)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 100, Y: 100})
	c.OnMouseMove(root, render.Point{X: 110, Y: 110}, time.Now()) // start drag + over target
	consumed := c.OnMouseUp(render.Point{X: 110, Y: 110}, time.Now())

	if !consumed || tgt.drops != 1 || tgt.lastDrop == nil {
		t.Fatalf("expected one consumed drop, got consumed=%v drops=%d lastDrop=%v", consumed, tgt.drops, tgt.lastDrop)
	}
	// Screen (110,110) → node-local (55,55) through the ÷2 transformer.
	if got, want := tgt.lastDrop.Pos, (render.Point{X: 55, Y: 55}); got != want {
		t.Fatalf("DropEvent.Pos = %v, want node-local %v", got, want)
	}
	if got, want := tgt.lastDrop.ScreenPos, (render.Point{X: 110, Y: 110}); got != want {
		t.Fatalf("DropEvent.ScreenPos = %v, want screen %v", got, want)
	}
	if tgt.lastEvent == nil || tgt.lastEvent.Pos != (render.Point{X: 55, Y: 55}) {
		t.Fatalf("OnDragOver Pos not localized: %+v", tgt.lastEvent)
	}
}

func TestDragController_DropOnNonAcceptingTargetCancels(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	tgt := newFakeTarget("t", render.Rect{X: 100, Y: 0, W: 50, H: 50}, []string{"x"}, false)
	root := makeRootWith(src, tgt)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	c.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
	c.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())
	if tgt.drops != 0 {
		t.Fatalf("OnDrop should not fire when target didn't accept")
	}
	if tgt.leaves != 1 {
		t.Fatalf("expected synthetic leave on cancel, got %d", tgt.leaves)
	}
}

func TestDragController_PressUpBelowThresholdResetsCleanly(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	consumed := c.OnMouseUp(render.Point{X: 12, Y: 10}, time.Now())
	if consumed {
		t.Fatalf("press-then-up below threshold shouldn't be consumed (it's a click)")
	}
	if c.State() != dragIdle {
		t.Fatalf("expected idle after press+up below threshold, got %v", c.State())
	}
	if src.startCalls != 0 {
		t.Fatalf("StartDrag should not have fired")
	}
}

func TestDragController_FindAcceptingTargetWalksParents(t *testing.T) {
	tgt := newFakeTarget("outer", render.Rect{X: 0, Y: 0, W: 200, H: 200}, []string{"x"}, true)
	inner := core.NewBaseWidget("inner")
	inner.SetBounds(render.Rect{X: 10, Y: 10, W: 50, H: 50})
	tgt.AddChild(inner)
	inner.SetParent(tgt)

	got := findAcceptingTarget(inner, "x")
	if got != core.Widget(tgt) {
		t.Fatalf("expected to walk up to outer DropTarget, got %v", got)
	}
}

func TestDragController_WrongMimeTypeIgnored(t *testing.T) {
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	tgt := newFakeTarget("t", render.Rect{X: 100, Y: 0, W: 50, H: 50}, []string{"y"}, true)
	root := makeRootWith(src, tgt)

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	c.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
	if tgt.enters != 0 {
		t.Fatalf("target accepting only 'y' should ignore 'x' payload, enters=%d", tgt.enters)
	}
}

// fakePopup is a screen-positioned popup paper hosting children. Popups
// live on the popup layer, not in the widget tree.
type fakePopup struct {
	*core.BaseWidget
	dismissed int
}

func (f *fakePopup) OnDismiss() { f.dismissed++ }

func newFakePopup(id string, bounds render.Rect, kids ...core.Widget) *fakePopup {
	p := &fakePopup{BaseWidget: core.NewBaseWidget(id)}
	p.SetBounds(bounds)
	for _, k := range kids {
		p.AddChild(k)
		k.SetParent(p)
	}
	return p
}

// TestDragController_PopupTargetWinsOverMainTree pins popup-first drop
// resolution: a drag over a popover must find the popup's drop targets,
// not the main-tree widgets underneath (which clicks already do via
// capturedOrHitTest). Before the fix, a row-body drag inside an option-list
// popover armed and tracked but died with "no drop target" on release.
func TestDragController_PopupTargetWinsOverMainTree(t *testing.T) {
	installPopupLayer(t)
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	// An accepting main-tree target directly underneath the popup area: it
	// must NOT receive a drop aimed at the popup above it.
	under := newFakeTarget("under", render.Rect{X: 100, Y: 0, W: 200, H: 200}, []string{"x"}, true)
	root := makeRootWith(src, under)

	inner := newFakeTarget("inpop", render.Rect{X: 110, Y: 10, W: 80, H: 80}, []string{"x"}, true)
	pop := newFakePopup("pop", render.Rect{X: 100, Y: 0, W: 200, H: 200}, inner)
	popup.ShowPopup(pop)
	t.Cleanup(func() { popup.DismissPopup(pop) })

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now()) // cross threshold
	c.OnMouseMove(root, render.Point{X: 150, Y: 40}, time.Now())
	if c.CurrentTarget() != core.Widget(inner) {
		t.Fatalf("drop target over a popup = %v, want the popup's target", c.CurrentTarget())
	}
	if inner.enters != 1 {
		t.Fatalf("popup target enters = %d, want 1", inner.enters)
	}
	c.OnMouseUp(render.Point{X: 150, Y: 40}, time.Now())
	if inner.drops != 1 {
		t.Fatalf("popup target drops = %d, want 1", inner.drops)
	}
	if under.drops != 0 || under.enters != 0 {
		t.Fatalf("main-tree target under the popup must see nothing: enters=%d drops=%d",
			under.enters, under.drops)
	}
}

// TestDragController_PopupFallThrough pins the other half: a popup that
// accepts nothing must not swallow the drop — resolution falls through to
// the main tree, preserving the pre-popover behaviour everywhere else.
func TestDragController_PopupFallThrough(t *testing.T) {
	installPopupLayer(t)
	src := newFakeSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
		&Payload{Type: "x"})
	tgt := newFakeTarget("t", render.Rect{X: 100, Y: 0, W: 200, H: 200}, []string{"x"}, true)
	root := makeRootWith(src, tgt)

	plain := core.NewBaseWidget("plain")
	plain.SetBounds(render.Rect{X: 110, Y: 10, W: 80, H: 80})
	pop := newFakePopup("pop", render.Rect{X: 100, Y: 0, W: 200, H: 200}, plain)
	popup.ShowPopup(pop)
	t.Cleanup(func() { popup.DismissPopup(pop) })

	c := NewController()
	c.OnMouseDown(src, render.Point{X: 10, Y: 10})
	c.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
	c.OnMouseMove(root, render.Point{X: 150, Y: 40}, time.Now())
	if c.CurrentTarget() != core.Widget(tgt) {
		t.Fatalf("drop target over a non-accepting popup = %v, want the main-tree target", c.CurrentTarget())
	}
	c.OnMouseUp(render.Point{X: 150, Y: 40}, time.Now())
	if tgt.drops != 1 {
		t.Fatalf("main-tree target drops = %d, want 1", tgt.drops)
	}
}

// TestPastThreshold pins the shared press→drag boundary both drag engines
// use: more than 8 px on either axis (Chebyshev), so a sloppy click never
// becomes a drag and both engines read the gesture identically.
func TestPastThreshold(t *testing.T) {
	from := render.Point{X: 100, Y: 100}
	cases := []struct {
		name string
		to   render.Point
		want bool
	}{
		{"same point", render.Point{X: 100, Y: 100}, false},
		{"within on both axes", render.Point{X: 107, Y: 93}, false},
		{"exactly 8 on x", render.Point{X: 108, Y: 100}, false},
		{"exactly 8 on y", render.Point{X: 100, Y: 108}, false},
		{"9 on x", render.Point{X: 109, Y: 100}, true},
		{"9 on y", render.Point{X: 100, Y: 91}, true},
		{"diagonal past on one axis", render.Point{X: 109, Y: 109}, true},
		{"negative direction", render.Point{X: 91, Y: 100}, true},
	}
	for _, tc := range cases {
		if got := PastThreshold(from, tc.to); got != tc.want {
			t.Errorf("PastThreshold(%v, %v) = %v, want %v", from, tc.to, got, tc.want)
		}
	}
}

// installPopupLayer attaches a fresh popup layer to a fresh active dispatcher
// for the test's lifetime, so popup.ShowPopup and popup.HitTest are live.
func installPopupLayer(t *testing.T) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}
