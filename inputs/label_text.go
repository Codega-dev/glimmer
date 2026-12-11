package inputs

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// textLayout returns (visibleText, localX): the string Draw will paint and
// the layer-local X at which it starts. Extracted so that mouse hit-testing
// (caretFromAbsX) and selection highlight geometry always agree with where
// glyphs actually land, without duplicating the layout math.
//
// The computation mirrors the text-drawing branch of Draw exactly. When
// icon offset, alignment, truncation, or padding logic there changes,
// this method must be updated to match.
//
// Not valid for the stacked-icon (IconAbove=true) path — Draw short-circuits
// that case to drawStackedIconLabel before reaching the section this mirrors.
func (l *Label) textLayout() (visText string, localX int) {
	st := l.themedStyle()
	x := st.Padding.Left
	// Leading icon shifts text right when inline (not stacked); a label with
	// no icon of its own keeps clear of its reserved slot instead.
	if !l.IconAbove {
		if iconW, _ := l.resolveLeadingIconSize(); iconW > 0 {
			x += iconW + l.iconGap()
		} else if slotW := l.reservedSlotW(); slotW > 0 {
			x += slotW + l.iconGap()
		}
	}
	text := l.displayText()
	// The trailing icon owns the right edge, so the text is fitted and aligned
	// inside what is LEFT of it. Without this term a right-aligned label paints
	// its text on top of the glyph (a short string lands entirely under it) and
	// the ellipsis fitter trims to a width the icon then covers.
	availW := l.Bounds().W - st.Padding.Left - st.Padding.Right - (x - st.Padding.Left) - l.endIconSlot()
	if !l.editing && l.Truncate == TruncateEllipsis && availW > 0 {
		// Routed through the shared overflow seam so a dropped label shows
		// the whole text on hover; see overflow.go. The fitter matches the
		// face that paints: the proportional UI face by default, the styled
		// face for a TextAttr / Typography label.
		text = l.overflow.fittedWith(l, text, availW, l.fitText)
	} else {
		l.overflow.sync(text)
	}
	if !l.editing && l.Align != TextAlignLeft && availW > 0 {
		switch l.Align {
		case TextAlignCenter:
			x += l.centreShift(st)
		case TextAlignRight:
			tw := l.textWidth(text)
			x = st.Padding.Left + availW - tw
		}
		if x < st.Padding.Left {
			x = st.Padding.Left
		}
	}
	return text, x
}

// fitText trims s to w with an ellipsis in the face Draw paints this label's
// text in: the styled face when a TextAttr or Typography applies, else the
// default UI face. It is the fitter textLayout passes to the shared overflow
// seam so styled labels ellipsize against their own metrics.
func (l *Label) fitText(s string, w int) string {
	if attr := l.effectiveAttr(); attr != nil {
		return render.FitRichTextWithEllipsis(s, w, *attr)
	}
	return render.FitUITextWithEllipsis(s, w)
}

// centreShift is the x offset that centres the inline content group — the
// leading icon, the text and the trailing icon — inside the padded box. It
// returns 0 unless the label asks for centred text in the inline layout with
// text to centre; every other layout keeps its own position. A group wider
// than the padded box (text that will be ellipsised or clipped) shifts by 0,
// so the overflow behaviour is unchanged.
//
// Pure: it never touches l.overflow, so hit-test paths may call it freely.
func (l *Label) centreShift(st *render.Style) int {
	if l.Align != TextAlignCenter || l.IconAbove || l.editing || l.wrapActive() {
		return 0
	}
	text := l.displayText()
	if text == "" {
		return 0
	}
	group := l.textWidth(text)
	if iconW, _ := l.resolveLeadingIconSize(); iconW > 0 {
		group += iconW + l.iconGap()
	} else if slotW := l.reservedSlotW(); slotW > 0 {
		group += slotW + l.iconGap()
	}
	if endW, _ := l.resolveEndIconSize(); endW > 0 {
		group += l.endIconGap() + endW
	}
	inner := l.Bounds().W - st.Padding.Left - st.Padding.Right
	if shift := (inner - group) / 2; shift > 0 {
		return shift
	}
	return 0
}

// reservedSlotW is the empty leading slot the text keeps clear of: iconSlot
// when the label has neither an Icon nor an IconName, else 0. A label with a
// real icon lays out from the glyph and ignores the slot.
func (l *Label) reservedSlotW() int {
	if l.Icon != nil || l.IconName != "" {
		return 0
	}
	return l.iconSlot
}

// iconGap is the leading icon→text gap: the explicit IconGap when set,
// otherwise the themed Tokens.Space(theme.IconLabelGapUnits).
func (l *Label) iconGap() int {
	if l.IconGap > 0 {
		return l.IconGap
	}
	return theme.Active().Tokens.Space(theme.IconLabelGapUnits)
}

