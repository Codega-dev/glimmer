package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// shrinkingRows answers at once. Its first page tells of more rows than there are
// when the rest is asked for.
type shrinkingRows struct {
	changes core.Publisher[Change]
	asked   int
}

func (s *shrinkingRows) Columns() []TreeColumn            { return []TreeColumn{{Title: "Name"}} }
func (s *shrinkingRows) Changes() *core.Publisher[Change] { return &s.changes }
func (s *shrinkingRows) Page(_ data.Key, _, _ int, done func(data.Page[Row], error)) {
	s.asked++
	n, total := 3, 9
	if s.asked > 1 {
		n, total = 7, 7
	}
	var rows []Row
	for i := range n {
		rows = append(rows, Row{Key: RowKey(fmt.Sprint(i)), Label: fmt.Sprint("row ", i)})
	}
	done(data.Page[Row]{Items: rows, Total: total}, nil)
}

// Draw asks for the page of a row that is not there yet. A source that answers at
// once changes the rows while they are drawn: what is drawn is what there is then.
func TestTreeDrawsTheRowsAPageAskedForInDrawLeaves(t *testing.T) {
	editorTestTheme(t)
	src := &shrinkingRows{}
	tt := NewTree("rows")
	tt.SetSource(src)
	tt.Layout(render.Rect{W: 300, H: 600})
	if got := len(tt.visible); got != 9 {
		t.Fatalf("%d rows before the draw, want 9", got)
	}
	tt.Draw(canvas.NewCPUSurface(300, 600))
	if got := len(tt.visible); got != 7 || src.asked != 2 {
		t.Errorf("%d rows after %d pages, want 7 after 2", got, src.asked)
	}
}
