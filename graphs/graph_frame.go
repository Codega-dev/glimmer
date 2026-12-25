package graphs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// graphNodeFrame wraps a single GraphNode's widget so the dispatcher can
// hit-test the node as a discrete rectangle. The wrapped widget is rendered
// but does NOT receive input events — the frame intercepts every click
// and routes it to the parent Graph for selection / drag / port-handle logic.
//
// When containmentExpanded is true, the frame's bounds enclose the wrapped
// widget (the "header") plus every descendant frame plus padding — that's
// the visual chrome of a UML Package / figma group. headerH records the
// height of the header band so the wrapped widget renders only at the top.
//
// Scaling rides on scaledFrame: the inner widget lays out at native size
// and composites at Zoom, with TransformCursor bridging hit-testing.
//
// **invariant:** scaled.nativeW/H is the inner widget's layout size at
// zoom=1, re-measured only after invalidateNativeSize; scaled.cache holds
// the raster at native*renderScale, composited at Zoom/renderScale.
type graphNodeFrame struct {
	*core.BaseWidget
	nodeID              string
	scaled              scaledFrame
	containmentExpanded bool
	headerH             int
	// headerInset is how far (screen pixels) the header widget sits inside
	// the chrome of an auto-expanded group: the group's padding, so the title
	// is part of the frame, clear of the border, and drawn where the node's
	// own X, Y, W, H say its header is. Zero for everything else.
	headerInset int
	// headerX is how much further in it sits from the left (GraphNode.HeaderX).
	headerX int
}

// contentRect is where the hosted widget composites: the frame's bounds, less
// the header inset on the top and left.
func (f *graphNodeFrame) contentRect() render.Rect {
	b := f.Bounds()
	b.X += f.headerInset + f.headerX
	b.Y += f.headerInset
	b.W -= f.headerInset + f.headerX
	b.H -= f.headerInset
	return b
}

func newGraphNodeFrame(g *Graph, n *GraphNode) *graphNodeFrame {
	f := &graphNodeFrame{
		BaseWidget: core.NewBaseWidget("__graph_node_" + n.NodeID),
		nodeID:     n.NodeID,
	}
	f.scaled.parent = g
	f.scaled.inner = n.Widget
	// SetSelf so the inner widget's Parent() chain reaches *graphNodeFrame
	// rather than the embedded *BaseWidget. The dispatcher's per-widget
	// cursor transform looks up the chain for a CursorTransformer; without
	// SetSelf it would only see *BaseWidget pointers and miss the frame.
	f.SetSelf(f)
	if n.Widget != nil {
		// AddChild puts the inner widget in the dispatcher's hit-test path
		// so clicks on rich nodes (editable cards, etc.) reach the wrapped
		// widget. The frame itself implements CursorTransformer to bridge
		// the screen-space cursor into the node's native-coordinate
		// subtree (inner is laid out at (0,0,nw,nh); see Graph.layoutNode
		// and the matching Draw-time scale composite).
		f.AddChild(n.Widget)
	}
	f.OnHover = func(ev *core.HoverEvent) {
		if ev.Entered {
			f.scaled.parent.hoverNodeID = f.nodeID
		} else if f.scaled.parent.hoverNodeID == f.nodeID {
			f.scaled.parent.hoverNodeID = ""
		}
		f.scaled.parent.repaintTransient()
	}
	f.OnMouseDown = func(ev *core.MouseEvent) {
		f.scaled.parent.handleNodeMouseDown(f.nodeID, ev)
	}
	f.OnContextMenu = func(ev *core.MouseEvent) {
		f.scaled.parent.syncAccess()
		// A figure has no node actions to offer, and a host's menu would be
		// an edit affordance on it.
		if f.scaled.parent.readOnlyNow() {
			return
		}
		f.scaled.parent.nodeContextMenu.Publish(NodeContextMenuEvent{NodeID: f.nodeID, Event: ev})
	}
	f.OnDoubleClick = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		f.scaled.parent.nodeActivated.Publish(f.nodeID)
		ev.Handled = true
	}
	return f
}

func (f *graphNodeFrame) Measure(c render.Constraints) render.Size {
	if f.scaled.inner != nil {
		return f.scaled.inner.Measure(c)
	}
	return f.ClampToHints(render.Size{W: 80, H: 40}, c)
}

