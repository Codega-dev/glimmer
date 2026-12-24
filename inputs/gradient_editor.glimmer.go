package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire() (gradienteditor.go),
// which resolves these widgets by their fixed ids.
//
// The live preview and the stop rows join in wire(): the preview is a
// custom-drawn widget no catalog constructor builds, and each stop row (the
// stop swatch, an offset field and a remove button) carries per-stop
// behaviour and follows the stop list, so the rows are built in Go. Ids are
// prefixed with the editor's own id so multiple editors coexist.
//
// Square preview on the left; on the right, the stop rows above an
// "Add stop" button and a row holding the Vertical/Horizontal presets
// beside the angle field. The rows arrive in wire().
func (gradientEditor *GradientEditor) Build() {
	gradientEditor.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(4)))
	gradientEditor.SetLayoutCrossAlign(core.AlignCenter)
	right := core.NewBaseWidget(gradientEditor.ID() + "_right")
	right.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	right.SetLayoutCrossAlign(core.AlignStart)
	stops := core.NewBaseWidget(gradientEditor.ID() + "_stops")
	stops.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	right.AddChild(stops)
	add := NewButton(gradientEditor.ID()+"_add", "Add stop")
	catalog.ApplyVariant(add, "Button", "Text")
	add.SetIconName("add")
	add.SetSize(theme.ButtonSizeSmall)
	right.AddChild(add)
	dirrow := core.NewBaseWidget(gradientEditor.ID() + "_dirrow")
	dirrow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	dirrow.SetLayoutCrossAlign(core.AlignCenter)
	dir := NewSegmentedGroup(gradientEditor.ID()+"_dir", "Vertical", "Horizontal")
	dir.SetSize(theme.ButtonSizeSmall)
	dirrow.AddChild(dir)
	angle := NewNumberInput(gradientEditor.ID() + "_angle")
	angle.Max = 359
	angle.SetSize(theme.TextInputSizeSmall)
	dirrow.AddChild(angle)
	right.AddChild(dirrow)
	gradientEditor.AddChild(right)
}
