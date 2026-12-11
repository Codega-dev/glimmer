package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire() (gradienteditor.go),
// which resolves these widgets by their fixed ids.
//
// The live preview and the two stop swatches join in wire(): the preview is
// a custom-drawn widget no catalog constructor builds, and the swatches
// carry per-stop click behaviour. Ids are prefixed with the editor's own id
// so multiple editors coexist.
//
// Square preview on the left; on the right, the two stop swatches in a row
// above the direction toggle. The swatches arrive in wire().
func (gradientEditor *GradientEditor) Build() {
	gradientEditor.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
	gradientEditor.SetLayoutCrossAlign(core.AlignCenter)
	right := core.NewBaseWidget(gradientEditor.ID() + "_right")
	right.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	right.SetLayoutCrossAlign(core.AlignStart)
	stops := core.NewBaseWidget(gradientEditor.ID() + "_stops")
	stops.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	right.AddChild(stops)
	dir := NewSegmentedGroup(gradientEditor.ID()+"_dir", "Vertical", "Horizontal")
	dir.SetSize(theme.ButtonSizeSmall)
	right.AddChild(dir)
	gradientEditor.AddChild(right)
}
