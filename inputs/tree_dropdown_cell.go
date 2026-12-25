package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// CellClickConsumer is implemented by a cell widget that owns its own click —
// an interactive in-cell affordance (a Button in an action column, an in-cell
// dropdown) the user operates in place. When a press lands on such a cell the
// Tree skips its row select/activate, so operating the control doesn't double
// as a row click. Consulted only for cells; a widget implementing it outside a
// tree cell is unaffected.
//
// **invariant:** ConsumesCellClick reports a stable per-type answer — a widget
// type either always owns its cell click or never does; the Tree may query it
// once per cached cell and rely on the result not flipping between paints.
type CellClickConsumer interface {
	ConsumesCellClick() bool
}

// cellConsumesClick reports whether the cell at (node, col) owns its own click
// and should suppress the Tree's row select/activate — the press is operating
// an in-cell control (button, dropdown), not selecting the row.
func (tt *Tree) cellConsumesClick(node *TreeNode, col int) bool {
	if node == nil || col < 0 {
		return false
	}
	if c, ok := tt.cellFor(node, col).(CellClickConsumer); ok {
		return c.ConsumesCellClick()
	}
	return false
}

// CellDropdown describes an in-cell dropdown editor for one (node, col),
// supplied by a host through Tree.Designer.CellDropdownFor.
//
// **invariant:** Options carries (machine value, label) pairs; a committed pick
// commits the chosen option's Value, never its Label.
// **invariant:** Value is the row's current machine value. When Value is not
// among Options (a host whose options are "legal next choices" — e.g. the
// workflow transitions out of the current state — rather than every value),
// Display is the trigger text so the current value still reads; when Value is
// among Options, Display is ignored.
// **invariant:** Disabled true, or no Options, means the cell renders
// read-only (options still loading, nothing to choose, or nothing to commit
// through): a Label, not an inert dropdown.
// **invariant:** a dropdown cell sorts by the text it shows, so the host's
// CellDropdownFor must reflect a committed value by the time UpdateCell
// returns; otherwise the re-placed row sorts by the old value.
type CellDropdown struct {
	Options  []ComboOption
	Value    string
	Display  string
	Disabled bool

	// BulkPrompt, when set, is what the bulk edit panel's field reads before a
	// pick, in place of the shared value or "Mixed". A host whose options are
	// moves rather than values sets it ("Choose a move…").
	BulkPrompt string
	// BulkNone is what the bulk edit panel reads when the selected rows share
	// no option. Empty uses the panel's generic text.
	BulkNone string
}

// cellDropdown resolves the in-cell dropdown for (node, col): the column's
// own declared Editor first, then the host's CellDropdownFor hook — the
// same precedence defaultCellFor builds with, so bulk edit (which reads
// through here too) offers a Choice column with no hook. Nil when neither
// answers. The Editor form offers one option per Options entry (each its
// own label) over the cell's raw text; the hook form is the host's
// descriptor verbatim.
//
// **invariant:** Editor outranks the hook, the way templates and value
// icons already outrank it: a static list in the column wins over host code.
func (tt *Tree) cellDropdown(node *TreeNode, col int) *CellDropdown {
	if col >= 0 && col < len(tt.columns) {
		if ed := tt.columns[col].Editor; ed.Kind == EditChoice {
			opts := make([]ComboOption, len(ed.Options))
			for i, o := range ed.Options {
				opts[i] = ComboOption{Value: o, Label: o}
			}
			return tt.styleChipDropdown(col, &CellDropdown{Options: opts, Value: tt.cellDisplayText(node, col)})
		}
	}
	if tt.Designer.CellDropdownFor != nil {
		return tt.styleChipDropdown(col, tt.Designer.CellDropdownFor(node, col))
	}
	return nil
}

// styleChipDropdown decorates every option of dd through decorateOption when col
// is a chip column (ValueStyleChip), keeping Options order, so the open
// dropdown lists the chips the display cell draws. A current value that is not
// among the options joins at the end as a neutral chip option, so the trigger
// still reads it as a chip. Commits are unchanged: the option's Value. Other
// columns, and a nil dd, are returned as they are.
func (tt *Tree) styleChipDropdown(col int, dd *CellDropdown) *CellDropdown {
	if dd == nil || col < 0 || col >= len(tt.columns) || tt.columns[col].ValueStyle != ValueStyleChip {
		return dd
	}
	out := *dd
	out.Options = make([]ComboOption, len(dd.Options), len(dd.Options)+1)
	found := false
	for i, o := range dd.Options {
		out.Options[i] = tt.decorateOption(col, o)
		if o.Value == dd.Value {
			found = true
		}
	}
	if !found && strings.TrimSpace(dd.Value) != "" {
		extra := tt.valueOption(col, dd.Value)
		if dd.Display != "" {
			extra.Label = dd.Display
		}
		out.Options = append(out.Options, extra)
	}
	return &out
}

// dropdownReadOnly reports whether a dropdown cell has nothing to offer:
// Disabled (options still loading), no Options (nothing to choose), or no
// active mutator (nothing to commit through). Such a cell renders a Label, not
// an inert dropdown — the "no dead controls" rule.
func (tt *Tree) dropdownReadOnly(dd *CellDropdown) bool {
	return tt.accessRead() || dd.Disabled || len(dd.Options) == 0 || tt.activeMutator() == nil
}

