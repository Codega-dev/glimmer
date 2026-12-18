package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// keyEv builds a KeyEvent for the keyboard tests.
func keyEv(key core.Key, mods core.Modifiers) *core.KeyEvent {
	return &core.KeyEvent{Key: key, Modifiers: mods}
}

// cursorLabel reports the keyboard cursor row, or <nil>.
func cursorLabel(tt *Tree) string {
	if tt.keyCursor == nil {
		return "<nil>"
	}
	return tt.keyCursor.Label
}

// TestMultiKeys_PlainMovesSelectOnly: Up/Down/Home/End move the cursor and
// select only that row; anchor = cursor.
func TestMultiKeys_PlainMovesSelectOnly(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	tt.OnKeyDown(keyEv(core.KeyEnd, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"f"}) {
		t.Fatalf("End: selected = %v, want [f]", got)
	}
	if got := cursorLabel(tt); got != "f" {
		t.Fatalf("End: cursor = %q, want f", got)
	}
	if got := anchorLabel(tt); got != "f" {
		t.Fatalf("End: anchor = %q, want f", got)
	}
	tt.OnKeyDown(keyEv(core.KeyHome, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("Home: selected = %v, want [a]", got)
	}
	tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"e"}) {
		t.Fatalf("Down past b/c/d: selected = %v, want [e] (skips unselectable)", got)
	}
	if got := cursorLabel(tt); got != "e" {
		t.Fatalf("Down: cursor = %q, want e", got)
	}
	tt.OnKeyDown(keyEv(core.KeyArrowUp, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("Up: selected = %v, want [a]", got)
	}
}

// TestMultiKeys_ShiftExtendsFromAnchor: Shift+arrows/Home/End move the
// cursor and replace the selection with the anchor..cursor range; the
// anchor stays.
func TestMultiKeys_ShiftExtendsFromAnchor(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	_ = rows
	tt.OnKeyDown(keyEv(core.KeyArrowDown, 0)) // cursor=selection=a, anchor=a
	tt.OnKeyDown(keyEv(core.KeyEnd, core.ModShift))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
		t.Fatalf("Shift+End: selected = %v, want [a e f]", got)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("Shift+End: anchor = %q, want a (stays)", got)
	}
	if got := cursorLabel(tt); got != "f" {
		t.Fatalf("Shift+End: cursor = %q, want f", got)
	}
	tt.OnKeyDown(keyEv(core.KeyArrowUp, core.ModShift))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("Shift+Up: selected = %v, want [a e]", got)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("Shift+Up: anchor = %q, want a (stays)", got)
	}
}

// TestMultiKeys_ShiftWithoutAnchorFallsBack: Shift+Down with no cursor and
// no selection behaves as a plain Down.
func TestMultiKeys_ShiftWithoutAnchorFallsBack(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	ev := keyEv(core.KeyArrowDown, core.ModShift)
	tt.OnKeyDown(ev)
	if !ev.Handled {
		t.Fatal("Shift+Down was left unhandled")
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("Shift+Down from nowhere: selected = %v, want [a]", got)
	}
}

// TestMultiKeys_PrimaryMovesCursorAlone: Primary+arrows move the cursor
// without changing the selection.
func TestMultiKeys_PrimaryMovesCursorAlone(t *testing.T) {
	gridTheme(t)
	for _, mods := range []core.Modifiers{core.ModCtrl, core.ModMeta} {
		restore := core.SetPlatformForTest(core.PlatformOther)
		if mods == core.ModMeta {
			restore()
			restore = core.SetPlatformForTest(core.PlatformMac)
		}
		defer restore()
		tt, rows := multiKindTree(t) // fresh cursor per modifier
		tt.selectNode(rows["a"], 0)
		ev := keyEv(core.KeyArrowDown, mods)
		tt.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatalf("Primary+Down (mods=%v) was left unhandled", mods)
		}
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
			t.Fatalf("Primary+Down (mods=%v): selected = %v, want [a] (untouched)", mods, got)
		}
		if got := cursorLabel(tt); got != "e" {
			t.Fatalf("Primary+Down (mods=%v): cursor = %q, want e", mods, got)
		}
	}
}

