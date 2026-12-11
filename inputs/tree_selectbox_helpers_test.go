package inputs

import (
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// selectBoxTheme stages a coloured theme: the render checks need the box's
// own ink to differ from the row behind it.
func selectBoxTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
			OnPrimary:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			Surface:          color.RGBA{R: 0xfe, G: 0xf7, B: 0xff, A: 0xff},
			SurfaceHigh:      color.RGBA{R: 0xec, G: 0xe6, B: 0xf0, A: 0xff},
			OnSurface:        color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
			OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
			Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
			OutlineVariant:   color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
			SpacingBase:      4,
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

var selectBoxBounds = render.Rect{X: 0, Y: 0, W: 320, H: 300}

// hoverBoxTree builds a flat four-row Multi table (rows r1..r4) with a
// visible header in the given selection style, laid out once.
func hoverBoxTree(t *testing.T, style SelectionStyle) (*Tree, []*TreeNode) {
	t.Helper()
	tt := NewTree("hb")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Kind"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.RowSeparator = RowNone
	tt.Selection = SelectionMulti
	tt.SelectionStyle = style
	var rows []*TreeNode
	for _, l := range []string{"r1", "r2", "r3", "r4"} {
		rows = append(rows, &TreeNode{Label: l, Texts: []string{"k"}})
	}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: rows})
	tt.Measure(render.Constraints{MaxW: selectBoxBounds.W, MaxH: selectBoxBounds.H})
	tt.Layout(selectBoxBounds)
	return tt, rows
}

// rowPoint is a point in row's body, clear of its box and cells' text.
func sbRowPoint(tt *Tree, row int) render.Point {
	r := tt.columnRectInRow(0, row)
	return render.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2}
}

// headerPoint is a point inside the header strip, clear of the box.
func sbHeaderPoint(tt *Tree) render.Point {
	return render.Point{X: tt.Bounds().X + tt.Bounds().W/2, Y: tt.headerTop() + tt.headerH()/2}
}

// moveTo drives a real mouse move through the Tree's handler, then the
// host's next Layout pass.
func sbMoveTo(tt *Tree, p render.Point) {
	tt.OnMouseMove(&core.MouseMoveEvent{Pos: p})
	tt.Layout(tt.Bounds())
}

// leaveTree drives the dispatcher's hover-leave event as the pointer exits
// the Tree.
func sbLeaveTree(tt *Tree) {
	b := tt.Bounds()
	tt.OnHover(&core.HoverEvent{Entered: false, Pos: render.Point{X: b.X + b.W + 20, Y: b.Y + b.H/2}})
	tt.Layout(tt.Bounds())
}

// clickAt drives a real dispatcher click at p, then a Layout pass.
func sbClickAt(t *testing.T, tt *Tree, p render.Point, mods core.Modifiers) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint(p), mods, time.Now())
	tt.Layout(tt.Bounds())
}

// boxCenter is the centre of node's laid-out selection box.
func sbBoxCenter(t *testing.T, tt *Tree, node *TreeNode) render.Point {
	t.Helper()
	cb, ok := tt.selBoxes[node]
	if !ok {
		t.Fatalf("row %q has no laid-out selection box", node.Label)
	}
	b := cb.Bounds()
	return render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

// childBoxLabels lists the rows whose selection box Children exposes, in
// row order.
func sbChildBoxLabels(tt *Tree) []string {
	in := map[core.Widget]bool{}
	for _, w := range tt.Children() {
		in[w] = true
	}
	out := []string{}
	for _, n := range tt.visible {
		if cb, ok := tt.selBoxes[n]; ok && in[core.Widget(cb)] {
			out = append(out, n.Label)
		}
	}
	return out
}

// renderTree paints tt onto a fresh CPU surface.
func sbRenderTree(tt *Tree) *canvas.CPUSurface {
	b := tt.Bounds()
	s := canvas.NewCPUSurface(b.X+b.W, b.Y+b.H)
	tt.Draw(s)
	return s
}

// boxPainted reports whether anything but one flat colour was painted
// inside node's box rect: a hidden box leaves only the row background.
func sbBoxPainted(t *testing.T, s *canvas.CPUSurface, tt *Tree, node *TreeNode) bool {
	t.Helper()
	return sbRectPainted(s, tt.selBoxes[node].Bounds())
}

func sbHeaderBoxPainted(s *canvas.CPUSurface, tt *Tree) bool {
	return sbRectPainted(s, tt.headerSelectAllFor().Bounds())
}

func sbRectPainted(s *canvas.CPUSurface, r render.Rect) bool {
	img := s.Image()
	ref := img.RGBAAt(r.X, r.Y)
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if img.RGBAAt(x, y) != ref {
				return true
			}
		}
	}
	return false
}
