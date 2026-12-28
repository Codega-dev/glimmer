package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Overflow selects how a container treats content larger than its viewport on
// one axis. It mirrors CSS overflow-x / overflow-y, plus one value of its own:
// Default follows the size — on a Container, an axis whose size the author
// fixed clips and scrolls, any other axis is Visible; on a Tree's Y axis, a
// bounded height (stretch weight or max height hint) resolves to Auto, else
// Visible. The zero value is still Visible, which is what a Discussion field
// starts at; Container and Tree start their Default axes at Default and
// resolve it through EffectiveOverflowX / EffectiveOverflowY.
//
// **invariant:** the ordinals are stable — Visible 0, Hidden 1, Auto 2,
// Scroll 3, Default 4 — because saved designs encode the value by ordinal.
type Overflow int

const (
	// OverflowVisible (the zero value) leaves content unclipped and propagates
	// the content's natural extent upward so an ancestor can grow — the
	// historical Container behaviour. On a Container it is an explicit choice:
	// a fixed-size axis set to Visible keeps its size and lets content run past
	// its edge, clipped at its bounds, with no scrollbar.
	OverflowVisible Overflow = iota
	// OverflowHidden clips overflowing content to the viewport but offers no
	// scrollbar and no wheel scrolling. The axis still absorbs the overflow
	// (it does not push the parent wider/taller).
	OverflowHidden
	// OverflowAuto shows a scrollbar and accepts wheel/drag scrolling only when
	// the content actually overflows the viewport.
	OverflowAuto
	// OverflowScroll always reserves the gutter and shows the bar.
	OverflowScroll
	// OverflowDefault follows the size: on a Container, an axis whose size
	// the author fixed (SetFixedSize, so Min = Max) clips and scrolls when
	// its content is larger; on a Tree's Y axis, a bounded height (stretch
	// weight or max height hint) resolves to Auto; on a Tree's X axis it
	// resolves to Auto, but unlike an explicit Auto it reserves no room
	// for the bar until the columns still do not fit. Any other axis is
	// Visible. It is Container's and both Tree axes' default and is
	// resolved by EffectiveOverflowX / EffectiveOverflowY, which never
	// return it.
	// Appended last so the four ordinals before it keep their values.
	OverflowDefault
)

// absorbs reports whether the mode clips + absorbs overflow (Hidden, Auto,
// Scroll). OverflowDefault is unresolved here and reads as Visible, so a stray
// Default on a widget that does not resolve it (Discussion) is harmless;
// Container and Tree resolve Default first (EffectiveOverflowX /
// EffectiveOverflowY) — a Tree's derived X axis absorbs like Auto through
// EffectiveOverflowX, reserving the bar's room only once it shows.
func (o Overflow) absorbs() bool { return o == OverflowHidden || o.scrolls() }

// scrolls reports whether the mode is interactively scrollable (Auto/Scroll).
// OverflowDefault reads as Visible, so it does not scroll; see absorbs.
func (o Overflow) scrolls() bool { return o == OverflowAuto || o == OverflowScroll }

// minScrollThumb is the smallest a scrollbar thumb may shrink to so it stays a
// usable drag target on very tall content. Not a paint radius/stroke — a hit
// floor — so it lives as a named constant rather than a token.
const minScrollThumb = 16

// ScrollState is the embeddable two-axis scroll mechanism: offset, thumb-drag,
// wheel stepping, and scrollbar chrome. A host widget (Container) embeds it,
// feeds it the viewport rect + content size from its Layout via SetMetrics, and
// routes wheel/mouse events into its handlers. It owns no children and no bounds
// of its own — the host supplies geometry.
//
// The host's viewport excludes the whole scrollbar gutter: the bar itself
// (barW) plus a clear gap of Space(GapUnitTight) in front of it, so content
// never touches the bar (Tokens.ScrollbarGutter). The painted bar sits at the
// viewport edge plus that gap; the gutter hit rects cover gap + bar, so the
// clear strip is still grabbable rather than a dead zone.
//
// **invariant:** OffsetX/OffsetY are clamped to [0, max(0, content − viewport)]
// per axis after any mutation; an axis that does not overflow stays at offset 0.
type ScrollState struct {
	OffsetX, OffsetY int

	wheelX, wheelY core.WheelSteps // the parts of a pixel the wheel has asked for so far

	// Cached from the host's last Layout so event handlers can translate cursor
	// deltas without the host threading geometry through every call.
	viewport     render.Rect // content viewport in screen space (scrollbar gutter excluded)
	content      render.Size // virtual content extent laid out behind the viewport
	barW         int         // bar thickness (theme.Space(theme.ScrollbarUnits))
	gap          int         // clear Space(GapUnitTight) between the content edge and the bar
	showX, showY bool        // whether each bar currently paints

	// Thumb-drag state. dragHorizontal selects the axis; dragStart is the cursor
	// coordinate at press (Y for the vertical bar, X for the horizontal one) and
	// dragStartOffset the offset captured then.
	dragging        bool
	dragHorizontal  bool
	dragStart       int
	dragStartOffset int

	hotX, hotY bool // thumb-hover highlight per axis

	// followEnd is the follow-end mode (SetFollowEnd); atEnd is whether the
	// view is currently riding the end. Both only concern the vertical axis.
	followEnd, atEnd bool
}

