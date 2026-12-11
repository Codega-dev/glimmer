package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestDefaultHintTier1Flags covers the designer path: Tier-1 pagination
// flags authored on BaseWidget (persisted through the normal sourcetrip
// round-trip) surface in the default hint without a Provider.
func TestDefaultHintTier1Flags(t *testing.T) {
	plain := testutil.NewFakeLeaf("plain", 10, 10)
	if h := print.DefaultHint(plain); h.BreakBefore || h.BreakAfter || !h.KeepTogether {
		t.Errorf("zero flags hint = %+v, want {false false true}", h)
	}
	flagged := testutil.NewFakeLeaf("flagged", 10, 10)
	flagged.Base().PrintBreakBefore = true
	flagged.Base().PrintBreakAfter = true
	if h := print.DefaultHint(flagged); !h.BreakBefore || !h.BreakAfter || !h.KeepTogether {
		t.Errorf("flagged hint = %+v, want {true true true}", h)
	}
	if h := print.DefaultHint(nil); h.BreakBefore || h.BreakAfter || !h.KeepTogether {
		t.Errorf("nil hint = %+v, want atomic default", h)
	}
}
