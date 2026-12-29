package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (l *Label) Measure(c render.Constraints) render.Size {
	if l.wrapActive() {
		st := l.themedStyle()
		if len(l.Runs) > 0 {
			lineH, _ := l.wrapLineHeight()
			availW := 0
			if c.MaxW > 0 {
				availW = c.MaxW - st.Padding.Left - st.Padding.Right
			}
			if mx := l.Hints.Max.W; mx > 0 {
				capped := mx - st.Padding.Left - st.Padding.Right
				if availW <= 0 || capped < availW {
					availW = capped
				}
			}
			rls := l.runsLayout(availW)
			maxW := 0
			for _, rl := range rls {
				if rl.Width > maxW {
					maxW = rl.Width
				}
			}
			if maxW == 0 {
				maxW = emptyLabelW
			}
			natural := render.Size{
				W: maxW + st.Padding.Left + st.Padding.Right,
				H: len(rls)*lineH + st.Padding.Top + st.Padding.Bottom,
			}
			return l.ClampToHints(natural, c)
		}
		_, measure, offsets := l.lineMetrics()
		lineH, _ := l.wrapLineHeight()
		availW := 0
		if c.MaxW > 0 {
			availW = c.MaxW - st.Padding.Left - st.Padding.Right
		}
		// Honour an explicit max-width hint when it is tighter than the
		// constraint. A wrapping label inside a flexible parent is often
		// measured with the parent's full width (before a fixed-width sibling
		// narrows it at layout); capping by Hints.Max.W lets the caller pin
		// the wrap width so the measured line count matches what Draw paints.
		if mx := l.Hints.Max.W; mx > 0 {
			capped := mx - st.Padding.Left - st.Padding.Right
			if availW <= 0 || capped < availW {
				availW = capped
			}
		}
		lines, _ := l.wrapLayoutLines(availW, measure, offsets)
		maxW := 0
		for _, ln := range lines {
			if w := measure(ln); w > maxW {
				maxW = w
			}
		}
		if maxW == 0 {
			maxW = emptyLabelW // same placeholder footprint the unwrapped path gives
		}
		natural := render.Size{
			W: maxW + st.Padding.Left + st.Padding.Right,
			H: len(lines)*lineH + st.Padding.Top + st.Padding.Bottom,
		}
		return l.ClampToHints(natural, c)
	}

	// Check if icon will be rendered: explicit Icon or IconName through the
	// theme seam (an unknown name still resolves to the missing-icon glyph,
	// so the slot is reserved exactly as for a known icon).
	hasIcon := l.Icon != nil
	var iconW, iconH int
	if !hasIcon && l.IconName != "" {
		if img := theme.Active().ResolveIcon(l.IconName, l.iconPx()); img != nil {
			hasIcon = true
			iconW = img.Bounds().Dx()
			iconH = img.Bounds().Dy()
		}
	} else if l.Icon != nil {
		iconW = l.Icon.Bounds().Dx()
		iconH = l.Icon.Bounds().Dy()
	}

	// slotW is the empty leading width the text keeps clear of. IconAbove
	// labels ignore it — the slot is an inline-layout reservation.
	slotW := 0
	if !l.IconAbove {
		slotW = l.reservedSlotW()
	}
	displayText := l.displayText()
	// Nothing to show: no text and neither icon slot filled. A trailing icon
	// alone must NOT take this exit — it would report a text-height box and any
	// parent honouring the request would crop the glyph. A reserved leading
	// slot counts as content too, so it measures instead of collapsing.
	if displayText == "" && !hasIcon && slotW == 0 && l.endIconSlot() == 0 {
		st := l.themedStyle()
		h := render.UITextHeight + st.Padding.Top + st.Padding.Bottom
		w := emptyLabelW + st.Padding.Left + st.Padding.Right
		return l.ClampToHints(render.Size{W: w, H: h}, c)
	}
	textH := render.UITextHeight
	textW := render.MeasureUITextWidth(displayText)
	if attr := l.effectiveAttr(); attr != nil {
		ea := render.EnsureAttrDefaults(*attr)
		scale := float64(ea.FontSize) * render.UIScale() / float64(render.BasicTextHeight)
		if scale <= 0 {
			scale = 1
		}
		// Measure in the same proportional face Draw paints with
		// (DrawRichStyledText); the older MeasureTextWidthScaled assumes a fixed
		// monospace cell, which under-measures proportional text — notably the
		// wide uppercase glyphs of a Button-typography chip label — so the widget
		// sizes too narrow and the text eats its trailing padding.
		textW = render.MeasureRichText(displayText, ea)
		textH = int(float64(render.BasicTextHeight) * scale)
		if textH < render.BasicTextHeight {
			textH = render.BasicTextHeight
		}
	}
	h := textH
	st := l.themedStyle()
	w := textW
	if hasIcon {
		if l.IconAbove {
			// Stacked: width = max(icon, text); height = icon + gap + text.
			w = iconW
			if textW > w {
				w = textW
			}
			if textW > 0 {
				h = iconH + l.stackedGap() + textH
			} else {
				h = iconH
			}
		} else {
			if textW > 0 {
				w = iconW + l.iconGap() + textW
			} else {
				w = iconW
			}
			h = max(h, iconH)
		}
	}
	// A label with no icon of its own but a reserved slot lays its text out as
	// if an icon of the slot width came first: the slot plus the usual gap.
	// The slot is empty space, so it never changes the height.
	if !hasIcon && slotW > 0 {
		if textW > 0 {
			w = slotW + l.iconGap() + textW
		} else {
			w = slotW
		}
	}
	// Trailing (end) icon: same resolution rules as the leading icon, past the
	// gap textLayout and TextRect keep clear of it.
	endIconW, endIconH := l.resolveEndIconSize()
	if endIconW > 0 {
		if w > 0 {
			w += l.endIconGap() + endIconW
		} else {
			w = endIconW
		}
		if endIconH > h {
			h = endIconH
		}
	}
	natural := render.Size{W: w + st.Padding.Left + st.Padding.Right, H: h + st.Padding.Top + st.Padding.Bottom}
	return l.ClampToHints(natural, c)
}

