package inputs

// Build lays out this widget's initial child tree. It declares structure
// only: the one TextInput frame the chips and the entry draw through (no
// explicit variant: a new field is Outlined). Behaviour, the chips and the
// frame's content live in wire() (chipinput.go), which resolves the frame by
// its fixed id.
//
// The content — a wrap row of the chips and the bare text entry — is
// assembled in wire() and installed with SetContent, the ColorField
// precedent for a structure a glimmer file cannot declare: the frame's
// content slot is not an AddChild edge, so the document model would not
// reach a row declared here (and would silently drop it on save).
// Ids are prefixed with the widget's own id so several inputs coexist.
func (chipInput *ChipInput) Build() {
	field := NewTextInput(chipInput.ID() + "-field")
	chipInput.AddChild(field)
}
