package editors

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// codeRole is the EditorTextStyles[Code] entry — the one role that defines how
// every code glyph looks, inline or in a block. A role the theme never authored
// (no size and no Rem) reads as monospace so a bare Theme still paints code in
// the mono face.
func codeRole() theme.TextStyle {
	ts := theme.Active().Tokens.EditorTextStyles[theme.EditorTextStyleCode]
	if ts.FontSize <= 0 && ts.Rem <= 0 && ts.FontFamily == "" {
		ts.Family = render.FamilyMono
	}
	return ts
}

// codeTextColor is the code glyph colour: the Code role's Color, or OnSurface
// when the role leaves it unset (the rule every other role uses).
func codeTextColor() color.RGBA {
	if c := codeRole().Color; c.A != 0 {
		return c
	}
	return theme.Active().Tokens.OnSurface
}

// editorRoleRatio is the role's size over the Paragraph role's size: editor
// roles are ratios to the Paragraph role; the paragraph's em is the editor's
// document scale. Computed from Rem when both roles have one (exact, so
// FontSize rounding at any base never moves the editor) and from FontSize
// when either was authored directly (Rem == 0); 1 when the role itself is
// unset. A paragraph the theme never sized keeps today's absolute convention
// (role size over BasicTextHeight) so a bare theme still renders headings.
func editorRoleRatio(v theme.EditorTextStyleVariant) float64 {
	tok := theme.Active().Tokens
	role := tok.EditorTextStyles[v]
	para := tok.EditorTextStyles[theme.EditorTextStyleParagraph]
	if role.Rem > 0 && para.Rem > 0 {
		return role.Rem / para.Rem
	}
	if role.FontSize > 0 {
		if para.FontSize > 0 {
			return float64(role.FontSize) / float64(para.FontSize)
		}
		return float64(role.FontSize) / float64(render.BasicTextHeight)
	}
	return 1
}

// codeBlockScale is the render scale of a code block: the Code role's ratio
// to Paragraph (editorRoleRatio), times the flavor's document scale.
// paragraphHeaderScale uses the same convention.
func codeBlockScale(m textMetrics) float64 {
	return editorRoleRatio(theme.EditorTextStyleCode) * m.docScale()
}

// codeSizeRatio is the surrounding role's size over Paragraph's size — 1 for a
// body paragraph, >1 inside a heading — so inline code scales with its prose.
func (n *ParagraphNode) codeSizeRatio() float64 {
	v, ok := n.headingVariant()
	if !ok {
		return n.textScale()
	}
	return editorRoleRatio(v) * n.textScale()
}

// inlineCodeScale is the render scale of an inline code run: the Code role's
// size times codeSizeRatio. Measurement, paint and the chip all read it.
func (n *ParagraphNode) inlineCodeScale(m textMetrics) float64 {
	return codeBlockScale(m) * n.codeSizeRatio()
}

// codeAttr is the TextAttr code glyphs paint (and measure) in: the Code role's
// family, custom family and weight at the given em. It is Proportional so the
// role's Family is honoured; the default Mono family keeps the fixed-pitch look.
func codeAttr(emPx float64) render.TextAttr {
	ts := codeRole()
	wt := ts.Weight
	if wt <= 0 {
		wt = render.WeightRegular
	}
	return render.TextAttr{
		Proportional: true, Family: ts.Family, FontFamily: ts.FontFamily,
		Weight: wt, Italic: ts.Italic, EmPx: emPx,
	}
}

// codeBlockLine returns the line height, baseline and TextAttr
// of code-block text at the Code role's face and size. Measure, paint and the
// caret math all call it so they agree.
func codeBlockLine(m textMetrics) (lineH, baseline int, attr render.TextAttr) {
	attr = codeAttr(render.BaseEm() * codeBlockScale(m))
	lineH, asc := render.RichTextMetrics(attr)
	return lineH, asc, attr
}

// codeLineOffsets returns len([]rune(line))+1 cumulative X offsets of a
// code-block line in attr's face. A tab in a fixed-pitch face expands to
// TabVisualWidth cells (as the draw does), so a line with tabs is measured by
// prefix; otherwise the face's caret offsets are used directly.
func codeLineOffsets(line string, attr render.TextAttr) []int {
	if !strings.ContainsRune(line, '\t') {
		return render.RichTextCaretOffsets(line, attr)
	}
	runes := []rune(line)
	offs := make([]int, len(runes)+1)
	for i := range runes {
		offs[i+1] = render.MeasureRichText(string(runes[:i+1]), attr)
	}
	return offs
}

// codeLineRuneAt maps a pixel offset from the start of a code-block line to
// the nearest caret column (before a rune's midpoint snaps left, after snaps
// right) — the inverse of codeLineOffsets.
func codeLineRuneAt(line string, px int, attr render.TextAttr) int {
	offs := codeLineOffsets(line, attr)
	if px <= 0 {
		return 0
	}
	for i := 1; i < len(offs); i++ {
		if px < (offs[i-1]+offs[i])/2 {
			return i - 1
		}
	}
	return len(offs) - 1
}

// DocumentEm is the em, in pixels, of a paragraph of a proportional document in
// the active theme at the current UI scale.
func DocumentEm() float64 { return render.BaseEm() * editorDocScale() }

// NaturalLeading is the line height of the document face over its em: what a
// text style's LineSpacing of 1 gives. A caller that wants a line height as a
// multiple of the size divides by it.
func NaturalLeading() float64 {
	return float64(render.UILineHeightAtScale(1)) / render.BaseEm()
}
