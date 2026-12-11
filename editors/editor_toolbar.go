package editors

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// wire resolves the bar Build() declared, by its fixed id, into the field
// Refresh, Measure and Layout read. Build ends with a call to it because
// NewEditorToolbar (toolbar.go) has no separate post-Build step.
func (t *EditorToolbar) wire() {
	t.bar = core.FindByID(t, t.ID()+"_toolbar_bar").(*inputs.Toolbar)
}
