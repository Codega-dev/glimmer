package editors

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// toolbarOverEditor lays a toolbar out above a markdown editor of src whose
// links are suggested, both on one live dispatcher, and focuses the editor.
func toolbarOverEditor(t *testing.T, src string) (*dispatch.Dispatcher, core.Widget, *EditorToolbar, *Editor) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.AttachPopupLayer(popup.NewLayer())
	d.AttachOverlayLayer(overlay.NewLayer())

	e := newLinkDialogEditor(t, src, fakeLinks{targets: []LinkSuggestion{{Target: "/a/"}, {Target: "/b/"}}})
	tb := NewEditorToolbar(e)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 1200, H: 800})
	root.AddChild(tb)
	root.AddChild(e)
	tb.Layout(render.Rect{W: 1200, H: 40})
	e.Layout(render.Rect{Y: 40, W: 1200, H: 760})
	e.AcceptFocus()
	return d, root, tb, e
}

// clickCommand presses the toolbar button of the command called label.
func clickCommand(t *testing.T, d *dispatch.Dispatcher, root core.Widget, tb *EditorToolbar, label string) {
	t.Helper()
	b := btnForLabel(tb, label)
	if b == nil || b.Bounds().IsEmpty() {
		t.Fatalf("no laid-out %s button", label)
	}
	r := b.Bounds()
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, time.Now())
}

// typeFocused gives s to the focused widget, as the dispatcher does with what is typed.
func typeFocused(d *dispatch.Dispatcher, s string) {
	if f := d.Focused(); f != nil && f.Base().OnTextInput != nil {
		for _, r := range s {
			f.Base().OnTextInput(r)
		}
	}
}

// What is typed after the Link button goes into the dialog's Link to field. The
// toolbar used to give focus back to the document after every command, so the
// text went there, behind the dialog, in place of the selected word.
func TestToolbarLinkTypesIntoTheDialog(t *testing.T) {
	d, root, tb, e := toolbarOverEditor(t, "one two")
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{Anchor: Position{NodeID: leaf.NodeID()}, Focus: Position{NodeID: leaf.NodeID(), Offset: 3}}

	clickCommand(t, d, root, tb, "Link")
	if e.linkDialog == nil || !e.linkDialog.IsOpen() {
		t.Fatal("the Link button opened no dialog")
	}
	typeFocused(d, "zzq")
	if got := e.Source(); got != "one two" {
		t.Errorf("typing under the open dialog changed the document to %q", got)
	}
	if got := e.linkDialog.target.Trigger().Text(); got != "zzq" {
		t.Errorf("Link to = %q, want what was typed", got)
	}

	e.linkDialog.Close()
	if d.Focused() != core.Widget(e) {
		t.Errorf("after the dialog closed focus is on %v, want the document", d.Focused())
	}
}

// The document has focus again after a command that opens nothing, from a button
// and from a menu, and a command keeps the focus it moved.
func TestToolbarCommandsAndFocus(t *testing.T) {
	d, root, tb, e := toolbarOverEditor(t, "one")
	clickCommand(t, d, root, tb, "Bold")
	if d.Focused() != core.Widget(e) {
		t.Errorf("after Bold focus is on %v, want the document", d.Focused())
	}

	field := core.NewBaseWidget("field")
	root.AddChild(field)
	open := Command{Label: "Ask", Apply: func(*Editor) { dispatch.SetFocus(field) }}
	tb.PrefixCommands = []Command{open, {Label: "More", Menu: []Command{open}}}
	tb.Refresh()
	tb.Layout(render.Rect{W: 1200, H: 40})
	clickCommand(t, d, root, tb, "Ask")
	if d.Focused() != core.Widget(field) {
		t.Errorf("after Ask focus is on %v, want the field it opened", d.Focused())
	}

	e.AcceptFocus()
	clickCommand(t, d, root, tb, "More")
	d.SimulateKeyDown(root, core.KeyArrowDown, 0)
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if d.Focused() != core.Widget(field) {
		t.Errorf("after Ask in a menu focus is on %v, want the field it opened", d.Focused())
	}
}
