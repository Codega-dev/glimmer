package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestStackAlignPromotedToLabel(t *testing.T) {
	label := NewLabel("label", "Hello")
	// Label embeds *core.BaseWidget, so SetStackAlignH/V are promoted.
	label.SetStackAlignH(core.StackAlignCenter)
	label.SetStackAlignV(core.StackAlignEnd)

	if got := label.StackAlignH(); got != core.StackAlignCenter {
		t.Errorf("StackAlignH() = %v, want StackAlignCenter", got)
	}
	if got := label.StackAlignV(); got != core.StackAlignEnd {
		t.Errorf("StackAlignV() = %v, want StackAlignEnd", got)
	}
	if got := label.Hints.StackAlignH; got != core.StackAlignCenter {
		t.Errorf("Hints.StackAlignH = %v, want StackAlignCenter", got)
	}
	if got := label.Hints.StackAlignV; got != core.StackAlignEnd {
		t.Errorf("Hints.StackAlignV = %v, want StackAlignEnd", got)
	}
}
