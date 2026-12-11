package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// NoticeAnchor selects the Toasts layout's screen position. Mirrors
// Snackbar's SnackbarAnchor (the six MUI anchorOrigin positions), redefined
// here rather than reused so NotificationList carries no dependency on the
// widget it is superseding.
type NoticeAnchor int

const (
	NoticeAnchorBottomCenter NoticeAnchor = iota // default
	NoticeAnchorBottomLeft
	NoticeAnchorBottomRight
	NoticeAnchorTopCenter
	NoticeAnchorTopLeft
	NoticeAnchorTopRight
)

// toastSlot is one currently-shown toast: the row it was built from, the
// Notice widget presenting it, how many frames it has been shown
// (paused while hovered), and the hover state itself.
type toastSlot struct {
	row     Row
	widget  *Notice
	ticks   int
	hovered bool
}

// toastState is NotificationList's Toasts bookkeeping: whether the list
// has completed its first (non-toast-worthy) load, every key ever seen
// (so a key is only ever queued once), the arrival-ordered queue waiting
// for a free slot, and the active slots currently shown, plus whether the
// list has pushed itself onto the overlay layer.
type toastState struct {
	mounted bool
	seen    map[RowKey]bool
	queue   []Row
	active  []*toastSlot
	pushed  bool
}

// toastMaxVisible resolves the concurrent-toast cap: the shared MaxVisible
// field when positive, else 3 — Stack's "0 = all" has no sane reading for
// concurrent toasts, so Toasts falls back to a sensible default instead of
// showing everything at once.
func (n *NotificationList) toastMaxVisible() int {
	if n.MaxVisible > 0 {
		return n.MaxVisible
	}
	return 3
}

// rebuildToasts reconciles the Toasts presentation against the current
// three-part source: on first call it marks every present key "seen"
// without showing anything (the initial load never toasts); afterward,
// every key not yet seen is a genuine arrival and joins the queue. Active
// slots and queued rows for keys no longer present (closed elsewhere) are
// dropped.
func (n *NotificationList) rebuildToasts() {
	data.FetchAll[Row](n.concat, "", func(rows []Row, err error) {
		if err != nil {
			return
		}
		if n.toasts.seen == nil {
			n.toasts.seen = map[RowKey]bool{}
		}
		if !n.toasts.mounted {
			for _, row := range rows {
				n.toasts.seen[row.Key] = true
			}
			n.toasts.mounted = true
			n.syncToastPresentation()
			return
		}
		present := make(map[RowKey]bool, len(rows))
		for _, row := range rows {
			present[row.Key] = true
		}
		var active []*toastSlot
		for _, slot := range n.toasts.active {
			if present[slot.row.Key] {
				active = append(active, slot)
			}
		}
		n.toasts.active = active
		var queue []Row
		for _, row := range n.toasts.queue {
			if present[row.Key] {
				queue = append(queue, row)
			}
		}
		n.toasts.queue = queue
		for _, row := range rows {
			if n.toasts.seen[row.Key] {
				continue
			}
			n.toasts.seen[row.Key] = true
			n.toasts.queue = append(n.toasts.queue, row)
		}
		n.promoteToastQueue()
	})
}

// promoteToastQueue fills free slots from the front of the queue and
// re-syncs the presentation (stackHost children + overlay push/pop).
func (n *NotificationList) promoteToastQueue() {
	max := n.toastMaxVisible()
	for len(n.toasts.active) < max && len(n.toasts.queue) > 0 {
		row := n.toasts.queue[0]
		n.toasts.queue = n.toasts.queue[1:]
		w, ok := n.noticeWidgetForRow(row).(*Notice)
		if !ok {
			continue
		}
		slot := &toastSlot{row: row, widget: w}
		w.OnHover = func(ev *core.HoverEvent) { slot.hovered = ev.Entered }
		n.toasts.active = append(n.toasts.active, slot)
	}
	n.syncToastPresentation()
}

