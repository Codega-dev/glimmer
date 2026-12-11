package dialogs

import (
	"testing"
)

// TestDialog_HeaderActionPinnedTopRight verifies a header action (the close-
// icon slot) is exposed for hit-testing and laid out at the trailing edge of
// the title band, inset by Padding — not down in the footer with the Actions.
func TestDialog_HeaderActionPinnedTopRight(t *testing.T) {
	d := NewDialog("d")
	d.Title = "Configure binding"
	d.SetContent(newFakeContent("body", 300, 200))
	close := newFakeContent("close", 40, 40)
	d.AddHeaderAction(close)

	d.Show(800, 600)

	// Exposed as a child so the dispatcher can route clicks to it.
	found := false
	for _, k := range d.Children() {
		if k == close {
			found = true
		}
	}
	if !found {
		t.Fatal("header action not in Children — clicks would never reach it")
	}

	b := close.Bounds()
	db := d.Bounds()
	// Trailing edge inset by Padding.
	if want := db.X + db.W - d.Padding - b.W; b.X != want {
		t.Errorf("header action X = %d, want %d (right edge inset by Padding)", b.X, want)
	}
	// Within the title band (top), not the footer.
	if b.Y < db.Y || b.Y+b.H > db.Y+dlgTitleH() {
		t.Errorf("header action Y=%d..%d not within title band %d..%d", b.Y, b.Y+b.H, db.Y, db.Y+dlgTitleH())
	}
}
