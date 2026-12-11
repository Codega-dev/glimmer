package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestComboBox_MultipleTogglesSelectionWithoutClosing(t *testing.T) {
	cb := NewComboBox("cb", []string{"a", "b", "c"})
	cb.Multiple = true
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	// Open it via the trigger click.
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatalf("ComboBox should be open after first click")
	}
	// Clicks route into the List (the Popover's hit-tested child). In multi
	// mode a row click toggles the checkbox and keeps the dropdown open.
	clickComboRow(cb, 0) // toggle "a" on
	if !cb.Expanded() {
		t.Errorf("multi-select should keep dropdown open after row click")
	}
	sel := cb.Selection()
	if len(sel) != 1 || sel[0] != 0 {
		t.Errorf("expected [0], got %v", sel)
	}
	clickComboRow(cb, 0) // toggle "a" off
	if len(cb.Selection()) != 0 {
		t.Errorf("re-click should toggle off, got %v", cb.Selection())
	}
}

func TestComboBox_SingleSelectClosesAndCommits(t *testing.T) {
	cb := NewComboBox("cb", []string{"x", "y", "z"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	clickComboRow(cb, 1) // click "y"
	if cb.Expanded() {
		t.Errorf("single-select should close on row click")
	}
	if cb.Selected != 1 {
		t.Errorf("expected Selected=1 (y), got %d", cb.Selected)
	}
}

func TestComboBox_GroupBy_InsertsHeaderRows(t *testing.T) {
	cb := NewComboBox("cb", []string{"apple", "apricot", "banana", "blueberry"})
	cb.GroupBy = func(idx int, v string) string {
		if v[0] == 'a' {
			return "A"
		}
		return "B"
	}
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	// GroupBy inserts a non-interactive subheader node before each new group,
	// so the dropdown List's rows are [A*, apple, apricot, B*, banana, blueberry].
	kids := cb.content.list.VisibleNodes()
	headers := 0
	for _, n := range kids {
		if n.IsSubheader {
			headers++
		}
	}
	if headers != 2 {
		t.Errorf("expected 2 group headers (A, B), got %d", headers)
	}
	if len(kids) != 6 {
		t.Errorf("expected 6 nodes (4 options + 2 subheaders), got %d", len(kids))
	}
}

func TestComboBox_RenderValueOverridesLabel(t *testing.T) {
	cb := NewComboBox("cb", []string{"a", "b", "c"})
	cb.Multiple = true
	cb.SetSelected(0, true)
	cb.SetSelected(2, true)
	cb.RenderValue = func(sel []int) string {
		if len(sel) == 0 {
			return "(none)"
		}
		return "selected/" + string(rune('0'+len(sel)))
	}
	if got := cb.triggerLabel(); got != "selected/2" {
		t.Errorf("RenderValue should drive trigger label, got %q", got)
	}
}
