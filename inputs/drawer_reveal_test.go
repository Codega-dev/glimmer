package inputs

import "testing"

func TestDrawer_RevealChild(t *testing.T) {
	d := NewDrawer("dr") // temporary by default, closed
	inner := newRevealLeaf("inner")
	deep := newRevealLeaf("deep")
	inner.AddChild(deep)
	d.AddChild(inner)

	if d.Open {
		t.Fatal("drawer starts open, want closed")
	}
	if !d.RevealChild(deep) {
		t.Fatal("RevealChild(content) = false, want true")
	}
	if !d.Open {
		t.Error("Open = false after reveal, want true for a temporary drawer")
	}
	// A permanent drawer is recognised but needs no state change.
	p := NewDrawer("perm")
	p.variant = DrawerPermanent
	p.AddChild(newRevealLeaf("p-inner"))
	if !p.RevealChild(p.Children()[0]) {
		t.Error("RevealChild on a permanent drawer = false, want true")
	}
	if p.Open {
		t.Error("permanent drawer flipped Open, want it untouched")
	}
	if d.RevealChild(newRevealLeaf("outsider")) {
		t.Error("RevealChild(outsider) = true, want false")
	}
	if d.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
}
