package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

func TestStepperCompletedThrough_TicksLeadingSteps(t *testing.T) {
	s := NewStepper("s")
	for i := 0; i < 4; i++ {
		s.AddStep("step", nil)
	}
	s.SetCompletedThrough(2)
	if !s.node(0).completed || !s.node(1).completed {
		t.Fatalf("steps 0 and 1 should be completed")
	}
	if s.node(2).completed || s.node(3).completed {
		t.Fatalf("steps 2 and 3 should not be completed")
	}
	if got := s.CompletedThrough(); got != 2 {
		t.Errorf("CompletedThrough()=%d, want 2", got)
	}
	if s.ActiveStep() != 0 {
		t.Errorf("active step changed to %d", s.ActiveStep())
	}
}

func TestStepperCompletedThrough_BeforeSteps(t *testing.T) {
	s := NewStepper("s")
	s.SetCompletedThrough(2)
	for i := 0; i < 4; i++ {
		s.AddStep("step", nil)
	}
	if !s.node(0).completed || !s.node(1).completed {
		t.Fatalf("steps 0 and 1 should be completed")
	}
	if s.node(2).completed || s.node(3).completed {
		t.Fatalf("steps 2 and 3 should not be completed")
	}
	if got := s.CompletedThrough(); got != 2 {
		t.Errorf("CompletedThrough()=%d, want 2", got)
	}
}

func TestStepperCompletedThrough_ZeroClears(t *testing.T) {
	s := NewStepper("s")
	for i := 0; i < 3; i++ {
		s.AddStep("step", nil)
	}
	s.SetCompletedThrough(3)
	s.SetCompletedThrough(0)
	for i := 0; i < 3; i++ {
		if s.node(i).completed {
			t.Fatalf("step %d should be cleared", i)
		}
	}
	if got := s.CompletedThrough(); got != 0 {
		t.Errorf("CompletedThrough()=%d, want 0", got)
	}
}

func TestStepperCompletedThrough_LaterCallsWin(t *testing.T) {
	s := NewStepper("s")
	for i := 0; i < 4; i++ {
		s.AddStep("step", nil)
	}
	s.SetCompletedThrough(3)
	s.MarkCompletedThrough(0)
	if got := s.CompletedThrough(); got != 1 {
		t.Errorf("after MarkCompletedThrough(0): CompletedThrough()=%d, want 1", got)
	}
	s.Reset()
	if got := s.CompletedThrough(); got != 0 {
		t.Errorf("after Reset: CompletedThrough()=%d, want 0", got)
	}
}

func TestStepperCatalogCompletedThrough(t *testing.T) {
	w, ok := catalog.Get("Stepper")
	if !ok {
		t.Fatal("Stepper not registered")
	}
	spec, ok := w.LookupField("CompletedThrough")
	if !ok {
		t.Fatal("CompletedThrough field missing")
	}
	// in group Fields
	found := false
	for _, f := range w.Fields {
		if f.Name == "CompletedThrough" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("CompletedThrough not in Fields group")
	}
	if spec.Type != catalog.FieldInt {
		t.Errorf("Type=%v, want FieldInt", spec.Type)
	}

	s := NewStepper("s")
	for i := 0; i < 4; i++ {
		s.AddStep("step", nil)
	}
	spec.Set(s, 2)
	if got := s.CompletedThrough(); got != 2 {
		t.Errorf("after Set: CompletedThrough()=%d, want 2", got)
	}
	for i := 0; i < 2; i++ {
		if !s.node(i).completed {
			t.Errorf("step %d should be completed", i)
		}
	}
	for i := 2; i < 4; i++ {
		if s.node(i).completed {
			t.Errorf("step %d should not be completed", i)
		}
	}
	if got := spec.Get(s); got != 2 {
		t.Errorf("Get=%v, want 2", got)
	}
}

func TestStepperVariantsShowCompletedThrough(t *testing.T) {
	for _, v := range catalog.VariantsFor("Stepper") {
		if len(v.InspectorFields) == 0 {
			continue
		}
		found := false
		for _, f := range v.InspectorFields {
			if f == "CompletedThrough" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("variant %s missing CompletedThrough in InspectorFields", v.Name)
		}
	}
}
