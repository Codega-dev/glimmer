package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestPerRoleBlockSpacing drives the editor's before/after block air from the
// per-role TextStyle.SpaceBefore/After (what each font card edits): paragraph
// and heading roles each control their own gap, falling back to the kind
// default when unset.
func TestPerRoleBlockSpacing(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	withRoles := func(set func(tk *theme.Tokens)) theme.EditorBlockSpacing {
		var tk theme.Tokens
		set(&tk)
		theme.SetTheme(&theme.Theme{Tokens: tk})
		return themedBlockSpacing(MarkdownFlavor{})
	}

	// Two adjacent body paragraphs: gap = max(prev.after, next.before).
	bsp := withRoles(func(tk *theme.Tokens) {
		tk.EditorTextStyles[theme.EditorTextStyleParagraph].SpaceBefore = 5
		tk.EditorTextStyles[theme.EditorTextStyleParagraph].SpaceAfter = 30
	})
	doc := MarkdownFlavor{}.Parse("first\n\nsecond\n")
	b := doc.Children()
	if g := interBlockGap(b[0], b[1], bsp); g != 30 {
		t.Errorf("para↔para gap = %d, want max(30,5)=30", g)
	}

	// A heading followed by a paragraph: the heading's SpaceAfter and the
	// paragraph's SpaceBefore collapse.
	bsp = withRoles(func(tk *theme.Tokens) {
		tk.EditorTextStyles[theme.EditorTextStyleH1].SpaceAfter = 40
		tk.EditorTextStyles[theme.EditorTextStyleParagraph].SpaceBefore = 4
	})
	doc = MarkdownFlavor{}.Parse("# Title\n\nbody\n")
	b = doc.Children()
	if g := interBlockGap(b[0], b[1], bsp); g != 40 {
		t.Errorf("heading↔para gap = %d, want max(40,4)=40", g)
	}

	// Unset paragraph After falls back to the 8dp kind default.
	bsp = withRoles(func(tk *theme.Tokens) {})
	doc = MarkdownFlavor{}.Parse("first\n\nsecond\n")
	b = doc.Children()
	if g := interBlockGap(b[0], b[1], bsp); g != 8 {
		t.Errorf("unset para gap = %d, want default 8", g)
	}
}
