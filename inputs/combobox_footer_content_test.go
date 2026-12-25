package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// SetFooterContent pins a widget below the scrolling options: it stays
// visible when the filter matches nothing, a click inside it leaves the
// list open and the value unchanged.
func TestComboBox_FooterContentSurvivesEmptyFilterAndClick(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetValue("Apple")
	footerBtn := NewButton("cb_footer_btn", "Pick")
	cb.SetFooterContent(footerBtn)
	if cb.FooterContent() != core.Widget(footerBtn) {
		t.Fatal("FooterContent did not record the widget")
	}
	cb.Trigger().SetText("zzz")
	if !cb.Expanded() {
		t.Fatal("list closed with a footer content widget set and no matches")
	}
	if cb.content.footerContent == nil {
		t.Fatal("footer content not mounted in the open list")
	}
	b := cb.content.footerContent.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("footer content has no laid-out bounds: %+v", b)
	}
	// The click lands on the widget itself: the button's own handlers
	// (press / release / click) must not dismiss the popup — only the
	// dispatcher's click-outside path would, and that fires only for clicks
	// that miss the popup subtree, which this is inside.
	footerBtn.Base().OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: b.X + 5, Y: b.Y + b.H/2},
	})
	footerBtn.Base().OnClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: b.X + 5, Y: b.Y + b.H/2},
	})
	if !cb.Expanded() {
		t.Error("click inside footer content closed the list")
	}
	if cb.Value() != "Apple" {
		t.Errorf("value after footer-content click = %q, want Apple", cb.Value())
	}
	// Removing it hides the band again.
	cb.SetFooterContent(nil)
	if cb.FooterContent() != nil {
		t.Error("FooterContent() non-nil after removal")
	}
}
