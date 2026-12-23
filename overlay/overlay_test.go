package overlay_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// pushNamed is a paint-only overlay: it takes no input and records its id so
// the stack order can be read back. It is a core.Widget — a FakeLeaf plus
// DrawOverlay — because that is what hosts push: Dialog, the tooltip and the
// menu all are. The pointer is the entry's identity, so a comparison can tell
// "the same overlay" from "an equal copy of it".
type pushNamed struct {
	*testutil.FakeLeaf
	id string
}

func (p *pushNamed) DrawOverlay(s canvas.Surface) {}

// named returns a paint-only overlay carrying id, the identity Widgets()
// reports.
func named(id string, w, h int) *pushNamed {
	return &pushNamed{FakeLeaf: testutil.NewFakeLeaf(id, w, h), id: id}
}

// hitAt is a HitTestable overlay answering for one point, and a core.Widget in
// its own right (an embedded leaf plus DrawOverlay), because that is what a
// host pushes. leaf is the widget HitTestOverlay answers with — the overlay
// itself — which is what the layer reports back from HitTest and
// HitTestableWidgets.
type hitAt struct {
	*testutil.FakeLeaf
	id    string
	at    render.Point
	asked *bool
}

// leaf is the widget this overlay answers with: its own embedded leaf.
func (h *hitAt) leaf() core.Widget { return h.FakeLeaf }

func (h hitAt) HitTestOverlay(p render.ScreenPoint) core.Widget {
	if h.asked != nil {
		*h.asked = true
	}
	got := render.Point{X: p.X, Y: p.Y}
	if got != h.at {
		return nil
	}
	return h.leaf()
}

func (h hitAt) DrawOverlay(s canvas.Surface) {}

// transient is a DismissibleOverlay that closes itself the documented way:
// DismissOverlay pops the entry (the interface's stated invariant), so one
// close path serves both user dismissal and auto-dismiss-on-push.
type transient struct {
	*testutil.FakeLeaf
	id         string
	dismissals int
	popped     bool
}

var _ core.Widget = (*transient)(nil)

func (t *transient) DrawOverlay(s canvas.Surface) {}

func (t *transient) DismissOverlay() {
	t.dismissals++
	if !t.popped {
		overlay.PopOverlay(t)
		t.popped = true
	}
}

// hitTestAfter is the layer's capture-limit entry point, reached the same way
// the dispatcher reaches it (dispatch/layers.go asserts the shape).
func hitTestAfter(l dispatch.OverlayLayer, p render.ScreenPoint, after core.Widget) core.Widget {
	e, ok := l.(interface {
		HitTestAfter(render.ScreenPoint, core.Widget) core.Widget
	})
	if !ok {
		panic("overlay layer does not implement HitTestAfter")
	}
	return e.HitTestAfter(p, after)
}

// newStack installs a dispatcher carrying a fresh overlay layer.
func newStack(t *testing.T) *dispatch.Dispatcher {
	t.Helper()
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.AttachOverlayLayer(overlay.NewLayer())
	return d
}

// pushN pushes n paint-only overlays and returns them in push order. Each is
// also a core.Widget, so the same pointers double as the identity Widgets()
// reports.
func pushN(t *testing.T, n int) []*pushNamed {
	t.Helper()
	newStack(t)
	overlays := make([]*pushNamed, 0, n)
	for i := 0; i < n; i++ {
		o := named(fmt.Sprintf("overlay-%d", i), 10, 10)
		overlays = append(overlays, o)
		overlay.PushOverlay(o)
	}
	return overlays
}

// same reports whether want is the very widget registered, compared by
// interface identity — an equal copy of a fake is never == to the original.
func same(got core.Widget, want core.Widget) bool { return got == want }

func TestPushOverlay_StacksInRegistrationOrder(t *testing.T) {
	overlays := pushN(t, 3)

	got := overlay.Widgets()
	if len(got) != 3 {
		t.Fatalf("Widgets: got %d entries, want 3", len(got))
	}
	for i := range got {
		if !same(got[i], overlays[i]) {
			t.Errorf("position %d: got %q, want the overlay pushed at that position (%q)", i, got[i].ID(), overlays[i].id)
		}
	}

	// Pop runs the same stack backwards: the most recently pushed overlay
	// leaves first and the survivors keep their relative order.
	overlay.PopOverlay(overlays[2])
	if after := overlay.Widgets(); len(after) != 2 || !same(after[0], overlays[0]) || !same(after[1], overlays[1]) {
		t.Errorf("after popping the top: got %d entries in the wrong order: [%s]", len(after), strings.Join(ids(after), " "))
	}
	overlay.PopOverlay(overlays[0])
	if after := overlay.Widgets(); len(after) != 1 || !same(after[0], overlays[1]) {
		t.Errorf("after popping the bottom: got %d entries [%s], want the survivor (%q) to keep its place", len(after), strings.Join(ids(after), " "), overlays[1].id)
	}
	overlay.PopOverlay(overlays[1])
	if after := overlay.Widgets(); len(after) != 0 {
		t.Errorf("after popping the last: got %d entries, want an empty stack", len(after))
	}
}

