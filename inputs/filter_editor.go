package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// FilterEditorLayout selects how a [FilterEditor] arranges its operator picker
// and value field — the editor's variant (see [FilterEditor.SetVariant]). Both
// shapes edit the same ColumnFilter and offer the same operators; only the
// chrome differs.
type FilterEditorLayout int

const (
	// FilterEditorStacked is the panel shape: the operator set as a radio list
	// with the value field under it. Used by the column funnel and the chip
	// bar, whose editors live in a popover with room to show every operator.
	FilterEditorStacked FilterEditorLayout = iota
	// FilterEditorInline is the row shape: the operator as a compact dropdown
	// beside the value field. Used where a filter is edited inside a form row
	// (a design-time authoring surface) rather than a popover.
	FilterEditorInline
)

// FilterEditor is the operator + value control at the heart of column
// filtering: an operator picker above (stacked) or beside (inline) a value
// field — an autocomplete combo when the column supplies a known value set,
// else free text. It exposes the edited ColumnFilter and a change signal; it
// owns no buttons and no apply/clear semantics. The host (the funnel popup, the
// filter bar's add/edit popover, a consumer's filter-authoring row) composes
// those around it.
//
// The operator set is passed in (see [FilterOpsFor]) so the editor only ever
// offers operators that make sense for the column — a single-operator column
// hides the picker entirely and just shows the value. A host that authors
// filters into a model of its own passes the subset that model can express;
// sharing [FilterOpsFor] is what keeps a design-time filter vocabulary and the
// runtime funnel from drifting apart.
//
// The operators need two different value shapes, so the editor builds both and
// shows the one the selected operator needs: the scalar operators ("contains",
// "is", "is greater than") edit a single value in valBox/valEd, while the set
// operators ("is one of", "is not one of") edit a list in the multi-select
// valSet. The hidden field collapses out of the layout, so the panel is the
// same size it would be with only one.
//
// **invariant:** exactly one of valBox / valEd is non-nil for the editor's
// lifetime — fixed by the latest NewFilterEditor or SetOperands.
// **invariant:** valSet is non-nil iff ops contains a set operator.
// **invariant:** exactly one value field is visible — valSet while selectedOp
// is a set operator, the scalar field otherwise (syncValueField owns this).
// **invariant:** at most one operator control exists, and which one matches the
// editor's layout — opPick when stacked, opCombo when inline. Both are nil iff
// len(ops) <= 1; selectedOp then returns ops[0].
//
// **invariant:** the editor keeps a legible Space-based minimum, so an editor
// built from the catalog measures non-zero under tight constraints.
type FilterEditor struct {
	*core.BaseWidget

	ops     []FilterOp
	opts    []ComboOption
	lay     FilterEditorLayout
	opPick  *RadioButton
	opCombo *ComboBox
	valEd   *TextInput
	valBox  *ComboBox
	valSet  *ComboBox

	changed   core.Publisher[ColumnFilter]
	submitted core.Publisher[struct{}]
}

// FilterEditor size floor in Space multiples: below this the editor collapses
// and a palette drop preview is invisible.
const (
	filterEditorMinWMult = 32
	filterEditorMinHMult = 12
)

// NewFilterEditor builds the editor for one column in the panel shape (the
// operator set as a radio list above the value field); SetVariant switches it
// to the row shape. ops is the operator set the column offers ([FilterOpsFor]
// of its FilterKind); opts is its value set (nil → free text). init seeds the
// operator and value.
func NewFilterEditor(id string, ops []FilterOp, opts []ComboOption, init ColumnFilter) *FilterEditor {
	if len(ops) == 0 {
		ops = []FilterOp{FilterEquals}
	}
	e := &FilterEditor{BaseWidget: core.NewBaseWidget(id), ops: ops, opts: opts}
	e.SetMinSize(theme.Active().Tokens.Space(filterEditorMinWMult), theme.Active().Tokens.Space(filterEditorMinHMult))
	e.populate(init)
	return e
}

// Variant reports the editor's shape.
func (e *FilterEditor) Variant() FilterEditorLayout { return e.lay }

// SetVariant switches the editor between the panel (FilterEditorStacked) and
// row (FilterEditorInline) shapes, rebuilding the operator control and value
// fields with the edited filter carried across. It returns e so a
// construction can chain it: NewFilterEditor(…).SetVariant(FilterEditorInline).
func (e *FilterEditor) SetVariant(lay FilterEditorLayout) *FilterEditor {
	if lay == e.lay {
		return e
	}
	cur := e.Filter()
	for _, c := range append([]core.Widget(nil), e.Children()...) {
		e.RemoveChild(c)
	}
	e.opPick, e.opCombo, e.valEd, e.valBox, e.valSet = nil, nil, nil, nil, nil
	e.lay = lay
	e.populate(cur)
	e.Repaint()
	return e
}

