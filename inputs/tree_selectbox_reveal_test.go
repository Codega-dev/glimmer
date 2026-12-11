package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func sbWantBoxes(t *testing.T, tt *Tree, what string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := sbChildBoxLabels(tt); !multiEqualLabels(got, want) {
		t.Fatalf("%s: row boxes in Children = %v, want %v", what, got, want)
	}
}

// At rest the on-hover style shows no box: none in Children, and the slot
// renders the row background only. The always-on Checkbox style paints the
// same slot, so the render check is not vacuous.
func TestSelectBox_NothingShownAtRest(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbWantBoxes(t, tt, "at rest")
	if headerBoxInChildren(tt) {
		t.Fatal("at rest: header box must not be a child")
	}
	s := sbRenderTree(tt)
	for _, n := range rows {
		if sbBoxPainted(t, s, tt, n) {
			t.Fatalf("at rest: row %q's slot painted more than the row background", n.Label)
		}
	}
	if sbHeaderBoxPainted(s, tt) {
		t.Fatal("at rest: header box slot painted")
	}

	on, onRows := hoverBoxTree(t, SelectionCheckbox)
	so := sbRenderTree(on)
	if !sbBoxPainted(t, so, on, onRows[0]) {
		t.Fatal("Checkbox style: the row box must paint (render check is vacuous otherwise)")
	}
}

// Real mouse moves reveal exactly the hovered row's box, move it with the
// pointer, and the pointer leaving the Tree hides it.
func TestSelectBox_HoverRevealsAndHides(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbMoveTo(tt, sbRowPoint(tt, 1))
	sbWantBoxes(t, tt, "hover r2", "r2")
	s := sbRenderTree(tt)
	if !sbBoxPainted(t, s, tt, rows[1]) {
		t.Fatal("hover r2: its box must paint")
	}
	for _, i := range []int{0, 2, 3} {
		if sbBoxPainted(t, s, tt, rows[i]) {
			t.Fatalf("hover r2: row %q's box painted", rows[i].Label)
		}
	}
	sbMoveTo(tt, sbRowPoint(tt, 2))
	sbWantBoxes(t, tt, "hover r3", "r3")
	s = sbRenderTree(tt)
	if sbBoxPainted(t, s, tt, rows[1]) || !sbBoxPainted(t, s, tt, rows[2]) {
		t.Fatal("hover r3: r2's box must hide and r3's show")
	}
	sbLeaveTree(tt)
	sbWantBoxes(t, tt, "after leaving")
	if sbBoxPainted(t, sbRenderTree(tt), tt, rows[2]) {
		t.Fatal("after leaving: r3's box still paints")
	}
}

// One selected row (a body click) shows only its own box, checked. A click
// on a second row's revealed box makes two: every selectable row's box and
// the header box show. Unchecking one returns to one box.
func TestSelectBox_OneThenTwoSelected(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbMoveTo(tt, sbRowPoint(tt, 0))
	sbClickAt(t, tt, sbRowPoint(tt, 0), 0)
	sbLeaveTree(tt)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1"}) {
		t.Fatalf("body click: selected = %v, want [r1]", got)
	}
	sbWantBoxes(t, tt, "one selected", "r1")
	if cb := tt.selBoxes[rows[0]]; !cb.Selected[0] {
		t.Fatal("one selected: r1's box must be checked")
	}
	if headerBoxInChildren(tt) {
		t.Fatal("one selected: header box must stay hidden")
	}

	sbMoveTo(tt, sbRowPoint(tt, 2))
	core.ClearSubtreeRepaint(tt)
	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[2]), 0)
	if !tt.NeedsRepaint() {
		t.Fatal("crossing to two selected must repaint the Tree")
	}
	sbLeaveTree(tt)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1", "r3"}) {
		t.Fatalf("box click: selected = %v, want [r1 r3] (keeps the others)", got)
	}
	sbWantBoxes(t, tt, "two selected", "r1", "r2", "r3", "r4")
	if !headerBoxInChildren(tt) {
		t.Fatal("two selected: header box must show")
	}
	s := sbRenderTree(tt)
	if !sbBoxPainted(t, s, tt, rows[3]) || !sbHeaderBoxPainted(s, tt) {
		t.Fatal("two selected: unselected r4's box and the header box must paint")
	}

	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[2]), 0)
	sbLeaveTree(tt)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1"}) {
		t.Fatalf("uncheck: selected = %v, want [r1]", got)
	}
	sbWantBoxes(t, tt, "back to one", "r1")
	if headerBoxInChildren(tt) {
		t.Fatal("back to one: header box must hide")
	}
}

