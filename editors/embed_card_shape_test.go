package editors

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestEmbedCardShapeDefaultsToSoft — **invariant:** a card nobody gave a
// shape to is Soft, so its default look does not change.
func TestEmbedCardShapeDefaultsToSoft(t *testing.T) {
	theme.Active().Editor.CardShape = render.ShapeInherit
	if got := cardFor("Tides", "https://a.example.com/", pageIcon).Shape(); got != render.Soft {
		t.Errorf("a fresh card is %v, want Soft", got)
	}
	w := &cardWidget{BaseWidget: core.NewBaseWidget("card")}
	if got := w.Shape(); got != render.Soft {
		t.Errorf("a fresh card widget is %v, want Soft", got)
	}
}

// TestCardShapeOverrideMatchesRing — **invariant:** the card and its focus
// ring both resolve through the card's role, so they still match after the
// role is changed.
func TestCardShapeOverrideMatchesRing(t *testing.T) {
	theme.Active().Editor.CardShape = render.ShapeInherit
	c := cardFor("Tides", "https://a.example.com/", pageIcon)
	c.SetShape(render.Pill)
	if c.Shape() != render.Pill {
		t.Fatalf("the card is %v, want Pill", c.Shape())
	}

	card := newShapeSurface()
	b := c.layout(300, false)
	c.paint(card, render.Point{}, b)

	ring := newShapeSurface()
	w := &cardWidget{BaseWidget: core.NewBaseWidget("card"), focused: true}
	w.SetShape(c.Shape())
	w.SetBounds(render.Rect{W: b.size.W, H: b.size.H})
	w.Draw(ring)

	for what, s := range map[string]*canvas.CPUSurface{"card": card, "ring": ring} {
		img := s.Image()
		if img.RGBAAt(1, 0) != shapeBackdrop || img.RGBAAt(0, 1) != shapeBackdrop {
			t.Errorf("%s is not rounded for a Pill card", what)
		}
	}
}

// A card marks its focus after a key and not after a press of the pointer.
func TestCardRingOnlyAfterAKey(t *testing.T) {
	shapeTheme(t, render.Sharp)
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	w := &cardWidget{BaseWidget: core.NewBaseWidget("card"), focused: true}
	w.SetBounds(render.Rect{W: 200, H: 40})
	ringed := func() bool {
		s := newShapeSurface()
		w.Draw(s)
		return s.Image().RGBAAt(100, 0) != shapeBackdrop
	}
	d.SimulateClick(w, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
	if ringed() {
		t.Error("a click left a ring")
	}
	d.SimulateKeyDown(w, core.KeyArrowDown, 0)
	if !ringed() {
		t.Error("no ring after a key")
	}
}

// TestCardStackWidgetTakesCardShape — **invariant:** each focus-ring widget
// takes its shape from the card it stands over, not from the theme alone.
func TestCardStackWidgetTakesCardShape(t *testing.T) {
	theme.Active().Editor.CardShape = render.ShapeInherit
	c := cardFor("Tides", "https://a.example.com/", pageIcon)
	c.SetShape(render.Pill)
	s := &cardStack{cards: []embedCard{c, {title: "no link"}}}
	sw := &cardStackWidget{BaseWidget: core.NewBaseWidget("cards"), stack: s}
	sw.SetSelf(sw)
	sw.SetBounds(render.Rect{W: 300, H: 100})

	kids := sw.Children()
	if len(kids) != 1 {
		t.Fatalf("%d ring widgets, want 1", len(kids))
	}
	if got := kids[0].(*cardWidget).Shape(); got != render.Pill {
		t.Errorf("the ring is %v, want the card's Pill", got)
	}
}
