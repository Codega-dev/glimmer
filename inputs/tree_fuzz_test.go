package inputs

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func fuzzGrid(rows, cols int) *Tree {
	tt := NewTree("f")
	cs := make([]TreeColumn, cols)
	for i := range cs {
		cs[i] = TreeColumn{Title: "c" + strconv.Itoa(i)}
	}
	tt.SetColumns(cs)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.GridEdit = true
	tt.ShowFilter = true
	root := &TreeNode{Expanded: true}
	for r := 0; r < rows; r++ {
		texts := make([]string, cols)
		for c := range texts {
			texts[c] = strconv.Itoa(r) + "-" + strconv.Itoa(c)
		}
		label := "r" + strconv.Itoa(r)
		if cols > 0 {
			label = texts[0]
		}
		root.Children = append(root.Children, &TreeNode{Label: label, Texts: texts})
	}
	// the paste and mutation-script harnesses drive
	// staticMutator writes and RemoveChild; sourced equivalents arrive via
	// host Mutator / Changes (same split as tree_gridedit_test.go).
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 3, Y: 5, W: 300, H: 200})
	return tt
}

func assertStructurallySound(t *testing.T, tt *Tree) {
	t.Helper()
	n := len(tt.VisibleNodes())
	if got := len(tt.columnWidths()); got != len(tt.Columns()) {
		t.Fatalf("columnWidths has %d entries for %d columns", got, len(tt.Columns()))
	}
	for i, w := range tt.columnWidths() {
		if w < 0 {
			t.Fatalf("column %d width %d is negative", i, w)
		}
	}
	prev := 0
	for i := 0; i < n; i++ {
		y := tt.rowYOf(i)
		if y < prev {
			t.Fatalf("rowYs not monotonic at %d: %d after %d", i, y, prev)
		}
		prev = y
	}
	if r, c := tt.cursorRow, tt.cursorCol; r >= n || c >= len(tt.Columns()) {
		t.Fatalf("cell cursor (%d,%d) out of range for %dx%d", r, c, n, len(tt.Columns()))
	}
	for _, node := range tt.VisibleNodes() {
		if node == nil {
			t.Fatal("visible list contains a nil node")
		}
	}
}

func FuzzTreePaste(f *testing.F) {
	f.Add("A\tB\nC\tD", 0, 0)
	f.Add("", -1, -1)
	f.Add("\t\t\t", 2, 1)
	f.Add("\r\n\r\n", 1, 0)
	f.Add("only-one-cell", 99, 99)
	f.Add("\x00\xff�", 0, 1)
	f.Add("a\nb\nc\nd\ne\nf\ng", 1, 1)

	f.Fuzz(func(t *testing.T, text string, row, col int) {
		tt := fuzzGrid(4, 3)
		before := len(tt.VisibleNodes())

		if row >= 0 && col >= 0 {
			tt.SetCellCursor(row%8, col%8)
		}
		tt.pasteFromClipboard(text)
		if got := len(tt.VisibleNodes()); got != before {
			t.Fatalf("paste changed the row count from %d to %d", before, got)
		}
		assertStructurallySound(t, tt)
	})
}

func FuzzTreeFilter(f *testing.F) {
	f.Add("r", 0, 0)
	f.Add("", 1, 1)
	f.Add("0-0", 0, 2)
	f.Add("\x00", 2, 3)
	f.Add("ROW", 1, 4)
	f.Add("999999999999999999999", 0, 1)
	f.Add("-1.5e400", 0, 3)
	f.Add("0-0,1-0", 0, 5)
	f.Add(",", 1, 6)
	f.Add("0-1,0-1", 1, 5)
	f.Add("  0-2  ", 2, 5)
	f.Add("nomatch", 0, 6)

	ops := []FilterOp{
		FilterContains, FilterEquals, FilterStartsWith, FilterGreaterThan, FilterLessThan,
		FilterIsOneOf, FilterIsNotOneOf,
	}
	f.Fuzz(func(t *testing.T, value string, col, op int) {
		tt := fuzzGrid(6, 3)
		if col < 0 {
			col = -col
		}
		if op < 0 {
			op = -op
		}

		chosen := ops[op%len(ops)]
		filter := ColumnFilter{Op: chosen, Value: value}
		if chosen.IsSet() {
			filter.Values = strings.Split(value, ",")
		}
		tt.SetColumnFilter(col%4, filter)
		tt.Layout(tt.Bounds())

		if got, max := len(tt.VisibleNodes()), 6; got > max {
			t.Fatalf("filtering produced %d rows out of %d", got, max)
		}

		for _, n := range tt.VisibleNodes() {
			if !tt.passesFilters(n) {
				t.Fatalf("row %q is visible but fails its own filter", n.Label)
			}
		}
		assertStructurallySound(t, tt)
	})
}

