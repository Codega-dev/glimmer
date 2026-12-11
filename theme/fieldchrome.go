package theme

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// FieldPadding is the content inset of an outlined field: a wider horizontal
// gutter than vertical, so the value text clears the border without the row
// growing taller than the 40dp control height.
func FieldPadding(t Tokens) render.Box {
	return render.Box{
		Left: t.Space(InsetUnitLg), Top: t.Space(InsetUnitMd),
		Right: t.Space(InsetUnitLg), Bottom: t.Space(InsetUnitMd),
	}
}

// EditorPadding is a document editor's inset: the field padding on every side,
// times four, so prose has comfortable page margins. It scales FieldPadding
// rather than being its own value, so an editor dropped in a form still lines
// up with the fields around it when the grid changes. Applied to every editor
// state so toggling edit / view / focus never reflows the text.
func EditorPadding(t Tokens) render.Box {
	p := FieldPadding(t)
	return render.Box{Left: p.Left * 4, Top: p.Top * 4, Right: p.Right * 4, Bottom: p.Bottom * 4}
}

// OutlinedField is the resting chrome of an outlined text-entry field: a
// transparent body, on-surface text, the standard field padding, and a border
// whose colour and width carry the interaction state (1dp at rest, 2dp when
// focused or open).
//
// The body is transparent so the field shows the surface it sits on; only the
// outline marks the field. A ground-coloured body read as a grey slot on a
// lighter card. Disabled stays transparent too: the 38% border and text carry
// "disabled".
//
// TextInput, ComboBox, RichText and Editor all paint this same shape. It lives
// here, as one function of the tokens, rather than as four copies of this
// expression in the per-widget style tables in themes/build.go — one function
// means one edit retunes every field.
func OutlinedField(t Tokens, borderC color.RGBA, borderW int) *render.Style {
	fill, text, border := color.RGBA{}, t.OnSurface, borderC
	return &render.Style{
		BackgroundColor: &fill,
		TextColor:       &text,
		Padding:         FieldPadding(t),
		BorderColor:     &border,
		BorderWidth:     borderW,
		BorderRadius:    RadiusMd,
	}
}

// FilledField is the Material 3 filled field: a tinted container whose TOP corners
// round while the bottom edge stays square to carry the underline indicator.
// The caller stamps that underline into BorderColor / BorderWidth.
func FilledField(t Tokens, fill color.RGBA) *render.Style {
	bg, text := fill, t.OnSurface
	// Horizontal insets only: vertical padding is stamped per Size by the
	// field's own geometry (inputs.fieldBoxGeom), not by the theme.
	return &render.Style{
		BackgroundColor: &bg,
		TextColor:       &text,
		Padding:         render.Box{Left: t.Space(InsetUnitLg), Right: t.Space(InsetUnitLg)},
		BorderRadiusTL:  RadiusMd,
		BorderRadiusTR:  RadiusMd,
	}
}

// BareFieldPadding is the inset of a spreadsheet-style cell: half a grid unit,
// so the text sits as flush to the cell border as a spreadsheet's does. Any
// more and a focused outline reads as a padded form field rather than a cell.
func BareFieldPadding(t Tokens) render.Box {
	return render.Box{
		Left: t.Space(0.5), Top: t.Space(0.5),
		Right: t.Space(0.5), Bottom: t.Space(0.5),
	}
}

// BareField is the spreadsheet cell: no chrome at rest, and a square-cornered
// ring when the caller passes a width, so the active cell pops like a
// spreadsheet selection.
func BareField(t Tokens, borderC color.RGBA, borderW int) *render.Style {
	bg, text, border := color.RGBA{}, t.OnSurface, borderC
	return &render.Style{
		BackgroundColor: &bg,
		TextColor:       &text,
		Padding:         BareFieldPadding(t),
		BorderColor:     &border,
		BorderWidth:     borderW,
		BorderRadius:    0,
	}
}
