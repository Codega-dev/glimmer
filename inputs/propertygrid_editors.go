package inputs

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// propertySecretMask is the fixed text a read-only Secret row shows when it
// carries no Note. It is never derived from the value: eight bullets, the
// rune TextInput masks with.
const propertySecretMask = "••••••••"

// propertyIconNone is the first option an icon combo offers: picking it
// clears the field's icon name.
const propertyIconNone = "(none)"

// propertyListItems splits a comma-separated list field's text into its
// items: split on ",", trim each, drop empties. It returns a non-nil empty
// slice for no items, so a subscriber's type switch on []string always
// matches. The list is one text field of comma-separated items (items never
// contain commas), not an item list with add and delete buttons: every edit
// is a keystroke so the editor keeps focus.
func propertyListItems(s string) []string {
	items := []string{}
	for _, part := range strings.Split(s, ",") {
		if item := strings.TrimSpace(part); item != "" {
			items = append(items, item)
		}
	}
	return items
}

// propertyIconOptions lists an icon field's choices: "(none)" first, then
// every name the active provider resolves, so an icon field can only pick a
// glyph that resolves.
func propertyIconOptions() []string {
	options := []string{propertyIconNone}
	if provider := theme.Active().Icons; provider != nil {
		options = append(options, provider.Names()...)
	}
	return options
}

// propertyValueLabel is a read-only value cell: the value in its catalog
// string form (fmt.Sprint when the field type cannot carry it), in the
// Caption role. A read-only row shows text, never a disabled editor.
func propertyValueLabel(id string, row PropertyRow) core.Widget {
	text, ok := catalog.EncodeFieldValue(row.Field, row.Value)
	if !ok {
		text = fmt.Sprint(row.Value)
	}
	label := NewLabel(id, text)
	label.Typography = theme.UITextStyleCaption
	return label
}

// propertyGradientCellLook gives a GradientEditor the look of the grid's
// FieldColor cell: the cell's field size, and the bare variant on every part
// that has one. The stop rows' offset fields and the angle field are text
// inputs, so they sit flush in the cell; the buttons and the direction preset
// group carry no bare variant and keep their own Small sizing.
//
// It is idempotent, and the cell re-runs it on every publication: a stop
// added after mount builds its row with the field default, which would
// otherwise leave one outlined field among bared ones.
func propertyGradientCellLook(ed *GradientEditor, size theme.TextInputSize) {
	ed.angleField.SetVariant(theme.TextInputBare)
	ed.angleField.SetSize(size)
	for _, r := range ed.rows {
		r.offset.SetVariant(theme.TextInputBare)
		r.offset.SetSize(size)
	}
}

// propertyGradientEqual compares two GradientValues by value: GradientValue
// carries a slice, so == is not enough. GradientStopValue and the ColorValue
// inside it are comparable structs, so a stop comparison is a plain !=.
func propertyGradientEqual(a, b theme.GradientValue) bool {
	if a.Angle != b.Angle || len(a.Stops) != len(b.Stops) {
		return false
	}
	for i := range a.Stops {
		if a.Stops[i] != b.Stops[i] {
			return false
		}
	}
	return true
}

