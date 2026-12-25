package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// accessGraph builds a graph under a real parent container, laid out.
func accessGraph(t *testing.T, fixed bool) (*core.BaseWidget, *Graph) {
	t.Helper()
	root := core.NewBaseWidget("root")
	g := NewGraph("g")
	root.AddChild(g)
	g.SetBounds(render.Rect{W: 400, H: 400})
	n := graphMakeNode("a", 100, 100, 60, 30)
	if fixed {
		n.FixedChrome = true
	}
	_ = g.AddNode(n)
	_ = g.AddNode(graphMakeNode("b", 250, 100, 60, 30))
	g.Layout(g.Bounds())
	return root, g
}

func dragNode(t *testing.T, g *Graph, from, to render.Point) {
	t.Helper()
	nodeFrameForTest(g, "a").OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: from})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: to})
}

func TestAccess_DragAtReadMovesNothing(t *testing.T) {
	root, g := accessGraph(t, false)
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	moves, changes := 0, 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })
	g.SubscribeSelectionChanged(func([]string) { changes++ })
	dragNode(t, g, render.Point{X: 130, Y: 115}, render.Point{X: 160, Y: 145})
	if n := g.Node("a"); n.X != 100 || n.Y != 100 {
		t.Errorf("at read node moved to (%d,%d)", n.X, n.Y)
	}
	if moves != 0 || changes != 0 {
		t.Errorf("at read events fired: moves=%d changes=%d", moves, changes)
	}
	root.SetAccess(core.AccessWrite)
	g.Layout(g.Bounds())
	dragNode(t, g, render.Point{X: 130, Y: 115}, render.Point{X: 160, Y: 145})
	if n := g.Node("a"); n.X != 130 || n.Y != 130 {
		t.Errorf("at write node at (%d,%d), want (130,130)", n.X, n.Y)
	}
	if moves != 1 {
		t.Errorf("at write moves=%d, want 1", moves)
	}
}

func TestAccess_DragCancelledMidGesture(t *testing.T) {
	root, g := accessGraph(t, false)
	moves := 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })
	nodeFrameForTest(g, "a").OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 130, Y: 115}})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 160, Y: 145}})
	if n := g.Node("a"); n.X != 130 || n.Y != 130 {
		t.Fatalf("drag did not move node first: (%d,%d)", n.X, n.Y)
	}
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	g.Draw(canvas.NewCPUSurface(400, 400))
	if n := g.Node("a"); n.X != 100 || n.Y != 100 {
		t.Errorf("cancelled drag left node at (%d,%d), want start (100,100)", n.X, n.Y)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 200}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 200, Y: 200}})
	if moves != 0 {
		t.Errorf("cancelled drag fired %d move events", moves)
	}
	if g.interaction != isIdle {
		t.Errorf("interaction=%d after cancel, want idle", g.interaction)
	}
}

func TestAccess_ResizeCancelledMidGesture(t *testing.T) {
	root, g := accessGraph(t, true)
	resizes := 0
	g.SubscribeNodeResized(func(NodeResizeEvent) { resizes++ })
	f := nodeFrameForTest(g, "a")
	corner := render.Point{X: f.Bounds().Right() - 2, Y: f.Bounds().Bottom() - 2}
	f.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: corner})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: corner.X + 40, Y: corner.Y + 40}})
	if n := g.Node("a"); n.W == 60 && n.H == 30 {
		t.Fatalf("resize did not change size first")
	}
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	g.Draw(canvas.NewCPUSurface(400, 400))
	if n := g.Node("a"); n.W != 60 || n.H != 30 {
		t.Errorf("cancelled resize left size %dx%d, want 60x30", n.W, n.H)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: corner.X + 80, Y: corner.Y + 80}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: corner.X + 80, Y: corner.Y + 80}})
	if resizes != 0 {
		t.Errorf("cancelled resize fired %d events", resizes)
	}
	if g.interaction != isIdle {
		t.Errorf("interaction=%d after cancel, want idle", g.interaction)
	}
}

func TestAccess_SelectionAndFocus(t *testing.T) {
	root, g := accessGraph(t, false)
	g.SetSelected("a", true)
	if len(g.SelectedIDs()) != 1 {
		t.Fatal("setup: selection did not stick at write")
	}
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	if ids := g.SelectedIDs(); len(ids) != 0 {
		t.Errorf("at read selection=%v, want cleared", ids)
	}
	if g.Focusable {
		t.Error("at read Focusable=true, want false")
	}
	root.SetAccess(core.AccessWrite)
	g.Layout(g.Bounds())
	if !g.Focusable {
		t.Error("back at write Focusable=false, want true")
	}
}

