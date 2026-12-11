package inputs

import "testing"

func TestAccordion_RevealChild(t *testing.T) {
	a := NewAccordion("acc", "Section")
	deep := newRevealLeaf("deep")
	a.AddChild(deep) // routes into the seeded body container
	a.SetExpanded(false)

	var toggled []bool
	a.SubscribeToggled(func(v bool) { toggled = append(toggled, v) })

	if !a.RevealChild(deep) {
		t.Fatal("RevealChild(body child) = false, want true")
	}
	if !a.Expanded {
		t.Error("Expanded = false after reveal, want true")
	}
	if len(toggled) != 1 || !toggled[0] {
		t.Errorf("toggled = %v, want one publish of true", toggled)
	}
	// The header is part of the section but needs no reveal.
	if a.RevealChild(a.Header()) {
		t.Error("RevealChild(header) = true, want false")
	}
	if a.RevealChild(newRevealLeaf("outsider")) {
		t.Error("RevealChild(outsider) = true, want false")
	}
	if a.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
}
