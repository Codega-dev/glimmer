package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestTree_EmptyMeasure_AddRowAddsTopBand(t *testing.T) {
	tt := NewTree("t")
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Refresh()
	if len(tt.visible) != 0 {
		t.Fatalf("expected an empty visible list, got %d rows", len(tt.visible))
	}

	c := render.Constraints{MaxW: 600, MaxH: 600}

	bare := tt.Measure(c).H
	if want := tt.headerH() + tt.rowH(); bare != want {
		t.Errorf("empty tree (no add subscriber) H = %d, want %d (header + one reserved row)", bare, want)
	}

	tt.SubscribeAddRow(func() {})
	band := tt.topBandH()
	if got, want := tt.Measure(c).H, bare+band; got != want {
		t.Errorf("empty tree (add subscribed) H = %d, want %d (header + reserved row + top band)", got, want)
	}

	if band < addRowHeight {
		t.Errorf("top band H = %d, want >= addRowHeight (%d)", band, addRowHeight)
	}
}
