package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// linkDialogAtCaret opens the link dialog on a live dispatcher with the caret at
// offset 1 of src's first text, so in a link that starts it, and Link to focused.
func linkDialogAtCaret(t *testing.T, src string) (*dispatch.Dispatcher, core.Widget, *Editor, *LinkDialog) {
	t.Helper()
	d, root, _, e := toolbarOverEditor(t, src)
	p := Position{NodeID: LeavesInOrder(e.Doc)[0].NodeID(), Offset: 1}
	e.Selection = Range{Anchor: p, Focus: p}
	return d, root, e, openLinkDialog(t, e)
}

// The open suggestion list leaves the buttons in reach: it used to cover them, so
// an address that matches a suggestion could not be applied without one more click.
func TestLinkDialogListLeavesTheButtonsFree(t *testing.T) {
	d, _, _, dlg := linkDialogAtCaret(t, "xy")
	typeFocused(d, "/")
	if !dlg.target.Expanded() {
		t.Fatal("setup: the list should be open")
	}
	list := dlg.target.Popup().Base().Bounds()
	if apply := dlg.apply.Bounds(); apply.IsEmpty() || list.Bottom() > apply.Y {
		t.Errorf("the list at %v reaches the buttons at %v", list, apply)
	}
}
