package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file holds the Navigation look: a navigation list (Material 3
// navigation drawer). Items are destinations, one is the current page; there
// is no outline and no dividers — the current page reads by its pill alone.
// Members paint their own fills (real Buttons, so the Button text style,
// sizes, hover/pressed layers, focus, per-member disable, icons and tooltips
// all keep working); the group paints no frame chrome of its own (the Fill /
// Elevation bar frame still works when set).
//
// Why SoftContainerOpacity: its own doc (render/statelayer.go) defines it as
// the role colour mixed in to make a tinted fill that keeps the saturated role
// colour legible as the label drawn on top, which is exactly a Primary label
// on a Primary pill — the selected destination's ink stays readable on its
// own wash, where a hover-strength layer would be too faint to read as
// "you are here" and a solid fill would flip the ink to OnPrimary.
//
// Why Pill: the Material 3 navigation active indicator is fully rounded, and
// a stadium pill reads as "you are here" rather than as a button, which the
// Soft 8px corners of every Button and Segmented strip would suggest. The
// member's shape role is Pill so its radius is theme.ShapeRadius(render.Pill,
// w, h) — half its height — wherever it paints.

// isNavigation reports whether the group paints the navigation list: items
// are destinations, one is the current page, no outline, no dividers, no
// positional corners.
func (bg *ButtonGroup) isNavigation() bool {
	return bg.Look == ButtonGroupNavigation
}

// applyNavItem restyles btn as a navigation-list destination: explicit
// per-state snapshots with transparent borders (the same transparent-colour
// trick applySwitchSegment documents, so ResolveStyle cannot fall through to
// the variant's border), the Pill shape role, a left-aligned label with the
// icon beside it (never IconAbove), and Material 3 navigation-drawer insets
// (Space(4) start, Space(6) end). Rest is transparent with OnSurfaceVariant
// content; hover/pressed wash OnSurface at the render state-layer opacities;
// checked fills the group's selected role at SoftContainerOpacity with content
// in that role; checked hover/pressed add the state-layer opacity on top
// (translucent colours are never passed through HoverColor/PressedColor).
// Disabled is transparent with dimmed content; a disabled checked item keeps
// the pill at DisabledContainerOpacity. The selected state is marked by the
// pill and the colour change only: no outline, no focus-ring change, no
// divider.
func (bg *ButtonGroup) applyNavItem(btn *Button) {
	tk := theme.Active().Tokens
	clear := color.RGBA{A: 0}
	_, sel := bg.tokenForColor()
	restFg := bg.TextColor.Or(tk.OnSurfaceVariant)
	// Material 3 navigation-drawer item insets, by role: 16dp start, 24dp
	// end, 8dp top and bottom.
	pad := render.Box{
		Left:   tk.Space(theme.InsetUnitLg),
		Top:    tk.Space(theme.InsetUnitSm),
		Right:  tk.Space(theme.InsetUnitXL),
		Bottom: tk.Space(theme.InsetUnitSm),
	}
	transparent := func(bgC, fgC color.RGBA) *render.Style {
		b, f, bo := bgC, fgC, clear
		return &render.Style{BackgroundColor: &b, TextColor: &f, BorderColor: &bo, Padding: pad}
	}
	btn.NormalStyle = transparent(clear, restFg)
	btn.HoverStyle = transparent(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity), restFg)
	btn.PressStyle = transparent(render.WithOpacity(tk.OnSurface, render.StatePressedOpacity), restFg)
	btn.CheckedStyle = transparent(render.WithOpacity(sel, render.SoftContainerOpacity), sel)
	btn.CheckedHoverStyle = transparent(render.WithOpacity(sel, render.SoftContainerOpacity+render.StateHoverOpacity), sel)
	btn.CheckedPressStyle = transparent(render.WithOpacity(sel, render.SoftContainerOpacity+render.StatePressedOpacity), sel)
	if btn.Checked() {
		// A disabled checked item keeps the pill, washed to the inert
		// container tone; an unchecked one stays transparent.
		btn.DisabledStyle = transparent(render.WithOpacity(tk.OnSurface, render.DisabledContainerOpacity), render.WithOpacity(tk.OnSurface, render.DisabledContentOpacity))
	} else {
		btn.DisabledStyle = transparent(clear, render.WithOpacity(tk.OnSurface, render.DisabledContentOpacity))
	}
	// The list owns the whole look: icon beside the label, left-aligned,
	// fully rounded. Pinned corners stay off so the Pill role resolves to
	// half the height at layout time.
	btn.Label.IconAbove = false
	btn.Label.Align = TextAlignLeft
	btn.SetShape(render.Pill)
	btn.pinnedCorners = false
	btn.rebuildResolvedStyles()
	// Disabled bypasses the variant merge (resolveVisualStyle returns
	// DisabledStyle raw), so pin the resolved normal padding onto it like
	// the switch and segmented looks do — here it is already the nav pad,
	// but keep the assignment so a future pad change cannot desync the two.
	if btn.DisabledStyle != nil && btn.rNormal != nil {
		btn.DisabledStyle.Padding = btn.rNormal.Padding
	}
	btn.applyVisualState()
}
