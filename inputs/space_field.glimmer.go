package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire() (spacefield.go),
// which resolves these widgets by their fixed ids. Option rows mirror the
// live spacing scale, so membership stays data-driven in Go.
// Ids are prefixed with the field's own id so multiple fields coexist.
func (spaceField *SpaceField) Build() {
	spaceField.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	combo := NewComboBox(spaceField.ID()+"_combo", []string{})
	combo.SetStretch(1, 0)
	spaceField.AddChild(combo)
	px := NewNumberInput(spaceField.ID() + "_px")
	px.SetVisible(false)
	px.Max = 999
	px.SetSuffix("dp")
	spaceField.AddChild(px)
}
