package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestRunTextStyle_PlumbsFontFamily is the regression for "the editor isn't
// following the font family": a role's custom FontFamily (a Google/host
// typeface) is now returned by runTextStyle so the paint + measure passes
// resolve it, instead of only the bundled Family.
func TestRunTextStyle_PlumbsFontFamily(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	var tk theme.Tokens
	tk.EditorTextStyles[theme.EditorTextStyleParagraph].Family = render.FamilySans
	tk.EditorTextStyles[theme.EditorTextStyleParagraph].FontFamily = "Lobster"
	tk.EditorTextStyles[theme.EditorTextStyleH1].Family = render.FamilySerif
	tk.EditorTextStyles[theme.EditorTextStyleH1].FontFamily = "Oswald"
	theme.SetTheme(&theme.Theme{Tokens: tk})

	doc := MarkdownFlavor{}.Parse("# Heading\n\nbody text\n")
	var para, head *ParagraphNode
	for _, b := range doc.Children() {
		p, ok := b.(*ParagraphNode)
		if !ok {
			continue
		}
		if _, isH := p.headingVariant(); isH {
			head = p
		} else {
			para = p
		}
	}
	if fam, ff, _ := para.runTextStyle(false); ff != "Lobster" || fam != render.FamilySans {
		t.Errorf("paragraph = (%v, %q), want (Sans, Lobster)", fam, ff)
	}
	if fam, ff, _ := head.runTextStyle(false); ff != "Oswald" || fam != render.FamilySerif {
		t.Errorf("H1 = (%v, %q), want (Serif, Oswald)", fam, ff)
	}
}
