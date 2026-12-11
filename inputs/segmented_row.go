package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SegmentedRow lays its children out as one connected control: a single
// rounded shell around the row and a hairline divider between adjacent visible
// children. Several independent editors read as one unit — the chip sentence a
// Condition is built from. Children are ordinary BaseWidget children; the row
// keeps no child list of its own, so the promoted AddChild / InsertChild /
// RemoveChild are exactly right.
//
// Bare editors (TextInputBare, a bare ComboBox) are the intended children: the
// shell supplies the only outline. Each child sits in a cell PadMult grid units
// wider than its natural width on either side. Laid out wider than its natural
// width, the last visible cell takes the slack (the trailing segment is the one
// whose content varies most); narrower, cells give width back from the last one
// forwards but never below their own Min floor, so a fitted value segment is
// the last thing to clip. The natural width is also the row's Min floor.
//
// The look is the style fields — Fill, BorderColor, DividerColor — plus Dashed,
// the not-yet-filled outline, and Borderless, a fill with no outline. HeightMult floors the row height and PadMult sets
// the cell inset, both in Space units.
//
// **invariant:** a divider separates every pair of adjacent visible children
// and appears nowhere else; a hidden child takes no width and no divider.
// **invariant:** every visible child is laid out inside the shell's border,
// vertically centred within the shell's inner height.
type SegmentedRow struct {
	*core.BaseWidget

	Fill         theme.ColorValue
	BorderColor  theme.ColorValue
	DividerColor theme.ColorValue

	// Dashed strokes the outline in dashes — the "not filled in yet" shell.
	Dashed bool
	// Borderless drops the outline: a filled shell reads by its fill alone.
	// Dividers still separate the cells.
	Borderless bool

	// HeightMult is the minimum row height as a multiple of SpacingBase.
	HeightMult float64
	// PadMult is each cell's horizontal inset on both sides of its child.
	PadMult float64

	// dividerXs are the divider columns from the last Layout, so Draw paints
	// exactly where Layout put the cell boundaries.
	dividerXs []int
}

// segmentedRowBorder is the hairline the shell and its dividers are drawn
// with: a 1px stroke is the shape's sentinel width, not a tunable dimension.
const segmentedRowBorder = 1

// NewSegmentedRow builds an empty row seven grid units tall (28px at the
// default SpacingBase) — the chip-sentence height — with two-unit cell insets.
func NewSegmentedRow(id string) *SegmentedRow {
	r := &SegmentedRow{BaseWidget: core.NewBaseWidget(id), HeightMult: 7, PadMult: 2}
	r.SetShape(render.Soft)
	return r
}

func (r *SegmentedRow) visibleChildren() []core.Widget {
	var out []core.Widget
	for _, ch := range r.Children() {
		if ch.Base().IsVisible() {
			out = append(out, ch)
		}
	}
	return out
}

// childWidths measures each visible child once; Measure and Layout share it so
// the two can never disagree about where a divider falls.
func childWidths(kids []core.Widget) ([]int, int) {
	ws := make([]int, len(kids))
	maxH := 0
	for i, ch := range kids {
		sz := ch.Measure(render.Constraints{})
		ws[i] = sz.W
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	return ws, maxH
}

// naturalWidth is the row's width when every cell holds its child's natural
// width: the cells, the dividers between them, and the outline on both ends.
func (r *SegmentedRow) naturalWidth(ws []int, pad int) int {
	w := 2 * segmentedRowBorder
	for i, cw := range ws {
		w += cw + 2*pad
		if i > 0 {
			w += segmentedRowBorder
		}
	}
	return w
}

func (r *SegmentedRow) Measure(cs render.Constraints) render.Size {
	tk := theme.Active().Tokens
	kids := r.visibleChildren()
	ws, maxH := childWidths(kids)
	h := maxH + 2*segmentedRowBorder
	if floor := tk.Space(r.HeightMult); h < floor {
		h = floor
	}
	w := r.naturalWidth(ws, tk.Space(r.PadMult))
	// A chip sentence squeezed below its content is illegible, so the natural
	// width is the floor a shrinking parent must respect. Assigned, not
	// ratcheted, so the floor follows the segments as they change; skipped
	// when a host pins the width.
	if r.Hints.Max.W == 0 {
		r.Hints.Min.W = w
	}
	return r.ClampToHints(render.Size{W: w, H: h}, cs)
}

func (r *SegmentedRow) Layout(rect render.Rect) {
	r.SetBounds(rect)
	r.dividerXs = r.dividerXs[:0]
	kids := r.visibleChildren()
	if len(kids) == 0 {
		return
	}
	pad := theme.Active().Tokens.Space(r.PadMult)
	ws, _ := childWidths(kids)
	last := len(ws) - 1
	if extra := rect.W - r.naturalWidth(ws, pad); extra >= 0 {
		ws[last] += extra
	} else {
		// Narrower than the content (a host that ignored the Min floor):
		// cells give up width from the trailing one backwards, but never
		// below their own Min floor — a value segment that fits its text
		// must not be the one to clip so an earlier chip can stay roomy.
		// Whatever still doesn't fit clips at the shell edge, same as before.
		short := -extra
		for i := last; i >= 0 && short > 0; i-- {
			avail := ws[i] - kids[i].Base().Hints.Min.W
			if avail < 0 {
				avail = 0
			}
			take := avail
			if take > short {
				take = short
			}
			ws[i] -= take
			short -= take
		}
	}
	innerY := rect.Y + segmentedRowBorder
	innerH := rect.H - 2*segmentedRowBorder
	right := rect.X + rect.W - segmentedRowBorder
	x := rect.X + segmentedRowBorder
	for i, ch := range kids {
		if i > 0 {
			r.dividerXs = append(r.dividerXs, x)
			x += segmentedRowBorder
		}
		h := ch.Measure(render.Constraints{MaxW: ws[i]}).H
		if h > innerH {
			h = innerH
		}
		cx, cw := x+pad, ws[i]
		if cx > right {
			cx = right
		}
		if cx+cw > right {
			cw = right - cx
		}
		ch.Layout(render.Rect{X: cx, Y: innerY + (innerH-h)/2, W: cw, H: h})
		x += ws[i] + 2*pad
	}
}

func (r *SegmentedRow) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := r.Bounds()
	radius := theme.ShapeRadius(r.Shape(), b.W, b.H)
	render.DrawRoundedFilled(s, b, radius, r.Fill.Or(segmentedRowFill(tk)))
	for _, ch := range r.visibleChildren() {
		ch.Draw(s)
	}
	div := r.DividerColor.Or(separatorLine(tk))
	for _, x := range r.dividerXs {
		s.FillRect(image.Rect(x, b.Y+segmentedRowBorder, x+segmentedRowBorder, b.Y+b.H-segmentedRowBorder), div)
	}
	// The outline goes on last so a child painting to its bounds edge can
	// never cover the shell's stroke.
	if r.Borderless {
		return
	}
	border := r.BorderColor.Or(separatorLine(tk))
	if r.Dashed {
		dash := float64(tk.Space(1))
		render.DrawDashedRoundedOutline(s, b, radius, segmentedRowBorder, dash, dash, border)
	} else {
		render.DrawRoundedFrame(s, b, radius, segmentedRowBorder, border)
	}
}

// segmentedRowFill is the shell's resting fill: the most raised surface rung,
// so a chip reads as a token lifted off whatever container holds it.
func segmentedRowFill(t theme.Tokens) color.RGBA { return t.SurfaceHighest }
