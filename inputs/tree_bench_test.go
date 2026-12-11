package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// benchTree builds a laid-out 1000-row, 8-column flat Tree, the shape the
// per-frame Children / Draw hot paths are measured on.
func benchTree() *Tree {
	cols := make([]TreeColumn, 8)
	for i := range cols {
		cols[i] = TreeColumn{Title: fmt.Sprintf("C%d", i)}
	}
	rows := make([]Row, 1000)
	for i := range rows {
		texts := make([]string, len(cols))
		for c := range texts {
			texts[c] = fmt.Sprintf("r%d c%d", i, c)
		}
		rows[i] = Row{Key: RowKey(fmt.Sprintf("r%d", i)), Label: texts[0], Texts: texts}
	}
	tt := NewTree("bench")
	tt.SetColumns(cols)
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 600})
	return tt
}

func BenchmarkTreeChildren(b *testing.B) {
	tt := benchTree()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = tt.Children()
	}
}

func BenchmarkTreeDraw(b *testing.B) {
	tt := benchTree()
	s := canvas.NewCPUSurface(1200, 600)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Draw(s)
	}
}