// ids renders a Widgets() result for a failure message.
func ids(ws []core.Widget) []string {
	out := make([]string, 0, len(ws))
	for _, w := range ws {
		out = append(out, w.ID())
	}
	return out
}

func TestPushOverlay_MarksTheFrameDirty(t *testing.T) {
	newStack(t)
	before := core.FrameGeneration()
	overlay.PushOverlay(named("dirty", 1, 1))
	if after := core.FrameGeneration(); after == before {
		t.Errorf("pushing an overlay did not mark the frame dirty (%d -> %d)", before, after)
	}
	// Popping changes what is on screen too.
	overlay.PopOverlay(nil)
}

func TestPopOverlay_UnregisteredIsNoOp(t *testing.T) {
	overlays := pushN(t, 2)
	stranger := named("stranger", 1, 1)

	overlay.PopOverlay(stranger) // not registered: safe, changes nothing
	if after := overlay.Widgets(); len(after) != 2 || !same(after[0], overlays[0]) || !same(after[1], overlays[1]) {
		t.Fatalf("popping an unregistered overlay changed the stack: %d entries [%s]", len(after), strings.Join(ids(after), " "))
	}

	overlay.PopOverlay(nil)
	if after := overlay.Widgets(); len(after) != 2 {
		t.Errorf("popping nil changed the stack: %d entries", len(after))
	}

	// Popping the same overlay twice removes it once; the other survives.
	overlay.PopOverlay(overlays[1])
	overlay.PopOverlay(overlays[1])
	if after := overlay.Widgets(); len(after) != 1 || !same(after[0], overlays[0]) {
		t.Errorf("double pop: got %d entries [%s], want the other overlay (%q) to survive", len(after), strings.Join(ids(after), " "), overlays[0].id)
	}
}

func TestPopOverlay_KeepsOrderAfterAMiddlePop(t *testing.T) {
	overlays := pushN(t, 4)

	overlay.PopOverlay(overlays[1])
	got := overlay.Widgets()
	want := []core.Widget{overlays[0], overlays[2], overlays[3]}
	if len(got) != len(want) {
		t.Fatalf("Widgets: got %d entries [%s], want %d", len(got), strings.Join(ids(got), " "), len(want))
	}
	for i := range want {
		if !same(got[i], want[i]) {
			t.Errorf("position %d: got %q, want %q", i, got[i].ID(), want[i].ID())
		}
	}
}

func TestHitTest_GoesToTheTopmost(t *testing.T) {
	d := newStack(t)

	at := render.Point{X: 5, Y: 5}
	point := render.ScreenPoint{X: 5, Y: 5}
	askedBottom, askedTop := new(bool), new(bool)
	bottom := &hitAt{FakeLeaf: testutil.NewFakeLeaf("bottom", 100, 100), id: "bottom", at: at, asked: askedBottom}
	middle := &hitAt{FakeLeaf: testutil.NewFakeLeaf("middle", 100, 100), id: "middle", at: at}
	top := &hitAt{FakeLeaf: testutil.NewFakeLeaf("top", 100, 100), id: "top", at: at, asked: askedTop}
	// Every overlay claims the point, so only "the topmost wins" can explain
	// the answer; the bottom one is asked last, if at all.
	overlays := []overlay.Overlay{bottom, middle, top}
	for _, o := range overlays {
		overlay.PushOverlay(o)
	}

	l := d.OverlayLayer()
	hit := l.HitTest(point)
	if hit == nil {
		t.Fatalf("HitTest: got nil, want the topmost overlay's widget")
	}
	if !same(hit, top.leaf()) {
		t.Errorf("HitTest: got %q, want the topmost overlay's widget (%q)", hit.ID(), top.id)
	}
	if !*askedTop {
		t.Errorf("the topmost overlay was never asked for the point")
	}
	if *askedBottom {
		t.Errorf("the bottom overlay was asked after the topmost answered")
	}

	// A point no registered overlay claims returns nil, so the dispatcher can
	// fall through to the next layer.
	if hit := l.HitTest(render.ScreenPoint{X: 500, Y: 500}); hit != nil {
		t.Errorf("HitTest off every overlay: got %v, want nil", hit)
	}

	// A paint-only overlay in the stack neither answers nor blocks the one
	// above it.
	overlay.PushOverlay(named("paint-only", 100, 100))
	if hit := l.HitTest(point); hit == nil || !same(hit, top.leaf()) {
		t.Errorf("HitTest with a paint-only overlay on top: got %v, want the HitTestable one below it (%q)", hit, top.id)
	}
}

