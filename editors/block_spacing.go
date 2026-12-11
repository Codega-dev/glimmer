package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// documentBodyRatio is the editor document paragraph's em over the UI Body
// role's em (render.UIEm). Owner decision 2026-11-25: the document paragraph
// is 1.25 × the UI Body em, so reading text sits one step above glanceable
// chrome and follows BaseFontSize with it — 15px at the default base 18
// (Body 12px), 17.8125px at base 22. Headings and code keep their own ratios
// to the paragraph (editorRoleRatio).
const documentBodyRatio = 1.25

// editorDocScale is the factor proportional editor document content is
// rendered at relative to the reference em (render.BaseEm): documentBodyRatio
// × the Body em / the reference em (1.25 × 12/12 at the default). The editor
// multiplies every paragraph's scale by this (paragraphHeaderScale) and the
// gutter matches it, so document text + line numbers are uniformly larger
// than chrome while the caret stays consistent. Both ems are physical, so the
// ratio — and the document's logical size — does not depend on the UI scale.
func editorDocScale() float64 {
	base := render.BaseEm()
	if base <= 0 {
		return 1
	}
	return documentBodyRatio * render.UIEm() / base
}

// themedBlockSpacing returns the active theme's EditorBlockSpacing with
// every zero-valued field replaced by its Material 3 default. The editor only
// reads this struct in the layout pass; per-call resolution avoids
// stashing the resolved values in widget state, so a theme swap takes
// effect on the next layout without explicit invalidation.
//
// Monospace flavors (Go, JSON, plaintext, logs) get a fully-zeroed
// result — code editors layout one line per row with no air between
// lines, the same as every other code editor. Block spacing is a
// rich-text concern.
func themedBlockSpacing(fl Flavor) theme.EditorBlockSpacing {
	if fl != nil && fl.Mode() == ModeMonospace {
		return theme.EditorBlockSpacing{}
	}
	s := theme.Active().Editor.BlockSpacing
	if s.ParagraphMarginBottom == 0 {
		s.ParagraphMarginBottom = 8
	}
	if s.HeadingMarginTop == 0 {
		s.HeadingMarginTop = 20
	}
	if s.HeadingMarginBottom == 0 {
		s.HeadingMarginBottom = 12
	}
	if s.ListMarginTop == 0 {
		s.ListMarginTop = 12
	}
	if s.ListMarginBottom == 0 {
		s.ListMarginBottom = 12
	}
	// ListItemSpacing default is 0 — items stack tight. A zero literal in
	// the theme means the same thing, so we leave it as-is.
	if s.TableMarginTop == 0 {
		s.TableMarginTop = 16
	}
	if s.TableMarginBottom == 0 {
		s.TableMarginBottom = 16
	}
	if s.ImageMarginTop == 0 {
		s.ImageMarginTop = 12
	}
	if s.ImageMarginBottom == 0 {
		s.ImageMarginBottom = 12
	}
	if s.CodeBlockMarginTop == 0 {
		s.CodeBlockMarginTop = 12
	}
	if s.CodeBlockMarginBottom == 0 {
		s.CodeBlockMarginBottom = 12
	}
	if s.ListIndent == 0 {
		s.ListIndent = 24
	}
	s.CodeBlockPadding, s.CodeBlockRadius = themedCodeBlockGeom()
	return s
}

// themedCodeBlockGeom resolves the code-block inner padding and corner
// radius, falling back to the Material 3 defaults when the theme leaves them
// zero (Space(2) padding, Space(1.5) radius). Unlike themedBlockSpacing it does NOT zero out for monospace
// flavors — a code block renders the same chrome wherever it sits.
func themedCodeBlockGeom() (padding, radius int) {
	s := theme.Active().Editor.BlockSpacing
	sp := theme.Active().Tokens.Space
	padding = s.CodeBlockPadding
	if padding == 0 {
		padding = sp(2)
	}
	radius = s.CodeBlockRadius
	if radius == 0 {
		radius = sp(1.5)
	}
	return padding, radius
}

