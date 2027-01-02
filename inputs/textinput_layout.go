package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// themedStyle resolves the chrome for the current variant and state with
// the widget's own style fields overlaid, then stamps the box padding from
// fieldBoxGeom: the one geometry function the draw path and Measure share.
// Bare keeps its cell padding (no floor): it is the table-cell face, not a
// form field.
func (t *TextInput) themedStyle() *render.Style {
	resolved := t.ResolveStyle(t.chrome())
	if resolved != nil && t.variant != theme.TextInputBare {
		rows := 1
		if t.Multiline {
			if w := t.Bounds().W; w > 0 {
				rows = t.visualRowsFor(resolved, w)
			} else {
				rows = t.logicalRows()
			}
		}
		g := fieldBoxGeom(t.size, t.variant, t.labelOnlyForGeom(), rows)
		s := *resolved
		s.Padding.Top = g.padTop
		s.Padding.Bottom = g.padBot
		resolved = &s
	}
	return resolved
}

// fieldHeight returns the natural height of the field body alone (no label /
// helper / counter rows, but including the Small-Filled label row which is
// part of the box column): the fieldBoxGeom box at the laid-out width,
// floored on the tallest adornment so a leading/trailing widget taller than
// the text row (ColorField's 18px colour swatch) can't overflow the body —
// most visible in the Bare variant, whose padding is thin enough that the
// text row alone is shorter than the swatch.
func (t *TextInput) fieldHeight(st *render.Style) int {
	return t.fieldHeightFor(st, t.Bounds().W)
}

// fieldHeightFor is fieldHeight for an explicit total width: the wrapped
// row count at totalW (Measure's offered width), falling back to the logical
// count when no width is known yet. With composer content set the box also
// clears the content (contentH + 2 × Space(1), never touching the ring),
// floored on the size floor like a multiline field — one row of Body text
// fits the 40 / 24 / 48 box, one row of 24px Small chips makes a Small box
// 32, several rows grow it.
func (t *TextInput) fieldHeightFor(st *render.Style, totalW int) int {
	h := t.fieldBox(st, totalW).boxH
	if t.content != nil {
		tok := theme.Active().Tokens
		want := t.content.Measure(render.Constraints{}).H + 2*tok.Space(1)
		if t.variant != theme.TextInputBare {
			if floor := fieldBoxFloor(t.size); want < floor {
				want = floor
			}
		}
		if want > h {
			h = want
		}
	}
	h += t.filledLabelStripExtra(st)
	if a := t.adornmentHeight(); a > h {
		h = a
	}
	return h
}

// adornmentHeight is the tallest of the start/end adornments (0 when none). The
// adornments report intrinsic sizes independent of the field height, so flooring
// fieldHeight on this can't feed back into their measurement.
func (t *TextInput) adornmentHeight() int {
	h := 0
	if t.StartAdornment != nil {
		if s := t.StartAdornment.Measure(render.Constraints{}); s.H > h {
			h = s.H
		}
	}
	if t.EndAdornment != nil {
		if s := t.EndAdornment.Measure(render.Constraints{}); s.H > h {
			h = s.H
		}
	}
	return h
}

// bodyBoxHeight returns the drawn height of the field body box. It equals
// fieldHeight when the widget is laid out at (or below) its natural height.
// Bare cells additionally grow to fill the bounds when laid out taller, so
// the focused outline frames the entire row (e.g. a Tree cell editor). Form
// variants (Outlined, Filled) always stay at fieldHeight; extra
// allocated height — e.g. from a sibling with a helper row in a horizontal
// layout — goes unused rather than inflating the visible field box.
func (t *TextInput) bodyBoxHeight(st *render.Style) int {
	fh := t.fieldHeight(st)
	if t.variant == theme.TextInputBare {
		if avail := t.Bounds().H - t.labelRow() - t.helperRow(); avail > fh {
			return avail
		}
	}
	return fh
}

// verticalOffset returns the Y shift to add above the label+field+helper group
// when a non-Bare form input is given more height than its natural size (e.g.
// a sibling with a helper row in a horizontal layout stretches the whole row).
// Centers the chrome group in the extra space. Bare cells always return 0.
func (t *TextInput) verticalOffset(st *render.Style) int {
	if t.variant == theme.TextInputBare {
		return 0
	}
	naturalH := t.labelRow() + t.fieldHeight(st) + t.helperRow()
	extra := t.Bounds().H - naturalH
	if extra <= 0 {
		return 0
	}
	return extra / 2
}

