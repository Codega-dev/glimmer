package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// BadgeAnchor names the host corner the badge attaches to. Mirrors
// MUI's `anchorOrigin` prop — every corner combination is reachable.
type BadgeAnchor int

const (
	BadgeTopRight    BadgeAnchor = iota // host's top-right corner
	BadgeTopLeft                        // host's top-left corner
	BadgeBottomRight                    // host's bottom-right corner
	BadgeBottomLeft                     // host's bottom-left corner
)

// BadgeOverlay composes a host widget with a Badge floated along the
// 45° diagonal of one of its four corners. Use it when the badge needs
// to ride a host element — an icon (mail/notifications), an avatar, a
// text label — as opposed to being positioned by the host directly
// (TabView paints its own badges via tv.SetTabBadge for fine control
// over per-tab gutters).
//
// Geometry: the badge's CENTRE sits at the host's anchor corner shifted
// by the overlap along the diagonal pointing outward from that corner.
// Outward = away from the host's centroid (up-right for TopRight,
// down-left for BottomLeft, etc.). The X and Y shifts have equal
// magnitude — that's what produces the natural diagonal float you see
// on MUI icon badges. A positive overlap pushes the badge OUTSIDE the
// host; a negative one pulls it INSIDE; zero (the MUI rectangular
// default) sits the badge centre exactly on the corner so it half-
// overlaps the host on both axes.
//
// **invariant:** the composite's bounds match the host's bounds. When
// the badge extends past the host edges (the typical overlap >= 0
// case), it paints outside the bounds — the parent must allocate
// enough surrounding space. Hit-testing routes through the host; the
// badge is a passive indicator with no interaction.
// **invariant:** the overlay shows at most one host: the last one added.
// AddChild / InsertChild push the new host on top of the ones it covers
// (they stay parented and reachable from AllChildren, like a stack's
// inactive pages); RemoveChild takes a host out and the one below shows
// again, so AddChild followed by RemoveChild leaves the overlay exactly
// as it was. The badge is never a declared child — it is configured
// through the forwarded Count / BadgeVariant / Max / Fill / TextColor
// fields — so Children stays [host, badge] and a designer sees the host.
type BadgeOverlay struct {
	*core.BaseWidget

	// hosts holds every added host, oldest first; the last one is shown.
	hosts   []core.Widget
	badge   *Badge
	Anchor  BadgeAnchor
	Overlap int

	// OverlapUnits is the diagonal badge offset as a Space multiple,
	// used when Overlap is 0 (the default, which keeps the MUI
	// corner-centred placement). Code callers that want pixel control
	// keep writing Overlap; the catalog Style field writes this.
	OverlapUnits float64
}

// var _ core.ChildHost = (*BadgeOverlay)(nil) declares the host-stack
// child contract: AddChild / InsertChild push a host that covers the
// ones before it, RemoveChild uncovers the one below.
var _ core.ChildHost = (*BadgeOverlay)(nil)

// var _ core.AllChildrenOwner = (*BadgeOverlay)(nil) exposes the covered
// hosts to FindByID and the unmount walk.
var _ core.AllChildrenOwner = (*BadgeOverlay)(nil)

// NewBadgeOverlay builds an overlay composite. The host is laid out at
// the overlay's full rect; the badge floats on top at the anchor. A nil
// host leaves the overlay empty (it measures zero and draws nothing —
// the badge is not drawn without a host), so a designed file can
// declare the overlay first and AddChild its host later. A nil badge
// becomes a fresh Count badge (hidden at zero until SetCount runs), so
// the constructor never dereferences a nil pointer.
func NewBadgeOverlay(id string, host core.Widget, badge *Badge) *BadgeOverlay {
	bo := &BadgeOverlay{
		BaseWidget: core.NewBaseWidget(id),
	}
	if badge == nil {
		badge = NewBadge(id + "-badge")
		badge.SetCount(0)
	}
	bo.badge = badge
	badge.SetParent(bo)
	if host != nil {
		bo.hosts = []core.Widget{host}
		host.SetParent(bo)
	}
	return bo
}

