package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bareCellEditor is implemented by cell editors that paint no chrome at rest
// and a box while focused (the Bare variants the Tree mounts cells as).
// It distinguishes those editors from other cellInsetEditor widgets (such as
// SelectableList, which draws no box) so the layout can grow the box outward
// around the text while keeping the text itself aligned with sibling labels.
type bareCellEditor interface{ cellBare() bool }

// cellBoxGrowUnits is the horizontal amount a Bare editor's box grows beyond
// its text region on each side, as a Space multiple. The text keeps its
// position via SetContentInsetX(grow), so the idle text still aligns with the
// Label cells beside it while the focused outline has room around the glyphs.
const cellBoxGrowUnits = 1.5

// cellBoxGapUnits is the vertical gap between a Bare editor's box and the
// row's top and bottom edges, as a Space multiple. It keeps the focused box
// off the row dividers.
const cellBoxGapUnits = 1

// cellBoxGrow returns the horizontal growth of a Bare editor's box beyond its
// text region, clamped by the caller to the cell padding so the box never
// leaves its column.
func (tt *Tree) cellBoxGrow() int {
	return theme.Active().Tokens.Space(cellBoxGrowUnits)
}

func (t *TextInput) cellBare() bool { return t.variant == theme.TextInputBare }

func (c *ComboBox) cellBare() bool { return c.input.variant == theme.TextInputBare }

func (f *ColorField) cellBare() bool { return f.variant == theme.TextInputBare }

// layoutCellEditor is the single place that decides editor geometry. rect is
// the column rect already adjusted for the column-0 lead (what Layout calls
// rect; the draft footer passes its draftColumnRect).
//
// A Bare editor's box is the text region ([rect.X+pad, rect.X+rect.W-pad])
// grown outward by grow = min(pad, cellBoxGrow()) on the left and right, so
// it never leaves the column, with SetContentInsetX(grow) keeping the text,
// caret and selection exactly where they were. Vertically the box is inset by
// Space(cellBoxGapUnits) top and bottom, centred in the row, but never
// shorter than what the editor needs to contain its content: on a short
// control-driven row the inset would leave a box smaller than the field's own
// natural height (a ComboBox trigger's chevron then overflows the box and
// breaks bounds containment), so the floor is the larger of the text line
// height and the editor's measured natural height, capped at the row height.
//
// Any other editor (a non-Bare variant, or an author-set variant) keeps the
// previous geometry: the padded region with a zero content inset.
func (tt *Tree) layoutCellEditor(cell core.Widget, ed cellInsetEditor, rect render.Rect) {
	pad := tt.cellPad()
	if rect.W-2*pad <= 0 {
		return
	}
	if bare, ok := cell.(bareCellEditor); ok && bare.cellBare() {
		grow := tt.cellBoxGrow()
		if grow > pad {
			grow = pad
		}
		if grow < 0 {
			grow = 0
		}
		gap := theme.Active().Tokens.Space(cellBoxGapUnits)
		// What the box must hold: at least one text line, and at least the
		// editor's own natural height (its field box plus any adornments a
		// ComboBox chevron or ColorField swatch adds), so a short row keeps
		// its full height instead of clipping the editor's own chrome.
		need := tt.textLineH()
		boxW := rect.W - 2*pad + 2*grow
		if m := cell.Measure(render.Constraints{MaxW: boxW, MaxH: rect.H}); m.H > need {
			need = m.H
		}
		if fh := cell.Base().Hints.Min.H; fh > need {
			need = fh
		}
		h := rect.H - 2*gap
		if h < need {
			h = need
			if h > rect.H {
				h = rect.H
			}
		}
		box := render.Rect{
			X: rect.X + pad - grow,
			Y: rect.Y + (rect.H-h)/2,
			W: boxW,
			H: h,
		}
		ed.SetContentInsetX(grow)
		cell.Layout(box)
		return
	}
	ir := rect
	ir.X += pad
	ir.W -= 2 * pad
	ed.SetContentInsetX(0)
	cell.Layout(ir)
}