// SetFollowEnd turns follow-end on or off. While on and the view is at the
// end, growth of the content keeps the view at the end in the same SetMetrics
// pass. Scrolling away from the end releases it and scrolling back re-engages
// it. Turning it on (even when already on) engages it: the view goes to the
// end on the next layout.
func (s *ScrollState) SetFollowEnd(on bool) {
	s.followEnd = on
	s.atEnd = on
}

// FollowEnd reports whether follow-end mode is on, whether or not the view is
// currently released from the end.
func (s *ScrollState) FollowEnd() bool { return s.followEnd }

// noteScrolled re-derives whether the view sits at the end after the user (or
// a caller) moved the offset: leaving the end releases follow-end, returning
// to it re-engages.
func (s *ScrollState) noteScrolled() {
	if s.followEnd {
		s.atEnd = s.OffsetY >= s.maxOffY()
	}
}

// SetMetrics records the viewport rect, virtual content size, bar thickness,
// and per-axis bar visibility computed by the host during Layout, then clamps.
// The clear gap in front of the bar is derived here (Space(GapUnitTight)) so
// every host reserves the same gutter: Tokens.ScrollbarGutter(barW).
func (s *ScrollState) SetMetrics(viewport render.Rect, content render.Size, barW int, showX, showY bool) {
	s.viewport, s.content, s.barW, s.showX, s.showY = viewport, content, barW, showX, showY
	s.gap = theme.Active().Tokens.Space(theme.GapUnitTight)
	if s.followEnd && s.atEnd {
		s.OffsetY = s.maxOffY()
	}
	s.Clamp()
}

func (s *ScrollState) maxOffX() int {
	if m := s.content.W - s.viewport.W; m > 0 {
		return m
	}
	return 0
}

func (s *ScrollState) maxOffY() int {
	if m := s.content.H - s.viewport.H; m > 0 {
		return m
	}
	return 0
}

// Clamp pins both offsets into their valid range.
func (s *ScrollState) Clamp() {
	s.OffsetX = render.ClampInt(s.OffsetX, 0, s.maxOffX())
	s.OffsetY = render.ClampInt(s.OffsetY, 0, s.maxOffY())
}

// Wheel applies a wheel delta (DX→horizontal, DY→vertical) scaled by step and
// reports whether either offset actually moved — the host uses that to decide
// whether to consume the event (Handled) or let it bubble to an outer scroll.
// A part of a pixel that is kept for the next event counts as moved, or the
// outer scroll would move by it too.
func (s *ScrollState) Wheel(dx, dy float64, step int) (scrolled bool) {
	beforeY := s.OffsetY
	if s.showY && dy != 0 {
		s.OffsetY, scrolled = s.wheelY.Scroll(s.OffsetY, s.maxOffY(), -dy*float64(step))
	}
	if s.showX && dx != 0 {
		var x bool
		s.OffsetX, x = s.wheelX.Scroll(s.OffsetX, s.maxOffX(), -dx*float64(step))
		scrolled = scrolled || x
	}
	if s.OffsetY != beforeY {
		s.noteScrolled()
	}
	return scrolled
}

// ScrollBy adds (dx, dy) whole pixels to the offsets on axes whose bar shows,
// clamping as it goes, and returns the unapplied remainder. It is the
// touch-pan seam: positive dy reveals later content, matching OffsetY growing.
func (s *ScrollState) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	beforeX, beforeY := s.OffsetX, s.OffsetY
	moved := false
	if s.showY && dy != 0 {
		s.OffsetY += dy
		moved = true
	}
	if s.showX && dx != 0 {
		s.OffsetX += dx
		moved = true
	}
	if moved {
		s.Clamp()
	}
	if s.OffsetY != beforeY {
		s.noteScrolled()
	}
	return dx - (s.OffsetX - beforeX), dy - (s.OffsetY - beforeY)
}

