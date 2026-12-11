package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// setRowsFor binds n flat label rows (cycling rowA..rowZ) to a dropdown
// List. Keys are positional (labels repeat every 26); assertions read
// labels, never keys.
func setRowsFor(l *Tree, n int) {
	items := make([]Row, n)
	for i := range items {
		label := "row" + string(rune('A'+i%26))
		items[i] = Row{Key: RowKey("row#" + strconv.Itoa(i)), Label: label}
	}
	l.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
}

// TestDropdownList_ScrollMathAndClamp verifies the scroll layer: a List taller
// than the body reports a positive maxScroll, wheel scrolling clamps to
// [0, maxScroll], and a roomy body reports no scroll.
func TestDropdownList_ScrollMathAndClamp(t *testing.T) {
	d := newDropdownList("dl")
	setRowsFor(d.list, 100)
	d.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 200})
	rh := d.rowHeight() // content-derived; single-line rows are uniform

	if d.contentHeight() != 100*rh {
		t.Fatalf("contentHeight=%d, want %d", d.contentHeight(), 100*rh)
	}
	max := d.maxScroll()
	if max != 100*rh-200 {
		t.Fatalf("maxScroll=%d, want %d", max, 100*rh-200)
	}
	d.list.OnWheel(&core.WheelEvent{DY: -1000}) // scroll down hard
	if d.scrollY != max {
		t.Errorf("over-scroll down: scrollY=%d, want %d", d.scrollY, max)
	}
	if d.list.ScrollY != d.scrollY {
		t.Errorf("List.ScrollY=%d not synced to dropdownList.scrollY=%d", d.list.ScrollY, d.scrollY)
	}
	d.list.OnWheel(&core.WheelEvent{DY: 1000}) // scroll up hard
	if d.scrollY != 0 {
		t.Errorf("over-scroll up: scrollY=%d, want 0", d.scrollY)
	}

	// Roomy body: everything fits, no scroll.
	d.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 5000})
	if d.maxScroll() != 0 {
		t.Errorf("in a 5000px body everything fits; maxScroll=%d, want 0", d.maxScroll())
	}
}

// TestDropdownList_ScrollToRow keeps a target row in view.
func TestDropdownList_ScrollToRow(t *testing.T) {
	d := newDropdownList("dl")
	setRowsFor(d.list, 100)
	d.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 200})
	rh := d.rowHeight()

	d.scrollToRow(50)              // row 50 top = 50*rh; scroll so it sits at the bottom edge
	if d.scrollY != 50*rh-200+rh { // bottom(51*rh) - bodyH(200)
		t.Errorf("scrollToRow(50): scrollY=%d, want %d", d.scrollY, 50*rh-200+rh)
	}
	d.scrollToRow(0) // back to top
	if d.scrollY != 0 {
		t.Errorf("scrollToRow(0): scrollY=%d, want 0", d.scrollY)
	}
}

// TestDropdownList_ClickRoutesToListSelection proves the List handles clicks
// natively through dropdownList (the dispatcher routes into the child List).
func TestDropdownList_ClickRoutesToListSelection(t *testing.T) {
	d := newDropdownList("dl")
	setRowsFor(d.list, 5)
	d.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 400})

	var activated *TreeNode
	d.list.activateOnClick = true
	d.list.SubscribeActivated(func(ev RowActivated) { activated = ev.Node })
	// Click in the band of the third visible row.
	d.list.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 20, Y: 8 + 2*d.list.RowHeightPx()}})

	if activated == nil || activated.Label != "rowC" {
		t.Errorf("click on row 2 should activate rowC, got %v", activated)
	}
}
