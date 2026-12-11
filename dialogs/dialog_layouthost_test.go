package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
)

// TestDialog_LayoutHostArrangesChildren verifies a Dialog used as its own
// layout host: SetLayout + AddChild arrange the dropped children in the body
// via the chosen layout engine, rather than requiring a single SetContent
// widget. This is what lets the garnish designer give a Dialog a layout.
func TestDialog_LayoutHostArrangesChildren(t *testing.T) {
	d := NewDialog("d")
	d.SetLayout(layout.NewVerticalLayout(8))
	c1 := newFakeContent("c1", 120, 40)
	c2 := newFakeContent("c2", 120, 30)
	d.AddChild(c1)
	d.AddChild(c2)

	d.Show(800, 600)

	// The dialog body is the internal host; its children are the two leaves.
	kids := d.Children()
	if len(kids) == 0 {
		t.Fatalf("Dialog.Children: want the body host, got none")
	}
	if kids[0] != d.bodyHost {
		t.Fatalf("Dialog.Children[0]: want the body host")
	}
	if got := len(d.bodyHost.Children()); got != 2 {
		t.Fatalf("body host should hold both children, got %d", got)
	}

	// VerticalLayout stacks them: c2 sits below c1 by c1's height + spacing.
	b1 := c1.Bounds()
	b2 := c2.Bounds()
	if b2.Y <= b1.Y {
		t.Errorf("vertical layout: c2.Y (%d) should be below c1.Y (%d)", b2.Y, b1.Y)
	}
	if b2.Y != b1.Y+b1.H+8 {
		t.Errorf("vertical spacing: want c2.Y == c1.Y+c1.H+8 (%d), got %d", b1.Y+b1.H+8, b2.Y)
	}
}

// TestDialog_ExplicitContentWinsOverChildren confirms SetContent still takes
// precedence over any AddChild'd layout-host children, so bespoke single-body
// dialogs (e.g. a ColorWheelChooser) are unaffected by the layout-host path.
func TestDialog_ExplicitContentWinsOverChildren(t *testing.T) {
	d := NewDialog("d")
	d.AddChild(newFakeContent("c1", 100, 20))
	explicit := newFakeContent("explicit", 200, 50)
	d.SetContent(explicit)

	if d.effectiveContent() != explicit {
		t.Errorf("explicit SetContent should win over AddChild'd children")
	}
}

// TestDialog_InsertChildHonorsIndex covers the layout host's indexed insert.
// AddChild routes to the body host, so InsertChild must too — a promoted
// BaseWidget.InsertChild would drop the child into the dialog's own (never laid
// out, never drawn) list. The designer relies on this to place a dropped widget
// above an existing one instead of appending it to the bottom of the body.
func TestDialog_InsertChildHonorsIndex(t *testing.T) {
	d := NewDialog("d")
	d.SetLayout(layout.NewVerticalLayout(8))
	first := newFakeContent("first", 120, 40)
	last := newFakeContent("last", 120, 40)
	d.AddChild(first)
	d.AddChild(last)

	inserted := newFakeContent("inserted", 120, 40)
	d.InsertChild(inserted, 0)

	kids := d.bodyHost.Children()
	if len(kids) != 3 {
		t.Fatalf("body host holds %d children, want 3 — InsertChild went to the wrong list", len(kids))
	}
	if kids[0] != inserted {
		t.Errorf("InsertChild(_, 0) put the child at index %d, want 0", indexOfChild(kids, inserted))
	}
}

// TestDialog_RemoveChildTakesChildOutOfBody is the regression for a widget
// stranded in a dialog body. RemoveChild used to be the promoted BaseWidget one,
// which searched the dialog's own list and silently found nothing — so the
// garnish designer's drag preview, added through AddChild, stayed in the body
// after the drag ended and left a permanent empty gap in the dialog.
func TestDialog_RemoveChildTakesChildOutOfBody(t *testing.T) {
	d := NewDialog("d")
	d.SetLayout(layout.NewVerticalLayout(8))
	keep := newFakeContent("keep", 120, 40)
	transient := newFakeContent("transient", 120, 40)
	d.AddChild(keep)
	d.AddChild(transient)

	d.RemoveChild(transient)

	kids := d.bodyHost.Children()
	if len(kids) != 1 {
		t.Fatalf("body host holds %d children after RemoveChild, want 1 — the child was stranded", len(kids))
	}
	if kids[0] != keep {
		t.Errorf("RemoveChild removed the wrong child")
	}
}

func indexOfChild(kids []core.Widget, want core.Widget) int {
	for i, k := range kids {
		if k == want {
			return i
		}
	}
	return -1
}
