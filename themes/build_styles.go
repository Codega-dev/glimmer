package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// buildEditorStyles assembles the editor style table from tokens.
func buildEditorStyles(t theme.Tokens) theme.EditorStyles {
	return theme.EditorStyles{
		Gutter: &render.Style{
			BackgroundColor: rgba(t.Surface),
			Padding:         render.Box{Left: t.Space(1), Top: 0, Right: t.Space(1), Bottom: 0},
		},
		LineNumber: &render.Style{TextColor: rgba(t.OnSurfaceVariant)},
		// Accent caret (matches the redesign mock). Shared across every
		// editor flavor — code and plaintext editors get it too.
		Caret: t.Primary,
		// Text-field selection background: Primary at ~40% alpha —
		// matches MUI's `::selection { background: alpha(primary, 0.4) }`
		// default. The previous 0x33 (~20%) washed out against the
		// dialog surface and read as "no highlight". Read distinctly
		// on Surface / Surface Dim in both light and dark themes.
		Selection: render.WithAlpha(t.Primary, 0x66),

		Placeholder: t.OnSurfaceVariant,

		GutterBackground: t.Surface,
		GutterText:       t.OnSurfaceVariant,
		GutterActiveText: t.OnSurface,

		HoverPopupSurface: t.SurfaceHighest,
		HoverPopupBorder:  t.OutlineVariant,
		HoverPopupText:    t.OnSurface,

		CompletionSurface:   t.SurfaceHighest,
		CompletionBorder:    t.OutlineVariant,
		CompletionHighlight: render.ApplyStateLayer(t.SurfaceHighest, t.OnSurface, render.StateSelectedOpacity),
		CompletionLabel:     t.OnSurface,
		CompletionDetail:    t.OnSurfaceVariant,

		FindMatch: render.WithAlpha(t.Warning, 0x55),

		CodeBlockLangLabel: t.OnSurfaceVariant,

		// Accent left-rule for blockquotes (editor redesign). Themes that
		// leave this zero fall back to OutlineVariant.
		BlockquoteBar: t.Primary,

		DiagError:   t.Error,
		DiagWarning: t.Warning,
		DiagInfo:    color.RGBA{R: 0x4f, G: 0x9b, B: 0xe6, A: 0xff},
		DiagHint:    t.OnSurfaceVariant,

		RemoteUsernameBG: t.SurfaceHigh,
		RemoteUsernameFG: t.OnSurface,

		// Six-author palette spread across warm/cool/neutral hues so any
		// pair contrasts against each other. Picked to read on both light
		// and dark surfaces.
		RemoteCursorPalette: []color.RGBA{
			{R: 0xe6, G: 0x6e, B: 0x6e, A: 0xff},
			{R: 0x6e, G: 0xb6, B: 0xe6, A: 0xff},
			{R: 0x6e, G: 0xe6, B: 0x9c, A: 0xff},
			{R: 0xe6, G: 0xc0, B: 0x6e, A: 0xff},
			{R: 0xb0, G: 0x6e, B: 0xe6, A: 0xff},
			{R: 0xe6, G: 0x6e, B: 0xc4, A: 0xff},
		},

		// Syntax colors mirror VS Code's Dark+/Light+ Go palettes so code
		// reads with the contrast a developer is used to. Hardcoded
		// rather than tokenized — design-system tokens shift between
		// themes, but syntax-color affordances ("strings are rust",
		// "comments are green") should not. The palette is picked from
		// the background luminance so VS Code Dark+ colors aren't
		// painted onto a light Surface where #d4d4d4 operators would
		// vanish.
		Keyword:     syntaxKeyword(t.SurfaceDim),
		String:      syntaxString(t.SurfaceDim),
		Number:      syntaxNumber(t.SurfaceDim),
		Comment:     syntaxComment(t.SurfaceDim),
		TypeName:    syntaxTypeName(t.SurfaceDim),
		Function:    syntaxFunction(t.SurfaceDim),
		Operator:    syntaxOperator(t.SurfaceDim),
		Punctuation: syntaxPunctuation(t.SurfaceDim),

		// Toolbar sits one elevation step above the edit paper
		// (Surface) so the action bar reads as chrome without a hard
		// border — the redesign mock's surface hierarchy. Divider stays
		// OutlineVariant.
		Toolbar: theme.EditorToolbarStyles{
			Surface:   t.SurfaceHigh,
			Divider:   t.OutlineVariant,
			ButtonGap: t.Space(theme.GapUnitTight), // 4dp, the toolbar item gap: hover pills of adjacent flat buttons stay apart
		},

		// Airier document rhythm from the mock: more space below
		// paragraphs and above headings, a little air between list items,
		// a rounder/roomier code block. Zero-valued fields keep their Material 3
		// defaults (see themedBlockSpacing).
		BlockSpacing: theme.EditorBlockSpacing{
			ParagraphMarginBottom: t.Space(4),     // 16dp
			HeadingMarginTop:      t.Space(6),     // 24dp
			ListItemSpacing:       t.Space(1),     // 4dp
			CodeBlockPadding:      t.Space(4),     // 16dp
			CodeBlockRadius:       theme.RadiusLg, // rounder block (default 6)
		},
	}
}

