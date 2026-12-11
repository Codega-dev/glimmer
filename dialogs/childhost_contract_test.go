package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestDialog_ChildHostContract runs the core.ChildHost invariant on a Dialog.
// A Dialog is a layout host whose children live in an internal body, and for a
// long time only AddChild knew that: InsertChild and RemoveChild were the
// promoted BaseWidget ones, operating on a list the dialog never lays out. The
// visible symptom was a designer's drag preview stranded in the body forever.
func TestDialog_ChildHostContract(t *testing.T) {
	d := NewDialog("d")
	d.SetLayout(layout.NewVerticalLayout(8))
	testutil.AssertChildHostContract(t, d, func(id string) core.Widget {
		return newFakeContent(id, 80, 24)
	})
}
