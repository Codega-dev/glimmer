package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// firstTaskItem returns the first ListItemNode carrying a task attr in e's doc.
func firstTaskItem(e *Editor) *ListItemNode {
	var find func(n Node) *ListItemNode
	find = func(n Node) *ListItemNode {
		if li, ok := n.(*ListItemNode); ok && li.Task() != "" {
			return li
		}
		for _, ch := range n.Children() {
			if got := find(ch); got != nil {
				return got
			}
		}
		return nil
	}
	return find(e.Doc)
}

// TestClickTogglesTaskCheckbox is the regression for "can't toggle the
// checkbox": a click on a task item's painted indicator box flips its state
// through the Op log (so it's undoable), without needing the caret at the
// line start.
func TestClickTogglesTaskCheckbox(t *testing.T) {
	e := NewEditorFromSource("e", "- [ ] buy milk", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
	// Draw once so the indicator box is recorded for hit-testing.
	e.Draw(core.NewOffscreenSurface(320, 120))

	item := firstTaskItem(e)
	if item == nil {
		t.Fatal("setup: no task list item parsed from '- [ ] buy milk'")
	}
	if item.Task() != "unchecked" {
		t.Fatalf("setup: task state = %q, want unchecked", item.Task())
	}
	box, ok := e.taskMarkerBounds[item.NodeID()]
	if !ok {
		t.Fatal("no marker bounds recorded after Draw — indicator not painted")
	}

	// Click the centre of the box (absolute coords: bounds-local + Bounds()).
	center := core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: e.Bounds().X + box.X + box.W/2, Y: e.Bounds().Y + box.Y + box.H/2},
	}
	e.OnMouseDown(&center)

	if !center.Handled {
		t.Error("click on checkbox was not handled (fell through to caret placement)")
	}
	if item.Task() != "checked" {
		t.Fatalf("after click: task state = %q, want checked", item.Task())
	}

	// Undo restores the unchecked state — proves the toggle went through Op log.
	e.Undo()
	if item.Task() != "unchecked" {
		t.Fatalf("after undo: task state = %q, want unchecked", item.Task())
	}
}

// TestClickTaskCheckbox_ViewOnly verifies a view-only editor does not mutate
// when its checkbox is clicked (read-only is read-only).
func TestClickTaskCheckbox_ViewOnly(t *testing.T) {
	e := NewEditorFromSource("e", "- [ ] buy milk", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	e.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 120})
	e.Draw(core.NewOffscreenSurface(320, 120))

	item := firstTaskItem(e)
	if item == nil {
		t.Fatal("setup: no task list item")
	}
	box, ok := e.taskMarkerBounds[item.NodeID()]
	if !ok {
		t.Fatal("no marker bounds recorded after Draw")
	}
	ev := core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: e.Bounds().X + box.X + box.W/2, Y: e.Bounds().Y + box.Y + box.H/2},
	}
	e.OnMouseDown(&ev)
	if item.Task() != "unchecked" {
		t.Fatalf("view-only click mutated task state to %q", item.Task())
	}
}
