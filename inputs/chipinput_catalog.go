package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// Register ChipInput: removable chips plus an inline entry (To / Cc
// recipients, tags), drawn through TextInput's frame. The validator is a Go
// closure the host installs, so the catalog carries the shared field specs
// and the scalar placeholder.
func init() {
	// The shared field specs write the frame directly; syncFromFrame then
	// adopts the frame's error state as the authored one and re-applies the
	// read-only / disabled rule (entry and chip ✕ hidden).
	fields, features := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*ChipInput).field },
		func(w core.Widget) { w.(*ChipInput).syncFromFrame() },
	)
	// The ErrorText entry reads and writes the authored text through the
	// ErrorText()/SetErrorText() pair, never a refused entry's message.
	for i, f := range fields {
		if f.Name == "ErrorText" {
			fields[i].Get = func(w core.Widget) any { return w.(*ChipInput).ErrorText() }
			fields[i].Set = func(w core.Widget, v any) { w.(*ChipInput).SetErrorText(v.(string)) }
		}
	}
	catalog.Register(catalog.Widget{
		Name:        "ChipInput",
		Summary:     "Removable chips with an inline entry in a text field; Enter or comma commits, Backspace removes the last chip.",
		Category:    "inputs",
		Constructor: "NewChipInput",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{{
			Name: "Changed", ParamType: "[]string",
		}},
		New: func(id string) core.Widget {
			c := NewChipInput(id)
			c.SetValues([]string{"jane@acme.com", "sales@example.com"})
			c.SetPlaceholder("Add address")
			return c
		},
		Fields: append(fields,
			catalog.FieldSpec{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Doc: "Hint shown in the empty entry.",
				Get: func(w core.Widget) any { return w.(*ChipInput).entry.Placeholder() },
				Set: func(w core.Widget, v any) { w.(*ChipInput).SetPlaceholder(v.(string)) },
			},
			catalog.FieldSpec{
				Name: "Values", Label: "Chips", Type: catalog.FieldString, Default: []string(nil),
				Doc: "The chips, in order. Blank and repeated values are dropped.",
				Get: func(w core.Widget) any { return w.(*ChipInput).Values() },
				Set: func(w core.Widget, v any) { w.(*ChipInput).SetValues(v.([]string)) },
			}),
		Features: features,
	})
	// The shared field variant set (Outlined default, Filled, Bare), from the
	// init that registers the base so the order never depends on file names.
	catalog.RegisterEnumVariants("ChipInput", "Variant", FieldVariantPairs())
}
