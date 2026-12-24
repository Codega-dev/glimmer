package inputs

import (
	"fmt"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SpaceField is glimmer's spacing input: a ComboBox of the theme's spacing rungs —
// each shown as "×3 · 12dp" (multiplier · resolved px) — with a trailing "Custom…"
// entry that reveals a raw-pixel NumberInput. A rung choice is theme-relative (it
// tracks SpacingBase); Custom is the off-scale escape. It is the spacing analogue of
// [ColorField] and the host's spacing-property editor. Composes ComboBox +
// NumberInput — no per-pixel drawing.
//
// Rung labels resolve their px against the active theme and re-label on a theme
// change, so the shown pixels track the base unit.
//
// An off-scale unit value (one not in SpacingScale) gets its own rung, inserted
// in units order and labelled "×<n> · <px>dp", kept while the value remains
// off-scale and dropped once the value moves back onto the scale or to Custom.
//
// It carries the shared field API, split across its two fields so the pair
// always reads as one: Label, HelperText, Error + ErrorText and Required go to
// the rung ComboBox's trigger (the visible field); Variant, Size, Enabled and
// ReadOnly go to both the ComboBox and the Custom NumberInput so the two match.
// SpaceField registers in the widget catalog with the shared field specs
// (Label, HelperText, ErrorText, Variant, Size, Required, ValidationMessage,
// ValidateOn, Error, Enabled, ReadOnly) so the inspector can read and write
// the field state it carries.
//
// **invariant:** the combo's selected rung always shows the current value
// (Custom when Raw).
// **invariant:** SpaceValue reflects the last committed value — a rung selection, a
// Custom px edit, or a programmatic SetSpaceValue.
// **invariant:** the px input is visible iff the current value is Raw (Custom mode).
//
// **events:** SubscribeChanged fires when the user picks a rung or edits Custom px.
type SpaceField struct {
	*core.BaseWidget

	combo *ComboBox
	num   *NumberInput

	value       theme.SpaceValue
	options     []string // combo option values in order (rung strings, then spaceFieldCustom)
	tempRungVal float64  // when > 0, the off-scale value that has a temp rung in options
	changed     core.Publisher[theme.SpaceValue]
	syncing     bool

	// autoMin is the Hints.Min this widget set for itself last, so an
	// owner's own SetMinSize is never overwritten.
	autoMin render.Size
}

// spaceFieldCustom is the ComboBox value of the trailing "Custom…" entry.
const spaceFieldCustom = "custom"

// NewSpaceField builds a SpaceField defaulting to 3 base units (the standard gap)
// from Build() (the space_field.glimmer.go declaration) and wires its behaviour.
// At read access it behaves and paints as read-only (no rung or custom edits).
func NewSpaceField(id string) *SpaceField {
	f := &SpaceField{BaseWidget: core.NewBaseWidget(id), value: theme.UnitsSpace(3)}
	f.SetSelf(f)
	f.Build()
	f.wire()

	f.rebuildOptions()
	f.syncFromValue()
	f.syncMin()
	f.AddUnmountCancel(theme.SubscribeThemeChange(func() {
		f.rebuildOptions()
		f.syncFromValue()
		f.syncMin()
	}))
	return f
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields and attaches the behaviour: rung/custom switching
// and value commits. It runs once from NewSpaceField; option rows rebuild
// through rebuildOptions().
func (f *SpaceField) wire() {
	id := f.ID()
	f.combo = core.FindByID(f, id+"_combo").(*ComboBox)
	f.num = core.FindByID(f, id+"_px").(*NumberInput)
	f.combo.SubscribeChanged(func(e ComboChangeEvent) { f.onCombo(e.Value) })
	f.num.SubscribeChanged(func(v float64) {
		if f.syncing {
			return
		}
		f.commit(theme.RawSpace(int(v)))
	})
}

// syncMin floors the intrinsic minimum at the natural size of the visible
// parts in the arrangement the widget uses: the rung ComboBox at its own
// minimum, plus the Custom NumberInput and the layout gap while the number
// box is shown. The floor is taken from the unconstrained naturals (not a
// possibly clamped Measure result) so a tight incoming constraint never
// lowers the declared minimum. An owner's own SetMinSize (a Hints.Min this
// widget did not write) is never overwritten.
func (f *SpaceField) syncMin() {
	if f.combo == nil || f.num == nil {
		return
	}
	if f.Hints.Min != (render.Size{}) && f.Hints.Min != f.autoMin {
		return
	}
	comboNat := f.combo.Measure(render.Constraints{})
	w, h := comboNat.W, comboNat.H
	if f.num.Base().IsVisible() {
		numNat := f.num.Measure(render.Constraints{})
		w += theme.Active().Tokens.Space(theme.GapUnitTight) + numNat.W
		if numNat.H > h {
			h = numNat.H
		}
	}
	m := render.Size{W: w, H: h}
	f.Hints.Min = m
	f.autoMin = m
}

// Measure floors the intrinsic minimum (see syncMin) and reports the
// layout's natural size; the Hints.Min floor keeps a shrinking parent from
// crushing the field below its ComboBox (and the Custom input while shown).
func (f *SpaceField) Measure(c render.Constraints) render.Size {
	f.syncMin()
	return f.BaseWidget.Measure(c)
}

// Layout keeps the intrinsic minimum current (see syncMin) and lays out the
// children through the horizontal layout Build declared.
func (f *SpaceField) Layout(r render.Rect) {
	f.syncMin()
	f.BaseWidget.Layout(r)
}

// rebuildOptions repopulates the combo from the current SpacingScale, labelling each
// rung with its resolved px, plus the trailing Custom entry.
func (f *SpaceField) rebuildOptions() {
	f.tempRungVal = 0 // drop temp rung so syncFromValue re-inserts it for the current value
	tk := theme.Active().Tokens
	opts := make([]ComboOption, 0, len(theme.SpacingScale)+1)
	f.options = f.options[:0]
	for _, m := range theme.SpacingScale {
		val := theme.UnitsSpace(m).String()
		opts = append(opts, ComboOption{Value: val, Label: fmt.Sprintf("×%s · %ddp", trimMult(m), tk.Space(m))})
		f.options = append(f.options, val)
	}
	opts = append(opts, ComboOption{Value: spaceFieldCustom, Label: "Custom…"})
	f.options = append(f.options, spaceFieldCustom)

	f.syncing = true
	f.combo.SetOptionPairs(opts)
	f.syncing = false
}

// trimMult formats a multiplier without a trailing ".0" ("3", "0.5").
func trimMult(m float64) string { return strconv.FormatFloat(m, 'g', -1, 64) }

func (f *SpaceField) onCombo(val string) {
	if f.syncing {
		return
	}
	if val == spaceFieldCustom {
		px := f.value.Resolve(theme.Active().Tokens)
		f.num.SetVisible(true)
		f.syncing = true
		f.num.SetValue(float64(px))
		f.syncing = false
		f.commit(theme.RawSpace(px))
		f.syncMin()
		return
	}
	f.num.SetVisible(false)
	if v, ok := theme.ParseSpaceValue(val); ok {
		f.commit(v)
	}
	f.syncMin()
}

// comboValueFor returns the combo option value that displays v: the Custom
// entry for a raw value, else the bare-units rung string (a named value
// resolves to its units, which is what its rung shows).
func comboValueFor(v theme.SpaceValue) string {
	if v.Raw {
		return spaceFieldCustom
	}
	return theme.UnitsSpace(v.Units).String()
}

func (f *SpaceField) commit(v theme.SpaceValue) {
	f.value = v
	if f.tempRungVal != 0 && (v.Raw || f.isOnScale(v.Units)) {
		// Dropping the off-scale rung shifts the options below it, so
		// re-select by value: the picked entry moved to a new index.
		f.dropTempRung()
		f.selectValue(comboValueFor(v))
	}
	f.syncMin()
	f.changed.Publish(v)
}

// syncFromValue selects the combo entry matching value and shows the px input in
// Custom mode — without emitting.
func (f *SpaceField) syncFromValue() {
	f.syncing = true
	if f.value.Raw {
		f.selectValue(spaceFieldCustom)
		f.num.SetVisible(true)
		f.num.SetValue(float64(f.value.Px))
		f.dropTempRung() // drop the off-scale rung when entering Custom
	} else {
		if !f.isOnScale(f.value.Units) {
			// Insert a temporary rung if this off-scale value doesn't have one yet.
			if f.tempRungVal != f.value.Units {
				f.dropTempRung()
				f.tempRungVal = f.value.Units
				f.insertTempRung(f.value.Units)
			}
			f.selectValue(theme.UnitsSpace(f.value.Units).String())
		} else {
			f.dropTempRung()
			// Match by units (not String) so named values find the correct rung.
			f.selectValue(theme.UnitsSpace(f.value.Units).String())
		}
		f.num.SetVisible(false)
	}
	f.syncing = false
	f.syncMin()
}

func (f *SpaceField) selectValue(val string) {
	for i, v := range f.options {
		if v == val {
			f.combo.SetSelected(i, true) // true = select (the second arg is selection state, not "emit")
			return
		}
	}
}

// isOnScale reports whether u matches a rung on the theme's SpacingScale.
func (f *SpaceField) isOnScale(u float64) bool {
	for _, m := range theme.SpacingScale {
		if u == m {
			return true
		}
	}
	return false
}

// insertTempRung adds a temporary rung for an off-scale value at its sorted
// position among the scale rungs and returns the index of the new entry.
func (f *SpaceField) insertTempRung(units float64) int {
	tk := theme.Active().Tokens
	idx := len(theme.SpacingScale) // default: after all scale rungs
	for i, m := range theme.SpacingScale {
		if units < m {
			idx = i
			break
		}
	}
	val := theme.UnitsSpace(units).String()
	label := fmt.Sprintf("×%s · %ddp", trimMult(units), tk.Space(units))
	// Insert the rung at its sorted position before the trailing Custom entry,
	// keeping f.options and the combo's pairs in the same order so
	// selectValue's index is valid for both.
	f.options = append(f.options, "")
	copy(f.options[idx+1:], f.options[idx:])
	f.options[idx] = val
	opts := make([]ComboOption, 0, len(theme.SpacingScale)+2)
	for i, m := range theme.SpacingScale {
		if i == idx {
			opts = append(opts, ComboOption{Value: val, Label: label})
		}
		opts = append(opts, ComboOption{Value: theme.UnitsSpace(m).String(), Label: fmt.Sprintf("×%s · %ddp", trimMult(m), tk.Space(m))})
	}
	if idx == len(theme.SpacingScale) {
		opts = append(opts, ComboOption{Value: val, Label: label})
	}
	opts = append(opts, ComboOption{Value: spaceFieldCustom, Label: "Custom…"})
	f.syncing = true
	f.combo.SetOptionPairs(opts)
	f.syncing = false
	return idx
}

// dropTempRung removes the temporary rung (if present) from options and the
// combo, restoring the scale-only option list.
func (f *SpaceField) dropTempRung() {
	if f.tempRungVal == 0 {
		return
	}
	idx := -1
	for i, v := range f.options {
		if v == theme.UnitsSpace(f.tempRungVal).String() {
			idx = i
			break
		}
	}
	if idx >= 0 {
		f.options = append(f.options[:idx], f.options[idx+1:]...)
	}
	tk := theme.Active().Tokens
	opts := make([]ComboOption, 0, len(theme.SpacingScale)+1)
	for _, m := range theme.SpacingScale {
		v := theme.UnitsSpace(m).String()
		opts = append(opts, ComboOption{Value: v, Label: fmt.Sprintf("×%s · %ddp", trimMult(m), tk.Space(m))})
	}
	opts = append(opts, ComboOption{Value: spaceFieldCustom, Label: "Custom…"})
	f.syncing = true
	f.combo.SetOptionPairs(opts)
	f.syncing = false
	f.tempRungVal = 0
}

// SetLabel sets the floating border label shown on the rung combo (the field's
// caption), matching the labelled ComboBox / NumberInput fields.
func (f *SpaceField) SetLabel(s string) { f.combo.SetLabel(s) }

// Label returns the rung combo's label.
func (f *SpaceField) Label() string { return f.combo.Label() }

// SetHelperText sets the helper text shown below the rung combo.
func (f *SpaceField) SetHelperText(s string) { f.combo.SetHelperText(s) }

// HelperText returns the rung combo's helper text.
func (f *SpaceField) HelperText() string { return f.combo.HelperText() }

// SetErrorText sets the error text the rung combo shows while Error is on.
func (f *SpaceField) SetErrorText(s string) { f.combo.SetErrorText(s) }

// SetError toggles the rung combo's error state (the 2px Error ring).
func (f *SpaceField) SetError(v bool) { f.combo.SetError(v) }

// SetRequired marks the rung combo's label required: Validate rejects an empty
// selection.
func (f *SpaceField) SetRequired(v bool) { f.combo.SetRequired(v) }

// Required reports whether the field is marked required.
func (f *SpaceField) Required() bool { return f.combo.Required() }

// Error reports whether the field shows its error state (the rung combo's).
func (f *SpaceField) Error() bool { return f.combo.Error() }

// ErrorText returns the error text the rung combo shows while Error is on.
func (f *SpaceField) ErrorText() string { return f.combo.ErrorText() }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses the required message.
func (f *SpaceField) ValidationMessage() string { return f.combo.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the default.
func (f *SpaceField) SetValidationMessage(s string) { f.combo.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss.
func (f *SpaceField) ValidateOn() ValidateTrigger { return f.combo.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (f *SpaceField) SetValidateOn(v ValidateTrigger) { f.combo.SetValidateOn(v) }

// Validate runs the field's checks through the rung combo: a required field
// may not be empty (no selection). The error, its text and the owned-error
// bookkeeping all live on that combo, so blur and live re-checks behave
// exactly as they do for a plain ComboBox.
func (f *SpaceField) Validate() bool { return f.combo.Validate() }

// SetEnabled toggles both fields' enabled state, so a disabled SpaceField
// opens no rung list and hides the Custom input's steppers.
func (f *SpaceField) SetEnabled(v bool) {
	f.combo.SetEnabled(v)
	f.num.SetEnabled(v)
}

// Enabled reports whether the field is enabled (true by default).
func (f *SpaceField) Enabled() bool { return f.combo.Enabled() }

// SetReadOnly toggles both fields' read-only state.
func (f *SpaceField) SetReadOnly(v bool) {
	f.combo.SetReadOnly(v)
	f.num.SetReadOnly(v)
}

// ReadOnly reports whether the field is read-only.
func (f *SpaceField) ReadOnly() bool { return f.combo.ReadOnly() }

// SetVariant sets both fields' chrome variant (Outlined / Filled / Bare).
func (f *SpaceField) SetVariant(v theme.TextInputVariant) {
	f.combo.SetVariant(v)
	f.num.SetVariant(v)
	f.syncMin()
}

// Variant returns the field chrome variant.
func (f *SpaceField) Variant() theme.TextInputVariant { return f.combo.Variant() }

// SetSize sets both fields' Size (Small / Medium / Large), so the rung combo and
// the Custom px input stay the same height.
func (f *SpaceField) SetSize(s theme.TextInputSize) {
	f.combo.SetSize(s)
	f.num.SetSize(s)
	f.syncMin()
}

// Size returns the field chrome Size (Small / Medium / Large): the rung combo's
// Size, which SetSize keeps in step with the Custom px input's.
func (f *SpaceField) Size() theme.TextInputSize { return f.combo.Size() }

// UseCellVariant shrinks both fields when the Tree mounts the widget as a
// cell: a Medium field fills the default row and touches both dividers, so
// the in-cell density contract renders fields Small (owner decision
// 2026-12-07). An explicit Small or Large is the author's choice and is
// kept — Medium is the zero value and reads as unset.
//
// **invariant:** UseCellVariant is idempotent — Small stays Small, Large
// stays Large.
func (f *SpaceField) UseCellVariant() {
	if f.Size() == theme.TextInputSizeMedium {
		f.SetSize(theme.TextInputSizeSmall)
	}
}

// SpaceValue returns the last committed value.
func (f *SpaceField) SpaceValue() theme.SpaceValue { return f.value }

// SetSpaceValue seeds the field from a [theme.SpaceValue] without emitting.
func (f *SpaceField) SetSpaceValue(v theme.SpaceValue) {
	f.value = v
	f.syncFromValue()
}

// SubscribeChanged subscribes to user-initiated value changes (rung picks and
// Custom px edits). It returns a cancel function that unsubscribes the
// callback.
func (f *SpaceField) SubscribeChanged(fn func(theme.SpaceValue)) func() {
	return f.changed.Subscribe(fn)
}

var _ core.Widget = (*SpaceField)(nil)
