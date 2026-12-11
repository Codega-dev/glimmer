package inputs

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// The cell cursor is a small state machine (row, col) with an edit mode layered
// on top, driven entirely by keys. Every transition either moves the cursor,
// leaves the grid through an edge, appends a row, or forwards the key to the
// cell being edited — and picking the wrong one silently eats the user's
// keystroke. These tests walk the transitions rather than sampling them.

// cursorGrid builds a rows x cols editable grid with the cell cursor enabled.
func cursorGrid(t *testing.T, rows, cols int) *Tree {
	t.Helper()
	tt := NewTree("g")
	cs := make([]TreeColumn, cols)
	for i := range cs {
		cs[i] = TreeColumn{Title: "c" + strconv.Itoa(i)}
	}
	tt.SetColumns(cs)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.GridEdit = true
	root := &TreeNode{Expanded: true}
	for r := 0; r < rows; r++ {
		texts := make([]string, cols)
		for c := range texts {
			texts[c] = strconv.Itoa(r) + "-" + strconv.Itoa(c)
		}
		label := "r" + strconv.Itoa(r)
		if len(texts) > 0 {
			label = texts[0]
		}
		root.Children = append(root.Children, &TreeNode{Label: label, Texts: texts})
	}
	// GridEdit write-through (cell commits, paste, delete-clears) routes
	// through staticMutator; a sourced grid needs a host Mutator by design.
	// Cursor movement is mode-agnostic, but the fixture stays static so the
	// write path keeps coverage.
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	return tt
}

func gridKey(k core.Key, mods ...core.Modifiers) *core.KeyEvent {
	ev := &core.KeyEvent{Key: k}
	for _, m := range mods {
		ev.Modifiers |= m
	}
	return ev
}

func cursorIs(t *testing.T, tt *Tree, wantRow, wantCol int, what string) {
	t.Helper()
	r, c := tt.cursorRow, tt.cursorCol
	if r != wantRow || c != wantCol {
		t.Errorf("%s: cursor (%d,%d), want (%d,%d)", what, r, c, wantRow, wantCol)
	}
}

// SetCellCursor clamps rather than panicking or storing an out-of-range index:
// every consumer indexes tt.visible with it.
func TestGrid_CursorClampsToRange(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 2)
	for _, tc := range []struct{ row, col, wantR, wantC int }{
		{0, 0, 0, 0},
		{99, 99, 2, 1},
		{-5, -5, 0, 0},
		{1, 99, 1, 1},
		{99, 1, 2, 1},
	} {
		tt.SetCellCursor(tc.row, tc.col)
		cursorIs(t, tt, tc.wantR, tc.wantC, "SetCellCursor")
	}
}

// An empty grid has no cell to put a cursor on. The unset cursor is (-1,-1) and
// every key path must tolerate it — this is the state a table is in before its
// data source's first page arrives.
func TestGrid_EmptyGridHasNoCursorAndSurvivesEveryKey(t *testing.T) {
	gridTheme(t)
	for _, tc := range []struct {
		name       string
		rows, cols int
	}{
		{"no rows", 0, 3},
		{"no columns", 3, 0},
		{"neither", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := cursorGrid(t, tc.rows, tc.cols)
			tt.SetCellCursor(0, 0)
			cursorIs(t, tt, -1, -1, "empty grid")
			for _, k := range []core.Key{
				core.KeyArrowUp, core.KeyArrowDown, core.KeyArrowLeft, core.KeyArrowRight,
				core.KeyEnter, core.KeyTab, core.KeyEscape, core.KeyHome, core.KeyEnd,
				core.KeyBackspace, core.KeyDelete,
			} {
				tt.gridHandleKey(gridKey(k)) // must not panic
			}
			tt.gridHandleKey(gridKey(core.KeyC, core.ModCtrl))
			tt.gridHandleTextInput('x')
			tt.GridEnter(GridEdgeTop)
			tt.GridEnter(GridEdgeBottom)
			cursorIs(t, tt, -1, -1, "after every key on an empty grid")
		})
	}
}

