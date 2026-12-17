package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestStackAlignPromotedToLabel(t *testing.T) {
	label := testutil.NewFakeLeaf("label", 100, 30)
	// FakeLeaf embeds *core.BaseWidget, so SetStackAlignH/V are promoted.
	label.Base().SetStackAlignH(core.StackAlignCenter)
	label.Base().SetStackAlignV(core.StackAlignEnd)

	if got := label.Base().StackAlignH(); got != core.StackAlignCenter {
		t.Errorf("StackAlignH() = %v, want StackAlignCenter", got)
	}
	if got := label.Base().StackAlignV(); got != core.StackAlignEnd {
		t.Errorf("StackAlignV() = %v, want StackAlignEnd", got)
	}

	// Also verify through Hints.
	if got := label.Hints.StackAlignH; got != core.StackAlignCenter {
		t.Errorf("Hints.StackAlignH = %v, want StackAlignCenter", got)
	}
	if got := label.Hints.StackAlignV; got != core.StackAlignEnd {
		t.Errorf("Hints.StackAlignV = %v, want StackAlignEnd", got)
	}
}