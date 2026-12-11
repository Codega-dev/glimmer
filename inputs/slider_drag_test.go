package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestSlider_OnChangeFiresOnDrag(t *testing.T) {
	s := NewSlider("s")
	s.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 16})
	called := 0
	s.SubscribeChanged(func(_ float64) { called++ })
	s.setValueFromPoint(render.Point{X: 100, Y: 8})
	if called != 1 {
		t.Fatalf("expected OnChange to fire once, got %d", called)
	}
	if s.Value() < 0.4 || s.Value() > 0.6 {
		t.Fatalf("expected ~0.5, got %v", s.Value())
	}
}