// visibleRows is the row count the widget reserves vertical space for, given
// the current text and the MinRows/MaxRows clamps. Single-line returns 1.
// Multiline counts painted (wrapped) rows at the current bounds width, so a
// long typed line grows the field instead of overflowing it; before first
// layout (no width yet) it falls back to the logical count.
func (t *TextInput) visibleRows() int {
	if !t.Multiline {
		return 1
	}
	st := t.themedStyle()
	if w := t.Bounds().W; w > 0 {
		return t.visualRowsFor(st, w)
	}
	return t.logicalRows()
}

// labelOnly reports whether Label rendering is active. The label is hidden
// when empty; an empty string suppresses the row entirely. The Bare variant
// ("no decoration — inline editing") never shows a label either: it lives in a
// grid/spreadsheet cell where the column header is the label and a floating
// label would only reserve dead height and paint over adjacent rows.
func (t *TextInput) labelOnly() bool {
	return t.label != "" && t.variant != theme.TextInputBare
}

// labelShouldFloat reports whether the floating label belongs in its floated
// (shrunk, top) position rather than resting at the value baseline. MUI floats
// the label on focus, when the field holds a value, or when forced (FloatLabel
// or composer content filling the value area through SetContent). It ALSO
// floats whenever a placeholder is set: the resting label and the placeholder
// both draw at the value baseline, so a non-floated label would paint directly
// on top of the placeholder text — the ComboBox-with-Label-and-Placeholder
// overlap. This mirrors MUI, which auto-shrinks the label when a placeholder is
// present so the placeholder stays legible.
func (t *TextInput) labelShouldFloat() bool {
	return t.focused || t.text != "" || t.FloatLabel || t.content != nil || t.placeholder != ""
}

// helperRow reports the height reserved for HelperText/ErrorText/counter
// rendering below the field at the laid-out width. Zero when no helper-row
// content is configured.
func (t *TextInput) helperRow() int { return t.helperRowFor(t.Bounds().W) }

// helperRowFor reports the helper-row height at width w. The Bare variant
// reserves none: an inline grid/spreadsheet cell keeps a uniform row height,
// and supporting text below the value would break it (and bleed into the row
// beneath).
//
// **invariant:** supporting text wraps to the field's width (MUI's
// FormHelperText does the same); the row grows a line per wrapped line, so
// helper and error text are never clipped at the field's edge.
func (t *TextInput) helperRowFor(w int) int {
	if t.variant == theme.TextInputBare {
		return 0
	}
	// Supporting text paints in the Caption role so it recedes below the value;
	// reserve the row height to match that role's line height.
	lineH := fieldCaptionLineHeight()
	if text := t.supportingText(); text != "" {
		return len(t.supportingLines(text, w))*lineH + 2
	}
	if t.ShowCounter {
		return lineH + 2
	}
	return 0
}

// supportingText is the text the helper row shows: the error text in the
// error state, the helper text otherwise.
func (t *TextInput) supportingText() string {
	if t.hasError {
		return t.errorText
	}
	return t.helperText
}

// supportingLines wraps text to the helper row at field width w, leaving
// room for the counter on the right. A non-positive width (no layout yet)
// keeps the text on its hard lines.
//
// **invariant:** the wrap gets prefix offsets from one shaping pass of the
// same face it measures with. Measure runs this on every pass, and a parent
// layout can measure a field many times a frame. Without offsets, wrapRunes
// shapes a fresh substring per rune: a page of config fields with long helper
// text took longer than a frame to measure and the app stopped responding
// (garnish's Plugins page, 2026-11-21).
func (t *TextInput) supportingLines(text string, w int) []string {
	attr := fieldCaption()
	measure := func(s string) int { return render.MeasureRichText(s, attr) }
	offsets := func(s string) []int { return render.RichTextCaretOffsets(s, attr) }
	avail := 0
	if w > 0 {
		// Horizontal padding only: resolve the chrome directly so this stays
		// a pure function of w (themedStyle's padding reads the current bounds
		// for multiline fields).
		st := t.ResolveStyle(t.chrome())
		avail = w - st.Padding.Left - st.Padding.Right
		if t.ShowCounter {
			avail -= measure(t.counterText()) + st.Padding.Right
		}
		if avail < 1 {
			avail = 1
		}
	}
	lines, _ := wrapRunes([]rune(text), avail, measure, offsets)
	return lines
}