// SetOperands replaces the operator set and the value set and rebuilds the
// editor's controls for them, seeded from init — the column a host edits
// changed. Subscribers of Changed and Submitted stay subscribed: they
// belong to the editor, not to the controls it rebuilds. An empty ops
// means FilterEquals alone, as in NewFilterEditor.
func (e *FilterEditor) SetOperands(ops []FilterOp, opts []ComboOption, init ColumnFilter) {
	if len(ops) == 0 {
		ops = []FilterOp{FilterEquals}
	}
	for _, c := range append([]core.Widget(nil), e.Children()...) {
		e.RemoveChild(c)
	}
	e.opPick, e.opCombo, e.valEd, e.valBox, e.valSet = nil, nil, nil, nil, nil
	e.ops, e.opts = ops, opts
	e.populate(init)
	e.Repaint()
}

// populate builds the editor's children for its current shape, seeded from
// init. Called by the constructor and again by SetVariant over an emptied
// editor.
func (e *FilterEditor) populate(init ColumnFilter) {
	lay, ops, opts := e.lay, e.ops, e.opts
	e.Build()
	if lay == FilterEditorInline {
		e.buildShellInline()
	}
	if len(ops) > 1 {
		labels := make([]string, len(ops))
		for i, op := range ops {
			labels[i] = FilterOpLabel(op)
		}
		if lay == FilterEditorInline {
			e.opCombo = NewComboBox(e.ID()+"-op", labels)
			e.opCombo.Selected = opIndex(ops, init.Op)
			e.opCombo.SubscribeChanged(func(ComboChangeEvent) {
				e.syncValueField()
				e.publish()
			})
		} else {
			e.opPick = NewRadioButton(e.ID()+"-op", labels)
			e.opPick.Size = SelectableSizeSmall
			e.opPick.SelectedIndex = opIndex(ops, init.Op)
			e.opPick.SubscribeChanged(func(RadioChangeEvent) {
				e.syncValueField()
				e.publish()
			})
		}
	}

	if len(opts) > 0 {
		e.valBox = NewComboBox(e.ID()+"-val", nil)
		e.valBox.SetComboVariant(ComboAutocomplete)
		e.valBox.SetOptionPairs(opts)
		e.valBox.keepChipOrder()
		e.valBox.SetPlaceholder("value")
		e.valBox.MinWidth = 0 // hug the panel width rather than the 180px combo floor
		e.valBox.SubscribeChanged(func(ComboChangeEvent) { e.publish() })
	} else {
		e.valEd = NewTextInput(e.ID() + "-val")
		e.valEd.SetPlaceholder("value")
		e.valEd.SubscribeChanged(func(string) { e.publish() })
		e.valEd.SubscribeSubmitted(func() { e.submitted.Publish(struct{}{}) })
	}
	if hasSetOp(ops) {
		e.valSet = NewComboBox(e.ID()+"-set", nil)
		// A column with a known value set picks its members from the list; one
		// without still needs a way to build a list, so it accepts typed values
		// as chips rather than offering an empty dropdown.
		if len(opts) > 0 {
			e.valSet.SetComboVariant(ComboAutocomplete)
			e.valSet.SetOptionPairs(opts)
			e.valSet.keepChipOrder()
		} else {
			e.valSet.SetComboVariant(ComboFreeSolo)
		}
		e.valSet.Multiple = true
		e.valSet.SetPlaceholder("values")
		e.valSet.MinWidth = 0 // hug the panel width rather than the 180px combo floor
		e.valSet.SubscribeMultiChanged(func([]string) { e.publish() })
	}
	e.SetValue(init.Value)
	e.setValues(init.Values)

	if pick := e.opPicker(); pick != nil {
		e.AddChild(pick)
	}
	// A row shares one line, so the value field takes the slack the operator
	// dropdown leaves; stacked, each field already owns its own full-width row.
	if lay == FilterEditorInline {
		e.scalarWidget().Base().SetStretch(1, 0)
		if e.valSet != nil {
			e.valSet.SetStretch(1, 0)
		}
	}
	e.AddChild(e.scalarWidget())
	if e.valSet != nil {
		e.AddChild(e.valSet)
	}
	e.syncValueField()
}

// buildShellInline re-establishes the row-shaped shell over Build: the
// operator as a compact dropdown beside the value field. Same edited value
// as the panel shape — it is the shape for a filter edited inside a form
// row.
func (e *FilterEditor) buildShellInline() {
	tok := theme.Active().Tokens
	e.SetLayout(layout.NewHorizontalLayout(tok.Space(1)))
	e.SetLayoutCrossAlign(core.AlignCenter)
}

