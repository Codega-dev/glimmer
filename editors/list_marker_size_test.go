package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A list marker is as large as the text of its item, on screen as on paper and
// at every UI scale.
func TestListMarkerIsAsLargeAsItsText(t *testing.T) {
	t.Cleanup(func() { render.SetUIScale(1) })
	for _, scale := range []float64{1, 2} {
		render.SetUIScale(scale)
		for _, fl := range []Flavor{MarkdownFlavor{}, PlainTextFlavor{}} {
			for _, print := range []bool{false, true} {
				ctx := &RenderCtx{Flavor: fl, Print: print}
				got := (&ListNode{}).markerAttr(ctx).EmPx
				if want := render.BaseEm() * metricsFor(fl).docScale(); got != want {
					t.Errorf("%T, print %v, UI scale %v: the marker's em is %v, its text's %v", fl, print, scale, got, want)
				}
			}
		}
	}
}
