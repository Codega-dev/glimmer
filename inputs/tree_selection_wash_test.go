package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func washTree(n int, r render.Rect) *inputs.Tree {
	tt := inputs.NewList("wash")
	tt.Selection = inputs.SelectionMulti
	tt.HideRoot = true
	tt.SuppressHeader = true
	items := make([]inputs.Row, 0, n)
	for i := range n {
		items = append(items, inputs.Row{Key: inputs.RowKey("row" + string(rune('0'+i))), Label: string(rune('A' + i))})
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Layout(r)
	return tt
}

func drawTreeImage(tt *inputs.Tree) *image.RGBA {
	b := tt.Bounds()
	s := canvas.NewCPUSurface(b.Right()+20, b.Bottom()+20)
	s.FillRect(image.Rect(0, 0, b.Right()+20, b.Bottom()+20), color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff})
	tt.Draw(s)
	return s.Image()
}

func TestTreeAdjacentSelectedRowsJoinWithoutNotch(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	tt := washTree(3, render.Rect{X: 10, Y: 10, W: 320, H: 120})
	tt.MinimalChrome = true // no row dividers between adjacent selected rows
	vis := tt.VisibleNodes()
	tt.Select(vis[0])
	tt.Select(vis[1])
	img := drawTreeImage(tt)

	edgeY := tt.CellRect(1, 0).Y
	b := tt.Bounds()
	// The wash colour as painted: sample the interior of row 0, away from
	// the bar and the label, then require both sides of the shared edge to
	// carry exactly it across the row's right portion, stopping one pixel
	// short of the frame's right border.
	want := img.RGBAAt(b.X+b.W/2, edgeY-6)
	for x := b.X + b.W/2; x < b.Right()-1; x++ {
		if got := img.RGBAAt(x, edgeY-1); got != want {
			t.Fatalf("pixel (%d,%d) above shared edge = %v, want selected wash %v", x, edgeY-1, got, want)
		}
		if got := img.RGBAAt(x, edgeY); got != want {
			t.Fatalf("pixel (%d,%d) below shared edge = %v, want selected wash %v", x, edgeY, got, want)
		}
	}
}

func TestTreeSelectionStaysInsideRoundedFrame(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	tt := inputs.NewTree("frame")
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = inputs.SelectionMulti
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: []inputs.Row{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}, {Key: "c", Label: "C"}},
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Layout(render.Rect{X: 10, Y: 10, W: 320, H: 140})
	plain := drawTreeImage(tt)

	tt.Select(tt.VisibleNodes()[2])
	hot := drawTreeImage(tt)

	// Pixels strictly outside the frame's bottom corner arcs (more than one
	// pixel past the arc, so AA boundary pixels don't count) must be
	// identical with and without the selection: the wash and the bar stay
	// inside the rounded outline.
	r := theme.ShapeRadius(render.Soft, tt.Bounds().W, tt.Bounds().W)
	if r <= 0 {
		t.Fatal("frame radius resolved to 0; test needs a rounded frame")
	}
	b := tt.Bounds()
	for _, side := range []struct {
		cx, cy int
		lo, hi int
	}{
		{b.X + r, b.Bottom() - r, b.X, b.X + r},
		{b.Right() - r, b.Bottom() - r, b.Right() - r, b.Right()},
	} {
		for y := side.cy; y <= b.Bottom(); y++ {
			for x := side.lo; x <= side.hi; x++ {
				dx, dy := x-side.cx, y-side.cy
				if dx*dx+dy*dy <= (r+1)*(r+1) {
					continue
				}
				if hot.RGBAAt(x, y) != plain.RGBAAt(x, y) {
					t.Fatalf("pixel (%d,%d) outside bottom corner changed with selection: %v vs %v", x, y, hot.RGBAAt(x, y), plain.RGBAAt(x, y))
				}
			}
		}
	}
}

func TestPopupRowWashStaysInsidePaperCorners(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })

	items := []menus.MenuItem{
		{Label: "Alpha", OnClick: func() {}},
		{Label: "Beta", OnClick: func() {}},
		{Label: "Gamma", OnClick: func() {}},
	}
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 20, Y: 20, W: 160, H: 32})

	m := inputs.NewMenu("popup", items)
	m.SetComplete(true)
	m.ShowAnchored(anchor)
	m.SetFilter("")
	m.MoveHighlight(0)
	if !m.IsOpen() {
		t.Fatal("menu did not open")
	}
	s := canvas.NewCPUSurface(500, 300)
	m.DrawOverlay(s)
	highlighted := s.Image()
	paper := m.PaperBounds()
	m.Hide()

	plain := inputs.NewMenu("popup2", items)
	plain.ShowAnchored(anchor)
	s2 := canvas.NewCPUSurface(500, 300)
	plain.DrawOverlay(s2)
	plainImg := s2.Image()

	// The anchor's shape (Soft) at its size gives the paper radius.
	r := theme.ShapeRadius(render.Soft, 160, 32)
	if r <= 0 {
		t.Fatal("paper radius resolved to 0; test needs a rounded paper")
	}
	// Pixels strictly outside the paper's top corner arcs (more than one
	// pixel past the arc, so AA boundary pixels don't count) must be
	// identical with and without the highlight.
	for _, side := range []struct {
		cx, cy int
		lo, hi int
	}{
		{paper.X + r, paper.Y + r, paper.X, paper.X + r},
		{paper.Right() - r, paper.Y + r, paper.Right() - r, paper.Right()},
	} {
		for y := paper.Y; y <= side.cy; y++ {
			for x := side.lo; x <= side.hi; x++ {
				dx, dy := x-side.cx, y-side.cy
				if dx*dx+dy*dy <= (r+1)*(r+1) {
					continue
				}
				if highlighted.RGBAAt(x, y) != plainImg.RGBAAt(x, y) {
					t.Fatalf("pixel (%d,%d) outside top corner changed with highlight: %v vs %v", x, y, highlighted.RGBAAt(x, y), plainImg.RGBAAt(x, y))
				}
			}
		}
	}
}
