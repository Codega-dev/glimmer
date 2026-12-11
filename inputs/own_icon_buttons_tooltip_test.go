package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestOwnIconButtonsCarryTooltip pins that the chat composer's four icon
// buttons carry their hover text on the button's own Tooltip, not on a
// separate tooltip child.
func TestOwnIconButtonsCarryTooltip(t *testing.T) {
	c := NewChat("c")
	cases := []struct {
		id   string
		want string
	}{
		{"c.composer.plus", "Add"},
		{"c.composer.compact", "Compact"},
		{"c.composer.stop", "Stop"},
		{"c.composer.send", "Send"},
	}
	for _, tc := range cases {
		w := core.FindByID(c, tc.id)
		if w == nil {
			t.Fatalf("FindByID(%q) = nil", tc.id)
		}
		b, ok := w.(*Button)
		if !ok {
			t.Fatalf("FindByID(%q) = %T, want *Button", tc.id, w)
		}
		if b.Tooltip != tc.want {
			t.Errorf("%s Tooltip = %q, want %q", tc.id, b.Tooltip, tc.want)
		}
	}
}
