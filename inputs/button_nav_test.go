package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonNavVariant_TogglesIconAbove covers the M3 nav-rail cell variant's
// defining trait: a single SetVariant call flips the cell into icon-above-label
// layout, and leaving the variant restores the default icon-beside layout. (The
// pill colours are token-validated in the themes package, which can't be
// imported here — themes now imports )
func TestButtonNavVariant_TogglesIconAbove(t *testing.T) {
	btn := NewButton("nav", "Home")
	btn.Checkable = true
	btn.SetStartIcon("home")

	btn.SetVariant(theme.ButtonNav)
	if !btn.Label.IconAbove {
		t.Error("ButtonNav must render icon-above-label (Label.IconAbove)")
	}

	btn.SetVariant(theme.ButtonText)
	if btn.Label.IconAbove {
		t.Error("leaving ButtonNav should restore icon-beside layout")
	}
}

// TestButton_ClickedSignalFires locks the per-button Clicked publisher a tab
// rail relies on: each header button signals its own click (separate from the
// TabView's TabChanged), so other widgets can wire to a specific tab button.
func TestButton_ClickedSignalFires(t *testing.T) {
	btn := NewButton("b", "x")
	got := 0
	unsub := btn.SubscribeClicked(func() { got++ })
	btn.TriggerClick()
	if got != 1 {
		t.Fatalf("SubscribeClicked fired %d times, want 1", got)
	}
	unsub()
	btn.TriggerClick()
	if got != 1 {
		t.Errorf("after unsubscribe, handler fired again (got %d)", got)
	}
}