// valueCell is the one place a PropertyGrid maps a field type to an editor.
// FieldBool shows a checkbox (disabled when the row is read-only).
// FieldString shows one of three string forms, in order: a masked secret
// (bullets, never seeded with Value, Note as the placeholder; read-only,
// Note or a fixed mask), a comma-separated list field as one text input of
// items published as []string, or a free-solo combo over the field's
// Options; otherwise a plain text input. FieldInt, FieldFloat and FieldDim
// show right-aligned text inputs parsed through catalog.DecodeFieldValue —
// text that does not decode publishes nothing. FieldEnum shows a combo over
// the options' labels, publishing the picked option's Go value. FieldColor
// shows a ColorField. FieldGradient shows a GradientEditor, publishing each
// edit mapped back over the row's value: the stops the edit did not touch
// keep their token binding and exact Opacity. FieldIcon shows an
// autocomplete combo over the theme's resolvable icon names. Every other
// type, FieldFunc included, shows read-only text.
func (g *PropertyGrid) valueCell(id string, row PropertyRow) core.Widget {
	publish := func(v any) {
		if g.accessRead() {
			return
		}
		g.edited.Publish(PropertyEdited{Key: row.Key, Field: row.Field.Name, Value: v})
	}
	size := theme.TextInputSizeMedium
	if g.density == PropertyGridCompact {
		size = theme.TextInputSizeSmall
	}

	switch row.Field.Type {
	case catalog.FieldBool:
		box := NewCheckbox(id, []string{""})
		box.SetChecked(row.Value == true)
		box.Enabled = !row.ReadOnly && !g.accessRead()
		if !row.ReadOnly && !g.accessRead() {
			box.SubscribeChanged(func(sel []int) {
				publish(len(sel) > 0 && sel[0] == 0)
			})
		}
		return box

	case catalog.FieldString:
		if row.Secret && (row.ReadOnly || g.accessRead()) {
			text := row.Note
			if text == "" {
				text = propertySecretMask
			}
			label := NewLabel(id, text)
			label.Typography = theme.UITextStyleCaption
			return label
		}
		if row.Secret {
			input := NewTextInput(id)
			input.SetVariant(theme.TextInputBare)
			input.SetSize(size)
			input.SetType(theme.TextInputTypePassword)
			if row.Note != "" {
				input.SetPlaceholder(row.Note)
			}
			input.SubscribeChanged(func(s string) { publish(s) })
			return input
		}
		if _, isList := row.Field.Default.([]string); isList {
			items, _ := row.Value.([]string)
			joined := strings.Join(items, ", ")
			if row.ReadOnly || g.accessRead() {
				label := NewLabel(id, joined)
				label.Typography = theme.UITextStyleCaption
				return label
			}
			input := NewTextInput(id)
			input.SetVariant(theme.TextInputBare)
			input.SetSize(size)
			input.SetText(joined)
			input.SubscribeChanged(func(s string) { publish(propertyListItems(s)) })
			return input
		}
		if len(row.Field.Options) > 0 {
			options := row.Field.Options
			labels := make([]string, len(options))
			for i, option := range options {
				labels[i] = option.Label
			}
			if row.ReadOnly || g.accessRead() {
				return propertyValueLabel(id, row)
			}
			combo := NewComboBox(id, labels)
			combo.SetComboVariant(ComboFreeSolo)
			combo.Trigger().SetVariant(theme.TextInputBare)
			combo.Trigger().SetSize(size)
			combo.MinWidth = 0 // the cell is narrower than the combo's standalone floor
			if s, ok := row.Value.(string); ok && s != "" {
				combo.SetValue(s)
			}
			combo.SubscribeChanged(func(e ComboChangeEvent) { publish(e.Value) })
			return combo
		}
		if row.ReadOnly || g.accessRead() {
			return propertyValueLabel(id, row)
		}
		input := NewTextInput(id)
		input.SetVariant(theme.TextInputBare)
		input.SetSize(size)
		s, _ := row.Value.(string)
		input.SetText(s)
		input.SubscribeChanged(func(s string) { publish(s) })
		return input

	case catalog.FieldInt, catalog.FieldFloat, catalog.FieldDim:
		if row.ReadOnly || g.accessRead() {
			return propertyValueLabel(id, row)
		}
		text, ok := catalog.EncodeFieldValue(row.Field, row.Value)
		if !ok {
			text = fmt.Sprint(row.Value)
		}
		input := NewTextInput(id)
		input.SetVariant(theme.TextInputBare)
		input.SetSize(size)
		input.SetText(text)
		input.Align = TextAlignRight
		input.SubscribeChanged(func(s string) {
			if v, err := catalog.DecodeFieldValue(row.Field, s); err == nil {
				publish(v)
			}
		})
		return input

	case catalog.FieldEnum:
		options := row.Field.Options
		if row.ReadOnly || g.accessRead() || len(options) == 0 {
			return propertyValueLabel(id, row)
		}
		labels := make([]string, len(options))
		for i, option := range options {
			labels[i] = option.Label
		}
		combo := NewComboBox(id, labels)
		combo.Trigger().SetVariant(theme.TextInputBare)
		for i, option := range options {
			if option.Value == row.Value {
				combo.SetSelected(i, true)
				break
			}
		}
		combo.SubscribeChanged(func(e ComboChangeEvent) {
			if e.Index >= 0 && e.Index < len(options) {
				publish(options[e.Index].Value)
			}
		})
		return combo

	case catalog.FieldColor:
		if row.ReadOnly || g.accessRead() {
			return propertyValueLabel(id, row)
		}
		field := NewColorField(id)
		field.SetVariant(theme.TextInputBare)
		field.SetSize(size)
		cv, _ := row.Value.(theme.ColorValue)
		field.SetColorValue(cv)
		field.SubscribeColorValueChanged(func(v theme.ColorValue) { publish(v) })
		return field

	case catalog.FieldGradient:
		if row.ReadOnly || g.accessRead() {
			return propertyValueLabel(id, row)
		}
		current, _ := row.Value.(theme.GradientValue)
		field := NewGradientEditor(id)
		if !current.IsZero() {
			field.SetGradient(current.Resolve(theme.Active().Tokens))
		}
		propertyGradientCellLook(field, size)
		field.SubscribeChanged(func(g render.Gradient) {
			propertyGradientCellLook(field, size)
			next := theme.GradientValueFor(g, current)
			if propertyGradientEqual(next, current) {
				return
			}
			publish(next)
		})
		return field

	case catalog.FieldIcon:
		if row.ReadOnly || g.accessRead() {
			return propertyValueLabel(id, row)
		}
		combo := NewComboBox(id, propertyIconOptions())
		combo.SetComboVariant(ComboAutocomplete)
		combo.Trigger().SetVariant(theme.TextInputBare)
		name, _ := row.Value.(string)
		combo.SetValue(name)
		combo.SubscribeChanged(func(e ComboChangeEvent) {
			name := e.Value
			if name == propertyIconNone {
				name = ""
			}
			publish(name)
		})
		return combo
	}
	return propertyValueLabel(id, row)
}