// TestMultiKeys_PageMovesByViewportPage: PageUp/PageDown move by one page
// of visible rows and select only the landing row.
func TestMultiKeys_PageMovesByViewportPage(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	// A short viewport so one page is shorter than the list: the landing
	// row is interior, not clamped to the end.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 160})
	step := tt.pageStep()
	last := len(tt.VisibleNodes()) - 1
	if step < 1 || step > last {
		t.Fatalf("pageStep = %d, want in [1, %d] for this layout", step, last)
	}
	// snapForward mirrors the implementation's landing rule independently:
	// from landing, the first selectable row at or after it.
	snapForward := func(landing int) int {
		for i := landing; i <= last; i++ {
			if tt.canSelect(tt.VisibleNodes()[i]) {
				return i
			}
		}
		return -1
	}
	tt.OnKeyDown(keyEv(core.KeyHome, 0))
	tt.OnKeyDown(keyEv(core.KeyPageDown, 0))
	want := snapForward(step)
	if want < 0 {
		t.Fatalf("no selectable landing at or after %d", step)
	}
	if got := tt.indexOf(tt.SelectedNode()); got != want {
		t.Fatalf("PageDown: selected index = %d, want %d (page step %d)", got, want, step)
	}
	if n := len(tt.SelectedNodes()); n != 1 {
		t.Fatalf("PageDown: %d rows selected, want exactly 1", n)
	}
	if got := cursorLabel(tt); got != tt.VisibleNodes()[want].Label {
		t.Fatalf("PageDown: cursor = %q, want %q", got, tt.VisibleNodes()[want].Label)
	}
	tt.OnKeyDown(keyEv(core.KeyPageUp, 0))
	if got := tt.indexOf(tt.SelectedNode()); got != 0 {
		t.Fatalf("PageUp: selected index = %d, want 0", got)
	}
	// Shift+PageDown extends from the anchor over the selectable rows.
	tt.OnKeyDown(keyEv(core.KeyPageDown, core.ModShift))
	var wantLabels []string
	cursor := snapForward(step)
	for i := 0; i <= cursor; i++ {
		if tt.canSelect(tt.VisibleNodes()[i]) {
			wantLabels = append(wantLabels, tt.VisibleNodes()[i].Label)
		}
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, wantLabels) {
		t.Fatalf("Shift+PageDown: selected = %v, want %v", got, wantLabels)
	}
	if got := anchorLabel(tt); got != "a" {
		t.Fatalf("Shift+PageDown: anchor = %q, want a (stays)", got)
	}
	// Primary+PageDown moves the cursor alone.
	before := selectedLabels(tt)
	cursorBefore := cursorLabel(tt)
	tt.OnKeyDown(keyEv(core.KeyPageDown, core.ModCtrl))
	after := selectedLabels(tt)
	if !multiEqualLabels(before, after) {
		t.Fatalf("Primary+PageDown changed selection: %v -> %v", before, after)
	}
	if cursorLabel(tt) == cursorBefore {
		t.Fatal("Primary+PageDown did not move the cursor")
	}
}

// TestMultiKeys_SpaceTogglesCursorRow: Space toggles the cursor row;
// anchor = cursor.
func TestMultiKeys_SpaceTogglesCursorRow(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	_ = rows
	tt.OnKeyDown(keyEv(core.KeyHome, 0)) // cursor=a selected
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl))
	tt.OnKeyDown(keyEv(core.KeySpace, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("Space: selected = %v, want [a e]", got)
	}
	if got := anchorLabel(tt); got != "e" {
		t.Fatalf("Space: anchor = %q, want e", got)
	}
	tt.OnKeyDown(keyEv(core.KeySpace, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("Space again: selected = %v, want [a]", got)
	}
	// Space with modifiers is left alone (host shortcuts still fire).
	ev := keyEv(core.KeySpace, core.ModCtrl)
	tt.OnKeyDown(ev)
	if ev.Handled {
		t.Fatal("Ctrl+Space was consumed; want it left unhandled")
	}
}

// TestMultiKeys_EscapeClearsOrBubbles: Escape clears a non-empty selection
// and is left unhandled when empty.
func TestMultiKeys_EscapeClearsOrBubbles(t *testing.T) {
	gridTheme(t)
	t.Run("clears", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.Select(rows["a"])
		tt.Select(rows["e"])
		ev := keyEv(core.KeyEscape, 0)
		tt.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatal("Escape with a selection was left unhandled")
		}
		if got := len(tt.SelectedNodes()); got != 0 {
			t.Fatalf("Escape left %d rows selected, want 0", got)
		}
	})
	t.Run("bubbles when empty", func(t *testing.T) {
		tt, _ := multiKindTree(t)
		ev := keyEv(core.KeyEscape, 0)
		tt.OnKeyDown(ev)
		if ev.Handled {
			t.Fatal("Escape with an empty selection was consumed; want it left unhandled so it bubbles")
		}
	})
}

// TestMultiKeys_ReorderAndCopyKept: Alt+Up/Down reorder and Ctrl+C copy
// still work in Multi mode.
func TestMultiKeys_ReorderAndCopyKept(t *testing.T) {
	gridTheme(t)
	t.Run("alt reorder", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.RowReorder = RowReorderFlat
		tt.Select(rows["e"])
		idx := tt.indexOf(rows["e"])
		ev := keyEv(core.KeyArrowUp, core.ModAlt)
		tt.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatal("Alt+Up was left unhandled")
		}
		if got := tt.indexOf(rows["e"]); got != idx-1 {
			t.Fatalf("Alt+Up moved e from %d to %d, want %d", idx, got, idx-1)
		}
	})
	t.Run("ctrl+c", func(t *testing.T) {
		tt, rows := multiKindTree(t)
		tt.Select(rows["a"])
		ev := keyEv(core.KeyC, core.ModCtrl)
		tt.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatal("Ctrl+C was left unhandled")
		}
	})
}

