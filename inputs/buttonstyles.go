package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Button / FAB base variant styles, computed from live theme tokens.
//
// These moved out of themes/build.go's per-variant Button/FAB style tables: in
// the unified style-field model a widget owns the appearance it paints (Container
// does the same via containerAppearance), so the theme no longer holds a
// per-variant Button/FAB style table. buttonStylesForVariant / fabStylesForVariant
// are the single source for a variant's base per-state styles; Button then layers
// any per-instance style-field overrides on top (see overlayButtonFields).

// btnBaseRadius is the Material 3 common-button corner (formerly themes' radiusMd). The
// widget re-derives the draw-time radius from its shape role + bounds
// (applyShapeRadius), so this is only the pre-layout seed. iconBtnRadius pins the
// Icon / Nav variants to a full circle. Neither UI-scales (they never did).
const (
	btnBaseRadius = 8
	iconBtnRadius = 999
)

// rgba boxes a color value into the *color.RGBA the render.Style fields want.
func rgba(c color.RGBA) *color.RGBA { return &c }

func btnPad(t theme.Tokens) render.Box {
	return render.Box{
		Left: t.Space(4) + t.Space(2), Top: t.Space(2),
		Right: t.Space(4) + t.Space(2), Bottom: t.Space(2),
	}
}

func btnPadText(t theme.Tokens) render.Box {
	return render.Box{
		Left: t.Space(3), Top: t.Space(2),
		Right: t.Space(3), Bottom: t.Space(2),
	}
}

// scCheckedFill is the neutral on-surface state layer a checked/selected button
// lights (Material 3 segmented-selected look); the checked content stays OnSurface.
func scCheckedFill(t theme.Tokens) color.RGBA {
	return render.ApplyStateLayer(t.Surface, t.OnSurface, render.StateSelectedOpacity)
}

// checkedBtnStyles builds the checked / checkedHover / checkedPressed trio from a
// selected fill; borderW>0 keeps an outlined stroke on the selected pill. The
// caller passes the variant's padding box (btnPad's 24px for the container
// variants, btnPadText's 12px for Text) so the checked trio matches the rest.
func checkedBtnStyles(pad render.Box, containerBg, contentFg color.RGBA, borderW int, borderC color.RGBA) (checked, checkedHover, checkedPressed *render.Style) {
	base := func(bg color.RGBA) *render.Style {
		s := &render.Style{BackgroundColor: rgba(bg), TextColor: rgba(contentFg), Padding: pad, BorderRadius: btnBaseRadius}
		if borderW > 0 {
			s.BorderWidth = borderW
			s.BorderColor = rgba(borderC)
		}
		return s
	}
	return base(containerBg), base(render.HoverColor(containerBg)), base(render.PressedColor(containerBg))
}

// filledBtnStyles is the Filled variant (and the base Elevated builds on): solid
// fill, hover/pressed derived from it via the shared luminance rule, an
// on-surface 16% grey wash for the checked states, and an on-surface 12%
// disabled wash with a 38% label (Material 3).
// buttonStyles is a button's per-state style set. Each pointer may be nil;
// button code falls through to a last-resort default in that case.
//
// It lives here rather than in theme because nothing outside this package
// names it any more: it is the return type of buttonStylesForVariant, which
// derives it from live tokens. The theme-level table it used to be is gone.
type buttonStyles struct {
	Normal         *render.Style
	Hover          *render.Style
	Pressed        *render.Style
	Checked        *render.Style
	CheckedHover   *render.Style
	CheckedPressed *render.Style
	Disabled       *render.Style
}