// labelRow reports the height reserved above the field for the floating label.
// Outlined reserves outlinedLabelReserve: the floated label is drawn centred on
// the top border, so only its upper half overhangs the field.
// A labelled Small Filled field cannot hold the label inside its 24px box, so
// the label is a fixed Caption row above the box (cap + Space(0.5)).
// Filled at Medium/Large keeps its label inside the fill (no row above), so it
// returns 0.
//
// When the laid-out bounds can't fit natural labelRow + fieldHeight + helperRow,
// the labelRow erodes toward zero (toward cap for the Small Filled row) so the
// field body keeps its space. This favors content (the typing area) over chrome
// (the empty reservation for the floated-label position) when a layout squashes
// the widget — without it the field silently overflows the bounds while a full
// text row sits empty above it.
// naturalLabelRow is the label-row height Measure reserves, derived only from
// the variant and label presence — never from current bounds. Measure must NOT
// use the bounds-eroding labelRow(): a single short layout would feed back into
// Measure, collapse the reported height to fieldHeight, and lock the field there
// (the floated label then clips for good). drawLabel still uses labelRow() so a
// genuinely squashed field degrades gracefully.
func (t *TextInput) naturalLabelRow() int {
	if !t.labelOnly() {
		return 0
	}
	if t.variant == theme.TextInputFilled {
		if t.size == theme.TextInputSizeSmall {
			return t.smallFilledLabelRow()
		}
		return 0
	}
	if t.variant == theme.TextInputOutlined && t.size == theme.TextInputSizeSmall {
		return t.smallFilledLabelRow()
	}
	return outlinedLabelReserve()
}

// smallFilledLabelRow is the fixed Caption row a labelled Small Filled field
// keeps above its box: cap + Space(0.5) = 16 at the default theme, so the
// label row plus the 24px box is 40 overall.
func (t *TextInput) smallFilledLabelRow() int {
	tok := theme.Active().Tokens
	return fieldCaptionLineHeight() + tok.Space(0.5)
}

// outlinedLabelReserve is the room an Outlined field keeps above its top
// border for the floated label. drawLabel centres the compact label on the
// border (it punches a notch there), so only the label's upper half overhangs:
// half the compact line height, rounded up. A full text row here left ~13px of
// dead space above every labelled outlined field, which sat its body low next
// to an unlabelled neighbour in the same row.
func outlinedLabelReserve() int {
	return (fieldCaptionLineHeight() + 1) / 2
}
func (t *TextInput) labelRow() int {
	if !t.labelOnly() {
		return 0
	}
	if t.variant == theme.TextInputFilled || (t.variant == theme.TextInputOutlined && t.size == theme.TextInputSizeSmall) {
		if t.size != theme.TextInputSizeSmall {
			return 0
		}
		// The fixed Caption row above a Small Filled / Small Outlined box erodes toward cap,
		// never below it, so the row keeps a full line for its glyphs.
		natural := t.smallFilledLabelRow()
		boundsH := t.Bounds().H
		if boundsH <= 0 {
			return natural
		}
		st := t.themedStyle()
		available := boundsH - t.fieldHeight(st) - t.helperRow()
		if available >= natural {
			return natural
		}
		if cap := fieldCaptionLineHeight(); available < cap {
			return cap
		}
		return available
	}
	natural := outlinedLabelReserve()
	boundsH := t.Bounds().H
	if boundsH <= 0 {
		return natural
	}
	st := t.themedStyle()
	available := boundsH - t.fieldHeight(st) - t.helperRow()
	if available >= natural {
		return natural
	}
	if available < 0 {
		return 0
	}
	return available
}