// TestMultiKeys_CursorDistinctFromSelection: the cursor can sit apart from
// the selection; Space then toggles the cursor row.
func TestMultiKeys_CursorDistinctFromSelection(t *testing.T) {
	gridTheme(t)
	tt, rows := multiKindTree(t)
	_ = rows
	tt.OnKeyDown(keyEv(core.KeyHome, 0)) // cursor=a, sel={a}
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl))
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl)) // cursor=f
	if got := cursorLabel(tt); got != "f" {
		t.Fatalf("cursor = %q, want f", got)
	}
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a"}) {
		t.Fatalf("selection = %v, want [a] (cursor moved alone)", got)
	}
	tt.OnKeyDown(keyEv(core.KeySpace, 0))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "f"}) {
		t.Fatalf("Space after cursor moves: selected = %v, want [a f]", got)
	}
}

// TestMultiKeys_ClickSetsCursor: a mouse click puts the cursor on the
// clicked row, so a following Shift+Down grows from the clicked anchor.
func TestMultiKeys_ClickSetsCursor(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	tt.OnMouseDown(mouseAt(tt, 0))
	if got := cursorLabel(tt); got != "a" {
		t.Fatalf("click: cursor = %q, want a", got)
	}
	if tt.cursorByKeyboard {
		t.Fatal("click must clear the focus-visible flag so no ring shows")
	}
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModShift))
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e"}) {
		t.Fatalf("Shift+Down after click: selected = %v, want [a e]", got)
	}
	if !tt.cursorByKeyboard {
		t.Fatal("keyboard move must set the focus-visible flag")
	}
}

// TestMultiKeys_PrimaryASelectsAllStatic: Primary+A (Ctrl or Cmd) selects
// every selectable listed row.
func TestMultiKeys_PrimaryASelectsAllStatic(t *testing.T) {
	gridTheme(t)
	for _, mods := range []core.Modifiers{core.ModCtrl, core.ModMeta} {
		restore := core.SetPlatformForTest(core.PlatformOther)
		if mods == core.ModMeta {
			restore()
			restore = core.SetPlatformForTest(core.PlatformMac)
		}
		defer restore()
		tt, _ := multiKindTree(t)
		ev := keyEv(core.KeyA, mods)
		tt.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatalf("Primary+A (mods=%v) was left unhandled", mods)
		}
		if got := selectedLabels(tt); !multiEqualLabels(got, []string{"a", "e", "f"}) {
			t.Fatalf("Primary+A (mods=%v): selected = %v, want [a e f]", mods, got)
		}
	}
}

// TestSingleKeys_SpaceSelects: in Single mode Space selects the cursor row
// (the only Single change besides Primary+click); arrows keep the legacy
// move-the-selection behaviour. Uses the all-selectable source fixture so
// every arrow step lands.
func TestSingleKeys_SpaceSelects(t *testing.T) {
	gridTheme(t)
	tt, _, keys := selSourceTree(t, SelectionSingle)
	node := func(i int) *TreeNode { return selNode(t, tt, keys[i]) }
	_ = node
	tt.OnKeyDown(keyEv(core.KeyEnd, 0))
	if got := tt.SelectedNode(); got != selNode(t, tt, keys[3]) {
		t.Fatalf("End: selected = %v, want n3", got)
	}
	tt.OnKeyDown(keyEv(core.KeyHome, 0))
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl)) // Primary: still a plain move in Single
	if got := tt.SelectedNode(); got != selNode(t, tt, keys[1]) {
		t.Fatalf("Single Primary+Down: selected = %v, want n1 (no toggle)", got)
	}
	ev := keyEv(core.KeySpace, 0)
	tt.OnKeyDown(ev)
	if !ev.Handled {
		t.Fatal("Single Space was left unhandled")
	}
	if got := tt.SelectedNode(); got != selNode(t, tt, keys[1]) {
		t.Fatalf("Single Space: selected = %v, want n1", got)
	}
}

// TestNoneKeys_EscapeBubbles: None keeps today's behaviour — Escape is
// left unhandled even though nothing can be selected.
func TestNoneKeys_EscapeBubbles(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	tt.Selection = SelectionNone
	ev := keyEv(core.KeyEscape, 0)
	tt.OnKeyDown(ev)
	if ev.Handled {
		t.Fatal("Escape in None mode was consumed; want it left unhandled")
	}
}

// TestMultiKeys_KeyboardSkipsUnselectable: plain moves never land on
// subheaders, separators, disabled rows or sentinels.
func TestMultiKeys_KeyboardSkipsUnselectable(t *testing.T) {
	gridTheme(t)
	tt, _ := multiKindTree(t)
	// Walk the whole list with Down; every stop must be selectable.
	tt.OnKeyDown(keyEv(core.KeyHome, 0))
	stops := []string{"a"}
	for i := 0; i < 10; i++ {
		tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))
		stops = append(stops, tt.SelectedNode().Label)
	}
	for _, stop := range stops {
		switch stop {
		case "b", "c", "d":
			t.Fatalf("keyboard walk stopped on non-selectable row %q", stop)
		}
	}
	if last := stops[len(stops)-1]; last != "f" {
		t.Fatalf("walk ended on %q, want f (Down parks at the last row)", last)
	}
}