// CanScroll reports whether ScrollBy(dx, dy) would move an offset. ScrollState
// has no notion of a point; Container.CanScroll is the widget-space entry.
func (s *ScrollState) CanScroll(dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	if s.showX && dx != 0 && render.ClampInt(s.OffsetX+dx, 0, s.maxOffX()) != s.OffsetX {
		return true
	}
	if s.showY && dy != 0 && render.ClampInt(s.OffsetY+dy, 0, s.maxOffY()) != s.OffsetY {
		return true
	}
	return false
}

// thumbGeom returns the thumb length and its position offset along a bar, given
// the track length (viewport extent on that axis), the content extent, and the
// current scroll offset.
func thumbGeom(track, content, offset int) (length, pos int) {
	if content <= 0 {
		return track, 0
	}
	length = track * track / content
	if length < minScrollThumb {
		length = minScrollThumb
	}
	if content > track {
		pos = (track - length) * offset / (content - track)
	}
	return length, pos
}

// vThumbRect / hThumbRect return the current thumb rectangles in screen space.
// The bar sits gap pixels clear of the viewport edge, so the thumb starts one
// pixel inside the painted bar strip at viewport edge + gap.
func (s *ScrollState) vThumbRect() render.Rect {
	length, pos := thumbGeom(s.viewport.H, s.content.H, s.OffsetY)
	return render.Rect{X: s.viewport.Right() + s.gap + 1, Y: s.viewport.Y + pos, W: s.barW - 2, H: length}
}

func (s *ScrollState) hThumbRect() render.Rect {
	length, pos := thumbGeom(s.viewport.W, s.content.W, s.OffsetX)
	return render.Rect{X: s.viewport.X + pos, Y: s.viewport.Bottom() + s.gap + 1, W: length, H: s.barW - 2}
}

// vGutter / hGutter return the full gutter columns/rows — the clear gap plus
// the bar — so a press anywhere in the strip grabs the thumb, not only one on
// the painted bar.
func (s *ScrollState) vGutter() render.Rect {
	return render.Rect{X: s.viewport.Right(), Y: s.viewport.Y, W: s.gap + s.barW, H: s.viewport.H}
}

func (s *ScrollState) hGutter() render.Rect {
	return render.Rect{X: s.viewport.X, Y: s.viewport.Bottom(), W: s.viewport.W, H: s.gap + s.barW}
}

// InGutter reports whether p lands in a visible scrollbar gutter (the clear gap
// plus the bar). It is a pure query; PressInGutter is the side-effecting
// entry that starts a thumb drag.
func (s *ScrollState) InGutter(p render.Point) bool {
	return (s.showY && s.vGutter().ContainsPoint(p)) || (s.showX && s.hGutter().ContainsPoint(p))
}

// PressInGutter begins a thumb drag if p lands in a visible gutter (the clear
// gap plus the bar). Off-thumb track clicks jump the thumb centre under the
// cursor first. Returns true when a drag started (the host should capture the
// mouse and mark the event handled).
func (s *ScrollState) PressInGutter(p render.Point) bool {
	switch {
	case s.showY && s.vGutter().ContainsPoint(p):
		if !s.vThumbRect().ContainsPoint(p) {
			s.jumpTo(false, p.Y)
			s.noteScrolled()
		}
		s.startDrag(false, p.Y)
		return true
	case s.showX && s.hGutter().ContainsPoint(p):
		if !s.hThumbRect().ContainsPoint(p) {
			s.jumpTo(true, p.X)
		}
		s.startDrag(true, p.X)
		return true
	}
	return false
}

func (s *ScrollState) startDrag(horizontal bool, coord int) {
	s.dragging = true
	s.dragHorizontal = horizontal
	s.dragStart = coord
	if horizontal {
		s.dragStartOffset = s.OffsetX
	} else {
		s.dragStartOffset = s.OffsetY
	}
}

