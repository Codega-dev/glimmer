package inputs

// ComboVariant selects the combo family's variant shape. ComboBox and the former
// Autocomplete widget differed mainly in whether the trigger is editable +
// filtered (plus selection bookkeeping); Autocomplete is being folded into
// ComboBox as a Variant — mirroring the Tree/Table/List merge (see
// tree_variant.go).
//
// Variants (mirrors MUI's Select / Autocomplete family):
//   - ComboSelect: read-only trigger; click opens the full list; pick one/many.
//     The zero value / default — identical to the historical ComboBox.
//   - ComboAutocomplete: editable trigger filters the list as you type; you may
//     only commit an option from the list.
//   - ComboFreeSolo: like Autocomplete but also commits arbitrary typed text
//     (MUI freeSolo); pairs with the "+ Create new" footer.
type ComboVariant int

const (
	ComboSelect ComboVariant = iota
	ComboAutocomplete
	ComboFreeSolo
)

// SetComboVariant records v and derives the editable/filter intent flags the
// editable variants are built on. ComboSelect (the default) leaves the trigger
// read-only — today's behavior. The editable behavior itself (trigger
// editability, type-to-filter, free-solo commit) is wired off these flags as the
// Autocomplete fold lands; setting a non-default variant is inert until then.
//
// Named SetComboVariant (not SetVariant) to avoid colliding with the existing
// field-styling SetVariant(theme.TextInputVariant); the two are reconciled when
// the catalog/schema adopt the family variant (stage 4 of the merge).
func (c *ComboBox) SetComboVariant(v ComboVariant) {
	c.variant = v
	c.filtering = v == ComboAutocomplete || v == ComboFreeSolo
	c.freeSolo = v == ComboFreeSolo
	// MUI parity: editable variants are clearable by default, plain Select is
	// not. This is the default the variant implies; callers override Clearable
	// afterwards (the disableClearable / opt-in cases).
	c.Clearable = c.filtering
	if c.input != nil {
		// Editable variants type-to-filter; ComboSelect's trigger stays
		// typing-off (click-to-open, value shown as static text, normal
		// look rather than the read-only outline).
		c.input.typingOff = !c.filtering
		c.input.Repaint()
	}
	c.Repaint()
}

// ComboVariant reports the combo family's current variant shape.
func (c *ComboBox) ComboVariant() ComboVariant { return c.variant }
