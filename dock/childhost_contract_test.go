package dock

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestDockArea_ChildHostContract runs the core.ChildHost invariant on a
// DockArea. Its children are a tree of splits and tabbed groups rather than a
// list, so AddChild wraps each one in a panel — which is exactly why the
// promoted BaseWidget.InsertChild would be wrong: it would file the widget
// beside the dock tree instead of inside it, where Children() never looks.
func TestDockArea_ChildHostContract(t *testing.T) {
	testutil.AssertChildHostContract(t, NewDockArea("dock"), func(id string) core.Widget {
		return core.NewBaseWidget(id)
	})
}
