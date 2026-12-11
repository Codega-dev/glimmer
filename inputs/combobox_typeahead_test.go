package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestComboBox_Typeahead_ClosedMovesSelection covers type-ahead on a
// collapsed combo: pressing a letter advances Selected to the next option
// starting with that letter, wrapping, and publishes a change. It steps in the
// order the dropdown LISTS the options — sorted here, the default — so the
// supplied order (Hat before Hammer) is not the order type-ahead walks.
func TestComboBox_Typeahead_ClosedMovesSelection(t *testing.T) {
	// Supplied: Apple(0) Banana(1) Hat(2) Hammer(3) Hill(4) Pear(5).
	// Listed:   Apple(0) Banana(1) Hammer(3) Hat(2) Hill(4) Pear(5).
	cb := NewComboBox("cb", []string{"Apple", "Banana", "Hat", "Hammer", "Hill", "Pear"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Selected = 0 // "Apple"
	var lastSel int = -1
	cb.SubscribeChanged(func(ev ComboChangeEvent) { lastSel = ev.Index })

	cb.OnTextInput('h')
	if cb.Selected != 3 || lastSel != 3 {
		t.Fatalf("after 'h': Selected=%d (event=%d), want 3 (Hammer, first 'h' listed)", cb.Selected, lastSel)
	}
	cb.OnTextInput('h')
	if cb.Selected != 2 {
		t.Errorf("after 'h' again: Selected=%d, want 2 (Hat)", cb.Selected)
	}
	cb.OnTextInput('h')
	if cb.Selected != 4 {
		t.Errorf("after 'h' x3: Selected=%d, want 4 (Hill)", cb.Selected)
	}
	cb.OnTextInput('h') // wraps back to the first 'h'
	if cb.Selected != 3 {
		t.Errorf("after 'h' x4: Selected=%d, want 3 (Hammer, wrapped)", cb.Selected)
	}
	// Case-insensitive, and a letter with no match is a no-op.
	cb.OnTextInput('A')
	if cb.Selected != 0 {
		t.Errorf("after 'A': Selected=%d, want 0 (Apple)", cb.Selected)
	}
	cb.OnTextInput('z')
	if cb.Selected != 0 {
		t.Errorf("after 'z' (no match): Selected=%d, want 0 unchanged", cb.Selected)
	}
}

// TestComboBox_Typeahead_OpenMovesHotRow covers type-ahead while the
// dropdown is open: it moves the highlighted (hot) row, not Selected.
func TestComboBox_Typeahead_OpenMovesHotRow(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana", "Hat", "Hammer", "Pear"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatalf("combo should be open")
	}
	committed := -1
	cb.SubscribeChanged(func(ev ComboChangeEvent) { committed = ev.Index })

	// Listed order is sorted: Apple(0) Banana(1) Hammer(3) Hat(2) Pear(4).
	cb.OnTextInput('h')
	if cb.hotOption() != 3 {
		t.Errorf("after 'h' (open): hotIndex=%d, want 3 (Hammer)", cb.hotOption())
	}
	cb.OnTextInput('h')
	if cb.hotOption() != 2 {
		t.Errorf("after 'h' x2 (open): hotIndex=%d, want 2 (Hat)", cb.hotOption())
	}
	if committed != -1 {
		t.Errorf("type-ahead while open shouldn't commit; got event index %d", committed)
	}
	if cb.Selected != 0 {
		t.Errorf("Selected should be unchanged while open; got %d", cb.Selected)
	}
	// Enter commits the hot row.
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if cb.Selected != 2 || committed != 2 {
		t.Errorf("Enter should commit hotIndex 2 (Hat); Selected=%d event=%d", cb.Selected, committed)
	}
	if cb.Expanded() {
		t.Errorf("single-select should close after Enter")
	}
}

// TestComboBox_KeyboardOpenAndArrows covers Enter/Space opening a closed
// combo and arrow keys moving the hot row once open.
func TestComboBox_KeyboardOpenAndArrows(t *testing.T) {
	cb := NewComboBox("cb", []string{"a", "b", "c", "d"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if !cb.Expanded() {
		t.Fatalf("Enter on a closed combo should open it")
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if cb.hotOption() != 2 {
		t.Errorf("two ArrowDowns from open should land hot on 2, got %d", cb.hotOption())
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if cb.hotOption() != 1 {
		t.Errorf("ArrowUp should move hot to 1, got %d", cb.hotOption())
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if cb.Expanded() {
		t.Errorf("Escape should close the dropdown")
	}
}