// textInputDefaultWidth is the fallback intrinsic width when Columns is 0.
// Roughly matches MUI TextField's default. Callers who want a specific
// capacity set Columns (HTML `<input size>`, GTK `width-chars` semantics).
const textInputDefaultWidth = 220

// adornmentY returns the Y for an adornment of height adornH so it centres
// vertically on the padded content row beside the value text, not on the
// outer box. For symmetric padding (Outlined, and now unlabelled Filled)
// this equals the old whole-box centring; for a labelled Filled field it
// centres on the lower row beside the value.
func adornmentY(st *render.Style, fieldTop, vTextOffset, fieldH, adornH, valuePadTop int) int {
	upper := fieldH - adornH
	if upper < 0 {
		upper = 0
	}
	vMargin := valuePadTop + (fieldH-valuePadTop-st.Padding.Bottom-adornH)/2
	if vMargin < 0 {
		vMargin = 0
	}
	if vMargin > upper {
		vMargin = upper
	}
	return fieldTop + vTextOffset + vMargin
}

func (t *TextInput) Measure(c render.Constraints) render.Size {
	st := t.themedStyle()
	// A multiline field wraps at its width instead of sizing to its longest
	// line (MUI textarea behaviour) — growing with the text is what let a
	// long typed line push the field past its parent rather than reflow.
	// Single-line fields and Bare grid cells keep sizing to content.
	sizeToContent := !t.Multiline || t.variant == theme.TextInputBare
	natW := textInputDefaultWidth
	switch {
	case t.Columns > 0:
		// Proportional text has no fixed cell; size Columns against the
		// digit advance ("0"), the conventional CSS `ch` unit. Columns is a
		// text capacity, so it rides on the same chrome the draw path keeps.
		natW = t.Columns*render.MeasureUITextWidth("0") + t.chromeWidth(st)
	case t.variant == theme.TextInputBare:
		// Bare cells live inside a grid that controls their width; reporting
		// MUI's 220 form-field default would force every cell to that size
		// and defeat the cell-content auto-sizing a Tree column does. Floor
		// at zero and let contentW below set the natural to what the text
		// actually needs.
		natW = 0
	}
	if sizeToContent {
		// Text plus the chrome the draw path keeps: laid out at this width
		// the resting text never ellipsizes (see chromeWidth).
		contentW := t.naturalTextWidth() + t.chromeWidth(st)
		if contentW > natW {
			natW = contentW
		}
	}
	if t.content != nil {
		// Composer content sizes the frame the way text does: laid out at
		// this width the content fits beside the chrome.
		if cw := t.content.Measure(render.Constraints{}).W + t.chromeWidth(st); cw > natW {
			natW = cw
		}
	}
	// The helper row wraps at the width the field will be given: the
	// parent's offer when the field stretches across it, its own natural
	// width otherwise.
	helperW := natW
	if t.Base().Hints.StretchH > 0 || (c.MaxW > 0 && c.MaxW < natW) {
		helperW = c.MaxW
	}
	natH := t.fieldHeightFor(st, c.MaxW) + t.naturalLabelRow() + t.helperRowFor(helperW)
	// Own natH as the intrinsic minimum height so a shrinking parent layout —
	// e.g. a vertical property panel squeezed below its content's natural total —
	// can't crush the field below fieldHeight+labelRow and clip the floating
	// label (CLAUDE.md size-hints contract; mirrors NumberInput's Min.W floor).
	// naturalLabelRow (not the bounds-eroding labelRow) keeps natH independent of
	// current bounds, so this never feeds back into Measure. Assigned (not
	// ratcheted upward) so a wrapped field that shrinks — cleared composer,
	// deleted lines — lowers its floor again instead of sticking tall. Skip
	// Bare grid cells (their host controls cell height) and any field pinned
	// to a fixed height.
	if base := t.Base(); t.variant != theme.TextInputBare && base.Hints.Max.H == 0 {
		base.Hints.Min.H = natH
	}
	return t.ClampToHints(render.Size{W: natW, H: natH}, c)
}
func (t *TextInput) Layout(r render.Rect) {
	t.SetBounds(r)
	t.linkAdornments()
	t.syncRevealToggle()
	// Snap the notched-outline animation to its target on first layout
	// so static renders (PNG shots, layout-then-paint without an Update
	// loop) AND newly-mounted widgets (property panel rebuild → fresh
	// TextInputs with non-empty text) show the correct "floated label"
	// state without animating into it. Gated on floatSnapped (rather
	// than floatTick == 0) because Update may have already nudged
	// floatTick to 1 before this first Layout — checking == 0 would
	// silently skip the snap and let the animation run.
	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	if !t.floatSnapped {
		t.floatSnapped = true
		if t.labelShouldFloat() {
			t.floatTick = dur
		}
	}
	st := t.themedStyle()
	vo := t.verticalOffset(st)
	fieldTop := r.Y + t.labelRow() + vo
	fieldH := t.fieldHeight(st)
	// vTextOffset re-centres content when the body box is taller than the
	// field's natural height (a stretched Bare cell editor — a Tree row taller
	// than the field). The drawn text applies the same shift (see Draw); the
	// adornments must too, or the leading swatch/"#" pin to the top while the
	// text sits at the row's vertical centre — the two end up on different lines.
	vTextOffset := (t.bodyBoxHeight(st) - fieldH) / 2
	// Adornments are inset from the field outline by the same margin
	// vertically as horizontally — readable balance is more important
	// than honouring the full text padding (text continues to use
	// st.Padding.Left because it can be a long string and needs room).
	if t.StartAdornment != nil {
		sz := t.StartAdornment.Measure(render.Constraints{})
		vMargin := (fieldH - sz.H) / 2
		if vMargin < 0 {
			vMargin = 0
		}
		ax := r.X + vMargin
		ay := adornmentY(st, fieldTop, vTextOffset, fieldH, sz.H, t.valuePadTop(st))
		t.StartAdornment.Layout(render.Rect{X: ax, Y: ay, W: sz.W, H: sz.H})
	}
	if t.EndAdornment != nil {
		sz := t.EndAdornment.Measure(render.Constraints{})
		if t.EndAdornmentFlush {
			ax := r.X + r.W - sz.W
			t.EndAdornment.Layout(render.Rect{X: ax, Y: fieldTop, W: sz.W, H: t.bodyBoxHeight(st)})
		} else {
			vMargin := (fieldH - sz.H) / 2
			if vMargin < 0 {
				vMargin = 0
			}
			ax := r.X + r.W - sz.W - vMargin
			ay := adornmentY(st, fieldTop, vTextOffset, fieldH, sz.H, t.valuePadTop(st))
			t.EndAdornment.Layout(render.Rect{X: ax, Y: ay, W: sz.W, H: sz.H})
		}
	}
	// Hosted widgets share the frame's hover state (see syncHoverChain).
	t.syncHoverChain()
	if t.content != nil {
		// Composer content fills the value area between the adornments,
		// inside the horizontal padding, centred vertically in the box. The
		// box is at least contentH + 2 × Space(1) tall (fieldHeightFor), so
		// centring keeps the content clear of the ring; centring on the
		// padded text row instead pushed content taller than the Body line
		// (a 24px chip row in a 40px box) below the box's centre.
		left, right := t.contentBoundsForWidth(st, r.W, fieldH)
		availW := right - left
		if availW < 0 {
			availW = 0
		}
		csz := t.content.Measure(render.Constraints{MaxW: availW})
		cw := csz.W
		if cw > availW {
			cw = availW
		}
		if cw < 0 {
			cw = 0
		}
		boxTop := fieldTop + vTextOffset
		cy := boxTop + (fieldH-csz.H)/2
		if cy < boxTop {
			cy = boxTop
		}
		t.content.Layout(render.Rect{X: r.X + left, Y: cy, W: cw, H: csz.H})
	}
}

// Children augments the BaseWidget's children list with the adornment
// slots and the composer content slot so the dispatcher can route mouse
// events to them (e.g. password visibility toggle, hosted chip rows). Order
// is base children, then start, then end, then content.
func (t *TextInput) Children() []core.Widget {
	out := t.BaseWidget.Children()
	if t.StartAdornment != nil {
		out = append(out, t.StartAdornment)
	}
	if t.EndAdornment != nil {
		out = append(out, t.EndAdornment)
	}
	if t.content != nil {
		out = append(out, t.content)
	}
	return out
}
