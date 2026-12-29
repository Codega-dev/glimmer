package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// unknownTotalSource answers its rows on the first page and never says how
// many there are, so the Tree keeps one loading row after them.
type unknownTotalSource struct {
	rows    []Row
	changes core.Publisher[data.Change[Row]]
}

func (s *unknownTotalSource) Columns() []TreeColumn { return nil }
func (s *unknownTotalSource) Page(_ RowKey, offset, _ int, done func(Page, error)) {
	if offset > 0 {
		done(Page{Total: -1}, nil)
		return
	}
	done(Page{Items: s.rows, Total: -1}, nil)
}
func (s *unknownTotalSource) Changes() *core.Publisher[data.Change[Row]] { return &s.changes }

// TestTree_LoadingRowDoesNotWidenColumns pins that a row still loading has no
// say in column widths: its empty cells would measure at an empty Label's
// placeholder width and leave a content-sized icon column far wider than its
// icons, until the reader scrolled to the end of the list.
func TestTree_LoadingRowDoesNotWidenColumns(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: prev.Tokens, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
	build := func(src DataSource) *Tree {
		tt := NewTable("loading-width")
		tt.SetColumns([]TreeColumn{
			{Title: "Kind", Sizing: ColumnContent, HideTitle: true, ValueIcons: []ValueIcon{{Value: "page", Icon: theme.IconFile}}},
			{Title: "Name"},
		})
		tt.HideRoot = true
		tt.SetSource(src)
		tt.Layout(render.Rect{W: 400, H: 200})
		return tt
	}
	rows := []Row{{Key: "a", Label: "page", Texts: []string{"page", "a"}}}
	sized := build(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	open := build(&unknownTotalSource{rows: rows})
	if n := len(open.visible); n != 2 || !open.isSkeletonRow(1) {
		t.Fatalf("premise: want one row and one loading row, have %d rows", n)
	}
	if w := sized.ColumnWidths()[0]; w >= emptyLabelW {
		t.Fatalf("premise: icon column = %dpx, want narrower than an empty label", w)
	}
	if got, want := open.ColumnWidths()[0], sized.ColumnWidths()[0]; got != want {
		t.Errorf("icon column = %dpx with a loading row, want %dpx as without one", got, want)
	}
}
