package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Icon-button helpers on Button. An icon button is a plain Button styled by the
// circular, transparent ButtonIcon variant with an icon and no text — Button's
// Icon variant is the one icon-button type and render path. Build one with
//
//	b := NewButton(id, "")
//	b.SetVariant(theme.ButtonIcon)
//	b.SetStartIcon(theme.IconDelete)
//
// The ButtonIcon variant is Material 3's Standard icon button (transparent circular
// state layer); density (Size) scales the glyph + container, and the methods
// below tune the glyph size and the flat-hover treatment.

// IsIconOnly reports whether this Button renders as an icon button (the
// circular ButtonIcon variant).
func (b *Button) IsIconOnly() bool { return b.isIconVariant() }

// SetIconName swaps the rendered icon and re-resolves it through the active
// theme at the variant's glyph size. Use when the underlying action changes
// (e.g. play becomes pause). On a button with a text it is SetStartIcon.
// An empty name ("") removes the icon for every variant.
func (b *Button) SetIconName(name string) {
	if !b.isIconVariant() {
		b.SetStartIcon(name)
		return
	}
	if name == "" {
		b.Label.Icon = nil
	}
	b.Label.IconName = name
	// The rasterised glyph is a white mask; without IconTint it paints white
	// instead of following the button's resolved text colour. Mirror
	// SetStartIcon/SetEndIcon so an icon-only button tints like a labelled one.
	b.Label.IconTint = true
	b.applyIconVariantSizing()
	b.Repaint()
}

// SetIconSize overrides the rendered glyph size of an icon button; the square
// hit target (glyph + 2*pad) follows. Pass 0 to fall back to the variant's
// density-derived size.
func (b *Button) SetIconSize(px int) {
	b.IconSize = px
	b.applyIconVariantSizing()
	b.Repaint()
}

// setIconPad overrides the per-side padding of an icon button (the Close
// variant ignores it); the square hit target (glyph + 2*pad) follows.
func (b *Button) setIconPad(px int) {
	b.iconPad = px
	b.applyIconVariantSizing()
	b.Repaint()
}

// SetFlat enables (or disables) the flat-tint hover treatment on an icon
// button: no state-layer rect, just an icon-colour shift across rest / hover
// / press. Installs per-state Style overrides so the visual-state pipeline
// keeps choosing the right style per frame.
func (b *Button) SetFlat(flat bool) {
	b.Flat = flat
	if !flat {
		b.NormalStyle = nil
		b.HoverStyle = nil
		b.PressStyle = nil
		b.DisabledStyle = nil
		b.rebuildResolvedStyles()
		b.applyVisualState()
		return
	}
	tok := theme.Active().Tokens
	transparent := func(text color.RGBA) *render.Style {
		t := text
		return &render.Style{BackgroundColor: &color.RGBA{}, TextColor: &t}
	}
	b.NormalStyle = transparent(tok.OnSurfaceVariant)
	b.HoverStyle = transparent(tok.OnSurface)
	b.PressStyle = transparent(tok.Primary)
	b.DisabledStyle = transparent(render.DisabledContent(tok.OnSurface))
	b.rebuildResolvedStyles()
	b.applyVisualState()
}

// SetFlatTint makes this icon button flat (no state-layer rect, just an
// icon-colour shift across rest / hover / press) tinted to a caller-supplied
// base colour rather than the token defaults SetFlat reads. A host that paints
// an icon button over its own coloured surface — a Notice's action and close ✕
// that must follow the severity accent on its tinted banner — sets
// the resting glyph colour here; hover and press are luminance-aware shifts of
// it and disabled desaturates. Implies Flat. Setting the tint it already has
// does nothing, so a host may call it on every draw.
func (b *Button) SetFlatTint(base color.RGBA) {
	if b.Flat && isFlatTint(b.NormalStyle, base) && isFlatTint(b.HoverStyle, render.HoverColor(base)) &&
		isFlatTint(b.PressStyle, render.PressedColor(base)) && isFlatTint(b.DisabledStyle, render.DisabledContent(base)) {
		return
	}
	b.Flat = true
	transparent := func(text color.RGBA) *render.Style {
		t := text
		return &render.Style{BackgroundColor: &color.RGBA{}, TextColor: &t}
	}
	b.NormalStyle = transparent(base)
	b.HoverStyle = transparent(render.HoverColor(base))
	b.PressStyle = transparent(render.PressedColor(base))
	b.DisabledStyle = transparent(render.DisabledContent(base))
	b.rebuildResolvedStyles()
	b.applyVisualState()
}

// isFlatTint reports whether st is the style SetFlatTint installs for text.
func isFlatTint(st *render.Style, text color.RGBA) bool {
	return st != nil && st.BackgroundColor != nil && *st.BackgroundColor == (color.RGBA{}) &&
		st.TextColor != nil && *st.TextColor == text
}
