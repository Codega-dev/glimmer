package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
)

// Build declares this dropdown's static child tree: the trigger button.
// It declares structure only — options arrive in code via AddOption, and
// the trigger's click subscription lives in wire() (icondropdown.go). Ids are prefixed with the dropdown's own id.
func (iconDropdown *IconDropdown) Build() {
	trigger := NewButton(iconDropdown.ID()+"_trigger", "")
	catalog.ApplyVariant(trigger, "Button", "Icon")
	trigger.SetFlat(true)
	iconDropdown.AddChild(trigger)
}
