package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func clickRow(l *Tree, row int) {
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft,
		Pos: render.Point{X: 20, Y: 8 + row*l.RowHeightPx()}})
}

func TestRowClicked_FiresOnEveryClickIncludingReclick(t *testing.T) {
	l := NewList("l")
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "A", Label: "A"}, Row{Key: "B", Label: "B"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	var got []RowActivated
	l.SubscribeRowClicked(func(ev RowActivated) { got = append(got, ev) })

	clickRow(l, 1)
	clickRow(l, 1)

	if len(got) != 2 {
		t.Fatalf("clicks fired %d events, want 2 (must re-fire on the selected row)", len(got))
	}
	for i, ev := range got {
		if ev.Node == nil || ev.Node.Label != "B" {
			t.Errorf("event %d: node = %+v, want row B", i, ev.Node)
		}
	}
}

func TestRowClicked_CaretClickDoesNotFire(t *testing.T) {
	tt := NewTree("t")
	tt.SuppressHeader = true
	tt.HideRoot = true
	ttKids := map[RowKey][]Row{"P": []Row{
		{Key: "c", Label: "c"},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "P", Label: "P", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	var parent *TreeNode
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "P" {
			parent = n
		}
	}
	if parent == nil {
		t.Fatal("parent row not visible")
	}

	fired := 0
	tt.SubscribeRowClicked(func(RowActivated) { fired++ })

	before := parent.Expanded
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft,
		Pos: render.Point{X: tt.caretXOf(parent) + 2, Y: 8}})

	if parent.Expanded == before {
		t.Fatal("caret click did not toggle expansion — the test missed the caret zone")
	}
	if fired != 0 {
		t.Errorf("caret click fired RowClicked %d times, want 0", fired)
	}
}

func TestRowClicked_DisabledRowDoesNotFire(t *testing.T) {
	l := NewList("l")
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "A", Disabled: true, Label: "A"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	fired := 0
	l.SubscribeRowClicked(func(RowActivated) { fired++ })
	clickRow(l, 0)

	if fired != 0 {
		t.Errorf("disabled row fired RowClicked %d times, want 0", fired)
	}
}
