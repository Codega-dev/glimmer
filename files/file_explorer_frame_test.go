package files

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// frameTheme installs a theme with real surface/outline tokens (so the frame
// is visible) and the Soft corner family production themes resolve to.
func frameTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:   color.RGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff},
		Surface:   color.RGBA{R: 0xf5, G: 0xf5, B: 0xf5, A: 0xff},
		Outline:   color.RGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff},
		OnSurface: color.RGBA{R: 0x10, G: 0x10, B: 0x10, A: 0xff},
		Shape:     render.Soft,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestFileExplorerNoToolbarNoBand guards that an explorer with no creation
// handlers reserves no strip above its rows: RowOffset is 0 after Layout and
// the first row starts at the frame top (the Tree's own top inset, which is
// zero with the header suppressed and no filter band).
func TestFileExplorerNoToolbarNoBand(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	if fe.RowOffset != 0 {
		t.Fatalf("RowOffset = %d, want 0 (no handlers, no toolbar strip)", fe.RowOffset)
	}
	c, ok := fe.Tree.RowCenterY(0)
	if !ok {
		t.Fatal("no row 0 laid out")
	}
	if top := c - fe.RowHeightPx()/2; top != fe.Bounds().Y {
		t.Fatalf("first row top = %d, want frame top %d (no band above the rows)", top, fe.Bounds().Y)
	}
}

// TestFileExplorerToolbarOnlyWithHandlers guards that the toolbar strip
// appears only while a creation handler is wired: setting OnNewFile (or
// OnNewFolder) reserves toolbarH after the next Layout, clearing both
// returns RowOffset to 0.
func TestFileExplorerToolbarOnlyWithHandlers(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	b := fe.Bounds()
	if fe.RowOffset != 0 {
		t.Fatalf("initial RowOffset = %d, want 0", fe.RowOffset)
	}
	fe.OnNewFile = func(string, string) error { return nil }
	fe.Layout(b)
	if fe.RowOffset != toolbarH() {
		t.Fatalf("RowOffset with OnNewFile = %d, want toolbarH %d", fe.RowOffset, toolbarH())
	}
	fe.OnNewFile = nil
	fe.OnNewFolder = func(string, string) error { return nil }
	fe.Layout(b)
	if fe.RowOffset != toolbarH() {
		t.Fatalf("RowOffset with OnNewFolder = %d, want toolbarH %d", fe.RowOffset, toolbarH())
	}
	fe.OnNewFolder = nil
	fe.Layout(b)
	if fe.RowOffset != 0 {
		t.Fatalf("RowOffset after clearing handlers = %d, want 0", fe.RowOffset)
	}
}

// TestFileExplorerFrameHasTopCorners renders the explorer over a known
// backdrop and checks the frame reads whole: the top-left corner pixel is
// untouched backdrop (rounded corner) while the top edge mid-width carries
// the outline (the top border is drawn — the old sub-surface clip left it
// out entirely).
func TestFileExplorerFrameHasTopCorners(t *testing.T) {
	frameTheme(t)
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.txt"), "")
	_ = os.Mkdir(filepath.Join(root, "sub"), 0o755)
	fe := NewFileExplorer("frame")
	t.Cleanup(fe.Close)
	fe.SetRoot(root)
	fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})

	surf := newShapeSurface()
	fe.Draw(surf)
	img := surf.Image()
	b := fe.Bounds()
	if got := img.RGBAAt(b.X, b.Y); got != shapeBackdrop {
		t.Errorf("top-left corner = %v, want backdrop %v (rounded corner)", got, shapeBackdrop)
	}
	if got := img.RGBAAt(b.X+b.W/2, b.Y); got != theme.Active().Tokens.Outline {
		t.Errorf("top edge mid = %v, want outline %v (top border drawn)", got, theme.Active().Tokens.Outline)
	}
}

// TestFileExplorerContextMenuSeparatesDelete guards the destructive-action
// separator: an empty-label item sits directly before Delete when something
// precedes it, and no empty-label item appears when Delete is absent.
func TestFileExplorerContextMenuSeparatesDelete(t *testing.T) {
	fe, _ := newExplorerOnTempTree(t)
	selectByRow(fe, 1)
	fe.OnNewFile = func(string, string) error { return nil }
	fe.OnDelete = func([]FileEntry) error { return nil }

	items := fe.buildContextItems(1)
	del := -1
	for i, m := range items {
		if m.Label == "Delete" {
			del = i
			break
		}
	}
	if del < 0 {
		t.Fatalf("Delete missing from menu: %v", labelsOf(items))
	}
	if del == 0 || items[del-1].Label != "" {
		t.Fatalf("want empty-label separator directly before Delete, got %v", labelsOf(items))
	}

	fe.OnDelete = nil
	for _, m := range fe.buildContextItems(1) {
		if m.Label == "" {
			t.Fatalf("empty-label separator with Delete absent: %v", labelsOf(fe.buildContextItems(1)))
		}
	}
}
