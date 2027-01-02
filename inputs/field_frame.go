package inputs

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fieldSmallHeightUnits is the dense field box: 24dp at the default 4dp
// grid, deliberately shorter than the 32dp Small button so a Small field
// sits inside a 32px table row and stacked forms stay compact (owner
// decision 2026-11-27).
const fieldSmallHeightUnits = 6

// fieldGeom is the vertical geometry of one field box: the padding inside
// the box, the box height (excluding any label row above it), and the fixed
// Caption label row above the box (Small Filled with a label only, else 0).
type fieldGeom struct {
	padTop, padBot int
	boxH           int
	labelAbove     int
}

// fieldBoxGeom is the single source of field vertical geometry: themedStyle
// (padding), Measure, Layout, fieldHeight, bodyBoxHeight, verticalOffset,
// adornmentY, the caret and selection geometry and chromeWidth all read it,
// so the draw path and Measure cannot disagree. body and cap are the Body
// and Caption line heights; floor is fieldBoxFloor(size); rows is the
// visible logical row count (1 single-line).
//
//   - Outlined, unlabelled Filled, and Filled at Small: padding
//     max(Space(1), (floor − body) / 2) above, the rest of the slack below
//     (symmetric whenever floor − body is even); a single-line box is
//     exactly floor (40 / 24 / 48 at the default theme) while Body fits.
//   - Filled with a label at Medium and Large: the label lives inside the
//     fill, so the slack above and below the label + value rows splits
//     asymmetrically (4 / 6 at Medium, 8 / 10 at Large).
//   - Filled with a label at Small: the box cannot hold two rows, so the
//     label is a fixed Caption row above the box (cap + Space(0.5)) and the
//     box is the unlabelled Small box.
//   - Bare keeps its cell geometry (no floor): it is the table-cell face,
//     not a form field.
func fieldBoxGeom(size theme.TextInputSize, variant theme.TextInputVariant, labelled bool, rows int) fieldGeom {
	tok := &theme.Active().Tokens
	body := render.UITextHeight
	if rows < 1 {
		rows = 1
	}
	if variant == theme.TextInputBare {
		pad := tok.Space(0.5)
		return fieldGeom{padTop: pad, padBot: pad, boxH: rows*body + 2*pad}
	}
	floor := fieldBoxFloor(size)
	if variant == theme.TextInputFilled && labelled && size != theme.TextInputSizeSmall {
		cap := fieldCaptionLineHeight()
		want := cap + rows*body + tok.Space(2.5)
		if floor > want {
			want = floor
		}
		slack := want - cap - rows*body
		top := slack/2 - tok.Space(0.25)
		if top < tok.Space(1) {
			top = tok.Space(1)
		}
		return fieldGeom{padTop: top, padBot: slack - top, boxH: want}
	}
	// The slack splits top-first-rounded-down, so an odd remainder (a Body
	// line of odd height) goes below and the single-line box is still
	// exactly floor instead of a pixel short.
	padTop := (floor - body) / 2
	padBot := floor - body - padTop
	if padTop < tok.Space(1) {
		padTop = tok.Space(1)
	}
	if padBot < tok.Space(1) {
		padBot = tok.Space(1)
	}
	g := fieldGeom{padTop: padTop, padBot: padBot, boxH: rows*body + padTop + padBot}
	if variant == theme.TextInputFilled && labelled && size == theme.TextInputSizeSmall {
		g.labelAbove = fieldCaptionLineHeight() + tok.Space(0.5)
	}
	return g
}

// geomRows is the visible logical row count at totalW (1 single-line;
// wrapped rows when Multiline and a width is known, else the logical count).
func (t *TextInput) geomRows(st *render.Style, totalW int) int {
	if !t.Multiline {
		return 1
	}
	if totalW > 0 {
		return t.visualRowsFor(st, totalW)
	}
	return t.logicalRows()
}

// valuePadTop is the Y offset from the box top to the value line's top.
// For a labelled Filled field at Medium/Large the label row (one cap line)
// lives inside the fill above the value, so text, caret, selection and the
// centred adornments start a cap below the box padding; every other box
// starts at the padding. It mirrors the geometry fieldBoxGeom reserves, so
// the value never paints over the floated label.
func (t *TextInput) valuePadTop(st *render.Style) int {
	if t.variant == theme.TextInputFilled && t.labelOnlyForGeom() && t.size != theme.TextInputSizeSmall {
		return st.Padding.Top + fieldCaptionLineHeight() + t.filledLabelStripExtra(st)
	}
	return st.Padding.Top
}

// filledFloatLabelTop is the gap between a Filled field's top edge and its
// floated label's line box: drawLabel floats the label here, and the box
// geometry keeps a tall adornment clear of the strip it ends at.
func filledFloatLabelTop() int { return theme.Active().Tokens.Space(0.5) }

// filledLabelStripExtra is how far a labelled Medium/Large Filled field moves
// its value row down (and grows its box) so a start adornment taller than the
// Body line, centred on that row, starts at or below the floated label's line
// box. Only the start adornment counts: it shares the label's left edge, while
// an end adornment (the password eye) sits at the far end, clear of the label.
// It is 0 when the adornment fits beside the value without reaching the strip:
// a 20px icon fits the 40px box, a 24px chip moves the row 2px. valuePadTop
// and fieldHeightFor both add it, so the text, caret, selection and adornment
// stay centred on one row. Without it the chip row of a labelled Filled
// ComboBox painted over its floated label.
func (t *TextInput) filledLabelStripExtra(st *render.Style) int {
	if t.variant != theme.TextInputFilled || !t.labelOnlyForGeom() || t.size == theme.TextInputSizeSmall {
		return 0
	}
	if t.StartAdornment == nil {
		return 0
	}
	a := t.StartAdornment.Measure(render.Constraints{}).H
	if a <= render.UITextHeight {
		return 0
	}
	labelBottom := filledFloatLabelTop() + fieldCaptionLineHeight()
	// adornmentY centres the adornment on the value row:
	// top = rowTop + (body - a) / 2, rowTop = padTop + cap.
	top := st.Padding.Top + fieldCaptionLineHeight() + (render.UITextHeight-a)/2
	if top >= labelBottom {
		return 0
	}
	return labelBottom - top
}

// fieldBox reads the widget's box geometry through fieldBoxGeom: the one
// function the draw path and Measure share.
func (t *TextInput) fieldBox(st *render.Style, totalW int) fieldGeom {
	return fieldBoxGeom(t.size, t.variant, t.labelOnlyForGeom(), t.geomRows(st, totalW))
}

// labelOnlyForGeom reports whether the label participates in geometry. With
// a composer-owned content slot the frame treats the field as unlabelled:
// the label floats in the notch (Outlined) on FloatLabel instead of taking
// fill space.
func (t *TextInput) labelOnlyForGeom() bool {
	if t.content != nil {
		return false
	}
	return t.labelOnly()
}

// fieldBoxFloor is the single-line box height floor for a field Size: a
// Medium or Large field and a button of the same size are the same height
// by construction (read from the button's unit constants, never copied), and
// Small is the field's own unit, not buttonSmallHeightUnits.
func fieldBoxFloor(size theme.TextInputSize) int {
	tok := &theme.Active().Tokens
	switch size {
	case theme.TextInputSizeSmall:
		return tok.Space(fieldSmallHeightUnits)
	case theme.TextInputSizeLarge:
		return tok.Space(buttonLargeHeightUnits)
	default:
		return tok.Space(buttonMinHeightUnits)
	}
}
