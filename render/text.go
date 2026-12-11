package render

import "image/color"

// TextAttr describes per-run rich text formatting. Used by editor flavors
// (richtext, markdown) and by Label.TextAttr for one-off styled labels.
//
// Proportional selects the font family DrawRichStyledText renders with:
// false (the zero value) keeps the monospace code face — every existing
// caller is unaffected; true uses the proportional UI face for prose
// flavors. It is a per-run flag because an inline `code` span stays
// monospace even inside proportional markdown.
//
// Bg, when non-nil, paints an explicit background behind the run and takes
// precedence over the BgColorKey palette. Callers above the theme layer
// (the editor) use it to draw a theme-derived inline-code chip rather than
// a fixed color key.
type TextAttr struct {
	Bold      bool
	Italic    bool
	Underline bool
	// Strikethrough draws a horizontal line through the run's x-height. Span
	// decoration (markdown ~~del~~, the Theme page's Strikethrough preview), not
	// a typographic-role property — like Underline it lives on the run, not the
	// theme TextStyle.
	Strikethrough bool
	Proportional  bool
	ColorKey      string
	BgColorKey    string
	Bg            color.Color
	// FontSize is the run's size in text units: basicTextHeightLogical units
	// (the monospace reference line height — 16 with the bundled face) paint
	// a baseEmLogicalPx (12px) em at UI scale 1, via emForHeight. EmPx, when
	// > 0, overrides it with an exact pixel em.
	FontSize int
	// Family selects the typeface when Proportional is true (Sans default,
	// Serif for headings). Ignored for monospace (Proportional false).
	Family Family
	// Weight is the variable-font wght axis value (100–900). 0 means derive
	// from Bold (700) / regular (400). A theme sets this per typographic role.
	Weight int
	// FontFamily, when non-empty, selects a custom typeface by family name
	// (e.g. "Inter", "Roboto Flex"). Resolved at paint time via
	// CustomFaceResolver (a canvas.FaceSpec carrying family, size,
	// weight, and slant); falls back to the bundled Family face when the
	// resolver is nil or the family is not registered. Italic resolves
	// from a real slanted cut when registered, else from oblique
	// synthesis where permitted — either way the marks survive.
	FontFamily string
	// EmPx, when > 0, sets the exact em size in pixels, bypassing the
	// FontSize→em conversion (which rounds FontSize to an int and so can't
	// represent a fractional scale like the editor's 15/12 document scale).
	// The editor sets it so paint and measurement use the identical em and
	// inline runs stay pixel-aligned. FontSize is the fallback.
	EmPx float64
}
