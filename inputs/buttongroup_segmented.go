package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file holds the Segmented look: the pick-one-or-several strip (Material
// 3 segmented button). Members paint their own fills and labels (real Buttons,
// so the Button text style, sizes, hover/pressed layers, focus, per-member
// disable, icons and tooltips all keep working); the group paints only frame
// chrome — one outline and single 1px dividers (see drawSegmentFrame in
// buttongroup_draw.go).

// applySegment restyles btn as a segment of the strip: explicit per-state
// styles with transparent borders (the same transparent-colour trick
// applySwitchSegment documents, so ResolveStyle cannot fall through to the
// variant's border), the unselected states transparent with OnSurface labels,
// the checked states filled with the group's selected pair. Corners round
// only the strip's outer ends (pos of n, via groupCornerRadii); padding is
// unset so it falls through to the member's own variant (labels keep the
// Button padding).
func (bg *ButtonGroup) applySegment(btn *Button, pos, n int) {
	tk := theme.Active().Tokens
	clear := color.RGBA{}
	selFg, selBg := bg.tokenForColor()
	restFg := bg.TextColor.Or(tk.OnSurface)
	transparent := func(bgC, fgC color.RGBA) *render.Style {
		b, f, bo := bgC, fgC, clear
		return &render.Style{BackgroundColor: &b, TextColor: &f, BorderColor: &bo}
	}
	btn.NormalStyle = transparent(clear, restFg)
	btn.HoverStyle = transparent(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity), restFg)
	btn.PressStyle = transparent(render.WithOpacity(tk.OnSurface, render.StatePressedOpacity), restFg)
	btn.CheckedStyle = transparent(selBg, selFg)
	btn.CheckedHoverStyle = transparent(render.HoverColor(selBg), selFg)
	btn.CheckedPressStyle = transparent(render.PressedColor(selBg), selFg)
	btn.DisabledStyle = transparent(clear, render.WithOpacity(tk.OnSurface, render.DisabledContentOpacity))
	// Corners pin only: snap the outer-end rounding onto every state so the
	// strip's ends round and inner joints stay square. A pinned middle
	// segment snapshots all-zero corners: pinnedCorners (set by the caller)
	// suppresses the variant's uniform radius back out on rebuild, so
	// all-zero stays square.
	r := bg.segmentRadius()
	tl, tr, bl, br := groupCornerRadii(pos, n, bg.Vertical, r)
	for _, s := range []*render.Style{
		btn.NormalStyle, btn.HoverStyle, btn.PressStyle,
		btn.CheckedStyle, btn.CheckedHoverStyle, btn.CheckedPressStyle,
	} {
		if s != nil {
			s.BorderRadius = 0
			s.BorderRadiusTL, s.BorderRadiusTR = tl, tr
			s.BorderRadiusBL, s.BorderRadiusBR = bl, br
		}
	}
	btn.rebuildResolvedStyles()
	// Disabled bypasses the variant merge (resolveVisualStyle returns
	// DisabledStyle raw), so the transparent snapshot would measure with
	// zero padding while every other state inherits the variant's pad.
	// Pin the resolved normal padding onto it so disabled and enabled
	// segments measure the same.
	if btn.DisabledStyle != nil && btn.rNormal != nil {
		btn.DisabledStyle.Padding = btn.rNormal.Padding
	}
	btn.applyVisualState()
}

// segmentRadius resolves the strip's outer-corner radius from the first shown
// member's shape role (ShapeInherit, Soft at the default theme: 8px),
// so only the strip's outer corners round. Computed once per rebuild, not per
// member, so every segment agrees even while bounds are still settling.
func (bg *ButtonGroup) segmentRadius() int {
	for _, btn := range bg.buttons {
		if btn == nil || !btn.Base().IsVisible() {
			continue
		}
		return baseButtonRadius(btn)
	}
	// No shown member: resolve the group's own shape role (ShapeInherit
	// unless SetShape pinned one, so it follows the theme's Shape token as a
	// plain member does) at the group's density floor, so the frame still
	// rounds before the first member arrives.
	h := floorForSize(bg.size)
	return theme.ShapeRadius(bg.Shape(), h, h)
}

// segmentEntries returns the shown entries that paint as strip segments:
// destinations and actions (an action entry is a segment that never checks).
// Spacers and dividers are nil slots and never appear in shown; hidden
// buttons are already excluded.
func (bg *ButtonGroup) segmentEntries(shown []int) []int {
	var segs []int
	for _, i := range shown {
		if bg.buttons[i] != nil {
			segs = append(segs, i)
		}
	}
	return segs
}

