package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/selection"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. It declares structure
// only — the inner Tree with its flat-list chrome, the empty-state label,
// and the stack host that backs the Stack and Toasts layouts. The rows
// (List) and the Notice items (Stack/Toasts) are data-driven (the Tree's
// source and CellFor, and rebuildStackChildren, both in Go), so they are
// not declared here; the columns, cell builder, subscriptions and the
// per-layout visibility live in wire().
//
// The chrome is pinned field by field rather than through the TreeList
// variant: that variant's single-column layout would collapse the fixed
// action columns back to one when a source is bound.
func (notificationList *NotificationList) Build() {
	_tree := NewTree(notificationList.ID() + ".tree")
	_tree.SuppressHierarchy = true
	_tree.SuppressHeader = true
	_tree.HideRoot = true
	_tree.Selection = selection.Single
	notificationList.AddChild(_tree)
	_empty := NewLabel(notificationList.ID()+".empty", "No notifications")
	_empty.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	_empty.Align = TextAlignCenter
	notificationList.AddChild(_empty)
	_stack := NewContainer(notificationList.ID() + ".stack")
	catalog.ApplyVariant(_stack, "Container", "Plain")
	_stack.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	notificationList.AddChild(_stack)
}
