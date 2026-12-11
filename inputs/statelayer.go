package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// Material 3 state-layer opacities. The canonical definitions now live in render (so
// theme can reference them without importing display); these aliases preserve
// the long-standing * call sites.
const (
	StateHoverOpacity    = render.StateHoverOpacity
	StateFocusOpacity    = render.StateFocusOpacity
	StatePressedOpacity  = render.StatePressedOpacity
	StateDraggedOpacity  = render.StateDraggedOpacity
	StateSelectedOpacity = render.StateSelectedOpacity

	DisabledContentOpacity   = render.DisabledContentOpacity
	DisabledContainerOpacity = render.DisabledContainerOpacity

	SoftContainerOpacity = render.SoftContainerOpacity
)

// ApplyStateLayer blends a state-layer of colour on over base at opacity.
// Thin wrapper over render.ApplyStateLayer (see there for the Material 3 formula).
func ApplyStateLayer(base, on color.RGBA, opacity float64) color.RGBA {
	return render.ApplyStateLayer(base, on, opacity)
}

// WithOpacity returns c with its alpha channel scaled by opacity. Thin wrapper
// over render.WithOpacity.
func WithOpacity(c color.RGBA, opacity float64) color.RGBA {
	return render.WithOpacity(c, opacity)
}

// HoverColor / PressedColor / DisabledFill / DisabledContent re-export the
// single interaction-state rule from render (see render/statelayer.go) so
// widget code that already imports display can pull the same derivation the
// theme builder uses, instead of hand-rolling a state layer.
func HoverColor(base color.RGBA) color.RGBA    { return render.HoverColor(base) }
func PressedColor(base color.RGBA) color.RGBA  { return render.PressedColor(base) }
func DisabledFill(base color.RGBA) color.RGBA  { return render.DisabledFill(base) }
func DisabledContent(on color.RGBA) color.RGBA { return render.DisabledContent(on) }
