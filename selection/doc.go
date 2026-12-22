// Package selection defines the cross-package selection-model enums
// shared by glimmer's list, tree, and option-list widgets. Lives in its
// own leaf package so `inputs` (Checkbox / RadioButton / SelectableList,
// and segmented strips via ButtonGroup) can import the same enum as the
// tree and table widgets — which live beside the list widgets in `inputs` —
// without forming an import cycle.
//
// **invariant:** none — see individual exported symbols.
package selection
