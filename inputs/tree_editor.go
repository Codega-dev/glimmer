package inputs

import (
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EditKind selects how a TreeColumn edits. The zero value (EditNone) is
// read-only: a declared column is editable if and only if its Editor's Kind
// is not EditNone, whatever Tree.Editable says. A column that needs no
// editing leaves its Editor at the zero value and renders read-only labels.
//
// **invariant:** the zero value means read-only, so a TreeColumn built
// without an Editor never becomes editable by accident.
type EditKind int

const (
	// EditNone is the zero value: the column is read-only. Static text
	// renders as a selectable Label, a bool value as a disabled Checkbox.
	EditNone EditKind = iota
	// EditText is free text, committed through an in-cell editable Label.
	EditText
	// EditNumber is a decimal number, committed through an in-cell editable
	// Label and checked against Min / Max / Step before the commit.
	EditNumber
	// EditChoice is one of Options, picked from an in-cell dropdown. The
	// committed value is the picked option's Value (which equals its Label
	// for a declared Editor).
	EditChoice
	// EditBool is a Checkbox committing "true" / "false".
	EditBool
)

// CellEditor declares how a TreeColumn edits: which widget the cell builds
// and what values it accepts. A column is editable if and only if its
// Editor's Kind is not EditNone; Tree.Editable keeps only the case a column
// cannot cover (a tree with no declared columns whose row labels edit in
// place).
//
// **invariant:** a static option list belongs here (EditChoice with Options);
// Designer.CellDropdownFor is only for options that come from a host at run
// time (a related table's rows, a state's legal transitions).
// **invariant:** Min == 0 and Max == 0 constrain nothing unless HasMin /
// HasMax is set, because 0 is a real bound ("Qty at least 0").
// **invariant:** each field's zero value is inert, so CellEditor{Kind:
// EditText} alone means "free optional text".
type CellEditor struct {
	// Kind selects the editing widget and the check. EditNone (the zero
	// value) makes the column read-only.
	Kind EditKind

	// Options, for EditChoice, is the values offered in order; each is its
	// own label (the committed value equals the picked label). Empty offers
	// nothing: the cell still renders a dropdown, but no pick commits.
	Options []string

	// Min and Max, for EditNumber, are the accepted bounds, applied only
	// when HasMin / HasMax is set. Zero is a real bound, not "unset".
	Min, Max float64

	// HasMin and HasMax arm the Min / Max bounds. Set either when the bound
	// is real, including 0.
	HasMin bool
	HasMax bool

	// Step, for EditNumber, constrains the value to Min (or 0 when HasMin
	// is unset) plus a whole number of Steps. Zero or negative means no
	// step constraint.
	Step float64

	// Required, for Text, Number and Choice, refuses the empty value. Bool
	// commits "true" / "false" and is never empty.
	Required bool

	// Message replaces every default refusal message for this column. Empty
	// keeps the defaults (see Check).
	Message string
}

// Check validates a commit candidate for this Editor, returning the message
// to show when the value is refused (ok == false). Trims the text first; an
// empty value with Required unset is valid for every Kind. EditNumber
// rejects non-numbers and out-of-range / off-step values; EditChoice rejects
// a non-empty value outside Options. A non-empty Message replaces any
// default message.
//
// The default messages are "Required", "Must be a number", "Must be at
// least {Min}", "Must be at most {Max}", "Must be a multiple of {Step}"
// and "Pick one of the options", with numbers formatted by
// strconv.FormatFloat(v, 'f', -1, 64).
//
// **invariant:** Check is pure — it never commits and never touches the
// Tree — so previews (garnish's inspector) and commits share it.
func (e CellEditor) Check(text string) (msg string, ok bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		if e.Required {
			return e.withMessage("Required"), false
		}
		return "", true
	}
	switch e.Kind {
	case EditNumber:
		v, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return e.withMessage("Must be a number"), false
		}
		if e.HasMin && v < e.Min {
			return e.withMessage("Must be at least " + formatEditorNumber(e.Min)), false
		}
		if e.HasMax && v > e.Max {
			return e.withMessage("Must be at most " + formatEditorNumber(e.Max)), false
		}
		if e.Step > 0 {
			base := 0.0
			if e.HasMin {
				base = e.Min
			}
			if k := (v - base) / e.Step; math.Abs(k-math.Round(k)) > 1e-9 {
				return e.withMessage("Must be a multiple of " + formatEditorNumber(e.Step)), false
			}
		}
		return "", true
	case EditChoice:
		for _, o := range e.Options {
			if trimmed == o {
				return "", true
			}
		}
		return e.withMessage("Pick one of the options"), false
	default:
		return "", true
	}
}