// GridEnter is the editor's focus handoff: entering from the bottom must land on
// the last row, not the first, or a caret walking up a document jumps to the top
// of the table it just entered.
func TestGrid_EnterFromEachEdge(t *testing.T) {
	gridTheme(t)
	for _, tc := range []struct {
		edge         GridEdge
		wantR, wantC int
	}{
		{GridEdgeTop, 0, 0},
		{GridEdgeBottom, 3, 0},
		{GridEdgeLeft, 0, 2},
		{GridEdgeRight, 0, 0},
	} {
		tt := cursorGrid(t, 4, 3)
		tt.GridEnter(tc.edge)
		cursorIs(t, tt, tc.wantR, tc.wantC, "GridEnter")
	}
}

// Arrowing off each edge exits through THAT edge, and exiting never leaves the
// cursor somewhere else. OnGridExit is how the host hands focus back to the
// surrounding document.
func TestGrid_ArrowOffEachEdgeExitsThatWay(t *testing.T) {
	gridTheme(t)
	for _, tc := range []struct {
		name       string
		row, col   int
		k          core.Key
		wantEdge   GridEdge
		wantCursor [2]int
	}{
		{"up from top row", 0, 1, core.KeyArrowUp, GridEdgeTop, [2]int{0, 1}},
		{"down from last row", 3, 1, core.KeyArrowDown, GridEdgeBottom, [2]int{3, 1}},
		{"left from first col", 2, 0, core.KeyArrowLeft, GridEdgeLeft, [2]int{2, 0}},
		{"right from last col", 2, 2, core.KeyArrowRight, GridEdgeRight, [2]int{2, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := cursorGrid(t, 4, 3)
			got := GridEdge(-1)
			fired := 0
			tt.SubscribeGridExit(func(e GridEdge) { got, fired = e, fired+1 })
			tt.SetCellCursor(tc.row, tc.col)

			if !tt.gridHandleKey(gridKey(tc.k)) {
				t.Fatal("arrow key was not consumed")
			}
			if fired != 1 {
				t.Fatalf("OnGridExit fired %d times, want 1", fired)
			}
			if got != tc.wantEdge {
				t.Errorf("exited through edge %v, want %v", got, tc.wantEdge)
			}
			cursorIs(t, tt, tc.wantCursor[0], tc.wantCursor[1], "cursor after exit")
		})
	}
}

// Tab walks every cell in row-major order and wraps at the row end; Shift+Tab
// retraces it exactly. Walking the whole grid both ways is what catches an
// off-by-one at a wrap boundary, which sampling the middle never does.
func TestGrid_TabWalksEveryCellAndShiftTabRetracesIt(t *testing.T) {
	gridTheme(t)
	const rows, cols = 4, 3
	tt := cursorGrid(t, rows, cols)
	tt.SetCellCursor(0, 0)

	var forward [][2]int
	for i := 0; i < rows*cols-1; i++ {
		tt.gridHandleKey(gridKey(core.KeyTab))
		r, c := tt.cursorRow, tt.cursorCol
		forward = append(forward, [2]int{r, c})
	}
	want := [][2]int{}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if r == 0 && c == 0 {
				continue
			}
			want = append(want, [2]int{r, c})
		}
	}
	for i := range want {
		if forward[i] != want[i] {
			t.Fatalf("Tab step %d landed on %v, want %v (full walk %v)", i, forward[i], want[i], forward)
		}
	}

	for i := len(want) - 2; i >= 0; i-- {
		tt.gridHandleKey(gridKey(core.KeyTab, core.ModShift))
		r, c := tt.cursorRow, tt.cursorCol
		if got := [2]int{r, c}; got != want[i] {
			t.Fatalf("Shift+Tab back-step landed on %v, want %v", got, want[i])
		}
	}
	tt.gridHandleKey(gridKey(core.KeyTab, core.ModShift))
	cursorIs(t, tt, 0, 0, "Shift+Tab back to origin")
}

