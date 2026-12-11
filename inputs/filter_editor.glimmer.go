package inputs

import (
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree for the panel (stacked)
// shape: the operator set as a radio list above the value field. It
// declares structure only — which operator control (radio vs combo) and
// which value field (text vs combo vs set) exist depends on the live
// ops/opts, so membership stays data-driven in Go (populate in
// filter_editor.go). The row (inline) shape re-establishes its own layout
// in Go after Build; see buildShellInline.
func (filterEditor *FilterEditor) Build() {
	filterEditor.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	filterEditor.SetStretch(1, 0)
}