// segmentNatural measures each segment unconstrained: the widest natural
// width, the tallest natural height, and the summed natural heights. Measure
// and Layout share it so the two can never disagree about segment widths.
func (bg *ButtonGroup) segmentNatural(segs []int) (widest, maxH, sumH int) {
	for _, i := range segs {
		sz := bg.buttons[i].Measure(render.Constraints{})
		if sz.W > widest {
			widest = sz.W
		}
		if sz.H > maxH {
			maxH = sz.H
		}
		sumH += sz.H
	}
	return widest, maxH, sumH
}

// measureSegmented reports the strip's natural size: n × widest by the member
// height (horizontal) or widest by the summed heights (vertical), plus the
// designer "+" extent. It never reports the grant: Layout divides a wider
// grant equally, so the natural size is the tiling base.
func (bg *ButtonGroup) measureSegmented(shown []int, c render.Constraints) render.Size {
	segs := bg.segmentEntries(shown)
	if len(segs) == 0 {
		// No segments: behave like an empty rail.
		if e := bg.addExtent(); e > 0 {
			if bg.Vertical {
				return bg.ClampToHints(render.Size{W: 80, H: e}, c)
			}
			return bg.ClampToHints(render.Size{W: e, H: 32}, c)
		}
		if bg.Vertical {
			return bg.ClampToHints(render.Size{W: 32, H: 80}, c)
		}
		return bg.ClampToHints(render.Size{W: 80, H: 32}, c)
	}
	bg.clearOverflow()
	widest, maxH, sumH := bg.segmentNatural(segs)
	if bg.Vertical {
		return bg.ClampToHints(render.Size{W: widest, H: sumH + bg.addExtent()}, c)
	}
	return bg.ClampToHints(render.Size{W: len(segs)*widest + bg.addExtent(), H: maxH}, c)
}

// layoutSegmented lays the strip's segments flush inside the grant: a
// horizontal strip divides the granted width equally (the last segment takes
// the integer-division remainder so the row fills exactly, as the switch
// does), so a wider grant stretches the segments and a narrower one squeezes
// them — a squeezed member ellipsises its label like any Button laid out
// below its natural width. Only an unset (zero) grant falls back to the
// widest member's natural width. Vertical strips take the granted width
// (the widest natural width when unset) and stack the natural heights flush,
// dividing the granted height equally when it is shorter than their sum.
// No segment is ever laid out past the grant, so a host that gives the strip
// less than its measured size gets a squeezed strip, never children escaping
// their parent. Spacers, dividers, Gap and CollapseToMenu are ignored
// (overflow is cleared): a segmented strip is destinations only.
func (bg *ButtonGroup) layoutSegmented(inner render.Rect, shown []int) {
	bg.clearOverflow()
	bg.slotBounds = make([]render.Rect, len(bg.buttons))
	segs := bg.segmentEntries(shown)
	if len(segs) == 0 {
		return
	}
	n := len(segs)
	if !bg.Vertical {
		widest, maxH, _ := bg.segmentNatural(segs)
		h := inner.H
		if h <= 0 {
			h = maxH
		}
		divided := inner.W > 0
		each := inner.W / n
		x := inner.X
		for k, i := range segs {
			sw := widest
			if divided {
				sw = each
				if k == n-1 {
					sw = inner.X + inner.W - x
				}
			}
			if sw < 0 {
				sw = 0
			}
			rect := render.Rect{X: x, Y: inner.Y, W: sw, H: h}
			bg.buttons[i].Layout(rect)
			bg.slotBounds[i] = rect
			x += sw
		}
		return
	}
	widest, _, sumH := bg.segmentNatural(segs)
	w := widest
	if inner.W > 0 {
		w = inner.W
	}
	squeezed := inner.H > 0 && inner.H < sumH
	each := inner.H / n
	y := inner.Y
	for k, i := range segs {
		hh := bg.buttons[i].Measure(render.Constraints{}).H
		if squeezed {
			hh = each
			if k == n-1 {
				hh = inner.Y + inner.H - y
			}
		}
		rect := render.Rect{X: inner.X, Y: y, W: w, H: hh}
		bg.buttons[i].Layout(rect)
		bg.slotBounds[i] = rect
		y += hh
	}
}
