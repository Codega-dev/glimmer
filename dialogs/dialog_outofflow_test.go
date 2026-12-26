package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

func inTreeRoot(t *testing.T) (*core.BaseWidget, *fakeContent, *Dialog) {
	t.Helper()
	root := core.NewBaseWidget("root")
	root.SetLayout(layout.NewVerticalLayout(8))
	plain := newFakeContent("plain", 200, 40)
	d := NewDialog("d")
	d.Title = "T"
	d.SetContent(newFakeContent("body", 200, 60))
	root.AddChild(plain)
	root.AddChild(d)
	return root, plain, d
}

func layoutRoot(root *core.BaseWidget, w, h int) {
	root.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
}

func TestDialog_InTreeStaysCentredAfterParentLayout(t *testing.T) {
	root, _, d := inTreeRoot(t)
	d.Show(1400, 900)
	want := d.Bounds()
	if want.H <= 0 {
		t.Fatalf("dialog height after Show = %d, want > 0", want.H)
	}
	layoutRoot(root, 1400, 900)
	// Measure again as a parent would.
	_ = root.Measure(render.Constraints{MaxW: 1400, MaxH: 900})
	layoutRoot(root, 1400, 900)
	if got := d.Bounds(); got != want {
		t.Fatalf("dialog bounds moved after parent layout: got %v, want %v", got, want)
	}
	if got := d.Bounds(); got.X != (1400-got.W)/2 {
		t.Fatalf("dialog X = %d, want centred %d (W=%d)", got.X, (1400-got.W)/2, got.W)
	}
}

func TestDialog_InTreeClosedTakesNoRoom(t *testing.T) {
	withRoot, withPlain, _ := inTreeRoot(t)
	plainRoot := core.NewBaseWidget("plainroot")
	plainRoot.SetLayout(layout.NewVerticalLayout(8))
	plainOnly := newFakeContent("plain", 200, 40)
	plainRoot.AddChild(plainOnly)

	if got, want := withRoot.Measure(render.Constraints{MaxW: 1400, MaxH: 900}), plainRoot.Measure(render.Constraints{MaxW: 1400, MaxH: 900}); got != want {
		t.Fatalf("root measure with closed dialog = %v, without = %v", got, want)
	}
	layoutRoot(withRoot, 1400, 900)
	layoutRoot(plainRoot, 1400, 900)
	if withPlain.Bounds() != plainOnly.Bounds() {
		t.Fatalf("plain bounds with dialog = %v, without = %v", withPlain.Bounds(), plainOnly.Bounds())
	}
}

func TestDialog_InTreeOpensTwice(t *testing.T) {
	root, _, d := inTreeRoot(t)
	layoutRoot(root, 1400, 900)
	d.Open()
	first := d.Bounds()
	if first.H <= 0 {
		t.Fatalf("first Open height = %d, want > 0", first.H)
	}
	d.Close()
	layoutRoot(root, 1400, 900)
	d.Open()
	if got := d.Bounds(); got != first {
		t.Fatalf("second Open bounds = %v, want %v", got, first)
	}
}

func TestDialog_DesignModeKeepsItsSlot(t *testing.T) {
	root, _, d := inTreeRoot(t)
	d.DesignMode = true
	layoutRoot(root, 1400, 900)
	if got := d.Bounds(); got.H <= 0 {
		t.Fatalf("DesignMode dialog height = %d, want > 0 (bounds %v)", got.H, got)
	}
}
