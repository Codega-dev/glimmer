package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build declares this grid's static child tree: the headerless Tree. Rows
// arrive through SetSource; cells are built per row in cellFor from the row's
// FieldSpec.
func (propertyGrid *PropertyGrid) Build() {
	propertyGrid.SetLayout(layout.NewVerticalLayout(0))
	propertyGrid.SetMinSize(theme.Active().Tokens.Space(propertyGridMinWMult), theme.Active().Tokens.Space(propertyGridMinHMult))
	tree := NewTree(propertyGrid.ID() + "-tree")
	tree.Indent = 3
	tree.SuppressHeader = true
	tree.HideRoot = true
	tree.OverflowX = OverflowAuto
	tree.OverflowY = OverflowAuto
	tree.MinimalChrome = true
	tree.SetStretch(1, 1)
	propertyGrid.AddChild(tree)
}