// Shift+Tab off the first cell exits through the top; it must NOT wrap to the
// last cell (that would trap the caret inside the table).
func TestGrid_ShiftTabOffFirstCellExitsTop(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 2)
	var edge GridEdge = -1
	tt.SubscribeGridExit(func(e GridEdge) { edge = e })
	tt.SetCellCursor(0, 0)
	tt.gridHandleKey(gridKey(core.KeyTab, core.ModShift))
	if edge != GridEdgeTop {
		t.Errorf("Shift+Tab off the first cell exited through %v, want GridEdgeTop", edge)
	}
}

// Tab past the last cell appends a row through the active mutator and lands on
// its first cell. With no mutator wired there is nothing to append to, and the
// cursor must stay put rather than run off the end of the visible slice.
func TestGrid_TabPastLastCellAppendsRow(t *testing.T) {
	gridTheme(t)
	t.Run("with a mutator", func(t *testing.T) {
		tt := cursorGrid(t, 2, 2)
		tt.SubscribeAddRow(func() {
			tt.Root().Children = append(tt.Root().Children, &TreeNode{Label: "new", Texts: []string{"", ""}})
			tt.Refresh()
		})
		tt.SetCellCursor(1, 1)
		tt.gridHandleKey(gridKey(core.KeyTab))
		if got := len(tt.VisibleNodes()); got != 3 {
			t.Fatalf("Tab past the last cell left %d rows, want 3 (a row should have been appended)", got)
		}
		cursorIs(t, tt, 2, 0, "cursor after append")
	})

	t.Run("with no mutator", func(t *testing.T) {
		tt := cursorGrid(t, 2, 2)
		tt.SetCellCursor(1, 1)
		tt.gridHandleKey(gridKey(core.KeyTab)) // must not panic or move out of range
		r, c := tt.cursorRow, tt.cursorCol
		if r < 0 || r >= len(tt.VisibleNodes()) || c < 0 || c >= len(tt.Columns()) {
			t.Errorf("cursor (%d,%d) out of range for a %dx%d grid", r, c, len(tt.VisibleNodes()), len(tt.Columns()))
		}
	})
}

// Enter commits and steps down, but never exits: a commit that ejected the caret
// from the table would make Enter unusable for filling a column.
func TestGrid_EnterStepsDownAndNeverExits(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 2)
	exits := 0
	tt.SubscribeGridExit(func(GridEdge) { exits++ })
	tt.SetCellCursor(0, 0)
	tt.gridHandleKey(gridKey(core.KeyEnter))
	cursorIs(t, tt, 1, 0, "Enter from row 0")
	tt.SetCellCursor(2, 1)
	tt.gridHandleKey(gridKey(core.KeyEnter))
	cursorIs(t, tt, 2, 1, "Enter on the last row stays put")
	if exits != 0 {
		t.Errorf("Enter fired OnGridExit %d times; it must never leave the grid", exits)
	}
}

// Home/End jump within the row, not across rows.
func TestGrid_HomeAndEndStayOnTheRow(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 4)
	tt.SetCellCursor(1, 2)
	tt.gridHandleKey(gridKey(core.KeyHome))
	cursorIs(t, tt, 1, 0, "Home")
	tt.gridHandleKey(gridKey(core.KeyEnd))
	cursorIs(t, tt, 1, 3, "End")
}

// Delete/Backspace on a non-editing cursor clears the cell, writes through to
// the model, and notifies the host — a clear that only repainted would be lost
// on the next reload.
func TestGrid_DeleteClearsCellAndNotifies(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	edited := 0
	changed := 0
	tt.SubscribeDesignerCellEdited(func(DesignerCellEditedEvent) { edited++ })
	tt.SubscribeRowsChanged(func(RowsChanged) { changed++ })
	tt.SetCellCursor(1, 1)
	tt.gridHandleKey(gridKey(core.KeyDelete))

	if got := tt.VisibleNodes()[1].Texts[1]; got != "" {
		t.Errorf("cell text after Delete = %q, want empty", got)
	}
	if edited != 1 || changed != 1 {
		t.Errorf("OnCellEdited fired %d times, OnGridChanged %d; want 1 each", edited, changed)
	}
}

