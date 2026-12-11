package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestParagraphLineSpacingFactor: a paragraph resolves its line-spacing
// multiple from the theme's per-role EditorTextStyles (what the font card
// edits), defaulting to 1.0 when unset.
func TestParagraphLineSpacingFactor(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	var tk theme.Tokens
	tk.EditorTextStyles[theme.EditorTextStyleParagraph].LineSpacing = 1.5
	theme.SetTheme(&theme.Theme{Tokens: tk})
	p := MarkdownFlavor{}.Parse("body\n").Children()[0].(*ParagraphNode)
	if f := p.lineSpacingFactor(); f != 1.5 {
		t.Errorf("lineSpacingFactor = %v, want 1.5", f)
	}

	theme.SetTheme(&theme.Theme{}) // unset
	if f := p.lineSpacingFactor(); f != 1.0 {
		t.Errorf("unset lineSpacingFactor = %v, want 1.0 default", f)
	}
}

// TestParagraphLineHeightsAppliesSpacing: a larger line-spacing multiple grows
// each wrapped line's height.
func TestParagraphLineHeightsAppliesSpacing(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(&theme.Theme{})

	lines := []render.WrapLine{{RuneStart: 0, RuneEnd: 5}}
	m := metricsFor(MarkdownFlavor{})
	base := paragraphLineHeights(lines, nil, 1.0, m, 1.0)[0]
	roomy := paragraphLineHeights(lines, nil, 1.0, m, 1.6)[0]
	if roomy <= base {
		t.Errorf("line spacing 1.6 height %d should exceed natural %d", roomy, base)
	}
}