// syncToastPresentation rebuilds stackHost's children from the active
// slots and pushes/pops the overlay registration to match whether there
// is anything to show — Toasts take zero inline layout space, so this is
// the only path that makes them visible.
func (n *NotificationList) syncToastPresentation() {
	n.clearStackHost()
	for _, slot := range n.toasts.active {
		n.stackHost.AddChild(slot.widget)
	}
	n.applyGap()
	hasContent := len(n.toasts.active) > 0
	if hasContent && !n.toasts.pushed {
		overlay.PushOverlay(n)
		n.toasts.pushed = true
	} else if !hasContent && n.toasts.pushed {
		overlay.PopOverlay(n)
		n.toasts.pushed = false
	}
	n.Repaint()
}

// updateToasts advances each active slot's auto-hide countdown (paused
// while hovered) and expires any that reach AutoHideDuration. Expiry is
// local only: it never writes to the source, exactly like a Snackbar
// timing out — only the close button dismisses for real.
func (n *NotificationList) updateToasts() {
	if n.AutoHideDuration <= 0 || len(n.toasts.active) == 0 {
		return
	}
	expired := false
	kept := make([]*toastSlot, 0, len(n.toasts.active))
	for _, slot := range n.toasts.active {
		if slot.hovered {
			kept = append(kept, slot)
			continue
		}
		slot.ticks++
		if slot.ticks >= n.AutoHideDuration {
			expired = true
			continue
		}
		kept = append(kept, slot)
	}
	n.toasts.active = kept
	if expired {
		n.promoteToastQueue()
	}
}

// DrawOverlay paints the active toasts at Anchor, in the overlay layer
// above the main widget tree — implements overlay.Overlay. Toasts never
// implement DismissibleOverlay: like a Dialog, they are persistent and
// coexist with other overlays rather than auto-closing when one opens.
func (n *NotificationList) DrawOverlay(s canvas.Surface) {
	if len(n.toasts.active) == 0 {
		return
	}
	b := s.Bounds()
	screen := render.Rect{X: b.Min.X, Y: b.Min.Y, W: b.Dx(), H: b.Dy()}
	pad := theme.Active().Tokens.Space(theme.ScreenMarginUnits)
	// Measure unconstrained first: a Notice's StretchH=1 makes it claim the
	// WHOLE of any MaxW it is given (the banner-spans-its-parent behaviour
	// Stack wants), so measuring against the full screen width would stretch
	// every toast edge-to-edge instead of sizing it to its content. A
	// floating toast reads like Snackbar, not like a full-width banner.
	sz := n.stackHost.Measure(render.Constraints{})
	if maxW := screen.W - 2*pad; sz.W > maxW {
		sz = n.stackHost.Measure(render.Constraints{MaxW: maxW})
	}
	x, y := screen.X+(screen.W-sz.W)/2, screen.Y+screen.H-sz.H-pad // NoticeAnchorBottomCenter
	switch n.Anchor {
	case NoticeAnchorBottomLeft:
		x, y = screen.X+pad, screen.Y+screen.H-sz.H-pad
	case NoticeAnchorBottomRight:
		x, y = screen.X+screen.W-sz.W-pad, screen.Y+screen.H-sz.H-pad
	case NoticeAnchorTopCenter:
		x, y = screen.X+(screen.W-sz.W)/2, screen.Y+pad
	case NoticeAnchorTopLeft:
		x, y = screen.X+pad, screen.Y+pad
	case NoticeAnchorTopRight:
		x, y = screen.X+screen.W-sz.W-pad, screen.Y+pad
	}
	r := render.Rect{X: x, Y: y, W: sz.W, H: sz.H}
	n.stackHost.Layout(r)
	// The toasts are drawn straight onto the overlay surface rather than
	// through stackHost.Draw: the host is a plain, paint-free column, and
	// its Draw clips children to its own bounds, which would cut off the
	// level-3 shadow an Inverse (snackbar) toast casts below and beside
	// itself. The ScreenMarginUnits pad is wider than that shadow's reach.
	for _, ch := range n.stackHost.Children() {
		if ch != nil && ch.Base().IsVisible() {
			ch.Draw(s)
		}
	}
}
