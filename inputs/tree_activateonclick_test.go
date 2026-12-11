package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestList_ActivateOnClick(t *testing.T) {
	l := NewList("l")
	l.activateOnClick = true
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "A", Label: "A"}, Row{Key: "B", Label: "B"}, Row{Key: "C", Label: "C"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	var activated *TreeNode
	l.SubscribeActivated(func(ev RowActivated) { activated = ev.Node })

	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 20, Y: 8 + l.RowHeightPx()}})

	if activated == nil || activated.Label != "B" {
		t.Errorf("single-click with ActivateOnClick should activate row B, got %v", activated)
	}
}

func TestList_NoActivateOnClickByDefault(t *testing.T) {
	l := NewList("l")
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "A", Label: "A"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	activated := false
	l.SubscribeActivated(func(RowActivated) { activated = true })
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 20, Y: 8}})

	if activated {
		t.Error("default List should not activate on single-click")
	}
}
