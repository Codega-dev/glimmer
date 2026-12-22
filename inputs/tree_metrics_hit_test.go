package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// rowAtBodyYLinearScan is the reference linear scan the binary-search
// rowAtBodyY must agree with on every reachable body-local Y: walk the
// rows in order and return the first whose span [rowYs[i], rowYs[i+1])
// contains y, plus the two documented edge rules (y < 0 is -1; a y in the
// band before the first row maps to row 0 when there are rows).
func rowAtBodyYLinearScan(tt *Tree, y int) int {
	if y < 0 {
		return -1
	}
	tt.ensureRowYs()
	if len(tt.visible) > 0 && y < tt.rowYs[0] {
		return 0
	}
	for i := range tt.visible {
		if y >= tt.rowYs[i] && y < tt.rowYs[i+1] {
			return i
		}
	}
	return -1
}

// checkRowAtBodyYAgainstScan asserts rowAtBodyY and the linear reference
// agree for every y from -2 to one past the total body height, so boundary
// Ys (the exact row seams, the end, and the drop-gap band) are covered.
func checkRowAtBodyYAgainstScan(t *testing.T, name string, tt *Tree) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		tt.ensureRowYs()
		end := tt.rowYs[len(tt.rowYs)-1]
		for y := -2; y <= end+2; y++ {
			want := rowAtBodyYLinearScan(tt, y)
			if got := tt.rowAtBodyY(y); got != want {
				t.Fatalf("rowAtBodyY(%d) = %d, linear scan says %d (rows=%d, end=%d)",
					y, got, want, len(tt.visible), end)
			}
		}
	})
}

// scanTree builds a laid-out flat Tree of n rows; rowH, when non-nil,
// gives RowHeightFn the per-row height (the variable-height case).
func scanTree(tb testing.TB, id string, n int, rowH func(i int) int) *Tree {
	tb.Helper()
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{Key: RowKey(fmt.Sprintf("r%d", i)), Label: fmt.Sprintf("row %d", i)}
	}
	tt := NewTree(id)
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	if rowH != nil {
		tt.RowHeightFn = func(node *TreeNode) int { return rowH(scanRowIndexOf(node.Label)) }
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 600})
	return tt
}

// scanRowIndexOf recovers the row index a scanTree row's label encodes.
func scanRowIndexOf(label string) int {
	n := 0
	for _, c := range label {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func TestRowAtBodyYMatchesLinearScan(t *testing.T) {
	// Uniform rows: the common flat-table case.
	uniform := scanTree(t, "uniform-rows", 40, nil)
	checkRowAtBodyYAgainstScan(t, "uniform", uniform)

	// Variable row heights: alternating tall/short rows give uneven spans,
	// the case where an off-by-one in the search boundary shows up.
	varHeights := scanTree(t, "variable-rows", 30, func(i int) int { return 20 + (i%3)*13 })
	checkRowAtBodyYAgainstScan(t, "variable", varHeights)

	// An open drop gap above row 0: the band before rowYs[0] must map to
	// row 0 (its before-zone), never -1, and rows at/below the gap shift.
	gap := scanTree(t, "drop-gap-above-0", 20, nil)
	gap.dropGapRow = 0
	gap.dropGapH = 17
	gap.rebuildRowYs()
	checkRowAtBodyYAgainstScan(t, "drop-gap-above-row-0", gap)

	// Zero-height rows: rebuildRowYs clamps rowHOf at 1, so a truly empty
	// span needs the cache edited directly. Two consecutive zero-height
	// rows exercise the walk-back that keeps the zero-height rows from
	// being preferred over the row that actually contains y.
	zeros := scanTree(t, "zero-height-rows", 20, nil)
	zeros.rebuildRowYs()
	zh := map[int]bool{2: true, 5: true, 6: true, 11: true}
	for i := 1; i <= len(zeros.visible); i++ {
		if zh[i-1] {
			zeros.rowYs[i] = zeros.rowYs[i-1]
		}
	}
	checkRowAtBodyYAgainstScan(t, "zero-height", zeros)

	// Empty tree: no rows at all, every y is -1.
	empty := scanTree(t, "empty-tree", 0, nil)
	checkRowAtBodyYAgainstScan(t, "empty", empty)
}

func BenchmarkRowAtBodyY(b *testing.B) {
	const n = 50000
	tt := scanTree(b, "bench-row-at-body-y", n, nil)
	tt.ensureRowYs()
	end := tt.rowYs[len(tt.rowYs)-1]
	ys := make([]int, n)
	for i := range ys {
		// Deterministic spread over the whole body, including the seams.
		ys[i] = (i * 7919) % (end + 1)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		y := ys[i%len(ys)]
		if tt.rowAtBodyY(y) < -1 {
			b.Fatal("impossible row index")
		}
	}
}