// Host returns the shown host (the last one added) for tests /
// introspection. Nil when the overlay is empty.
func (bo *BadgeOverlay) Host() core.Widget {
	if len(bo.hosts) == 0 {
		return nil
	}
	return bo.hosts[len(bo.hosts)-1]
}

// Badge returns the indicator widget — callers update Count, Color,
// etc. through this handle. Never nil.
func (bo *BadgeOverlay) Badge() *Badge { return bo.badge }

// SetCount switches the badge to BadgeCount with the given value and
// repaints. Pass 0 to hide via the BadgeCount-zero invariant. This is
// the setter the catalog's "count" binding drives.
func (bo *BadgeOverlay) SetCount(n int) {
	bo.badge.SetCount(n)
	bo.Repaint()
}

// Count reports the badge's count (the value SetCount last wrote).
func (bo *BadgeOverlay) Count() int { return bo.badge.Count }

// BadgeVariant reports the badge's form: Dot or Count.
func (bo *BadgeOverlay) BadgeVariant() BadgeVariant { return bo.badge.Variant }

// SetBadgeVariant switches the badge between its Dot and Count forms and
// repaints.
func (bo *BadgeOverlay) SetBadgeVariant(v BadgeVariant) {
	bo.badge.Variant = v
	bo.Repaint()
}

// Max reports the badge's count cap (0 = no cap).
func (bo *BadgeOverlay) Max() int { return bo.badge.Max }

// SetMax caps the badge's count ("Max+" past it; 0 = no cap) and repaints.
func (bo *BadgeOverlay) SetMax(n int) {
	bo.badge.Max = n
	bo.Repaint()
}

// Fill reports the badge's fill override; zero follows the variant
// (Primary for a dot, Error for a count).
func (bo *BadgeOverlay) Fill() theme.ColorValue { return bo.badge.Fill }

// SetFill overrides the badge's fill (zero follows the variant) and
// repaints.
func (bo *BadgeOverlay) SetFill(c theme.ColorValue) {
	bo.badge.Fill = c
	bo.Repaint()
}

// TextColor reports the count digits' colour override; zero follows
// OnError.
func (bo *BadgeOverlay) TextColor() theme.ColorValue { return bo.badge.TextColor }

// SetTextColor overrides the count digits' colour (zero follows OnError)
// and repaints.
func (bo *BadgeOverlay) SetTextColor(c theme.ColorValue) {
	bo.badge.TextColor = c
	bo.Repaint()
}

// AddChild shows w as the host, covering the current one (which stays
// parented, reachable from AllChildren). Adding a host that is already
// in the stack moves it to the top. Satisfies [core.ChildHost].
func (bo *BadgeOverlay) AddChild(w core.Widget) {
	if w == nil {
		return
	}
	bo.dropHost(w)
	bo.hosts = append(bo.hosts, w)
	w.SetParent(bo)
	bo.Repaint()
}

// InsertChild shows w as the host exactly like AddChild: only the top
// host is drawn, so a host lands on top whatever the index (the
// caller mirrors it with an append — HonorsChildIndex is false).
// Satisfies [core.ChildHost].
func (bo *BadgeOverlay) InsertChild(w core.Widget, _ int) { bo.AddChild(w) }

// RemoveChild takes w out of the host stack and unparents it; when w was
// shown, the host it covered shows again (or the overlay empties).
// Anything else is a no-op. Satisfies [core.ChildHost].
func (bo *BadgeOverlay) RemoveChild(w core.Widget) {
	if w == nil || !bo.dropHost(w) {
		return
	}
	w.SetParent(nil)
	bo.Repaint()
}

// dropHost removes w from the host stack, reporting whether it was there.
func (bo *BadgeOverlay) dropHost(w core.Widget) bool {
	for i, h := range bo.hosts {
		if h == w {
			bo.hosts = append(bo.hosts[:i], bo.hosts[i+1:]...)
			return true
		}
	}
	return false
}

// HonorsChildIndex reports false: every added host lands on top of the
// stack whatever the index, so a caller mirroring the tree appends.
// Satisfies [core.ChildHost].
func (bo *BadgeOverlay) HonorsChildIndex() bool { return false }