// codeBlockHeaderHeight is the height of the header band a fenced code block
// draws above its text — the strip carrying the language chip. A bare fence
// (empty lang) is header-less and returns 0, so its content geometry is
// unchanged. The band is one monospace line tall plus the block's inner
// padding. codeBlockChrome and codeBlockHeaderH share this so the paint, the
// chrome inset, and the caret math never diverge.
func codeBlockHeaderHeight(lang string) int {
	if lang == "" {
		return 0
	}
	pad, _ := themedCodeBlockGeom()
	return render.MainLineHeightAtScale(1.0) + pad
}

// codeBlockHeaderH is codeBlockHeaderHeight for a node — the form the caret math
// (which has the node in hand) calls.
func codeBlockHeaderH(n *CodeBlockNode) int {
	if n == nil {
		return 0
	}
	return codeBlockHeaderHeight(n.Info())
}

// themedListIndent resolves the per-level list indent step, with the Material 3
// default when unset. Flavor-independent for the same reason as
// themedCodeBlockGeom.
func themedListIndent() int {
	if v := theme.Active().Editor.BlockSpacing.ListIndent; v != 0 {
		return v
	}
	return 24
}

// themedCode resolves the shared code look's fills: the background and border
// both an inline `code` chip and a fenced code block paint, and the language
// label colour of a block's header band. Background falls back to the grey
// SurfaceHighest token, border to OutlineVariant, label to OnSurfaceVariant.
// The glyphs' own face and colour come from the Code role (see code_role.go),
// not from here. Resolved per paint so a theme swap needs no invalidation.
func themedCode() (bg, border, lang color.RGBA) {
	tk := theme.Active().Tokens
	es := theme.Active().Editor
	bg = es.CodeBackground
	if bg.A == 0 {
		bg = tk.SurfaceHighest
	}
	border = es.CodeBorder
	if border.A == 0 {
		border = tk.OutlineVariant
	}
	lang = es.CodeBlockLangLabel
	if lang.A == 0 {
		lang = tk.OnSurfaceVariant
	}
	return bg, border, lang
}

// themedLinkText returns the colour for an inline link. The per-editor
// EditorStyles.LinkText override wins; otherwise it reads the theme-wide
// Tokens.LinkText (which the theme derives from Primary). Both the editor and
// inputs.Link resolve to the same token so links look identical everywhere.
func themedLinkText() color.RGBA {
	es := theme.Active().Editor
	if es.LinkText.A != 0 {
		return es.LinkText
	}
	if lt := theme.Active().Tokens.LinkText; lt.A != 0 {
		return lt
	}
	return theme.Active().Tokens.Primary
}

// themedStrikethroughText returns the colour a struck run paints in, text and
// line alike: EditorStyles.StrikethroughText when set, otherwise the run's own
// colour (def).
func themedStrikethroughText(def color.RGBA) color.RGBA {
	if st := theme.Active().Editor.StrikethroughText; st.A != 0 {
		return st
	}
	return def
}

// blockKind classifies a block for the purposes of inter-block spacing.
// "list" covers all three list flavors (bullet / ordered / checkbox);
// listType then carries the specific kind so adjacent same-type items
// can collapse to ListItemSpacing.
type blockKind int

const (
	blockKindParagraph blockKind = iota
	blockKindHeading
	blockKindList
	blockKindTable
	blockKindImage
	blockKindCode
)

// classifyBlock returns the block's kind plus, for list items, the
// listType attr value. Non-list blocks return listType == "".
func classifyBlock(block Node) (blockKind, string) {
	if _, ok := block.(*CodeBlockNode); ok {
		return blockKindCode, ""
	}
	if _, ok := block.(*ListNode); ok {
		return blockKindList, ""
	}
	if tableEmbedOf(block) != nil {
		return blockKindTable, ""
	}
	if imageEmbedBlock(block) {
		return blockKindImage, ""
	}
	if para, ok := block.(*ParagraphNode); ok {
		if hl, _ := para.Attr("headerLevel").(int); hl > 0 {
			return blockKindHeading, ""
		}
		if lt, _ := para.Attr("listType").(string); lt != "" {
			return blockKindList, lt
		}
		// Markdown checkbox items don't carry a listType attr — the
		// inline checkbox embed is the indicator. Treat any paragraph
		// whose first leaf is a checkbox embed as a list item so the
		// run collapses to ListItemSpacing the same way bullets and
		// ordered items do.
		for _, ch := range para.Children() {
			if eb, ok := ch.(*EmbedNode); ok && eb.Kind() == "checkbox" {
				return blockKindList, "checkbox"
			}
			if ch.IsLeaf() {
				break
			}
		}
	}
	return blockKindParagraph, ""
}

