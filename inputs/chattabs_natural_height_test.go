package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestChatTabsReportsNaturalHeight(t *testing.T) {
	ct := NewChatTabs("ct")
	ct.NewSession("A")
	a := ct.Measure(render.Constraints{MaxW: 600, MaxH: 2000})
	b := ct.Measure(render.Constraints{MaxW: 600, MaxH: 3000})
	if a.H != b.H {
		t.Fatalf("natural height changed with offered height: 2000 -> %d, 3000 -> %d", a.H, b.H)
	}
	if a.H >= 2000 {
		t.Fatalf("natural height %d fills the offer, want below 2000", a.H)
	}
}