// AllChildren returns every host, covered ones included, then the badge.
// Satisfies [core.AllChildrenOwner].
func (bo *BadgeOverlay) AllChildren() []core.Widget {
	out := make([]core.Widget, 0, len(bo.hosts)+1)
	out = append(out, bo.hosts...)
	if bo.badge != nil {
		out = append(out, bo.badge)
	}
	return out
}

// Children returns the shown host and the badge: covered hosts are
// invisible to hit-testing and drawing.
func (bo *BadgeOverlay) Children() []core.Widget {
	out := make([]core.Widget, 0, 2)
	if h := bo.Host(); h != nil {
		out = append(out, h)
	}
	if bo.badge != nil {
		out = append(out, bo.badge)
	}
	return out
}

// Measure forwards to the host. The composite reports the host's natural
// size, not a grown size accounting for badge extension — callers that
// want margin for the badge to bleed outside should size their parent
// accordingly (the shots binary adds a frame inset for this reason). An
// empty overlay (no host yet) measures zero.
//
// The host's unconstrained natural size is the overlay's intrinsic
// minimum (a hard floor, like Hints.Min): the badge marks a corner of the
// host as drawn, so a tight parent must not crush an icon or avatar host
// under its badge. The floor goes on a copy of the hints, so the
// overlay's own Hints stay the owner's.
//
// With covered hosts in the stack, the overlay measures the largest of
// them (as StackedWidget measures its largest page), so pushing or
// removing a host — a designer drag preview — never shrinks the overlay
// out from under the cursor.
func (bo *BadgeOverlay) Measure(c render.Constraints) render.Size {
	if len(bo.hosts) == 0 {
		return render.Size{}
	}
	hints := bo.Hints
	var sz render.Size
	for _, h := range bo.hosts {
		natural := h.Measure(render.Constraints{})
		hints.Min.W = max(hints.Min.W, natural.W)
		hints.Min.H = max(hints.Min.H, natural.H)
		m := h.Measure(c)
		sz.W = max(sz.W, m.W)
		sz.H = max(sz.H, m.H)
	}
	return core.ClampSize(sz, hints, c)
}

// overlapPx resolves the diagonal shift in pixels: the explicit Overlap
// when set, else OverlapUnits on the theme spacing grid (0 → the badge
// centre sits exactly on the anchor corner).
func (bo *BadgeOverlay) overlapPx() int {
	if bo.Overlap != 0 {
		return bo.Overlap
	}
	return theme.Active().Tokens.Space(bo.OverlapUnits)
}

func (bo *BadgeOverlay) Layout(r render.Rect) {
	bo.SetBounds(r)
	host := bo.Host()
	if host == nil {
		return
	}
	host.Layout(r)
	sz := bo.badge.NaturalSize()
	if sz.W == 0 || sz.H == 0 {
		return
	}
	// (cornerX, cornerY) is the anchor corner; (dx, dy) is the unit
	// outward-pointing diagonal (45°). The overlap scales the diagonal:
	// positive = away from the host (off the corner), negative = into
	// the host (corner-inset indicator).
	var cornerX, cornerY, dx, dy int
	switch bo.Anchor {
	case BadgeTopRight:
		cornerX, cornerY, dx, dy = r.Right(), r.Y, 1, -1
	case BadgeTopLeft:
		cornerX, cornerY, dx, dy = r.X, r.Y, -1, -1
	case BadgeBottomRight:
		cornerX, cornerY, dx, dy = r.Right(), r.Bottom(), 1, 1
	case BadgeBottomLeft:
		cornerX, cornerY, dx, dy = r.X, r.Bottom(), -1, 1
	}
	overlap := bo.overlapPx()
	cx := cornerX + dx*overlap
	cy := cornerY + dy*overlap
	bo.badge.Layout(render.Rect{X: cx - sz.W/2, Y: cy - sz.H/2, W: sz.W, H: sz.H})
}

func (bo *BadgeOverlay) Draw(s canvas.Surface) {
	host := bo.Host()
	if host == nil {
		return
	}
	host.Draw(s)
	bo.badge.Draw(s)
}
