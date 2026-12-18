package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (l *Label) Draw(s canvas.Surface) {
	l.syncLinkRuns()
	// Resolve icon: explicit Icon takes precedence, then IconName via the
	// theme seam (an unknown name draws the missing-icon glyph in the slot).
	resolvedIcon := l.Icon
	if resolvedIcon == nil && l.IconName != "" {
		resolvedIcon = theme.Active().ResolveIcon(l.IconName, l.iconPx())
	}

	currentAttrPtr := l.effectiveAttr()
	currentHasAttr := currentAttrPtr != nil
	attrChanged := currentHasAttr != l.hadRenderedAttr
	if currentHasAttr {
		currentAttr := render.EnsureAttrDefaults(*currentAttrPtr)
		if !attrChanged && currentAttr != l.lastRenderedAttr {
			attrChanged = true
		}
		if attrChanged {
			l.lastRenderedAttr = currentAttr
		}
	}
	displayText := l.displayText()
	if l.lastRenderedText != displayText || l.lastRenderedIcon != resolvedIcon || attrChanged {
		l.lastRenderedText = displayText
		l.lastRenderedIcon = resolvedIcon
		l.hadRenderedAttr = currentHasAttr
		l.Repaint()
	}
	st := l.themedStyle()
	l.DrawCachedSelf(s, func(layer canvas.Surface) {
		if l.IconAbove && (l.Icon != nil || l.IconName != "") {
			// Stacked nav-cell layout: the background is the Material 3 active-indicator
			// pill behind the icon, not a full-bounds fill. A transparent style
			// background (the unselected destination) paints nothing; a checked
			// style's SecondaryContainer paints the selection pill. This is how a
			// Checkable icon-above Button lights up like a nav-rail destination
			// without a parent painting the pill for it.
			if st.BackgroundColor != nil && st.BackgroundColor.A > 0 {
				if pill := l.indicatorPillRect(st); !pill.IsEmpty() {
					render.DrawRoundedFilled(layer, pill, pill.H/2, *st.BackgroundColor)
				}
			}
		} else {
			render.DrawBackgroundBorder(layer, st, render.Rect{X: 0, Y: 0, W: l.Bounds().W, H: l.Bounds().H})
		}

		if l.wrapActive() {
			l.drawWrapped(layer, st)
			return
		}

		if l.IconAbove && resolvedIcon != nil {
			l.drawStackedIconLabel(layer, st, resolvedIcon)
			return
		}

		// When the layout shrinks our bounds below natural, erode top/
		// bottom padding before clipping the text. Clone the style locally
		// so the shared/themed style isn't mutated.
		iconHForLayout := 0
		iconYOffset := 0
		if resolvedIcon != nil {
			iconHForLayout = resolvedIcon.Bounds().Dy()
		}
		textH, baseline := l.inlineTextMetrics()
		contentH := l.inlineContentH()
		effSt := *st
		effSt.Padding.Top, effSt.Padding.Bottom = l.inlinePad(st)
		st = &effSt

		x := st.Padding.Left
		if resolvedIcon != nil {
			x = l.leadingIconX(st, resolvedIcon.Bounds().Dx())
		}
		y := st.Padding.Top + baseline
		// When the bounds are taller than the rendered content (icon + text),
		// center the vertical layout: center the icon (inlineIconYOffset) and
		// shift the text baseline by the same slack so it sits on the icon's
		// vertical center. Without this, an icon-label cell in a 40dp row paints
		// both from the top, leaving the text floating above the icon center.
		boundsH := l.Bounds().H - st.Padding.Top - st.Padding.Bottom
		if resolvedIcon != nil {
			iconYOffset = inlineIconYOffset(boundsH, iconHForLayout, contentH)
		}
		if boundsH > contentH && contentH > 0 {
			y += (boundsH - contentH) / 2
		}
		// A Label's text line does not depend on whether it has an inline
		// icon: when the icon is taller than the text line, the text line is
		// centred within the content box (the icon's height) exactly as the
		// no-icon branch centres it within the bounds slack, using the
		// label's own resolved line height. The icon stays centred on the
		// text line's midpoint through inlineIconYOffset.
		if resolvedIcon != nil && l.displayText() != "" && contentH > textH {
			y += (contentH - textH) / 2
		}
		col := l.resolvedTextColor(st)
		if resolvedIcon != nil {
			ix := x
			iy := st.Padding.Top + iconYOffset
			dst := image.Rect(ix, iy, ix+resolvedIcon.Bounds().Dx(), iy+resolvedIcon.Bounds().Dy())
			if rc, ok := col.(color.RGBA); (l.IconTint || l.leadingIconIsMask()) && ok {
				layer.DrawImageRectTinted(resolvedIcon, dst, render.Opaque(rc))
			} else {
				layer.DrawImageRect(resolvedIcon, dst)
			}
		}
		// textLayout() recomputes the text position independently of x,
		// so the x += update after DrawImage is no longer needed here.
		drawText, textStartX := l.textLayout()
		// TruncateNone is "clip silently" — but the clip belongs at the edge of
		// the TEXT region, not of the bounds. Left to the bounds, an overlong
		// caption runs on into the trailing slot and is only hidden by whatever
		// the glyph happens to paint over; a glyph with transparent interior
		// leaves text showing through it. Scoped to labels that HAVE a trailing
		// icon so the common path keeps drawing straight to the layer.
		textLayer := layer
		if slot := l.endIconSlot(); slot > 0 {
			textLayer = layer.SubSurface(image.Rect(0, 0, l.Bounds().W-st.Padding.Right-slot, l.Bounds().H))
		}
		// Selection highlight — drawn before text so glyphs render on top.
		// Works for the standard UI face and for a text style variant (a
		// uniform TextAttr): drawSelectionHighlight measures in whichever face
		// the glyphs are drawn. Only the stacked-icon (IconAbove) layout is
		// excluded — its non-uniform geometry makes the rect unreliable.
		if l.Selectable && !l.editing && !l.IconAbove {
			if a, b := l.selectionRange(); a < b {
				l.drawSelectionHighlight(textLayer, st, drawText, textStartX, a, b)
			}
		}
		if attr := l.effectiveAttr(); attr != nil {
			render.DrawRichStyledText(textLayer, drawText, textStartX, y, col, render.EnsureAttrDefaults(*attr))
		} else {
			render.DrawUIText(textLayer, drawText, textStartX, y, col)
		}
		if l.editing {
			l.drawCaret(textLayer, textStartX, l.Bounds().W-st.Padding.Right, y, col)
		}
		// Trailing icon: paint right after the text (or right after the
		// leading icon if Text is empty). Right-align inside the inner
		// content rect so the icon stays at the right edge of the
		// padding box. Vertically centered the same way as the leading
		// icon when bounds are taller than its natural height.
		if endIcon := l.resolveEndIcon(); endIcon != nil {
			endX := l.Bounds().W - st.Padding.Right - endIcon.Bounds().Dx() - l.centreShift(st)
			endY := st.Padding.Top
			endH := endIcon.Bounds().Dy()
			if boundsH > endH {
				endY += (boundsH - endH) / 2
			}
			dst := image.Rect(endX, endY, endX+endIcon.Bounds().Dx(), endY+endH)
			if rc, ok := col.(color.RGBA); (l.IconTint || l.endIconIsMask()) && ok {
				layer.DrawImageRectTinted(endIcon, dst, render.Opaque(rc))
			} else {
				layer.DrawImageRect(endIcon, dst)
			}
		}
	})

	// Draw children without re-drawing this label's background.
	for _, ch := range l.Children() {
		ch.Draw(s)
	}
}

