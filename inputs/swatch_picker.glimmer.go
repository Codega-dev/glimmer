package inputs

// Build lays out this widget's initial child tree. It declares structure
// only — tiles mirror the live palette set (SetPalettes/SetSelectedRef
// rebuild with one tile per swatch plus headers/labels), so membership
// stays data-driven in Go (rebuild in swatchpicker.go). Build establishes
// the shell (a minimum of at least one cell); palettes seed through
// SetPalettes. The picker starts from the active theme's registered
// palettes by construction in NewSwatchPicker.
func (swatchPicker *SwatchPicker) Build() {
	swatchPicker.SetMinSize(swatchSize()+2*swatchPad(), swatchSize()+2*swatchPad())
}