func FuzzTreeMutationScript(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{5, 5, 5, 5})
	f.Add([]byte{9, 0, 9, 0, 9, 0})
	f.Add([]byte{})
	f.Add([]byte{255, 128, 64, 32, 16, 8, 4, 2, 1})

	f.Fuzz(func(t *testing.T, script []byte) {
		if len(script) > 64 {
			script = script[:64]
		}
		tt := fuzzGrid(5, 3)
		bounds := tt.Bounds()
		for i, b := range script {
			vis := tt.VisibleNodes()
			pick := func() *TreeNode {
				if len(vis) == 0 {
					return nil
				}
				return vis[int(b)%len(vis)]
			}
			switch b % 10 {
			case 0:
				if n := pick(); n != nil {
					n.Expanded = !n.Expanded
					tt.Refresh()
				}
			case 1:
				if n := pick(); n != nil {
					tt.Select(n)
				}
			case 2:
				tt.ClearSelection()
			case 3:
				tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: bounds.X + 10, Y: bounds.Y + 50}, DY: float64(int(b)%7) - 3})
			case 4:
				tt.Layout(render.Rect{X: bounds.X, Y: bounds.Y, W: 20 + int(b), H: 20 + int(b)*2})
			case 5:
				tt.SetColumnFilter(int(b)%3, ColumnFilter{Op: FilterContains, Value: string(rune('0' + int(b)%10))})
			case 6:
				tt.ClearColumnFilter(int(b) % 3)
			case 7:
				tt.SetCellCursor(int(b)%7, int(b)%4)
			case 8:
				tt.gridHandleKey(gridKey([]core.Key{
					core.KeyArrowUp, core.KeyArrowDown, core.KeyArrowLeft,
					core.KeyArrowRight, core.KeyTab, core.KeyEnter, core.KeyDelete,
				}[int(b)%7]))
			case 9:
				if n := pick(); n != nil && n.parent != nil {
					n.parent.RemoveChild(n)
				}
			}
			tt.Layout(tt.Bounds())
			assertStructurallySound(t, tt)
			if t.Failed() {
				t.Fatalf("failed after script step %d (op %d)", i, b%10)
			}
		}
	})
}

func FuzzTreeColumnSpec(f *testing.F) {
	f.Add(3, 100, 0, 0, 200)
	f.Add(1, 0, 0, 0, 10)
	f.Add(5, 50, 80, 40, 100)
	f.Add(2, -10, -10, -10, -10)
	f.Add(4, 1<<20, 1<<20, 1<<20, 1<<20)

	f.Fuzz(func(t *testing.T, cols, width, minW, maxW, treeW int) {
		if cols < 0 {
			cols = -cols
		}
		cols %= 8
		tt := NewTree("f")
		cs := make([]TreeColumn, cols)
		for i := range cs {
			cs[i] = TreeColumn{
				Title:    "c" + strconv.Itoa(i),
				Width:    width,
				MinWidth: minW,
				MaxWidth: maxW,
				Sizing:   []ColumnSizing{ColumnAuto, ColumnFixed, ColumnContent, ColumnStretch}[i%4],
			}
		}
		tt.SetColumns(cs)
		tt.HideRoot = true
		ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a", Texts: []string{"a", "b", "c", "d", "e", "f", "g", "h"}}}, Key: func(r Row) RowKey {
			return r.Key
		}, Row: func(r Row) Row {
			return r
		}}
		tt.SetSource(ttSrc)

		w := treeW % 4096
		if w < 0 {
			w = -w
		}
		tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: 200})
		tt.Measure(render.Constraints{MaxW: w, MaxH: 200})

		widths := tt.columnWidths()
		if len(widths) != cols {
			t.Fatalf("got %d widths for %d columns", len(widths), cols)
		}
		for i, cw := range widths {
			if cw < 0 {
				t.Fatalf("column %d resolved to a negative width %d", i, cw)
			}
		}
		assertStructurallySound(t, tt)
	})
}

func FuzzColumnFilterSetOps(f *testing.F) {
	f.Add("Paid", "Paid,Pending")
	f.Add("paid", "PAID")
	f.Add(" Paid ", "Paid")
	f.Add("", "")
	f.Add("", "Paid")
	f.Add("Paid", "")
	f.Add("\x00", "\x00")
	f.Add("a,b", "a,b")
	f.Add("Ünïcode", "ünïcode")

	f.Fuzz(func(t *testing.T, cell, members string) {
		values := strings.Split(members, ",")
		in := ColumnFilter{Op: FilterIsOneOf, Values: values}
		out := ColumnFilter{Op: FilterIsNotOneOf, Values: values}

		if in.matches(cell) == out.matches(cell) {
			t.Fatalf("cell %q vs members %q: is-one-of and is-not-one-of both %v",
				cell, members, in.matches(cell))
		}

		anyEquals := false
		for _, v := range values {
			if (ColumnFilter{Op: FilterEquals, Value: v}).matches(cell) {
				anyEquals = true
				break
			}
		}

		allNonBlank := true
		for _, v := range values {
			if strings.TrimSpace(v) == "" {
				allNonBlank = false
				break
			}
		}
		if allNonBlank && in.matches(cell) != anyEquals {
			t.Fatalf("cell %q vs members %q: is-one-of=%v but equals-any=%v",
				cell, members, in.matches(cell), anyEquals)
		}

		reversed := make([]string, len(values))
		for i, v := range values {
			reversed[len(values)-1-i] = v
		}
		if got := (ColumnFilter{Op: FilterIsOneOf, Values: reversed}).matches(cell); got != in.matches(cell) {
			t.Fatalf("cell %q vs members %q: reversing the member order changed the verdict", cell, members)
		}
	})
}
