package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// touchScene lays its children at explicit rects so the target can sit away
// from the layer's edges.
type touchScene struct {
	*core.BaseWidget
	kids  []core.Widget
	rects []render.Rect
}

func newTouchScene() *touchScene {
	return &touchScene{BaseWidget: core.NewBaseWidget("scene")}
}

func (s *touchScene) add(w core.Widget, r render.Rect) core.Widget {
	w.SetParent(s)
	s.kids = append(s.kids, w)
	s.rects = append(s.rects, r)
	return w
}

func (s *touchScene) Children() []core.Widget { return s.kids }

func (s *touchScene) Measure(c render.Constraints) render.Size {
	return render.Size{W: c.MaxW, H: c.MaxH}
}

func (s *touchScene) Layout(r render.Rect) {
	s.SetBounds(r)
	for i, k := range s.kids {
		q := s.rects[i]
		k.Layout(render.Rect{X: r.X + q.X, Y: r.Y + q.Y, W: q.W, H: q.H})
	}
}

func edgeInk(img *image.RGBA, r image.Rectangle) int {
	n := 0
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y).A != 0 {
				n++
			}
		}
	}
	return n
}

// TestBadgeTapOutlinesTargetWithoutHover pins the touch fallback for the
// hover outline: with hover unavailable, tapping a badge pins the target's
// outline, a hover leave on the pad does not clear it, and a later click on
// the layer's content does.
func TestBadgeTapOutlinesTargetWithoutHover(t *testing.T) {
	prevHover := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prevHover })

	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prevTheme) })

	const layerW, layerH = 200, 120
	s := newTouchScene()
	targetRect := render.Rect{X: 30, Y: 30, W: 110, H: 50}
	target := s.add(core.NewBaseWidget("t"), targetRect)

	b := inputs.NewBadge("b")
	b.SetCount(1)
	layer := inputs.NewBadgeLayer("layer", s)
	layer.Mark(target, b, nil)
	layer.Layout(render.Rect{X: 0, Y: 0, W: layerW, H: layerH})

	kids := layer.Children()
	if len(kids) < 3 {
		t.Fatalf("layer has %d children, want content, pad and badge", len(kids))
	}
	pad, ok := kids[len(kids)-2].(*core.BaseWidget)
	if !ok {
		t.Fatalf("expected the hit pad immediately before the badge, got %T", kids[len(kids)-2])
	}

	renderLayer := func() *image.RGBA {
		surf := canvas.NewCPUSurface(layerW, layerH)
		layer.Draw(surf)
		return surf.Image()
	}
	midY := targetRect.Y + targetRect.H/2
	edge := image.Rect(targetRect.X-6, midY-8, targetRect.X+8, midY+8)

	if n := edgeInk(renderLayer(), edge); n != 0 {
		t.Fatalf("precondition: target edge already has %d ink pixels before any tap", n)
	}

	ev := &core.MouseEvent{ID: core.NextEventID()}
	pad.OnClick(ev)
	layer.OnClick(ev) // the same click bubbles from the pad to the layer
	if n := edgeInk(renderLayer(), edge); n == 0 {
		t.Error("tapping the badge did not outline its target")
	}

	pad.OnHover(&core.HoverEvent{Entered: false})
	if n := edgeInk(renderLayer(), edge); n == 0 {
		t.Error("a hover leave on the pad cleared the touch-pinned outline")
	}

	// A click on the content arrives at the layer as a fresh event.
	layer.OnClick(&core.MouseEvent{ID: core.NextEventID()})
	if n := edgeInk(renderLayer(), edge); n != 0 {
		t.Errorf("a click on the layer's content left %d outline pixels on the target edge", n)
	}
}
