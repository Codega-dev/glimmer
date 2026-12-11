package inputs

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestSlider_StepSnapsValue(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 10
	s.Step = 1
	s.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 16})
	// Drag to roughly 30% — without snap, ≈3.0; with Step=1, must land on 3.
	s.setValueFromPoint(render.Point{X: int(0.3*200) + s.handlePx()/2, Y: 8})
	if math.Mod(s.Value(), 1) != 0 {
		t.Errorf("Step=1 should snap to integer, got %v", s.Value())
	}
}

func TestSlider_RangeKeepsValueOrder(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.Range = true
	s.SetValue(30)
	s.SetValue2(70)
	s.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 16})
	// Drag the lower handle (activeHandle=0) past the upper handle.
	s.activeHandle = 0
	s.setValueFromPoint(render.Point{X: 190, Y: 8}) // ≈100
	if s.Value() > s.Value2() {
		t.Errorf("Range invariant broken: Value=%v > Value2=%v", s.Value(), s.Value2())
	}
}

func TestSlider_RangeNearestHandle(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.Range = true
	s.SetValue(20)
	s.SetValue2(80)
	s.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 16})
	// Click near the left handle — should pick handle 0.
	if got := s.nearestHandle(render.Point{X: 30, Y: 8}); got != 0 {
		t.Errorf("nearest handle near left expected 0, got %d", got)
	}
	// Click near the right handle — should pick handle 1.
	if got := s.nearestHandle(render.Point{X: 170, Y: 8}); got != 1 {
		t.Errorf("nearest handle near right expected 1, got %d", got)
	}
}

func TestSlider_MarksAutoGeneratesAtEveryStep(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 4
	s.Step = 1
	s.MarksAuto = true
	got := s.effectiveMarks()
	if len(got) != 5 {
		t.Errorf("MarksAuto with Step=1 over [0,4] should yield 5 marks, got %d", len(got))
	}
}

func TestSlider_ExplicitMarksTakePrecedence(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.MarksAuto = true
	s.Step = 25
	s.Marks = []SliderMark{{Value: 50, Label: "Half"}}
	got := s.effectiveMarks()
	if len(got) != 1 || got[0].Value != 50 {
		t.Errorf("explicit Marks should override auto, got %+v", got)
	}
}

func TestSlider_ValueLabelAutoVisibleOnHoverFocusDrag(t *testing.T) {
	s := NewSlider("s")
	s.ValueLabelDisplay = SliderValueLabelAuto
	if s.shouldShowValueLabel() {
		t.Errorf("auto-display should be hidden when idle")
	}
	s.hovered = true
	if !s.shouldShowValueLabel() {
		t.Errorf("auto-display should show on hover")
	}
	s.hovered = false
	s.focused = true
	if !s.shouldShowValueLabel() {
		t.Errorf("auto-display should show on focus")
	}
	s.focused = false
	s.dragging = true
	if !s.shouldShowValueLabel() {
		t.Errorf("auto-display should show during drag")
	}
}

func TestSlider_ValueLabelOnAlwaysVisible(t *testing.T) {
	s := NewSlider("s")
	s.ValueLabelDisplay = SliderValueLabelOn
	if !s.shouldShowValueLabel() {
		t.Errorf("display=On should always render")
	}
}

func TestSlider_KeyboardStepUsesExplicitStepWhenSet(t *testing.T) {
	s := NewSlider("s")
	s.Min, s.Max = 0, 100
	s.Step = 5
	s.SetValue(50)
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if s.Value() != 55 {
		t.Errorf("ArrowRight with Step=5 should bump 50→55, got %v", s.Value())
	}
	s.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
	if s.Value() != 50 {
		t.Errorf("ArrowLeft with Step=5 should bump 55→50, got %v", s.Value())
	}
}

func TestSlider_FormatValueDefault(t *testing.T) {
	s := NewSlider("s")
	if got := s.formatValue(42); got != "42" {
		t.Errorf("default integer format expected %q, got %q", "42", got)
	}
	if got := s.formatValue(3.5); got != "3.5" {
		t.Errorf("default fractional format expected %q, got %q", "3.5", got)
	}
}

func TestSlider_FormatValueCustom(t *testing.T) {
	s := NewSlider("s")
	s.ValueLabelFormat = func(v float64) string { return "v=ok" }
	if got := s.formatValue(42); got != "v=ok" {
		t.Errorf("custom format should override default, got %q", got)
	}
}
