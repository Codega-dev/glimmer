package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DragHandle is the row-reorder affordance from Material 3 reorderable lists.
// Press-and-drag publishes a ReorderEvent with the source and target indices,
// derived from the cursor's vertical delta divided by RowHeight.
//
// Replaces the per-consumer "BaseWidget + mouse capture + drag_indicator
// icon" pattern that downstream code was assembling by hand. Callers
// supply their own row index + reorder callback; the widget owns the
// hover/press visuals and capture lifecycle.
//
// **invariant:** while dragging, dispatch.CaptureMouse is held; OnMouseUp
// releases it before publishing the reorder. RowHeight must be > 0 — an
// invalid value yields no-op drags.
type DragHandle struct {
	*core.BaseWidget
	Index     int
	RowHeight int
	IconName  string
	IconSize  int

	// reorderPub broadcasts a ReorderEvent on drag-release. Subscribe via
	// SubscribeReorder.
	reorderPub core.Publisher[ReorderEvent]

	startY   int
	dragging bool
	hovered  bool
}

// ReorderEvent is what a DragHandle publishes on drag-release: the source
// row index and the target index derived from the drag delta.
type ReorderEvent struct {
	From int
	To   int
}

// NewDragHandle builds a 40dp-tall handle bound to row index. The default
// icon is the Material 3 drag_indicator. Subscribe with SubscribeReorder to receive
// drag-release events.
func NewDragHandle(id string, index, rowHeight int) *DragHandle {
	tk := theme.Active().Tokens
	iconSize := tk.Space(theme.IconUnitSm)
	if rowHeight <= 0 {
		rowHeight = tk.Space(theme.RowUnitDefault)
	}
	h := &DragHandle{
		BaseWidget: core.NewBaseWidget(id),
		Index:      index,
		RowHeight:  rowHeight,
		IconName:   theme.IconDragIndicator,
		IconSize:   iconSize,
	}
	// Hit target spans the full row height for forgiving grab.
	h.SetMinSize(iconSize+4, rowHeight)

	h.OnHover = func(ev *core.HoverEvent) {
		h.hovered = ev.Entered
		h.RepaintSelf()
	}
	h.OnMouseDown = func(ev *core.MouseEvent) {
		if !h.reorderPub.HasSubscribers() || ev.Button != core.MouseButtonLeft {
			return
		}
		h.dragging = true
		h.startY = ev.Pos.Y
		dispatch.CaptureMouse(h)
		ev.Handled = true
	}
	h.OnMouseUp = func(ev *core.MouseEvent) {
		if !h.dragging || ev.Button != core.MouseButtonLeft {
			return
		}
		h.dragging = false
		dy := ev.Pos.Y - h.startY
		// Snap to nearest row offset, matching the user's release point.
		var offset int
		if dy < 0 && dy%h.RowHeight != 0 {
			offset = -((-dy + h.RowHeight/2) / h.RowHeight)
		} else {
			offset = (dy + h.RowHeight/2) / h.RowHeight
		}
		if d := dispatch.ActiveDispatcher(); d != nil && d.Captured() == core.Widget(h) {
			dispatch.ReleaseMouse()
		}
		if offset != 0 {
			h.reorderPub.Publish(ReorderEvent{From: h.Index, To: h.Index + offset})
		}
		ev.Handled = true
	}
	return h
}

// SubscribeReorder registers fn to fire on drag-release with the source and
// target indices. Returns a handle that unsubscribes fn when called.
func (h *DragHandle) SubscribeReorder(fn func(ReorderEvent)) func() {
	return h.reorderPub.Subscribe(fn)
}

func (h *DragHandle) Measure(c render.Constraints) render.Size {
	return h.ClampToHints(render.Size{W: h.IconSize + 4, H: h.RowHeight}, c)
}

func (h *DragHandle) Layout(r render.Rect) { h.SetBounds(r) }

func (h *DragHandle) Draw(s canvas.Surface) {
	img := theme.Active().ResolveIcon(h.IconName, h.IconSize)
	if img == nil {
		return
	}
	tk := theme.Active().Tokens
	col := tk.OnSurfaceVariant
	if h.hovered || h.dragging {
		col = tk.OnSurface
	}
	b := h.Bounds()
	x := b.X + (b.W-h.IconSize)/2
	y := b.Y + (b.H-h.IconSize)/2
	s.DrawImageRectTinted(img, image.Rect(x, y, x+img.Bounds().Dx(), y+img.Bounds().Dy()), col)
}
