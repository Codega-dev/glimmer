package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestTree_TopBand_FilterAndAddRowShareHorizon(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "State"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowFilter = true
	tt.SubscribeAddRow(func() {})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "One", Label: "One"}, Row{Key: "Two", Label: "Two"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Refresh()

	const width = 600
	b := render.Rect{X: 10, Y: 20, W: width, H: 300}
	tt.Layout(b)

	band := tt.topBandH()
	if band <= 0 {
		t.Fatalf("topBandH = %d, want a reserved band (ShowFilter + OnAdd are both set)", band)
	}

	bar := tt.ensureFilterBar().Bounds()
	btn := tt.trailingGroupFor().Bounds()
	if tt.trailingAddBtn.Bounds().W == 0 || tt.trailingAddBtn.Bounds().H == 0 {
		t.Fatalf("add-row button not laid out: %+v", tt.trailingAddBtn.Bounds())
	}

	barMid := bar.Y + bar.H/2
	btnMid := btn.Y + btn.H/2
	if d := barMid - btnMid; d < -1 || d > 1 {
		t.Errorf("filter bar centre %d and add-row centre %d differ by %d, want them on one horizon",
			barMid, btnMid, d)
	}

	inset := tt.topBandInset()
	if got, want := btn.Right(), b.Right()-inset; got != want {
		t.Errorf("add-row right edge = %d, want %d (inset %d from the widget edge)", got, want, inset)
	}

	if got, want := bar.X, b.X+inset; got != want {
		t.Errorf("filter bar X = %d, want %d", got, want)
	}
	if bar.Right() > btn.X {
		t.Errorf("filter bar right edge %d overlaps the add-row button at %d", bar.Right(), btn.X)
	}

	if bar.Y < b.Y || btn.Y < b.Y {
		t.Errorf("band content starts above the widget: bar.Y=%d btn.Y=%d, widget Y=%d", bar.Y, btn.Y, b.Y)
	}
	if got, want := tt.HeaderTop(), b.Y+band; got != want {
		t.Errorf("HeaderTop = %d, want %d (widget Y + band)", got, want)
	}
	if bar.Bottom() > tt.HeaderTop() || btn.Bottom() > tt.HeaderTop() {
		t.Errorf("band content overruns into the header: bar.Bottom=%d btn.Bottom=%d headerTop=%d",
			bar.Bottom(), btn.Bottom(), tt.HeaderTop())
	}
}

func TestTree_TopBand_AddRowOnlyStillReservesBand(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SubscribeAddRow(func() {})
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "One", Label: "One"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if tt.topBandH() < addRowHeight {
		t.Errorf("topBandH = %d with OnAdd only, want >= addRowHeight (%d)", tt.topBandH(), addRowHeight)
	}
	if tt.trailingGroupRect().IsEmpty() {
		t.Error("trailingGroupRect is empty with a designer-add subscriber")
	}

	if got := tt.footerH(); got != 0 {
		t.Errorf("footerH = %d, want 0 (OnAdd suppresses the sticky insert footer)", got)
	}
}

func TestTree_TopBand_AbsentWithoutAffordances(t *testing.T) {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "One", Label: "One"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if got := tt.topBandH(); got != 0 {
		t.Errorf("topBandH = %d on a Tree with no filter and no OnAdd, want 0", got)
	}
	if got, want := tt.HeaderTop(), tt.Bounds().Y; got != want {
		t.Errorf("HeaderTop = %d, want %d (header flush with the widget top)", got, want)
	}
}
