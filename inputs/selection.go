package inputs

import "github.com/ricochet2200/glimmer/selection"

// SelectionMode controls how clicks affect the Selected set on a Tree
// (and its Table / List wrappers). Aliased to [selection.Mode] so that
// the same enum is shared with the input-side option widgets (Checkbox,
// RadioButton, SelectableList) without forming an
// import cycle.
type SelectionMode = selection.Mode

const (
	SelectionSingle = selection.Single
	SelectionMulti  = selection.Multi
	SelectionNone   = selection.None
)

// SelectionStyle controls how a selected row is visualised. Aliased to
// [selection.Style] for the same reason as [SelectionMode].
type SelectionStyle = selection.Style

const (
	SelectionFill            = selection.Fill
	SelectionCheckbox        = selection.Checkbox
	SelectionCheckboxOnHover = selection.CheckboxOnHover
)
