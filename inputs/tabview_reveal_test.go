package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// revealLeaf is a bare widget recording its layout rect.
type revealLeaf struct {
	*core.BaseWidget
}

func newRevealLeaf(id string) *revealLeaf {
	l := &revealLeaf{BaseWidget: core.NewBaseWidget(id)}
	l.SetSelf(l)
	return l
}

func TestTabView_RevealChild(t *testing.T) {
	tv := NewTabView("tv")
	body0 := newRevealLeaf("body0")
	body1 := newRevealLeaf("body1")
	deep := newRevealLeaf("deep")
	body1.AddChild(deep)
	tv.AddTab("First", body0)
	tv.AddTab("Second", body1)

	var changed []int
	tv.SubscribeTabChanged(func(i int) { changed = append(changed, i) })

	if !tv.RevealChild(deep) {
		t.Fatal("RevealChild(deep) = false, want true")
	}
	if tv.Active() != 1 {
		t.Errorf("Active = %d, want the second tab", tv.Active())
	}
	if len(changed) != 1 || changed[0] != 1 {
		t.Errorf("tabChanged = %v, want one publish of 1", changed)
	}
	// Revealing back selects the first tab again through the same wiring.
	if !tv.RevealChild(body0) {
		t.Fatal("RevealChild(body0) = false, want true")
	}
	if tv.Active() != 0 {
		t.Errorf("Active = %d, want the first tab", tv.Active())
	}
	// A widget from another subtree is refused.
	outsider := newRevealLeaf("outsider")
	if tv.RevealChild(outsider) {
		t.Error("RevealChild(outsider) = true, want false")
	}
	if tv.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
	// The strip button itself is not page content.
	if tv.RevealChild(tv.HeaderButton(0)) {
		t.Error("RevealChild(rail button) = true, want false")
	}
}