// opPicker returns the operator control this editor built, or nil when the
// column offers a single operator (and so needs no picker).
func (e *FilterEditor) opPicker() core.Widget {
	if e.opPick != nil {
		return e.opPick
	}
	if e.opCombo != nil {
		return e.opCombo
	}
	return nil
}

// hasSetOp reports whether ops offers an operator that filters against a list
// of values, i.e. whether the editor needs its multi-select value field.
func hasSetOp(ops []FilterOp) bool {
	for _, op := range ops {
		if op.IsSet() {
			return true
		}
	}
	return false
}

// syncValueField shows the value field the selected operator needs and hides
// the other. Switching operators carries the operand across — the value the
// user already picked becomes the first member of the set, and a one-member
// set collapses back to the single value — so flipping "is" to "is one of" to
// compare a shortlist doesn't make them start over.
func (e *FilterEditor) syncValueField() {
	if e.valSet == nil {
		return
	}
	set := e.selectedOp().IsSet()
	if set && len(e.valSet.Values()) == 0 {
		if v := e.value(); v != "" {
			e.valSet.SetValues([]string{v})
		}
	} else if !set && e.value() == "" {
		if vals := e.valSet.Values(); len(vals) > 0 {
			e.SetValue(vals[0])
		}
	}
	e.scalarWidget().Base().SetVisible(!set)
	e.valSet.SetVisible(set)
	e.Repaint()
}

// opIndex returns op's position in ops, or 0 (the first/default operator) when
// op isn't offered for this column — e.g. a stale "contains" reused on a number
// column falls back to its first operator.
func opIndex(ops []FilterOp, op FilterOp) int {
	for i, o := range ops {
		if o == op {
			return i
		}
	}
	return 0
}

// scalarWidget returns the single-value editor (combo or free text) as a
// Widget — the field the non-set operators edit.
func (e *FilterEditor) scalarWidget() core.Widget {
	if e.valBox != nil {
		return e.valBox
	}
	return e.valEd
}

// value returns the machine value to filter on: the combo's committed option
// Value, or the free-text input's text.
func (e *FilterEditor) value() string {
	if e.valBox != nil {
		return e.valBox.Value()
	}
	return e.valEd.Text()
}

// SetValue seeds the single-value field — by machine value for the option combo
// (its trigger shows the matching option's label), by text for free entry. It
// seeds only: no Changed is published, so a host reseeding an editor it owns
// doesn't echo the write back into its own persist path.
func (e *FilterEditor) SetValue(s string) {
	if e.valBox != nil {
		e.valBox.SetValue(s)
		return
	}
	e.valEd.SetText(s)
}

// HasValuePicker reports whether the single-value field picks from the column's
// known values (an option combo) rather than taking free text. Fixed at
// construction by whether the editor was given a value set, so a host can tell
// a "pick a status" clause from a "type a title" one without reaching inside.
func (e *FilterEditor) HasValuePicker() bool { return e.valBox != nil }

// setValues seeds the multi-select value field (a no-op for a column offering
// no set operator, which has none).
func (e *FilterEditor) setValues(vals []string) {
	if e.valSet != nil {
		e.valSet.SetValues(vals)
	}
}

// selectedOp returns the chosen operator — the single offered one when there is
// no picker, else the picked one (the radio list's selection when stacked, the
// dropdown's when inline).
func (e *FilterEditor) selectedOp() FilterOp {
	i := -1
	switch {
	case e.opPick != nil:
		i = e.opPick.SelectedIndex
	case e.opCombo != nil:
		i = e.opCombo.Selected
	default:
		return e.ops[0]
	}
	if i < 0 || i >= len(e.ops) {
		i = 0
	}
	return e.ops[i]
}

// Filter returns the currently-edited operator + operand, reading whichever
// value field that operator uses.
func (e *FilterEditor) Filter() ColumnFilter {
	op := e.selectedOp()
	if op.IsSet() && e.valSet != nil {
		return ColumnFilter{Op: op, Values: e.valSet.Values()}
	}
	return ColumnFilter{Op: op, Value: e.value()}
}

func (e *FilterEditor) publish() { e.changed.Publish(e.Filter()) }

// SubscribeChanged registers fn for live edits (operator change or value
// change/pick), receiving the current ColumnFilter.
func (e *FilterEditor) SubscribeChanged(fn func(ColumnFilter)) func() {
	return e.changed.Subscribe(fn)
}

// SubscribeSubmitted registers fn for an Enter keypress in the free-text value
// field (never fires for the combo path). Hosts wire this to their Apply.
func (e *FilterEditor) SubscribeSubmitted(fn func()) func() {
	return e.submitted.Subscribe(func(struct{}) { fn() })
}