// imageEmbedBlock reports whether block is a paragraph whose sole leaf is
// an image embed — the "image as block" shape produced by markdown's
// image-only line.
func imageEmbedBlock(block Node) bool {
	kids := block.Children()
	if len(kids) != 1 {
		return false
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok {
		return false
	}
	return eb.Kind() == "image"
}

// blockTextRole maps a block to the editor text-style role whose per-role
// SpaceBefore / SpaceAfter the Theme page's font card edits: a heading to its
// H1–H6 variant, a body paragraph or a fenced code block to Paragraph.
// Structural blocks (lists, tables, images) have no font-card role and
// keep the EditorBlockSpacing kind margins. ok is false for those.
func blockTextRole(block Node, kind blockKind) (theme.EditorTextStyleVariant, bool) {
	switch kind {
	case blockKindHeading:
		if p, ok := block.(*ParagraphNode); ok {
			if v, ok := p.headingVariant(); ok {
				return v, true
			}
		}
	case blockKindParagraph:
		return theme.EditorTextStyleParagraph, true
	case blockKindCode:
		return theme.EditorTextStyleParagraph, true
	}
	return 0, false
}

// blockMarginTop / blockMarginBottom return the half-margins that the
// block contributes to its top / bottom edge. The actual gap between two
// adjacent blocks is the CSS-style collapsing maximum. A text-role block's
// per-role SpaceBefore / SpaceAfter (the value its font card edits) wins when
// set; otherwise the EditorBlockSpacing kind default applies.
func blockMarginTop(block Node, kind blockKind, s theme.EditorBlockSpacing) int {
	if v, ok := blockTextRole(block, kind); ok {
		if sb := theme.Active().Tokens.EditorTextStyles[v].SpaceBefore; sb != 0 {
			return sb
		}
	}
	switch kind {
	case blockKindHeading:
		return s.HeadingMarginTop
	case blockKindList:
		return s.ListMarginTop
	case blockKindTable:
		return s.TableMarginTop
	case blockKindImage:
		return s.ImageMarginTop
	case blockKindCode:
		return s.CodeBlockMarginTop
	}
	return s.ParagraphMarginTop
}

func blockMarginBottom(block Node, kind blockKind, s theme.EditorBlockSpacing) int {
	if v, ok := blockTextRole(block, kind); ok {
		if sa := theme.Active().Tokens.EditorTextStyles[v].SpaceAfter; sa != 0 {
			return sa
		}
	}
	switch kind {
	case blockKindHeading:
		return s.HeadingMarginBottom
	case blockKindList:
		return s.ListMarginBottom
	case blockKindTable:
		return s.TableMarginBottom
	case blockKindImage:
		return s.ImageMarginBottom
	case blockKindCode:
		return s.CodeBlockMarginBottom
	}
	return s.ParagraphMarginBottom
}

// interBlockGap returns the y-axis gap to insert between two adjacent
// blocks. Adjacent items of the same list type collapse to the much
// tighter ListItemSpacing so a list reads as one cohesive run rather
// than a stack of independently-margined paragraphs.
func interBlockGap(prev, curr Node, s theme.EditorBlockSpacing) int {
	prevKind, prevList := classifyBlock(prev)
	currKind, currList := classifyBlock(curr)
	if prevKind == blockKindList && currKind == blockKindList && prevList == currList {
		return s.ListItemSpacing
	}
	mb := blockMarginBottom(prev, prevKind, s)
	mt := blockMarginTop(curr, currKind, s)
	if mb > mt {
		return mb
	}
	return mt
}