// withMessage returns the Editor's Message when set, else the default.
func (e CellEditor) withMessage(def string) string {
	if e.Message != "" {
		return e.Message
	}
	return def
}

// formatEditorNumber renders a bound or step the way Check messages show
// it: the shortest exact decimal, so 1 reads "1" and 0.5 reads "0.5".
func formatEditorNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// cellEditable reports whether column col edits in place: on a tree with
// declared columns, exactly when that column's Editor.Kind is not EditNone;
// on a tree with no declared columns (a list or outline whose only cell is
// the row label), when Tree.Editable is set. InDesigner and GridEdit keep
// their own rules and never consult this.
//
// **invariant:** this is the single place that reads Tree.Editable for cell
// building, so the table-wide flag and the per-column Editors cannot drift.
func (tt *Tree) cellEditable(col int) bool {
	return tt.cellEditableFor(nil, col)
}

// cellEditableFor is cellEditable for one node: the column must be
// editable as before and the cell must be writable for that node
// (Tree effective access, row access and field access all write).
func (tt *Tree) cellEditableFor(node *TreeNode, col int) bool {
	if node != nil && !tt.cellWritable(node, col) {
		return false
	}
	if tt.ReadOnly || tt.accessRead() {
		return false
	}
	if len(tt.columns) == 0 {
		return tt.Editable
	}
	if col < 0 || col >= len(tt.columns) {
		return false
	}
	return tt.columns[col].Editor.Kind != EditNone
}

// noteCellMessage re-lays and repaints the Tree after a cell's refusal
// message changed, so the composed message box appears, follows, or hides
// with the editing cell. Installed on every checked editable label through
// the Label's message callback.
func (tt *Tree) noteCellMessage() {
	tt.cellMsgLive = true
	tt.Layout(tt.Bounds())
	tt.Repaint()
}

// cellMessageTarget returns the cell a composed validation message anchors
// to and the message text: the editing Label reporting one, else the draft
// cell a refused draft check stopped on. Nil when nothing reports, so the
// box hides and leaves Children and the paint.
func (tt *Tree) cellMessageTarget() (core.Widget, string) {
	for _, n := range tt.cellRows() {
		maxCol := len(tt.columns)
		if maxCol == 0 {
			maxCol = 1
		}
		for col := 0; col < maxCol; col++ {
			if w, ok := tt.cells[cellKey{node: n, col: col}]; ok {
				if lbl, ok := w.(*Label); ok && lbl.IsEditing() {
					if msg := lbl.EditMessage(); msg != "" {
						return lbl, msg
					}
				}
			}
		}
	}
	if tt.draftErrMsg != "" && tt.draftNode != nil &&
		tt.draftErrCol >= 0 && tt.draftErrCol < len(tt.draftNode.Cells) {
		return tt.draftNode.Cells[tt.draftErrCol], tt.draftErrMsg
	}
	return nil, ""
}

// cellMessageLabel returns the composed validation message box, creating it
// on first use: a Caption Label on an ErrorContainer fill with the text in
// OnErrorContainer, padded Space(1) horizontally by Space(0.5) vertically —
// the same roles tooltips and chips compose from, never literals. The fill
// re-resolves from the active tokens on every layout while the box shows.
func (tt *Tree) cellMessageLabel(text string) *Label {
	if tt.cellMessage == nil {
		lbl := NewLabel(tt.ID()+"-cellmsg", text)
		lbl.Typography = theme.UITextStyleCaption
		lbl.SetShape(render.Soft)
		lbl.SetParent(tt)
		tt.cellMessage = lbl
	}
	lbl := tt.cellMessage
	if lbl.Text != text {
		lbl.SetText(text)
	}
	// Text tracks the theme through the token-bound field; the fill is a
	// layout-time literal from the same tokens (re-resolved here on every
	// layout while the box shows), so both follow a theme change.
	lbl.TextColor = theme.TokenColor(theme.ColorOnErrorContainer)
	tok := theme.Active().Tokens
	bg := tok.ErrorContainer
	lbl.SetStyle(&render.Style{
		BackgroundColor: &bg,
		Padding: render.Box{
			Left:   tok.Space(1),
			Top:    tok.Space(0.5),
			Right:  tok.Space(1),
			Bottom: tok.Space(0.5),
		},
	})
	return lbl
}

