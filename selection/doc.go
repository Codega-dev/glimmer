// Package selection defines the cross-package selection-model enums
// shared by glimmer's list, tree, and option-list widgets. Lives in its
// own leaf package so both `inputs` (Checkbox / RadioButton /
// SelectableList, and segmented strips via ButtonGroup) and `lists` (Tree /
// List / Table)
// can import the same enum without forming an import cycle.
//
// **invariant:** none — see individual exported symbols.
package selection
