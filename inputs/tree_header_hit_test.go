package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// stickyScrolledTree builds the shape a data table takes once it is tall enough
// to scroll under a pinned header: sticky header, internal scrolling, and more
// rows than fit.
func stickyScrolledTree(t *testing.T) *Tree {
	t.Helper()
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name", Sortable: true}, {Title: "State", Sortable: true}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.StickyHeader = true
	tt.ShowSort = true
	tt.OverflowY = OverflowAuto
	items := make([]Row, 0, 60)
	for i := 0; i < 60; i++ {
		items = append(items, Row{
			Key:   RowKey("row" + strconv.Itoa(i)),
			Label: "row" + strconv.Itoa(i),
			Texts: []string{"row" + strconv.Itoa(i), "state"},
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	return tt
}

// scrollBy advances the wheel n notches and returns the resulting offset.
func scrollBy(tt *Tree, notches int) int {
	for i := 0; i < notches; i++ {
		tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: 150, Y: 150}, DY: -1})
	}
	return tt.ScrollY
}

// headerPoint is the centre of the header strip at x.
func headerPoint(tt *Tree, x int) render.Point {
	return render.Point{X: x, Y: tt.headerTop() + tt.headerH()/2}
}

// A pinned header must stay clickable at every scroll offset. The Tree lays out
// a cell widget for EVERY visible row, including rows scrolled up behind the
// sticky header — Draw clips them, but dispatch.HitTest works off bounds, so a
// partially-scrolled row's cells sit on top of the header and take the hit.
// Events bubble, so whether the click still reaches the header depends on
// whether the cell consumes it; this pins the outcome rather than the mechanism.
func TestTree_StickyHeaderStaysHittableWhileScrolled(t *testing.T) {
	gridTheme(t)
	tt := stickyScrolledTree(t)

	// Sweep both axes: a cell only straddles the header at partial scroll
	// offsets, and only over the x span its text occupies, so a single point at
	// a single offset proves nothing.
	for notch := 1; notch <= 30; notch++ {
		scrollBy(tt, 1)
		for x := tt.Bounds().X + 2; x < tt.Bounds().Right()-2; x += 3 {
			p := headerPoint(tt, x)
			hit := dispatch.HitTest(tt, p)
			if hit == nil {
				t.Fatalf("scrollY=%d: header point %v hit nothing", tt.ScrollY, p)
			}
			if hit != core.Widget(tt) {
				t.Fatalf("scrollY=%d: header point %v hit %q (%T) instead of the tree — a scrolled-out row's cell is layered over the pinned header",
					tt.ScrollY, p, hit.Base().ID(), hit)
			}
		}
	}
}

// The consequence a user sees: clicking a sortable header while scrolled must
// still sort. This is the end-to-end version of the hit-test property above.
func TestTree_HeaderSortClickWorksWhileScrolled(t *testing.T) {
	gridTheme(t)
	tt := stickyScrolledTree(t)
	scrollBy(tt, 4)

	sorted := -1
	tt.SubscribeSortChanged(func(ev SortChangedEvent) { sorted = ev.Column })

	p := headerPoint(tt, 60)
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
	tt.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})

	if sorted != 0 {
		t.Errorf("clicking the sortable header at scrollY=%d did not sort column 0 (OnSortChanged saw %d)", tt.ScrollY, sorted)
	}
}

// No cell widget may be laid out over the header strip. The header owns that
// band — sort, the "⋮" menu, the funnel and the resize dividers all live there —
// so a body cell overlapping it is a click thief regardless of how the event
// eventually bubbles.
func TestTree_NoCellIsLaidOutOverTheHeader(t *testing.T) {
	gridTheme(t)
	tt := stickyScrolledTree(t)

	for notch := 1; notch <= 30; notch++ {
		scrollBy(tt, 1)
		hdr := render.Rect{X: tt.Bounds().X, Y: tt.headerTop(), W: tt.Bounds().W, H: tt.headerH()}
		for _, ch := range tt.Children() {
			b := ch.Bounds()
			if b.W <= 0 || b.H <= 0 {
				continue
			}
			if b.Y < hdr.Bottom() && b.Bottom() > hdr.Y && b.X < hdr.Right() && b.Right() > hdr.X {
				t.Fatalf("scrollY=%d: cell %q at %v overlaps the header strip %v", tt.ScrollY, ch.Base().ID(), b, hdr)
			}
		}
	}
}
