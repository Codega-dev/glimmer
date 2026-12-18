package core

import "github.com/ricochet2200/glimmer/render"

// SizeHints describes a widget's preferred sizing behavior. Min/Max bound the
// widget; Preferred is its natural size when bounds permit. Stretch values are
// relative weights used by stretch-aware layouts in Material 3 to distribute leftover
// space along the layout's axis. A zero Max means "unbounded" on that axis.
type SizeHints struct {
	Min       render.Size
	Max       render.Size
	Preferred render.Size
	StretchH  int
	StretchV  int
	// Span is how many columns the widget takes in an auto-fit grid
	// (layout.NewAutoGridLayout), read by that grid only. 0 means one column;
	// SpanFull means the whole row; a count above the column count clamps to
	// it.
	Span int
	// StackAlignH and StackAlignV are read by StackLayout to position a child
	// along the horizontal and vertical axes within the inner area. The zero
	// value of StackAlign is StackAlignStretch, which gives the child the inner
	// area's extent capped at Hints.Max on that axis, placed at the start.
	StackAlignH StackAlign
	StackAlignV StackAlign
}

// StackAlign is a per-axis alignment for StackLayout. The zero value is
// StackAlignStretch, which gives the child the inner area's extent capped at
// Hints.Max on that axis, placed at the start. StackAlignStart, StackAlignCenter
// and StackAlignEnd give the child its measured extent, placed at the start,
// centred (slack rounded down) or at the end respectively.
type StackAlign int

const (
	// StackAlignStretch (0, the zero value) gives the child the inner area's
	// extent on that axis, capped at Hints.Max when it is above zero, placed
	// at the start.
	StackAlignStretch StackAlign = iota // 0
	StackAlignStart                     // 1
	StackAlignCenter                    // 2
	StackAlignEnd                       // 3
)

// SpanFull is the Span that takes a whole row of an auto-fit grid.
const SpanFull = -1

// Breakpoint identifies one of five named viewport-width tiers, modelled on
// MUI's xs/sm/md/lg/xl scale. Responsive widgets classify the active
// constraint width via BreakpointFor and key per-tier behaviour off the result.
type Breakpoint int

const (
	BpXs Breakpoint = iota // [0, BreakpointSm)
	BpSm                   // [BreakpointSm, BreakpointMd)
	BpMd                   // [BreakpointMd, BreakpointLg)
	BpLg                   // [BreakpointLg, BreakpointXl)
	BpXl                   // [BreakpointXl, ∞)
)

// Pixel thresholds separating the five breakpoints. Vars (not const) so
// applications can override at startup. Values track MUI's defaults.
var (
	BreakpointSm = 600
	BreakpointMd = 900
	BreakpointLg = 1200
	BreakpointXl = 1536
)

// BreakpointFor classifies a constraint window into one of the five tiers.
// A zero MaxW is treated as unbounded and resolves to BpXl.
func BreakpointFor(c render.Constraints) Breakpoint {
	w := c.MaxW
	if w <= 0 {
		return BpXl
	}
	switch {
	case w < BreakpointSm:
		return BpXs
	case w < BreakpointMd:
		return BpSm
	case w < BreakpointLg:
		return BpMd
	case w < BreakpointXl:
		return BpLg
	default:
		return BpXl
	}
}

// IsBelow reports whether the constraint window falls strictly below the
// supplied tier. IsBelow(c, BpMd) is true for xs and sm.
func IsBelow(c render.Constraints, bp Breakpoint) bool {
	return BreakpointFor(c) < bp
}

// IsAtLeast reports whether the constraint window meets or exceeds the
// supplied tier. IsAtLeast(c, BpLg) is true for lg and xl.
func IsAtLeast(c render.Constraints, bp Breakpoint) bool {
	return BreakpointFor(c) >= bp
}

// ClampSize applies a widget's hints and the active constraints to a natural
// size. Order: prefer Preferred when set and the natural size is smaller;
// then clamp to Hints.Min/Max; then to the constraint window. A zero Max value
// on either axis means "unbounded" on that axis.
//
// Hints.Min is a HARD floor: when the constraint's MaxW/MaxH would otherwise
// pull the result below Hints.Min, the result stays at Hints.Min. The
// constraint loses, the widget reports its true intrinsic minimum, and the
// caller (parent layout / shrinkProportional) decides how to absorb the
// overflow: a layout shrinks only its stretch children, down to this floor,
// and leaves every non-stretch child at its natural size, so what no stretch
// child can absorb overflows for the host to clip or scroll. This is what
// lets child Hints.Min propagate up through the tree instead of getting
// silently squashed by a tight parent.
func ClampSize(natural render.Size, hints SizeHints, c render.Constraints) render.Size {
	out := natural
	if hints.Preferred.W > 0 && out.W < hints.Preferred.W {
		out.W = hints.Preferred.W
	}
	if hints.Preferred.H > 0 && out.H < hints.Preferred.H {
		out.H = hints.Preferred.H
	}
	if hints.Min.W > 0 && out.W < hints.Min.W {
		out.W = hints.Min.W
	}
	if hints.Min.H > 0 && out.H < hints.Min.H {
		out.H = hints.Min.H
	}
	if hints.Max.W > 0 && out.W > hints.Max.W {
		out.W = hints.Max.W
	}
	if hints.Max.H > 0 && out.H > hints.Max.H {
		out.H = hints.Max.H
	}
	if c.MinW > 0 && out.W < c.MinW {
		out.W = c.MinW
	}
	if c.MinH > 0 && out.H < c.MinH {
		out.H = c.MinH
	}
	if c.MaxW > 0 && out.W > c.MaxW {
		out.W = c.MaxW
		if hints.Min.W > out.W {
			out.W = hints.Min.W
		}
	}
	if c.MaxH > 0 && out.H > c.MaxH {
		out.H = c.MaxH
		if hints.Min.H > out.H {
			out.H = hints.Min.H
		}
	}
	return out
}
