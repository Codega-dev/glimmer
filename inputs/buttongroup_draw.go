package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (bg *ButtonGroup) Draw(s canvas.Surface) {
	if bg.waitingData() {
		bg.drawDataWaiting(s)
		return
	}
	if bg.failedData() {
		bg.drawDataError(s)
		return
	}
	bg.flushStyles()
	// The bar frame comes first when opted in (Fill or Elevation set): a
	// Soft-rounded tonal fill plus a discrete shadow at Elevation > 0 —
	// the Container pattern, so a group reads as a floating toolbar
	// rather than a strip of buttons. Zero keeps the transparent rail.
	if bg.wantsFrame() {
		elev := bg.resolvedElevation()
		b := bg.Bounds()
		radius := theme.ShapeRadius(render.Soft, b.W, b.H)
		if elev > 0 {
			render.DrawElevationShadowRounded(s, b, radius, elev)
		}
		render.DrawRoundedFilled(s, b, radius, bg.frameFill(elev))
	}
	// The switch paints its own chrome over the frame: the pill track over
	// the full row, then the thumb over the active segment (inset so the
	// track rims
	// it, with an Material 3 elevation halo). Members paint transparently on top,
	// so only their labels show. No selection (-1) paints track only.
	if bg.isPill() {
		tk := theme.Active().Tokens
		r := bg.Bounds()
		inner := r
		if e := bg.addExtent(); e > 0 {
			inner.W -= e
		}
		if !inner.IsEmpty() {
			radius := theme.ShapeRadius(render.Pill, inner.W, inner.H)
			render.DrawRoundedFilled(s, inner, radius, bg.switchTrackColor())
			// The Primary hairline ties the switch to the theme's accent
			// without tinting the whole track — the quiet Tesla look with
			// one brand signal. Dimmed with the labels while disabled.
			border := tk.Primary
			if !bg.enabled {
				border = render.WithOpacity(tk.Primary, render.DisabledContentOpacity)
			}
			bg.drawSwitchOutline(s, inner, radius, border)
			if bg.active >= 0 && bg.active < len(bg.slotBounds) && bg.active < len(bg.buttons) {
				if slot := bg.slotBounds[bg.active]; !slot.IsEmpty() && bg.buttons[bg.active] != nil &&
					bg.buttons[bg.active].Base().IsVisible() {
					pad := tk.Space(0.5)
					thumb := render.Rect{X: slot.X + pad, Y: slot.Y + pad, W: slot.W - 2*pad, H: slot.H - 2*pad}
					if thumb.W > 0 && thumb.H > 0 {
						tr := theme.ShapeRadius(render.Pill, thumb.W, thumb.H)
						render.DrawElevationShadowRounded(s, thumb, tr, 2)
						render.DrawRoundedFilled(s, thumb, tr, tk.SurfaceHighest)
					}
				}
			}
		}
	}
	for i, btn := range bg.buttons {
		if btn == nil {
			// Divider slots paint their own line below; every spacer
			// keeps the historical behavior (invisible at runtime,
			// dashed placeholder in the host).
			if bg.kindAt(i) == kindDivider {
				continue
			}
			// Spacer slot. In host mode (a host has installed
			// Designer hooks) paint the same dashed-region + directional
			// arrows that Spacer uses, so a rail spacer is just as
			// visually obvious as a regular vertical / horizontal Spacer.
			// At runtime the slot stays invisible — the spacer's only job
			// outside the host is to consume layout space.
			if bg.Designer.InDesigner && i < len(bg.slotBounds) {
				b := bg.slotBounds[i]
				if !b.IsEmpty() {
					DrawSpacerPlaceholder(s, b, !bg.Vertical, bg.Vertical, theme.Active().Tokens.Primary)
				}
			}
			continue
		}
		// Caller-hidden and overflow-folded buttons paint nothing.
		if !btn.Base().IsVisible() || bg.overflowHidden[i] {
			continue
		}
		btn.Draw(s)
	}
	// Divider lines over the member paint: one hairline per divider slot,
	// vertical on a horizontal rail and horizontal on a vertical rail,
	// inset symmetrically so the line sits inside the bar rather than
	// spanning it edge-to-edge.
	for i := range bg.buttons {
		if bg.kindAt(i) != kindDivider || i >= len(bg.slotBounds) {
			continue
		}
		slot := bg.slotBounds[i]
		if slot.IsEmpty() {
			continue
		}
		tk := theme.Active().Tokens
		line := tk.OutlineVariant
		if line.A == 0 {
			line = tk.Outline
		}
		inset := tk.Space(2)
		if inset < 0 {
			inset = 0
		}
		if bg.Vertical {
			ly := slot.Y + slot.H/2
			left, right := slot.X+inset, slot.X+slot.W-inset
			if right > left {
				s.FillRect(image.Rect(left, ly, right, ly+1), line)
			}
			continue
		}
		lx := slot.X + slot.W/2
		top, bot := slot.Y+inset, slot.Y+slot.H-inset
		if bot > top {
			s.FillRect(image.Rect(lx, top, lx+1, bot), line)
		}
	}
	if bg.overflowActive && bg.overflowBtn != nil {
		bg.overflowBtn.Draw(s)
	}
	// The segmented strip paints its resting chrome over the members: the
	// disabled wash, one outline, single dividers (see drawSegmentFrame).
	if bg.isSegmented() {
		bg.drawSegmentFrame(s)
	}
	if bg.isSplit() {
		bg.drawSplitFrame(s)
	}
	// Designer-mode "+" affordance at the strip end. Drawn last so it sits
	// over the strip's edge border. No hover state — keep it lean.
	if rect, gx, gy := bg.addButtonGeom(); !rect.IsEmpty() {
		tok := theme.Active().Tokens
		s.FillRect(image.Rect(rect.X, rect.Y, rect.X+rect.W, rect.Y+rect.H), tok.SurfaceHigh)
		if bg.Vertical {
			s.FillRect(image.Rect(rect.X, rect.Y, rect.X+rect.W, rect.Y+1), tok.OutlineVariant)
		} else {
			s.FillRect(image.Rect(rect.X, rect.Y, rect.X+1, rect.Y+rect.H), tok.OutlineVariant)
		}
		render.DrawUIText(s, "+", gx, gy, tok.OnSurfaceVariant)
	}
}