// dropdownCellReadOnly reports whether the dropdown at (node, col)
// renders read-only, adding the per-row access gate to
// dropdownReadOnly.
func (tt *Tree) dropdownCellReadOnly(node *TreeNode, col int, dd *CellDropdown) bool {
	return tt.dropdownReadOnly(dd) || !tt.cellWritable(node, col)
}

// dropdownCell builds the in-cell editor for a column the host marked as
// a dropdown via Designer.CellDropdownFor: a compact ComboBox over the option
// pairs whose committed pick routes through the active mutator's UpdateCell,
// mirroring boolCell's checkbox commit. When the dropdown has nothing to offer
// (dropdownReadOnly — Disabled, no Options, or no mutator to commit through) it
// renders a read-only Label instead of an inert control, so a row never shows a
// dropdown it can't use; the host reruns CellDropdownFor (via
// InvalidateColumnCells) once options land.
//
// A committed pick in the active sort column re-places the row at once (an
// in-memory refresh, since the cell sorts by the text it shows); when the sort
// is pushed to the source, the source owns the order and the host's reload
// re-places the row.
func (tt *Tree) dropdownCell(node *TreeNode, col int, dd *CellDropdown) core.Widget {
	if tt.cellHidden(node, col) {
		return tt.lockCell(node, col)
	}
	if tt.dropdownCellReadOnly(node, col, dd) {
		lbl := NewLabel(tt.cellID(node, col), tt.dropdownShownText(dd))
		if tt.CellTruncate == TruncateWrap {
			lbl.Wrap = true
		} else {
			lbl.Truncate = tt.CellTruncate
		}
		lbl.SetSelectable(true)
		return lbl
	}
	cb := NewComboBox(tt.cellID(node, col), nil)
	cb.SetOptionPairs(dd.Options)
	cb.keepChipOrder() // a chip column lists its options in Options order
	// SetValue records the matching option index (or -1 when Value is off-list,
	// e.g. a transitions dropdown whose options are the next states, not the
	// current one). Do it after SetOptionPairs so the index resolves.
	cb.SetValue(dd.Value)
	if dd.Display != "" {
		// The options are choices on the current value, not the value set, so a
		// -1 selection must still show the current label rather than blank.
		opts, display := dd.Options, dd.Display
		cb.RenderValue = func(sel []int) string {
			if len(sel) > 0 && sel[0] >= 0 && sel[0] < len(opts) {
				return opts[sel[0]].Label
			}
			return display
		}
	}
	cb.SubscribeChanged(func(ev ComboChangeEvent) {
		if ev.Value == dd.Value { // re-picking the current value is a no-op
			return
		}
		// One commit gate: the Editor's Check runs in commitCell, so a
		// Choice column refuses an off-list value instead of committing it.
		if tt.commitCell(node, col, ev.Value) {
			tt.staleTotals() // the committed value may be counted by the totals row
			// The cell sorts by the text it shows, which the commit just
			// changed: re-place the row. Not Reload — a refetch would race the
			// host's asynchronous write and bring the old value back. A source
			// that owns the order re-places the row on the host's reload.
			if tt.sortActive() && col == tt.SortColumn && !(tt.source != nil && tt.srcQuery.sortPushed) {
				tt.refresh()
			}
		}
	})
	return cb
}

// dropdownShownText is the one definition of the text a dropdown cell shows.
// A read-only cell (dropdownReadOnly) shows dropdownDisplayText; an enabled
// cell shows the label of the option matching Value, else Display, else the raw
// Value. The sort key of a dropdown column is this text.
func (tt *Tree) dropdownShownText(dd *CellDropdown) string {
	if tt.dropdownReadOnly(dd) {
		return dropdownDisplayText(dd)
	}
	for _, o := range dd.Options {
		if o.Value == dd.Value {
			return o.Label
		}
	}
	if dd.Display != "" {
		return dd.Display
	}
	return dd.Value
}

// dropdownDisplayText is the text a read-only dropdown cell shows: the
// explicit Display, else the current value's label from Options, else the raw
// value.
func dropdownDisplayText(dd *CellDropdown) string {
	if dd.Display != "" {
		return dd.Display
	}
	for _, o := range dd.Options {
		if o.Value == dd.Value {
			return o.Label
		}
	}
	return dd.Value
}

// InvalidateColumnCells drops every cached cell widget in col so the next paint
// rebuilds them through CellFor / CellFromType / CellDropdownFor. A host calls
// it on the UI goroutine when a column's per-row inputs change out of band —
// e.g. async dropdown options arriving after the first paint. Mirrors the
// private invalidation applyCellType does on a cell-type change.
func (tt *Tree) InvalidateColumnCells(col int) {
	for k, w := range tt.cells {
		if k.col == col {
			if lbl, ok := w.(*Label); ok {
				discardEditGate(lbl)
			}
			delete(tt.cells, k)
			tt.staleChildOrder()
		}
	}
	// The dropped cells were what the cached content widths and row heights
	// were measured from; keeping either would lay the replacements out at
	// the old cells' geometry.
	tt.invalidateCellMetrics()
	tt.Layout(tt.Bounds())
	tt.Repaint()
}