// jumpTo recentres the thumb of the given axis under coord (a track click).
func (s *ScrollState) jumpTo(horizontal bool, coord int) {
	if horizontal {
		length, _ := thumbGeom(s.viewport.W, s.content.W, s.OffsetX)
		travel, scrollable := s.viewport.W-length, s.content.W-s.viewport.W
		if travel > 0 && scrollable > 0 {
			s.OffsetX = (coord - s.viewport.X - length/2) * scrollable / travel
		}
	} else {
		length, _ := thumbGeom(s.viewport.H, s.content.H, s.OffsetY)
		travel, scrollable := s.viewport.H-length, s.content.H-s.viewport.H
		if travel > 0 && scrollable > 0 {
			s.OffsetY = (coord - s.viewport.Y - length/2) * scrollable / travel
		}
	}
	s.Clamp()
}

// DragTo updates the active drag from the current cursor position and reports
// whether the offset moved. The cursor delta since press is scaled from
// thumb-travel space into content-scroll space.
func (s *ScrollState) DragTo(p render.Point) bool {
	if !s.dragging {
		return false
	}
	if s.dragHorizontal {
		length, _ := thumbGeom(s.viewport.W, s.content.W, s.OffsetX)
		travel, scrollable := s.viewport.W-length, s.content.W-s.viewport.W
		if travel <= 0 || scrollable <= 0 {
			return false
		}
		s.OffsetX = s.dragStartOffset + (p.X-s.dragStart)*scrollable/travel
	} else {
		length, _ := thumbGeom(s.viewport.H, s.content.H, s.OffsetY)
		travel, scrollable := s.viewport.H-length, s.content.H-s.viewport.H
		if travel <= 0 || scrollable <= 0 {
			return false
		}
		s.OffsetY = s.dragStartOffset + (p.Y-s.dragStart)*scrollable/travel
	}
	s.Clamp()
	s.noteScrolled()
	return true
}

// Dragging reports whether a thumb drag is in flight.
func (s *ScrollState) Dragging() bool { return s.dragging }

// EndDrag clears drag state. Hosts also release any mouse capture they took.
func (s *ScrollState) EndDrag() { s.dragging = false }

// Hover updates the per-axis thumb highlight and reports whether it changed
// (so the host can request a self-repaint).
func (s *ScrollState) Hover(p render.Point) bool {
	x := s.showX && s.hThumbRect().ContainsPoint(p)
	y := s.showY && s.vThumbRect().ContainsPoint(p)
	if x == s.hotX && y == s.hotY {
		return false
	}
	s.hotX, s.hotY = x, y
	return true
}

// ClearHover drops the thumb highlight (cursor left the host).
func (s *ScrollState) ClearHover() bool {
	if !s.hotX && !s.hotY {
		return false
	}
	s.hotX, s.hotY = false, false
	return true
}

// DrawScrollbars paints the bar strips + thumbs for whichever bars are visible,
// plus the small corner square where two bars meet. Each strip is painted gap
// pixels clear of the viewport edge (the clear gap itself stays the host's
// background); the strips land on the same barW columns the old geometry
// painted, so only the content edge moved. Colours come from the scrollbar
// style table (Track/Thumb) with token fallbacks.
func (s *ScrollState) DrawScrollbars(surf canvas.Surface) {
	// One resolver for every scrollbar; it supplies the token defaults when a
	// hand-built theme leaves ScrollArea's pointers unset.
	gutterCol, thumbRest, thumbHot := theme.Active().ScrollbarColors()

	if s.showY {
		bx := s.viewport.Right() + s.gap
		surf.FillRect(image.Rect(bx, s.viewport.Y, bx+s.barW, s.viewport.Bottom()), gutterCol)
		th := s.vThumbRect()
		col := thumbRest
		if s.hotY {
			col = thumbHot
		}
		render.DrawRoundedFilled(surf, th, theme.ScrollbarThumbRadius(th.W, th.H), col)
	}
	if s.showX {
		by := s.viewport.Bottom() + s.gap
		surf.FillRect(image.Rect(s.viewport.X, by, s.viewport.Right(), by+s.barW), gutterCol)
		th := s.hThumbRect()
		col := thumbRest
		if s.hotX {
			col = thumbHot
		}
		render.DrawRoundedFilled(surf, th, theme.ScrollbarThumbRadius(th.W, th.H), col)
	}
	if s.showX && s.showY {
		// Corner where both bars meet.
		cx, cy := s.viewport.Right()+s.gap, s.viewport.Bottom()+s.gap
		surf.FillRect(image.Rect(cx, cy, cx+s.barW, cy+s.barW), gutterCol)
	}
}