// Shift+click on a revealed box applies the range rule through
// checkboxClick: every selectable row from the anchor to the row takes the
// clicked box's new state.
func TestSelectBox_ShiftClickOnRevealedBoxRanges(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbMoveTo(tt, sbRowPoint(tt, 0))
	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[0]), 0)
	sbMoveTo(tt, sbRowPoint(tt, 3))
	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[3]), core.ModShift)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1", "r2", "r3", "r4"}) {
		t.Fatalf("shift box click: selected = %v, want r1..r4", got)
	}
	if got := anchorLabel(tt); got != "r4" {
		t.Fatalf("shift box click: anchor = %q, want r4", got)
	}
}

// A hidden box is not a child, so a press over its slot is a row-body
// press: it selects that row alone, as a body click does.
func TestSelectBox_HiddenSlotPressIsBodyPress(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbMoveTo(tt, sbRowPoint(tt, 0))
	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[0]), 0)
	sbClickAt(t, tt, sbBoxCenter(t, tt, rows[1]), 0)
	sbLeaveTree(tt)
	// r2's box was hidden (r1 hovered, one row selected): the press landed
	// on the row body and replaced the selection.
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r2"}) {
		t.Fatalf("press over a hidden box: selected = %v, want [r2]", got)
	}
}

// With focus and the cursor moved by keyboard, the cursor row's box shows;
// Space toggles it.
func TestSelectBox_KeyboardCursorRow(t *testing.T) {
	selectBoxTheme(t)
	tt, rows := hoverBoxTree(t, SelectionCheckboxOnHover)
	tt.OnFocus(&core.FocusEvent{Gained: true})
	tt.OnKeyDown(keyEv(core.KeyArrowDown, 0))            // r1, selected
	tt.OnKeyDown(keyEv(core.KeyArrowDown, core.ModCtrl)) // cursor r2 alone
	tt.Layout(tt.Bounds())
	if got := cursorLabel(tt); got != "r2" {
		t.Fatalf("cursor = %q, want r2", got)
	}
	sbWantBoxes(t, tt, "keyboard cursor on r2", "r1", "r2")
	if tt.selBoxes[rows[1]].Selected[0] {
		t.Fatal("cursor row r2 must show unchecked before Space")
	}
	tt.OnKeyDown(keyEv(core.KeySpace, 0))
	tt.Layout(tt.Bounds())
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1", "r2"}) {
		t.Fatalf("Space: selected = %v, want [r1 r2]", got)
	}
	if !tt.selBoxes[rows[1]].Selected[0] {
		t.Fatal("Space: r2's box must be checked")
	}
}

// The header box: hidden at rest, shown while the pointer is over the
// header, a click selects all, shown after select-all with the pointer
// elsewhere, hidden after Escape clears.
func TestSelectBox_HeaderBox(t *testing.T) {
	selectBoxTheme(t)
	tt, _ := hoverBoxTree(t, SelectionCheckboxOnHover)
	if headerBoxInChildren(tt) {
		t.Fatal("at rest: header box must be hidden")
	}
	core.ClearSubtreeRepaint(tt)
	sbMoveTo(tt, sbHeaderPoint(tt))
	if !headerBoxInChildren(tt) || !sbHeaderBoxPainted(sbRenderTree(tt), tt) {
		t.Fatal("pointer over the header: header box must show")
	}
	if !tt.NeedsRepaint() {
		t.Fatal("entering the header strip must repaint")
	}
	sbMoveTo(tt, sbRowPoint(tt, 3))
	if headerBoxInChildren(tt) {
		t.Fatal("pointer back on a row: header box must hide")
	}
	sbMoveTo(tt, sbHeaderPoint(tt))
	clickHeaderBox(t, tt)
	if got := selectedLabels(tt); !multiEqualLabels(got, []string{"r1", "r2", "r3", "r4"}) {
		t.Fatalf("header click: selected = %v, want all", got)
	}
	sbLeaveTree(tt)
	if !headerBoxInChildren(tt) {
		t.Fatal("after select-all, pointer elsewhere: header box must show")
	}
	ev := keyEv(core.KeyEscape, 0)
	tt.OnKeyDown(ev)
	tt.Layout(tt.Bounds())
	if len(tt.SelectedNodes()) != 0 {
		t.Fatal("Escape must clear the selection")
	}
	if headerBoxInChildren(tt) {
		t.Fatal("after Escape: header box must hide")
	}
	sbWantBoxes(t, tt, "after Escape")
}

