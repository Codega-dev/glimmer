package editors

import (
	"github.com/ricochet2200/glimmer/inputs"
)

// Build declares this toolbar's static child tree: the single owned command
// bar. It declares structure only — the bar's per-flavor membership lives in
// Refresh (toolbar.go), which rebuilds the bar's children from the flavor's
// Commands. Ids are prefixed with the toolbar's own id so multiple editor
// toolbars coexist.
//
// The last statement resolves the bar into its field (wire, editor_toolbar.go).
//
// Only the bar shell is declared: its buttons, dividers, and custom widgets
// mirror the live flavor and have no static form to declare.
func (editorToolbar *EditorToolbar) Build() {
	toolbar_bar := inputs.NewToolbar(editorToolbar.ID() + "_toolbar_bar")
	editorToolbar.AddChild(toolbar_bar)

	editorToolbar.wire()
}
