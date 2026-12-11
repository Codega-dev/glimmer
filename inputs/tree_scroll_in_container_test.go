package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// TestTreeInScrollContainer_ClippedRowsBecomeReachable reproduces the shape a
// read-only nav sidebar (e.g. garnish's wiki page) uses: a fixed-width,
// vertically-scrolling Container wrapping a Tree taller than the viewport. A
// bare Tree does not scroll itself — Tree.Draw clips rows to its body and
// nothing inside Tree mutates ScrollY — so rows past the fold are unreachable
// unless a parent owns the scroll. This guards that the Container's OverflowY
// picks up Tree.Measure's full content height and makes those rows reachable.
func TestTreeInScrollContainer_ClippedRowsBecomeReachable(t *testing.T) {
	scrollTheme(t)

	tree := NewTree("Tree1")
	tree.SuppressHeader = true
	tree.HideRoot = true
	tree.MinimalChrome = true
	tree.SetStretch(1, 0) // fill the rail width; keep natural (full) height

	const rows = 40
	items := make([]Row, 0, rows)
	for i := 0; i < rows; i++ {
		label := fmt.Sprintf("page-%02d", i)
		items = append(items, Row{Key: RowKey(label), Label: label})
	}
	tree.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})

	sidebar := NewContainer("SidebarScroll")
	sidebar.SetLayout(layout.NewVerticalLayout(0))
	sidebar.OverflowY = OverflowAuto
	sidebar.AddChild(tree)

	// A short viewport so 40 rows (40*RowH) overflow well past 200px.
	sidebar.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})

	if !sidebar.scroll.showY {
		t.Fatalf("a Tree taller than the viewport must make the OverflowY:Auto container show a vertical scrollbar")
	}
	top := tree.Bounds().Y

	// Wheel to the bottom: the tree body shifts up so the previously-clipped
	// rows scroll into the viewport.
	for i := 0; i < 100; i++ {
		sidebar.OnWheel(&core.WheelEvent{DY: -1})
	}
	if sidebar.scroll.OffsetY <= 0 {
		t.Fatalf("wheeling should advance the scroll offset past 0, got %d", sidebar.scroll.OffsetY)
	}
	if got := tree.Bounds().Y; got >= top {
		t.Fatalf("the tree body should shift up to reveal clipped rows: body Y = %d, want < %d", got, top)
	}
}
