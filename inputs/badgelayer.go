package inputs

import (
	"image/color"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Geometry defaults. Both are Space multiples the layer owns as fields, so a
// global retune moves SpacingBase and a per-instance one moves the multiple.
const (
	// 2px at SpacingBase 4 — the weight Tree already uses for its drop outline,
	// heavy enough to find and light enough not to redraw the widget's shape.
	defaultMarkOutlineMult = 0.5
	// 24px — a 13px count pill is too small to click reliably, so the hit pad
	// is grown to a pointer-sized square around it.
	defaultMarkHitMult = 6
)

// BadgeLayer overlays badges on widgets anywhere in a tree it wraps, without
// re-parenting them. It is the tree-wide counterpart to BadgeOverlay: that
// composes exactly one host and participates in layout, this wraps a whole
// content tree once and annotates many widgets after the fact.
//
// Use it to point at widgets from outside their own code — review marks, audit
// findings, "N things need attention here" — where wrapping each target would
// mean editing the tree under inspection, and where a badge riding a host's
// layout would be clipped by any parent without spare room.
//
// The layer holds no opinion about what a mark means. Callers supply the target,
// a configured Badge, and what a click does; the layer supplies placement,
// hit-testing, and a hover outline tying a badge to the widget it refers to.
// Where hover is unavailable — a touch pointer — a tap on a badge shows that
// outline and pins it until a later click on the layer's content clears it.
//
// **invariant:** the layer's bounds equal its content's bounds — marks paint
// above the content and never enlarge, move, or resize it.
// **invariant:** a mark whose target has zero-area bounds, or whose badge would
// fall outside the layer's own rect, is neither drawn nor hit-tested — a
// scrolled-out or never-laid-out target can't leave a badge floating over
// unrelated content.
// **invariant:** every badge the layer places is Inert, so a click reaches the
// mark's hit pad beneath it rather than being swallowed by the indicator.
type BadgeLayer struct {
	*core.BaseWidget

	content core.Widget
	marks   []*mark

	// Anchor and Overlap place a badge against its target's corner with the
	// same geometry BadgeOverlay documents: the badge's CENTRE sits at the
	// anchor corner shifted by Overlap along the outward 45° diagonal.
	Anchor  BadgeAnchor
	Overlap int

	// OutlineMult is the hover outline's stroke width, as a Space multiple.
	OutlineMult float64
	// HitMult is the minimum clickable square around a badge, as a Space
	// multiple. Badges are small; the pad is what makes them reliably hittable.
	HitMult float64

	hovered *mark
	// pinEvent is the pad click that pinned hovered when hover is unavailable.
	// The layer's own OnClick sees that same event bubble up from the pad, so
	// matching it tells a pad tap apart from a click on the content.
	pinEvent *core.MouseEvent
}

// mark is one annotated widget: what it points at, the indicator, the invisible
// pad that catches the pointer, and whether this pass placed it at all.
type mark struct {
	target  core.Widget
	badge   *Badge
	pad     *core.BaseWidget
	onClick func()
	placed  bool
}

// NewBadgeLayer wraps content in an annotation layer. The layer reports
// content's size and lays it out at its own full rect, so inserting one is
// invisible until something is marked.
func NewBadgeLayer(id string, content core.Widget) *BadgeLayer {
	l := &BadgeLayer{
		BaseWidget:  core.NewBaseWidget(id),
		content:     content,
		Anchor:      BadgeTopRight,
		OutlineMult: defaultMarkOutlineMult,
		HitMult:     defaultMarkHitMult,
	}
	if content != nil {
		content.SetParent(l)
	}
	l.OnClick = func(ev *core.MouseEvent) {
		if core.HoverAvailable() {
			return
		}
		if l.pinEvent != nil && l.pinEvent == ev {
			l.pinEvent = nil
			return
		}
		l.pinEvent = nil
		if l.hovered != nil {
			l.hovered = nil
			l.Repaint()
		}
	}
	return l
}

// Content returns the wrapped widget.
func (l *BadgeLayer) Content() core.Widget { return l.content }

// Mark annotates target with badge, calling onClick when the badge is clicked.
// The badge becomes the layer's to place: it is made Inert so the pad beneath
// it receives the pointer instead. onClick may be nil for a purely indicative
// mark.
func (l *BadgeLayer) Mark(target core.Widget, badge *Badge, onClick func()) {
	if target == nil || badge == nil {
		return
	}
	m := &mark{
		target:  target,
		badge:   badge,
		pad:     core.NewBaseWidget(l.ID() + "_mark" + strconv.Itoa(len(l.marks))),
		onClick: onClick,
	}
	badge.Base().Inert = true
	badge.SetParent(l)
	m.pad.SetParent(l)

	m.pad.OnClick = func(ev *core.MouseEvent) {
		if !core.HoverAvailable() {
			l.hovered = m
			l.pinEvent = ev
			l.Repaint()
		}
		if m.onClick != nil {
			m.onClick()
		}
	}
	// Hovering the badge outlines what it refers to — the badge alone can't say
	// which of several similar widgets it belongs to. A touch pointer cannot
	// hover: there the tap pins the outline instead and hover events do nothing.
	m.pad.OnHover = func(ev *core.HoverEvent) {
		if !core.HoverAvailable() {
			return
		}
		switch {
		case ev.Entered:
			l.hovered = m
		case l.hovered == m:
			l.hovered = nil
		default:
			return
		}
		l.Repaint()
	}
	l.marks = append(l.marks, m)
	l.Repaint()
}

// Marks reports how many annotations are installed.
func (l *BadgeLayer) Marks() int { return len(l.marks) }

// Clear removes every annotation, leaving the content untouched.
func (l *BadgeLayer) Clear() {
	l.marks = nil
	l.hovered = nil
	l.pinEvent = nil
	l.Repaint()
}

// Children lists the content plus the placed marks, pad before badge so the
// indicator paints on top of its own (invisible) hit target. Marks that this
// layout pass could not place are omitted entirely, which is what keeps them
// out of both drawing and hit-testing.
func (l *BadgeLayer) Children() []core.Widget {
	kids := make([]core.Widget, 0, 1+2*len(l.marks))
	if l.content != nil {
		kids = append(kids, l.content)
	}
	for _, m := range l.marks {
		if m.placed {
			kids = append(kids, m.pad, m.badge)
		}
	}
	return kids
}

// Measure forwards to the content: an annotation layer must not change how big
// the thing it annotates wants to be.
func (l *BadgeLayer) Measure(c render.Constraints) render.Size {
	if l.content == nil {
		return l.ClampToHints(render.Size{}, c)
	}
	return l.ClampToHints(l.content.Measure(c), c)
}

func (l *BadgeLayer) Layout(r render.Rect) {
	l.SetBounds(r)
	if l.content != nil {
		l.content.Layout(r)
	}
	for _, m := range l.marks {
		l.placeMark(m, r)
	}
}

// placeMark positions one mark against its target's post-layout bounds, and
// records whether it could be placed at all.
func (l *BadgeLayer) placeMark(m *mark, r render.Rect) {
	m.placed = false
	tb := m.target.Bounds()
	sz := m.badge.NaturalSize()
	if tb.W <= 0 || tb.H <= 0 || sz.W <= 0 || sz.H <= 0 {
		return // never laid out, or a count badge hiding itself on zero
	}

	cx, cy := anchorPoint(tb, l.Anchor, l.Overlap)
	badgeRect := render.Rect{X: cx - sz.W/2, Y: cy - sz.H/2, W: sz.W, H: sz.H}
	if !r.ContainsRect(badgeRect) {
		return // would paint outside the layer — see the type's second invariant
	}

	hit := theme.Active().Tokens.Space(l.HitMult)
	padW, padH := max(hit, sz.W), max(hit, sz.H)
	m.badge.Layout(badgeRect)
	m.pad.SetBounds(render.Rect{X: cx - padW/2, Y: cy - padH/2, W: padW, H: padH})
	m.placed = true
}

// anchorPoint is the badge's centre for a corner and outward overlap, matching
// BadgeOverlay's geometry so the two read identically on screen.
func anchorPoint(r render.Rect, a BadgeAnchor, overlap int) (int, int) {
	var cornerX, cornerY, dx, dy int
	switch a {
	case BadgeTopRight:
		cornerX, cornerY, dx, dy = r.Right(), r.Y, 1, -1
	case BadgeTopLeft:
		cornerX, cornerY, dx, dy = r.X, r.Y, -1, -1
	case BadgeBottomRight:
		cornerX, cornerY, dx, dy = r.Right(), r.Bottom(), 1, 1
	case BadgeBottomLeft:
		cornerX, cornerY, dx, dy = r.X, r.Bottom(), -1, 1
	}
	return cornerX + dx*overlap, cornerY + dy*overlap
}

func (l *BadgeLayer) Draw(s canvas.Surface) {
	if l.content != nil {
		l.content.Draw(s)
	}
	// Outline first so the badge stays on top of the shape it points at.
	l.drawHoverOutline(s)
	for _, m := range l.marks {
		if m.placed {
			m.badge.Draw(s)
		}
	}
}

// drawHoverOutline rings the hovered mark's target in that badge's own colour,
// so the tie between indicator and subject is unambiguous.
func (l *BadgeLayer) drawHoverOutline(s canvas.Surface) {
	m := l.hovered
	if m == nil || !m.placed {
		return
	}
	tb := m.target.Bounds()
	if tb.W <= 0 || tb.H <= 0 {
		return
	}
	// Follow the target's OWN shape role, not a fixed one: a Soft outline round
	// a Pill chip or a circular icon button traces a silhouette the widget
	// doesn't have. The zero role is ShapeInherit, which resolves to the theme's
	// shape — so an unstyled target still gets a sensible outline.
	radius := theme.ShapeRadius(m.target.Base().Shape(), tb.W, tb.H)
	stroke := theme.Active().Tokens.Space(l.OutlineMult)
	render.DrawRoundedOutline(s, tb, radius, stroke, markColor(m.badge))
}

// markColor is the badge's colour, falling back to the same defaults Badge's
// own invariant documents (Primary for a dot, Error for a count) when the
// caller left it unset.
func markColor(b *Badge) color.RGBA {
	if c := b.Color(); c != nil {
		return *c
	}
	tok := theme.Active().Tokens
	if b.Variant == BadgeDot {
		return tok.Primary
	}
	return tok.Error
}
