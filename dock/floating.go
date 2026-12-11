package dock

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// floatTitleHeight is the title-bar strip height in px for a
// FloatingFrame.
const floatTitleHeight = 24

// FloatingFrame is a draggable, overlay-rendered window holding a
// single DockGroup. Created by DockArea.Float to host a panel that
// the user dragged outside any existing group. Drawn via the Overlay
// protocol so it always paints above the main dock tree.
//
// The frame doesn't implement DropTarget itself — its inner DockGroup
// does, so users can drop tabs into a floating frame to merge with
// its existing panels.
//
// **invariant:** group is non-nil for the lifetime of a FloatingFrame
// and has its parent set to this frame; area is the owning DockArea
// and is set at construction.
type FloatingFrame struct {
	*core.BaseWidget
	group *DockGroup
	area  *DockArea

	dragging   bool
	dragOffset render.Point
}

// NewFloatingFrame builds a frame around g. The frame paints itself
// at frame.bounds; callers (typically DockArea.Float) set the initial
// bounds before pushing as an overlay.
func NewFloatingFrame(id string, g *DockGroup) *FloatingFrame {
	bw := core.NewBaseWidget(id)
	f := &FloatingFrame{
		BaseWidget: bw,
		group:      g,
	}
	if g != nil {
		g.SetParent(f)
	}
	return f
}

// Group returns the group hosted by this frame.
func (f *FloatingFrame) Group() *DockGroup { return f.group }

// titleBarRect returns the rect spanning the frame's draggable strip.
func (f *FloatingFrame) titleBarRect() render.Rect {
	return render.Rect{X: f.Bounds().X, Y: f.Bounds().Y, W: f.Bounds().W, H: floatTitleHeight}
}

// contentRect returns the area below the title bar where the group
// renders its tabs + content.
func (f *FloatingFrame) contentRect() render.Rect {
	return render.Rect{
		X: f.Bounds().X,
		Y: f.Bounds().Y + floatTitleHeight,
		W: f.Bounds().W,
		H: max(0, f.Bounds().H-floatTitleHeight),
	}
}

// StartDragFromTitle begins a window-drag if pos is inside the title
// bar. Returns true if a drag started — caller should mark the event
// handled and route subsequent moves to UpdateDrag.
func (f *FloatingFrame) StartDragFromTitle(pos render.Point) bool {
	if !f.titleBarRect().ContainsPoint(pos) {
		return false
	}
	f.dragging = true
	f.dragOffset = render.Point{X: pos.X - f.Bounds().X, Y: pos.Y - f.Bounds().Y}
	dispatch.CaptureMouse(f)
	return true
}

// UpdateDrag moves the frame so its top-left tracks the cursor offset
// recorded at drag start. Caller (typically a host integrating frames
// into its mouse-move pipeline) invokes this on every move while
// f.dragging is true.
func (f *FloatingFrame) UpdateDrag(pos render.Point) {
	if !f.dragging {
		return
	}
	b := f.Bounds()
	b.X = pos.X - f.dragOffset.X
	b.Y = pos.Y - f.dragOffset.Y
	f.SetBounds(b)
	f.relayout()
	f.Repaint()
}

// FinishDrag clears the drag state and releases mouse capture. If the
// final cursor position is over a DockGroup in the area, the panel is
// re-docked there (caller decides — keep this method side-effect-free
// so docking-on-release is opt-in).
func (f *FloatingFrame) FinishDrag() {
	if !f.dragging {
		return
	}
	f.dragging = false
	if f.area != nil {
		defer f.area.publishLayout()
	}
	if d := dispatch.ActiveDispatcher(); d != nil && d.Captured() == core.Widget(f) {
		dispatch.ReleaseMouse()
	}
}

// relayout re-runs Layout on the inner group with the current content
// rect so a title-bar drag actually moves children. We can't call
// f.Layout(f.Bounds()) directly because Layout writes to f.Bounds() — call
// the group's Layout with the freshly-computed content rect.
func (f *FloatingFrame) relayout() {
	if f.group != nil {
		f.group.Layout(f.contentRect())
	}
}

func (f *FloatingFrame) Layout(r render.Rect) {
	f.SetBounds(r)
	if f.group != nil {
		f.group.Layout(f.contentRect())
	}
}

// Children exposes the inner group so the dispatcher can hit-test it
// for drops + tab-clicks even when the frame paints as an overlay.
func (f *FloatingFrame) Children() []core.Widget {
	if f.group == nil {
		return nil
	}
	return []core.Widget{f.group}
}

func (f *FloatingFrame) Measure(c render.Constraints) render.Size {
	if f.group == nil {
		return f.ClampToHints(render.Size{W: 200, H: 150}, c)
	}
	gs := f.group.Measure(c)
	return f.ClampToHints(render.Size{W: gs.W, H: gs.H + floatTitleHeight}, c)
}

// Draw is only called when the frame is part of the main widget tree;
// for overlay rendering, see DrawOverlay below. Both paths render the
// same content.
func (f *FloatingFrame) Draw(s canvas.Surface) { f.paint(s) }

// DrawOverlay (Overlay) renders the frame above the main tree.
func (f *FloatingFrame) DrawOverlay(s canvas.Surface) { f.paint(s) }

// floatingTitleTones are the fill and text of a floating panel's title strip:
// the high surface, so the strip lifts off the panel body below it.
func floatingTitleTones(t theme.Tokens) (fill, text color.RGBA) {
	return t.SurfaceHigh, t.OnSurface
}

func (f *FloatingFrame) paint(s canvas.Surface) {
	t := theme.Active()
	tok := t.Tokens
	// Body background.
	s.FillRect(image.Rect(f.Bounds().X, f.Bounds().Y, f.Bounds().X+f.Bounds().W, f.Bounds().Y+f.Bounds().H), tok.SurfaceDim)
	// Title strip — use themed FloatingTitle style.
	tb := f.titleBarRect()
	titleBG, titleFG := floatingTitleTones(tok)
	titleText := color.Color(titleFG)
	s.FillRect(image.Rect(tb.X, tb.Y, tb.X+tb.W, tb.Y+tb.H), titleBG)
	// Title text.
	if f.group != nil && f.group.ActivePanel() != nil {
		title := render.FitUITextWithEllipsis(f.group.ActivePanel().Title, tb.W-dockTabPadding*2)
		render.DrawUIText(s, title,
			tb.X+dockTabPadding,
			tb.Y+(tb.H-render.UITextHeight)/2+render.UITextBaseline,
			titleText)
	}
	if f.group != nil {
		f.group.Draw(s)
	}
}

// _ verifies interface satisfaction at compile time.
var _ overlay.Overlay = (*FloatingFrame)(nil)
var _ core.Widget = (*FloatingFrame)(nil)
