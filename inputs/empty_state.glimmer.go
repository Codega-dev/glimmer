package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the empty state's static child tree, top to bottom: the
// icon, the title, the hint and the action button. It declares structure
// only — the text, the icon names and each part's visibility come from the
// fields and are applied by sync(), and the click re-publish and the
// stacking layout (the four-sided pad and the 3 / 1 / 4 unit gaps) are
// attached in wire() (empty_state.go), which resolves the parts by their
// fixed ids.
//
// The icon is an icon-only Label in OnSurfaceVariant; the title is the Body
// role, OnSurface, centred (its bold weight is applied in wire()); the hint is
// the Body role in OnSurfaceVariant, centred and wrapping; the action is a
// Filled button.
// The hint and the action are declared hidden: sync shows them once Hint or
// ActionText is set.
func (emptyState *EmptyState) Build() {
	icon := NewLabel(emptyState.ID()+"-icon", "")
	icon.SetSelectable(false)
	icon.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	emptyState.AddChild(icon)
	title := NewLabel(emptyState.ID()+"-title", "")
	title.TextColor = theme.ColorValue{Token: "OnSurface"}
	title.Typography = theme.UITextStyleBody
	title.Align = TextAlignCenter
	emptyState.AddChild(title)
	hint := NewLabel(emptyState.ID()+"-hint", "")
	hint.SetVisible(false)
	hint.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	hint.Typography = theme.UITextStyleBody
	hint.Wrap = true
	hint.Align = TextAlignCenter
	emptyState.AddChild(hint)
	action := NewButton(emptyState.ID()+"-action", "")
	catalog.ApplyVariant(action, "Button", "Filled")
	action.SetVisible(false)
	emptyState.AddChild(action)
}