func filledBtnStyles(t theme.Tokens, bg, fg color.RGBA) buttonStyles {
	pad := btnPad(t)
	// Grey on purpose: a translucent on-surface wash, never a primary tint —
	// a tint would read as enabled.
	soft := render.WithOpacity(t.OnSurface, render.SoftContainerOpacity)
	checked := &render.Style{BackgroundColor: rgba(soft), TextColor: rgba(t.OnSurface), Padding: pad, BorderRadius: btnBaseRadius}
	checkedHover := &render.Style{BackgroundColor: rgba(render.WithOpacity(t.OnSurface, render.SoftContainerOpacity+render.StateHoverOpacity)), TextColor: rgba(t.OnSurface), Padding: pad, BorderRadius: btnBaseRadius}
	checkedPressed := &render.Style{BackgroundColor: rgba(render.WithOpacity(t.OnSurface, render.SoftContainerOpacity+render.StatePressedOpacity)), TextColor: rgba(t.OnSurface), Padding: pad, BorderRadius: btnBaseRadius}
	return buttonStyles{
		Normal:         &render.Style{BackgroundColor: rgba(bg), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Hover:          &render.Style{BackgroundColor: rgba(render.HoverColor(bg)), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Pressed:        &render.Style{BackgroundColor: rgba(render.PressedColor(bg)), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Checked:        checked,
		CheckedHover:   checkedHover,
		CheckedPressed: checkedPressed,
		Disabled: &render.Style{
			// Material 3: an on-surface 12% container wash with a 38% label.
			BackgroundColor: rgba(render.WithOpacity(t.OnSurface, render.DisabledContainerOpacity)),
			TextColor:       rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
			Padding:         pad, BorderRadius: btnBaseRadius,
		},
	}
}

// outlinedRestingWidth is the outlined variant's resting outline: the only
// signal at rest. Checked states are fill-only (the checkedBtnStyles call
// below passes 0), so the two never stack into a double active signal.
const outlinedRestingWidth = 1

func outlinedBtnStyles(t theme.Tokens, fg, borderC color.RGBA) buttonStyles {
	pad := btnPad(t)
	normal := &render.Style{
		BackgroundColor: rgba(color.RGBA{A: 0}),
		TextColor:       rgba(fg), Padding: pad, BorderRadius: btnBaseRadius,
		BorderWidth: outlinedRestingWidth, BorderColor: rgba(borderC),
	}
	hovered := &render.Style{
		BackgroundColor: rgba(render.WithOpacity(fg, render.StateHoverOpacity)),
		TextColor:       rgba(fg), Padding: pad, BorderRadius: btnBaseRadius,
		BorderWidth: outlinedRestingWidth, BorderColor: rgba(borderC),
	}
	pressedS := &render.Style{
		BackgroundColor: rgba(render.WithOpacity(fg, render.StatePressedOpacity)),
		TextColor:       rgba(fg), Padding: pad, BorderRadius: btnBaseRadius,
		BorderWidth: outlinedRestingWidth, BorderColor: rgba(borderC),
	}
	checked, checkedHover, checkedPressed := checkedBtnStyles(btnPad(t), scCheckedFill(t), t.OnSurface, 0, borderC)
	dis := &render.Style{
		BackgroundColor: rgba(color.RGBA{A: 0}),
		TextColor:       rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
		Padding:         pad, BorderRadius: btnBaseRadius,
		BorderWidth: outlinedRestingWidth,
		// Outline at content (0.38) opacity so the disabled outlined button still
		// reads as a control; container (0.12) would compute invisible on Surface.
		BorderColor: rgba(render.WithOpacity(t.Outline, render.DisabledContentOpacity)),
	}
	return buttonStyles{
		Normal: normal, Hover: hovered, Pressed: pressedS,
		Checked: checked, CheckedHover: checkedHover, CheckedPressed: checkedPressed,
		Disabled: dis,
	}
}

func textBtnStyles(t theme.Tokens, fg color.RGBA) buttonStyles {
	// Text buttons pad 12px (Space(3)) on each side — the Material 3 text-button
	// padding — not the 24px container padding of Filled and Outlined.
	pad := btnPadText(t)
	checked, checkedHover, checkedPressed := checkedBtnStyles(pad, scCheckedFill(t), t.OnSurface, 0, color.RGBA{})
	return buttonStyles{
		Normal:         &render.Style{BackgroundColor: rgba(color.RGBA{A: 0}), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Hover:          &render.Style{BackgroundColor: rgba(render.WithOpacity(fg, render.StateHoverOpacity)), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Pressed:        &render.Style{BackgroundColor: rgba(render.WithOpacity(fg, render.StatePressedOpacity)), TextColor: rgba(fg), Padding: pad, BorderRadius: btnBaseRadius},
		Checked:        checked,
		CheckedHover:   checkedHover,
		CheckedPressed: checkedPressed,
		Disabled: &render.Style{
			BackgroundColor: rgba(color.RGBA{A: 0}),
			TextColor:       rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
			Padding:         pad, BorderRadius: btnBaseRadius,
		},
	}
}

// transparentTextStyles is the rectangular transparent-strip button shared by
// the Tab and Step variants: the strip shows the Material 3 on-surface 8%
// hover layer over the whole cell in Hover (and CheckedHover), and only the
// text colour changes otherwise (inactive → hover → primary). TabView draws
// the 3dp active underline, and the stepper rail its state dot and
// step-state TextColor overrides, separately from this base.
func transparentTextStyles(t theme.Tokens, primary, inactive, onSurface color.RGBA) buttonStyles {
	pad := btnPadText(t)
	tr := func() *color.RGBA { return rgba(color.RGBA{A: 0}) }
	hoverLayer := func() *color.RGBA { return rgba(render.WithOpacity(onSurface, render.StateHoverOpacity)) }
	return buttonStyles{
		Normal:         &render.Style{BackgroundColor: tr(), TextColor: rgba(inactive), Padding: pad},
		Hover:          &render.Style{BackgroundColor: hoverLayer(), TextColor: rgba(onSurface), Padding: pad},
		Pressed:        &render.Style{BackgroundColor: tr(), TextColor: rgba(primary), Padding: pad},
		Checked:        &render.Style{BackgroundColor: tr(), TextColor: rgba(primary), Padding: pad},
		CheckedHover:   &render.Style{BackgroundColor: hoverLayer(), TextColor: rgba(primary), Padding: pad},
		CheckedPressed: &render.Style{BackgroundColor: tr(), TextColor: rgba(primary), Padding: pad},
		Disabled:       &render.Style{BackgroundColor: tr(), TextColor: rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)), Padding: pad},
	}
}

// elevatedBtnStyles is Filled plus an Material 3 elevation halo (resting 2, hover 3).
// Its pressed fill uses DeepPressedColor: SurfaceLow sits near a luminance
// extreme, where PressedColor has no room to move.
func elevatedBtnStyles(t theme.Tokens, bg, fg color.RGBA) buttonStyles {
	bs := filledBtnStyles(t, bg, fg)
	if bs.Pressed != nil {
		bs.Pressed.BackgroundColor = rgba(render.DeepPressedColor(bg))
	}
	for _, s := range []*render.Style{bs.Normal, bs.Hover, bs.Pressed, bs.Checked, bs.CheckedHover, bs.CheckedPressed} {
		if s != nil {
			s.Elevation = 2
		}
	}
	if bs.Hover != nil {
		bs.Hover.Elevation = 3
	}
	if bs.CheckedHover != nil {
		bs.CheckedHover.Elevation = 3
	}
	return bs
}

// circleBtnStyles is the shared chrome for the Icon, Close, and Nav variants:
// a transparent, circular (full-radius) target with symmetric Space(2)
// padding, rendered through the normal Button/Label path. Checked lights the
// neutral selected pill. Icon and Close render this unmodified — Close pins
// its own dense geometry (iconVariantMetrics) and glyph size elsewhere; Nav
// additionally overlays StackedLabelColor since its label sits on the bare
// rail rather than inside the pill.
func circleBtnStyles(t theme.Tokens) buttonStyles {
	pad := render.Box{Left: t.Space(2), Top: t.Space(2), Right: t.Space(2), Bottom: t.Space(2)}
	circle := func(bg, fg color.RGBA) *render.Style {
		return &render.Style{
			BackgroundColor: rgba(bg), TextColor: rgba(fg),
			BorderRadius: iconBtnRadius, Padding: pad,
		}
	}
	fg := t.OnSurfaceVariant
	sc, onSC := scCheckedFill(t), t.OnSurface
	return buttonStyles{
		Normal:         circle(color.RGBA{A: 0}, fg),
		Hover:          circle(render.WithOpacity(fg, render.StateHoverOpacity), fg),
		Pressed:        circle(render.WithOpacity(fg, render.StatePressedOpacity), fg),
		Checked:        circle(sc, onSC),
		CheckedHover:   circle(render.HoverColor(sc), onSC),
		CheckedPressed: circle(render.PressedColor(sc), onSC),
		Disabled:       circle(color.RGBA{A: 0}, render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
	}
}

// navBtnStyles is the ButtonNav variant — the Material 3 navigation-rail cell: transparent
// at rest with an OnSurfaceVariant icon+label, a neutral selected pill behind the
// whole (icon-above) cell, and a full-strength OnSurface label on the selected cell.
func navBtnStyles(t theme.Tokens) buttonStyles {
	bs := circleBtnStyles(t)
	// The label sits on the bare rail, not inside the pill: selected label reads
	// full-strength OnSurface, unselected the muted OnSurfaceVariant.
	onRailSel, onRailUnsel := rgba(t.OnSurface), rgba(t.OnSurfaceVariant)
	bs.Normal.StackedLabelColor = onRailUnsel
	bs.Hover.StackedLabelColor = onRailUnsel
	bs.Pressed.StackedLabelColor = onRailUnsel
	bs.Checked.StackedLabelColor = onRailSel
	bs.CheckedHover.StackedLabelColor = onRailSel
	bs.CheckedPressed.StackedLabelColor = onRailSel
	return bs
}

// buttonStylesForVariant returns the base per-state ButtonStyles for a variant,
// computed from live tokens. Replaces buttonStylesForVariant (the deleted
// per-variant theme table).
func buttonStylesForVariant(t theme.Tokens, v theme.ButtonVariant) buttonStyles {
	switch v {
	case theme.ButtonOutlined:
		return outlinedBtnStyles(t, t.Primary, t.Outline)
	case theme.ButtonElevated:
		return elevatedBtnStyles(t, t.SurfaceLow, t.Primary)
	case theme.ButtonText:
		return textBtnStyles(t, t.Primary)
	case theme.ButtonTab:
		return transparentTextStyles(t, t.Primary, t.OnSurfaceVariant, t.OnSurface)
	case theme.ButtonStep:
		return transparentTextStyles(t, t.Primary, t.OnSurfaceVariant, t.OnSurface)
	case theme.ButtonIcon:
		return circleBtnStyles(t)
	case theme.ButtonNav:
		return navBtnStyles(t)
	case theme.ButtonClose:
		return circleBtnStyles(t)
	default: // ButtonFilled
		return filledBtnStyles(t, t.Primary, t.OnPrimary)
	}
}

// fabStyleStyles carries colours + elevation only; the FAB widget applies the
// correct border radius per size/Extended state. Material 3 FAB elevation: 3 / 4 / 3.
func fabStyleStyles(t theme.Tokens, bg, fg color.RGBA) buttonStyles {
	dis := &render.Style{
		BackgroundColor: rgba(render.WithOpacity(t.OnSurface, render.DisabledContainerOpacity)),
		TextColor:       rgba(render.WithOpacity(t.OnSurface, render.DisabledContentOpacity)),
		Elevation:       0,
	}
	return buttonStyles{
		Normal:   &render.Style{BackgroundColor: rgba(bg), TextColor: rgba(fg), Elevation: 3},
		Hover:    &render.Style{BackgroundColor: rgba(render.HoverColor(bg)), TextColor: rgba(fg), Elevation: 4},
		Pressed:  &render.Style{BackgroundColor: rgba(render.PressedColor(bg)), TextColor: rgba(fg), Elevation: 3},
		Disabled: dis,
	}
}

// fabStylesForVariant returns the base ButtonStyles for a FAB colour variant.
// Replaces theme.FABStylesForVariant (the deleted per-variant theme table).
func fabStylesForVariant(t theme.Tokens, v theme.FABVariant) buttonStyles {
	switch v {
	case theme.FABPrimary:
		return fabStyleStyles(t, t.Primary, t.OnPrimary)
	default: // FABSurface
		return fabStyleStyles(t, t.SurfaceHigh, t.Primary)
	}
}
