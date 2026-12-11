package inputs

import "testing"

func TestStackedWidget_RevealChild(t *testing.T) {
	sw := NewStackedWidget("sw")
	page0 := newRevealLeaf("page0")
	page1 := newRevealLeaf("page1")
	deep := newRevealLeaf("deep")
	page1.AddChild(deep)
	sw.AddPage(page0)
	sw.AddPage(page1)

	var changed []int
	sw.SubscribePageChanged(func(i int) { changed = append(changed, i) })

	if !sw.RevealChild(deep) {
		t.Fatal("RevealChild(deep) = false, want true")
	}
	if sw.Active != 1 {
		t.Errorf("Active = %d, want 1", sw.Active)
	}
	if len(changed) != 1 || changed[0] != 1 {
		t.Errorf("pageChanged = %v, want one publish of 1", changed)
	}
	// A direct page reveals itself.
	if !sw.RevealChild(page0) {
		t.Fatal("RevealChild(page0) = false, want true")
	}
	if sw.Active != 0 {
		t.Errorf("Active = %d, want 0", sw.Active)
	}
	if sw.RevealChild(newRevealLeaf("outsider")) {
		t.Error("RevealChild(outsider) = true, want false")
	}
	if sw.RevealChild(nil) {
		t.Error("RevealChild(nil) = true, want false")
	}
}