// iconPx is the size (px) icons resolve at: IconSize when set, else the 24dp
// Material 3 default.
func (l *Label) iconPx() int {
	if l.IconSize > 0 {
		return l.IconSize
	}
	return theme.Active().Tokens.Space(6)
}

// resolveLeadingIconSize returns the rendered dimensions of the leading
// icon (Icon or IconName resolved via the active theme), or (0, 0) when
// no leading icon is configured.
func (l *Label) resolveLeadingIconSize() (int, int) {
	if l.Icon != nil {
		return l.Icon.Bounds().Dx(), l.Icon.Bounds().Dy()
	}
	if l.IconName != "" {
		if img := theme.Active().ResolveIcon(l.IconName, l.iconPx()); img != nil {
			return img.Bounds().Dx(), img.Bounds().Dy()
		}
	}
	return 0, 0
}

// IconRect returns the absolute screen rect occupied by the leading icon
// (Icon or IconName) for hit-testing — hosts can detect "the click
// landed on the icon, not the text" without hard-coding the Material 3 layout
// math. Empty rect when there is no leading icon. The rect tracks both
// horizontal (inline, leading-edge) and stacked (IconAbove) layouts.
func (l *Label) IconRect() render.Rect {
	iconW, iconH := l.resolveLeadingIconSize()
	if iconW == 0 || iconH == 0 {
		return render.Rect{}
	}
	b := l.Bounds()
	st := l.themedStyle()
	innerH := b.H - st.Padding.Top - st.Padding.Bottom
	if l.IconAbove {
		// Stacked: icon sits centered horizontally at the top of the
		// content block; the content block is vertically centered when
		// the label has slack. Match the same yStart math as
		// drawStackedIconLabel so the rect aligns with where the icon
		// actually paints.
		_, _, contentH := l.stackedMetrics(iconH)
		yStart := b.Y + st.Padding.Top
		if innerH > contentH {
			yStart += (innerH - contentH) / 2
		}
		innerW := b.W - st.Padding.Left - st.Padding.Right
		iconX := b.X + st.Padding.Left + (innerW-iconW)/2
		return render.Rect{X: iconX, Y: yStart, W: iconW, H: iconH}
	}
	// Inline: leading icon at the leading edge, vertically centered when the
	// label has slack. Every term resolves through the helpers Draw paints with
	// — the eroded padding, the shared content height, and the same centring
	// rule — so the rect cannot describe a position nothing painted.
	padTop, padBottom := l.inlinePad(st)
	contentH := l.inlineContentH()
	yOff := 0
	if inner := b.H - padTop - padBottom; inner > contentH {
		yOff = (inner - contentH) / 2
	}
	effSt := *st
	effSt.Padding.Top, effSt.Padding.Bottom = padTop, padBottom
	return render.Rect{
		X: b.X + l.leadingIconX(&effSt, iconW),
		Y: b.Y + padTop + yOff,
		W: iconW,
		H: iconH,
	}
}

