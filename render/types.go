package render

import "math"

type Point struct {
	X, Y int
}

type Size struct {
	W, H int
}

type Rect struct {
	X, Y, W, H int
}

// ScreenPoint is a point in absolute screen pixels — the coordinate
// system Ebiten reports cursor positions in and the one DrawOverlay
// targets. It is a defined type distinct from Point so the compiler
// refuses to silently mix it with widget-local coordinates: going
// between Screen and Local requires walking the widget's parent chain
// of transformers, not a plain cast.
//
// **invariant:** the only legitimate ways to obtain a ScreenPoint are
// from Ebiten's cursor APIs, from a ScreenRect's anchors (.Origin(),
// .BottomLeft(), …), or via dispatch.WidgetToScreenPoint (which applies
// every ScreenSpaceTransformer on the parent chain). Converting a bare
// Point with ScreenPoint(p) is an explicit assertion the caller is
// already in screen space; do it only at API boundaries (e.g. the
// dispatcher reading ebiten.CursorPosition).
type ScreenPoint Point

// ScreenRect is the rect counterpart of ScreenPoint — see that type's
// doc comment. Drawing helpers that take render.Rect accept .Rect() on
// a ScreenRect at the call site; that explicit unwrap is intentional,
// it marks the moment we descend from a tagged coordinate to a raw one.
type ScreenRect Rect

// Point unwraps the ScreenPoint to a bare Point for use with APIs that
// don't track coordinate spaces. Prefer the typed form everywhere else.
func (s ScreenPoint) Point() Point { return Point(s) }

// Rect unwraps the ScreenRect to a bare Rect. Same trade-off as
// ScreenPoint.Point — keep it at the API boundary.
func (s ScreenRect) Rect() Rect { return Rect(s) }

// Origin returns the rect's top-left corner as a tagged ScreenPoint.
func (s ScreenRect) Origin() ScreenPoint { return ScreenPoint{X: s.X, Y: s.Y} }

// Bottom returns the screen Y coordinate of the rect's bottom edge.
func (s ScreenRect) Bottom() int { return s.Y + s.H }

// Right returns the screen X coordinate of the rect's right edge.
func (s ScreenRect) Right() int { return s.X + s.W }

// ContainsPoint reports whether p lies inside the rect, exclusive on
// the right and bottom edges (same convention as Rect.ContainsPoint).
func (s ScreenRect) ContainsPoint(p ScreenPoint) bool {
	return p.X >= s.X && p.X < s.Right() && p.Y >= s.Y && p.Y < s.Bottom()
}

type Box struct {
	Left, Top, Right, Bottom int
}

// Corners holds four independent corner radii in pixels, clockwise from the
// top-left. It is the shape of a rounded-rectangle clip or fill whose corners
// need not agree (a card's media band rounds its top two corners only, for
// instance); zero at a position means a square corner there.
type Corners struct {
	TL, TR, BR, BL int
}

// IsZero reports whether every corner is square (radius 0 or less).
func (c Corners) IsZero() bool {
	return c.TL <= 0 && c.TR <= 0 && c.BR <= 0 && c.BL <= 0
}

type Constraints struct {
	MinW, MinH, MaxW, MaxH int
}

// MaxSurfaceDim caps any offscreen surface glimmer allocates per axis. A widget
// laid out larger than the GPU's max texture (e.g. a long document inside a
// scroll container) would otherwise blow Ebiten's atlas allocator and panic.
// core.clampCacheDim caps each widget's own cache layer to this same value, so
// the two clamps must agree — only the clamped region is ever composited.
const MaxSurfaceDim = 8192

func (r Rect) Right() int  { return r.X + r.W }
func (r Rect) Bottom() int { return r.Y + r.H }

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

func (r Rect) ContainsPoint(p Point) bool {
	return r.Contains(p.X, p.Y)
}

func (r Rect) IsEmpty() bool {
	return r.W <= 0 || r.H <= 0
}

