package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSwitchGroupSelectsFirstOption pins the new switch rest: the
// constructor selects the first option silently, and the rail is never at
// none unless the author opts in with AllowNone.
func TestSwitchGroupSelectsFirstOption(t *testing.T) {
	bg := NewSwitchGroup("s", "Off", "On")
	if bg.Active() != 0 {
		t.Fatalf("Active=%d, want 0", bg.Active())
	}
	if !bg.Button(0).Checked() {
		t.Fatal("member 0 not checked")
	}
	if bg.SwitchOn() {
		t.Fatal("SwitchOn()=true, want false")
	}
	if bg.AllowNone {
		t.Fatal("AllowNone=true, want false")
	}
	g3 := NewSwitchGroup("s", "Linear", "Log", "Diverging")
	if g3.Active() != 0 {
		t.Fatalf("3-option Active=%d, want 0", g3.Active())
	}
}

// TestSwitchVariantSelectsFirstAddedButton pins that a designer-built
// switch (ApplyVariant then AddButton) selects the first attached button
// silently — nothing is published.
func TestSwitchVariantSelectsFirstAddedButton(t *testing.T) {
	bg := NewButtonGroup("g", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Switch"); err != nil {
		t.Fatalf("ApplyVariant Switch: %v", err)
	}
	published := 0
	bg.SubscribeChanged(func(idx int) { published++ })
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	if bg.Active() != 0 {
		t.Fatalf("Active=%d, want 0", bg.Active())
	}
	if published != 0 {
		t.Fatalf("published=%d, want 0 (silent first selection)", published)
	}
	bg.AddChild(NewButton("c", "C"))
	if bg.Active() != 0 {
		t.Fatalf("Active=%d after AddChild, want 0", bg.Active())
	}
}

// TestSwitchReclickKeepsSelection pins that re-clicking the active option
// keeps the selection on a switch that has not opted into AllowNone.
func TestSwitchReclickKeepsSelection(t *testing.T) {
	bg := NewSwitchGroup("s", "Off", "On")
	bg.Button(0).TriggerClick()
	if bg.Active() != 0 {
		t.Fatalf("Active=%d after re-click, want 0", bg.Active())
	}
}

// TestSwitchAllowNoneSetBeforeButtonsStaysAtNone pins the opt-in: an author
// who sets AllowNone before adding buttons gets a switch that can rest at
// none.
func TestSwitchAllowNoneSetBeforeButtonsStaysAtNone(t *testing.T) {
	bg := NewButtonGroup("g", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Switch"); err != nil {
		t.Fatalf("ApplyVariant Switch: %v", err)
	}
	bg.AllowNone = true
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	if bg.Active() != -1 {
		t.Fatalf("Active=%d, want -1", bg.Active())
	}
}

// TestSegmentedStillStartsAtNone pins that the other looks are unchanged:
// a segmented strip still starts at none.
func TestSegmentedStillStartsAtNone(t *testing.T) {
	bg := NewSegmentedGroup("g", "A", "B")
	if bg.Active() != -1 {
		t.Fatalf("Active=%d, want -1", bg.Active())
	}
}
