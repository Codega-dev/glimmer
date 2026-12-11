package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// TestDialog_DesignModeMeasuresFullBox verifies that with DesignMode set,
// Measure returns the whole dialog box (title band + body content + actions
// band) so a designer can lay the dialog out as an ordinary widget — rather
// than the BaseWidget default used at runtime.
func TestDialog_DesignModeMeasuresFullBox(t *testing.T) {
	d := NewDialog("d")
	d.DesignMode = true
	d.Title = "Settings" // titleH band reserved
	d.SetContent(newFakeContent("body", 200, 120))

	got := d.Measure(render.Constraints{MaxW: 1000})

	// width: content 200 + Padding*2 (48) = 248, floored to the 280 minimum.
	if got.W != 280 {
		t.Errorf("DesignMode Measure width: got %d, want 280", got.W)
	}
	// height: titleH(60 at base 18: 24 top pad + 20 Title line + 16) + bodyTopPad(0, title present) + content(120) + actions(0).
	if want := dlgTitleH() + 120; got.H != want {
		t.Errorf("DesignMode Measure height: got %d, want %d", got.H, want)
	}
}

// TestDialog_DesignModeExposesChildrenWhileClosed verifies that a DesignMode
// dialog reports its body/actions through Children even though it is not open,
// so the canvas can recurse into and hit-test the body. A non-DesignMode,
// closed dialog still reports no children.
func TestDialog_DesignModeExposesChildrenWhileClosed(t *testing.T) {
	d := NewDialog("d")
	d.SetLayout(layout.NewVerticalLayout(8))
	d.AddChild(newFakeContent("c1", 100, 20))

	if kids := d.Children(); len(kids) != 0 {
		t.Fatalf("closed non-DesignMode dialog should report no children, got %d", len(kids))
	}

	d.DesignMode = true
	kids := d.Children()
	if len(kids) == 0 {
		t.Fatalf("closed DesignMode dialog should expose its body host")
	}
	if kids[0] != d.bodyHost {
		t.Fatalf("DesignMode Children[0]: want the body host")
	}
}

// TestDialog_DesignModeNoModalState verifies that laying out a DesignMode
// dialog (as the canvas would) arranges its body in place without entering the
// open/modal state — no Show, no overlay push, no capture.
func TestDialog_DesignModeNoModalState(t *testing.T) {
	d := NewDialog("d")
	d.DesignMode = true
	body := newFakeContent("body", 200, 80)
	d.SetContent(body)

	d.Layout(render.Rect{X: 10, Y: 20, W: 300, H: 200})

	if d.IsOpen() {
		t.Errorf("DesignMode dialog must not be open after Layout")
	}
	// The body was positioned inside the dialog's body region (offset by
	// Padding), proving inline layout happened without Show.
	if b := body.Bounds(); b.X != 10+d.Padding {
		t.Errorf("DesignMode body X: got %d, want %d", b.X, 10+d.Padding)
	}
}
