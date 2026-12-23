package inputs

import "testing"

// TestComboBoxSetOptionsKeepsValue verifies SetOptions / SetOptionPairs keep the
// selection by value across an option-list replacement.
func TestComboBoxSetOptionsKeepsValue(t *testing.T) {
	// Single-select: value survives a reorder/insert, index updates, no event.
	c := NewComboBox("c", []string{"A", "B", "C"})
	c.SetSelected(1, true) // B
	if c.Value() != "B" {
		t.Fatalf("setup Value = %q, want B", c.Value())
	}
	events := 0
	c.SubscribeChanged(func(ComboChangeEvent) { events++ })
	c.SetOptions([]string{"C", "A", "B", "D"})
	if c.Value() != "B" {
		t.Errorf("after reorder Value = %q, want B", c.Value())
	}
	if c.Selected != 2 {
		t.Errorf("after reorder Selected = %d, want 2", c.Selected)
	}
	if events != 0 {
		t.Errorf("kept selection published %d events, want 0", events)
	}

	// Single-select: removed value clears selection, exactly one event.
	c2 := NewComboBox("c2", []string{"A", "B", "C"})
	c2.SetSelected(1, true) // B
	events2 := 0
	c2.SubscribeChanged(func(ComboChangeEvent) { events2++ })
	c2.SetOptions([]string{"A", "C"})
	if c2.Value() != "" {
		t.Errorf("removed: Value = %q, want empty", c2.Value())
	}
	if c2.Selected != -1 {
		t.Errorf("removed: Selected = %d, want -1", c2.Selected)
	}
	if events2 != 1 {
		t.Errorf("removed: published %d events, want 1", events2)
	}

	// SetOptionPairs with value != label.
	pairs := []ComboOption{{Value: "v1", Label: "A"}, {Value: "v2", Label: "B"}, {Value: "v3", Label: "C"}}
	cp := NewComboBox("cp", nil)
	cp.SetOptionPairs(pairs)
	cp.SetValue("v2")
	if cp.Value() != "v2" {
		t.Fatalf("setup Value = %q, want v2", cp.Value())
	}
	evP := 0
	cp.SubscribeChanged(func(ComboChangeEvent) { evP++ })
	cp.SetOptionPairs([]ComboOption{{Value: "v3", Label: "C"}, {Value: "v1", Label: "A"}, {Value: "v2", Label: "B"}})
	if cp.Value() != "v2" {
		t.Errorf("pairs kept: Value = %q, want v2", cp.Value())
	}
	if cp.Selected != 2 {
		t.Errorf("pairs kept: Selected = %d, want 2", cp.Selected)
	}
	if evP != 0 {
		t.Errorf("pairs kept published %d events, want 0", evP)
	}

	cp2 := NewComboBox("cp2", nil)
	cp2.SetOptionPairs(pairs)
	cp2.SetValue("v2")
	evP2 := 0
	cp2.SubscribeChanged(func(ComboChangeEvent) { evP2++ })
	cp2.SetOptionPairs([]ComboOption{{Value: "v1", Label: "A"}, {Value: "v3", Label: "C"}})
	if cp2.Value() != "" {
		t.Errorf("pairs removed: Value = %q, want empty", cp2.Value())
	}
	if cp2.Selected != -1 {
		t.Errorf("pairs removed: Selected = %d, want -1", cp2.Selected)
	}
	if evP2 != 1 {
		t.Errorf("pairs removed: published %d events, want 1", evP2)
	}

	// Multi-select: keeps surviving values, publishes once when one removed.
	cm := NewComboBox("cm", []string{"A", "B", "C"})
	cm.Multiple = true
	cm.SetValues([]string{"A", "B"})
	changed, multi := 0, 0
	cm.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	cm.SubscribeMultiChanged(func([]string) { multi++ })
	cm.SetOptions([]string{"A", "C"})
	got := cm.Values()
	if len(got) != 1 || got[0] != "A" {
		t.Errorf("multi removed: Values = %v, want [A]", got)
	}
	if changed != 1 || multi != 1 {
		t.Errorf("multi removed: changed=%d multi=%d, want 1/1", changed, multi)
	}

	// Multi-select: no change -> no publish.
	cm2 := NewComboBox("cm2", []string{"A", "B", "C"})
	cm2.Multiple = true
	cm2.SetValues([]string{"A", "B"})
	changed2, multi2 := 0, 0
	cm2.SubscribeChanged(func(ComboChangeEvent) { changed2++ })
	cm2.SubscribeMultiChanged(func([]string) { multi2++ })
	cm2.SetOptions([]string{"A", "B", "C"})
	got2 := cm2.Values()
	if len(got2) != 2 || got2[0] != "A" || got2[1] != "B" {
		t.Errorf("multi none: Values = %v, want [A B]", got2)
	}
	if changed2 != 0 || multi2 != 0 {
		t.Errorf("multi none: changed=%d multi=%d, want 0/0", changed2, multi2)
	}
}
