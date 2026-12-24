package scenes

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// The open FontPicker with a pinned footer action row — the rendered shot for
// ComboBox's SetFooterAction on the control that inherits it.
func init() {
	RegisterTop("fontpicker-footer-action", 360, 320, func() core.Widget {
		fp := inputs.NewFontPicker("fontpicker-footer-action")
		fp.SetFooterAction("Browse all fonts")
		fp.SetExpanded(true)
		return fp
	})
}
