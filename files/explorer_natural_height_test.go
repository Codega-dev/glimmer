package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestFileExplorerReportsNaturalHeight guards that a FileExplorer reports its
// natural height (320) rather than the whole offered height, capping at the
// offered maximum when it is smaller.
func TestFileExplorerReportsNaturalHeight(t *testing.T) {
	fe := NewFileExplorer("fe")
	t.Cleanup(fe.Close)

	if got := fe.Measure(render.Constraints{MaxW: 600, MaxH: 2000}).H; got != 320 {
		t.Fatalf("Measure height with MaxH 2000 = %d, want natural 320", got)
	}
	if got := fe.Measure(render.Constraints{MaxW: 600, MaxH: 200}).H; got != 200 {
		t.Fatalf("Measure height with MaxH 200 = %d, want 200 (capped)", got)
	}
}

// TestOpenFileDialogExplorerStillFills guards that the dialog's .dirs explorer
// still fills the dialog height through its vertical stretch weight, even
// though FileExplorer itself now reports only its natural height.
func TestOpenFileDialogExplorerStillFills(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	d := NewOpenFileDialog("d")
	d.InitialDir = root
	d.Show(800, 600)
	t.Cleanup(d.Dispose)
	// Lay the dialog out at 800 by 600: the explorer fills its pane even
	// though its natural height is only 320.
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	dirs, ok := core.FindByID(d, "d.dirs").(*FileExplorer)
	if !ok {
		t.Fatal("d.dirs explorer not found")
	}
	left, ok := core.FindByID(d, "d.leftPane").(*inputs.Container)
	if !ok {
		t.Fatal("d.leftPane not found")
	}
	if dirs.Bounds().H != left.Bounds().H {
		t.Fatalf("d.dirs height = %d, want pane height %d (fills via stretch)", dirs.Bounds().H, left.Bounds().H)
	}
	// At 600px the pane itself (288) sits below the natural height, so the
	// taller-than-320 proof needs a taller dialog where the pane exceeds it.
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 800})
	if h := dirs.Bounds().H; h <= 320 {
		t.Fatalf("d.dirs explorer height = %d, want taller than natural 320 (dialog fills)", h)
	}
}