// buildCalendarStyles assembles the calendar style table from tokens.
func buildCalendarStyles(t theme.Tokens) theme.CalendarStyles {
	return theme.CalendarStyles{
		Surface: &render.Style{
			BackgroundColor: rgba(t.SurfaceLow),
			BorderRadius:    theme.RadiusLg,
		},
		DayCell: &render.Style{
			BackgroundColor: rgba(color.RGBA{A: 0}),
			TextColor:       rgba(t.OnSurface),
		},
		// Selected day fills a circular pill, matching MUI's date-
		// picker selection look. The Calendar widget sizes the
		// highlight to a square so RadiusFull resolves to a true
		// circle (radius = min(W,H)/2 = cellSize/2 - cellPad).
		DaySelected: &render.Style{
			BackgroundColor: rgba(t.Primary),
			TextColor:       rgba(t.OnPrimary),
			BorderRadius:    theme.RadiusFull,
		},
		DayInRange: &render.Style{
			// A faint Primary wash over Surface ties the in-range band to the
			// solid-Primary selected endpoints without a tonal container fill.
			BackgroundColor: rgba(render.ApplyStateLayer(t.Surface, t.Primary, render.StateSelectedOpacity)),
			TextColor:       rgba(t.OnSurface),
			BorderRadius:    0, // contiguous fill across the range
		},
		// DayToday's BorderColor seeds the AA circle ring the
		// Calendar widget draws via render.DrawCircleOutline;
		// the style table doesn't paint a rect for today.
		DayToday: &render.Style{
			BorderColor: rgba(t.Primary),
			TextColor:   rgba(t.Primary),
		},
		DayOutOfMonth: &render.Style{
			BackgroundColor: rgba(color.RGBA{A: 0}),
			// Readable muted tone (same as the weekday header / chevrons) so
			// adjacent-month days recede gently but stay legible — distinct
			// from the fainter disabled tone.
			TextColor: rgba(t.OnSurfaceVariant),
		},
		DayDisabled: &render.Style{
			BackgroundColor: rgba(color.RGBA{A: 0}),
			TextColor:       rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
		},
	}
}

// buildClockStyles assembles the clock style table from tokens.
func buildClockStyles(t theme.Tokens) theme.ClockStyles {
	return theme.ClockStyles{
		Face: &render.Style{
			BackgroundColor: rgba(t.SurfaceHighest),
			BorderRadius:    theme.RadiusFull,
		},
		Tick: &render.Style{
			BackgroundColor: rgba(t.OnSurfaceVariant),
			TextColor:       rgba(t.OnSurface),
		},
		Hand: &render.Style{
			BackgroundColor: rgba(t.Primary),
			TextColor:       rgba(t.OnPrimary),
		},
	}
}
