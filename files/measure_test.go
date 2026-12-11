package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestMeasure_NaturalSidebarWidth guards that a FileExplorer reports a natural
// sidebar width (not the full container width) so a bare drop on the designer
// canvas is a 240-wide column rather than a full-canvas sheet — while still
// reporting its natural height and honoring a Fixed-size override.
func TestMeasure_NaturalSidebarWidth(t *testing.T) {
	fe := NewFileExplorer("m")
	t.Cleanup(fe.Close)

	// A wide bounded area: take the natural 240x320 rather than filling.
	got := fe.Measure(render.Constraints{MaxW: 1000, MaxH: 800})
	if got.W != 240 {
		t.Fatalf("Measure width on a wide canvas = %d, want natural 240 (not full-width)", got.W)
	}
	if got.H != 320 {
		t.Fatalf("Measure height = %d, want 320 (natural height)", got.H)
	}

	// A slot narrower than the natural width caps to what's available.
	if got := fe.Measure(render.Constraints{MaxW: 150, MaxH: 800}); got.W != 150 {
		t.Fatalf("Measure width in a 150 slot = %d, want 150", got.W)
	}

	// The designer's Fixed-size control (Min==Max) overrides the natural width.
	fe.SetFixedSize(180, 0)
	if got := fe.Measure(render.Constraints{MaxW: 1000, MaxH: 800}); got.W != 180 {
		t.Fatalf("Measure width with Fixed 180 = %d, want 180", got.W)
	}
}

// TestToolbarButtons_AreHitTestable guards the regression where the embedded
// Tree.Children() (cells only) hid FileExplorer's toolbar buttons from the
// hit-test tree, leaving New File / New Folder drawn but unclickable.
func TestToolbarButtons_AreHitTestable(t *testing.T) {
	fe := NewFileExplorer("tb")
	t.Cleanup(fe.Close)
	fe.SetFS(NewMemFS()) // wires OnNewFile/OnNewFolder so the toolbar buttons show
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})

	hasFile, hasFolder := false, false
	for _, c := range fe.Children() {
		if c == fe.addFileBtn {
			hasFile = true
		}
		if c == fe.addFolderBtn {
			hasFolder = true
		}
	}
	if !hasFile || !hasFolder {
		t.Fatalf("toolbar buttons must be in Children() to be clickable; hasFile=%v hasFolder=%v", hasFile, hasFolder)
	}
}