// EndIconRect returns the absolute screen rect of the trailing icon
// (EndIcon or EndIconName) for hit-testing. Empty rect when there is no
// trailing icon. Mirrors the right-aligned, vertically-centered layout
// in Draw.
func (l *Label) EndIconRect() render.Rect {
	endIconW, endIconH := l.resolveEndIconSize()
	if endIconW == 0 || endIconH == 0 {
		return render.Rect{}
	}
	b := l.Bounds()
	st := l.themedStyle()
	// Draw paints the trailing glyph with the same eroded padding as the leading
	// one, so the rect resolves its Y the same way.
	padTop, padBottom := l.inlinePad(st)
	yOff := 0
	if innerH := b.H - padTop - padBottom; innerH > endIconH {
		yOff = (innerH - endIconH) / 2
	}
	effSt := *st
	effSt.Padding.Top, effSt.Padding.Bottom = padTop, padBottom
	return render.Rect{
		X: b.Right() - st.Padding.Right - endIconW - l.centreShift(&effSt),
		Y: b.Y + padTop + yOff,
		W: endIconW,
		H: endIconH,
	}
}

// TextRect returns the absolute screen rect of the text region — what's
// left of the bounds (modulo padding) after carving out the leading and
// trailing icon slots. Designers use this to route a click to "edit text"
// when it lands here. Returns the inner padded rect when there are no
// icons at all.
func (l *Label) TextRect() render.Rect {
	b := l.Bounds()
	st := l.themedStyle()
	inner := render.Rect{
		X: b.X + st.Padding.Left,
		Y: b.Y + st.Padding.Top,
		W: b.W - st.Padding.Left - st.Padding.Right,
		H: b.H - st.Padding.Top - st.Padding.Bottom,
	}
	icon := l.IconRect()
	endIcon := l.EndIconRect()
	if l.IconAbove && !icon.IsEmpty() {
		// Stacked: text is the strip below the icon, past the caption gap.
		top := icon.Y + icon.H + l.stackedGap()
		return render.Rect{X: inner.X, Y: top, W: inner.W, H: inner.Bottom() - top}
	}
	x := inner.X
	if !icon.IsEmpty() {
		x = icon.Right() + l.iconGap()
	} else if slotW := l.reservedSlotW(); slotW > 0 && !l.IconAbove {
		x = inner.X + slotW + l.iconGap()
	}
	right := inner.Right()
	if !endIcon.IsEmpty() {
		right = endIcon.X - l.endIconGap()
	}
	if right < x {
		right = x
	}
	return render.Rect{X: x, Y: inner.Y, W: right - x, H: inner.H}
}

// resolveEndIconSize returns the rendered dimensions of the trailing icon,
// or (0, 0) when no end icon is configured.
func (l *Label) resolveEndIconSize() (int, int) {
	if l.EndIcon != nil {
		return l.EndIcon.Bounds().Dx(), l.EndIcon.Bounds().Dy()
	}
	if l.EndIconName != "" {
		if img := theme.Active().ResolveIcon(l.EndIconName, l.iconPx()); img != nil {
			return img.Bounds().Dx(), img.Bounds().Dy()
		}
	}
	return 0, 0
}

// leadingIconIsMask reports whether the leading icon currently drawn came from
// the active theme's IconProvider rather than a caller-supplied image. Provider
// glyphs are white-with-alpha masks by contract, so they must be tinted to the
// text color or they paint invisible on a light surface; IconTint stays the
// opt-in for a caller's own Icon image.
func (l *Label) leadingIconIsMask() bool { return l.Icon == nil && l.IconName != "" }

// endIconIsMask is leadingIconIsMask for the trailing slot.
func (l *Label) endIconIsMask() bool { return l.EndIcon == nil && l.EndIconName != "" }

// resolveEndIcon returns the rasterised trailing icon, or nil when none.
// An unknown EndIconName resolves to the missing-icon glyph through the seam.
func (l *Label) resolveEndIcon() image.Image {
	if l.EndIcon != nil {
		return l.EndIcon
	}
	if l.EndIconName != "" {
		return theme.Active().ResolveIcon(l.EndIconName, l.iconPx())
	}
	return nil
}
func (l *Label) Layout(r render.Rect) {
	l.SetBounds(r)
}
