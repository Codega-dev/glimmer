package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// applyOverflow hands OverflowY to the timeline before a pass reads it: the
// field may be written directly, so it is read here rather than in a setter.
// An absorbing timeline stretches into the height left over; a Visible one
// is exactly as tall as its rows. It also sets the stack's gap to rowGap.
func (d *Discussion) applyOverflow() {
	tl := d.timeline
	if tl.OverflowY != d.OverflowY {
		tl.OverflowY = d.OverflowY
		if !d.OverflowY.absorbs() {
			tl.scroll.OffsetX, tl.scroll.OffsetY = 0, 0
		}
	}
	stretch := 0
	if d.OverflowY.absorbs() {
		stretch = 1
	}
	tl.SetStretch(tl.Hints.StretchH, stretch)
	if vl, ok := d.LayoutEngine().(*layout.VerticalLayout); ok {
		vl.Spacing = d.rowGap()
	}
}

// rowGap is the gap between two comment rows: the timeline's declared
// spacing. The Discussion's own stack reads it too, so the last row sits
// the same distance above the composer as above the next row and the two
// cannot drift.
func (d *Discussion) rowGap() int {
	if vl, ok := d.timeline.LayoutEngine().(*layout.VerticalLayout); ok {
		return vl.Spacing
	}
	return 0
}

// Measure reports the declared stack's natural size: the content height at
// the offered width — thread bar, every row, any state part, the composer
// and the gaps — whatever MaxH is offered, for every OverflowY. The offered
// height never enters the answer; Hints.Min and Hints.Max still apply. An
// absorbing Discussion is made shorter or taller than this only by its
// parent (a vertical stretch weight, or a fixed size), and Layout then
// gives the difference to the timeline. A shown empty state adds its own
// height and one row gap on top of the stack's.
//
// **invariant:** for the same content and MaxW, Measure returns the same
// height for every MaxH.
func (d *Discussion) Measure(cons render.Constraints) render.Size {
	d.applyOverflow()
	d.syncEmptyState()
	cons.MaxH = 0
	base := d.BaseWidget.Measure(cons)
	if !d.emptyStateShown() {
		return base
	}
	mw := cons.MaxW
	if mw <= 0 {
		mw = base.W
	}
	es := d.emptyStateSize(mw)
	size := render.Size{W: max(base.W, es.W), H: base.H + es.H + d.rowGap()}
	return d.ClampToHints(size, cons)
}

// Layout places the declared stack (Build) with every part except an
// absorbing timeline held at its measured natural height for this pass
// (pinHeight, as Chat holds its composer). Absorbing: the timeline is the
// only part that gives up height, so the composer is never squeezed and its
// bottom edge is the Discussion's; below the parts' own total the stack
// shrinks them as it always has. Visible: every part, the timeline included,
// sits at its natural height from the top and any extra height stays empty
// below the composer. A shown empty state is laid out after the stack in
// its own slot (layoutEmptyState); it is not one of the pinned parts. Then
// the scroll intents that need real geometry run.
func (d *Discussion) Layout(r render.Rect) {
	d.applyOverflow()
	d.syncEmptyState()
	absorbs := d.OverflowY.absorbs()
	shown := d.emptyStateShown()
	var pins []*pinnedHeight
	for _, ch := range core.VisibleChildren(d.Children()) {
		if st := d.emptyState.state; st != nil && ch == core.Widget(st) {
			continue
		}
		if absorbs && ch == core.Widget(d.timeline) {
			continue
		}
		pins = append(pins, pinHeight(ch, ch.Measure(render.Constraints{MaxW: r.W}).H))
	}
	d.BaseWidget.Layout(r)
	for _, p := range pins {
		p.release()
	}
	if shown {
		d.layoutEmptyState(r)
	}
	d.runScrollIntents()
}

// runScrollIntents reveals a deep-link target and follows the newest post.
// Each flag clears before it scrolls: a host's ScrollTo re-lays the host,
// and with it this widget, from inside this call.
//
// The target is revealed through the timeline, then through every ancestor
// that implements core.Revealer, walking outward, so the row lands in view
// whichever of them scrolls. It stays pending until the row exists and has
// bounds. Following the newest post scrolls the timeline to its end when it
// absorbs, and reveals the composer in the host's scroll when it does not.
func (d *Discussion) runScrollIntents() {
	if d.scrollTarget {
		if row := d.rowsByID[d.target]; row != nil && !row.Bounds().IsEmpty() {
			d.scrollTarget = false
			d.timeline.RevealChild(row)
			for _, p := range d.ancestors() {
				if rv, ok := p.(core.Revealer); ok {
					rv.RevealChild(row)
				}
			}
		}
	}
	followTimeline, followHost := d.followNewest, d.followHost
	d.followNewest, d.followHost = false, false
	switch {
	case d.OverflowY.absorbs() && followTimeline:
		d.timeline.ScrollTo(0, 1<<30)
	case !d.OverflowY.absorbs() && followHost:
		if host := d.hostScroller(); host != nil {
			host.RevealChild(d.composer)
		}
	}
}

// hostScroller is the nearest ancestor Container that scrolls vertically:
// the scroll a Visible discussion lives in. nil when there is none.
func (d *Discussion) hostScroller() *Container {
	for _, p := range d.ancestors() {
		if c, ok := p.(*Container); ok && c.ScrollsY() {
			return c
		}
	}
	return nil
}

// ancestors lists the Discussion's ancestors walking outward, each as the
// outer widget its own parent holds. A parent that never called SetSelf
// (Container is one) links its children to its embedded *core.BaseWidget,
// on which no Revealer or scroll state lives, so each link is resolved
// through the grandparent's children. The outermost ancestor has no parent
// to resolve it through and is listed as linked.
func (d *Discussion) ancestors() []core.Widget {
	var out []core.Widget
	for p := d.Parent(); p != nil; {
		outer := p
		if gp := p.Parent(); gp != nil {
			for _, ch := range gp.Children() {
				if sameWidget(ch, p) {
					outer = ch
					break
				}
			}
		}
		out = append(out, outer)
		p = outer.Parent()
	}
	return out
}

// composerInHostView reports whether the composer's bottom edge is inside
// the host scroller's viewport — a Visible discussion's "at its end".
func (d *Discussion) composerInHostView() bool {
	host := d.hostScroller()
	cb := d.composer.Bounds()
	if host == nil || cb.IsEmpty() {
		return false
	}
	vp := host.scroll.viewport
	return cb.Bottom() > vp.Y && cb.Bottom() <= vp.Bottom()
}
