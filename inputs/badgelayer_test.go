package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fixedTarget is a stand-in for a widget somewhere in the wrapped tree: it
// takes whatever bounds the scene gives it and nothing else.
type fixedTarget struct{ *core.BaseWidget }

func newFixedTarget(id string) *fixedTarget {
	return &fixedTarget{BaseWidget: core.NewBaseWidget(id)}
}

// scene lays its children at explicit rects so a test can put a target exactly
// where it needs one — including outside the layer.
type scene struct {
	*core.BaseWidget
	kids  []core.Widget
	rects []render.Rect
}

func newScene() *scene { return &scene{BaseWidget: core.NewBaseWidget("scene")} }

func (s *scene) add(w core.Widget, r render.Rect) core.Widget {
	w.SetParent(s)
	s.kids = append(s.kids, w)
	s.rects = append(s.rects, r)
	return w
}

func (s *scene) Children() []core.Widget { return s.kids }

func (s *scene) Measure(c render.Constraints) render.Size {
	return render.Size{W: c.MaxW, H: c.MaxH}
}

func (s *scene) Layout(r render.Rect) {
	s.SetBounds(r)
	for i, k := range s.kids {
		q := s.rects[i]
		k.Layout(render.Rect{X: r.X + q.X, Y: r.Y + q.Y, W: q.W, H: q.H})
	}
}

func countBadge(id string, n int) *Badge {
	b := NewBadge(id)
	b.SetCount(n)
	return b
}

// hasChild reports whether w appears in the layer's child list — the list that
// governs both drawing and hit-testing.
func hasChild(l *BadgeLayer, w core.Widget) bool {
	for _, k := range l.Children() {
		if k == w {
			return true
		}
	}
	return false
}

// The layer must be invisible to layout: annotating a tree cannot move or
// resize the thing being annotated.
func TestBadgeLayer_DoesNotDisturbItsContent(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 10, Y: 10, W: 80, H: 30})
	l := NewBadgeLayer("layer", s)
	l.Mark(target, countBadge("b", 3), nil)

	area := render.Rect{X: 0, Y: 0, W: 200, H: 120}
	l.Layout(area)

	if got := l.Bounds(); got != area {
		t.Errorf("layer bounds = %+v, want %+v", got, area)
	}
	if got := s.Bounds(); got != area {
		t.Errorf("content bounds = %+v, want the layer's full rect %+v", got, area)
	}
	want := render.Rect{X: 10, Y: 10, W: 80, H: 30}
	if got := target.Bounds(); got != want {
		t.Errorf("target moved: got %+v, want %+v", got, want)
	}
}

// The invariant a screenshot cannot show, because it is an absence: a badge
// that would land outside the layer is neither drawn nor hit-tested, so a
// scrolled-out target can't leave a mark floating over unrelated content.
func TestBadgeLayer_OutOfBoundsMarkIsNotPlaced(t *testing.T) {
	s := newScene()
	inside := s.add(newFixedTarget("in"), render.Rect{X: 10, Y: 40, W: 60, H: 24})
	// Far below the layer's rect — the shape a scrolled-away row has.
	outside := s.add(newFixedTarget("out"), render.Rect{X: 10, Y: 400, W: 60, H: 24})

	l := NewBadgeLayer("layer", s)
	inBadge, outBadge := countBadge("b-in", 1), countBadge("b-out", 2)
	l.Mark(inside, inBadge, nil)
	l.Mark(outside, outBadge, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	if !hasChild(l, inBadge) {
		t.Error("a mark inside the layer should be placed")
	}
	if hasChild(l, outBadge) {
		t.Error("a mark outside the layer must not be drawn or hit-tested")
	}
}

// A target that has never been laid out has zero-area bounds; badging it would
// put a mark at the origin, pointing at nothing.
func TestBadgeLayer_UnlaidTargetIsNotPlaced(t *testing.T) {
	s := newScene()
	orphan := newFixedTarget("orphan") // never added to the scene, so never laid out

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 1)
	l.Mark(orphan, b, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	if hasChild(l, b) {
		t.Error("a mark on a never-laid-out target must not be placed")
	}
}

// Badge hides itself at count 0; the layer must follow rather than place an
// invisible mark that still swallows clicks.
func TestBadgeLayer_ZeroCountMarkIsNotPlaced(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 10, Y: 10, W: 80, H: 30})

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 0)
	l.Mark(target, b, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	if hasChild(l, b) {
		t.Error("a zero-count badge must not be placed")
	}
}