// Overlaps reports whether r and other share any positive area. Empty rects
// (non-positive W or H) never overlap, and edge-touching rects (zero shared
// area) do not count. Callers use this to cull off-viewport work — a widget
// whose bounds don't overlap the visible clip can skip Draw entirely.
func (r Rect) Overlaps(other Rect) bool {
	if r.IsEmpty() || other.IsEmpty() {
		return false
	}
	return r.X < other.Right() && other.X < r.Right() &&
		r.Y < other.Bottom() && other.Y < r.Bottom()
}

// ContainsRect reports whether other lies wholly within r.
func (r Rect) ContainsRect(other Rect) bool {
	return other.X >= r.X && other.Y >= r.Y &&
		other.Right() <= r.Right() && other.Bottom() <= r.Bottom()
}

// Union returns the smallest Rect containing both r and other.
func (r Rect) Union(other Rect) Rect {
	x := r.X
	if other.X < x {
		x = other.X
	}
	y := r.Y
	if other.Y < y {
		y = other.Y
	}
	right := r.Right()
	if other.Right() > right {
		right = other.Right()
	}
	bottom := r.Bottom()
	if other.Bottom() > bottom {
		bottom = other.Bottom()
	}
	return Rect{X: x, Y: y, W: right - x, H: bottom - y}
}

func (r Rect) Intersect(other Rect) Rect {
	x := r.X
	if other.X > x {
		x = other.X
	}
	y := r.Y
	if other.Y > y {
		y = other.Y
	}
	right := r.Right()
	if other.Right() < right {
		right = other.Right()
	}
	bottom := r.Bottom()
	if other.Bottom() < bottom {
		bottom = other.Bottom()
	}
	return Rect{X: x, Y: y, W: right - x, H: bottom - y}
}

func (s Size) Add(b Box) Size {
	return Size{W: s.W + b.Left + b.Right, H: s.H + b.Top + b.Bottom}
}

// ShrinkPad erodes near/far padding evenly so widget content is favored
// over chrome when the laid-out bounds are smaller than the widget's
// natural size. Returns the effective (nearPad, farPad) to use for drawing:
//
//   - When boundsLen >= contentLen + nearPad + farPad: original padding.
//   - When contentLen >= boundsLen: zero padding (content fully occupies
//     the slot; further shrink would clip the content itself, which is
//     the caller's choice).
//   - Otherwise: padding shares the slack (boundsLen - contentLen) in
//     proportion to the original near:far ratio so the visual center of
//     the content stays where the original padding put it.
//
// Used by widget Draw methods to keep text/icons centered as a layout
// shrinks their bounds, rather than painting fixed padding and clipping
// the content first.
func ShrinkPad(boundsLen, contentLen, nearPad, farPad int) (int, int) {
	if nearPad < 0 {
		nearPad = 0
	}
	if farPad < 0 {
		farPad = 0
	}
	if contentLen >= boundsLen {
		return 0, 0
	}
	slack := boundsLen - contentLen
	totalPad := nearPad + farPad
	if totalPad <= slack {
		return nearPad, farPad
	}
	if totalPad == 0 {
		return 0, 0
	}
	near := slack * nearPad / totalPad
	far := slack - near
	return near, far
}

func (s Size) Sub(b Box) Size {
	w := s.W - b.Left - b.Right
	if w < 0 {
		w = 0
	}
	h := s.H - b.Top - b.Bottom
	if h < 0 {
		h = 0
	}
	return Size{W: w, H: h}
}

// DistanceToSegment returns the Euclidean distance from (px,py) to the
// closest point on segment (ax,ay)-(bx,by). Takes float64 coordinates
// rather than Point: both callers (edge-route hit-testing, sankey ribbon
// hover) work in sub-pixel space, and Point's int fields would round that
// away.
func DistanceToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = ((px-ax)*dx + (py-ay)*dy) / l2
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
	}
	cx, cy := ax+t*dx, ay+t*dy
	return math.Hypot(px-cx, py-cy)
}

// FloorDiv is integer division that rounds toward negative infinity rather
// than toward zero (Go's native `/`), so a negative a still lands in the
// correct bucket of size b.
func FloorDiv(a, b int64) int {
	q := a / b
	if (a^b) < 0 && a%b != 0 {
		q--
	}
	return int(q)
}

// AbsInt returns the absolute value of v.
func AbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// ClampInt restricts v to the closed interval [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