// Escape with nothing being edited must bubble (return false) so the host can
// hand focus back; escape while editing cancels and is consumed.
func TestGrid_EscapeBubblesUnlessEditing(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	tt.SetCellCursor(0, 0)
	if tt.gridHandleKey(gridKey(core.KeyEscape)) {
		t.Error("Escape on a non-editing cursor was consumed; it must bubble for the editor handoff")
	}
	tt.gridHandleTextInput('z') // begins an edit
	if !tt.gridHandleKey(gridKey(core.KeyEscape)) {
		t.Error("Escape while editing must be consumed (it cancels the edit)")
	}
}

// gridHandleKey is a no-op when GridEdit is off — the same keys mean "move the
// selection" on an ordinary tree.
func TestGrid_DisabledConsumesNothing(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 2)
	tt.GridEdit = false
	tt.SetCellCursor(1, 1)
	for _, k := range []core.Key{core.KeyArrowUp, core.KeyTab, core.KeyEnter, core.KeyDelete} {
		if tt.gridHandleKey(gridKey(k)) {
			t.Errorf("key %v consumed with GridEdit off", k)
		}
	}
}

// Control characters must not open an editor: only printable input starts a
// type-to-edit, or every arrow key would begin an edit before moving.
func TestGrid_TextInputIgnoresControlRunes(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	tt.SetCellCursor(0, 0)
	for _, r := range []rune{0, '\n', '\t', '\r', 0x1f} {
		tt.gridHandleTextInput(r)
		if lbl := tt.cursorCell(); lbl != nil && lbl.IsEditing() {
			t.Fatalf("control rune %q started an edit", r)
		}
	}
	tt.gridHandleTextInput('a')
	if lbl := tt.cursorCell(); lbl == nil || !lbl.IsEditing() {
		t.Error("a printable rune should start a type-to-edit")
	}
}

// ── clipboard paste ─────────────────────────────────────────────────────────

