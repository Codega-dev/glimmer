package inputs

import (
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — every closure and subscription lives in wire()
// (color_wheel_chooser.go). The alpha track, H/S/L numeric fields, and hex
// field all carry subscriptions, so they are constructed in wire() in the
// original focus order; wheel and caption are static and declared here.
// The chooser holds no color state of its own: Color/SetColor delegate to
// the embedded ColorWheel, the single source of truth. Ids are prefixed
// with the chooser's own id so multiple choosers coexist.
func (colorWheelChooser *ColorWheelChooser) Build() {
	colorWheelChooser.SetStretch(1, 0)
	wheel := NewColorWheel(colorWheelChooser.ID() + "_wheel")
	colorWheelChooser.AddChild(wheel)
	alpha_lbl := NewLabel(colorWheelChooser.ID()+"_alpha_lbl", "Alpha")
	alpha_lbl.Inert = true
	alpha_lbl.Typography = theme.UITextStyleCaption
	colorWheelChooser.AddChild(alpha_lbl)
}
