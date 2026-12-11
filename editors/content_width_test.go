package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestMaxContentWidth_WrapsAtCap proves a long paragraph in a very wide editor
// wraps at MaxContentWidth (a readability measure) rather than spanning the
// full pane: with the cap set it occupies more vertical lines than without.
func TestMaxContentWidth_WrapsAtCap(t *testing.T) {
	src := strings.Repeat("word ", 400) // one long paragraph, no hard breaks

	wide := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer wide.Close()
	wide.Layout(render.Rect{X: 0, Y: 0, W: 2400, H: 800})
	wide.Draw(core.NewOffscreenSurface(2400, 800))
	uncappedH := wide.contentHeight()

	capped := NewEditorFromSource("e2", src, MarkdownFlavor{})
	defer capped.Close()
	capped.MaxContentWidth = 1000
	capped.Layout(render.Rect{X: 0, Y: 0, W: 2400, H: 800})
	capped.Draw(core.NewOffscreenSurface(2400, 800))
	cappedH := capped.contentHeight()

	if cappedH <= uncappedH {
		t.Errorf("capped content height %d should exceed uncapped %d (more wrap lines at 1000px)", cappedH, uncappedH)
	}
	if w := capped.contentWidth(); w != 1000 {
		t.Errorf("capped contentWidth = %d, want 1000", w)
	}
	if w := wide.contentWidth(); w <= 1000 {
		t.Errorf("uncapped contentWidth = %d, want > 1000 (fills the wide pane)", w)
	}
}
