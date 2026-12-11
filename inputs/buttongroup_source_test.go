package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/theme"
)

// A group bound to a data.Strings takes its destinations from the source and
// rebuilds when the source changes, while spacers and action entries survive
// in place.
func TestButtonGroup_SourceDrivesDestinations(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	bg.AddActionButton("bg-act", "Settings", nil)
	bg.AddSpacer()
	src := data.NewStrings("Bugs", "Features", "Chores")
	bg.SetSource(src)

	if got := bg.DestinationCount(); got != 3 {
		t.Fatalf("destinations = %d, want 3", got)
	}
	if !bg.IsAction(0) {
		t.Errorf("index 0 should stay the action entry, kind=%v", bg.kindAt(0))
	}
	if !bg.IsSpacer(1) {
		t.Errorf("index 1 should stay the spacer, kind=%v", bg.kindAt(1))
	}
	src.Append("Docs")
	if got := bg.DestinationCount(); got != 4 {
		t.Fatalf("after Append, destinations = %d, want 4", got)
	}
	if btn := bg.Button(2); btn == nil || btn.Text != "Bugs" {
		t.Fatalf("first generated button = %+v, want Bugs", btn)
	}
}

// Selection follows its label across a rebuild, so the user's choice survives
// an insert that shifts indices.
func TestButtonGroup_SelectionPreservedByLabelAcrossRebuild(t *testing.T) {
	src := data.NewStrings("Low", "Medium", "High")
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	bg.SetSource(src)
	bg.Select(2) // High

	src.Insert(0, "None") // indices shift: High moves 2→3 in source order
	if bg.Active() < 0 {
		t.Fatalf("active = -1 after rebuild, want the High destination")
	}
	if btn := bg.Button(bg.Active()); btn == nil || btn.Text != "High" {
		t.Fatalf("active button = %+v, want High", btn)
	}
}

// Detaching the source (nil) drops the subscription: later source edits no
// longer touch the group.
func TestButtonGroup_DetachStopsUpdates(t *testing.T) {
	src := data.NewStrings("a", "b")
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	bg.SetSource(src)
	bg.SetSource(nil)
	n := bg.DestinationCount()
	src.Append("c")
	if got := bg.DestinationCount(); got != n {
		t.Fatalf("after detach + Append, destinations = %d, want %d", got, n)
	}
}