// drawStackedIconLabel paints the icon centered horizontally at the top
// and the text centered horizontally below it, with the whole pair
// centered vertically inside the bounds. Used when IconAbove is true and
// a leading icon is present — the Material 3 nav-cell layout (BottomNavigation,
// nav rail). EndIcon paints in the same trailing-edge slot as the
// horizontal path.
func (l *Label) drawStackedIconLabel(layer canvas.Surface, st *render.Style, icon image.Image) {
	displayText := l.displayText()
	iconW := icon.Bounds().Dx()
	iconH := icon.Bounds().Dy()
	textW, gap, contentH := l.stackedMetrics(iconH)
	inner := render.Rect{
		X: st.Padding.Left,
		Y: st.Padding.Top,
		W: l.Bounds().W - st.Padding.Left - st.Padding.Right,
		H: l.Bounds().H - st.Padding.Top - st.Padding.Bottom,
	}
	yStart := inner.Y
	if inner.H > contentH {
		yStart += (inner.H - contentH) / 2
	}
	iconX := inner.X + (inner.W-iconW)/2
	iconY := yStart

	col := l.resolvedTextColor(st)
	idst := image.Rect(iconX, iconY, iconX+iconW, iconY+iconH)
	if rc, ok := col.(color.RGBA); (l.IconTint || l.leadingIconIsMask()) && ok {
		layer.DrawImageRectTinted(icon, idst, render.Opaque(rc))
	} else {
		layer.DrawImageRect(icon, idst)
	}

	if displayText != "" {
		_, baseline := l.inlineTextMetrics()
		textX := inner.X + (inner.W-textW)/2
		textY := yStart + iconH + gap + baseline
		// The label sits below the icon on the bare cell surface, so it may want
		// a different tone than the icon (which sits inside a coloured pill on a
		// selected nav-rail cell). StackedLabelColor carries that override.
		labelCol := col
		if st.StackedLabelColor != nil {
			labelCol = *st.StackedLabelColor
		}
		if attr := l.effectiveAttr(); attr != nil {
			render.DrawRichStyledText(layer, displayText, textX, textY, labelCol, render.EnsureAttrDefaults(*attr))
		} else {
			render.DrawUIText(layer, displayText, textX, textY, labelCol)
		}
	}

	// Trailing icon (rarely combined with IconAbove but supported for
	// completeness): right-edge slot, vertically centered.
	if endIcon := l.resolveEndIcon(); endIcon != nil {
		endX := l.Bounds().W - st.Padding.Right - endIcon.Bounds().Dx()
		endH := endIcon.Bounds().Dy()
		endY := st.Padding.Top
		if inner.H > endH {
			endY += (inner.H - endH) / 2
		}
		edst := image.Rect(endX, endY, endX+endIcon.Bounds().Dx(), endY+endH)
		if rc, ok := col.(color.RGBA); (l.IconTint || l.endIconIsMask()) && ok {
			layer.DrawImageRectTinted(endIcon, edst, render.Opaque(rc))
		} else {
			layer.DrawImageRect(endIcon, edst)
		}
	}
}

