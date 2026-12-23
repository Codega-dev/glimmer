package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Dropdown chrome geometry, as multiples of the theme's one spacing unit. These
// were pixel literals (8 / 4 / 16) that happened to equal these multiples at the
// default SpacingBase — so a theme that retuned the grid moved every other gap
// in the app while the dropdown's own padding, gutter and thumb stayed put.
// Resolving them through Space at draw time is what keeps a dropdown spaced like
// the surface it sits on.
const (
	menuPaperPadYUnits     = theme.GapUnitTight // the menu paper's top and bottom pad is the tight step, 4px at base 4, chosen by the owner over MUI's 8; a menu's horizontal item inset is a separate value
	dropdownScrollbarUnits = 1                  // slim gutter track
	dropdownThumbMinUnits  = 4                  // shortest the thumb may shrink to
)

// DropdownPaperPadY is the vertical inset between a dropdown's paper edge and
// its scrollable body region: the body is paper.H - 2*DropdownPaperPadY().
func DropdownPaperPadY() int {
	return theme.Active().Tokens.Space(menuPaperPadYUnits)
}

// dropdownScrollbarW is the width of the slim track painted on the right edge
// of a dropdown paper when its content exceeds the visible body.
func dropdownScrollbarW() int {
	return theme.Active().Tokens.Space(dropdownScrollbarUnits)
}

// MenuSurfaceChrome is the paper every menu-like surface sits on: the dropdown
// and popover papers this file draws, and the MenuBar strip. It is one
// derivation rather than a field on a widget because no single widget owns it —
// DrawDropdownChrome paints it for whatever anchored it. A widget that does own
// its instance (MenuBar) overlays its own Fill on top.
func MenuSurfaceChrome(t theme.Tokens) *render.Style {
	fill := t.SurfaceHigh
	padY := DropdownPaperPadY()
	return &render.Style{
		BackgroundColor: &fill,
		BorderRadius:    theme.RadiusSm,
		Elevation:       3,
		Padding:         render.Box{Top: padY, Bottom: padY},
	}
}

// DrawDropdownChrome paints a floating menu-like paper — every menu, dropdown,
// popover and picker — with its shadow. In dark the shadow is black on
// near-black, so the paper also takes a faint 1px OutlineVariant border, drawn
// by the style; light keeps its shadow alone. MenuSurfaceChrome itself carries
// no border, so the MenuBar strip (not a floating paper) gets none.
//
// radius is the corner radius the caller resolved — the Popover derives it
// from the ANCHOR's shape and size so a control's popup carries the same
// corners as the control (a ComboBox dropdown matches its trigger) rather than
// curving more just because the paper is taller. The style is copied so the
// shared derivation isn't mutated.
func DrawDropdownChrome(screen canvas.Surface, paper render.Rect, radius int) {
	tok := theme.Active().Tokens
	st := *MenuSurfaceChrome(tok)
	st.BorderRadius = radius
	if theme.IsDarkGround(tok) {
		oc := tok.OutlineVariant
		st.BorderColor = &oc
		// conformance:ignore custom-spacing -- the dark paper outline is a 1px hairline by design
		st.BorderWidth = 1
	}
	render.DrawElevationShadowRounded(screen, paper, st.BorderRadius, st.Elevation)
	render.DrawBackgroundBorder(screen, &st, paper)
}

// DrawDropdownScrollbar paints the slim track + thumb on the right edge
// of paper when the body content exceeds the visible region. total is the
// full body height; visH the visible body height; scrollY the current
// offset. Its colours are the ones every scrollbar shares
// (Theme.ScrollbarColors).
func DrawDropdownScrollbar(screen canvas.Surface, paper render.Rect, scrollY, total, visH int) {
	if total <= visH || visH <= 0 {
		return
	}
	tok := theme.Active().Tokens
	track, thumb, _ := theme.Active().ScrollbarColors()
	x := paper.Right() - dropdownScrollbarW()
	trackY := paper.Y + DropdownPaperPadY()
	trackH := visH
	if track.A > 0 {
		screen.FillRect(image.Rect(x, trackY, x+dropdownScrollbarW(), trackY+trackH), track)
	}
	thumbH := trackH * visH / total
	if min := tok.Space(dropdownThumbMinUnits); thumbH < min {
		thumbH = min
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	maxS := total - visH
	thumbY := trackY
	if maxS > 0 {
		thumbY += (trackH - thumbH) * scrollY / maxS
	}
	thumbRect := render.Rect{X: x, Y: thumbY, W: dropdownScrollbarW(), H: thumbH}
	render.DrawRoundedFilled(screen, thumbRect, theme.ScrollbarThumbRadius(thumbRect.W, thumbRect.H), thumb)
}

// DrawHoverOverlay blits an Material 3 hover state-layer over rect on dst. The
// overlay is (Surface, OnSurface) blended at render.StateHoverOpacity — the
// standard Material 3 "row under the cursor" highlight used by Menu, ComboBox,
// Autocomplete, ListView, Tree, Accordion, etc. Callers stop
// hand-rolling render.ApplyStateLayer + ebitenutil.DrawRect for the common case.
func DrawHoverOverlay(dst canvas.Surface, rect render.Rect) {
	drawStateOverlay(dst, rect, render.StateHoverOpacity)
}

func drawStateOverlay(dst canvas.Surface, rect render.Rect, opacity float64) {
	tok := theme.Active().Tokens
	overlay := render.ApplyStateLayer(tok.SurfaceDim, tok.OnSurface, opacity)
	dst.FillRect(image.Rect(rect.X, rect.Y, rect.X+rect.W, rect.Y+rect.H), overlay)
}
