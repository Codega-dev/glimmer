package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire() (colorfield.go),
// which resolves these widgets by their fixed ids.
//
// Only the hex input is declared: the leading swatch-plus-"#" adornment is
// assembled in wire() because TextInput.StartAdornment is a single-widget
// slot, and the document model only follows AddChild edges — declaring the
// adornment here would leave it unreachable (and silently dropped on save).
// Ids are prefixed with the field's own id so multiple fields coexist. The
// input is 8 columns wide: "rrggbbaa".
func (colorField *ColorField) Build() {
	field := NewTextInput(colorField.ID() + "_field")
	catalog.ApplyVariant(field, "TextInput", "Outlined")
	field.Columns = 8
	colorField.AddChild(field)
}