func TestHitTest_AfterHonoursTheCaptureLimit(t *testing.T) {
	d := newStack(t)

	at := render.Point{X: 5, Y: 5}
	point := render.ScreenPoint{X: 5, Y: 5}
	captorLeaf := testutil.NewFakeLeaf("captor", 100, 100)
	captor := &hitAt{FakeLeaf: captorLeaf, id: "captor", at: at}
	top := &hitAt{FakeLeaf: testutil.NewFakeLeaf("top", 100, 100), id: "top", at: at}
	overlays := []overlay.Overlay{
		&hitAt{FakeLeaf: testutil.NewFakeLeaf("bottom", 100, 100), id: "bottom", at: at},
		captor,
		top,
	}
	for _, o := range overlays {
		overlay.PushOverlay(o)
	}

	l := d.OverlayLayer()
	// With the captor holding the mouse, only overlays pushed after it are
	// consulted: the topmost above it wins, the captor itself does not.
	if got := hitTestAfter(l, point, captorLeaf); got == nil || !same(got, top.leaf()) {
		t.Errorf("HitTestAfter: got %v, want the topmost overlay above the captor (%q)", got, top.id)
	}
	// An anchor that is not registered falls back to the full stack.
	if got := hitTestAfter(l, point, testutil.NewFakeLeaf("not-registered", 1, 1)); got == nil || !same(got, top.leaf()) {
		t.Errorf("HitTestAfter with an unregistered anchor: got %v, want the topmost overlay (%q)", got, top.id)
	}
}

func TestHitTestableWidgets_SkipsPaintOnly(t *testing.T) {
	d := newStack(t)
	hit := &hitAt{FakeLeaf: testutil.NewFakeLeaf("hit", 100, 100), id: "hit", at: render.Point{X: 5, Y: 5}}
	overlay.PushOverlay(hit)
	overlay.PushOverlay(named("paint-only", 100, 100))

	l := d.OverlayLayer()
	e, ok := l.(interface {
		HitTestableWidgets() []core.Widget
	})
	if !ok {
		t.Fatalf("overlay layer does not implement HitTestableWidgets")
	}
	got := e.HitTestableWidgets()
	if len(got) != 1 || !same(got[0], hit) {
		t.Errorf("HitTestableWidgets: got %d entries [%s], want only the HitTestable overlay (%q)", len(got), strings.Join(ids(got), " "), hit.id)
	}
}

func TestPushOverlay_DismissesDismissibleOverlays(t *testing.T) {
	newStack(t)

	menu := &transient{FakeLeaf: testutil.NewFakeLeaf("menu", 10, 10), id: "menu"}
	overlay.PushOverlay(menu)
	tooltip := &transient{FakeLeaf: testutil.NewFakeLeaf("tooltip", 10, 10), id: "tooltip"}
	overlay.PushOverlay(tooltip)

	// A third push dismisses both transient overlays first, each popping
	// itself; the persistent overlay pushed with it stays.
	dialog := named("dialog", 10, 10)
	overlay.PushOverlay(dialog)

	if menu.dismissals != 1 || !menu.popped {
		t.Errorf("menu dismissal: got %d dismissals, popped=%v, want 1 and true", menu.dismissals, menu.popped)
	}
	if tooltip.dismissals != 1 || !tooltip.popped {
		t.Errorf("tooltip dismissal: got %d dismissals, popped=%v, want 1 and true", tooltip.dismissals, tooltip.popped)
	}
	if after := overlay.Widgets(); len(after) != 1 || !same(after[0], dialog) {
		t.Errorf("stack after dismissal: got %d entries [%s], want only the newly pushed overlay (%q)", len(after), strings.Join(ids(after), " "), dialog.id)
	}

	// Dismissal happens once per push: a second push finds nothing to
	// dismiss and the dismissed overlay is not called again.
	overlay.PushOverlay(named("other", 1, 1))
	if menu.dismissals != 1 || tooltip.dismissals != 1 {
		t.Errorf("dismissals after a later push: menu=%d tooltip=%d, want 1 and 1", menu.dismissals, tooltip.dismissals)
	}
}

func TestWidgets_ReturnsACopy(t *testing.T) {
	newStack(t)
	a := named("a", 10, 10)
	b := named("b", 10, 10)
	overlay.PushOverlay(a)
	overlay.PushOverlay(b)

	first := overlay.Widgets()
	if len(first) != 2 || !same(first[0], a) || !same(first[1], b) {
		t.Fatalf("Widgets: got %d entries [%s], want [a b]", len(first), strings.Join(ids(first), " "))
	}

	// Mutating the returned slice must not reach the layer's own list — a
	// host walking overlays for per-frame work cannot corrupt the stack.
	first[0] = testutil.NewFakeLeaf("replaced", 1, 1)
	first = append(first, testutil.NewFakeLeaf("extra", 1, 1))

	second := overlay.Widgets()
	if len(second) != 2 {
		t.Fatalf("Widgets after mutating the copy: got %d entries, want the layer untouched at 2", len(second))
	}
	if !same(second[0], a) || !same(second[1], b) {
		t.Errorf("Widgets after mutating the copy: got [%s %s], want the original overlays", second[0].ID(), second[1].ID())
	}
}

func TestHelpersWithoutADispatcher(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(nil)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	// No dispatcher means no overlay layer: every helper is a no-op rather
	// than a panic, so a late dismiss after the window is gone cannot crash.
	overlay.PushOverlay(named("late", 1, 1))
	overlay.PopOverlay(nil)
	if got := overlay.Widgets(); got != nil {
		t.Errorf("Widgets without a dispatcher: got %v, want nil", got)
	}
}