// TransformCursor maps a screen-space cursor point into the node-local
// coordinate space the inner widget tree was laid out in. Used by
// dispatch.HitTest so clicks on a card row (whose Bounds are at, say,
// (0, 24, 200, 40) in node-local coords) match the on-screen position
// of that row inside the frame's scaled rect.
//
// At zoom=1 with frame at screen (250, 200), a screen click at (300, 240)
// maps to node-local (50, 40) — which is what inner.Bounds and its
// descendants' Bounds use. When RenderScale > 1 the inner subtree was
// laid out at supersampled coordinates, so the divisor is Zoom/RenderScale
// (the same factor the Draw composite uses).
func (f *graphNodeFrame) TransformCursor(p render.ScreenPoint) render.Point {
	return f.scaled.transformCursor(f.contentRect(), p)
}

// LocalToScreen is the inverse of TransformCursor — it maps a point in
// the inner subtree's node-local space back to screen coordinates. The
// dispatcher uses TransformCursor to deliver clicks; overlay widgets
// nested in the node (a ComboBox dropdown, a Tooltip) walk this in
// reverse so their popup paints at the on-screen position the user
// expects, instead of at the raw node-local rect on the screen image.
func (f *graphNodeFrame) LocalToScreen(p render.Point) render.ScreenPoint {
	return f.scaled.localToScreen(f.contentRect(), p)
}

// Layout is intentionally minimal — the parent Graph drives positioning of
// the frame and of f.inner during its post-order Layout. We just store the
// rect so Bounds() and the dispatcher's hit-test still work.
func (f *graphNodeFrame) Layout(r render.Rect) {
	f.SetBounds(r)
}

func (f *graphNodeFrame) Draw(s canvas.Surface) {
	// When expanded for containment, paint the chrome rect first so it sits
	// behind both the header widget and any descendant frames (which the
	// Graph draws after this in z-order).
	if node := f.scaled.parent.nodeIdx[f.nodeID]; node != nil && node.Frameless {
		f.scaled.parent.drawDivider(s, f.nodeID)
	} else if f.containmentExpanded {
		tk := theme.Active().Tokens
		chrome := groupChromeStyle(tk, node)
		if node != nil && node.ChromeDash && chrome.BorderColor != nil {
			col := *chrome.BorderColor
			chrome.BorderWidth = 0
			render.DrawBackgroundBorder(s, chrome, f.Bounds())
			z := f.scaled.parent.Zoom
			render.DrawDashedRoundedOutline(s, f.Bounds(), uiInt(theme.RadiusMd), uiPx(1),
				float64(tk.Space(2))*z, float64(tk.Space(1))*z, col)
		} else {
			render.DrawBackgroundBorder(s, chrome, f.Bounds())
		}
	}
	// Composite the native-size subtree scaled by Zoom/RenderScale; see
	// scaledFrame.composite for the caching contract.
	f.scaled.composite(s, f.contentRect())
	n := f.scaled.parent.nodeIdx[f.nodeID]
	if n != nil && n.Selected {
		f.scaled.parent.drawSelectionChrome(s, f.Bounds(), n.Widget)
	}
	if n != nil && n.Active {
		f.scaled.parent.drawActiveChrome(s, f.Bounds(), n.Widget)
	}
	if f.scaled.parent.hoverNodeID == f.nodeID && !f.scaled.parent.readOnlyNow() {
		f.scaled.parent.drawPortHandles(s, f.Bounds())
	}
	if n != nil && n.FixedChrome && !f.scaled.parent.readOnlyNow() {
		col := graphPaletteFor(theme.Active().Tokens).PortHandle
		if col.A == 0 {
			col = theme.Active().Tokens.OutlineVariant
		}
		render.DrawRuntimeResizeHandle(s, f.Bounds(), col)
	}
}

// SetGraphContainerPadding sets the GraphContainerPadding — the world-space
// padding around descendants when auto-sizing a parent node's chrome — as a
// multiple of the spacing base.
func (g *Graph) SetGraphContainerPadding(mult float64) {
	g.containerPaddingMult = mult
	g.relayout()
}

// ScrollsX and ScrollsY report that the frame's inner widget is laid out in
// its own node-local space (rooted at 0,0, at native size) and composited
// scaled into the frame, so its Bounds are not in the frame's coordinates and
// cannot be compared with them. testutil.ClippedContent reads these.
func (f *graphNodeFrame) ScrollsX() bool { return true }

// ScrollsY is the vertical counterpart of ScrollsX.
func (f *graphNodeFrame) ScrollsY() bool { return true }
