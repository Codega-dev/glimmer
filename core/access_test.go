package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestEffectiveAccess_MostRestrictiveWins covers every combination of the
// three values on root, middle and leaf: the most restrictive wins.
func TestEffectiveAccess_MostRestrictiveWins(t *testing.T) {
	vals := []Access{AccessWrite, AccessRead, AccessHidden}
	for _, r := range vals {
		for _, m := range vals {
			for _, l := range vals {
				root := NewBaseWidget("root")
				mid := NewBaseWidget("mid")
				leaf := NewBaseWidget("leaf")
				root.AddChild(mid)
				mid.AddChild(leaf)
				root.SetAccess(r)
				mid.SetAccess(m)
				leaf.SetAccess(l)
				want := AccessWrite
				if r == AccessRead || m == AccessRead || l == AccessRead {
					want = AccessRead
				}
				if r == AccessHidden || m == AccessHidden || l == AccessHidden {
					want = AccessHidden
				}
				if got := EffectiveAccess(leaf); got != want {
					t.Errorf("root=%v mid=%v leaf=%v: EffectiveAccess(leaf)=%v want %v", r, m, l, got, want)
				}
				// Own values are untouched by ancestors.
				if leaf.Access() != l || mid.Access() != m || root.Access() != r {
					t.Errorf("own values changed: root=%v mid=%v leaf=%v want %v/%v/%v",
						root.Access(), mid.Access(), leaf.Access(), r, m, l)
				}
			}
		}
	}
	if got := EffectiveAccess(nil); got != AccessWrite {
		t.Errorf("EffectiveAccess(nil)=%v want AccessWrite", got)
	}
	// A new widget defaults to AccessWrite.
	if got := NewBaseWidget("fresh").Access(); got != AccessWrite {
		t.Errorf("new widget Access()=%v want AccessWrite", got)
	}
	if AccessWrite.String() != "write" || AccessRead.String() != "read" || AccessHidden.String() != "hidden" {
		t.Errorf("String() = %q/%q/%q want write/read/hidden",
			AccessWrite, AccessRead, AccessHidden)
	}
}

// accessSpy records Draw calls through a BaseWidget.
type accessSpy struct {
	*BaseWidget
	drawn int
}

func (s *accessSpy) Draw(surf canvas.Surface) { s.drawn++ }

func TestAccessHidden_BehavesAsNotVisible(t *testing.T) {
	root := NewBaseWidget("root")
	hidden := &accessSpy{BaseWidget: NewBaseWidget("hidden")}
	hidden.SetFixedSize(40, 20)
	sibling := NewBaseWidget("sibling")
	sibling.SetFixedSize(40, 20)
	root.AddChild(hidden)
	root.AddChild(sibling)

	root.Layout(render.Rect{W: 200, H: 100})
	hiddenY := hidden.Bounds().Y

	hidden.SetAccess(AccessHidden)
	if hidden.IsVisible() {
		t.Fatal("IsVisible true after SetAccess(AccessHidden)")
	}
	// Layout: hidden gets no space; sibling moves up.
	root.Layout(render.Rect{W: 200, H: 100})
	if hidden.Bounds().W != 0 || hidden.Bounds().H != 0 {
		t.Errorf("hidden bounds = %v, want collapsed zero rect", hidden.Bounds())
	}
	if sibling.Bounds().Y != 0 {
		t.Errorf("sibling Y = %d, want 0 (hidden took no space)", sibling.Bounds().Y)
	}
	// Painting: parent Draw skips it.
	img := canvas.NewCPUSurface(200, 100)
	root.Draw(img)
	if hidden.drawn != 0 {
		t.Errorf("hidden drew %d times, want 0", hidden.drawn)
	}
	_ = hiddenY // hit testing is asserted in dispatch (HitTest lives there)
	// SetVisible(true) does not reveal it.
	hidden.SetVisible(true)
	if hidden.IsVisible() {
		t.Error("SetVisible(true) revealed an AccessHidden widget")
	}
	// Restoring with AccessWrite shows it again.
	hidden.SetAccess(AccessWrite)
	if !hidden.IsVisible() {
		t.Error("AccessWrite did not restore visibility")
	}
	root.Layout(render.Rect{W: 200, H: 100})
	if hidden.Bounds().W == 0 || hidden.Bounds().H == 0 {
		t.Errorf("restored bounds = %v, want a real rect", hidden.Bounds())
	}
	if sibling.Bounds().Y != hidden.Bounds().H {
		t.Errorf("sibling Y = %d, want below restored hidden (%d)", sibling.Bounds().Y, hidden.Bounds().H)
	}
}

func TestOwnVisible_UnchangedBySetAccess(t *testing.T) {
	w := NewBaseWidget("w")
	w.SetAccess(AccessHidden)
	if !w.OwnVisible() {
		t.Error("OwnVisible false after SetAccess(AccessHidden), want true")
	}
	if w.IsVisible() {
		t.Error("IsVisible true with AccessHidden, want false")
	}
	w.SetVisible(false)
	if w.OwnVisible() {
		t.Error("OwnVisible true after SetVisible(false), want false")
	}
	w.SetAccess(AccessWrite)
	if w.OwnVisible() {
		t.Error("SetAccess(AccessWrite) changed OwnVisible, want still false")
	}
	if w.IsVisible() {
		t.Error("IsVisible true with SetVisible(false), want false")
	}
	w.SetVisible(true)
	if !w.IsVisible() {
		t.Error("IsVisible false with both allows, want true")
	}
}