func TestAccess_PinchWheelPanStillWorkAtRead(t *testing.T) {
	root, g := accessGraph(t, false)
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: 1}
	g.OnWheel(ev)
	if !ev.Handled || g.Zoom <= 1 {
		t.Errorf("wheel at read: handled=%v zoom=%v", ev.Handled, g.Zoom)
	}
	z := g.Zoom
	pinch := &core.PinchEvent{Center: render.Point{X: 200, Y: 200}, Scale: 1.5, Pan: render.Point{X: 10, Y: 0}, Pointer: core.PointerTouch}
	g.OnPinch(pinch)
	if !pinch.Handled || g.Zoom <= z {
		t.Errorf("pinch at read: handled=%v zoom %v -> %v", pinch.Handled, z, g.Zoom)
	}
	panX := g.PanX
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonMiddle, Pos: render.Point{X: 50, Y: 50}})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 80, Y: 50}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonMiddle, Pos: render.Point{X: 80, Y: 50}})
	if g.PanX == panX {
		t.Error("middle-drag pan did not change PanX at read")
	}
}

func TestAccess_NoContextMenuAtRead(t *testing.T) {
	root, g := accessGraph(t, false)
	menus := 0
	g.SubscribeNodeContextMenu(func(NodeContextMenuEvent) { menus++ })
	nodeFrameForTest(g, "a").OnContextMenu(&core.MouseEvent{Button: core.MouseButtonRight, Pos: render.Point{X: 130, Y: 115}})
	if menus != 1 {
		t.Fatalf("at write menus=%d, want 1", menus)
	}
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	nodeFrameForTest(g, "a").OnContextMenu(&core.MouseEvent{Button: core.MouseButtonRight, Pos: render.Point{X: 130, Y: 115}})
	if menus != 1 {
		t.Errorf("at read menus=%d, want still 1", menus)
	}
}

func paintAccess(t *testing.T, g *Graph, hover bool) *canvas.CPUSurface {
	t.Helper()
	f := nodeFrameForTest(g, "a")
	f.OnHover(&core.HoverEvent{Entered: hover})
	surf := canvas.NewCPUSurface(400, 400)
	g.Draw(surf)
	return surf
}

func probeRegionsDiffer(a, b *canvas.CPUSurface, rects []render.Rect) bool {
	for _, r := range rects {
		for y := r.Y; y < r.Bottom(); y++ {
			for x := r.X; x < r.Right(); x++ {
				if a.Image().RGBAAt(x, y) != b.Image().RGBAAt(x, y) {
					return true
				}
			}
		}
	}
	return false
}

func TestAccess_HandlesDifferential(t *testing.T) {
	inkTheme(t, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	// Port handles fall back to OutlineVariant, then the resize handle to
	// PortHandle; make both visible against the light canvas.
	prev := theme.Active()
	tk := prev.Tokens
	tk.Primary = color.RGBA{R: 200, G: 30, B: 30, A: 255}
	tk.OutlineVariant = color.RGBA{R: 30, G: 30, B: 200, A: 255}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	t.Cleanup(func() { theme.SetTheme(prev) })
	root, g := accessGraph(t, true)
	f := nodeFrameForTest(g, "a")
	rects := []render.Rect{}
	for _, h := range g.handleRectsFor(f.Bounds()) {
		rects = append(rects, h)
	}
	c := resizeCorner()
	rects = append(rects, render.Rect{X: f.Bounds().Right() - c, Y: f.Bounds().Bottom() - c, W: c, H: c})

	plain := paintAccess(t, g, false)
	hovered := paintAccess(t, g, true)
	if !probeRegionsDiffer(hovered, plain, rects) {
		t.Fatal("at write hovered paint equals no-hover paint in handle/corner regions")
	}
	root.SetAccess(core.AccessRead)
	g.Layout(g.Bounds())
	plainRead := paintAccess(t, g, false)
	hoverRead := paintAccess(t, g, true)
	if probeRegionsDiffer(hoverRead, plainRead, rects) {
		t.Error("at read hovered paint differs from no-hover paint in handle/corner regions")
	}
	// The FixedChrome resize handle is static (not hover-dependent), so
	// compare the corner between the write and read paints of the same
	// graph: the dots are present at write and absent at read.
	corner := rects[len(rects)-1]
	if !probeRegionsDiffer(plainRead, plain, []render.Rect{corner}) {
		t.Error("FixedChrome corner paint is identical at read and write: resize handle not gated at read")
	}
	_ = color.RGBA{}
}