// Hit-testing runs last-child-first, so a non-inert badge painted above the pad
// would claim the click and the mark would be dead.
func TestBadgeLayer_BadgeIsInertSoTheClickReachesThePad(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 10, Y: 10, W: 80, H: 30})

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 1)
	clicked := false
	l.Mark(target, b, func() { clicked = true })
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	if !b.Base().Inert {
		t.Error("a placed badge must be Inert or it swallows its own mark's click")
	}

	kids := l.Children()
	pad, ok := kids[len(kids)-2].(*core.BaseWidget)
	if !ok {
		t.Fatalf("expected the hit pad immediately before the badge, got %T", kids[len(kids)-2])
	}
	if pad.OnClick == nil {
		t.Fatal("the pad carries the click handler")
	}
	pad.OnClick(&core.MouseEvent{})
	if !clicked {
		t.Error("clicking the pad should run the mark's callback")
	}
}

// A 13px count pill is too small to hit reliably, so the pad is grown to a
// pointer-sized square centred on the badge.
func TestBadgeLayer_HitPadIsPointerSizedAndCentred(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 20, Y: 40, W: 80, H: 30})

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 1)
	l.Mark(target, b, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	want := theme.Active().Tokens.Space(l.HitMult)
	kids := l.Children()
	pad := kids[len(kids)-2].(*core.BaseWidget)
	pb, bb := pad.Bounds(), b.Bounds()

	if pb.W < want || pb.H < want {
		t.Errorf("hit pad %+v is smaller than the %dpx minimum", pb, want)
	}
	if pcx, bcx := pb.X+pb.W/2, bb.X+bb.W/2; pcx != bcx {
		t.Errorf("pad centre x %d should match the badge's %d", pcx, bcx)
	}
	if pcy, bcy := pb.Y+pb.H/2, bb.Y+bb.H/2; pcy != bcy {
		t.Errorf("pad centre y %d should match the badge's %d", pcy, bcy)
	}
}

// Overlap 0 is the M3 rectangular default BadgeOverlay documents: the badge's
// centre sits exactly on the anchor corner, half-overlapping on both axes.
func TestBadgeLayer_BadgeCentresOnTheAnchorCorner(t *testing.T) {
	s := newScene()
	rect := render.Rect{X: 20, Y: 40, W: 80, H: 30}
	target := s.add(newFixedTarget("t"), rect)

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 1)
	l.Mark(target, b, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	bb := b.Bounds()
	if cx := bb.X + bb.W/2; cx != rect.Right() {
		t.Errorf("badge centre x = %d, want the target's right edge %d", cx, rect.Right())
	}
	if cy := bb.Y + bb.H/2; cy != rect.Y {
		t.Errorf("badge centre y = %d, want the target's top edge %d", cy, rect.Y)
	}
}

func TestBadgeLayer_ClearRemovesEveryMark(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 10, Y: 10, W: 80, H: 30})

	l := NewBadgeLayer("layer", s)
	l.Mark(target, countBadge("b", 1), nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})
	if l.Marks() != 1 {
		t.Fatalf("expected 1 mark, got %d", l.Marks())
	}

	l.Clear()
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})
	if l.Marks() != 0 {
		t.Errorf("Clear left %d marks", l.Marks())
	}
	if got := len(l.Children()); got != 1 {
		t.Errorf("after Clear the layer should have only its content, got %d children", got)
	}
}

// The pad-under-inert-badge arrangement only works if the real hit-test agrees.
// dispatch.HitTest walks children last-to-first and treats Inert widgets as
// transparent; this asserts that a pointer on the badge actually lands on the
// pad rather than on the badge or the content beneath.
func TestBadgeLayer_RealHitTestLandsOnThePad(t *testing.T) {
	s := newScene()
	target := s.add(newFixedTarget("t"), render.Rect{X: 20, Y: 40, W: 80, H: 30})

	l := NewBadgeLayer("layer", s)
	b := countBadge("b", 1)
	l.Mark(target, b, nil)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	kids := l.Children()
	pad := kids[len(kids)-2].(*core.BaseWidget)
	bb := b.Bounds()
	centre := render.Point{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}

	got := dispatch.HitTest(l, centre)
	if got != core.Widget(pad) {
		t.Fatalf("hit at the badge centre returned %v, want the mark's hit pad", got)
	}
}