// trailingGapUnits is the text→trailing-icon gap, and the icon→text gap of the
// stacked layout, as a spacing multiple. Both are tighter than the leading
// iconGap (Material 3's list-item leading gap) because neither sits in the reading
// order: one is an edge affordance, the other a caption under its glyph.
const trailingGapUnits = 1

// endIconGap is the gap the text keeps clear of the trailing icon. Measure,
// textLayout and TextRect all resolve it here — the three disagreed while it
// was a literal in each, which is how text came to be laid out over the glyph.
func (l *Label) endIconGap() int { return theme.Active().Tokens.Space(trailingGapUnits) }

// stackedGap is the icon→caption gap of the IconAbove layout.
func (l *Label) stackedGap() int { return theme.Active().Tokens.Space(trailingGapUnits) }

// endIconSlot is the width the trailing icon reserves at the right edge — the
// glyph plus its gap — or 0 when there is no trailing icon. Every consumer of
// the remaining width subtracts it.
func (l *Label) endIconSlot() int {
	w, _ := l.resolveEndIconSize()
	if w == 0 {
		return 0
	}
	return w + l.endIconGap()
}

// inlineTextMetrics is the line height and baseline the inline path paints text
// at. The draw helpers place the baseline at y, so a face larger than the base
// needs both a taller content box and a proportionally lower baseline or its
// glyph tops clip. Reduces to the UI metrics for unscaled text.
func (l *Label) inlineTextMetrics() (textH, baseline int) {
	textH, baseline = render.UITextHeight, render.UITextBaseline
	if attr := l.effectiveAttr(); attr != nil {
		if ea := render.EnsureAttrDefaults(*attr); ea.FontSize > render.BasicTextHeight {
			scale := float64(ea.FontSize) / float64(render.BasicTextHeight)
			textH = int(float64(render.BasicTextHeight) * scale)
			baseline = textH * render.UITextBaseline / render.UITextHeight
		}
	}
	return textH, baseline
}

// inlineTextH is inlineTextMetrics' height half.
func (l *Label) inlineTextH() int {
	h, _ := l.inlineTextMetrics()
	return h
}

// inlineContentH is the height the inline path lays out: the icon, the text, or
// the taller of the two. An icon-only label sizes to the icon alone — folding in
// a phantom text height offsets the glyph downward and clips it in a tight,
// zero-padding container (the Icon-variant Button at Small).
func (l *Label) inlineContentH() int {
	_, iconH := l.resolveLeadingIconSize()
	h := iconH
	if l.displayText() != "" && l.inlineTextH() > h {
		h = l.inlineTextH()
	}
	return h
}

// inlinePad returns the top/bottom padding the inline path actually paints
// with. Draw erodes padding before clipping content in a container shorter than
// the content, so IconRect and EndIconRect must resolve their Y through the same
// erosion — otherwise they describe a glyph position nothing painted, and every
// short icon row hit-tests below its own icon.
func (l *Label) inlinePad(st *render.Style) (top, bottom int) {
	return render.ShrinkPad(l.Bounds().H, l.inlineContentH(), st.Padding.Top, st.Padding.Bottom)
}

// stackedMetrics is the geometry of the IconAbove layout: the caption's width,
// the gap under the glyph, and the height of the icon+caption block. It resolves
// the caption through the label's OWN face — the stacked path is a second text
// painter, and one that measures in the UI face while Measure scales for an
// explicit TextAttr leaves a Title-typography destination drawn at body size
// inside a box reserved for the larger one.
func (l *Label) stackedMetrics(iconH int) (textW, gap, contentH int) {
	text := l.displayText()
	if text == "" {
		return 0, 0, iconH
	}
	textH, _ := l.inlineTextMetrics()
	return l.textWidth(text), l.stackedGap(), iconH + l.stackedGap() + textH
}

// leadingIconX is the layer-local x the leading glyph paints at. A text-less
// label centres its glyph — an icon with no text has no leading edge to hug, so
// left-pinning it reads as "left-aligned" whenever a min size makes the widget
// wider than icon+padding (the Icon-variant Button, whose 40dp floor exceeds an
// 18dp glyph). The centring runs over the space LEFT OF the trailing slot, or
// the two glyphs stack on each other at the label's own natural width.
// With centred text the glyph shifts with the content group so the icon, the
// text and the trailing icon centre together.
func (l *Label) leadingIconX(st *render.Style, iconW int) int {
	if iconW == 0 {
		return st.Padding.Left
	}
	if l.displayText() != "" {
		return st.Padding.Left + l.centreShift(st)
	}
	innerW := l.Bounds().W - st.Padding.Left - st.Padding.Right - l.endIconSlot()
	x := st.Padding.Left
	if innerW > iconW {
		x += (innerW - iconW) / 2
	}
	return x
}
