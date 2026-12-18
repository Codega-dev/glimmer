package themes

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// normalizeTypeTokens installs the type-scale defaults and materializes
// Rem multiples against BaseFontSize.
func normalizeTypeTokens(t theme.Tokens) theme.Tokens {
	// ── TextStyle root ──────────────────────────────────────────────────────
	// The "1 rem" body size; every TextStyle.Rem multiplies it. 18 so the
	// Body role (0.875 rem) is FontSize 16, the 12px em of the default UI
	// face; owner decision 2026-11-25.
	if t.BaseFontSize == 0 {
		t.BaseFontSize = 18
	}
	// ── TextStyle (rem model) ──────────────────────────────────────────────
	// Each role is authored as a Rem multiple of BaseFontSize (body = 1.0), so
	// changing BaseFontSize rescales the whole type scale. Two arrays:
	// UITextStyles (dialogs/forms/UI chrome — Label.Variant) and EditorTextStyles
	// (documents/markdown/code — the editor). Each set* installs defaults only
	// when unset; materialization below resolves Rem → FontSize/LineHeight.

	// ── UI TextStyle (dialogs, forms, buttons, menus) ──────────────────────
	// Sizes below are FontSize text units; the painted em at UI scale 1 is
	// 12 × FontSize / 16 — see docs/kb/text-units.md for the full chain.
	setUIType := func(v theme.UITextStyleVariant, ts theme.TextStyle) {
		if t.UITextStyles[v].Rem == 0 && t.UITextStyles[v].FontSize == 0 {
			t.UITextStyles[v] = ts
		}
	}
	// MUI v2 / Material Design 2 inspired: pragmatic, flat hierarchy
	setUIType(theme.UITextStyleDisplayLarge, theme.TextStyle{Rem: 4.0, Weight: 300})               // FontSize 72 (54px em), light weight — display page hero heading
	setUIType(theme.UITextStyleDisplayMedium, theme.TextStyle{Rem: 3.125, Weight: 300})            // FontSize 56 (42px em), light weight — display page section headings
	setUIType(theme.UITextStyleDisplaySmall, theme.TextStyle{Rem: 2.0, Weight: 500})               // FontSize 36 (27px em), medium weight — big dashboard numbers
	setUIType(theme.UITextStyleHeadline, theme.TextStyle{Rem: 1.5, Weight: 600})                   // FontSize 27 (≈20.25px em), bold — page titles, picker headline
	setUIType(theme.UITextStyleTitle, theme.TextStyle{Rem: 1.125, Weight: 600})                    // FontSize 20 (≈15px em), bold
	setUIType(theme.UITextStyleSubtitle, theme.TextStyle{Rem: 1.0})                                // FontSize 18 (≈13.5px em)
	setUIType(theme.UITextStyleBody, theme.TextStyle{Rem: 0.875})                                  // FontSize 16 (≈12px em)
	setUIType(theme.UITextStyleLabel, theme.TextStyle{Rem: 0.8125})                                // FontSize 15 (≈11.2px em)
	setUIType(theme.UITextStyleCaption, theme.TextStyle{Rem: 0.75})                                // FontSize 14 (≈10.5px em)
	setUIType(theme.UITextStyleButton, theme.TextStyle{Rem: 0.875, Weight: 500})                   // FontSize 16 (≈12px em), medium weight
	setUIType(theme.UITextStyleOverline, theme.TextStyle{Rem: 0.75, Weight: 500, UpperCase: true}) // FontSize 14 (≈10.5px em), medium weight, caps
	setUIType(theme.UITextStylePlaceholder, theme.TextStyle{Rem: 0.875})                           // FontSize 16 (≈12px em), inherited dimming
	setUIType(theme.UITextStyleStrong, theme.TextStyle{Rem: 0.875, Weight: 700})                   // FontSize 16 (≈12px em), bold — emphasised Body-size text

	// ── Editor TextStyle (markdown, documents, code, rich text) ────────────
	setEditorType := func(v theme.EditorTextStyleVariant, ts theme.TextStyle) {
		if t.EditorTextStyles[v].Rem == 0 && t.EditorTextStyles[v].FontSize == 0 {
			t.EditorTextStyles[v] = ts
		}
	}
	// Document-centric hierarchy: H1-H6 for document structure, Serif for headings
	const editorHeadingWeight = 600
	setEditorType(theme.EditorTextStyleH1, theme.TextStyle{Rem: 2.0, Family: render.FamilySerif, Weight: editorHeadingWeight})   // 2.0 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleH2, theme.TextStyle{Rem: 1.75, Family: render.FamilySerif, Weight: editorHeadingWeight})  // 1.75 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleH3, theme.TextStyle{Rem: 1.5, Family: render.FamilySerif, Weight: editorHeadingWeight})   // 1.5 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleH4, theme.TextStyle{Rem: 1.25, Family: render.FamilySerif, Weight: editorHeadingWeight})  // 1.25 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleH5, theme.TextStyle{Rem: 1.125, Family: render.FamilySerif, Weight: editorHeadingWeight}) // 1.125 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleH6, theme.TextStyle{Rem: 1.0, Family: render.FamilySerif, Weight: editorHeadingWeight})   // 1.0 × Paragraph (ratio of Paragraph; editor document scale)
	setEditorType(theme.EditorTextStyleParagraph, theme.TextStyle{Rem: 1.0, LineSpacing: 1.4})                                   // 1.0 × Paragraph — the document scale itself; roomier leading for reading (mock)
	setEditorType(theme.EditorTextStyleCode, theme.TextStyle{Rem: 0.875, Family: render.FamilyMono})                             // 0.875 × Paragraph (ratio of Paragraph; editor document scale), monospace

	// Materialize Rem → FontSize text units against the base. Runs every build so edits to a
	// variant's Rem (or to BaseFontSize) re-resolve. Variants with Rem == 0
	// keep their directly-authored FontSize.
	for v := range t.UITextStyles {
		ts := t.UITextStyles[v]
		if ts.Rem > 0 {
			ts.FontSize = int(math.Round(float64(t.BaseFontSize) * ts.Rem))
			ts.LineHeight = int(math.Round(float64(ts.FontSize) * 1.25))
		} else if ts.FontSize > 0 && ts.LineHeight == 0 {
			ts.LineHeight = ts.FontSize + ts.FontSize/4
		}
		// Per-role text colour defaults to the theme's body colour (OnSurface)
		// when unset, so every UI type-scale role carries an editable colour the
		// Theme page binds to AND renders correctly on any theme (light or dark).
		// Defaulting to opaque black would defeat the OnSurface fallback and
		// paint black on a dark theme. A theme that authored a colour keeps it.
		if ts.Color.A == 0 {
			ts.Color = t.OnSurface
		}
		t.UITextStyles[v] = ts
	}
	for v := range t.EditorTextStyles {
		ts := t.EditorTextStyles[v]
		if ts.Rem > 0 {
			ts.FontSize = int(math.Round(float64(t.BaseFontSize) * ts.Rem))
			ts.LineHeight = int(math.Round(float64(ts.FontSize) * 1.25))
		} else if ts.FontSize > 0 && ts.LineHeight == 0 {
			ts.LineHeight = ts.FontSize + ts.FontSize/4
		}
		// Same per-role colour default as UI styles: the theme body colour
		// (OnSurface) when unset, so every editor type-scale role carries an
		// editable colour that also renders correctly on light or dark themes.
		// A theme that authored a colour keeps it.
		if ts.Color.A == 0 {
			ts.Color = t.OnSurface
		}
		t.EditorTextStyles[v] = ts
	}
	return t
}
