package treeshots

import "github.com/ricochet2200/glimmer/inputs"

// The SelectionCheckboxOnHover shots: the six-row checkbox table with the
// on-hover style, at rest, with one row hovered, and with two rows
// selected (every box and the header box revealed).

// hoverBoxShotBase is checkboxShotBase switched to the on-hover style.
func hoverBoxShotBase(id string) *inputs.Tree {
	tt := checkboxShotBase(id)
	tt.SelectionStyle = inputs.SelectionCheckboxOnHover
	return tt
}

func shotSelectionCheckboxHoverRest() Shot {
	return Shot{
		Name: "tree-selection-checkbox-hover-rest", W: 660, H: 420,
		Desc:   "Multi-select with SelectionStyle=SelectionCheckboxOnHover, nothing selected or hovered: the selection slot stays reserved but every box is hidden.",
		Expect: "Header 'Name' with its title starting past an empty slot (no header box); 6 rows with their labels indented by the same empty slot and no ☐ anywhere.",
		Make: func() *inputs.Tree {
			return hoverBoxShotBase("tree-selection-checkbox-hover-rest")
		},
	}
}

func shotSelectionCheckboxHoverRow() Shot {
	return Shot{
		Name: "tree-selection-checkbox-hover-row", W: 660, H: 420,
		Desc:   "SelectionCheckboxOnHover with the 'Banana' row hot (SetHot): only the hovered row reveals its box.",
		Expect: "No header box; 'Banana' shows the hover state layer and an unchecked ☐ in the slot; the other five rows show no box; no label moved compared with the at-rest shot.",
		Make: func() *inputs.Tree {
			tt := hoverBoxShotBase("tree-selection-checkbox-hover-row")
			for _, n := range tt.VisibleNodes() {
				if n.Label == "Banana" {
					tt.SetHot(n)
				}
			}
			return tt
		},
	}
}

func shotSelectionCheckboxHoverMulti() Shot {
	return Shot{
		Name: "tree-selection-checkbox-hover-multi", W: 660, H: 420,
		Desc:   "SelectionCheckboxOnHover with Apple and Banana selected: two selected rows reveal every selectable row's box and the header box.",
		Expect: "Header box indeterminate; Apple and Banana show ☑ with the selection fill; the other four rows show ☐; label positions identical to the at-rest shot.",
		Make: func() *inputs.Tree {
			tt := hoverBoxShotBase("tree-selection-checkbox-hover-multi")
			selectLabels(tt, "Apple", "Banana")
			return tt
		},
	}
}