// Single mode: no header box ever, and only the hovered and the selected
// row show a box.
func TestSelectBox_SingleMode(t *testing.T) {
	selectBoxTheme(t)
	tt, _ := hoverBoxTree(t, SelectionCheckboxOnHover)
	tt.Selection = SelectionSingle
	tt.Layout(tt.Bounds())
	sbMoveTo(tt, sbHeaderPoint(tt))
	if headerBoxInChildren(tt) {
		t.Fatal("Single: no header box, even with the pointer on the header")
	}
	sbMoveTo(tt, sbRowPoint(tt, 0))
	sbClickAt(t, tt, sbRowPoint(tt, 0), 0)
	sbMoveTo(tt, sbRowPoint(tt, 2))
	sbWantBoxes(t, tt, "Single: r1 selected, r3 hovered", "r1", "r3")
	if headerBoxInChildren(tt) {
		t.Fatal("Single: no header box")
	}
}

// A parent with some but not all descendants selected shows its
// indeterminate box; a parent with none selected does not.
func TestSelectBox_MixedParentShowsIndeterminate(t *testing.T) {
	selectBoxTheme(t)
	tt := NewTree("mx")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SelectionStyle = SelectionCheckboxOnHover
	p1 := &TreeNode{Label: "p1", Expanded: true, Children: []*TreeNode{{Label: "a1"}, {Label: "a2"}}}
	p2 := &TreeNode{Label: "p2", Expanded: true, Children: []*TreeNode{{Label: "b1"}, {Label: "b2"}}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{p1, p2}})
	tt.Layout(selectBoxBounds)
	tt.SetSelected(p1.Children[0], true)
	tt.Layout(tt.Bounds())
	sbWantBoxes(t, tt, "a1 selected", "p1", "a1")
	if !tt.selBoxes[p1].Indeterminate[0] {
		t.Fatal("p1 must show indeterminate")
	}
	if !sbBoxPainted(t, sbRenderTree(tt), tt, p1) {
		t.Fatal("p1's indeterminate box must paint")
	}
}

// Holding the pointer still repaints nothing; each change of hovered row,
// and leaving, repaints once.
func TestSelectBox_NoRepaintWhilePointerRests(t *testing.T) {
	selectBoxTheme(t)
	tt, _ := hoverBoxTree(t, SelectionCheckboxOnHover)
	sbMoveTo(tt, sbRowPoint(tt, 1))
	core.ClearSubtreeRepaint(tt)
	p := sbRowPoint(tt, 1)
	sbMoveTo(tt, p)
	sbMoveTo(tt, render.Point{X: p.X - 1, Y: p.Y})
	if tt.NeedsRepaint() {
		t.Fatal("pointer resting on one row repainted the Tree")
	}
	sbMoveTo(tt, sbRowPoint(tt, 2))
	if !tt.NeedsRepaint() {
		t.Fatal("hovering a new row must repaint")
	}
	core.ClearSubtreeRepaint(tt)
	sbLeaveTree(tt)
	if !tt.NeedsRepaint() {
		t.Fatal("leaving the Tree must repaint")
	}
	core.ClearSubtreeRepaint(tt)
	sbLeaveTree(tt)
	if tt.NeedsRepaint() {
		t.Fatal("a second leave with nothing hovered must not repaint")
	}
}