// layoutCellMessage positions the composed validation message left-aligned
// under its target cell's box — above it when the cell is in the last
// visible row and there is no room below — clipped to the body viewport.
// No-op when nothing reports a message.
func (tt *Tree) layoutCellMessage() {
	cell, text := tt.cellMessageTarget()
	if cell == nil || text == "" {
		tt.cellMsgLive = false
		return
	}
	lbl := tt.cellMessageLabel(text)
	vp := tt.bodyViewport()
	if vp.W <= 0 || vp.H <= 0 {
		lbl.Layout(render.Rect{})
		return
	}
	nat := lbl.Measure(render.Constraints{MaxW: vp.W, MaxH: 1 << 20})
	if nat.W <= 0 || nat.H <= 0 {
		lbl.Layout(render.Rect{})
		return
	}
	w := nat.W
	if w > vp.W {
		w = vp.W
	}
	x := cell.Bounds().X
	if x+w > vp.X+vp.W {
		x = vp.X + vp.W - w
	}
	if x < vp.X {
		x = vp.X
	}
	y := cell.Bounds().Y + cell.Bounds().H
	if y+nat.H > vp.Y+vp.H {
		// No room below: the box rides above the cell instead.
		y = cell.Bounds().Y - nat.H
	}
	if y < vp.Y {
		y = vp.Y
	}
	r := render.Rect{X: x, Y: y, W: w, H: nat.H}
	if r.Y+r.H > vp.Y+vp.H {
		r.H = vp.Y + vp.H - r.Y
	}
	if r.W <= 0 || r.H <= 0 {
		lbl.Layout(render.Rect{})
		return
	}
	// The corner comes from the label's own shape, the way tooltips and
	// chips resolve theirs.
	radius := theme.ShapeRadius(lbl.Shape(), r.W, r.H)
	if st := lbl.Style(); st == nil || st.BorderRadius != radius {
		cp := render.Style{}
		if st != nil {
			cp = *st
		}
		cp.BorderRadius = radius
		lbl.SetStyle(&cp)
	}
	lbl.Layout(r)
}

// drawCellMessage paints the composed validation message and, around a cell
// whose edit is refused, a 2px Tokens.Error ring (a draft refusal rings its
// draft cell the same way). A clean edit has no ring. The message box paints
// after the cells so it sits on top of them.
func (tt *Tree) drawCellMessage(target canvas.Surface, ds treeDrawState) {
	if !tt.cellMsgLive || tt.cellMessage == nil {
		return
	}
	cell, _ := tt.cellMessageTarget()
	if cell == nil {
		return
	}
	if lbl, ok := cell.(*Label); ok && lbl.IsEditing() {
		// Only a refused edit is ringed: the caret and selection already mark
		// the cell being edited, and the row may carry its own selected fill.
		if w := ds.tok.Space(0.5); w > 0 && lbl.EditMessage() != "" {
			render.DrawRoundedOutline(target, cell.Bounds(), 0, w, ds.tok.Error)
		}
	} else if tt.draftErrMsg != "" {
		if w := ds.tok.Space(0.5); w > 0 {
			render.DrawRoundedOutline(target, cell.Bounds(), 0, w, ds.tok.Error)
		}
	}
	tt.cellMessage.Draw(target)
}

// commitCell commits one cell edit through the active mutator after running
// the column Editor's Check. A refused value returns false and commits
// nothing, so the Label, dropdown, bulk edit and draft paths share one gate.
// Gantt bars keep their own path.
//
// **invariant:** the write goes by the column's Field when it has one and the
// mutator is a FieldUpdater (see dispatchCellWrite), else by column index.
func (tt *Tree) commitCell(node *TreeNode, col int, text string) bool {
	if tt.accessRead() || !tt.cellWritable(node, col) {
		return false
	}
	if col >= 0 && col < len(tt.columns) {
		if ed := tt.columns[col].Editor; ed.Kind != EditNone {
			if _, ok := ed.Check(text); !ok {
				return false
			}
		}
	}
	return tt.writeCell(node, col, text)
}

// writeCell hands one already-accepted cell value to the active mutator,
// reporting whether a mutator took it. A checkbox toggle commits "true" /
// "false" here, not through commitCell: the value is a bool whatever the
// column's Editor Kind, so a text Check ("Must be a number") has no say in
// it. InDesigner label commits write raw text here too, since the Designer
// edits any cell with no Editor check.
func (tt *Tree) writeCell(node *TreeNode, col int, text string) bool {
	if tt.accessRead() || !tt.cellWritable(node, col) {
		return false
	}
	m := tt.activeMutator()
	if m == nil {
		return false
	}
	tt.dispatchCellWrite(m, node, col, text)
	return true
}