// drawSwitchOutline paints the Primary hairline around the switch track: the
// one brand signal on an otherwise quiet track. It lives apart from Draw's
// state-fill work so one scope owns fills and another owns the ring.
func (bg *ButtonGroup) drawSwitchOutline(s canvas.Surface, inner render.Rect, radius int, border color.RGBA) {
	render.DrawRoundedOutline(s, inner, radius, switchTrackBorderWidth, border)
}

// drawSegmentFrame paints the segmented strip's resting chrome over the
// members: one 1px Outline-token outline around the union of the segment
// slots and one 1px divider of the same colour at each internal boundary.
// Members draw no border and dividers are painted once per boundary — also
// beside the selected segment — so no line ever doubles: the outline and
// dividers are the strip's resting chrome, and the selected state reads by
// its fill alone (single-active-signal holds).
//
// A checked-but-disabled segment has no Button slot for its fill (Disabled
// wins over Checked in resolveVisualStyle), so its container is washed with
// OnSurface at DisabledContainerOpacity under the member first — the inert
// read of the selected fill.
func (bg *ButtonGroup) drawSegmentFrame(s canvas.Surface) {
	tk := theme.Active().Tokens
	var segs []int
	for i, slot := range bg.slotBounds {
		if slot.IsEmpty() {
			continue
		}
		if i >= len(bg.buttons) || bg.buttons[i] == nil {
			continue
		}
		segs = append(segs, i)
	}
	if len(segs) == 0 {
		return
	}
	strip := bg.slotBounds[segs[0]]
	for _, i := range segs[1:] {
		slot := bg.slotBounds[i]
		x0, y0 := min(strip.X, slot.X), min(strip.Y, slot.Y)
		x1, y1 := max(strip.Right(), slot.Right()), max(strip.Bottom(), slot.Bottom())
		strip = render.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	r := bg.segmentRadius()
	for k, i := range segs {
		btn := bg.buttons[i]
		if !btn.Checked() || btn.Enabled {
			continue
		}
		tl, tr, bl, br := groupCornerRadii(k, len(segs), bg.Vertical, r)
		render.DrawRoundedFilledCornersAA(s, bg.slotBounds[i], tl, tr, br, bl,
			render.WithOpacity(tk.OnSurface, render.DisabledContainerOpacity))
	}
	col := tk.Outline
	if !bg.enabled {
		col = render.WithOpacity(tk.OnSurface, render.DisabledContainerOpacity)
	}
	// A frame over paint (not a standalone outline): DrawRoundedFrame lands
	// the 1px ring fully on its own pixels, while DrawRoundedOutline would
	// centre the stroke on the rect boundary and read as two half-covered —
	// washed — columns over the member fills.
	render.DrawRoundedFrame(s, strip, r, 1, col)
	for _, i := range segs[1:] {
		slot := bg.slotBounds[i]
		if bg.Vertical {
			y := slot.Y
			left, right := strip.X+1, strip.Right()-1
			if top, bot := strip.Y+1, strip.Bottom()-1; bot > top && right > left {
				s.FillRect(image.Rect(left, y, right, y+1), col)
			}
			continue
		}
		x := slot.X
		if top, bot := strip.Y+1, strip.Bottom()-1; bot > top {
			s.FillRect(image.Rect(x, top, x+1, bot), col)
		}
	}
}

// Compile-time proofs that ButtonGroup keeps the dnd contract it implements.
var _ dnd.DragSource = (*ButtonGroup)(nil)
var _ dnd.DropTarget = (*ButtonGroup)(nil)

func addButtonExtent() int { return theme.Active().Tokens.Space(addButtonExtentMult) }
