package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this picker's initial child tree. It declares structure
// only — the picker button plus the inline edited marker and Save/Revert
// buttons — while membership (which of those show) and every label stay
// data-driven in Go (sync in saved_filter_picker.go), because they mirror
// the Tree's live saved-filter snapshot. Subscriptions live in wire()
// (saved_filter_picker.go).
func (savedFilterPicker *savedFilterPicker) Build() {
	savedFilterPicker.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	btn := NewButton(savedFilterPicker.ID()+"-btn", "")
	catalog.ApplyVariant(btn, "Button", "Icon")
	btn.SetIconName("bookmark")
	btn.SetSize(theme.ButtonSizeSmall)
	savedFilterPicker.AddChild(btn)
	edited := NewLabel(savedFilterPicker.ID()+"-edited", "Edited")
	savedFilterPicker.AddChild(edited)
	save := NewButton(savedFilterPicker.ID()+"-save", "Save")
	catalog.ApplyVariant(save, "Button", "Text")
	save.SetSize(theme.ButtonSizeSmall)
	savedFilterPicker.AddChild(save)
	revert := NewButton(savedFilterPicker.ID()+"-revert", "Revert")
	catalog.ApplyVariant(revert, "Button", "Text")
	revert.SetSize(theme.ButtonSizeSmall)
	savedFilterPicker.AddChild(revert)
}
