package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestParagraph_EditorStyleColorFromTheme is the regression for "the theme
// font color for paragraphs isn't used": a paragraph (and heading) resolves
// its base text color from the theme's EditorTextStyles role color — the value
// the Theme page edits — not a fixed OnSurface.
func TestParagraph_EditorStyleColorFromTheme(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	var tk theme.Tokens
	tk.OnSurface = color.RGBA{R: 1, G: 2, B: 3, A: 255}
	bodyWant := color.RGBA{R: 200, G: 40, B: 40, A: 255}
	h1Want := color.RGBA{R: 40, G: 200, B: 40, A: 255}
	tk.EditorTextStyles[theme.EditorTextStyleParagraph].Color = bodyWant
	tk.EditorTextStyles[theme.EditorTextStyleH1].Color = h1Want
	theme.SetTheme(&theme.Theme{Tokens: tk})

	doc := MarkdownFlavor{}.Parse("# Title\n\nbody text\n")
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
	if para == nil || head == nil {
		t.Fatal("expected a heading and a body paragraph")
	}
	if c, ok := para.editorStyleColor(); !ok || c != bodyWant {
		t.Errorf("body color = %v (ok=%v), want %v", c, ok, bodyWant)
	}
	if c, ok := head.editorStyleColor(); !ok || c != h1Want {
		t.Errorf("H1 color = %v (ok=%v), want %v", c, ok, h1Want)
	}
}

// TestParagraph_EditorStyleColorUnsetFallsBack confirms the editor-side
// contract: when the role color is unset (Color.A == 0), editorStyleColor
// reports not-ok so the paint keeps its base (ctx/OnSurface) color — it never
// forces black. (The builder's OnSurface default is covered in the themes pkg.)
func TestParagraph_EditorStyleColorUnsetFallsBack(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(&theme.Theme{}) // bare tokens: every role color A == 0

	doc := MarkdownFlavor{}.Parse("body text\n")
	p := doc.Children()[0].(*ParagraphNode)
	if c, ok := p.editorStyleColor(); ok {
		t.Errorf("unset role color should report not-ok, got %v", c)
	}
}