// indicatorPillRect returns the local-coordinate rect of the Material 3 active-
// indicator pill painted behind a stacked (IconAbove) icon. The pill is the
// nav-destination "selected" affordance: a rounded SecondaryContainer-sized
// rect (icon + SpacingLg either side, SpacingXS top/bottom — 56×32dp for a
// 24dp icon) centred horizontally and on the icon's vertical midpoint. Empty
// when there is no leading icon. Mirrors drawStackedIconLabel's icon placement
// so the pill stays centred on the icon as bounds grow.
func (l *Label) indicatorPillRect(st *render.Style) render.Rect {
	iconW, iconH := l.resolveLeadingIconSize()
	if iconW == 0 || iconH == 0 {
		return render.Rect{}
	}
	displayText := l.displayText()
	gap := 0
	if displayText != "" {
		gap = theme.Active().Tokens.Space(theme.GapUnitTight)
	}
	contentH := iconH + gap + render.UITextHeight
	if displayText == "" {
		contentH = iconH
	}
	innerX := st.Padding.Left
	innerW := l.Bounds().W - st.Padding.Left - st.Padding.Right
	innerY := st.Padding.Top
	innerH := l.Bounds().H - st.Padding.Top - st.Padding.Bottom
	yStart := innerY
	if innerH > contentH {
		yStart += (innerH - contentH) / 2
	}
	tok := theme.Active().Tokens
	hpad := tok.Space(4)
	vpad := tok.Space(1)
	pillW := iconW + 2*hpad
	if pillW > innerW {
		pillW = innerW
	}
	pillH := iconH + 2*vpad
	return render.Rect{
		X: innerX + (innerW-pillW)/2,
		Y: yStart + iconH/2 - pillH/2,
		W: pillW,
		H: pillH,
	}
}

// inlineIconYOffset returns the vertical offset (from the padded content top)
// at which the inline leading icon is drawn. It centres the icon in any slack
// between the content box and the bounds, then centres the icon within the
// content box. For an icon-only label the content box is the icon itself
// (contentH == iconH), so a tight, zero-padding container — the Icon-variant
// Button at Small — yields offset 0 and draws the glyph flush instead of
// pushing it down and clipping it.
func inlineIconYOffset(boundsH, iconH, contentH int) int {
	off := 0
	if boundsH > contentH && contentH > 0 {
		off = (boundsH - contentH) / 2
	}
	if iconH > 0 && iconH < contentH {
		off += (contentH - iconH) / 2
	}
	return off
}