// Paste writes a TSV block anchored at the cursor and silently drops whatever
// falls outside the grid; it must never grow the row list or panic.
func TestGrid_PasteCornerCases(t *testing.T) {
	gridTheme(t)
	for _, tc := range []struct {
		name     string
		row, col int
		text     string
		want     [][]string // expected full grid, "" for untouched-and-empty
	}{
		{
			name: "block fits exactly",
			row:  0, col: 0,
			text: "A\tB\nC\tD",
			want: [][]string{{"A", "B"}, {"C", "D"}, {"2-0", "2-1"}},
		},
		{
			name: "overflows the right edge",
			row:  0, col: 1,
			text: "A\tB\tC",
			want: [][]string{{"0-0", "A"}, {"1-0", "1-1"}, {"2-0", "2-1"}},
		},
		{
			name: "overflows the bottom edge",
			row:  2, col: 0,
			text: "A\nB\nC",
			want: [][]string{{"0-0", "0-1"}, {"1-0", "1-1"}, {"A", "2-1"}},
		},
		{
			name: "crlf line endings",
			row:  0, col: 0,
			text: "A\tB\r\nC\tD",
			want: [][]string{{"A", "B"}, {"C", "D"}, {"2-0", "2-1"}},
		},
		{
			name: "trailing newline adds no row",
			row:  0, col: 0,
			text: "A\tB\n",
			want: [][]string{{"A", "B"}, {"1-0", "1-1"}, {"2-0", "2-1"}},
		},
		{
			name: "blank line holds its slot",
			row:  0, col: 0,
			text: "A\n\nC",
			want: [][]string{{"A", "0-1"}, {"1-0", "1-1"}, {"C", "2-1"}},
		},
		{
			name: "empty cells clear their target",
			row:  0, col: 0,
			text: "\t\n\t",
			want: [][]string{{"", ""}, {"", ""}, {"2-0", "2-1"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := cursorGrid(t, 3, 2)
			tt.SetCellCursor(tc.row, tc.col)
			tt.pasteFromClipboard(tc.text)

			if got := len(tt.VisibleNodes()); got != 3 {
				t.Fatalf("paste changed the row count to %d; it must only overwrite", got)
			}
			for r, wantRow := range tc.want {
				for c, want := range wantRow {
					if got := cellText(tt.VisibleNodes()[r], c); got != want {
						t.Errorf("cell (%d,%d) = %q, want %q", r, c, got, want)
					}
				}
			}
		})
	}
}

// A grid carries an unset cursor until something puts one there, so Ctrl+V
// before the first click is an ordinary thing to do. It must be a no-op: the
// per-cell bounds check skips a negative index instead of cancelling, which slid
// the whole block up-and-left by one and dropped a corner of the clipboard onto
// row 0.
func TestGrid_PasteWithNoCursorIsANoOp(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	if r, c := tt.cursorRow, tt.cursorCol; r != -1 || c != -1 {
		t.Fatalf("premise: a fresh grid should have an unset cursor, got (%d,%d)", r, c)
	}
	tt.pasteFromClipboard("A\tB\nC\tD")
	for r := 0; r < 2; r++ {
		for c := 0; c < 2; c++ {
			if got, want := cellText(tt.VisibleNodes()[r], c), strconv.Itoa(r)+"-"+strconv.Itoa(c); got != want {
				t.Errorf("cell (%d,%d) = %q, want it untouched (%q)", r, c, got, want)
			}
		}
	}
}

// Pathological clipboard payloads must not panic or corrupt the grid: the
// content comes from outside the process, so it is untrusted input.
func TestGrid_PasteHostilePayloads(t *testing.T) {
	gridTheme(t)
	for _, text := range []string{
		"",
		"\n",
		"\t",
		"\r\n\r\n",
		strings.Repeat("\t", 5000),
		strings.Repeat("a\tb\n", 5000),
		"\x00\x01\x02",
		"emoji \U0001F600\ttab",
		strings.Repeat("x", 100000),
		"line\rwith\rbare\rcarriage\rreturns",
	} {
		tt := cursorGrid(t, 3, 2)
		tt.SetCellCursor(0, 0)
		tt.pasteFromClipboard(text) // must not panic
		if got := len(tt.VisibleNodes()); got != 3 {
			t.Errorf("payload %q changed the row count to %d", truncate(text), got)
		}
	}
}

func truncate(s string) string {
	if len(s) > 24 {
		return s[:24] + "…"
	}
	return s
}

// cellText reads a node's column text the way the default cell renderer does.
func cellText(n *TreeNode, col int) string {
	if n == nil {
		return ""
	}
	if col == 0 {
		if len(n.Texts) > 0 {
			return n.Texts[0]
		}
		return n.Label
	}
	if col < len(n.Texts) {
		return n.Texts[col]
	}
	return ""
}

// A paste must reach the host the same way a typed edit does. Writing only the
// in-memory nodes made a paste into a data-bound table look applied and then
// vanish on the next reload, because the mutator never heard about it.
func TestGrid_PasteNotifiesTheHostPerCell(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 3, 2)
	var edits []string
	changed := 0
	tt.SubscribeDesignerCellEdited(func(ev DesignerCellEditedEvent) {
		edits = append(edits, strconv.Itoa(ev.Col)+"="+ev.Text)
	})
	tt.SubscribeRowsChanged(func(RowsChanged) { changed++ })

	tt.SetCellCursor(0, 0)
	tt.pasteFromClipboard("A\tB\nC\tD")

	if len(edits) != 4 {
		t.Errorf("OnCellEdited fired %d times for a 2x2 paste (%v), want 4", len(edits), edits)
	}
	if changed != 1 {
		t.Errorf("OnGridChanged fired %d times, want exactly 1 for the whole paste", changed)
	}
}

// A paste that lands entirely outside the grid changes nothing, so it must not
// announce a change either.
func TestGrid_PasteEntirelyOutOfRangeIsSilent(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	changed := 0
	tt.SubscribeRowsChanged(func(RowsChanged) { changed++ })
	tt.SetCellCursor(1, 1)
	tt.pasteFromClipboard("\n\nX")
	if changed != 0 {
		t.Errorf("OnGridChanged fired %d times for a paste that wrote nothing", changed)
	}
}
